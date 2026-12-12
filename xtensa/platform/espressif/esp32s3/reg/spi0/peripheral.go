//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x60003000)))
)

type _spi0 struct {
	_                 [8]byte
	Ctrl              RegisterCtrlType
	Ctrl1             RegisterCtrl1Type
	Ctrl2             RegisterCtrl2Type
	Clock             RegisterClockType
	User              RegisterUserType
	User1             RegisterUser1Type
	User2             RegisterUser2Type
	_                 [8]byte
	Rdstatus          RegisterRdstatusType
	Extaddr           RegisterExtaddrType
	Misc              RegisterMiscType
	_                 [4]byte
	Cachefctrl        RegisterCachefctrlType
	Cachesctrl        RegisterCachesctrlType
	Sramcmd           RegisterSramcmdType
	Sramdrdcmd        RegisterSramdrdcmdType
	Sramdwrcmd        RegisterSramdwrcmdType
	Sramclk           RegisterSramclkType
	Fsm               RegisterFsmType
	_                 [80]byte
	Timingcali        RegisterTimingcaliType
	Dinmode           RegisterDinmodeType
	Dinnum            RegisterDinnumType
	Doutmode          RegisterDoutmodeType
	_                 [4]byte
	Spismemtimingcali RegisterSpismemtimingcaliType
	Spismemdinmode    RegisterSpismemdinmodeType
	Spismemdinnum     RegisterSpismemdinnumType
	Spismemdoutmode   RegisterSpismemdoutmodeType
	Eccctrl           RegisterEccctrlType
	Eccerraddr        RegisterEccerraddrType
	Eccerrbit         RegisterEccerrbitType
	_                 [4]byte
	Spismemac         RegisterSpismemacType
	Ddr               RegisterDdrType
	Spismemddr        RegisterSpismemddrType
	Clockgate         RegisterClockgateType
	Coreclksel        RegisterCoreclkselType
	Intena            RegisterIntenaType
	Intclr            RegisterIntclrType
	Intraw            RegisterIntrawType
	Intst             RegisterIntstType
	_                 [764]byte
	Date              RegisterDateType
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

// RegisterCtrl1Type SPI0 control 1 register.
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
	RegisterCtrl1FieldRxfiforstShift = 30
	RegisterCtrl1FieldRxfiforstMask  = 0x40000000
)

// GetRxfiforst SPI0 RX FIFO reset signal. Set this bit and clear it before SPI0 transfer starts.
func (r *RegisterCtrl1Type) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldRxfiforstMask) != 0
}

// SetRxfiforst SPI0 RX FIFO reset signal. Set this bit and clear it before SPI0 transfer starts.
func (r *RegisterCtrl1Type) SetRxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldRxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldRxfiforstMask)
	}
}

// RegisterCtrl2Type SPI0 control 2 register.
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e007fff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e007fff)&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl2FieldCssetuptimeShift = 0
	RegisterCtrl2FieldCssetuptimeMask  = 0x1f
)

// GetCssetuptime (cycles-1) of PREP phase by SPI_CLK, which is the SPI_CS setup time. These bits are combined with SPI_MEM_CS_SETUP bit.
func (r *RegisterCtrl2Type) GetCssetuptime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCssetuptimeMask) >> RegisterCtrl2FieldCssetuptimeShift)
}

// SetCssetuptime (cycles-1) of PREP phase by SPI_CLK, which is the SPI_CS setup time. These bits are combined with SPI_MEM_CS_SETUP bit.
func (r *RegisterCtrl2Type) SetCssetuptime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e007fe0)|(uint32(value)<<RegisterCtrl2FieldCssetuptimeShift))
}

const (
	RegisterCtrl2FieldCsholdtimeShift = 5
	RegisterCtrl2FieldCsholdtimeMask  = 0x3e0
)

// GetCsholdtime SPI Bus CS (SPI_CS) signal is delayed to inactive by SPI Bus clock (SPI_CLK), which is the SPI_CS hold time in non-ECC mode. These bits are combined with SPI_MEM_CS_HOLD bit.
func (r *RegisterCtrl2Type) GetCsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldCsholdtimeMask) >> RegisterCtrl2FieldCsholdtimeShift)
}

// SetCsholdtime SPI Bus CS (SPI_CS) signal is delayed to inactive by SPI Bus clock (SPI_CLK), which is the SPI_CS hold time in non-ECC mode. These bits are combined with SPI_MEM_CS_HOLD bit.
func (r *RegisterCtrl2Type) SetCsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e007c1f)|(uint32(value)<<RegisterCtrl2FieldCsholdtimeShift))
}

const (
	RegisterCtrl2FieldEcccsholdtimeShift = 10
	RegisterCtrl2FieldEcccsholdtimeMask  = 0x1c00
)

// GetEcccsholdtime SPI_MEM_CS_HOLD_TIME + SPI_MEM_ECC_CS_HOLD_TIME is the SPI_CS hold cycle in ECC mode when accessed flash.
func (r *RegisterCtrl2Type) GetEcccsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldEcccsholdtimeMask) >> RegisterCtrl2FieldEcccsholdtimeShift)
}

// SetEcccsholdtime SPI_MEM_CS_HOLD_TIME + SPI_MEM_ECC_CS_HOLD_TIME is the SPI_CS hold cycle in ECC mode when accessed flash.
func (r *RegisterCtrl2Type) SetEcccsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e0063ff)|(uint32(value)<<RegisterCtrl2FieldEcccsholdtimeShift))
}

const (
	RegisterCtrl2FieldEccskippagecornerShift = 13
	RegisterCtrl2FieldEccskippagecornerMask  = 0x2000
)

// GetEccskippagecorner 1: MSPI skips page corner when accesses flash. 0: Not skip page corner when accesses flash.
func (r *RegisterCtrl2Type) GetEccskippagecorner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldEccskippagecornerMask) != 0
}

// SetEccskippagecorner 1: MSPI skips page corner when accesses flash. 0: Not skip page corner when accesses flash.
func (r *RegisterCtrl2Type) SetEccskippagecorner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e005fff)|RegisterCtrl2FieldEccskippagecornerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e005fff)&^RegisterCtrl2FieldEccskippagecornerMask)
	}
}

const (
	RegisterCtrl2FieldEcc16to18byteenShift = 14
	RegisterCtrl2FieldEcc16to18byteenMask  = 0x4000
)

// GetEcc16to18byteen Set this bit to enable MSPI ECC 16 bytes data with 2 ECC bytes mode when accesses flash.
func (r *RegisterCtrl2Type) GetEcc16to18byteen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldEcc16to18byteenMask) != 0
}

// SetEcc16to18byteen Set this bit to enable MSPI ECC 16 bytes data with 2 ECC bytes mode when accesses flash.
func (r *RegisterCtrl2Type) SetEcc16to18byteen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e003fff)|RegisterCtrl2FieldEcc16to18byteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e003fff)&^RegisterCtrl2FieldEcc16to18byteenMask)
	}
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff)|(uint32(value)<<RegisterCtrl2FieldCsholddelayShift))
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
//
// SetSyncreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl2Type) SetSyncreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e007fff)|RegisterCtrl2FieldSyncresetMask)
}

// RegisterClockType SPI_CLK clock division register when SPI0 accesses to flash.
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

// GetClkcntn When SPI0 accesses flash, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_CLKCNT_N+1)
func (r *RegisterClockType) GetClkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkcntnMask) >> RegisterClockFieldClkcntnShift)
}

// SetClkcntn When SPI0 accesses flash, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_CLKCNT_N+1)
func (r *RegisterClockType) SetClkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldClkcntnMask)|(uint32(value)<<RegisterClockFieldClkcntnShift))
}

const (
	RegisterClockFieldClkequsysclkShift = 31
	RegisterClockFieldClkequsysclkMask  = 0x80000000
)

// GetClkequsysclk When SPI0 accesses flash, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
func (r *RegisterClockType) GetClkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldClkequsysclkMask) != 0
}

// SetClkequsysclk When SPI0 accesses flash, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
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

// GetCshold Set this bit to keep SPI_CS low when MSPI is in DONE state.
func (r *RegisterUserType) GetCshold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCsholdMask) != 0
}

// SetCshold Set this bit to keep SPI_CS low when MSPI is in DONE state.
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

// GetCssetup Set this bit to keep SPI_CS low when MSPI is in PREP state.
func (r *RegisterUserType) GetCssetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldCssetupMask) != 0
}

// SetCssetup Set this bit to keep SPI_CS low when MSPI is in PREP state.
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
	RegisterUserFieldUsrdummyShift = 29
	RegisterUserFieldUsrdummyMask  = 0x20000000
)

// GetUsrdummy This bit enable the DUMMY phase of an SPI transfer.
func (r *RegisterUserType) GetUsrdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUserFieldUsrdummyMask) != 0
}

// SetUsrdummy This bit enable the DUMMY phase of an SPI transfer.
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

// GetWbmode Mode bits in the flash fast read mode it is combined with SPI_MEM_FASTRD_MODE bit.
func (r *RegisterRdstatusType) GetWbmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdstatusFieldWbmodeMask) >> RegisterRdstatusFieldWbmodeShift)
}

// SetWbmode Mode bits in the flash fast read mode it is combined with SPI_MEM_FASTRD_MODE bit.
func (r *RegisterRdstatusType) SetWbmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdstatusFieldWbmodeMask)|(uint32(value)<<RegisterRdstatusFieldWbmodeShift))
}

// RegisterExtaddrType SPI0 extended address register.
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
	RegisterMiscFieldFsubpinShift = 7
	RegisterMiscFieldFsubpinMask  = 0x80
)

// GetFsubpin Flash is connected to SPI SUBPIN bus.
func (r *RegisterMiscType) GetFsubpin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldFsubpinMask) != 0
}

// SetFsubpin Flash is connected to SPI SUBPIN bus.
func (r *RegisterMiscType) SetFsubpin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldFsubpinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldFsubpinMask)
	}
}

const (
	RegisterMiscFieldSsubpinShift = 8
	RegisterMiscFieldSsubpinMask  = 0x100
)

// GetSsubpin Ext_RAM is connected to SPI SUBPIN bus.
func (r *RegisterMiscType) GetSsubpin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldSsubpinMask) != 0
}

// SetSsubpin Ext_RAM is connected to SPI SUBPIN bus.
func (r *RegisterMiscType) SetSsubpin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscFieldSsubpinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscFieldSsubpinMask)
	}
}

const (
	RegisterMiscFieldCkidleedgeShift = 9
	RegisterMiscFieldCkidleedgeMask  = 0x200
)

// GetCkidleedge 1: SPI_CLK line is high when idle. 0: SPI_CLK line is low when idle
func (r *RegisterMiscType) GetCkidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscFieldCkidleedgeMask) != 0
}

// SetCkidleedge 1: SPI_CLK line is high when idle. 0: SPI_CLK line is low when idle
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

// RegisterCachefctrlType SPI0 external RAM bit mode control register.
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

// GetCachereqen Set this bit to enable Cache's access and SPI0's transfer.
func (r *RegisterCachefctrlType) GetCachereqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCachereqenMask) != 0
}

// SetCachereqen Set this bit to enable Cache's access and SPI0's transfer.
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

// GetCacheusrcmd4byte Set this bit to enable SPI0 read flash with 32 bits address. The value of SPI_MEM_USR_ADDR_BITLEN should be 31.
func (r *RegisterCachefctrlType) GetCacheusrcmd4byte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheusrcmd4byteMask) != 0
}

// SetCacheusrcmd4byte Set this bit to enable SPI0 read flash with 32 bits address. The value of SPI_MEM_USR_ADDR_BITLEN should be 31.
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

// GetCacheflashusrcmd 1: The command value of SPI0 reads flash is SPI_MEM_USR_COMMAND_VALUE. 0: Hardware read command value, controlled by SPI_MEM_FREAD_QIO, SPI_MEM_FREAD_DIO, SPI_MEM_FREAD_QUAD, SPI_MEM_FREAD_DUAL and SPI_MEM_FASTRD_MODE bits.
func (r *RegisterCachefctrlType) GetCacheflashusrcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldCacheflashusrcmdMask) != 0
}

