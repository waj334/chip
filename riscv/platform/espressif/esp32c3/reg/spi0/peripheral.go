//go:build riscv && rv32 && rv32imc && esp32c3

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x60003000)))
)

type _spi0 struct {
	_          [8]byte
	Ctrl       RegisterCtrlType
	Ctrl1      RegisterCtrl1Type
	Ctrl2      RegisterCtrl2Type
	Clock      RegisterClockType
	User       RegisterUserType
	User1      RegisterUser1Type
	User2      RegisterUser2Type
	_          [8]byte
	Rdstatus   RegisterRdstatusType
	_          [4]byte
	Misc       RegisterMiscType
	_          [4]byte
	Cachefctrl RegisterCachefctrlType
	_          [20]byte
	Fsm        RegisterFsmType
	_          [80]byte
	Timingcali RegisterTimingcaliType
	Dinmode    RegisterDinmodeType
	Dinnum     RegisterDinnumType
	Doutmode   RegisterDoutmodeType
	_          [36]byte
	Clockgate  RegisterClockgateType
	Coreclksel RegisterCoreclkselType
	_          [792]byte
	Date       RegisterDateType
}

// RegisterCtrlType SPI0 control register.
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

// GetFdummyout In the dummy phase the signal level of spi is output by the spi controller.
func (r *RegisterCtrlType) GetFdummyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFdummyoutMask) != 0
}

// SetFdummyout In the dummy phase the signal level of spi is output by the spi controller.
func (r *RegisterCtrlType) SetFdummyout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFdummyoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFdummyoutMask)
	}
}

const (
	RegisterCtrlFieldFcmddualShift = 7
	RegisterCtrlFieldFcmddualMask  = 0x80
)

// GetFcmddual Apply 2 signals during command phase 1:enable 0: disable
func (r *RegisterCtrlType) GetFcmddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmddualMask) != 0
}

// SetFcmddual Apply 2 signals during command phase 1:enable 0: disable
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

// GetFcmdquad Apply 4 signals during command phase 1:enable 0: disable
func (r *RegisterCtrlType) GetFcmdquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFcmdquadMask) != 0
}

// SetFcmdquad Apply 4 signals during command phase 1:enable 0: disable
func (r *RegisterCtrlType) SetFcmdquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFcmdquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFcmdquadMask)
	}
}

const (
	RegisterCtrlFieldFastrdmodeShift = 13
	RegisterCtrlFieldFastrdmodeMask  = 0x2000
)

// GetFastrdmode This bit enable the bits: spi_mem_fread_qio, spi_mem_fread_dio, spi_mem_fread_qout and spi_mem_fread_dout. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFastrdmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFastrdmodeMask) != 0
}

// SetFastrdmode This bit enable the bits: spi_mem_fread_qio, spi_mem_fread_dio, spi_mem_fread_qout and spi_mem_fread_dout. 1: enable 0: disable.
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

// GetFreaddual In the read operations, read-data phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) GetFreaddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFreaddualMask) != 0
}

// SetFreaddual In the read operations, read-data phase apply 2 signals. 1: enable 0: disable.
func (r *RegisterCtrlType) SetFreaddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFreaddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFreaddualMask)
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

// RegisterCtrl1Type SPI0 control1 register.
type RegisterCtrl1Type uint32

func (r *RegisterCtrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrl1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3)&^mask)
}

func (r *RegisterCtrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl1FieldClkmodeShift = 0
	RegisterCtrl1FieldClkmodeMask  = 0x3
)

// GetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on.
func (r *RegisterCtrl1Type) GetClkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldClkmodeMask) >> RegisterCtrl1FieldClkmodeShift)
}

// SetClkmode SPI clock mode bits. 0: SPI clock is off when CS inactive 1: SPI clock is delayed one cycle after CS inactive 2: SPI clock is delayed two cycles after CS inactive 3: SPI clock is alwasy on.
func (r *RegisterCtrl1Type) SetClkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterCtrl1FieldClkmodeShift))
}

