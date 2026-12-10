//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package spi2

import (
	"unsafe"
	"volatile"
)

var (
	Spi2 = (*_spi2)(unsafe.Pointer(uintptr(0x60024000)))
	Spi3 = (*_spi2)(unsafe.Pointer(uintptr(0x60025000)))
)

type _spi2 struct {
	Cmd       RegisterCmdType
	Addr      RegisterAddrType
	Ctrl      RegisterCtrlType
	Clock     RegisterClockType
	User      RegisterUserType
	User1     RegisterUser1Type
	User2     RegisterUser2Type
	Msdlen    RegisterMsdlenType
	Misc      RegisterMiscType
	Dinmode   RegisterDinmodeType
	Dinnum    RegisterDinnumType
	Doutmode  RegisterDoutmodeType
	Dmaconf   RegisterDmaconfType
	Dmaintena RegisterDmaintenaType
	Dmaintclr RegisterDmaintclrType
	Dmaintraw RegisterDmaintrawType
	Dmaintst  RegisterDmaintstType
	Dmaintset RegisterDmaintsetType
	_         [80]byte
	W0        RegisterW0Type
	W1        RegisterW1Type
	W2        RegisterW2Type
	W3        RegisterW3Type
	W4        RegisterW4Type
	W5        RegisterW5Type
	W6        RegisterW6Type
	W7        RegisterW7Type
	W8        RegisterW8Type
	W9        RegisterW9Type
	W10       RegisterW10Type
	W11       RegisterW11Type
	W12       RegisterW12Type
	W13       RegisterW13Type
	W14       RegisterW14Type
	W15       RegisterW15Type
	_         [8]byte
	Slave     RegisterSlaveType
	Slave1    RegisterSlave1Type
	Clkgate   RegisterClkgateType
	_         [4]byte
	Date      RegisterDateType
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
	RegisterCmdFieldConfbitlenMask  = 0x3ffff
)

// GetConfbitlen Define the APB cycles of SPI_CONF state. Can be configured in CONF state.
func (r *RegisterCmdType) GetConfbitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldConfbitlenMask) >> RegisterCmdFieldConfbitlenShift)
}

// SetConfbitlen Define the APB cycles of SPI_CONF state. Can be configured in CONF state.
func (r *RegisterCmdType) SetConfbitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldConfbitlenMask)|(uint32(value)<<RegisterCmdFieldConfbitlenShift))
}

const (
	RegisterCmdFieldUpdateShift = 23
	RegisterCmdFieldUpdateMask  = 0x800000
)

// GetUpdate Set this bit to synchronize SPI registers from APB clock domain into SPI module clock domain, which is only used in SPI master mode.
func (r *RegisterCmdType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldUpdateMask) != 0
}

// SetUpdate Set this bit to synchronize SPI registers from APB clock domain into SPI module clock domain, which is only used in SPI master mode.
func (r *RegisterCmdType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldUpdateMask)
	}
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

// RegisterAddrType Address value register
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

// GetUsraddrvalue Address to slave. Can be configured in CONF state.
func (r *RegisterAddrType) GetUsraddrvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldUsraddrvalueMask) >> RegisterAddrFieldUsraddrvalueShift)
}

// SetUsraddrvalue Address to slave. Can be configured in CONF state.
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
	RegisterCtrlFieldDummyoutShift = 3
	RegisterCtrlFieldDummyoutMask  = 0x8
)

// GetDummyout 0: In the dummy phase, the FSPI bus signals are not output. 1: In the dummy phase, the FSPI bus signals are output. Can be configured in CONF state.
func (r *RegisterCtrlType) GetDummyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDummyoutMask) != 0
}

// SetDummyout 0: In the dummy phase, the FSPI bus signals are not output. 1: In the dummy phase, the FSPI bus signals are output. Can be configured in CONF state.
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

// GetFaddrdual Apply 2 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddrdualMask) != 0
}

// SetFaddrdual Apply 2 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFaddrquad Apply 4 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddrquadMask) != 0
}

// SetFaddrquad Apply 4 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFaddroct Apply 8 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFaddroct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFaddroctMask) != 0
}

// SetFaddroct Apply 8 signals during addr phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFcmddual Apply 2 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmddualMask) != 0
}

// SetFcmddual Apply 2 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFcmdquad Apply 4 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmdquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdquadMask) != 0
}

// SetFcmdquad Apply 4 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFcmdoct Apply 8 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFcmdoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdoctMask) != 0
}

// SetFcmdoct Apply 8 signals during command phase 1:enable 0: disable. Can be configured in CONF state.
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

// GetFreaddual In the read operations, read-data phase apply 2 signals. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreaddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddualMask) != 0
}

// SetFreaddual In the read operations, read-data phase apply 2 signals. 1: enable 0: disable. Can be configured in CONF state.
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

// GetFreadquad In the read operations read-data phase apply 4 signals. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreadquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadquadMask) != 0
}

// SetFreadquad In the read operations read-data phase apply 4 signals. 1: enable 0: disable. Can be configured in CONF state.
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

// GetFreadoct In the read operations read-data phase apply 8 signals. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterCtrlType) GetFreadoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreadoctMask) != 0
}

// SetFreadoct In the read operations read-data phase apply 8 signals. 1: enable 0: disable. Can be configured in CONF state.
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
	RegisterCtrlFieldHoldpolShift = 20
	RegisterCtrlFieldHoldpolMask  = 0x100000
)

// GetHoldpol SPI_HOLD output value when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) GetHoldpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldHoldpolMask) != 0
}

// SetHoldpol SPI_HOLD output value when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) SetHoldpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldHoldpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldHoldpolMask)
	}
}

const (
	RegisterCtrlFieldWppolShift = 21
	RegisterCtrlFieldWppolMask  = 0x200000
)

// GetWppol Write protect signal output when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) GetWppol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWppolMask) != 0
}

// SetWppol Write protect signal output when SPI is idle. 1: output high, 0: output low. Can be configured in CONF state.
func (r *RegisterCtrlType) SetWppol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWppolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWppolMask)
	}
}

const (
	RegisterCtrlFieldRdbitorderShift = 23
	RegisterCtrlFieldRdbitorderMask  = 0x1800000
)

// GetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) GetRdbitorder() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRdbitorderMask) >> RegisterCtrlFieldRdbitorderShift)
}

// SetRdbitorder In read-data (MISO) phase 1: LSB first 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) SetRdbitorder(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRdbitorderMask)|(uint32(value)<<RegisterCtrlFieldRdbitorderShift))
}

const (
	RegisterCtrlFieldWrbitorderShift = 25
	RegisterCtrlFieldWrbitorderMask  = 0x6000000
)

// GetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) GetWrbitorder() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrbitorderMask) >> RegisterCtrlFieldWrbitorderShift)
}

// SetWrbitorder In command address write-data (MOSI) phases 1: LSB firs 0: MSB first. Can be configured in CONF state.
func (r *RegisterCtrlType) SetWrbitorder(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWrbitorderMask)|(uint32(value)<<RegisterCtrlFieldWrbitorderShift))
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

// GetClkcntl In the master mode it must be equal to spi_clkcnt_N. In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) GetClkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntlMask) >> RegisterClockFieldClkcntlShift)
}

// SetClkcntl In the master mode it must be equal to spi_clkcnt_N. In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) SetClkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntlMask)|(uint32(value)<<RegisterClockFieldClkcntlShift))
}

const (
	RegisterClockFieldClkcnthShift = 6
	RegisterClockFieldClkcnthMask  = 0xfc0
)

// GetClkcnth In the master mode it must be floor((spi_clkcnt_N+1)/2-1). In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) GetClkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcnthMask) >> RegisterClockFieldClkcnthShift)
}

// SetClkcnth In the master mode it must be floor((spi_clkcnt_N+1)/2-1). In the slave mode it must be 0. Can be configured in CONF state.
func (r *RegisterClockType) SetClkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcnthMask)|(uint32(value)<<RegisterClockFieldClkcnthShift))
}

const (
	RegisterClockFieldClkcntnShift = 12
	RegisterClockFieldClkcntnMask  = 0x3f000
)

// GetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(spi_clkdiv_pre+1)/(spi_clkcnt_N+1). Can be configured in CONF state.
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn In the master mode it is the divider of spi_clk. So spi_clk frequency is system/(spi_clkdiv_pre+1)/(spi_clkcnt_N+1). Can be configured in CONF state.
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkdivpreShift = 18
	RegisterClockFieldClkdivpreMask  = 0x3c0000
)

// GetClkdivpre In the master mode it is pre-divider of spi_clk. Can be configured in CONF state.
func (r *RegisterClockType) GetClkdivpre() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkdivpreMask) >> RegisterClockFieldClkdivpreShift)
}

// SetClkdivpre In the master mode it is pre-divider of spi_clk. Can be configured in CONF state.
func (r *RegisterClockType) SetClkdivpre(value uint8) {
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

// GetOpimode Just for master mode. 1: spi controller is in OPI mode (all in 8-b-m). 0: others. Can be configured in CONF state.
func (r *RegisterUserType) GetOpimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldOpimodeMask) != 0
}

// SetOpimode Just for master mode. 1: spi controller is in OPI mode (all in 8-b-m). 0: others. Can be configured in CONF state.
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

// GetCkoutedge the bit combined with spi_mosi_delay_mode bits to set mosi signal delay mode. Can be configured in CONF state.
func (r *RegisterUserType) GetCkoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkoutedgeMask) != 0
}

// SetCkoutedge the bit combined with spi_mosi_delay_mode bits to set mosi signal delay mode. Can be configured in CONF state.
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

// GetFwritedual In the write operations read-data phase apply 2 signals. Can be configured in CONF state.
func (r *RegisterUserType) GetFwritedual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritedualMask) != 0
}

// SetFwritedual In the write operations read-data phase apply 2 signals. Can be configured in CONF state.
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

// GetFwritequad In the write operations read-data phase apply 4 signals. Can be configured in CONF state.
func (r *RegisterUserType) GetFwritequad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwritequadMask) != 0
}

// SetFwritequad In the write operations read-data phase apply 4 signals. Can be configured in CONF state.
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

// GetFwriteoct In the write operations read-data phase apply 8 signals. Can be configured in CONF state.
func (r *RegisterUserType) GetFwriteoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldFwriteoctMask) != 0
}