// SetCacheflashusrcmd 1: The command value of SPI0 reads flash is SPI_MEM_USR_COMMAND_VALUE. 0: Hardware read command value, controlled by SPI_MEM_FREAD_QIO, SPI_MEM_FREAD_DIO, SPI_MEM_FREAD_QUAD, SPI_MEM_FREAD_DUAL and SPI_MEM_FASTRD_MODE bits.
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

// GetFdindual When SPI0 accesses to flash, set this bit to enable 2-bm in DIN phase.
func (r *RegisterCachefctrlType) GetFdindual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdindualMask) != 0
}

// SetFdindual When SPI0 accesses to flash, set this bit to enable 2-bm in DIN phase.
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

// GetFdoutdual When SPI0 accesses to flash, set this bit to enable 2-bm in DOUT phase.
func (r *RegisterCachefctrlType) GetFdoutdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutdualMask) != 0
}

// SetFdoutdual When SPI0 accesses to flash, set this bit to enable 2-bm in DOUT phase.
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

// GetFaddrdual When SPI0 accesses to flash, set this bit to enable 2-bm in ADDR phase.
func (r *RegisterCachefctrlType) GetFaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrdualMask) != 0
}

// SetFaddrdual When SPI0 accesses to flash, set this bit to enable 2-bm in ADDR phase.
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

// GetFdinquad When SPI0 accesses to flash, set this bit to enable 4-bm in DIN phase.
func (r *RegisterCachefctrlType) GetFdinquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdinquadMask) != 0
}

// SetFdinquad When SPI0 accesses to flash, set this bit to enable 4-bm in DIN phase.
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

// GetFdoutquad When SPI0 accesses to flash, set this bit to enable 4-bm in DOUT phase.
func (r *RegisterCachefctrlType) GetFdoutquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFdoutquadMask) != 0
}

// SetFdoutquad When SPI0 accesses to flash, set this bit to enable 4-bm in DOUT phase.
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

// GetFaddrquad When SPI0 accesses to flash, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterCachefctrlType) GetFaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachefctrlFieldFaddrquadMask) != 0
}

// SetFaddrquad When SPI0 accesses to flash, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterCachefctrlType) SetFaddrquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachefctrlFieldFaddrquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachefctrlFieldFaddrquadMask)
	}
}

// RegisterCachesctrlType SPI0 external RAM control register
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
	RegisterCachesctrlFieldCacheusrscmd4byteShift = 0
	RegisterCachesctrlFieldCacheusrscmd4byteMask  = 0x1
)

// GetCacheusrscmd4byte Set this bit to enable SPI0 read Ext_RAM with 32 bits address. The value of SPI_MEM_SRAM_ADDR_BITLEN should be 31.
func (r *RegisterCachesctrlType) GetCacheusrscmd4byte() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldCacheusrscmd4byteMask) != 0
}

// SetCacheusrscmd4byte Set this bit to enable SPI0 read Ext_RAM with 32 bits address. The value of SPI_MEM_SRAM_ADDR_BITLEN should be 31.
func (r *RegisterCachesctrlType) SetCacheusrscmd4byte(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldCacheusrscmd4byteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldCacheusrscmd4byteMask)
	}
}

const (
	RegisterCachesctrlFieldUsrsramdioShift = 1
	RegisterCachesctrlFieldUsrsramdioMask  = 0x2
)

// GetUsrsramdio Set the bit to enable 2-bm in all the phases of SPI0 Ext_RAM transfer.
func (r *RegisterCachesctrlType) GetUsrsramdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrsramdioMask) != 0
}

// SetUsrsramdio Set the bit to enable 2-bm in all the phases of SPI0 Ext_RAM transfer.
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

// GetUsrsramqio Set the bit to enable QPI mode in all SPI0 Ext_RAM transfer.
func (r *RegisterCachesctrlType) GetUsrsramqio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrsramqioMask) != 0
}

// SetUsrsramqio Set the bit to enable QPI mode in all SPI0 Ext_RAM transfer.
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

// GetUsrwrsramdummy When SPI0 accesses to Ext_RAM, set this bit to enable DUMMY phase in write operations.
func (r *RegisterCachesctrlType) GetUsrwrsramdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrwrsramdummyMask) != 0
}

// SetUsrwrsramdummy When SPI0 accesses to Ext_RAM, set this bit to enable DUMMY phase in write operations.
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

// GetUsrrdsramdummy When SPI0 accesses to Ext_RAM, set this bit to enable DUMMY phase in read operations.
func (r *RegisterCachesctrlType) GetUsrrdsramdummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldUsrrdsramdummyMask) != 0
}

// SetUsrrdsramdummy When SPI0 accesses to Ext_RAM, set this bit to enable DUMMY phase in read operations.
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

// GetCachesramusrrcmd 1: The command value of SPI0 read Ext_RAM is SPI_MEM_CACHE_SRAM_USR_WR_CMD_VALUE. 0: The value is 0x2.
func (r *RegisterCachesctrlType) GetCachesramusrrcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldCachesramusrrcmdMask) != 0
}

// SetCachesramusrrcmd 1: The command value of SPI0 read Ext_RAM is SPI_MEM_CACHE_SRAM_USR_WR_CMD_VALUE. 0: The value is 0x2.
func (r *RegisterCachesctrlType) SetCachesramusrrcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldCachesramusrrcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldCachesramusrrcmdMask)
	}
}

const (
	RegisterCachesctrlFieldSramrdummycyclelenShift = 6
	RegisterCachesctrlFieldSramrdummycyclelenMask  = 0xfc0
)

// GetSramrdummycyclelen When SPI0 accesses to Ext_RAM, it is the SPI_CLK cycles minus 1 of DUMMY phase in read data transfer.
func (r *RegisterCachesctrlType) GetSramrdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramrdummycyclelenMask) >> RegisterCachesctrlFieldSramrdummycyclelenShift)
}

// SetSramrdummycyclelen When SPI0 accesses to Ext_RAM, it is the SPI_CLK cycles minus 1 of DUMMY phase in read data transfer.
func (r *RegisterCachesctrlType) SetSramrdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramrdummycyclelenMask)|(uint32(value)<<RegisterCachesctrlFieldSramrdummycyclelenShift))
}

const (
	RegisterCachesctrlFieldSramaddrbitlenShift = 14
	RegisterCachesctrlFieldSramaddrbitlenMask  = 0xfc000
)

// GetSramaddrbitlen When SPI0 accesses to Ext_RAM, it is the length in bits of ADDR phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) GetSramaddrbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramaddrbitlenMask) >> RegisterCachesctrlFieldSramaddrbitlenShift)
}

// SetSramaddrbitlen When SPI0 accesses to Ext_RAM, it is the length in bits of ADDR phase. The register value shall be (bit_num-1).
func (r *RegisterCachesctrlType) SetSramaddrbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramaddrbitlenMask)|(uint32(value)<<RegisterCachesctrlFieldSramaddrbitlenShift))
}

const (
	RegisterCachesctrlFieldCachesramusrwcmdShift = 20
	RegisterCachesctrlFieldCachesramusrwcmdMask  = 0x100000
)

// GetCachesramusrwcmd 1: The command value of SPI0 write Ext_RAM is SPI_MEM_CACHE_SRAM_USR_RD_CMD_VALUE. 0: The value is 0x3.
func (r *RegisterCachesctrlType) GetCachesramusrwcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldCachesramusrwcmdMask) != 0
}

// SetCachesramusrwcmd 1: The command value of SPI0 write Ext_RAM is SPI_MEM_CACHE_SRAM_USR_RD_CMD_VALUE. 0: The value is 0x3.
func (r *RegisterCachesctrlType) SetCachesramusrwcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldCachesramusrwcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldCachesramusrwcmdMask)
	}
}

const (
	RegisterCachesctrlFieldSramoctShift = 21
	RegisterCachesctrlFieldSramoctMask  = 0x200000
)

// GetSramoct Set the bit to enable OPI mode in all SPI0 Ext_RAM transfer.
func (r *RegisterCachesctrlType) GetSramoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramoctMask) != 0
}

// SetSramoct Set the bit to enable OPI mode in all SPI0 Ext_RAM transfer.
func (r *RegisterCachesctrlType) SetSramoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesctrlFieldSramoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramoctMask)
	}
}

const (
	RegisterCachesctrlFieldSramwdummycyclelenShift = 22
	RegisterCachesctrlFieldSramwdummycyclelenMask  = 0xfc00000
)

// GetSramwdummycyclelen When SPI0 accesses to Ext_RAM, it is the SPI_CLK cycles minus 1 of DUMMY phase in write data transfer.
func (r *RegisterCachesctrlType) GetSramwdummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachesctrlFieldSramwdummycyclelenMask) >> RegisterCachesctrlFieldSramwdummycyclelenShift)
}

// SetSramwdummycyclelen When SPI0 accesses to Ext_RAM, it is the SPI_CLK cycles minus 1 of DUMMY phase in write data transfer.
func (r *RegisterCachesctrlType) SetSramwdummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachesctrlFieldSramwdummycyclelenMask)|(uint32(value)<<RegisterCachesctrlFieldSramwdummycyclelenShift))
}

// RegisterSramcmdType SPI0 external RAM mode control register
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
	RegisterSramcmdFieldSclkmodeShift = 0
	RegisterSramcmdFieldSclkmodeMask  = 0x3
)

// GetSclkmode SPI_CLK mode bits when SPI0 accesses to Ext_RAM. 0: SPI_CLK is off when CS inactive 1: SPI_CLK is delayed one cycle after CS inactive 2: SPI_CLK is delayed two cycles after CS inactive 3: SPI_CLK is always on.
func (r *RegisterSramcmdType) GetSclkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSclkmodeMask) >> RegisterSramcmdFieldSclkmodeShift)
}

// SetSclkmode SPI_CLK mode bits when SPI0 accesses to Ext_RAM. 0: SPI_CLK is off when CS inactive 1: SPI_CLK is delayed one cycle after CS inactive 2: SPI_CLK is delayed two cycles after CS inactive 3: SPI_CLK is always on.
func (r *RegisterSramcmdType) SetSclkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSclkmodeMask)|(uint32(value)<<RegisterSramcmdFieldSclkmodeShift))
}

const (
	RegisterSramcmdFieldSwbmodeShift = 2
	RegisterSramcmdFieldSwbmodeMask  = 0x3fc
)

// GetSwbmode Mode bits when SPI0 accesses to Ext_RAM.
func (r *RegisterSramcmdType) GetSwbmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSwbmodeMask) >> RegisterSramcmdFieldSwbmodeShift)
}

// SetSwbmode Mode bits when SPI0 accesses to Ext_RAM.
func (r *RegisterSramcmdType) SetSwbmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSwbmodeMask)|(uint32(value)<<RegisterSramcmdFieldSwbmodeShift))
}

const (
	RegisterSramcmdFieldSdindualShift = 10
	RegisterSramcmdFieldSdindualMask  = 0x400
)

// GetSdindual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in DIN phase.
func (r *RegisterSramcmdType) GetSdindual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdindualMask) != 0
}

// SetSdindual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in DIN phase.
func (r *RegisterSramcmdType) SetSdindual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdindualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdindualMask)
	}
}

const (
	RegisterSramcmdFieldSdoutdualShift = 11
	RegisterSramcmdFieldSdoutdualMask  = 0x800
)

// GetSdoutdual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in DOUT phase.
func (r *RegisterSramcmdType) GetSdoutdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdoutdualMask) != 0
}

// SetSdoutdual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in DOUT phase.
func (r *RegisterSramcmdType) SetSdoutdual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdoutdualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdoutdualMask)
	}
}

const (
	RegisterSramcmdFieldSaddrdualShift = 12
	RegisterSramcmdFieldSaddrdualMask  = 0x1000
)

// GetSaddrdual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in ADDR phase.
func (r *RegisterSramcmdType) GetSaddrdual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSaddrdualMask) != 0
}

// SetSaddrdual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in ADDR phase.
func (r *RegisterSramcmdType) SetSaddrdual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSaddrdualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSaddrdualMask)
	}
}

const (
	RegisterSramcmdFieldScmddualShift = 13
	RegisterSramcmdFieldScmddualMask  = 0x2000
)

// GetScmddual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in CMD phase.
func (r *RegisterSramcmdType) GetScmddual() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldScmddualMask) != 0
}