const (
	RegisterCtrl1FieldRxfiforstShift = 30
	RegisterCtrl1FieldRxfiforstMask  = 0x40000000
)

// SetRxfiforst SPI0 RX FIFO reset signal.
//
// SetRxfiforst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl1Type) SetRxfiforst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3)|RegisterCtrl1FieldRxfiforstMask)
}

// RegisterCtrl2Type SPI0 control2 register.
type RegisterCtrl2Type uint32

func (r *RegisterCtrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrl2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e0003ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e0003ff)&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl2FieldCssetuptimeShift = 0
	RegisterCtrl2FieldCssetuptimeMask  = 0x1f
)

// GetCssetuptime (cycles-1) of prepare phase by spi clock this bits are combined with spi_mem_cs_setup bit.
func (r *RegisterCtrl2Type) GetCssetuptime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCssetuptimeMask) >> RegisterCtrl2FieldCssetuptimeShift)
}

// SetCssetuptime (cycles-1) of prepare phase by spi clock this bits are combined with spi_mem_cs_setup bit.
func (r *RegisterCtrl2Type) SetCssetuptime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e0003e0)|(uint32(value)<<RegisterCtrl2FieldCssetuptimeShift))
}

const (
	RegisterCtrl2FieldCsholdtimeShift = 5
	RegisterCtrl2FieldCsholdtimeMask  = 0x3e0
)

// GetCsholdtime Spi cs signal is delayed to inactive by spi clock this bits are combined with spi_mem_cs_hold bit.
func (r *RegisterCtrl2Type) GetCsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsholdtimeMask) >> RegisterCtrl2FieldCsholdtimeShift)
}

// SetCsholdtime Spi cs signal is delayed to inactive by spi clock this bits are combined with spi_mem_cs_hold bit.
func (r *RegisterCtrl2Type) SetCsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e00001f)|(uint32(value)<<RegisterCtrl2FieldCsholdtimeShift))
}

const (
	RegisterCtrl2FieldCsholddelayShift = 25
	RegisterCtrl2FieldCsholddelayMask  = 0x7e000000
)

// GetCsholddelay These bits are used to set the minimum CS high time tSHSL between SPI burst transfer when accesses to flash. tSHSL is (SPI_MEM_CS_HOLD_DELAY[5:0] + 1) MSPI core clock cycles.
func (r *RegisterCtrl2Type) GetCsholddelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsholddelayMask) >> RegisterCtrl2FieldCsholddelayShift)
}

// SetCsholddelay These bits are used to set the minimum CS high time tSHSL between SPI burst transfer when accesses to flash. tSHSL is (SPI_MEM_CS_HOLD_DELAY[5:0] + 1) MSPI core clock cycles.
func (r *RegisterCtrl2Type) SetCsholddelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff)|(uint32(value)<<RegisterCtrl2FieldCsholddelayShift))
}

const (
	RegisterCtrl2FieldSyncresetShift = 31
	RegisterCtrl2FieldSyncresetMask  = 0x80000000
)

// SetSyncreset The FSM will be reset.
//
// SetSyncreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl2Type) SetSyncreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e0003ff)|RegisterCtrl2FieldSyncresetMask)
}

// RegisterClockType SPI clock division control register.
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

// GetClkcntl In the master mode it must be equal to spi_mem_clkcnt_N.
func (r *RegisterClockType) GetClkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntlMask) >> RegisterClockFieldClkcntlShift)
}

// SetClkcntl In the master mode it must be equal to spi_mem_clkcnt_N.
func (r *RegisterClockType) SetClkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntlMask)|(uint32(value)<<RegisterClockFieldClkcntlShift))
}

const (
	RegisterClockFieldClkcnthShift = 8
	RegisterClockFieldClkcnthMask  = 0xff00
)