// SetFwriteoct In the write operations read-data phase apply 8 signals. Can be configured in CONF state.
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
	RegisterUserFieldSioShift = 17
	RegisterUserFieldSioMask  = 0x20000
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
	RegisterUserFieldUsrmisohighpartShift = 24
	RegisterUserFieldUsrmisohighpartMask  = 0x1000000
)

// GetUsrmisohighpart read-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmisohighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmisohighpartMask) != 0
}

// SetUsrmisohighpart read-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable. Can be configured in CONF state.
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

// GetUsrmosihighpart write-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable. Can be configured in CONF state.
func (r *RegisterUserType) GetUsrmosihighpart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrmosihighpartMask) != 0
}

// SetUsrmosihighpart write-data phase only access to high-part of the buffer spi_w8~spi_w15. 1: enable 0: disable. Can be configured in CONF state.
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
	RegisterUser1FieldMstwfullerrendenShift = 16
	RegisterUser1FieldMstwfullerrendenMask  = 0x10000
)

// GetMstwfullerrenden 1: SPI transfer is ended when SPI RX AFIFO wfull error is valid in GP-SPI master FD/HD-mode. 0: SPI transfer is not ended when SPI RX AFIFO wfull error is valid in GP-SPI master FD/HD-mode.
func (r *RegisterUser1Type) GetMstwfullerrenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldMstwfullerrendenMask) != 0
}

// SetMstwfullerrenden 1: SPI transfer is ended when SPI RX AFIFO wfull error is valid in GP-SPI master FD/HD-mode. 0: SPI transfer is not ended when SPI RX AFIFO wfull error is valid in GP-SPI master FD/HD-mode.
func (r *RegisterUser1Type) SetMstwfullerrenden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUser1FieldMstwfullerrendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldMstwfullerrendenMask)
	}
}

const (
	RegisterUser1FieldCssetuptimeShift = 17
	RegisterUser1FieldCssetuptimeMask  = 0x3e0000
)

// GetCssetuptime (cycles+1) of prepare phase by spi clock this bits are combined with spi_cs_setup bit. Can be configured in CONF state.
func (r *RegisterUser1Type) GetCssetuptime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldCssetuptimeMask) >> RegisterUser1FieldCssetuptimeShift)
}

// SetCssetuptime (cycles+1) of prepare phase by spi clock this bits are combined with spi_cs_setup bit. Can be configured in CONF state.
func (r *RegisterUser1Type) SetCssetuptime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldCssetuptimeMask)|(uint32(value)<<RegisterUser1FieldCssetuptimeShift))
}

const (
	RegisterUser1FieldCsholdtimeShift = 22
	RegisterUser1FieldCsholdtimeMask  = 0x7c00000
)

// GetCsholdtime delay cycles of cs pin by spi clock this bits are combined with spi_cs_hold bit. Can be configured in CONF state.
func (r *RegisterUser1Type) GetCsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldCsholdtimeMask) >> RegisterUser1FieldCsholdtimeShift)
}

// SetCsholdtime delay cycles of cs pin by spi clock this bits are combined with spi_cs_hold bit. Can be configured in CONF state.
func (r *RegisterUser1Type) SetCsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldCsholdtimeMask)|(uint32(value)<<RegisterUser1FieldCsholdtimeShift))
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
	RegisterUser2FieldMstremptyerrendenShift = 27
	RegisterUser2FieldMstremptyerrendenMask  = 0x8000000
)

// GetMstremptyerrenden 1: SPI transfer is ended when SPI TX AFIFO read empty error is valid in GP-SPI master FD/HD-mode. 0: SPI transfer is not ended when SPI TX AFIFO read empty error is valid in GP-SPI master FD/HD-mode.
func (r *RegisterUser2Type) GetMstremptyerrenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUser2FieldMstremptyerrendenMask) != 0
}

// SetMstremptyerrenden 1: SPI transfer is ended when SPI TX AFIFO read empty error is valid in GP-SPI master FD/HD-mode. 0: SPI transfer is not ended when SPI TX AFIFO read empty error is valid in GP-SPI master FD/HD-mode.
func (r *RegisterUser2Type) SetMstremptyerrenden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUser2FieldMstremptyerrendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUser2FieldMstremptyerrendenMask)
	}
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

// RegisterMsdlenType SPI data bit length control register
type RegisterMsdlenType uint32

func (r *RegisterMsdlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMsdlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMsdlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMsdlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMsdlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMsdlenFieldMsdatabitlenShift = 0
	RegisterMsdlenFieldMsdatabitlenMask  = 0x3ffff
)

// GetMsdatabitlen The value of these bits is the configured SPI transmission data bit length in master mode DMA controlled transfer or CPU controlled transfer. The value is also the configured bit length in slave mode DMA RX controlled transfer. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMsdlenType) GetMsdatabitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMsdlenFieldMsdatabitlenMask) >> RegisterMsdlenFieldMsdatabitlenShift)
}

// SetMsdatabitlen The value of these bits is the configured SPI transmission data bit length in master mode DMA controlled transfer or CPU controlled transfer. The value is also the configured bit length in slave mode DMA RX controlled transfer. The register value shall be (bit_num-1). Can be configured in CONF state.
func (r *RegisterMsdlenType) SetMsdatabitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMsdlenFieldMsdatabitlenMask)|(uint32(value)<<RegisterMsdlenFieldMsdatabitlenShift))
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

// GetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: spi_cs0 signal is from/to CS0 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs0dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs0disMask) != 0
}

// SetCs0dis SPI CS0 pin enable, 1: disable CS0, 0: spi_cs0 signal is from/to CS0 pin. Can be configured in CONF state.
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

// GetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: spi_cs1 signal is from/to CS1 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs1dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs1disMask) != 0
}

// SetCs1dis SPI CS1 pin enable, 1: disable CS1, 0: spi_cs1 signal is from/to CS1 pin. Can be configured in CONF state.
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

// GetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: spi_cs2 signal is from/to CS2 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs2dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs2disMask) != 0
}

// SetCs2dis SPI CS2 pin enable, 1: disable CS2, 0: spi_cs2 signal is from/to CS2 pin. Can be configured in CONF state.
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

// GetCs3dis SPI CS3 pin enable, 1: disable CS3, 0: spi_cs3 signal is from/to CS3 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs3dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs3disMask) != 0
}

// SetCs3dis SPI CS3 pin enable, 1: disable CS3, 0: spi_cs3 signal is from/to CS3 pin. Can be configured in CONF state.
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

// GetCs4dis SPI CS4 pin enable, 1: disable CS4, 0: spi_cs4 signal is from/to CS4 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs4dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs4disMask) != 0
}

// SetCs4dis SPI CS4 pin enable, 1: disable CS4, 0: spi_cs4 signal is from/to CS4 pin. Can be configured in CONF state.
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

// GetCs5dis SPI CS5 pin enable, 1: disable CS5, 0: spi_cs5 signal is from/to CS5 pin. Can be configured in CONF state.
func (r *RegisterMiscType) GetCs5dis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCs5disMask) != 0
}

// SetCs5dis SPI CS5 pin enable, 1: disable CS5, 0: spi_cs5 signal is from/to CS5 pin. Can be configured in CONF state.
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

// GetMastercspol In the master mode the bits are the polarity of spi cs line, the value is equivalent to spi_cs ^ spi_master_cs_pol. Can be configured in CONF state.
func (r *RegisterMiscType) GetMastercspol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldMastercspolMask) >> RegisterMiscFieldMastercspolShift)
}

// SetMastercspol In the master mode the bits are the polarity of spi cs line, the value is equivalent to spi_cs ^ spi_master_cs_pol. Can be configured in CONF state.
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

// GetQuaddinpinswap 1: SPI quad input swap enable, swap FSPID with FSPIQ, swap FSPIWP with FSPIHD. 0: spi quad input swap disable. Can be configured in CONF state.
func (r *RegisterMiscType) GetQuaddinpinswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldQuaddinpinswapMask) != 0
}

// SetQuaddinpinswap 1: SPI quad input swap enable, swap FSPID with FSPIQ, swap FSPIWP with FSPIHD. 0: spi quad input swap disable. Can be configured in CONF state.
func (r *RegisterMiscType) SetQuaddinpinswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldQuaddinpinswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldQuaddinpinswapMask)
	}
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
	RegisterDinmodeFieldDin0modeMask  = 0x3
)

// GetDin0mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin0modeMask) >> RegisterDinmodeFieldDin0modeShift)
}

// SetDin0mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin0modeMask)|(uint32(value)<<RegisterDinmodeFieldDin0modeShift))
}

const (
	RegisterDinmodeFieldDin1modeShift = 2
	RegisterDinmodeFieldDin1modeMask  = 0xc
)

// GetDin1mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin1modeMask) >> RegisterDinmodeFieldDin1modeShift)
}

// SetDin1mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin1modeMask)|(uint32(value)<<RegisterDinmodeFieldDin1modeShift))
}

const (
	RegisterDinmodeFieldDin2modeShift = 4
	RegisterDinmodeFieldDin2modeMask  = 0x30
)

// GetDin2mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin2modeMask) >> RegisterDinmodeFieldDin2modeShift)
}

// SetDin2mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin2modeMask)|(uint32(value)<<RegisterDinmodeFieldDin2modeShift))
}

const (
	RegisterDinmodeFieldDin3modeShift = 6
	RegisterDinmodeFieldDin3modeMask  = 0xc0
)

// GetDin3mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin3modeMask) >> RegisterDinmodeFieldDin3modeShift)
}

// SetDin3mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin3modeMask)|(uint32(value)<<RegisterDinmodeFieldDin3modeShift))
}

const (
	RegisterDinmodeFieldDin4modeShift = 8
	RegisterDinmodeFieldDin4modeMask  = 0x300
)

// GetDin4mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin4modeMask) >> RegisterDinmodeFieldDin4modeShift)
}

// SetDin4mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin4modeMask)|(uint32(value)<<RegisterDinmodeFieldDin4modeShift))
}

const (
	RegisterDinmodeFieldDin5modeShift = 10
	RegisterDinmodeFieldDin5modeMask  = 0xc00
)

// GetDin5mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin5modeMask) >> RegisterDinmodeFieldDin5modeShift)
}

// SetDin5mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin5modeMask)|(uint32(value)<<RegisterDinmodeFieldDin5modeShift))
}

const (
	RegisterDinmodeFieldDin6modeShift = 12
	RegisterDinmodeFieldDin6modeMask  = 0x3000
)