// SetScmddual When SPI0 accesses to Ext_RAM, set this bit to enable 2-bm in CMD phase.
func (r *RegisterSramcmdType) SetScmddual(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldScmddualMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldScmddualMask)
	}
}

const (
	RegisterSramcmdFieldSdinquadShift = 14
	RegisterSramcmdFieldSdinquadMask  = 0x4000
)

// GetSdinquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in DIN phase.
func (r *RegisterSramcmdType) GetSdinquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdinquadMask) != 0
}

// SetSdinquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in DIN phase.
func (r *RegisterSramcmdType) SetSdinquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdinquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdinquadMask)
	}
}

const (
	RegisterSramcmdFieldSdoutquadShift = 15
	RegisterSramcmdFieldSdoutquadMask  = 0x8000
)

// GetSdoutquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in DOUT phase.
func (r *RegisterSramcmdType) GetSdoutquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdoutquadMask) != 0
}

// SetSdoutquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in DOUT phase.
func (r *RegisterSramcmdType) SetSdoutquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdoutquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdoutquadMask)
	}
}

const (
	RegisterSramcmdFieldSaddrquadShift = 16
	RegisterSramcmdFieldSaddrquadMask  = 0x10000
)

// GetSaddrquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterSramcmdType) GetSaddrquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSaddrquadMask) != 0
}

// SetSaddrquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in ADDR phase.
func (r *RegisterSramcmdType) SetSaddrquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSaddrquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSaddrquadMask)
	}
}

const (
	RegisterSramcmdFieldScmdquadShift = 17
	RegisterSramcmdFieldScmdquadMask  = 0x20000
)

// GetScmdquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in CMD phase.
func (r *RegisterSramcmdType) GetScmdquad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldScmdquadMask) != 0
}

// SetScmdquad When SPI0 accesses to Ext_RAM, set this bit to enable 4-bm in CMD phase.
func (r *RegisterSramcmdType) SetScmdquad(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldScmdquadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldScmdquadMask)
	}
}

const (
	RegisterSramcmdFieldSdinoctShift = 18
	RegisterSramcmdFieldSdinoctMask  = 0x40000
)

// GetSdinoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in DIN phase.
func (r *RegisterSramcmdType) GetSdinoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdinoctMask) != 0
}

// SetSdinoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in DIN phase.
func (r *RegisterSramcmdType) SetSdinoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdinoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdinoctMask)
	}
}

const (
	RegisterSramcmdFieldSdoutoctShift = 19
	RegisterSramcmdFieldSdoutoctMask  = 0x80000
)

// GetSdoutoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in DOUT phase.
func (r *RegisterSramcmdType) GetSdoutoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdoutoctMask) != 0
}

// SetSdoutoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in DOUT phase.
func (r *RegisterSramcmdType) SetSdoutoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdoutoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdoutoctMask)
	}
}

const (
	RegisterSramcmdFieldSaddroctShift = 20
	RegisterSramcmdFieldSaddroctMask  = 0x100000
)

// GetSaddroct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in ADDR phase.
func (r *RegisterSramcmdType) GetSaddroct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSaddroctMask) != 0
}

// SetSaddroct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in ADDR phase.
func (r *RegisterSramcmdType) SetSaddroct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSaddroctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSaddroctMask)
	}
}

const (
	RegisterSramcmdFieldScmdoctShift = 21
	RegisterSramcmdFieldScmdoctMask  = 0x200000
)

// GetScmdoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in CMD phase.
func (r *RegisterSramcmdType) GetScmdoct() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldScmdoctMask) != 0
}

// SetScmdoct When SPI0 accesses to Ext_RAM, set this bit to enable 8-bm in CMD phase.
func (r *RegisterSramcmdType) SetScmdoct(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldScmdoctMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldScmdoctMask)
	}
}

const (
	RegisterSramcmdFieldSdummyoutShift = 22
	RegisterSramcmdFieldSdummyoutMask  = 0x400000
)

// GetSdummyout When SPI0 accesses to Ext_RAM, in the DUMMY phase the signal level of SPI bus is output by the SPI0 controller.
func (r *RegisterSramcmdType) GetSdummyout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcmdFieldSdummyoutMask) != 0
}

// SetSdummyout When SPI0 accesses to Ext_RAM, in the DUMMY phase the signal level of SPI bus is output by the SPI0 controller.
func (r *RegisterSramcmdType) SetSdummyout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcmdFieldSdummyoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcmdFieldSdummyoutMask)
	}
}

// RegisterSramdrdcmdType SPI0 external RAM DDR read command control register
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

// GetCachesramusrrdcmdvalue When SPI0 reads Ext_RAM, it is the command value of CMD phase.
func (r *RegisterSramdrdcmdType) GetCachesramusrrdcmdvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramdrdcmdFieldCachesramusrrdcmdvalueMask) >> RegisterSramdrdcmdFieldCachesramusrrdcmdvalueShift)
}

// SetCachesramusrrdcmdvalue When SPI0 reads Ext_RAM, it is the command value of CMD phase.
func (r *RegisterSramdrdcmdType) SetCachesramusrrdcmdvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdrdcmdFieldCachesramusrrdcmdvalueMask)|(uint32(value)<<RegisterSramdrdcmdFieldCachesramusrrdcmdvalueShift))
}

const (
	RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift = 28
	RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask  = 0xf0000000
)

// GetCachesramusrrdcmdbitlen When SPI0 reads Ext_RAM, it is the length in bits of CMD phase. The register value shall be (bit_num-1).
func (r *RegisterSramdrdcmdType) GetCachesramusrrdcmdbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask) >> RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift)
}

// SetCachesramusrrdcmdbitlen When SPI0 reads Ext_RAM, it is the length in bits of CMD phase. The register value shall be (bit_num-1).
func (r *RegisterSramdrdcmdType) SetCachesramusrrdcmdbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenMask)|(uint32(value)<<RegisterSramdrdcmdFieldCachesramusrrdcmdbitlenShift))
}

// RegisterSramdwrcmdType SPI0 external RAM DDR write command control register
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

// GetCachesramusrwrcmdvalue When SPI0 writes Ext_RAM, it is the command value of CMD phase.
func (r *RegisterSramdwrcmdType) GetCachesramusrwrcmdvalue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramdwrcmdFieldCachesramusrwrcmdvalueMask) >> RegisterSramdwrcmdFieldCachesramusrwrcmdvalueShift)
}

// SetCachesramusrwrcmdvalue When SPI0 writes Ext_RAM, it is the command value of CMD phase.
func (r *RegisterSramdwrcmdType) SetCachesramusrwrcmdvalue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdwrcmdFieldCachesramusrwrcmdvalueMask)|(uint32(value)<<RegisterSramdwrcmdFieldCachesramusrwrcmdvalueShift))
}

const (
	RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift = 28
	RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask  = 0xf0000000
)

// GetCachesramusrwrcmdbitlen When SPI0 writes Ext_RAM, it is the length in bits of CMD phase. The register value shall be (bit_num-1).
func (r *RegisterSramdwrcmdType) GetCachesramusrwrcmdbitlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask) >> RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift)
}

// SetCachesramusrwrcmdbitlen When SPI0 writes Ext_RAM, it is the length in bits of CMD phase. The register value shall be (bit_num-1).
func (r *RegisterSramdwrcmdType) SetCachesramusrwrcmdbitlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenMask)|(uint32(value)<<RegisterSramdwrcmdFieldCachesramusrwrcmdbitlenShift))
}

// RegisterSramclkType SPI_CLK clock division register when SPI0 accesses to Ext_RAM.
type RegisterSramclkType uint32

func (r *RegisterSramclkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramclkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramclkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramclkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramclkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramclkFieldSclkcntlShift = 0
	RegisterSramclkFieldSclkcntlMask  = 0xff
)

// GetSclkcntl It must equal to the value of SPI_MEM_SCLKCNT_N.
func (r *RegisterSramclkType) GetSclkcntl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramclkFieldSclkcntlMask) >> RegisterSramclkFieldSclkcntlShift)
}

// SetSclkcntl It must equal to the value of SPI_MEM_SCLKCNT_N.
func (r *RegisterSramclkType) SetSclkcntl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramclkFieldSclkcntlMask)|(uint32(value)<<RegisterSramclkFieldSclkcntlShift))
}

const (
	RegisterSramclkFieldSclkcnthShift = 8
	RegisterSramclkFieldSclkcnthMask  = 0xff00
)

// GetSclkcnth It must be a floor value of ((SPI_MEM_SCLKCNT_N+1)/2-1).
func (r *RegisterSramclkType) GetSclkcnth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramclkFieldSclkcnthMask) >> RegisterSramclkFieldSclkcnthShift)
}

// SetSclkcnth It must be a floor value of ((SPI_MEM_SCLKCNT_N+1)/2-1).
func (r *RegisterSramclkType) SetSclkcnth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramclkFieldSclkcnthMask)|(uint32(value)<<RegisterSramclkFieldSclkcnthShift))
}

const (
	RegisterSramclkFieldSclkcntnShift = 16
	RegisterSramclkFieldSclkcntnMask  = 0xff0000
)

// GetSclkcntn When SPI0 accesses to Ext_RAM, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_SCLKCNT_N+1)
func (r *RegisterSramclkType) GetSclkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramclkFieldSclkcntnMask) >> RegisterSramclkFieldSclkcntnShift)
}

// SetSclkcntn When SPI0 accesses to Ext_RAM, f_SPI_CLK = f_MSPI_CORE_CLK/(SPI_MEM_SCLKCNT_N+1)
func (r *RegisterSramclkType) SetSclkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramclkFieldSclkcntnMask)|(uint32(value)<<RegisterSramclkFieldSclkcntnShift))
}

const (
	RegisterSramclkFieldSclkequsysclkShift = 31
	RegisterSramclkFieldSclkequsysclkMask  = 0x80000000
)

// GetSclkequsysclk When SPI0 accesses to Ext_RAM, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
func (r *RegisterSramclkType) GetSclkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramclkFieldSclkequsysclkMask) != 0
}

// SetSclkequsysclk When SPI0 accesses to Ext_RAM, set this bit in 1-division mode, f_SPI_CLK = f_MSPI_CORE_CLK.
func (r *RegisterSramclkType) SetSclkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramclkFieldSclkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramclkFieldSclkequsysclkMask)
	}
}

// RegisterFsmType SPI0 state machine(FSM) status register.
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

// GetSt The status of SPI0 state machine. 0: idle state(IDLE), 1: preparation state(PREP), 2: send command state(CMD), 3: send address state(ADDR), 4: red data state(DIN), 5:write data state(DOUT), 6: wait state(DUMMY), 7: done state(DONE).
func (r *RegisterFsmType) GetSt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldStMask) >> RegisterFsmFieldStShift)
}

// RegisterTimingcaliType SPI0 timing compensation register when accesses to flash.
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

// GetTimingclkena Set this bit to power on HCLK. When PLL is powered on, the frequency of HCLK equals to that of PLL. Otherwise, the frequency equals to that of XTAL.
func (r *RegisterTimingcaliType) GetTimingclkena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldTimingclkenaMask) != 0
}

// SetTimingclkena Set this bit to power on HCLK. When PLL is powered on, the frequency of HCLK equals to that of PLL. Otherwise, the frequency equals to that of XTAL.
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

// GetExtradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation, when SPI0 accesses to flash. Active when SPI_MEM_TIMING_CALI bit is set.
func (r *RegisterTimingcaliType) GetExtradummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingcaliFieldExtradummycyclelenMask) >> RegisterTimingcaliFieldExtradummycyclelenShift)
}

// SetExtradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation, when SPI0 accesses to flash. Active when SPI_MEM_TIMING_CALI bit is set.
func (r *RegisterTimingcaliType) SetExtradummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingcaliFieldExtradummycyclelenMask)|(uint32(value)<<RegisterTimingcaliFieldExtradummycyclelenShift))
}

// RegisterDinmodeType MSPI input timing delay mode control register when accesses to flash.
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

// GetDin0mode SPI_D input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN0_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin0modeMask) >> RegisterDinmodeFieldDin0modeShift)
}

// SetDin0mode SPI_D input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN0_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin0modeMask)|(uint32(value)<<RegisterDinmodeFieldDin0modeShift))
}