// GetClkcnth In the master mode it must be floor((spi_mem_clkcnt_N+1)/2-1).
func (r *RegisterClockType) GetClkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcnthMask) >> RegisterClockFieldClkcnthShift)
}

// SetClkcnth In the master mode it must be floor((spi_mem_clkcnt_N+1)/2-1).
func (r *RegisterClockType) SetClkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcnthMask)|(uint32(value)<<RegisterClockFieldClkcnthShift))
}

const (
	RegisterClockFieldClkcntnShift = 16
	RegisterClockFieldClkcntnMask  = 0xff0000
)

// GetClkcntn In the master mode it is the divider of spi_mem_clk. So spi_mem_clk frequency is system/(spi_mem_clkcnt_N+1)
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn In the master mode it is the divider of spi_mem_clk. So spi_mem_clk frequency is system/(spi_mem_clkcnt_N+1)
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkequsysclkShift = 31
	RegisterClockFieldClkequsysclkMask  = 0x80000000
)

// GetClkequsysclk Set this bit in 1-division mode.
func (r *RegisterClockType) GetClkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkequsysclkMask) != 0
}

// SetClkequsysclk Set this bit in 1-division mode.
func (r *RegisterClockType) SetClkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockFieldClkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkequsysclkMask)
	}
}

// RegisterUserType SPI0 user register.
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
	RegisterUserFieldCsholdShift = 6
	RegisterUserFieldCsholdMask  = 0x40
)

// GetCshold spi cs keep low when spi is in done phase. 1: enable 0: disable.
func (r *RegisterUserType) GetCshold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCsholdMask) != 0
}

// SetCshold spi cs keep low when spi is in done phase. 1: enable 0: disable.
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

// GetCssetup spi cs is enable when spi is in prepare phase. 1: enable 0: disable.
func (r *RegisterUserType) GetCssetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCssetupMask) != 0
}

// SetCssetup spi cs is enable when spi is in prepare phase. 1: enable 0: disable.
func (r *RegisterUserType) SetCssetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCssetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCssetupMask)
	}
}

const (
	RegisterUserFieldCkoutedgeShift = 9
	RegisterUserFieldCkoutedgeMask  = 0x200
)

// GetCkoutedge the bit combined with spi_mem_mosi_delay_mode bits to set mosi signal delay mode.
func (r *RegisterUserType) GetCkoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCkoutedgeMask) != 0
}

// SetCkoutedge the bit combined with spi_mem_mosi_delay_mode bits to set mosi signal delay mode.
func (r *RegisterUserType) SetCkoutedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUserFieldCkoutedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUserFieldCkoutedgeMask)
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

// RegisterUser1Type SPI0 user1 register.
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

// GetUsrdummycyclelen The length in spi_mem_clk cycles of dummy phase. The register value shall be (cycle_num-1).
func (r *RegisterUser1Type) GetUsrdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUser1FieldUsrdummycyclelenMask) >> RegisterUser1FieldUsrdummycyclelenShift)
}

// SetUsrdummycyclelen The length in spi_mem_clk cycles of dummy phase. The register value shall be (cycle_num-1).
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

// SetUsraddrbitlen The length in bits of address phase. The register value shall be (bit_num-1).
func (r *RegisterUser1Type) SetUsraddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUser1FieldUsraddrbitlenMask)|(uint32(value)<<RegisterUser1FieldUsraddrbitlenShift))
}

// RegisterUser2Type SPI0 user2 register.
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

// RegisterRdstatusType SPI0 read control register.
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
	RegisterRdstatusFieldWbmodeShift = 16
	RegisterRdstatusFieldWbmodeMask  = 0xff0000
)

// GetWbmode Mode bits in the flash fast read mode it is combined with spi_mem_fastrd_mode bit.
func (r *RegisterRdstatusType) GetWbmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldWbmodeMask) >> RegisterRdstatusFieldWbmodeShift)
}