// GetDin6mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin6modeMask) >> RegisterDinmodeFieldDin6modeShift)
}

// SetDin6mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin6modeMask)|(uint32(value)<<RegisterDinmodeFieldDin6modeShift))
}

const (
	RegisterDinmodeFieldDin7modeShift = 14
	RegisterDinmodeFieldDin7modeMask  = 0xc000
)

// GetDin7mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetDin7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin7modeMask) >> RegisterDinmodeFieldDin7modeShift)
}

// SetDin7mode the input signals are delayed by SPI module clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the spi_clk. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetDin7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin7modeMask)|(uint32(value)<<RegisterDinmodeFieldDin7modeShift))
}

const (
	RegisterDinmodeFieldTiminghclkactiveShift = 16
	RegisterDinmodeFieldTiminghclkactiveMask  = 0x10000
)

// GetTiminghclkactive 1:enable hclk in SPI input timing module. 0: disable it. Can be configured in CONF state.
func (r *RegisterDinmodeType) GetTiminghclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldTiminghclkactiveMask) != 0
}

// SetTiminghclkactive 1:enable hclk in SPI input timing module. 0: disable it. Can be configured in CONF state.
func (r *RegisterDinmodeType) SetTiminghclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDinmodeFieldTiminghclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldTiminghclkactiveMask)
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

// GetDin0num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin0numMask) >> RegisterDinnumFieldDin0numShift)
}

// SetDin0num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin0numMask)|(uint32(value)<<RegisterDinnumFieldDin0numShift))
}

const (
	RegisterDinnumFieldDin1numShift = 2
	RegisterDinnumFieldDin1numMask  = 0xc
)

// GetDin1num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin1numMask) >> RegisterDinnumFieldDin1numShift)
}

// SetDin1num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin1numMask)|(uint32(value)<<RegisterDinnumFieldDin1numShift))
}

const (
	RegisterDinnumFieldDin2numShift = 4
	RegisterDinnumFieldDin2numMask  = 0x30
)

// GetDin2num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin2numMask) >> RegisterDinnumFieldDin2numShift)
}

// SetDin2num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin2numMask)|(uint32(value)<<RegisterDinnumFieldDin2numShift))
}

const (
	RegisterDinnumFieldDin3numShift = 6
	RegisterDinnumFieldDin3numMask  = 0xc0
)

// GetDin3num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin3numMask) >> RegisterDinnumFieldDin3numShift)
}

// SetDin3num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin3numMask)|(uint32(value)<<RegisterDinnumFieldDin3numShift))
}

const (
	RegisterDinnumFieldDin4numShift = 8
	RegisterDinnumFieldDin4numMask  = 0x300
)

// GetDin4num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin4num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin4numMask) >> RegisterDinnumFieldDin4numShift)
}

// SetDin4num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin4num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin4numMask)|(uint32(value)<<RegisterDinnumFieldDin4numShift))
}

const (
	RegisterDinnumFieldDin5numShift = 10
	RegisterDinnumFieldDin5numMask  = 0xc00
)

// GetDin5num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin5num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin5numMask) >> RegisterDinnumFieldDin5numShift)
}

// SetDin5num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin5num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin5numMask)|(uint32(value)<<RegisterDinnumFieldDin5numShift))
}

const (
	RegisterDinnumFieldDin6numShift = 12
	RegisterDinnumFieldDin6numMask  = 0x3000
)

// GetDin6num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin6num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin6numMask) >> RegisterDinnumFieldDin6numShift)
}

// SetDin6num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) SetDin6num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin6numMask)|(uint32(value)<<RegisterDinnumFieldDin6numShift))
}

const (
	RegisterDinnumFieldDin7numShift = 14
	RegisterDinnumFieldDin7numMask  = 0xc000
)

// GetDin7num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
func (r *RegisterDinnumType) GetDin7num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin7numMask) >> RegisterDinnumFieldDin7numShift)
}

// SetDin7num the input signals are delayed by SPI module clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,... Can be configured in CONF state.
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
	RegisterDoutmodeFieldDout0modeMask  = 0x1
)

// GetDout0mode The output signal 0 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout0mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout0modeMask) != 0
}

// SetDout0mode The output signal 0 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout0mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout0modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout0modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout1modeShift = 1
	RegisterDoutmodeFieldDout1modeMask  = 0x2
)

// GetDout1mode The output signal 1 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout1mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout1modeMask) != 0
}

// SetDout1mode The output signal 1 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout1mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout1modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout1modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout2modeShift = 2
	RegisterDoutmodeFieldDout2modeMask  = 0x4
)

// GetDout2mode The output signal 2 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout2mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout2modeMask) != 0
}

// SetDout2mode The output signal 2 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout2mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout2modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout2modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout3modeShift = 3
	RegisterDoutmodeFieldDout3modeMask  = 0x8
)

// GetDout3mode The output signal 3 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout3mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout3modeMask) != 0
}

// SetDout3mode The output signal 3 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout3mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout3modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout3modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout4modeShift = 4
	RegisterDoutmodeFieldDout4modeMask  = 0x10
)

// GetDout4mode The output signal 4 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout4mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout4modeMask) != 0
}

// SetDout4mode The output signal 4 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout4mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout4modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout4modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout5modeShift = 5
	RegisterDoutmodeFieldDout5modeMask  = 0x20
)

// GetDout5mode The output signal 5 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout5mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout5modeMask) != 0
}

// SetDout5mode The output signal 5 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout5mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout5modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout5modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout6modeShift = 6
	RegisterDoutmodeFieldDout6modeMask  = 0x40
)

// GetDout6mode The output signal 6 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout6mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout6modeMask) != 0
}

// SetDout6mode The output signal 6 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout6mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout6modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout6modeMask)
	}
}

const (
	RegisterDoutmodeFieldDout7modeShift = 7
	RegisterDoutmodeFieldDout7modeMask  = 0x80
)

// GetDout7mode The output signal 7 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDout7mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout7modeMask) != 0
}

// SetDout7mode The output signal 7 is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDout7mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout7modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout7modeMask)
	}
}

const (
	RegisterDoutmodeFieldDdqsmodeShift = 8
	RegisterDoutmodeFieldDdqsmodeMask  = 0x100
)

// GetDdqsmode The output signal SPI_DQS is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) GetDdqsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDdqsmodeMask) != 0
}

// SetDdqsmode The output signal SPI_DQS is delayed by the SPI module clock, 0: output without delayed, 1: output delay for a SPI module clock cycle at its negative edge. Can be configured in CONF state.
func (r *RegisterDoutmodeType) SetDdqsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDdqsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDdqsmodeMask)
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
	RegisterDmaconfFieldDmaoutfifoemptyShift = 0
	RegisterDmaconfFieldDmaoutfifoemptyMask  = 0x1
)

// GetDmaoutfifoempty Records the status of DMA TX FIFO. 1: DMA TX FIFO is not ready for sending data. 0: DMA TX FIFO is ready for sending data.
func (r *RegisterDmaconfType) GetDmaoutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmaoutfifoemptyMask) != 0
}

const (
	RegisterDmaconfFieldDmainfifofullShift = 1
	RegisterDmaconfFieldDmainfifofullMask  = 0x2
)

// GetDmainfifofull Records the status of DMA RX FIFO. 1: DMA RX FIFO is not ready for receiving data. 0: DMA RX FIFO is ready for receiving data.
func (r *RegisterDmaconfType) GetDmainfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmainfifofullMask) != 0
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

// GetSlvrxsegtransclren 1: spi_dma_infifo_full_vld is cleared by spi slave cmd 5. 0: spi_dma_infifo_full_vld is cleared by spi_trans_done.
func (r *RegisterDmaconfType) GetSlvrxsegtransclren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldSlvrxsegtransclrenMask) != 0
}

// SetSlvrxsegtransclren 1: spi_dma_infifo_full_vld is cleared by spi slave cmd 5. 0: spi_dma_infifo_full_vld is cleared by spi_trans_done.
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

// GetSlvtxsegtransclren 1: spi_dma_outfifo_empty_vld is cleared by spi slave cmd 6. 0: spi_dma_outfifo_empty_vld is cleared by spi_trans_done.
func (r *RegisterDmaconfType) GetSlvtxsegtransclren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldSlvtxsegtransclrenMask) != 0
}

// SetSlvtxsegtransclren 1: spi_dma_outfifo_empty_vld is cleared by spi slave cmd 6. 0: spi_dma_outfifo_empty_vld is cleared by spi_trans_done.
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

// GetRxeofen 1: spi_dma_inlink_eof is set when the number of dma pushed data bytes is equal to the value of spi_slv/mst_dma_rd_bytelen[19:0] in spi dma transition. 0: spi_dma_inlink_eof is set by spi_trans_done in non-seg-trans or spi_dma_seg_trans_done in seg-trans.
func (r *RegisterDmaconfType) GetRxeofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldRxeofenMask) != 0
}

// SetRxeofen 1: spi_dma_inlink_eof is set when the number of dma pushed data bytes is equal to the value of spi_slv/mst_dma_rd_bytelen[19:0] in spi dma transition. 0: spi_dma_inlink_eof is set by spi_trans_done in non-seg-trans or spi_dma_seg_trans_done in seg-trans.
func (r *RegisterDmaconfType) SetRxeofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldRxeofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldRxeofenMask)
	}
}

const (
	RegisterDmaconfFieldDmarxenaShift = 27
	RegisterDmaconfFieldDmarxenaMask  = 0x8000000
)

// GetDmarxena Set this bit to enable SPI DMA controlled receive data mode.
func (r *RegisterDmaconfType) GetDmarxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmarxenaMask) != 0
}

// SetDmarxena Set this bit to enable SPI DMA controlled receive data mode.
func (r *RegisterDmaconfType) SetDmarxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmarxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmarxenaMask)
	}
}

const (
	RegisterDmaconfFieldDmatxenaShift = 28
	RegisterDmaconfFieldDmatxenaMask  = 0x10000000
)

// GetDmatxena Set this bit to enable SPI DMA controlled send data mode.
func (r *RegisterDmaconfType) GetDmatxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldDmatxenaMask) != 0
}

// SetDmatxena Set this bit to enable SPI DMA controlled send data mode.
func (r *RegisterDmaconfType) SetDmatxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmatxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmatxenaMask)
	}
}

const (
	RegisterDmaconfFieldRxafiforstShift = 29
	RegisterDmaconfFieldRxafiforstMask  = 0x20000000
)