const (
	RegisterDinmodeFieldDin1modeShift = 3
	RegisterDinmodeFieldDin1modeMask  = 0x38
)

// GetDin1mode SPI_Q input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN3_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin1modeMask) >> RegisterDinmodeFieldDin1modeShift)
}

// SetDin1mode SPI_Q input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN3_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin1modeMask)|(uint32(value)<<RegisterDinmodeFieldDin1modeShift))
}

const (
	RegisterDinmodeFieldDin2modeShift = 6
	RegisterDinmodeFieldDin2modeMask  = 0x1c0
)

// GetDin2mode SPI_WP input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN6_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin2modeMask) >> RegisterDinmodeFieldDin2modeShift)
}

// SetDin2mode SPI_WP input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN6_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin2modeMask)|(uint32(value)<<RegisterDinmodeFieldDin2modeShift))
}

const (
	RegisterDinmodeFieldDin3modeShift = 9
	RegisterDinmodeFieldDin3modeMask  = 0xe00
)

// GetDin3mode SPI_HD input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN9_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin3modeMask) >> RegisterDinmodeFieldDin3modeShift)
}

// SetDin3mode SPI_HD input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN9_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin3modeMask)|(uint32(value)<<RegisterDinmodeFieldDin3modeShift))
}

const (
	RegisterDinmodeFieldDin4modeShift = 12
	RegisterDinmodeFieldDin4modeMask  = 0x7000
)

// GetDin4mode SPI_IO4 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN12_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin4modeMask) >> RegisterDinmodeFieldDin4modeShift)
}

// SetDin4mode SPI_IO4 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN12_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin4modeMask)|(uint32(value)<<RegisterDinmodeFieldDin4modeShift))
}

const (
	RegisterDinmodeFieldDin5modeShift = 15
	RegisterDinmodeFieldDin5modeMask  = 0x38000
)

// GetDin5mode SPI_IO5 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN15_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin5modeMask) >> RegisterDinmodeFieldDin5modeShift)
}

// SetDin5mode SPI_IO5 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN15_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin5modeMask)|(uint32(value)<<RegisterDinmodeFieldDin5modeShift))
}

const (
	RegisterDinmodeFieldDin6modeShift = 18
	RegisterDinmodeFieldDin6modeMask  = 0x1c0000
)

// GetDin6mode SPI_IO6 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN18_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin6modeMask) >> RegisterDinmodeFieldDin6modeShift)
}

// SetDin6mode SPI_IO6 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN18_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin6modeMask)|(uint32(value)<<RegisterDinmodeFieldDin6modeShift))
}

const (
	RegisterDinmodeFieldDin7modeShift = 21
	RegisterDinmodeFieldDin7modeMask  = 0xe00000
)

// GetDin7mode SPI_IO7 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN21_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDin7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDin7modeMask) >> RegisterDinmodeFieldDin7modeShift)
}

// SetDin7mode SPI_IO7 input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DIN21_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDin7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDin7modeMask)|(uint32(value)<<RegisterDinmodeFieldDin7modeShift))
}

const (
	RegisterDinmodeFieldDinsmodeShift = 24
	RegisterDinmodeFieldDinsmodeMask  = 0x7000000
)

// GetDinsmode SPI_DQS input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DINS_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) GetDinsmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinmodeFieldDinsmodeMask) >> RegisterDinmodeFieldDinsmodeShift)
}

// SetDinsmode SPI_DQS input delay mode. 0: No delay. 1: Delay for (SPI_MEM_DINS_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_MEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDinmodeType) SetDinsmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinmodeFieldDinsmodeMask)|(uint32(value)<<RegisterDinmodeFieldDinsmodeShift))
}

// RegisterDinnumType MSPI input timing delay number control register when accesses to flash.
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

// GetDin0num SPI_D input delay number.
func (r *RegisterDinnumType) GetDin0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin0numMask) >> RegisterDinnumFieldDin0numShift)
}

// SetDin0num SPI_D input delay number.
func (r *RegisterDinnumType) SetDin0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin0numMask)|(uint32(value)<<RegisterDinnumFieldDin0numShift))
}

const (
	RegisterDinnumFieldDin1numShift = 2
	RegisterDinnumFieldDin1numMask  = 0xc
)

// GetDin1num SPI_Q input delay number.
func (r *RegisterDinnumType) GetDin1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin1numMask) >> RegisterDinnumFieldDin1numShift)
}

// SetDin1num SPI_Q input delay number.
func (r *RegisterDinnumType) SetDin1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin1numMask)|(uint32(value)<<RegisterDinnumFieldDin1numShift))
}

const (
	RegisterDinnumFieldDin2numShift = 4
	RegisterDinnumFieldDin2numMask  = 0x30
)

// GetDin2num SPI_WP input delay number.
func (r *RegisterDinnumType) GetDin2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin2numMask) >> RegisterDinnumFieldDin2numShift)
}

// SetDin2num SPI_WP input delay number.
func (r *RegisterDinnumType) SetDin2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin2numMask)|(uint32(value)<<RegisterDinnumFieldDin2numShift))
}

const (
	RegisterDinnumFieldDin3numShift = 6
	RegisterDinnumFieldDin3numMask  = 0xc0
)

// GetDin3num SPI_HD input delay number.
func (r *RegisterDinnumType) GetDin3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin3numMask) >> RegisterDinnumFieldDin3numShift)
}

// SetDin3num SPI_HD input delay number.
func (r *RegisterDinnumType) SetDin3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin3numMask)|(uint32(value)<<RegisterDinnumFieldDin3numShift))
}

const (
	RegisterDinnumFieldDin4numShift = 8
	RegisterDinnumFieldDin4numMask  = 0x300
)

// GetDin4num SPI_IO4 input delay number.
func (r *RegisterDinnumType) GetDin4num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin4numMask) >> RegisterDinnumFieldDin4numShift)
}

// SetDin4num SPI_IO4 input delay number.
func (r *RegisterDinnumType) SetDin4num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin4numMask)|(uint32(value)<<RegisterDinnumFieldDin4numShift))
}

const (
	RegisterDinnumFieldDin5numShift = 10
	RegisterDinnumFieldDin5numMask  = 0xc00
)

// GetDin5num SPI_IO5 input delay number.
func (r *RegisterDinnumType) GetDin5num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin5numMask) >> RegisterDinnumFieldDin5numShift)
}

// SetDin5num SPI_IO5 input delay number.
func (r *RegisterDinnumType) SetDin5num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin5numMask)|(uint32(value)<<RegisterDinnumFieldDin5numShift))
}

const (
	RegisterDinnumFieldDin6numShift = 12
	RegisterDinnumFieldDin6numMask  = 0x3000
)

// GetDin6num SPI_IO6 input delay number.
func (r *RegisterDinnumType) GetDin6num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin6numMask) >> RegisterDinnumFieldDin6numShift)
}

// SetDin6num SPI_IO6 input delay number.
func (r *RegisterDinnumType) SetDin6num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin6numMask)|(uint32(value)<<RegisterDinnumFieldDin6numShift))
}

const (
	RegisterDinnumFieldDin7numShift = 14
	RegisterDinnumFieldDin7numMask  = 0xc000
)

// GetDin7num SPI_IO7 input delay number.
func (r *RegisterDinnumType) GetDin7num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDin7numMask) >> RegisterDinnumFieldDin7numShift)
}

// SetDin7num SPI_IO7 input delay number.
func (r *RegisterDinnumType) SetDin7num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDin7numMask)|(uint32(value)<<RegisterDinnumFieldDin7numShift))
}

const (
	RegisterDinnumFieldDinsnumShift = 16
	RegisterDinnumFieldDinsnumMask  = 0x30000
)

// GetDinsnum SPI_DQS input delay number.
func (r *RegisterDinnumType) GetDinsnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDinnumFieldDinsnumMask) >> RegisterDinnumFieldDinsnumShift)
}

// SetDinsnum SPI_DQS input delay number.
func (r *RegisterDinnumType) SetDinsnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDinnumFieldDinsnumMask)|(uint32(value)<<RegisterDinnumFieldDinsnumShift))
}

// RegisterDoutmodeType MSPI output timing delay mode control register when accesses to flash.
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

// GetDout0mode SPI_D output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout0mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout0modeMask) != 0
}

// SetDout0mode SPI_D output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout1mode SPI_Q output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout1mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout1modeMask) != 0
}

// SetDout1mode SPI_Q output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout2mode SPI_WP output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout2mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout2modeMask) != 0
}

// SetDout2mode SPI_WP output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout3mode SPI_HD output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout3mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout3modeMask) != 0
}

// SetDout3mode SPI_HD output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout4mode SPI_IO4 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout4mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout4modeMask) != 0
}

// SetDout4mode SPI_IO4 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout5mode SPI_IO5 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout5mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout5modeMask) != 0
}

// SetDout5mode SPI_IO5 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout6mode SPI_IO6 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout6mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout6modeMask) != 0
}

// SetDout6mode SPI_IO6 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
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

// GetDout7mode SPI_IO7 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDout7mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDout7modeMask) != 0
}

// SetDout7mode SPI_IO7 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) SetDout7mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDout7modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDout7modeMask)
	}
}

const (
	RegisterDoutmodeFieldDoutsmodeShift = 8
	RegisterDoutmodeFieldDoutsmodeMask  = 0x100
)

// GetDoutsmode SPI_DQS output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) GetDoutsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoutmodeFieldDoutsmodeMask) != 0
}

// SetDoutsmode SPI_DQS output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterDoutmodeType) SetDoutsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoutmodeFieldDoutsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoutmodeFieldDoutsmodeMask)
	}
}

// RegisterSpismemtimingcaliType SPI0 Ext_RAM timing compensation register.
type RegisterSpismemtimingcaliType uint32

func (r *RegisterSpismemtimingcaliType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemtimingcaliType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemtimingcaliType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemtimingcaliType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemtimingcaliType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemtimingcaliFieldSpismemtimingclkenaShift = 0
	RegisterSpismemtimingcaliFieldSpismemtimingclkenaMask  = 0x1
)

// GetSpismemtimingclkena Set this bit to power on HCLK. When PLL is powered on, the frequency of HCLK equals to that of PLL. Otherwise, the frequency equals to that of XTAL.
func (r *RegisterSpismemtimingcaliType) GetSpismemtimingclkena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemtimingcaliFieldSpismemtimingclkenaMask) != 0
}

// SetSpismemtimingclkena Set this bit to power on HCLK. When PLL is powered on, the frequency of HCLK equals to that of PLL. Otherwise, the frequency equals to that of XTAL.
func (r *RegisterSpismemtimingcaliType) SetSpismemtimingclkena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemtimingcaliFieldSpismemtimingclkenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemtimingcaliFieldSpismemtimingclkenaMask)
	}
}

const (
	RegisterSpismemtimingcaliFieldSpismemtimingcaliShift = 1
	RegisterSpismemtimingcaliFieldSpismemtimingcaliMask  = 0x2
)

// GetSpismemtimingcali Set this bit to add extra SPI_CLK cycles in DUMMY phase for all reading operations.
func (r *RegisterSpismemtimingcaliType) GetSpismemtimingcali() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemtimingcaliFieldSpismemtimingcaliMask) != 0
}

// SetSpismemtimingcali Set this bit to add extra SPI_CLK cycles in DUMMY phase for all reading operations.
func (r *RegisterSpismemtimingcaliType) SetSpismemtimingcali(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemtimingcaliFieldSpismemtimingcaliMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemtimingcaliFieldSpismemtimingcaliMask)
	}
}

const (
	RegisterSpismemtimingcaliFieldSpismemextradummycyclelenShift = 2
	RegisterSpismemtimingcaliFieldSpismemextradummycyclelenMask  = 0x1c
)

// GetSpismemextradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation, when SPI0 accesses to Ext_RAM. Active when SPI_SMEM_TIMING_CALI bit is set.
func (r *RegisterSpismemtimingcaliType) GetSpismemextradummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemtimingcaliFieldSpismemextradummycyclelenMask) >> RegisterSpismemtimingcaliFieldSpismemextradummycyclelenShift)
}