// SetWbmode Mode bits in the flash fast read mode it is combined with spi_mem_fastrd_mode bit.
func (r *RegisterRdstatusType) SetWbmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldWbmodeMask)|(uint32(value)<<RegisterRdstatusFieldWbmodeShift))
}

// RegisterMiscType SPI0 misc register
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
	RegisterMiscFieldTransendShift = 3
	RegisterMiscFieldTransendMask  = 0x8
)

// GetTransend The bit is used to indicate the spi0_mst_st controlled transmitting is done.
func (r *RegisterMiscType) GetTransend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldTransendMask) != 0
}

// SetTransend The bit is used to indicate the spi0_mst_st controlled transmitting is done.
func (r *RegisterMiscType) SetTransend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldTransendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldTransendMask)
	}
}

const (
	RegisterMiscFieldTransendintenaShift = 4
	RegisterMiscFieldTransendintenaMask  = 0x10
)

// GetTransendintena The bit is used to enable the interrupt of spi0_mst_st controlled transmitting is done.
func (r *RegisterMiscType) GetTransendintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldTransendintenaMask) != 0
}

// SetTransendintena The bit is used to enable the interrupt of spi0_mst_st controlled transmitting is done.
func (r *RegisterMiscType) SetTransendintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldTransendintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldTransendintenaMask)
	}
}

const (
	RegisterMiscFieldCspisttransendShift = 5
	RegisterMiscFieldCspisttransendMask  = 0x20
)

// GetCspisttransend The bit is used to indicate the spi0_slv_st controlled transmitting is done.
func (r *RegisterMiscType) GetCspisttransend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCspisttransendMask) != 0
}

// SetCspisttransend The bit is used to indicate the spi0_slv_st controlled transmitting is done.
func (r *RegisterMiscType) SetCspisttransend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCspisttransendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCspisttransendMask)
	}
}

const (
	RegisterMiscFieldCspisttransendintenaShift = 6
	RegisterMiscFieldCspisttransendintenaMask  = 0x40
)

// GetCspisttransendintena The bit is used to enable the interrupt of spi0_slv_st controlled transmitting is done.
func (r *RegisterMiscType) GetCspisttransendintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCspisttransendintenaMask) != 0
}

// SetCspisttransendintena The bit is used to enable the interrupt of spi0_slv_st controlled transmitting is done.
func (r *RegisterMiscType) SetCspisttransendintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCspisttransendintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCspisttransendintenaMask)
	}
}

const (
	RegisterMiscFieldCkidleedgeShift = 9
	RegisterMiscFieldCkidleedgeMask  = 0x200
)

// GetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle
func (r *RegisterMiscType) GetCkidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCkidleedgeMask) != 0
}

// SetCkidleedge 1: spi clk line is high when idle 0: spi clk line is low when idle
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

// GetCskeepactive spi cs line keep low when the bit is set.
func (r *RegisterMiscType) GetCskeepactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCskeepactiveMask) != 0
}

// SetCskeepactive spi cs line keep low when the bit is set.
func (r *RegisterMiscType) SetCskeepactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldCskeepactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldCskeepactiveMask)
	}
}

// RegisterCachefctrlType SPI0 bit mode control register.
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

// GetCachereqen For SPI0, Cache access enable, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) GetCachereqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCachereqenMask) != 0
}

// SetCachereqen For SPI0, Cache access enable, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) SetCachereqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCachereqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCachereqenMask)
	}
}

const (
	RegisterCachefctrlFieldCacheusraddr4byteShift = 1
	RegisterCachefctrlFieldCacheusraddr4byteMask  = 0x2
)

// GetCacheusraddr4byte For SPI0, cache read flash with 4 bytes address, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) GetCacheusraddr4byte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheusraddr4byteMask) != 0
}

// SetCacheusraddr4byte For SPI0, cache read flash with 4 bytes address, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) SetCacheusraddr4byte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheusraddr4byteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheusraddr4byteMask)
	}
}