// SetRxafiforst Set this bit to reset RX AFIFO, which is used to receive data in SPI master and slave mode transfer.
func (r *RegisterDmaconfType) SetRxafiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldRxafiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldRxafiforstMask)
	}
}

const (
	RegisterDmaconfFieldBufafiforstShift = 30
	RegisterDmaconfFieldBufafiforstMask  = 0x40000000
)

// SetBufafiforst Set this bit to reset BUF TX AFIFO, which is used send data out in SPI slave CPU controlled mode transfer and master mode transfer.
func (r *RegisterDmaconfType) SetBufafiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldBufafiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldBufafiforstMask)
	}
}

const (
	RegisterDmaconfFieldDmaafiforstShift = 31
	RegisterDmaconfFieldDmaafiforstMask  = 0x80000000
)

// SetDmaafiforst Set this bit to reset DMA TX AFIFO, which is used to send data out in SPI slave DMA controlled mode transfer.
func (r *RegisterDmaconfType) SetDmaafiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldDmaafiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldDmaafiforstMask)
	}
}

// RegisterDmaintenaType SPI interrupt enable register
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
	RegisterDmaintenaFieldDmainfifofullerrintenaShift = 0
	RegisterDmaintenaFieldDmainfifofullerrintenaMask  = 0x1
)

// GetDmainfifofullerrintena The enable bit for SPI_DMA_INFIFO_FULL_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetDmainfifofullerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldDmainfifofullerrintenaMask) != 0
}

// SetDmainfifofullerrintena The enable bit for SPI_DMA_INFIFO_FULL_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetDmainfifofullerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldDmainfifofullerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldDmainfifofullerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldDmaoutfifoemptyerrintenaShift = 1
	RegisterDmaintenaFieldDmaoutfifoemptyerrintenaMask  = 0x2
)

// GetDmaoutfifoemptyerrintena The enable bit for SPI_DMA_OUTFIFO_EMPTY_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetDmaoutfifoemptyerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldDmaoutfifoemptyerrintenaMask) != 0
}

// SetDmaoutfifoemptyerrintena The enable bit for SPI_DMA_OUTFIFO_EMPTY_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetDmaoutfifoemptyerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldDmaoutfifoemptyerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldDmaoutfifoemptyerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvexqpiintenaShift = 2
	RegisterDmaintenaFieldSlvexqpiintenaMask  = 0x4
)

// GetSlvexqpiintena The enable bit for SPI slave Ex_QPI interrupt.
func (r *RegisterDmaintenaType) GetSlvexqpiintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvexqpiintenaMask) != 0
}

// SetSlvexqpiintena The enable bit for SPI slave Ex_QPI interrupt.
func (r *RegisterDmaintenaType) SetSlvexqpiintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvexqpiintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvexqpiintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvenqpiintenaShift = 3
	RegisterDmaintenaFieldSlvenqpiintenaMask  = 0x8
)

// GetSlvenqpiintena The enable bit for SPI slave En_QPI interrupt.
func (r *RegisterDmaintenaType) GetSlvenqpiintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvenqpiintenaMask) != 0
}

// SetSlvenqpiintena The enable bit for SPI slave En_QPI interrupt.
func (r *RegisterDmaintenaType) SetSlvenqpiintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvenqpiintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvenqpiintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmd7intenaShift = 4
	RegisterDmaintenaFieldSlvcmd7intenaMask  = 0x10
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
	RegisterDmaintenaFieldSlvcmd8intenaShift = 5
	RegisterDmaintenaFieldSlvcmd8intenaMask  = 0x20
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
	RegisterDmaintenaFieldSlvcmd9intenaShift = 6
	RegisterDmaintenaFieldSlvcmd9intenaMask  = 0x40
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
	RegisterDmaintenaFieldSlvcmdaintenaShift = 7
	RegisterDmaintenaFieldSlvcmdaintenaMask  = 0x80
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

const (
	RegisterDmaintenaFieldSlvrddmadoneintenaShift = 8
	RegisterDmaintenaFieldSlvrddmadoneintenaMask  = 0x100
)

// GetSlvrddmadoneintena The enable bit for SPI_SLV_RD_DMA_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvrddmadoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvrddmadoneintenaMask) != 0
}

// SetSlvrddmadoneintena The enable bit for SPI_SLV_RD_DMA_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvrddmadoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvrddmadoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvrddmadoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvwrdmadoneintenaShift = 9
	RegisterDmaintenaFieldSlvwrdmadoneintenaMask  = 0x200
)

// GetSlvwrdmadoneintena The enable bit for SPI_SLV_WR_DMA_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvwrdmadoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvwrdmadoneintenaMask) != 0
}

// SetSlvwrdmadoneintena The enable bit for SPI_SLV_WR_DMA_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvwrdmadoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvwrdmadoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvwrdmadoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvrdbufdoneintenaShift = 10
	RegisterDmaintenaFieldSlvrdbufdoneintenaMask  = 0x400
)

// GetSlvrdbufdoneintena The enable bit for SPI_SLV_RD_BUF_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvrdbufdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvrdbufdoneintenaMask) != 0
}

// SetSlvrdbufdoneintena The enable bit for SPI_SLV_RD_BUF_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvrdbufdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvrdbufdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvrdbufdoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvwrbufdoneintenaShift = 11
	RegisterDmaintenaFieldSlvwrbufdoneintenaMask  = 0x800
)

// GetSlvwrbufdoneintena The enable bit for SPI_SLV_WR_BUF_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvwrbufdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvwrbufdoneintenaMask) != 0
}

// SetSlvwrbufdoneintena The enable bit for SPI_SLV_WR_BUF_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvwrbufdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvwrbufdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvwrbufdoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldTransdoneintenaShift = 12
	RegisterDmaintenaFieldTransdoneintenaMask  = 0x1000
)

// GetTransdoneintena The enable bit for SPI_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetTransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldTransdoneintenaMask) != 0
}

// SetTransdoneintena The enable bit for SPI_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetTransdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldTransdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldTransdoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldDmasegtransdoneintenaShift = 13
	RegisterDmaintenaFieldDmasegtransdoneintenaMask  = 0x2000
)

// GetDmasegtransdoneintena The enable bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintenaType) GetDmasegtransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldDmasegtransdoneintenaMask) != 0
}

// SetDmasegtransdoneintena The enable bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintenaType) SetDmasegtransdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldDmasegtransdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldDmasegtransdoneintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSegmagicerrintenaShift = 14
	RegisterDmaintenaFieldSegmagicerrintenaMask  = 0x4000
)

// GetSegmagicerrintena The enable bit for SPI_SEG_MAGIC_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetSegmagicerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSegmagicerrintenaMask) != 0
}

// SetSegmagicerrintena The enable bit for SPI_SEG_MAGIC_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetSegmagicerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSegmagicerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSegmagicerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvbufaddrerrintenaShift = 15
	RegisterDmaintenaFieldSlvbufaddrerrintenaMask  = 0x8000
)

// GetSlvbufaddrerrintena The enable bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvbufaddrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvbufaddrerrintenaMask) != 0
}

// SetSlvbufaddrerrintena The enable bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvbufaddrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvbufaddrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvbufaddrerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldSlvcmderrintenaShift = 16
	RegisterDmaintenaFieldSlvcmderrintenaMask  = 0x10000
)

// GetSlvcmderrintena The enable bit for SPI_SLV_CMD_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetSlvcmderrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldSlvcmderrintenaMask) != 0
}

// SetSlvcmderrintena The enable bit for SPI_SLV_CMD_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetSlvcmderrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldSlvcmderrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldSlvcmderrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldMstrxafifowfullerrintenaShift = 17
	RegisterDmaintenaFieldMstrxafifowfullerrintenaMask  = 0x20000
)

// GetMstrxafifowfullerrintena The enable bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetMstrxafifowfullerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldMstrxafifowfullerrintenaMask) != 0
}

// SetMstrxafifowfullerrintena The enable bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetMstrxafifowfullerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldMstrxafifowfullerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldMstrxafifowfullerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldMsttxafiforemptyerrintenaShift = 18
	RegisterDmaintenaFieldMsttxafiforemptyerrintenaMask  = 0x40000
)

// GetMsttxafiforemptyerrintena The enable bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt.
func (r *RegisterDmaintenaType) GetMsttxafiforemptyerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldMsttxafiforemptyerrintenaMask) != 0
}

// SetMsttxafiforemptyerrintena The enable bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt.
func (r *RegisterDmaintenaType) SetMsttxafiforemptyerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldMsttxafiforemptyerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldMsttxafiforemptyerrintenaMask)
	}
}

const (
	RegisterDmaintenaFieldApp2intenaShift = 19
	RegisterDmaintenaFieldApp2intenaMask  = 0x80000
)

// GetApp2intena The enable bit for SPI_APP2_INT interrupt.
func (r *RegisterDmaintenaType) GetApp2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldApp2intenaMask) != 0
}

// SetApp2intena The enable bit for SPI_APP2_INT interrupt.
func (r *RegisterDmaintenaType) SetApp2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldApp2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldApp2intenaMask)
	}
}

const (
	RegisterDmaintenaFieldApp1intenaShift = 20
	RegisterDmaintenaFieldApp1intenaMask  = 0x100000
)

// GetApp1intena The enable bit for SPI_APP1_INT interrupt.
func (r *RegisterDmaintenaType) GetApp1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintenaFieldApp1intenaMask) != 0
}

// SetApp1intena The enable bit for SPI_APP1_INT interrupt.
func (r *RegisterDmaintenaType) SetApp1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintenaFieldApp1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintenaFieldApp1intenaMask)
	}
}

// RegisterDmaintclrType SPI interrupt clear register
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
	RegisterDmaintclrFieldDmainfifofullerrintclrShift = 0
	RegisterDmaintclrFieldDmainfifofullerrintclrMask  = 0x1
)

// SetDmainfifofullerrintclr The clear bit for SPI_DMA_INFIFO_FULL_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetDmainfifofullerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldDmainfifofullerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldDmainfifofullerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldDmaoutfifoemptyerrintclrShift = 1
	RegisterDmaintclrFieldDmaoutfifoemptyerrintclrMask  = 0x2
)