// SetSpismemextradummycyclelen Extra SPI_CLK cycles added in DUMMY phase for timing compensation, when SPI0 accesses to Ext_RAM. Active when SPI_SMEM_TIMING_CALI bit is set.
func (r *RegisterSpismemtimingcaliType) SetSpismemextradummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemtimingcaliFieldSpismemextradummycyclelenMask)|(uint32(value)<<RegisterSpismemtimingcaliFieldSpismemextradummycyclelenShift))
}

// RegisterSpismemdinmodeType MSPI input timing delay mode control register when accesses to Ext_RAM.
type RegisterSpismemdinmodeType uint32

func (r *RegisterSpismemdinmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemdinmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemdinmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemdinmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemdinmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemdinmodeFieldSpismemdin0modeShift = 0
	RegisterSpismemdinmodeFieldSpismemdin0modeMask  = 0x7
)

// GetSpismemdin0mode SPI_D input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin0modeMask) >> RegisterSpismemdinmodeFieldSpismemdin0modeShift)
}

// SetSpismemdin0mode SPI_D input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN0_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin0modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin0modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin1modeShift = 3
	RegisterSpismemdinmodeFieldSpismemdin1modeMask  = 0x38
)

// GetSpismemdin1mode SPI_Q input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin1modeMask) >> RegisterSpismemdinmodeFieldSpismemdin1modeShift)
}

// SetSpismemdin1mode SPI_Q input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN3_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin1modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin1modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin2modeShift = 6
	RegisterSpismemdinmodeFieldSpismemdin2modeMask  = 0x1c0
)

// GetSpismemdin2mode SPI_WP input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin2modeMask) >> RegisterSpismemdinmodeFieldSpismemdin2modeShift)
}

// SetSpismemdin2mode SPI_WP input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN6_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin2modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin2modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin3modeShift = 9
	RegisterSpismemdinmodeFieldSpismemdin3modeMask  = 0xe00
)

// GetSpismemdin3mode SPI_HD input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin3modeMask) >> RegisterSpismemdinmodeFieldSpismemdin3modeShift)
}

// SetSpismemdin3mode SPI_HD input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN9_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin3modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin3modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin4modeShift = 12
	RegisterSpismemdinmodeFieldSpismemdin4modeMask  = 0x7000
)

// GetSpismemdin4mode SPI_IO4 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin4modeMask) >> RegisterSpismemdinmodeFieldSpismemdin4modeShift)
}

// SetSpismemdin4mode SPI_IO4 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN12_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin4modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin4modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin5modeShift = 15
	RegisterSpismemdinmodeFieldSpismemdin5modeMask  = 0x38000
)

// GetSpismemdin5mode SPI_IO5 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin5modeMask) >> RegisterSpismemdinmodeFieldSpismemdin5modeShift)
}

// SetSpismemdin5mode SPI_IO5 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN15_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin5modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin5modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin6modeShift = 18
	RegisterSpismemdinmodeFieldSpismemdin6modeMask  = 0x1c0000
)

// GetSpismemdin6mode SPI_IO6 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin6modeMask) >> RegisterSpismemdinmodeFieldSpismemdin6modeShift)
}

// SetSpismemdin6mode SPI_IO6 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN18_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin6modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin6modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdin7modeShift = 21
	RegisterSpismemdinmodeFieldSpismemdin7modeMask  = 0xe00000
)

// GetSpismemdin7mode SPI_IO7 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdin7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdin7modeMask) >> RegisterSpismemdinmodeFieldSpismemdin7modeShift)
}

// SetSpismemdin7mode SPI_IO7 input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DIN21_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdin7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdin7modeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdin7modeShift))
}

const (
	RegisterSpismemdinmodeFieldSpismemdinsmodeShift = 24
	RegisterSpismemdinmodeFieldSpismemdinsmodeMask  = 0x7000000
)

// GetSpismemdinsmode SPI_DQS input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DINS_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) GetSpismemdinsmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinmodeFieldSpismemdinsmodeMask) >> RegisterSpismemdinmodeFieldSpismemdinsmodeShift)
}

// SetSpismemdinsmode SPI_DQS input delay mode. 0: No delay. 1: Delay for (SPI_SMEM_DINS_NUM+1) cycles at MSPI_CORE_CLK negative edge. 2: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK positive edge. 3: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK positive edge and one cycle at MSPI_CORE_CLK negative edge. 4: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK positive edge. 5: Delay for (SPI_SMEM_DINS_NUM+1) cycles at HCLK negative edge and one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdinmodeType) SetSpismemdinsmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinmodeFieldSpismemdinsmodeMask)|(uint32(value)<<RegisterSpismemdinmodeFieldSpismemdinsmodeShift))
}

// RegisterSpismemdinnumType MSPI input timing delay number control register when accesses to Ext_RAM.
type RegisterSpismemdinnumType uint32

func (r *RegisterSpismemdinnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemdinnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemdinnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemdinnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemdinnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemdinnumFieldSpismemdin0numShift = 0
	RegisterSpismemdinnumFieldSpismemdin0numMask  = 0x3
)

// GetSpismemdin0num SPI_D input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin0num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin0numMask) >> RegisterSpismemdinnumFieldSpismemdin0numShift)
}

// SetSpismemdin0num SPI_D input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin0num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin0numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin0numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin1numShift = 2
	RegisterSpismemdinnumFieldSpismemdin1numMask  = 0xc
)

// GetSpismemdin1num SPI_Q input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin1numMask) >> RegisterSpismemdinnumFieldSpismemdin1numShift)
}

// SetSpismemdin1num SPI_Q input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin1num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin1numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin1numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin2numShift = 4
	RegisterSpismemdinnumFieldSpismemdin2numMask  = 0x30
)

// GetSpismemdin2num SPI_WP input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin2num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin2numMask) >> RegisterSpismemdinnumFieldSpismemdin2numShift)
}

// SetSpismemdin2num SPI_WP input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin2num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin2numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin2numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin3numShift = 6
	RegisterSpismemdinnumFieldSpismemdin3numMask  = 0xc0
)

// GetSpismemdin3num SPI_HD input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin3num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin3numMask) >> RegisterSpismemdinnumFieldSpismemdin3numShift)
}

// SetSpismemdin3num SPI_HD input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin3num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin3numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin3numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin4numShift = 8
	RegisterSpismemdinnumFieldSpismemdin4numMask  = 0x300
)

// GetSpismemdin4num SPI_IO4 input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin4num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin4numMask) >> RegisterSpismemdinnumFieldSpismemdin4numShift)
}

// SetSpismemdin4num SPI_IO4 input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin4num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin4numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin4numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin5numShift = 10
	RegisterSpismemdinnumFieldSpismemdin5numMask  = 0xc00
)

// GetSpismemdin5num SPI_IO5 input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin5num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin5numMask) >> RegisterSpismemdinnumFieldSpismemdin5numShift)
}

// SetSpismemdin5num SPI_IO5 input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin5num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin5numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin5numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin6numShift = 12
	RegisterSpismemdinnumFieldSpismemdin6numMask  = 0x3000
)

// GetSpismemdin6num SPI_IO6 input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin6num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin6numMask) >> RegisterSpismemdinnumFieldSpismemdin6numShift)
}

// SetSpismemdin6num SPI_IO6 input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin6num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin6numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin6numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdin7numShift = 14
	RegisterSpismemdinnumFieldSpismemdin7numMask  = 0xc000
)

// GetSpismemdin7num SPI_IO7 input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdin7num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdin7numMask) >> RegisterSpismemdinnumFieldSpismemdin7numShift)
}

// SetSpismemdin7num SPI_IO7 input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdin7num(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdin7numMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdin7numShift))
}

const (
	RegisterSpismemdinnumFieldSpismemdinsnumShift = 16
	RegisterSpismemdinnumFieldSpismemdinsnumMask  = 0x30000
)

// GetSpismemdinsnum SPI_DQS input delay number.
func (r *RegisterSpismemdinnumType) GetSpismemdinsnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdinnumFieldSpismemdinsnumMask) >> RegisterSpismemdinnumFieldSpismemdinsnumShift)
}

// SetSpismemdinsnum SPI_DQS input delay number.
func (r *RegisterSpismemdinnumType) SetSpismemdinsnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdinnumFieldSpismemdinsnumMask)|(uint32(value)<<RegisterSpismemdinnumFieldSpismemdinsnumShift))
}

// RegisterSpismemdoutmodeType MSPI output timing delay mode control register when accesses to Ext_RAM.
type RegisterSpismemdoutmodeType uint32

func (r *RegisterSpismemdoutmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemdoutmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemdoutmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemdoutmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemdoutmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout0modeShift = 0
	RegisterSpismemdoutmodeFieldSpismemdout0modeMask  = 0x1
)

// GetSpismemdout0mode SPI_D output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout0mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout0modeMask) != 0
}

// SetSpismemdout0mode SPI_D output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout0mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout0modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout0modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout1modeShift = 1
	RegisterSpismemdoutmodeFieldSpismemdout1modeMask  = 0x2
)

// GetSpismemdout1mode SPI_Q output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout1mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout1modeMask) != 0
}

// SetSpismemdout1mode SPI_Q output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout1mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout1modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout1modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout2modeShift = 2
	RegisterSpismemdoutmodeFieldSpismemdout2modeMask  = 0x4
)

// GetSpismemdout2mode SPI_WP output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout2mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout2modeMask) != 0
}

// SetSpismemdout2mode SPI_WP output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout2mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout2modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout2modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout3modeShift = 3
	RegisterSpismemdoutmodeFieldSpismemdout3modeMask  = 0x8
)

// GetSpismemdout3mode SPI_HD output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout3mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout3modeMask) != 0
}

// SetSpismemdout3mode SPI_HD output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout3mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout3modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout3modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout4modeShift = 4
	RegisterSpismemdoutmodeFieldSpismemdout4modeMask  = 0x10
)

// GetSpismemdout4mode SPI_IO4 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout4mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout4modeMask) != 0
}

// SetSpismemdout4mode SPI_IO4 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout4mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout4modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout4modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout5modeShift = 5
	RegisterSpismemdoutmodeFieldSpismemdout5modeMask  = 0x20
)

// GetSpismemdout5mode SPI_IO5 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout5mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout5modeMask) != 0
}

// SetSpismemdout5mode SPI_IO5 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout5mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout5modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout5modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout6modeShift = 6
	RegisterSpismemdoutmodeFieldSpismemdout6modeMask  = 0x40
)

// GetSpismemdout6mode SPI_IO6 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout6mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout6modeMask) != 0
}

// SetSpismemdout6mode SPI_IO6 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout6mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout6modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout6modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdout7modeShift = 7
	RegisterSpismemdoutmodeFieldSpismemdout7modeMask  = 0x80
)

// GetSpismemdout7mode SPI_IO7 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdout7mode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdout7modeMask) != 0
}

// SetSpismemdout7mode SPI_IO7 output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdout7mode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdout7modeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdout7modeMask)
	}
}

const (
	RegisterSpismemdoutmodeFieldSpismemdoutsmodeShift = 8
	RegisterSpismemdoutmodeFieldSpismemdoutsmodeMask  = 0x100
)

// GetSpismemdoutsmode SPI_DQS output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) GetSpismemdoutsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemdoutmodeFieldSpismemdoutsmodeMask) != 0
}

// SetSpismemdoutsmode SPI_DQS output delay mode. 0: No delay. 1: Delay one cycle at MSPI_CORE_CLK negative edge.
func (r *RegisterSpismemdoutmodeType) SetSpismemdoutsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemdoutmodeFieldSpismemdoutsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemdoutmodeFieldSpismemdoutsmodeMask)
	}
}

// RegisterEccctrlType MSPI ECC control register
type RegisterEccctrlType uint32

func (r *RegisterEccctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEccctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEccctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEccctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEccctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEccctrlFieldEccerrintnumShift = 0
	RegisterEccctrlFieldEccerrintnumMask  = 0xff
)

// GetEccerrintnum Set the error times of MSPI ECC read to generate MSPI SPI_MEM_ECC_ERR_INT interrupt.
func (r *RegisterEccctrlType) GetEccerrintnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEccctrlFieldEccerrintnumMask) >> RegisterEccctrlFieldEccerrintnumShift)
}

// SetEccerrintnum Set the error times of MSPI ECC read to generate MSPI SPI_MEM_ECC_ERR_INT interrupt.
func (r *RegisterEccctrlType) SetEccerrintnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEccctrlFieldEccerrintnumMask)|(uint32(value)<<RegisterEccctrlFieldEccerrintnumShift))
}