const (
	RegisterCachefctrlFieldCacheflashusrcmdShift = 2
	RegisterCachefctrlFieldCacheflashusrcmdMask  = 0x4
)

// GetCacheflashusrcmd For SPI0, cache read flash for user define command, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) GetCacheflashusrcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheflashusrcmdMask) != 0
}

// SetCacheflashusrcmd For SPI0, cache read flash for user define command, 1: enable, 0:disable.
func (r *RegisterCachefctrlType) SetCacheflashusrcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldCacheflashusrcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldCacheflashusrcmdMask)
	}
}

const (
	RegisterCachefctrlFieldFdindualShift = 3
	RegisterCachefctrlFieldFdindualMask  = 0x8
)

// GetFdindual For SPI0 flash, din phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
func (r *RegisterCachefctrlType) GetFdindual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdindualMask) != 0
}

// SetFdindual For SPI0 flash, din phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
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

// GetFdoutdual For SPI0 flash, dout phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
func (r *RegisterCachefctrlType) GetFdoutdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutdualMask) != 0
}

// SetFdoutdual For SPI0 flash, dout phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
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

// GetFaddrdual For SPI0 flash, address phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
func (r *RegisterCachefctrlType) GetFaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrdualMask) != 0
}

// SetFaddrdual For SPI0 flash, address phase apply 2 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_dio.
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

// GetFdinquad For SPI0 flash, din phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
func (r *RegisterCachefctrlType) GetFdinquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdinquadMask) != 0
}

// SetFdinquad For SPI0 flash, din phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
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

// GetFdoutquad For SPI0 flash, dout phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
func (r *RegisterCachefctrlType) GetFdoutquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutquadMask) != 0
}

// SetFdoutquad For SPI0 flash, dout phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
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

// GetFaddrquad For SPI0 flash, address phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
func (r *RegisterCachefctrlType) GetFaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrquadMask) != 0
}

// SetFaddrquad For SPI0 flash, address phase apply 4 signals. 1: enable 0: disable. The bit is the same with spi_mem_fread_qio.
func (r *RegisterCachefctrlType) SetFaddrquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFaddrquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFaddrquadMask)
	}
}

// RegisterFsmType SPI0 FSM status register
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
	RegisterFsmFieldCspistShift = 0
	RegisterFsmFieldCspistMask  = 0xf
)

// GetCspist The current status of SPI0 slave FSM: spi0_slv_st. 0: idle state, 1: preparation state, 2: send command state, 3: send address state, 4: wait state, 5: read data state, 6:write data state, 7: done state, 8: read data end state.
func (r *RegisterFsmType) GetCspist() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldCspistMask) >> RegisterFsmFieldCspistShift)
}

const (
	RegisterFsmFieldEmstShift = 4
	RegisterFsmFieldEmstMask  = 0x70
)

// GetEmst The current status of SPI0 master FSM: spi0_mst_st. 0: idle state, 1:EM_CACHE_GRANT , 2: program/erase suspend state, 3: SPI0 read data state, 4: wait cache/EDMA sent data is stored in SPI0 TX FIFO, 5: SPI0 write data state.
func (r *RegisterFsmType) GetEmst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldEmstMask) >> RegisterFsmFieldEmstShift)
}

const (
	RegisterFsmFieldCspilockdelaytimeShift = 7
	RegisterFsmFieldCspilockdelaytimeMask  = 0xf80
)

// GetCspilockdelaytime The lock delay time of SPI0/1 arbiter by spi0_slv_st, after PER is sent by SPI1.
func (r *RegisterFsmType) GetCspilockdelaytime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldCspilockdelaytimeMask) >> RegisterFsmFieldCspilockdelaytimeShift)
}