// SetDmaoutfifoemptyerrintclr The clear bit for SPI_DMA_OUTFIFO_EMPTY_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetDmaoutfifoemptyerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldDmaoutfifoemptyerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldDmaoutfifoemptyerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvexqpiintclrShift = 2
	RegisterDmaintclrFieldSlvexqpiintclrMask  = 0x4
)

// SetSlvexqpiintclr The clear bit for SPI slave Ex_QPI interrupt.
func (r *RegisterDmaintclrType) SetSlvexqpiintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvexqpiintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvexqpiintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvenqpiintclrShift = 3
	RegisterDmaintclrFieldSlvenqpiintclrMask  = 0x8
)

// SetSlvenqpiintclr The clear bit for SPI slave En_QPI interrupt.
func (r *RegisterDmaintclrType) SetSlvenqpiintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvenqpiintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvenqpiintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd7intclrShift = 4
	RegisterDmaintclrFieldSlvcmd7intclrMask  = 0x10
)

// SetSlvcmd7intclr The clear bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd7intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd8intclrShift = 5
	RegisterDmaintclrFieldSlvcmd8intclrMask  = 0x20
)

// SetSlvcmd8intclr The clear bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd8intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd8intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd8intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmd9intclrShift = 6
	RegisterDmaintclrFieldSlvcmd9intclrMask  = 0x40
)

// SetSlvcmd9intclr The clear bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintclrType) SetSlvcmd9intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmd9intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmd9intclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmdaintclrShift = 7
	RegisterDmaintclrFieldSlvcmdaintclrMask  = 0x80
)

// SetSlvcmdaintclr The clear bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintclrType) SetSlvcmdaintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmdaintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmdaintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvrddmadoneintclrShift = 8
	RegisterDmaintclrFieldSlvrddmadoneintclrMask  = 0x100
)

// SetSlvrddmadoneintclr The clear bit for SPI_SLV_RD_DMA_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvrddmadoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvrddmadoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvrddmadoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvwrdmadoneintclrShift = 9
	RegisterDmaintclrFieldSlvwrdmadoneintclrMask  = 0x200
)

// SetSlvwrdmadoneintclr The clear bit for SPI_SLV_WR_DMA_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvwrdmadoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvwrdmadoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvwrdmadoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvrdbufdoneintclrShift = 10
	RegisterDmaintclrFieldSlvrdbufdoneintclrMask  = 0x400
)

// SetSlvrdbufdoneintclr The clear bit for SPI_SLV_RD_BUF_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvrdbufdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvrdbufdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvrdbufdoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvwrbufdoneintclrShift = 11
	RegisterDmaintclrFieldSlvwrbufdoneintclrMask  = 0x800
)

// SetSlvwrbufdoneintclr The clear bit for SPI_SLV_WR_BUF_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvwrbufdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvwrbufdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvwrbufdoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldTransdoneintclrShift = 12
	RegisterDmaintclrFieldTransdoneintclrMask  = 0x1000
)

// SetTransdoneintclr The clear bit for SPI_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetTransdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldTransdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldTransdoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldDmasegtransdoneintclrShift = 13
	RegisterDmaintclrFieldDmasegtransdoneintclrMask  = 0x2000
)

// SetDmasegtransdoneintclr The clear bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintclrType) SetDmasegtransdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldDmasegtransdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldDmasegtransdoneintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSegmagicerrintclrShift = 14
	RegisterDmaintclrFieldSegmagicerrintclrMask  = 0x4000
)

// SetSegmagicerrintclr The clear bit for SPI_SEG_MAGIC_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetSegmagicerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSegmagicerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSegmagicerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvbufaddrerrintclrShift = 15
	RegisterDmaintclrFieldSlvbufaddrerrintclrMask  = 0x8000
)

// SetSlvbufaddrerrintclr The clear bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvbufaddrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvbufaddrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvbufaddrerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldSlvcmderrintclrShift = 16
	RegisterDmaintclrFieldSlvcmderrintclrMask  = 0x10000
)

// SetSlvcmderrintclr The clear bit for SPI_SLV_CMD_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetSlvcmderrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldSlvcmderrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldSlvcmderrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldMstrxafifowfullerrintclrShift = 17
	RegisterDmaintclrFieldMstrxafifowfullerrintclrMask  = 0x20000
)

// SetMstrxafifowfullerrintclr The clear bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetMstrxafifowfullerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldMstrxafifowfullerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldMstrxafifowfullerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldMsttxafiforemptyerrintclrShift = 18
	RegisterDmaintclrFieldMsttxafiforemptyerrintclrMask  = 0x40000
)

// SetMsttxafiforemptyerrintclr The clear bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt.
func (r *RegisterDmaintclrType) SetMsttxafiforemptyerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldMsttxafiforemptyerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldMsttxafiforemptyerrintclrMask)
	}
}

const (
	RegisterDmaintclrFieldApp2intclrShift = 19
	RegisterDmaintclrFieldApp2intclrMask  = 0x80000
)

// SetApp2intclr The clear bit for SPI_APP2_INT interrupt.
func (r *RegisterDmaintclrType) SetApp2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldApp2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldApp2intclrMask)
	}
}

const (
	RegisterDmaintclrFieldApp1intclrShift = 20
	RegisterDmaintclrFieldApp1intclrMask  = 0x100000
)

// SetApp1intclr The clear bit for SPI_APP1_INT interrupt.
func (r *RegisterDmaintclrType) SetApp1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintclrFieldApp1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintclrFieldApp1intclrMask)
	}
}

// RegisterDmaintrawType SPI interrupt raw register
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
	RegisterDmaintrawFieldDmainfifofullerrintrawShift = 0
	RegisterDmaintrawFieldDmainfifofullerrintrawMask  = 0x1
)

// GetDmainfifofullerrintraw 1: The current data rate of DMA Rx is smaller than that of SPI, which will lose the receive data. 0: Others.
func (r *RegisterDmaintrawType) GetDmainfifofullerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldDmainfifofullerrintrawMask) != 0
}

// SetDmainfifofullerrintraw 1: The current data rate of DMA Rx is smaller than that of SPI, which will lose the receive data. 0: Others.
func (r *RegisterDmaintrawType) SetDmainfifofullerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldDmainfifofullerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldDmainfifofullerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldDmaoutfifoemptyerrintrawShift = 1
	RegisterDmaintrawFieldDmaoutfifoemptyerrintrawMask  = 0x2
)

// GetDmaoutfifoemptyerrintraw 1: The current data rate of DMA TX is smaller than that of SPI. SPI will stop in master mode and send out all 0 in slave mode. 0: Others.
func (r *RegisterDmaintrawType) GetDmaoutfifoemptyerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldDmaoutfifoemptyerrintrawMask) != 0
}

// SetDmaoutfifoemptyerrintraw 1: The current data rate of DMA TX is smaller than that of SPI. SPI will stop in master mode and send out all 0 in slave mode. 0: Others.
func (r *RegisterDmaintrawType) SetDmaoutfifoemptyerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldDmaoutfifoemptyerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldDmaoutfifoemptyerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvexqpiintrawShift = 2
	RegisterDmaintrawFieldSlvexqpiintrawMask  = 0x4
)

// GetSlvexqpiintraw The raw bit for SPI slave Ex_QPI interrupt. 1: SPI slave mode Ex_QPI transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvexqpiintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvexqpiintrawMask) != 0
}

// SetSlvexqpiintraw The raw bit for SPI slave Ex_QPI interrupt. 1: SPI slave mode Ex_QPI transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvexqpiintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvexqpiintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvexqpiintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvenqpiintrawShift = 3
	RegisterDmaintrawFieldSlvenqpiintrawMask  = 0x8
)

// GetSlvenqpiintraw The raw bit for SPI slave En_QPI interrupt. 1: SPI slave mode En_QPI transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvenqpiintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvenqpiintrawMask) != 0
}

// SetSlvenqpiintraw The raw bit for SPI slave En_QPI interrupt. 1: SPI slave mode En_QPI transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvenqpiintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvenqpiintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvenqpiintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd7intrawShift = 4
	RegisterDmaintrawFieldSlvcmd7intrawMask  = 0x10
)

// GetSlvcmd7intraw The raw bit for SPI slave CMD7 interrupt. 1: SPI slave mode CMD7 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvcmd7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd7intrawMask) != 0
}

// SetSlvcmd7intraw The raw bit for SPI slave CMD7 interrupt. 1: SPI slave mode CMD7 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvcmd7intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd7intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd7intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd8intrawShift = 5
	RegisterDmaintrawFieldSlvcmd8intrawMask  = 0x20
)

// GetSlvcmd8intraw The raw bit for SPI slave CMD8 interrupt. 1: SPI slave mode CMD8 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvcmd8intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd8intrawMask) != 0
}

// SetSlvcmd8intraw The raw bit for SPI slave CMD8 interrupt. 1: SPI slave mode CMD8 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvcmd8intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd8intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd8intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmd9intrawShift = 6
	RegisterDmaintrawFieldSlvcmd9intrawMask  = 0x40
)

// GetSlvcmd9intraw The raw bit for SPI slave CMD9 interrupt. 1: SPI slave mode CMD9 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvcmd9intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmd9intrawMask) != 0
}

// SetSlvcmd9intraw The raw bit for SPI slave CMD9 interrupt. 1: SPI slave mode CMD9 transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvcmd9intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmd9intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmd9intrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmdaintrawShift = 7
	RegisterDmaintrawFieldSlvcmdaintrawMask  = 0x80
)

// GetSlvcmdaintraw The raw bit for SPI slave CMDA interrupt. 1: SPI slave mode CMDA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvcmdaintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmdaintrawMask) != 0
}

// SetSlvcmdaintraw The raw bit for SPI slave CMDA interrupt. 1: SPI slave mode CMDA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvcmdaintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmdaintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmdaintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvrddmadoneintrawShift = 8
	RegisterDmaintrawFieldSlvrddmadoneintrawMask  = 0x100
)

// GetSlvrddmadoneintraw The raw bit for SPI_SLV_RD_DMA_DONE_INT interrupt. 1: SPI slave mode Rd_DMA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvrddmadoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvrddmadoneintrawMask) != 0
}

// SetSlvrddmadoneintraw The raw bit for SPI_SLV_RD_DMA_DONE_INT interrupt. 1: SPI slave mode Rd_DMA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvrddmadoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvrddmadoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvrddmadoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvwrdmadoneintrawShift = 9
	RegisterDmaintrawFieldSlvwrdmadoneintrawMask  = 0x200
)