const (
	RegisterEccctrlFieldSpifmemeccerrintenShift = 8
	RegisterEccctrlFieldSpifmemeccerrintenMask  = 0x100
)

// GetSpifmemeccerrinten Set this bit to calculate the error times of MSPI ECC read when accesses to flash.
func (r *RegisterEccctrlType) GetSpifmemeccerrinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEccctrlFieldSpifmemeccerrintenMask) != 0
}

// SetSpifmemeccerrinten Set this bit to calculate the error times of MSPI ECC read when accesses to flash.
func (r *RegisterEccctrlType) SetSpifmemeccerrinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEccctrlFieldSpifmemeccerrintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEccctrlFieldSpifmemeccerrintenMask)
	}
}

// RegisterEccerraddrType MSPI ECC error address register
type RegisterEccerraddrType uint32

func (r *RegisterEccerraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEccerraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEccerraddrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEccerraddrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterEccerraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEccerraddrFieldEccerraddrShift = 0
	RegisterEccerraddrFieldEccerraddrMask  = 0xffffffff
)

// GetEccerraddr These bits show the first MSPI ECC error address when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM, including ECC byte error and data error. It is cleared by when SPI_MEM_ECC_ERR_INT_CLR bit is set.
func (r *RegisterEccerraddrType) GetEccerraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEccerraddrFieldEccerraddrMask) >> RegisterEccerraddrFieldEccerraddrShift)
}

// ClearEccerraddr These bits show the first MSPI ECC error address when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM, including ECC byte error and data error. It is cleared by when SPI_MEM_ECC_ERR_INT_CLR bit is set.
//
// ClearEccerraddr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterEccerraddrType) ClearEccerraddr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterEccerraddrFieldEccerraddrShift) & RegisterEccerraddrFieldEccerraddrMask))
}

// RegisterEccerrbitType MSPI ECC error bits register
type RegisterEccerrbitType uint32

func (r *RegisterEccerrbitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEccerrbitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEccerrbitType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEccerrbitType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterEccerrbitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEccerrbitFieldEccdataerrbitShift = 6
	RegisterEccerrbitFieldEccdataerrbitMask  = 0x1fc0
)

// GetEccdataerrbit It records the first ECC data error bit number when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM. The value ranges from 0~127, corresponding to the bit number in 16 data bytes. It is cleared by SPI_MEM_ECC_ERR_INT_CLR bit.
func (r *RegisterEccerrbitType) GetEccdataerrbit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrbitFieldEccdataerrbitMask) >> RegisterEccerrbitFieldEccdataerrbitShift)
}

// ClearEccdataerrbit It records the first ECC data error bit number when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM. The value ranges from 0~127, corresponding to the bit number in 16 data bytes. It is cleared by SPI_MEM_ECC_ERR_INT_CLR bit.
//
// ClearEccdataerrbit clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterEccerrbitType) ClearEccdataerrbit(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterEccerrbitFieldEccdataerrbitShift) & RegisterEccerrbitFieldEccdataerrbitMask))
}

const (
	RegisterEccerrbitFieldEccchkerrbitShift = 13
	RegisterEccerrbitFieldEccchkerrbitMask  = 0xe000
)

// GetEccchkerrbit When SPI_MEM_ECC_BYTE_ERR is set, these bits show the error bit number of ECC byte.
func (r *RegisterEccerrbitType) GetEccchkerrbit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrbitFieldEccchkerrbitMask) >> RegisterEccerrbitFieldEccchkerrbitShift)
}

// ClearEccchkerrbit When SPI_MEM_ECC_BYTE_ERR is set, these bits show the error bit number of ECC byte.
//
// ClearEccchkerrbit clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterEccerrbitType) ClearEccchkerrbit(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterEccerrbitFieldEccchkerrbitShift) & RegisterEccerrbitFieldEccchkerrbitMask))
}

const (
	RegisterEccerrbitFieldEccbyteerrShift = 16
	RegisterEccerrbitFieldEccbyteerrMask  = 0x10000
)

// GetEccbyteerr It records the first ECC byte error when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM. It is cleared by SPI_MEM_ECC_ERR_INT_CLR bit.
func (r *RegisterEccerrbitType) GetEccbyteerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEccerrbitFieldEccbyteerrMask) != 0
}

// ClearEccbyteerr It records the first ECC byte error when SPI_FMEM_ECC_ERR_INT_EN/SPI_SMEM_ECC_ERR_INT_EN is set and accessed to flash/Ext_RAM. It is cleared by SPI_MEM_ECC_ERR_INT_CLR bit.
//
// ClearEccbyteerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEccerrbitType) ClearEccbyteerr() {
	volatile.StoreUint32((*uint32)(r), RegisterEccerrbitFieldEccbyteerrMask)
}

const (
	RegisterEccerrbitFieldEccerrcntShift = 17
	RegisterEccerrbitFieldEccerrcntMask  = 0x1fe0000
)

// GetEccerrcnt This bits show the error times of MSPI ECC read, including ECC byte error and data byte error. It is cleared by when SPI_MEM_ECC_ERR_INT_CLR bit is set.
func (r *RegisterEccerrbitType) GetEccerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrbitFieldEccerrcntMask) >> RegisterEccerrbitFieldEccerrcntShift)
}

// RegisterSpismemacType MSPI external RAM ECC and SPI CS timing control register
type RegisterSpismemacType uint32

func (r *RegisterSpismemacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemacFieldSpismemcssetupShift = 0
	RegisterSpismemacFieldSpismemcssetupMask  = 0x1
)

// GetSpismemcssetup Set this bit to keep SPI_CS low when MSPI is in PREP state.
func (r *RegisterSpismemacType) GetSpismemcssetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemcssetupMask) != 0
}

// SetSpismemcssetup Set this bit to keep SPI_CS low when MSPI is in PREP state.
func (r *RegisterSpismemacType) SetSpismemcssetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemacFieldSpismemcssetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemcssetupMask)
	}
}

const (
	RegisterSpismemacFieldSpismemcsholdShift = 1
	RegisterSpismemacFieldSpismemcsholdMask  = 0x2
)

// GetSpismemcshold Set this bit to keep SPI_CS low when MSPI is in DONE state.
func (r *RegisterSpismemacType) GetSpismemcshold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemcsholdMask) != 0
}

// SetSpismemcshold Set this bit to keep SPI_CS low when MSPI is in DONE state.
func (r *RegisterSpismemacType) SetSpismemcshold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemacFieldSpismemcsholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemcsholdMask)
	}
}

const (
	RegisterSpismemacFieldSpismemcssetuptimeShift = 2
	RegisterSpismemacFieldSpismemcssetuptimeMask  = 0x7c
)

// GetSpismemcssetuptime (cycles-1) of PREP phase by SPI_CLK, which is the SPI_CS setup time. These bits are combined with SPI_MEM_CS_SETUP bit.
func (r *RegisterSpismemacType) GetSpismemcssetuptime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemcssetuptimeMask) >> RegisterSpismemacFieldSpismemcssetuptimeShift)
}

// SetSpismemcssetuptime (cycles-1) of PREP phase by SPI_CLK, which is the SPI_CS setup time. These bits are combined with SPI_MEM_CS_SETUP bit.
func (r *RegisterSpismemacType) SetSpismemcssetuptime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemcssetuptimeMask)|(uint32(value)<<RegisterSpismemacFieldSpismemcssetuptimeShift))
}

const (
	RegisterSpismemacFieldSpismemcsholdtimeShift = 7
	RegisterSpismemacFieldSpismemcsholdtimeMask  = 0xf80
)

// GetSpismemcsholdtime SPI Bus CS (SPI_CS) signal is delayed to inactive by SPI Bus clock (SPI_CLK), which is the SPI_CS hold time in non-ECC mode. These bits are combined with SPI_MEM_CS_HOLD bit.
func (r *RegisterSpismemacType) GetSpismemcsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemcsholdtimeMask) >> RegisterSpismemacFieldSpismemcsholdtimeShift)
}

// SetSpismemcsholdtime SPI Bus CS (SPI_CS) signal is delayed to inactive by SPI Bus clock (SPI_CLK), which is the SPI_CS hold time in non-ECC mode. These bits are combined with SPI_MEM_CS_HOLD bit.
func (r *RegisterSpismemacType) SetSpismemcsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemcsholdtimeMask)|(uint32(value)<<RegisterSpismemacFieldSpismemcsholdtimeShift))
}

const (
	RegisterSpismemacFieldSpismemecccsholdtimeShift = 12
	RegisterSpismemacFieldSpismemecccsholdtimeMask  = 0x7000
)

// GetSpismemecccsholdtime SPI_SMEM_CS_HOLD_TIME + SPI_SMEM_ECC_CS_HOLD_TIME is the MSPI CS hold cycles in ECC mode when accesses to external RAM.
func (r *RegisterSpismemacType) GetSpismemecccsholdtime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemecccsholdtimeMask) >> RegisterSpismemacFieldSpismemecccsholdtimeShift)
}

// SetSpismemecccsholdtime SPI_SMEM_CS_HOLD_TIME + SPI_SMEM_ECC_CS_HOLD_TIME is the MSPI CS hold cycles in ECC mode when accesses to external RAM.
func (r *RegisterSpismemacType) SetSpismemecccsholdtime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemecccsholdtimeMask)|(uint32(value)<<RegisterSpismemacFieldSpismemecccsholdtimeShift))
}

const (
	RegisterSpismemacFieldSpismemeccskippagecornerShift = 15
	RegisterSpismemacFieldSpismemeccskippagecornerMask  = 0x8000
)

// GetSpismemeccskippagecorner 1: MSPI skips page corner when accesses to external RAM. 0: Not skip page corner when accesses to external RAM.
func (r *RegisterSpismemacType) GetSpismemeccskippagecorner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemeccskippagecornerMask) != 0
}

// SetSpismemeccskippagecorner 1: MSPI skips page corner when accesses to external RAM. 0: Not skip page corner when accesses to external RAM.
func (r *RegisterSpismemacType) SetSpismemeccskippagecorner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemacFieldSpismemeccskippagecornerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemeccskippagecornerMask)
	}
}

const (
	RegisterSpismemacFieldSpismemecc16to18byteenShift = 16
	RegisterSpismemacFieldSpismemecc16to18byteenMask  = 0x10000
)

// GetSpismemecc16to18byteen Set this bit to enable MSPI ECC 16 bytes data with 2 ECC bytes mode when accesses to external RAM.
func (r *RegisterSpismemacType) GetSpismemecc16to18byteen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemecc16to18byteenMask) != 0
}

// SetSpismemecc16to18byteen Set this bit to enable MSPI ECC 16 bytes data with 2 ECC bytes mode when accesses to external RAM.
func (r *RegisterSpismemacType) SetSpismemecc16to18byteen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemacFieldSpismemecc16to18byteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemecc16to18byteenMask)
	}
}

const (
	RegisterSpismemacFieldSpismemeccerrintenShift = 24
	RegisterSpismemacFieldSpismemeccerrintenMask  = 0x1000000
)

// GetSpismemeccerrinten Set this bit to calculate the error times of MSPI ECC read when accesses to external RAM.
func (r *RegisterSpismemacType) GetSpismemeccerrinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemeccerrintenMask) != 0
}

// SetSpismemeccerrinten Set this bit to calculate the error times of MSPI ECC read when accesses to external RAM.
func (r *RegisterSpismemacType) SetSpismemeccerrinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemacFieldSpismemeccerrintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemeccerrintenMask)
	}
}

const (
	RegisterSpismemacFieldSpismemcsholddelayShift = 25
	RegisterSpismemacFieldSpismemcsholddelayMask  = 0x7e000000
)

// GetSpismemcsholddelay These bits are used to set the minimum CS high time tSHSL between SPI burst transfer when accesses to external RAM. tSHSL is (SPI_SMEM_CS_HOLD_DELAY[5:0] + 1) MSPI core clock cycles.
func (r *RegisterSpismemacType) GetSpismemcsholddelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemacFieldSpismemcsholddelayMask) >> RegisterSpismemacFieldSpismemcsholddelayShift)
}