// SetCspilockdelaytime The lock delay time of SPI0/1 arbiter by spi0_slv_st, after PER is sent by SPI1.
func (r *RegisterFsmType) SetCspilockdelaytime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmFieldCspilockdelaytimeMask)|(uint32(value)<<RegisterFsmFieldCspilockdelaytimeShift))
}

// RegisterTimingcaliType SPI0 timing calibration register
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
	RegisterTimingcaliFieldTimingclkenaShift = 0
	RegisterTimingcaliFieldTimingclkenaMask  = 0x1
)

// GetTimingclkena The bit is used to enable timing adjust clock for all reading operations.
func (r *RegisterTimingcaliType) GetTimingclkena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldTimingclkenaMask) != 0
}

// SetTimingclkena The bit is used to enable timing adjust clock for all reading operations.
func (r *RegisterTimingcaliType) SetTimingclkena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingcaliFieldTimingclkenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingcaliFieldTimingclkenaMask)
	}
}

const (
	RegisterTimingcaliFieldTimingcaliShift = 1
	RegisterTimingcaliFieldTimingcaliMask  = 0x2
)

// GetTimingcali The bit is used to enable timing auto-calibration for all reading operations.
func (r *RegisterTimingcaliType) GetTimingcali() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldTimingcaliMask) != 0
}

// SetTimingcali The bit is used to enable timing auto-calibration for all reading operations.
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

// GetExtradummycyclelen add extra dummy spi clock cycle length for spi clock calibration.
func (r *RegisterTimingcaliType) GetExtradummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldExtradummycyclelenMask) >> RegisterTimingcaliFieldExtradummycyclelenShift)
}

// SetExtradummycyclelen add extra dummy spi clock cycle length for spi clock calibration.
func (r *RegisterTimingcaliType) SetExtradummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingcaliFieldExtradummycyclelenMask)|(uint32(value)<<RegisterTimingcaliFieldExtradummycyclelenShift))
}

// RegisterDinmodeType SPI0 input delay mode control register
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

// GetDin0mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) GetDin0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin0modeMask) >> RegisterDinmodeFieldDin0modeShift)
}

// SetDin0mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) SetDin0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin0modeMask)|(uint32(value)<<RegisterDinmodeFieldDin0modeShift))
}

const (
	RegisterDinmodeFieldDin1modeShift = 2
	RegisterDinmodeFieldDin1modeMask  = 0xc
)

// GetDin1mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) GetDin1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin1modeMask) >> RegisterDinmodeFieldDin1modeShift)
}

// SetDin1mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) SetDin1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin1modeMask)|(uint32(value)<<RegisterDinmodeFieldDin1modeShift))
}

const (
	RegisterDinmodeFieldDin2modeShift = 4
	RegisterDinmodeFieldDin2modeMask  = 0x30
)

// GetDin2mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) GetDin2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin2modeMask) >> RegisterDinmodeFieldDin2modeShift)
}

// SetDin2mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) SetDin2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin2modeMask)|(uint32(value)<<RegisterDinmodeFieldDin2modeShift))
}

const (
	RegisterDinmodeFieldDin3modeShift = 6
	RegisterDinmodeFieldDin3modeMask  = 0xc0
)

// GetDin3mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) GetDin3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin3modeMask) >> RegisterDinmodeFieldDin3modeShift)
}

// SetDin3mode the input signals are delayed by system clock cycles, 0: input without delayed, 1: input with the posedge of clk_apb,2 input with the negedge of clk_apb, 3: input with the posedge of clk_160, 4 input with the negedge of clk_160, 5: input with the spi_clk high edge, 6: input with the spi_clk low edge
func (r *RegisterDinmodeType) SetDin3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin3modeMask)|(uint32(value)<<RegisterDinmodeFieldDin3modeShift))
}

// RegisterDinnumType SPI0 input delay number control register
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

// GetDin0num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) GetDin0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin0numMask) >> RegisterDinnumFieldDin0numShift)
}