// GetSlvwrdmadoneintraw The raw bit for SPI_SLV_WR_DMA_DONE_INT interrupt. 1: SPI slave mode Wr_DMA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvwrdmadoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvwrdmadoneintrawMask) != 0
}

// SetSlvwrdmadoneintraw The raw bit for SPI_SLV_WR_DMA_DONE_INT interrupt. 1: SPI slave mode Wr_DMA transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvwrdmadoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvwrdmadoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvwrdmadoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvrdbufdoneintrawShift = 10
	RegisterDmaintrawFieldSlvrdbufdoneintrawMask  = 0x400
)

// GetSlvrdbufdoneintraw The raw bit for SPI_SLV_RD_BUF_DONE_INT interrupt. 1: SPI slave mode Rd_BUF transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvrdbufdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvrdbufdoneintrawMask) != 0
}

// SetSlvrdbufdoneintraw The raw bit for SPI_SLV_RD_BUF_DONE_INT interrupt. 1: SPI slave mode Rd_BUF transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvrdbufdoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvrdbufdoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvrdbufdoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvwrbufdoneintrawShift = 11
	RegisterDmaintrawFieldSlvwrbufdoneintrawMask  = 0x800
)

// GetSlvwrbufdoneintraw The raw bit for SPI_SLV_WR_BUF_DONE_INT interrupt. 1: SPI slave mode Wr_BUF transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) GetSlvwrbufdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvwrbufdoneintrawMask) != 0
}

// SetSlvwrbufdoneintraw The raw bit for SPI_SLV_WR_BUF_DONE_INT interrupt. 1: SPI slave mode Wr_BUF transmission is ended. 0: Others.
func (r *RegisterDmaintrawType) SetSlvwrbufdoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvwrbufdoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvwrbufdoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldTransdoneintrawShift = 12
	RegisterDmaintrawFieldTransdoneintrawMask  = 0x1000
)

// GetTransdoneintraw The raw bit for SPI_TRANS_DONE_INT interrupt. 1: SPI master mode transmission is ended. 0: others.
func (r *RegisterDmaintrawType) GetTransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldTransdoneintrawMask) != 0
}

// SetTransdoneintraw The raw bit for SPI_TRANS_DONE_INT interrupt. 1: SPI master mode transmission is ended. 0: others.
func (r *RegisterDmaintrawType) SetTransdoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldTransdoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldTransdoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldDmasegtransdoneintrawShift = 13
	RegisterDmaintrawFieldDmasegtransdoneintrawMask  = 0x2000
)

// GetDmasegtransdoneintraw The raw bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt. 1: spi master DMA full-duplex/half-duplex seg-conf-trans ends or slave half-duplex seg-trans ends. And data has been pushed to corresponding memory. 0: seg-conf-trans or seg-trans is not ended or not occurred.
func (r *RegisterDmaintrawType) GetDmasegtransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldDmasegtransdoneintrawMask) != 0
}

// SetDmasegtransdoneintraw The raw bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt. 1: spi master DMA full-duplex/half-duplex seg-conf-trans ends or slave half-duplex seg-trans ends. And data has been pushed to corresponding memory. 0: seg-conf-trans or seg-trans is not ended or not occurred.
func (r *RegisterDmaintrawType) SetDmasegtransdoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldDmasegtransdoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldDmasegtransdoneintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSegmagicerrintrawShift = 14
	RegisterDmaintrawFieldSegmagicerrintrawMask  = 0x4000
)

// GetSegmagicerrintraw The raw bit for SPI_SEG_MAGIC_ERR_INT interrupt. 1: The magic value in CONF buffer is error in the DMA seg-conf-trans. 0: others.
func (r *RegisterDmaintrawType) GetSegmagicerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSegmagicerrintrawMask) != 0
}

// SetSegmagicerrintraw The raw bit for SPI_SEG_MAGIC_ERR_INT interrupt. 1: The magic value in CONF buffer is error in the DMA seg-conf-trans. 0: others.
func (r *RegisterDmaintrawType) SetSegmagicerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSegmagicerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSegmagicerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvbufaddrerrintrawShift = 15
	RegisterDmaintrawFieldSlvbufaddrerrintrawMask  = 0x8000
)

// GetSlvbufaddrerrintraw The raw bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt. 1: The accessing data address of the current SPI slave mode CPU controlled FD, Wr_BUF or Rd_BUF transmission is bigger than 63. 0: Others.
func (r *RegisterDmaintrawType) GetSlvbufaddrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvbufaddrerrintrawMask) != 0
}

// SetSlvbufaddrerrintraw The raw bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt. 1: The accessing data address of the current SPI slave mode CPU controlled FD, Wr_BUF or Rd_BUF transmission is bigger than 63. 0: Others.
func (r *RegisterDmaintrawType) SetSlvbufaddrerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvbufaddrerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvbufaddrerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldSlvcmderrintrawShift = 16
	RegisterDmaintrawFieldSlvcmderrintrawMask  = 0x10000
)

// GetSlvcmderrintraw The raw bit for SPI_SLV_CMD_ERR_INT interrupt. 1: The slave command value in the current SPI slave HD mode transmission is not supported. 0: Others.
func (r *RegisterDmaintrawType) GetSlvcmderrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldSlvcmderrintrawMask) != 0
}

// SetSlvcmderrintraw The raw bit for SPI_SLV_CMD_ERR_INT interrupt. 1: The slave command value in the current SPI slave HD mode transmission is not supported. 0: Others.
func (r *RegisterDmaintrawType) SetSlvcmderrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldSlvcmderrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldSlvcmderrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldMstrxafifowfullerrintrawShift = 17
	RegisterDmaintrawFieldMstrxafifowfullerrintrawMask  = 0x20000
)

// GetMstrxafifowfullerrintraw The raw bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt. 1: There is a RX AFIFO write-full error when SPI inputs data in master mode. 0: Others.
func (r *RegisterDmaintrawType) GetMstrxafifowfullerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldMstrxafifowfullerrintrawMask) != 0
}

// SetMstrxafifowfullerrintraw The raw bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt. 1: There is a RX AFIFO write-full error when SPI inputs data in master mode. 0: Others.
func (r *RegisterDmaintrawType) SetMstrxafifowfullerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldMstrxafifowfullerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldMstrxafifowfullerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldMsttxafiforemptyerrintrawShift = 18
	RegisterDmaintrawFieldMsttxafiforemptyerrintrawMask  = 0x40000
)

// GetMsttxafiforemptyerrintraw The raw bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt. 1: There is a TX BUF AFIFO read-empty error when SPI outputs data in master mode. 0: Others.
func (r *RegisterDmaintrawType) GetMsttxafiforemptyerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldMsttxafiforemptyerrintrawMask) != 0
}

// SetMsttxafiforemptyerrintraw The raw bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt. 1: There is a TX BUF AFIFO read-empty error when SPI outputs data in master mode. 0: Others.
func (r *RegisterDmaintrawType) SetMsttxafiforemptyerrintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldMsttxafiforemptyerrintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldMsttxafiforemptyerrintrawMask)
	}
}

const (
	RegisterDmaintrawFieldApp2intrawShift = 19
	RegisterDmaintrawFieldApp2intrawMask  = 0x80000
)

// GetApp2intraw The raw bit for SPI_APP2_INT interrupt. The value is only controlled by software.
func (r *RegisterDmaintrawType) GetApp2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldApp2intrawMask) != 0
}

// SetApp2intraw The raw bit for SPI_APP2_INT interrupt. The value is only controlled by software.
func (r *RegisterDmaintrawType) SetApp2intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldApp2intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldApp2intrawMask)
	}
}

const (
	RegisterDmaintrawFieldApp1intrawShift = 20
	RegisterDmaintrawFieldApp1intrawMask  = 0x100000
)

// GetApp1intraw The raw bit for SPI_APP1_INT interrupt. The value is only controlled by software.
func (r *RegisterDmaintrawType) GetApp1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintrawFieldApp1intrawMask) != 0
}

// SetApp1intraw The raw bit for SPI_APP1_INT interrupt. The value is only controlled by software.
func (r *RegisterDmaintrawType) SetApp1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintrawFieldApp1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintrawFieldApp1intrawMask)
	}
}

// RegisterDmaintstType SPI interrupt status register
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
	RegisterDmaintstFieldDmainfifofullerrintstShift = 0
	RegisterDmaintstFieldDmainfifofullerrintstMask  = 0x1
)

// GetDmainfifofullerrintst The status bit for SPI_DMA_INFIFO_FULL_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetDmainfifofullerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldDmainfifofullerrintstMask) != 0
}

const (
	RegisterDmaintstFieldDmaoutfifoemptyerrintstShift = 1
	RegisterDmaintstFieldDmaoutfifoemptyerrintstMask  = 0x2
)

// GetDmaoutfifoemptyerrintst The status bit for SPI_DMA_OUTFIFO_EMPTY_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetDmaoutfifoemptyerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldDmaoutfifoemptyerrintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvexqpiintstShift = 2
	RegisterDmaintstFieldSlvexqpiintstMask  = 0x4
)

// GetSlvexqpiintst The status bit for SPI slave Ex_QPI interrupt.
func (r *RegisterDmaintstType) GetSlvexqpiintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvexqpiintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvenqpiintstShift = 3
	RegisterDmaintstFieldSlvenqpiintstMask  = 0x8
)

// GetSlvenqpiintst The status bit for SPI slave En_QPI interrupt.
func (r *RegisterDmaintstType) GetSlvenqpiintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvenqpiintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmd7intstShift = 4
	RegisterDmaintstFieldSlvcmd7intstMask  = 0x10
)

// GetSlvcmd7intst The status bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd7intstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmd8intstShift = 5
	RegisterDmaintstFieldSlvcmd8intstMask  = 0x20
)

// GetSlvcmd8intst The status bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd8intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd8intstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmd9intstShift = 6
	RegisterDmaintstFieldSlvcmd9intstMask  = 0x40
)

// GetSlvcmd9intst The status bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintstType) GetSlvcmd9intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmd9intstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmdaintstShift = 7
	RegisterDmaintstFieldSlvcmdaintstMask  = 0x80
)

// GetSlvcmdaintst The status bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintstType) GetSlvcmdaintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmdaintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvrddmadoneintstShift = 8
	RegisterDmaintstFieldSlvrddmadoneintstMask  = 0x100
)