// SetSpismemcsholddelay These bits are used to set the minimum CS high time tSHSL between SPI burst transfer when accesses to external RAM. tSHSL is (SPI_SMEM_CS_HOLD_DELAY[5:0] + 1) MSPI core clock cycles.
func (r *RegisterSpismemacType) SetSpismemcsholddelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemacFieldSpismemcsholddelayMask)|(uint32(value)<<RegisterSpismemacFieldSpismemcsholddelayShift))
}

// RegisterDdrType SPI0 flash DDR mode control register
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

// GetSpifmemddren 1: in ddr mode, 0 in sdr mode
func (r *RegisterDdrType) GetSpifmemddren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrenMask) != 0
}

// SetSpifmemddren 1: in ddr mode, 0 in sdr mode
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

// GetSpifmemvardummy Set the bit to enable variable dummy cycle in DDR mode.
func (r *RegisterDdrType) GetSpifmemvardummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemvardummyMask) != 0
}

// SetSpifmemvardummy Set the bit to enable variable dummy cycle in DDR mode.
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

// GetSpifmemddrwdatswp Set the bit to swap TX data of a word in DDR mode.
func (r *RegisterDdrType) GetSpifmemddrwdatswp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrwdatswpMask) != 0
}

// SetSpifmemddrwdatswp Set the bit to swap TX data of a word in DDR mode.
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

// GetSpifmemddrcmddis the bit is used to disable dual edge in CMD phase when ddr mode.
func (r *RegisterDdrType) GetSpifmemddrcmddis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemddrcmddisMask) != 0
}

// SetSpifmemddrcmddis the bit is used to disable dual edge in CMD phase when ddr mode.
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
	RegisterDdrFieldSpifmemtxddrmskenShift = 12
	RegisterDdrFieldSpifmemtxddrmskenMask  = 0x1000
)

// GetSpifmemtxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR write mode, when accesses to flash.
func (r *RegisterDdrType) GetSpifmemtxddrmsken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemtxddrmskenMask) != 0
}

// SetSpifmemtxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR write mode, when accesses to flash.
func (r *RegisterDdrType) SetSpifmemtxddrmsken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemtxddrmskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemtxddrmskenMask)
	}
}

const (
	RegisterDdrFieldSpifmemrxddrmskenShift = 13
	RegisterDdrFieldSpifmemrxddrmskenMask  = 0x2000
)

// GetSpifmemrxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR read mode, when accesses to flash.
func (r *RegisterDdrType) GetSpifmemrxddrmsken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemrxddrmskenMask) != 0
}

// SetSpifmemrxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR read mode, when accesses to flash.
func (r *RegisterDdrType) SetSpifmemrxddrmsken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDdrFieldSpifmemrxddrmskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDdrFieldSpifmemrxddrmskenMask)
	}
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

// GetSpifmemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses to flash or SPI1 accesses flash or sram.
func (r *RegisterDdrType) GetSpifmemhyperbusdummy2x() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdrFieldSpifmemhyperbusdummy2xMask) != 0
}

// SetSpifmemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses to flash or SPI1 accesses flash or sram.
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

// RegisterSpismemddrType SPI0 external RAM DDR mode control register
type RegisterSpismemddrType uint32

func (r *RegisterSpismemddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpismemddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpismemddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpismemddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpismemddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpismemddrFieldEnShift = 0
	RegisterSpismemddrFieldEnMask  = 0x1
)

// GetEn 1: in ddr mode, 0 in sdr mode
func (r *RegisterSpismemddrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldEnMask) != 0
}

// SetEn 1: in ddr mode, 0 in sdr mode
func (r *RegisterSpismemddrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldEnMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemvardummyShift = 1
	RegisterSpismemddrFieldSpismemvardummyMask  = 0x2
)

// GetSpismemvardummy Set the bit to enable variable dummy cycle in spi ddr mode.
func (r *RegisterSpismemddrType) GetSpismemvardummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemvardummyMask) != 0
}

// SetSpismemvardummy Set the bit to enable variable dummy cycle in spi ddr mode.
func (r *RegisterSpismemddrType) SetSpismemvardummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemvardummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemvardummyMask)
	}
}

const (
	RegisterSpismemddrFieldRdatswpShift = 2
	RegisterSpismemddrFieldRdatswpMask  = 0x4
)

// GetRdatswp Set the bit to reorder rx data of the word in spi ddr mode.
func (r *RegisterSpismemddrType) GetRdatswp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldRdatswpMask) != 0
}

// SetRdatswp Set the bit to reorder rx data of the word in spi ddr mode.
func (r *RegisterSpismemddrType) SetRdatswp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldRdatswpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldRdatswpMask)
	}
}

const (
	RegisterSpismemddrFieldWdatswpShift = 3
	RegisterSpismemddrFieldWdatswpMask  = 0x8
)

// GetWdatswp Set the bit to reorder tx data of the word in spi ddr mode.
func (r *RegisterSpismemddrType) GetWdatswp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldWdatswpMask) != 0
}

// SetWdatswp Set the bit to reorder tx data of the word in spi ddr mode.
func (r *RegisterSpismemddrType) SetWdatswp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldWdatswpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldWdatswpMask)
	}
}

const (
	RegisterSpismemddrFieldCmddisShift = 4
	RegisterSpismemddrFieldCmddisMask  = 0x10
)

// GetCmddis the bit is used to disable dual edge in CMD phase when ddr mode.
func (r *RegisterSpismemddrType) GetCmddis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldCmddisMask) != 0
}

// SetCmddis the bit is used to disable dual edge in CMD phase when ddr mode.
func (r *RegisterSpismemddrType) SetCmddis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldCmddisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldCmddisMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemoutminbytelenShift = 5
	RegisterSpismemddrFieldSpismemoutminbytelenMask  = 0xfe0
)

// GetSpismemoutminbytelen It is the minimum output data length in the ddr psram.
func (r *RegisterSpismemddrType) GetSpismemoutminbytelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemoutminbytelenMask) >> RegisterSpismemddrFieldSpismemoutminbytelenShift)
}

// SetSpismemoutminbytelen It is the minimum output data length in the ddr psram.
func (r *RegisterSpismemddrType) SetSpismemoutminbytelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemoutminbytelenMask)|(uint32(value)<<RegisterSpismemddrFieldSpismemoutminbytelenShift))
}

const (
	RegisterSpismemddrFieldSpismemtxddrmskenShift = 12
	RegisterSpismemddrFieldSpismemtxddrmskenMask  = 0x1000
)

// GetSpismemtxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR write mode, when accesses to external RAM.
func (r *RegisterSpismemddrType) GetSpismemtxddrmsken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemtxddrmskenMask) != 0
}

// SetSpismemtxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR write mode, when accesses to external RAM.
func (r *RegisterSpismemddrType) SetSpismemtxddrmsken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemtxddrmskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemtxddrmskenMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemrxddrmskenShift = 13
	RegisterSpismemddrFieldSpismemrxddrmskenMask  = 0x2000
)

// GetSpismemrxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR read mode, when accesses to external RAM.
func (r *RegisterSpismemddrType) GetSpismemrxddrmsken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemrxddrmskenMask) != 0
}

// SetSpismemrxddrmsken Set this bit to mask the first or the last byte in MSPI ECC DDR read mode, when accesses to external RAM.
func (r *RegisterSpismemddrType) SetSpismemrxddrmsken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemrxddrmskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemrxddrmskenMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemusrddrdqsthdShift = 14
	RegisterSpismemddrFieldSpismemusrddrdqsthdMask  = 0x1fc000
)

// GetSpismemusrddrdqsthd The delay number of data strobe which from memory based on SPI_CLK.
func (r *RegisterSpismemddrType) GetSpismemusrddrdqsthd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemusrddrdqsthdMask) >> RegisterSpismemddrFieldSpismemusrddrdqsthdShift)
}

// SetSpismemusrddrdqsthd The delay number of data strobe which from memory based on SPI_CLK.
func (r *RegisterSpismemddrType) SetSpismemusrddrdqsthd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemusrddrdqsthdMask)|(uint32(value)<<RegisterSpismemddrFieldSpismemusrddrdqsthdShift))
}

const (
	RegisterSpismemddrFieldDqsloopShift = 21
	RegisterSpismemddrFieldDqsloopMask  = 0x200000
)

// GetDqsloop 1: Use internal signal as data strobe, the strobe can not be delayed by input timing module. 0: Use input SPI_DQS signal from PAD as data strobe, the strobe can be delayed by input timing module
func (r *RegisterSpismemddrType) GetDqsloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldDqsloopMask) != 0
}

// SetDqsloop 1: Use internal signal as data strobe, the strobe can not be delayed by input timing module. 0: Use input SPI_DQS signal from PAD as data strobe, the strobe can be delayed by input timing module
func (r *RegisterSpismemddrType) SetDqsloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldDqsloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldDqsloopMask)
	}
}

const (
	RegisterSpismemddrFieldDqsloopmodeShift = 22
	RegisterSpismemddrFieldDqsloopmodeMask  = 0x400000
)

// GetDqsloopmode When SPI_SMEM_DDR_DQS_LOOP and SPI_SMEM_DDR_EN are set, 1: Use internal SPI_CLK as data strobe. 0: Use internal ~SPI_CLK as data strobe. Otherwise this bit is not active.
func (r *RegisterSpismemddrType) GetDqsloopmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldDqsloopmodeMask) != 0
}

// SetDqsloopmode When SPI_SMEM_DDR_DQS_LOOP and SPI_SMEM_DDR_EN are set, 1: Use internal SPI_CLK as data strobe. 0: Use internal ~SPI_CLK as data strobe. Otherwise this bit is not active.
func (r *RegisterSpismemddrType) SetDqsloopmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldDqsloopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldDqsloopmodeMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemclkdiffenShift = 24
	RegisterSpismemddrFieldSpismemclkdiffenMask  = 0x1000000
)

// GetSpismemclkdiffen Set this bit to enable the differential SPI_CLK#.
func (r *RegisterSpismemddrType) GetSpismemclkdiffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemclkdiffenMask) != 0
}

// SetSpismemclkdiffen Set this bit to enable the differential SPI_CLK#.
func (r *RegisterSpismemddrType) SetSpismemclkdiffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemclkdiffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemclkdiffenMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemhyperbusmodeShift = 25
	RegisterSpismemddrFieldSpismemhyperbusmodeMask  = 0x2000000
)

// GetSpismemhyperbusmode Set this bit to enable the SPI HyperBus mode.
func (r *RegisterSpismemddrType) GetSpismemhyperbusmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemhyperbusmodeMask) != 0
}

// SetSpismemhyperbusmode Set this bit to enable the SPI HyperBus mode.
func (r *RegisterSpismemddrType) SetSpismemhyperbusmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemhyperbusmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemhyperbusmodeMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemdqscainShift = 26
	RegisterSpismemddrFieldSpismemdqscainMask  = 0x4000000
)

// GetSpismemdqscain Set this bit to enable the input of SPI_DQS signal in SPI phases of CMD and ADDR.
func (r *RegisterSpismemddrType) GetSpismemdqscain() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemdqscainMask) != 0
}

// SetSpismemdqscain Set this bit to enable the input of SPI_DQS signal in SPI phases of CMD and ADDR.
func (r *RegisterSpismemddrType) SetSpismemdqscain(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemdqscainMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemdqscainMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemhyperbusdummy2xShift = 27
	RegisterSpismemddrFieldSpismemhyperbusdummy2xMask  = 0x8000000
)

// GetSpismemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses to flash or SPI1 accesses flash or sram.
func (r *RegisterSpismemddrType) GetSpismemhyperbusdummy2x() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemhyperbusdummy2xMask) != 0
}

// SetSpismemhyperbusdummy2x Set this bit to enable the vary dummy function in SPI HyperBus mode, when SPI0 accesses to flash or SPI1 accesses flash or sram.
func (r *RegisterSpismemddrType) SetSpismemhyperbusdummy2x(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemhyperbusdummy2xMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemhyperbusdummy2xMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemclkdiffinvShift = 28
	RegisterSpismemddrFieldSpismemclkdiffinvMask  = 0x10000000
)

// GetSpismemclkdiffinv Set this bit to invert SPI_DIFF when accesses to external RAM. .
func (r *RegisterSpismemddrType) GetSpismemclkdiffinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemclkdiffinvMask) != 0
}