// SetDin0num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) SetDin0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin0numMask)|(uint32(value)<<RegisterDinnumFieldDin0numShift))
}

const (
	RegisterDinnumFieldDin1numShift = 2
	RegisterDinnumFieldDin1numMask  = 0xc
)

// GetDin1num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) GetDin1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin1numMask) >> RegisterDinnumFieldDin1numShift)
}

// SetDin1num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) SetDin1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin1numMask)|(uint32(value)<<RegisterDinnumFieldDin1numShift))
}

const (
	RegisterDinnumFieldDin2numShift = 4
	RegisterDinnumFieldDin2numMask  = 0x30
)

// GetDin2num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) GetDin2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin2numMask) >> RegisterDinnumFieldDin2numShift)
}

// SetDin2num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) SetDin2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin2numMask)|(uint32(value)<<RegisterDinnumFieldDin2numShift))
}

const (
	RegisterDinnumFieldDin3numShift = 6
	RegisterDinnumFieldDin3numMask  = 0xc0
)

// GetDin3num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) GetDin3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin3numMask) >> RegisterDinnumFieldDin3numShift)
}

// SetDin3num the input signals are delayed by system clock cycles, 0: delayed by 1 cycle, 1: delayed by 2 cycles,...
func (r *RegisterDinnumType) SetDin3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin3numMask)|(uint32(value)<<RegisterDinnumFieldDin3numShift))
}

// RegisterDoutmodeType SPI0 output delay mode control register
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

// GetDout0mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
func (r *RegisterDoutmodeType) GetDout0mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout0modeMask) != 0
}

// SetDout0mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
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

// GetDout1mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
func (r *RegisterDoutmodeType) GetDout1mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout1modeMask) != 0
}

// SetDout1mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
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

// GetDout2mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
func (r *RegisterDoutmodeType) GetDout2mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout2modeMask) != 0
}

// SetDout2mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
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

// GetDout3mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
func (r *RegisterDoutmodeType) GetDout3mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout3modeMask) != 0
}

// SetDout3mode the output signals are delayed by system clock cycles, 0: output without delayed, 1: output with the posedge of clk_apb,2 output with the negedge of clk_apb, 3: output with the posedge of clk_160,4 output with the negedge of clk_160,5: output with the spi_clk high edge ,6: output with the spi_clk low edge
func (r *RegisterDoutmodeType) SetDout3mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout3modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout3modeMask)
	}
}

// RegisterClockgateType SPI0 clk_gate register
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

// RegisterCoreclkselType SPI0 module clock select register
type RegisterCoreclkselType uint32

func (r *RegisterCoreclkselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCoreclkselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCoreclkselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCoreclkselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCoreclkselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCoreclkselFieldSpi01clkselShift = 0
	RegisterCoreclkselFieldSpi01clkselMask  = 0x3
)

// GetSpi01clksel When the digital system clock selects PLL clock and the frequency of PLL clock is 480MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 120MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used. When the digital system clock selects PLL clock and the frequency of PLL clock is 320MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 80MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used.
func (r *RegisterCoreclkselType) GetSpi01clksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCoreclkselFieldSpi01clkselMask) >> RegisterCoreclkselFieldSpi01clkselShift)
}

// SetSpi01clksel When the digital system clock selects PLL clock and the frequency of PLL clock is 480MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 120MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used. When the digital system clock selects PLL clock and the frequency of PLL clock is 320MHz, the value of reg_spi01_clk_sel: 0: SPI0/1 module clock (clk) is 80MHz. 1: SPI0/1 module clock (clk) is 80MHz. 2: SPI0/1 module clock (clk) 160MHz. 3: Not used.
func (r *RegisterCoreclkselType) SetSpi01clksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCoreclkselFieldSpi01clkselMask)|(uint32(value)<<RegisterCoreclkselFieldSpi01clkselShift))
}

// RegisterDateType Version control register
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