// GetSlvrddmadoneintst The status bit for SPI_SLV_RD_DMA_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetSlvrddmadoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvrddmadoneintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvwrdmadoneintstShift = 9
	RegisterDmaintstFieldSlvwrdmadoneintstMask  = 0x200
)

// GetSlvwrdmadoneintst The status bit for SPI_SLV_WR_DMA_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetSlvwrdmadoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvwrdmadoneintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvrdbufdoneintstShift = 10
	RegisterDmaintstFieldSlvrdbufdoneintstMask  = 0x400
)

// GetSlvrdbufdoneintst The status bit for SPI_SLV_RD_BUF_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetSlvrdbufdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvrdbufdoneintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvwrbufdoneintstShift = 11
	RegisterDmaintstFieldSlvwrbufdoneintstMask  = 0x800
)

// GetSlvwrbufdoneintst The status bit for SPI_SLV_WR_BUF_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetSlvwrbufdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvwrbufdoneintstMask) != 0
}

const (
	RegisterDmaintstFieldTransdoneintstShift = 12
	RegisterDmaintstFieldTransdoneintstMask  = 0x1000
)

// GetTransdoneintst The status bit for SPI_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetTransdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldTransdoneintstMask) != 0
}

const (
	RegisterDmaintstFieldDmasegtransdoneintstShift = 13
	RegisterDmaintstFieldDmasegtransdoneintstMask  = 0x2000
)

// GetDmasegtransdoneintst The status bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintstType) GetDmasegtransdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldDmasegtransdoneintstMask) != 0
}

const (
	RegisterDmaintstFieldSegmagicerrintstShift = 14
	RegisterDmaintstFieldSegmagicerrintstMask  = 0x4000
)

// GetSegmagicerrintst The status bit for SPI_SEG_MAGIC_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetSegmagicerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSegmagicerrintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvbufaddrerrintstShift = 15
	RegisterDmaintstFieldSlvbufaddrerrintstMask  = 0x8000
)

// GetSlvbufaddrerrintst The status bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetSlvbufaddrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvbufaddrerrintstMask) != 0
}

const (
	RegisterDmaintstFieldSlvcmderrintstShift = 16
	RegisterDmaintstFieldSlvcmderrintstMask  = 0x10000
)

// GetSlvcmderrintst The status bit for SPI_SLV_CMD_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetSlvcmderrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldSlvcmderrintstMask) != 0
}

const (
	RegisterDmaintstFieldMstrxafifowfullerrintstShift = 17
	RegisterDmaintstFieldMstrxafifowfullerrintstMask  = 0x20000
)

// GetMstrxafifowfullerrintst The status bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetMstrxafifowfullerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldMstrxafifowfullerrintstMask) != 0
}

const (
	RegisterDmaintstFieldMsttxafiforemptyerrintstShift = 18
	RegisterDmaintstFieldMsttxafiforemptyerrintstMask  = 0x40000
)

// GetMsttxafiforemptyerrintst The status bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt.
func (r *RegisterDmaintstType) GetMsttxafiforemptyerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldMsttxafiforemptyerrintstMask) != 0
}

const (
	RegisterDmaintstFieldApp2intstShift = 19
	RegisterDmaintstFieldApp2intstMask  = 0x80000
)

// GetApp2intst The status bit for SPI_APP2_INT interrupt.
func (r *RegisterDmaintstType) GetApp2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldApp2intstMask) != 0
}

const (
	RegisterDmaintstFieldApp1intstShift = 20
	RegisterDmaintstFieldApp1intstMask  = 0x100000
)

// GetApp1intst The status bit for SPI_APP1_INT interrupt.
func (r *RegisterDmaintstType) GetApp1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaintstFieldApp1intstMask) != 0
}

// RegisterDmaintsetType SPI interrupt software set register
type RegisterDmaintsetType uint32

func (r *RegisterDmaintsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaintsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaintsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaintsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaintsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaintsetFieldDmainfifofullerrintsetShift = 0
	RegisterDmaintsetFieldDmainfifofullerrintsetMask  = 0x1
)

// SetDmainfifofullerrintset The software set bit for SPI_DMA_INFIFO_FULL_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetDmainfifofullerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldDmainfifofullerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldDmainfifofullerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldDmaoutfifoemptyerrintsetShift = 1
	RegisterDmaintsetFieldDmaoutfifoemptyerrintsetMask  = 0x2
)

// SetDmaoutfifoemptyerrintset The software set bit for SPI_DMA_OUTFIFO_EMPTY_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetDmaoutfifoemptyerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldDmaoutfifoemptyerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldDmaoutfifoemptyerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvexqpiintsetShift = 2
	RegisterDmaintsetFieldSlvexqpiintsetMask  = 0x4
)

// SetSlvexqpiintset The software set bit for SPI slave Ex_QPI interrupt.
func (r *RegisterDmaintsetType) SetSlvexqpiintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvexqpiintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvexqpiintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvenqpiintsetShift = 3
	RegisterDmaintsetFieldSlvenqpiintsetMask  = 0x8
)

// SetSlvenqpiintset The software set bit for SPI slave En_QPI interrupt.
func (r *RegisterDmaintsetType) SetSlvenqpiintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvenqpiintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvenqpiintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvcmd7intsetShift = 4
	RegisterDmaintsetFieldSlvcmd7intsetMask  = 0x10
)

// SetSlvcmd7intset The software set bit for SPI slave CMD7 interrupt.
func (r *RegisterDmaintsetType) SetSlvcmd7intset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvcmd7intsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvcmd7intsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvcmd8intsetShift = 5
	RegisterDmaintsetFieldSlvcmd8intsetMask  = 0x20
)

// SetSlvcmd8intset The software set bit for SPI slave CMD8 interrupt.
func (r *RegisterDmaintsetType) SetSlvcmd8intset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvcmd8intsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvcmd8intsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvcmd9intsetShift = 6
	RegisterDmaintsetFieldSlvcmd9intsetMask  = 0x40
)

// SetSlvcmd9intset The software set bit for SPI slave CMD9 interrupt.
func (r *RegisterDmaintsetType) SetSlvcmd9intset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvcmd9intsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvcmd9intsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvcmdaintsetShift = 7
	RegisterDmaintsetFieldSlvcmdaintsetMask  = 0x80
)

// SetSlvcmdaintset The software set bit for SPI slave CMDA interrupt.
func (r *RegisterDmaintsetType) SetSlvcmdaintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvcmdaintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvcmdaintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvrddmadoneintsetShift = 8
	RegisterDmaintsetFieldSlvrddmadoneintsetMask  = 0x100
)

// SetSlvrddmadoneintset The software set bit for SPI_SLV_RD_DMA_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvrddmadoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvrddmadoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvrddmadoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvwrdmadoneintsetShift = 9
	RegisterDmaintsetFieldSlvwrdmadoneintsetMask  = 0x200
)

// SetSlvwrdmadoneintset The software set bit for SPI_SLV_WR_DMA_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvwrdmadoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvwrdmadoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvwrdmadoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvrdbufdoneintsetShift = 10
	RegisterDmaintsetFieldSlvrdbufdoneintsetMask  = 0x400
)

// SetSlvrdbufdoneintset The software set bit for SPI_SLV_RD_BUF_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvrdbufdoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvrdbufdoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvrdbufdoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvwrbufdoneintsetShift = 11
	RegisterDmaintsetFieldSlvwrbufdoneintsetMask  = 0x800
)

// SetSlvwrbufdoneintset The software set bit for SPI_SLV_WR_BUF_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvwrbufdoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvwrbufdoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvwrbufdoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldTransdoneintsetShift = 12
	RegisterDmaintsetFieldTransdoneintsetMask  = 0x1000
)

// SetTransdoneintset The software set bit for SPI_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetTransdoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldTransdoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldTransdoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldDmasegtransdoneintsetShift = 13
	RegisterDmaintsetFieldDmasegtransdoneintsetMask  = 0x2000
)

// SetDmasegtransdoneintset The software set bit for SPI_DMA_SEG_TRANS_DONE_INT interrupt.
func (r *RegisterDmaintsetType) SetDmasegtransdoneintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldDmasegtransdoneintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldDmasegtransdoneintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSegmagicerrintsetShift = 14
	RegisterDmaintsetFieldSegmagicerrintsetMask  = 0x4000
)

// SetSegmagicerrintset The software set bit for SPI_SEG_MAGIC_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetSegmagicerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSegmagicerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSegmagicerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvbufaddrerrintsetShift = 15
	RegisterDmaintsetFieldSlvbufaddrerrintsetMask  = 0x8000
)

// SetSlvbufaddrerrintset The software set bit for SPI_SLV_BUF_ADDR_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvbufaddrerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvbufaddrerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvbufaddrerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldSlvcmderrintsetShift = 16
	RegisterDmaintsetFieldSlvcmderrintsetMask  = 0x10000
)

// SetSlvcmderrintset The software set bit for SPI_SLV_CMD_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetSlvcmderrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldSlvcmderrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldSlvcmderrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldMstrxafifowfullerrintsetShift = 17
	RegisterDmaintsetFieldMstrxafifowfullerrintsetMask  = 0x20000
)

// SetMstrxafifowfullerrintset The software set bit for SPI_MST_RX_AFIFO_WFULL_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetMstrxafifowfullerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldMstrxafifowfullerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldMstrxafifowfullerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldMsttxafiforemptyerrintsetShift = 18
	RegisterDmaintsetFieldMsttxafiforemptyerrintsetMask  = 0x40000
)

// SetMsttxafiforemptyerrintset The software set bit for SPI_MST_TX_AFIFO_REMPTY_ERR_INT interrupt.
func (r *RegisterDmaintsetType) SetMsttxafiforemptyerrintset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldMsttxafiforemptyerrintsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldMsttxafiforemptyerrintsetMask)
	}
}

const (
	RegisterDmaintsetFieldApp2intsetShift = 19
	RegisterDmaintsetFieldApp2intsetMask  = 0x80000
)

// SetApp2intset The software set bit for SPI_APP2_INT interrupt.
func (r *RegisterDmaintsetType) SetApp2intset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldApp2intsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldApp2intsetMask)
	}
}

const (
	RegisterDmaintsetFieldApp1intsetShift = 20
	RegisterDmaintsetFieldApp1intsetMask  = 0x100000
)

// SetApp1intset The software set bit for SPI_APP1_INT interrupt.
func (r *RegisterDmaintsetType) SetApp1intset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaintsetFieldApp1intsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaintsetFieldApp1intsetMask)
	}
}