// SetSpismemclkdiffinv Set this bit to invert SPI_DIFF when accesses to external RAM. .
func (r *RegisterSpismemddrType) SetSpismemclkdiffinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemclkdiffinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemclkdiffinvMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemoctaramaddrShift = 29
	RegisterSpismemddrFieldSpismemoctaramaddrMask  = 0x20000000
)

// GetSpismemoctaramaddr Set this bit to enable octa_ram address out when accesses to external RAM, which means ADDR_OUT[31:0] = {spi_usr_addr_value[25:4], 6'd0, spi_usr_addr_value[3:1], 1'b0}.
func (r *RegisterSpismemddrType) GetSpismemoctaramaddr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemoctaramaddrMask) != 0
}

// SetSpismemoctaramaddr Set this bit to enable octa_ram address out when accesses to external RAM, which means ADDR_OUT[31:0] = {spi_usr_addr_value[25:4], 6'd0, spi_usr_addr_value[3:1], 1'b0}.
func (r *RegisterSpismemddrType) SetSpismemoctaramaddr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemoctaramaddrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemoctaramaddrMask)
	}
}

const (
	RegisterSpismemddrFieldSpismemhyperbuscaShift = 30
	RegisterSpismemddrFieldSpismemhyperbuscaMask  = 0x40000000
)

// GetSpismemhyperbusca Set this bit to enable HyperRAM address out when accesses to external RAM, which means ADDR_OUT[31:0] = {spi_usr_addr_value[19:4], 13'd0, spi_usr_addr_value[3:1]}.
func (r *RegisterSpismemddrType) GetSpismemhyperbusca() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpismemddrFieldSpismemhyperbuscaMask) != 0
}

// SetSpismemhyperbusca Set this bit to enable HyperRAM address out when accesses to external RAM, which means ADDR_OUT[31:0] = {spi_usr_addr_value[19:4], 13'd0, spi_usr_addr_value[3:1]}.
func (r *RegisterSpismemddrType) SetSpismemhyperbusca(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpismemddrFieldSpismemhyperbuscaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpismemddrFieldSpismemhyperbuscaMask)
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
	RegisterCoreclkselFieldCoreclkselShift = 0
	RegisterCoreclkselFieldCoreclkselMask  = 0x3
)

// GetCoreclksel When the digital system clock selects PLL clock and the frequency of PLL clock is 480MHz, the value of SPI_MEM_CORE_CLK_SEL: 0: SPI0/1 module clock (MSPI_CORE_CLK) is 80MHz. 1: MSPI_CORE_CLK is 120MHz. 2: MSPI_CORE_CLK is 160MHz. 3: MSPI_CORE_CLK is 240MHz. When the digital system clock selects PLL clock and the frequency of PLL clock is 320MHz, the value of SPI_MEM_CORE_CLK_SEL: 0: MSPI_CORE_CLK is 80MHz. 1: MSPI_CORE_CLK is 80MHz. 2: MSPI_CORE_CLK 160MHz. 3: Not used.
func (r *RegisterCoreclkselType) GetCoreclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCoreclkselFieldCoreclkselMask) >> RegisterCoreclkselFieldCoreclkselShift)
}

// SetCoreclksel When the digital system clock selects PLL clock and the frequency of PLL clock is 480MHz, the value of SPI_MEM_CORE_CLK_SEL: 0: SPI0/1 module clock (MSPI_CORE_CLK) is 80MHz. 1: MSPI_CORE_CLK is 120MHz. 2: MSPI_CORE_CLK is 160MHz. 3: MSPI_CORE_CLK is 240MHz. When the digital system clock selects PLL clock and the frequency of PLL clock is 320MHz, the value of SPI_MEM_CORE_CLK_SEL: 0: MSPI_CORE_CLK is 80MHz. 1: MSPI_CORE_CLK is 80MHz. 2: MSPI_CORE_CLK 160MHz. 3: Not used.
func (r *RegisterCoreclkselType) SetCoreclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCoreclkselFieldCoreclkselMask)|(uint32(value)<<RegisterCoreclkselFieldCoreclkselShift))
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
	RegisterIntenaFieldEccerrintenaShift = 4
	RegisterIntenaFieldEccerrintenaMask  = 0x10
)

// GetEccerrintena The enable bit for SPI_MEM_ECC_ERR_INT interrupt.
func (r *RegisterIntenaType) GetEccerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldEccerrintenaMask) != 0
}

// SetEccerrintena The enable bit for SPI_MEM_ECC_ERR_INT interrupt.
func (r *RegisterIntenaType) SetEccerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldEccerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldEccerrintenaMask)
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldTotaltransendintclrShift = 2
	RegisterIntclrFieldTotaltransendintclrMask  = 0x4
)

// ClearTotaltransendintclr The clear bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
//
// ClearTotaltransendintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTotaltransendintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTotaltransendintclrMask)
}

const (
	RegisterIntclrFieldEccerrintclrShift = 4
	RegisterIntclrFieldEccerrintclrMask  = 0x10
)

// ClearEccerrintclr The clear bit for SPI_MEM_ECC_ERR_INT interrupt. SPI_MEM_ECC_ERR_ADDR and SPI_MEM_ECC_ERR_CNT will be cleared by the pulse of this bit.
//
// ClearEccerrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearEccerrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldEccerrintclrMask)
}

// RegisterIntrawType SPI1 interrupt raw register
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldTotaltransendintrawShift = 2
	RegisterIntrawFieldTotaltransendintrawMask  = 0x4
)

// GetTotaltransendintraw The raw bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt. 1: Triggered when SPI1 transfer is done and flash is already idle. When WRSR/PP/SE/BE/CE is sent and PES/PER command is sent, this bit is set when WRSR/PP/SE/BE/CE is success. 0: Others.
func (r *RegisterIntrawType) GetTotaltransendintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTotaltransendintrawMask) != 0
}

// ClearTotaltransendintraw The raw bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt. 1: Triggered when SPI1 transfer is done and flash is already idle. When WRSR/PP/SE/BE/CE is sent and PES/PER command is sent, this bit is set when WRSR/PP/SE/BE/CE is success. 0: Others.
//
// ClearTotaltransendintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTotaltransendintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTotaltransendintrawMask)
}

const (
	RegisterIntrawFieldEccerrintrawShift = 4
	RegisterIntrawFieldEccerrintrawMask  = 0x10
)

// GetEccerrintraw The raw bit for SPI_MEM_ECC_ERR_INT interrupt. When APB_CTRL_FECC_ERR_INT_EN is set and APB_CTRL_SECC_ERR_INT_EN is cleared, this bit is triggered when the error times of SPI0/1 ECC read flash are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN is cleared and APB_CTRL_SECC_ERR_INT_EN is set, this bit is triggered when the error times of SPI0/1 ECC read external RAM are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN and APB_CTRL_SECC_ERR_INT_EN are set, this bit is triggered when the total error times of SPI0/1 ECC read external RAM and flash are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN and APB_CTRL_SECC_ERR_INT_EN are cleared, this bit will not be triggered.
func (r *RegisterIntrawType) GetEccerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldEccerrintrawMask) != 0
}

// ClearEccerrintraw The raw bit for SPI_MEM_ECC_ERR_INT interrupt. When APB_CTRL_FECC_ERR_INT_EN is set and APB_CTRL_SECC_ERR_INT_EN is cleared, this bit is triggered when the error times of SPI0/1 ECC read flash are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN is cleared and APB_CTRL_SECC_ERR_INT_EN is set, this bit is triggered when the error times of SPI0/1 ECC read external RAM are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN and APB_CTRL_SECC_ERR_INT_EN are set, this bit is triggered when the total error times of SPI0/1 ECC read external RAM and flash are equal or bigger than APB_CTRL_ECC_ERR_INT_NUM. When APB_CTRL_FECC_ERR_INT_EN and APB_CTRL_SECC_ERR_INT_EN are cleared, this bit will not be triggered.
//
// ClearEccerrintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearEccerrintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldEccerrintrawMask)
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
	RegisterIntstFieldTotaltransendintstShift = 2
	RegisterIntstFieldTotaltransendintstMask  = 0x4
)

// GetTotaltransendintst The status bit for SPI_MEM_TOTAL_TRANS_END_INT interrupt.
func (r *RegisterIntstType) GetTotaltransendintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTotaltransendintstMask) != 0
}

const (
	RegisterIntstFieldEccerrintstShift = 4
	RegisterIntstFieldEccerrintstMask  = 0x10
)

// GetEccerrintst The status bit for SPI_MEM_ECC_ERR_INT interrupt.
func (r *RegisterIntstType) GetEccerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldEccerrintstMask) != 0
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
	RegisterDateFieldSpismemspiclkfundrvShift = 0
	RegisterDateFieldSpismemspiclkfundrvMask  = 0x3
)

// GetSpismemspiclkfundrv The driver of SPI_CLK PAD is controlled by the bits SPI_SMEM_SPICLK_FUN_DRV[1:0] when the bit SPI_SPICLK_PAD_DRV_CTL_EN is set and MSPI accesses to external RAM.
func (r *RegisterDateType) GetSpismemspiclkfundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldSpismemspiclkfundrvMask) >> RegisterDateFieldSpismemspiclkfundrvShift)
}

// SetSpismemspiclkfundrv The driver of SPI_CLK PAD is controlled by the bits SPI_SMEM_SPICLK_FUN_DRV[1:0] when the bit SPI_SPICLK_PAD_DRV_CTL_EN is set and MSPI accesses to external RAM.
func (r *RegisterDateType) SetSpismemspiclkfundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldSpismemspiclkfundrvMask)|(uint32(value)<<RegisterDateFieldSpismemspiclkfundrvShift))
}

const (
	RegisterDateFieldSpifmemspiclkfundrvShift = 2
	RegisterDateFieldSpifmemspiclkfundrvMask  = 0xc
)

// GetSpifmemspiclkfundrv The driver of SPI_CLK PAD is controlled by the bits SPI_FMEM_SPICLK_FUN_DRV[1:0] when the bit SPI_SPICLK_PAD_DRV_CTL_EN is set and MSPI accesses to flash.
func (r *RegisterDateType) GetSpifmemspiclkfundrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldSpifmemspiclkfundrvMask) >> RegisterDateFieldSpifmemspiclkfundrvShift)
}

// SetSpifmemspiclkfundrv The driver of SPI_CLK PAD is controlled by the bits SPI_FMEM_SPICLK_FUN_DRV[1:0] when the bit SPI_SPICLK_PAD_DRV_CTL_EN is set and MSPI accesses to flash.
func (r *RegisterDateType) SetSpifmemspiclkfundrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldSpifmemspiclkfundrvMask)|(uint32(value)<<RegisterDateFieldSpifmemspiclkfundrvShift))
}

const (
	RegisterDateFieldSpispiclkpaddrvctlenShift = 4
	RegisterDateFieldSpispiclkpaddrvctlenMask  = 0x10
)

// GetSpispiclkpaddrvctlen SPI_CLK PAD driver control signal. 1: The driver of SPI_CLK PAD is controlled by the bits SPI_FMEM_SPICLK_FUN_DRV[1:0] and SPI_SMEM_SPICLK_FUN_DRV[1:0]. 0: The driver of SPI_CLK PAD is controlled by the bits IO_MUX_FUNC_DRV[1:0] of SPICLK PAD.
func (r *RegisterDateType) GetSpispiclkpaddrvctlen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldSpispiclkpaddrvctlenMask) != 0
}

// SetSpispiclkpaddrvctlen SPI_CLK PAD driver control signal. 1: The driver of SPI_CLK PAD is controlled by the bits SPI_FMEM_SPICLK_FUN_DRV[1:0] and SPI_SMEM_SPICLK_FUN_DRV[1:0]. 0: The driver of SPI_CLK PAD is controlled by the bits IO_MUX_FUNC_DRV[1:0] of SPICLK PAD.
func (r *RegisterDateType) SetSpispiclkpaddrvctlen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDateFieldSpispiclkpaddrvctlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldSpispiclkpaddrvctlenMask)
	}
}

const (
	RegisterDateFieldDateShift = 5
	RegisterDateFieldDateMask  = 0xfffffe0
)

// GetDate SPI register version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate SPI register version.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