// RegisterW0Type SPI CPU-controlled buffer0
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

// RegisterW1Type SPI CPU-controlled buffer1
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

// RegisterW2Type SPI CPU-controlled buffer2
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

// RegisterW3Type SPI CPU-controlled buffer3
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

// RegisterW4Type SPI CPU-controlled buffer4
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

// RegisterW5Type SPI CPU-controlled buffer5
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

// RegisterW6Type SPI CPU-controlled buffer6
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

// RegisterW7Type SPI CPU-controlled buffer7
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

// RegisterW8Type SPI CPU-controlled buffer8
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

// RegisterW9Type SPI CPU-controlled buffer9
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

// RegisterW10Type SPI CPU-controlled buffer10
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

// RegisterW11Type SPI CPU-controlled buffer11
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

// RegisterW12Type SPI CPU-controlled buffer12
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

// RegisterW13Type SPI CPU-controlled buffer13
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

// RegisterW14Type SPI CPU-controlled buffer14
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

// RegisterW15Type SPI CPU-controlled buffer15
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
	RegisterSlaveFieldClkmodeShift = 0
	RegisterSlaveFieldClkmodeMask  = 0x3
)

// GetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on. Can be configured in CONF state.
func (r *RegisterSlaveType) GetClkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldClkmodeMask) >> RegisterSlaveFieldClkmodeShift)
}

// SetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on. Can be configured in CONF state.
func (r *RegisterSlaveType) SetClkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldClkmodeMask)|(uint32(value)<<RegisterSlaveFieldClkmodeShift))
}

const (
	RegisterSlaveFieldClkmode13Shift = 2
	RegisterSlaveFieldClkmode13Mask  = 0x4
)

// GetClkmode13 {CPOL, CPHA},1: support spi clk mode 1 and 3, first edge output data B[0]/B[7]. 0: support spi clk mode 0 and 2, first edge output data B[1]/B[6].
func (r *RegisterSlaveType) GetClkmode13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldClkmode13Mask) != 0
}

// SetClkmode13 {CPOL, CPHA},1: support spi clk mode 1 and 3, first edge output data B[0]/B[7]. 0: support spi clk mode 0 and 2, first edge output data B[1]/B[6].
func (r *RegisterSlaveType) SetClkmode13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldClkmode13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldClkmode13Mask)
	}
}

const (
	RegisterSlaveFieldRsckdataoutShift = 3
	RegisterSlaveFieldRsckdataoutMask  = 0x8
)

// GetRsckdataout It saves half a cycle when tsck is the same as rsck. 1: output data at rsck posedge 0: output data at tsck posedge
func (r *RegisterSlaveType) GetRsckdataout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldRsckdataoutMask) != 0
}

// SetRsckdataout It saves half a cycle when tsck is the same as rsck. 1: output data at rsck posedge 0: output data at tsck posedge
func (r *RegisterSlaveType) SetRsckdataout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldRsckdataoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldRsckdataoutMask)
	}
}

const (
	RegisterSlaveFieldSlvrddmabitlenenShift = 8
	RegisterSlaveFieldSlvrddmabitlenenMask  = 0x100
)

// GetSlvrddmabitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-read-slave data length in DMA controlled mode(Rd_DMA). 0: others
func (r *RegisterSlaveType) GetSlvrddmabitlenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvrddmabitlenenMask) != 0
}

// SetSlvrddmabitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-read-slave data length in DMA controlled mode(Rd_DMA). 0: others
func (r *RegisterSlaveType) SetSlvrddmabitlenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvrddmabitlenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvrddmabitlenenMask)
	}
}

const (
	RegisterSlaveFieldSlvwrdmabitlenenShift = 9
	RegisterSlaveFieldSlvwrdmabitlenenMask  = 0x200
)

// GetSlvwrdmabitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-write-to-slave data length in DMA controlled mode(Wr_DMA). 0: others
func (r *RegisterSlaveType) GetSlvwrdmabitlenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrdmabitlenenMask) != 0
}

// SetSlvwrdmabitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-write-to-slave data length in DMA controlled mode(Wr_DMA). 0: others
func (r *RegisterSlaveType) SetSlvwrdmabitlenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrdmabitlenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrdmabitlenenMask)
	}
}

const (
	RegisterSlaveFieldSlvrdbufbitlenenShift = 10
	RegisterSlaveFieldSlvrdbufbitlenenMask  = 0x400
)

// GetSlvrdbufbitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-read-slave data length in CPU controlled mode(Rd_BUF). 0: others
func (r *RegisterSlaveType) GetSlvrdbufbitlenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvrdbufbitlenenMask) != 0
}

// SetSlvrdbufbitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-read-slave data length in CPU controlled mode(Rd_BUF). 0: others
func (r *RegisterSlaveType) SetSlvrdbufbitlenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvrdbufbitlenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvrdbufbitlenenMask)
	}
}

const (
	RegisterSlaveFieldSlvwrbufbitlenenShift = 11
	RegisterSlaveFieldSlvwrbufbitlenenMask  = 0x800
)

// GetSlvwrbufbitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-write-to-slave data length in CPU controlled mode(Wr_BUF). 0: others
func (r *RegisterSlaveType) GetSlvwrbufbitlenen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldSlvwrbufbitlenenMask) != 0
}

// SetSlvwrbufbitlenen 1: SPI_SLV_DATA_BITLEN stores data bit length of master-write-to-slave data length in CPU controlled mode(Wr_BUF). 0: others
func (r *RegisterSlaveType) SetSlvwrbufbitlenen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSlvwrbufbitlenenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSlvwrbufbitlenenMask)
	}
}

const (
	RegisterSlaveFieldDmasegmagicvalueShift = 22
	RegisterSlaveFieldDmasegmagicvalueMask  = 0x3c00000
)

// GetDmasegmagicvalue The magic value of BM table in master DMA seg-trans.
func (r *RegisterSlaveType) GetDmasegmagicvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldDmasegmagicvalueMask) >> RegisterSlaveFieldDmasegmagicvalueShift)
}

// SetDmasegmagicvalue The magic value of BM table in master DMA seg-trans.
func (r *RegisterSlaveType) SetDmasegmagicvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldDmasegmagicvalueMask)|(uint32(value)<<RegisterSlaveFieldDmasegmagicvalueShift))
}

const (
	RegisterSlaveFieldModeShift = 26
	RegisterSlaveFieldModeMask  = 0x4000000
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
	RegisterSlaveFieldSoftresetShift = 27
	RegisterSlaveFieldSoftresetMask  = 0x8000000
)

// SetSoftreset Software reset enable, reset the spi clock line cs line and data lines. Can be configured in CONF state.
func (r *RegisterSlaveType) SetSoftreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldSoftresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldSoftresetMask)
	}
}

const (
	RegisterSlaveFieldUsrconfShift = 28
	RegisterSlaveFieldUsrconfMask  = 0x10000000
)

// GetUsrconf 1: Enable the DMA CONF phase of current seg-trans operation, which means seg-trans will start. 0: This is not seg-trans mode.
func (r *RegisterSlaveType) GetUsrconf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveFieldUsrconfMask) != 0
}

// SetUsrconf 1: Enable the DMA CONF phase of current seg-trans operation, which means seg-trans will start. 0: This is not seg-trans mode.
func (r *RegisterSlaveType) SetUsrconf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveFieldUsrconfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveFieldUsrconfMask)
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
	RegisterSlave1FieldSlvdatabitlenShift = 0
	RegisterSlave1FieldSlvdatabitlenMask  = 0x3ffff
)

// GetSlvdatabitlen The transferred data bit length in SPI slave FD and HD mode.
func (r *RegisterSlave1Type) GetSlvdatabitlen() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvdatabitlenMask) >> RegisterSlave1FieldSlvdatabitlenShift)
}

// SetSlvdatabitlen The transferred data bit length in SPI slave FD and HD mode.
func (r *RegisterSlave1Type) SetSlvdatabitlen(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvdatabitlenMask)|(uint32(value)<<RegisterSlave1FieldSlvdatabitlenShift))
}

const (
	RegisterSlave1FieldSlvlastcommandShift = 18
	RegisterSlave1FieldSlvlastcommandMask  = 0x3fc0000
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
	RegisterSlave1FieldSlvlastaddrShift = 26
	RegisterSlave1FieldSlvlastaddrMask  = 0xfc000000
)

// GetSlvlastaddr In the slave mode it is the value of address.
func (r *RegisterSlave1Type) GetSlvlastaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlave1FieldSlvlastaddrMask) >> RegisterSlave1FieldSlvlastaddrShift)
}

// SetSlvlastaddr In the slave mode it is the value of address.
func (r *RegisterSlave1Type) SetSlvlastaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlave1FieldSlvlastaddrMask)|(uint32(value)<<RegisterSlave1FieldSlvlastaddrShift))
}

// RegisterClkgateType SPI module clock and register clock control
type RegisterClkgateType uint32

func (r *RegisterClkgateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgateFieldClkenShift = 0
	RegisterClkgateFieldClkenMask  = 0x1
)

// GetClken Set this bit to enable clk gate
func (r *RegisterClkgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgateFieldClkenMask) != 0
}

// SetClken Set this bit to enable clk gate
func (r *RegisterClkgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgateFieldClkenMask)
	}
}

const (
	RegisterClkgateFieldMstclkactiveShift = 1
	RegisterClkgateFieldMstclkactiveMask  = 0x2
)

// GetMstclkactive Set this bit to power on the SPI module clock.
func (r *RegisterClkgateType) GetMstclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgateFieldMstclkactiveMask) != 0
}

// SetMstclkactive Set this bit to power on the SPI module clock.
func (r *RegisterClkgateType) SetMstclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgateFieldMstclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgateFieldMstclkactiveMask)
	}
}

const (
	RegisterClkgateFieldMstclkselShift = 2
	RegisterClkgateFieldMstclkselMask  = 0x4
)

// GetMstclksel This bit is used to select SPI module clock source in master mode. 1: PLL_CLK_80M. 0: XTAL CLK.
func (r *RegisterClkgateType) GetMstclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgateFieldMstclkselMask) != 0
}

// SetMstclksel This bit is used to select SPI module clock source in master mode. 1: PLL_CLK_80M. 0: XTAL CLK.
func (r *RegisterClkgateType) SetMstclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgateFieldMstclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgateFieldMstclkselMask)
	}
}

// RegisterDateType Version control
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
