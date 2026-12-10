//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package lcd_cam

import (
	"unsafe"
	"volatile"
)

var (
	LcdCam = (*_lcdCam)(unsafe.Pointer(uintptr(0x60041000)))
)

type _lcdCam struct {
	Lcdclock        RegisterLcdclockType
	Camctrl         RegisterCamctrlType
	Camctrl1        RegisterCamctrl1Type
	Camrgbyuv       RegisterCamrgbyuvType
	Lcdrgbyuv       RegisterLcdrgbyuvType
	Lcduser         RegisterLcduserType
	Lcdmisc         RegisterLcdmiscType
	Lcdctrl         RegisterLcdctrlType
	Lcdctrl1        RegisterLcdctrl1Type
	Lcdctrl2        RegisterLcdctrl2Type
	Lcdcmdval       RegisterLcdcmdvalType
	_               [4]byte
	Lcddlymode      RegisterLcddlymodeType
	_               [4]byte
	Lcddatadoutmode RegisterLcddatadoutmodeType
	_               [40]byte
	Lcdmaintena     RegisterLcdmaintenaType
	Lcdmaintraw     RegisterLcdmaintrawType
	Lcdmaintst      RegisterLcdmaintstType
	Lcdmaintclr     RegisterLcdmaintclrType
	_               [136]byte
	Lcregdate       RegisterLcregdateType
}

// RegisterLcdclockType LCD clock configuration register
type RegisterLcdclockType uint32

func (r *RegisterLcdclockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdclockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdclockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdclockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdclockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdclockFieldLcdclkcntnShift = 0
	RegisterLcdclockFieldLcdclkcntnMask  = 0x3f
)

// GetLcdclkcntn f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>/(LCD_CAM_LCD_CLKCNT_N + 1) when LCD_CAM_LCD_CLK_EQU_SYSCLK is 0. Note: this field must not be configured to 0.
func (r *RegisterLcdclockType) GetLcdclkcntn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkcntnMask) >> RegisterLcdclockFieldLcdclkcntnShift)
}

// SetLcdclkcntn f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>/(LCD_CAM_LCD_CLKCNT_N + 1) when LCD_CAM_LCD_CLK_EQU_SYSCLK is 0. Note: this field must not be configured to 0.
func (r *RegisterLcdclockType) SetLcdclkcntn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkcntnMask)|(uint32(value)<<RegisterLcdclockFieldLcdclkcntnShift))
}

const (
	RegisterLcdclockFieldLcdclkequsysclkShift = 6
	RegisterLcdclockFieldLcdclkequsysclkMask  = 0x40
)

// GetLcdclkequsysclk 1: f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>. 0: f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>/(LCD_CAM_LCD_CLKCNT_N + 1).
func (r *RegisterLcdclockType) GetLcdclkequsysclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkequsysclkMask) != 0
}

// SetLcdclkequsysclk 1: f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>. 0: f<SUB>LCD_PCLK</SUB> = f<SUB>LCD_CLK</SUB>/(LCD_CAM_LCD_CLKCNT_N + 1).
func (r *RegisterLcdclockType) SetLcdclkequsysclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdclockFieldLcdclkequsysclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkequsysclkMask)
	}
}

const (
	RegisterLcdclockFieldLcdckidleedgeShift = 7
	RegisterLcdclockFieldLcdckidleedgeMask  = 0x80
)

// GetLcdckidleedge 1: LCD_PCLK line is high in idle. 0: LCD_PCLK line is low in idle.
func (r *RegisterLcdclockType) GetLcdckidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdckidleedgeMask) != 0
}

// SetLcdckidleedge 1: LCD_PCLK line is high in idle. 0: LCD_PCLK line is low in idle.
func (r *RegisterLcdclockType) SetLcdckidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdclockFieldLcdckidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdckidleedgeMask)
	}
}

const (
	RegisterLcdclockFieldLcdckoutedgeShift = 8
	RegisterLcdclockFieldLcdckoutedgeMask  = 0x100
)

// GetLcdckoutedge 1: LCD_PCLK is high in the first half clock cycle. 0: LCD_PCLK is low in the first half clock cycle.
func (r *RegisterLcdclockType) GetLcdckoutedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdckoutedgeMask) != 0
}

// SetLcdckoutedge 1: LCD_PCLK is high in the first half clock cycle. 0: LCD_PCLK is low in the first half clock cycle.
func (r *RegisterLcdclockType) SetLcdckoutedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdclockFieldLcdckoutedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdckoutedgeMask)
	}
}

const (
	RegisterLcdclockFieldLcdclkmdivnumShift = 9
	RegisterLcdclockFieldLcdclkmdivnumMask  = 0x1fe00
)

// GetLcdclkmdivnum Integral LCD clock divider value.
func (r *RegisterLcdclockType) GetLcdclkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkmdivnumMask) >> RegisterLcdclockFieldLcdclkmdivnumShift)
}

// SetLcdclkmdivnum Integral LCD clock divider value.
func (r *RegisterLcdclockType) SetLcdclkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkmdivnumMask)|(uint32(value)<<RegisterLcdclockFieldLcdclkmdivnumShift))
}

const (
	RegisterLcdclockFieldLcdclkmdivbShift = 17
	RegisterLcdclockFieldLcdclkmdivbMask  = 0x7e0000
)

// GetLcdclkmdivb Fractional clock divider numerator value.
func (r *RegisterLcdclockType) GetLcdclkmdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkmdivbMask) >> RegisterLcdclockFieldLcdclkmdivbShift)
}

// SetLcdclkmdivb Fractional clock divider numerator value.
func (r *RegisterLcdclockType) SetLcdclkmdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkmdivbMask)|(uint32(value)<<RegisterLcdclockFieldLcdclkmdivbShift))
}

const (
	RegisterLcdclockFieldLcdclkmdivaShift = 23
	RegisterLcdclockFieldLcdclkmdivaMask  = 0x1f800000
)

// GetLcdclkmdiva Fractional clock divider denominator value.
func (r *RegisterLcdclockType) GetLcdclkmdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkmdivaMask) >> RegisterLcdclockFieldLcdclkmdivaShift)
}

// SetLcdclkmdiva Fractional clock divider denominator value.
func (r *RegisterLcdclockType) SetLcdclkmdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkmdivaMask)|(uint32(value)<<RegisterLcdclockFieldLcdclkmdivaShift))
}

const (
	RegisterLcdclockFieldLcdclkselShift = 29
	RegisterLcdclockFieldLcdclkselMask  = 0x60000000
)

// GetLcdclksel Select LCD module source clock. 0: clock source is disabled. 1: XTAL_CLK. 2: PLL_D2_CLK. 3: PLL_F160M_CLK.
func (r *RegisterLcdclockType) GetLcdclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldLcdclkselMask) >> RegisterLcdclockFieldLcdclkselShift)
}

// SetLcdclksel Select LCD module source clock. 0: clock source is disabled. 1: XTAL_CLK. 2: PLL_D2_CLK. 3: PLL_F160M_CLK.
func (r *RegisterLcdclockType) SetLcdclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldLcdclkselMask)|(uint32(value)<<RegisterLcdclockFieldLcdclkselShift))
}

const (
	RegisterLcdclockFieldClkenShift = 31
	RegisterLcdclockFieldClkenMask  = 0x80000000
)

// GetClken Set this bit to force enable the clock for all configuration registers. Clock gate is not used.
func (r *RegisterLcdclockType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdclockFieldClkenMask) != 0
}

// SetClken Set this bit to force enable the clock for all configuration registers. Clock gate is not used.
func (r *RegisterLcdclockType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdclockFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdclockFieldClkenMask)
	}
}

// RegisterCamctrlType Camera clock configuration register
type RegisterCamctrlType uint32

func (r *RegisterCamctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCamctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCamctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCamctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCamctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCamctrlFieldCamstopenShift = 0
	RegisterCamctrlFieldCamstopenMask  = 0x1
)

// GetCamstopen Camera stop enable signal, 1: camera stops when GDMA Rx FIFO is full. 0: Do not stop.
func (r *RegisterCamctrlType) GetCamstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamstopenMask) != 0
}

// SetCamstopen Camera stop enable signal, 1: camera stops when GDMA Rx FIFO is full. 0: Do not stop.
func (r *RegisterCamctrlType) SetCamstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCamstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamstopenMask)
	}
}

const (
	RegisterCamctrlFieldCamvsyncfilterthresShift = 1
	RegisterCamctrlFieldCamvsyncfilterthresMask  = 0xe
)

// GetCamvsyncfilterthres Filter threshold value for CAM_VSYNC signal.
func (r *RegisterCamctrlType) GetCamvsyncfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamvsyncfilterthresMask) >> RegisterCamctrlFieldCamvsyncfilterthresShift)
}

// SetCamvsyncfilterthres Filter threshold value for CAM_VSYNC signal.
func (r *RegisterCamctrlType) SetCamvsyncfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamvsyncfilterthresMask)|(uint32(value)<<RegisterCamctrlFieldCamvsyncfilterthresShift))
}

const (
	RegisterCamctrlFieldCamupdateShift = 4
	RegisterCamctrlFieldCamupdateMask  = 0x10
)

// GetCamupdate 1: Update camera registers. This bit is cleared by hardware. 0: Do not care.
func (r *RegisterCamctrlType) GetCamupdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamupdateMask) != 0
}

// SetCamupdate 1: Update camera registers. This bit is cleared by hardware. 0: Do not care.
func (r *RegisterCamctrlType) SetCamupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCamupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamupdateMask)
	}
}

const (
	RegisterCamctrlFieldCambyteorderShift = 5
	RegisterCamctrlFieldCambyteorderMask  = 0x20
)

// GetCambyteorder 1: Invert data byte order, only valid in 16-bit mode. 0: Do not change.
func (r *RegisterCamctrlType) GetCambyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCambyteorderMask) != 0
}

// SetCambyteorder 1: Invert data byte order, only valid in 16-bit mode. 0: Do not change.
func (r *RegisterCamctrlType) SetCambyteorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCambyteorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCambyteorderMask)
	}
}

const (
	RegisterCamctrlFieldCambitorderShift = 6
	RegisterCamctrlFieldCambitorderMask  = 0x40
)

// GetCambitorder 1: Change data bit order, change CAM_DATA_in[7:0] to CAM_DATA_in[0:7] in 8-bit mode, and bits[15:0] to bits[0:15] in 16-bit mode. 0: Do not change.
func (r *RegisterCamctrlType) GetCambitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCambitorderMask) != 0
}

// SetCambitorder 1: Change data bit order, change CAM_DATA_in[7:0] to CAM_DATA_in[0:7] in 8-bit mode, and bits[15:0] to bits[0:15] in 16-bit mode. 0: Do not change.
func (r *RegisterCamctrlType) SetCambitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCambitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCambitorderMask)
	}
}

const (
	RegisterCamctrlFieldCamlineintenShift = 7
	RegisterCamctrlFieldCamlineintenMask  = 0x80
)

// GetCamlineinten 1: Enable to generate LCD_CAM_CAM_HS_INT. 0: Disable.
func (r *RegisterCamctrlType) GetCamlineinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamlineintenMask) != 0
}

// SetCamlineinten 1: Enable to generate LCD_CAM_CAM_HS_INT. 0: Disable.
func (r *RegisterCamctrlType) SetCamlineinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCamlineintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamlineintenMask)
	}
}

const (
	RegisterCamctrlFieldCamvseofenShift = 8
	RegisterCamctrlFieldCamvseofenMask  = 0x100
)

// GetCamvseofen 1: Enable CAM_VSYNC to generate in_suc_eof. 0: in_suc_eof is controlled by LCD_CAM_CAM_REC_DATA_BYTELEN.
func (r *RegisterCamctrlType) GetCamvseofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamvseofenMask) != 0
}

// SetCamvseofen 1: Enable CAM_VSYNC to generate in_suc_eof. 0: in_suc_eof is controlled by LCD_CAM_CAM_REC_DATA_BYTELEN.
func (r *RegisterCamctrlType) SetCamvseofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrlFieldCamvseofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamvseofenMask)
	}
}

const (
	RegisterCamctrlFieldCamclkmdivnumShift = 9
	RegisterCamctrlFieldCamclkmdivnumMask  = 0x1fe00
)

// GetCamclkmdivnum Integral camera clock divider value.
func (r *RegisterCamctrlType) GetCamclkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamclkmdivnumMask) >> RegisterCamctrlFieldCamclkmdivnumShift)
}

// SetCamclkmdivnum Integral camera clock divider value.
func (r *RegisterCamctrlType) SetCamclkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamclkmdivnumMask)|(uint32(value)<<RegisterCamctrlFieldCamclkmdivnumShift))
}

const (
	RegisterCamctrlFieldCamclkmdivbShift = 17
	RegisterCamctrlFieldCamclkmdivbMask  = 0x7e0000
)

// GetCamclkmdivb Fractional clock divider numerator value.
func (r *RegisterCamctrlType) GetCamclkmdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamclkmdivbMask) >> RegisterCamctrlFieldCamclkmdivbShift)
}

// SetCamclkmdivb Fractional clock divider numerator value.
func (r *RegisterCamctrlType) SetCamclkmdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamclkmdivbMask)|(uint32(value)<<RegisterCamctrlFieldCamclkmdivbShift))
}

const (
	RegisterCamctrlFieldCamclkmdivaShift = 23
	RegisterCamctrlFieldCamclkmdivaMask  = 0x1f800000
)

// GetCamclkmdiva Fractional clock divider denominator value.
func (r *RegisterCamctrlType) GetCamclkmdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamclkmdivaMask) >> RegisterCamctrlFieldCamclkmdivaShift)
}

// SetCamclkmdiva Fractional clock divider denominator value.
func (r *RegisterCamctrlType) SetCamclkmdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamclkmdivaMask)|(uint32(value)<<RegisterCamctrlFieldCamclkmdivaShift))
}

const (
	RegisterCamctrlFieldCamclkselShift = 29
	RegisterCamctrlFieldCamclkselMask  = 0x60000000
)

// GetCamclksel Select camera module source clock. 0: Clock source is disabled. 1: XTAL_CLK. 2: PLL_D2_CLK. 3: PLL_F160M_CLK.
func (r *RegisterCamctrlType) GetCamclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrlFieldCamclkselMask) >> RegisterCamctrlFieldCamclkselShift)
}

// SetCamclksel Select camera module source clock. 0: Clock source is disabled. 1: XTAL_CLK. 2: PLL_D2_CLK. 3: PLL_F160M_CLK.
func (r *RegisterCamctrlType) SetCamclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrlFieldCamclkselMask)|(uint32(value)<<RegisterCamctrlFieldCamclkselShift))
}

// RegisterCamctrl1Type Camera control register
type RegisterCamctrl1Type uint32

func (r *RegisterCamctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCamctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCamctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCamctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCamctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCamctrl1FieldCamrecdatabytelenShift = 0
	RegisterCamctrl1FieldCamrecdatabytelenMask  = 0xffff
)

// GetCamrecdatabytelen Configure camera received data byte length. When the length of received data reaches this value + 1, GDMA in_suc_eof_int is triggered.
func (r *RegisterCamctrl1Type) GetCamrecdatabytelen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamrecdatabytelenMask) >> RegisterCamctrl1FieldCamrecdatabytelenShift)
}

// SetCamrecdatabytelen Configure camera received data byte length. When the length of received data reaches this value + 1, GDMA in_suc_eof_int is triggered.
func (r *RegisterCamctrl1Type) SetCamrecdatabytelen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamrecdatabytelenMask)|(uint32(value)<<RegisterCamctrl1FieldCamrecdatabytelenShift))
}

const (
	RegisterCamctrl1FieldCamlineintnumShift = 16
	RegisterCamctrl1FieldCamlineintnumMask  = 0x3f0000
)

// GetCamlineintnum Configure line number. When the number of received lines reaches this value + 1, LCD_CAM_CAM_HS_INT is triggered.
func (r *RegisterCamctrl1Type) GetCamlineintnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamlineintnumMask) >> RegisterCamctrl1FieldCamlineintnumShift)
}

// SetCamlineintnum Configure line number. When the number of received lines reaches this value + 1, LCD_CAM_CAM_HS_INT is triggered.
func (r *RegisterCamctrl1Type) SetCamlineintnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamlineintnumMask)|(uint32(value)<<RegisterCamctrl1FieldCamlineintnumShift))
}

const (
	RegisterCamctrl1FieldCamclkinvShift = 22
	RegisterCamctrl1FieldCamclkinvMask  = 0x400000
)

// GetCamclkinv 1: Invert the input signal CAM_PCLK. 0: Do not invert.
func (r *RegisterCamctrl1Type) GetCamclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamclkinvMask) != 0
}

// SetCamclkinv 1: Invert the input signal CAM_PCLK. 0: Do not invert.
func (r *RegisterCamctrl1Type) SetCamclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamclkinvMask)
	}
}

const (
	RegisterCamctrl1FieldCamvsyncfilterenShift = 23
	RegisterCamctrl1FieldCamvsyncfilterenMask  = 0x800000
)

// GetCamvsyncfilteren 1: Enable CAM_VSYNC filter function. 0: Bypass.
func (r *RegisterCamctrl1Type) GetCamvsyncfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamvsyncfilterenMask) != 0
}

// SetCamvsyncfilteren 1: Enable CAM_VSYNC filter function. 0: Bypass.
func (r *RegisterCamctrl1Type) SetCamvsyncfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamvsyncfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamvsyncfilterenMask)
	}
}

const (
	RegisterCamctrl1FieldCam2byteenShift = 24
	RegisterCamctrl1FieldCam2byteenMask  = 0x1000000
)

// GetCam2byteen 1: The width of input data is 16 bits. 0: The width of input data is 8 bits.
func (r *RegisterCamctrl1Type) GetCam2byteen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCam2byteenMask) != 0
}

// SetCam2byteen 1: The width of input data is 16 bits. 0: The width of input data is 8 bits.
func (r *RegisterCamctrl1Type) SetCam2byteen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCam2byteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCam2byteenMask)
	}
}

const (
	RegisterCamctrl1FieldCamdeinvShift = 25
	RegisterCamctrl1FieldCamdeinvMask  = 0x2000000
)

// GetCamdeinv CAM_DE invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) GetCamdeinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamdeinvMask) != 0
}

// SetCamdeinv CAM_DE invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) SetCamdeinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamdeinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamdeinvMask)
	}
}

const (
	RegisterCamctrl1FieldCamhsyncinvShift = 26
	RegisterCamctrl1FieldCamhsyncinvMask  = 0x4000000
)

// GetCamhsyncinv CAM_HSYNC invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) GetCamhsyncinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamhsyncinvMask) != 0
}

// SetCamhsyncinv CAM_HSYNC invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) SetCamhsyncinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamhsyncinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamhsyncinvMask)
	}
}

const (
	RegisterCamctrl1FieldCamvsyncinvShift = 27
	RegisterCamctrl1FieldCamvsyncinvMask  = 0x8000000
)

// GetCamvsyncinv CAM_VSYNC invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) GetCamvsyncinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamvsyncinvMask) != 0
}

// SetCamvsyncinv CAM_VSYNC invert enable signal, valid in high level.
func (r *RegisterCamctrl1Type) SetCamvsyncinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamvsyncinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamvsyncinvMask)
	}
}

const (
	RegisterCamctrl1FieldCamvhdemodeenShift = 28
	RegisterCamctrl1FieldCamvhdemodeenMask  = 0x10000000
)

// GetCamvhdemodeen 1: Input control signals are CAM_DE and CAM_HSYNC. CAM_VSYNC is 1. 0: Input control signals are CAM_DE and CAM_VSYNC. CAM_HSYNC and CAM_DE are all 1 at the the same time.
func (r *RegisterCamctrl1Type) GetCamvhdemodeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamvhdemodeenMask) != 0
}

// SetCamvhdemodeen 1: Input control signals are CAM_DE and CAM_HSYNC. CAM_VSYNC is 1. 0: Input control signals are CAM_DE and CAM_VSYNC. CAM_HSYNC and CAM_DE are all 1 at the the same time.
func (r *RegisterCamctrl1Type) SetCamvhdemodeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamvhdemodeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamvhdemodeenMask)
	}
}

const (
	RegisterCamctrl1FieldCamstartShift = 29
	RegisterCamctrl1FieldCamstartMask  = 0x20000000
)

// GetCamstart Camera module start signal.
func (r *RegisterCamctrl1Type) GetCamstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamctrl1FieldCamstartMask) != 0
}

// SetCamstart Camera module start signal.
func (r *RegisterCamctrl1Type) SetCamstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamstartMask)
	}
}

const (
	RegisterCamctrl1FieldCamresetShift = 30
	RegisterCamctrl1FieldCamresetMask  = 0x40000000
)

// SetCamreset Camera module reset signal.
func (r *RegisterCamctrl1Type) SetCamreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamresetMask)
	}
}

const (
	RegisterCamctrl1FieldCamafiforesetShift = 31
	RegisterCamctrl1FieldCamafiforesetMask  = 0x80000000
)

// SetCamafiforeset Camera Async Rx FIFO reset signal.
func (r *RegisterCamctrl1Type) SetCamafiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamctrl1FieldCamafiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamctrl1FieldCamafiforesetMask)
	}
}

// RegisterCamrgbyuvType Camera data format conversion register
type RegisterCamrgbyuvType uint32

func (r *RegisterCamrgbyuvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCamrgbyuvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCamrgbyuvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCamrgbyuvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCamrgbyuvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCamrgbyuvFieldCamconv8bitsdatainvShift = 21
	RegisterCamrgbyuvFieldCamconv8bitsdatainvMask  = 0x200000
)

// GetCamconv8bitsdatainv Swap every two 8-bit input data. 1: Enabled. 0: Disabled.
func (r *RegisterCamrgbyuvType) GetCamconv8bitsdatainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconv8bitsdatainvMask) != 0
}

// SetCamconv8bitsdatainv Swap every two 8-bit input data. 1: Enabled. 0: Disabled.
func (r *RegisterCamrgbyuvType) SetCamconv8bitsdatainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconv8bitsdatainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconv8bitsdatainvMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvyuv2yuvmodeShift = 22
	RegisterCamrgbyuvFieldCamconvyuv2yuvmodeMask  = 0xc00000
)

// GetCamconvyuv2yuvmode In YUV-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format. 3: disabled. To enable YUV-to-YUV mode, LCD_CAM_CAM_CONV_TRANS_MODE must be set to 1.
func (r *RegisterCamrgbyuvType) GetCamconvyuv2yuvmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvyuv2yuvmodeMask) >> RegisterCamrgbyuvFieldCamconvyuv2yuvmodeShift)
}

// SetCamconvyuv2yuvmode In YUV-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format. 3: disabled. To enable YUV-to-YUV mode, LCD_CAM_CAM_CONV_TRANS_MODE must be set to 1.
func (r *RegisterCamrgbyuvType) SetCamconvyuv2yuvmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvyuv2yuvmodeMask)|(uint32(value)<<RegisterCamrgbyuvFieldCamconvyuv2yuvmodeShift))
}

const (
	RegisterCamrgbyuvFieldCamconvyuvmodeShift = 24
	RegisterCamrgbyuvFieldCamconvyuvmodeMask  = 0x3000000
)

// GetCamconvyuvmode In YUV-to-YUV mode and YUV-to-RGB mode, LCD_CAM_CAM_CONV_YUV_MODE decides the YUV mode of input data. 0: input data is in YUV422 format. 1: input data is in YUV420 format. 2: input data is in YUV411 format. In RGB-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format.
func (r *RegisterCamrgbyuvType) GetCamconvyuvmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvyuvmodeMask) >> RegisterCamrgbyuvFieldCamconvyuvmodeShift)
}

// SetCamconvyuvmode In YUV-to-YUV mode and YUV-to-RGB mode, LCD_CAM_CAM_CONV_YUV_MODE decides the YUV mode of input data. 0: input data is in YUV422 format. 1: input data is in YUV420 format. 2: input data is in YUV411 format. In RGB-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format.
func (r *RegisterCamrgbyuvType) SetCamconvyuvmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvyuvmodeMask)|(uint32(value)<<RegisterCamrgbyuvFieldCamconvyuvmodeShift))
}

const (
	RegisterCamrgbyuvFieldCamconvprotocolmodeShift = 26
	RegisterCamrgbyuvFieldCamconvprotocolmodeMask  = 0x4000000
)

// GetCamconvprotocolmode 0: BT601. 1: BT709.
func (r *RegisterCamrgbyuvType) GetCamconvprotocolmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvprotocolmodeMask) != 0
}

// SetCamconvprotocolmode 0: BT601. 1: BT709.
func (r *RegisterCamrgbyuvType) SetCamconvprotocolmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvprotocolmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvprotocolmodeMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvdataoutmodeShift = 27
	RegisterCamrgbyuvFieldCamconvdataoutmodeMask  = 0x8000000
)

// GetCamconvdataoutmode Configure color range for output data. 0: limited color range. 1: full color range.
func (r *RegisterCamrgbyuvType) GetCamconvdataoutmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvdataoutmodeMask) != 0
}

// SetCamconvdataoutmode Configure color range for output data. 0: limited color range. 1: full color range.
func (r *RegisterCamrgbyuvType) SetCamconvdataoutmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvdataoutmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvdataoutmodeMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvdatainmodeShift = 28
	RegisterCamrgbyuvFieldCamconvdatainmodeMask  = 0x10000000
)

// GetCamconvdatainmode Configure color range for input data. 0: limited color range. 1: full color range.
func (r *RegisterCamrgbyuvType) GetCamconvdatainmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvdatainmodeMask) != 0
}

// SetCamconvdatainmode Configure color range for input data. 0: limited color range. 1: full color range.
func (r *RegisterCamrgbyuvType) SetCamconvdatainmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvdatainmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvdatainmodeMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvmode8bitsonShift = 29
	RegisterCamrgbyuvFieldCamconvmode8bitsonMask  = 0x20000000
)

// GetCamconvmode8bitson 0: 16-bit mode. 1: 8-bit mode.
func (r *RegisterCamrgbyuvType) GetCamconvmode8bitson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvmode8bitsonMask) != 0
}

// SetCamconvmode8bitson 0: 16-bit mode. 1: 8-bit mode.
func (r *RegisterCamrgbyuvType) SetCamconvmode8bitson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvmode8bitsonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvmode8bitsonMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvtransmodeShift = 30
	RegisterCamrgbyuvFieldCamconvtransmodeMask  = 0x40000000
)

// GetCamconvtransmode 0: converted to RGB format. 1: converted to YUV format.
func (r *RegisterCamrgbyuvType) GetCamconvtransmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvtransmodeMask) != 0
}

// SetCamconvtransmode 0: converted to RGB format. 1: converted to YUV format.
func (r *RegisterCamrgbyuvType) SetCamconvtransmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvtransmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvtransmodeMask)
	}
}

const (
	RegisterCamrgbyuvFieldCamconvbypassShift = 31
	RegisterCamrgbyuvFieldCamconvbypassMask  = 0x80000000
)

// GetCamconvbypass 0: Bypass converter. 1: Enable converter.
func (r *RegisterCamrgbyuvType) GetCamconvbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCamrgbyuvFieldCamconvbypassMask) != 0
}

// SetCamconvbypass 0: Bypass converter. 1: Enable converter.
func (r *RegisterCamrgbyuvType) SetCamconvbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCamrgbyuvFieldCamconvbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCamrgbyuvFieldCamconvbypassMask)
	}
}

// RegisterLcdrgbyuvType LCD data format conversion register
type RegisterLcdrgbyuvType uint32

func (r *RegisterLcdrgbyuvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdrgbyuvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdrgbyuvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdrgbyuvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdrgbyuvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdrgbyuvFieldLcdconv8bitsdatainvShift = 20
	RegisterLcdrgbyuvFieldLcdconv8bitsdatainvMask  = 0x100000
)

// GetLcdconv8bitsdatainv Swap every two 8-bit input data. 1: Enabled. 0: Disabled.
func (r *RegisterLcdrgbyuvType) GetLcdconv8bitsdatainv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconv8bitsdatainvMask) != 0
}

// SetLcdconv8bitsdatainv Swap every two 8-bit input data. 1: Enabled. 0: Disabled.
func (r *RegisterLcdrgbyuvType) SetLcdconv8bitsdatainv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconv8bitsdatainvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconv8bitsdatainvMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeShift = 22
	RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeMask  = 0xc00000
)

// GetLcdconvyuv2yuvmode In YUV-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format. 3: disabled. To enable YUV-to-YUV mode, LCD_CAM_LCD_CONV_TRANS_MODE must be set to 1.
func (r *RegisterLcdrgbyuvType) GetLcdconvyuv2yuvmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeMask) >> RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeShift)
}

// SetLcdconvyuv2yuvmode In YUV-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format. 3: disabled. To enable YUV-to-YUV mode, LCD_CAM_LCD_CONV_TRANS_MODE must be set to 1.
func (r *RegisterLcdrgbyuvType) SetLcdconvyuv2yuvmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeMask)|(uint32(value)<<RegisterLcdrgbyuvFieldLcdconvyuv2yuvmodeShift))
}

const (
	RegisterLcdrgbyuvFieldLcdconvyuvmodeShift = 24
	RegisterLcdrgbyuvFieldLcdconvyuvmodeMask  = 0x3000000
)

// GetLcdconvyuvmode In YUV-to-YUV mode and YUV-to-RGB mode, LCD_CAM_LCD_CONV_YUV_MODE decides the YUV mode of input data. 0: input data is in YUV422 format. 1: input data is in YUV420 format. 2: input data is in YUV411 format. In RGB-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format.
func (r *RegisterLcdrgbyuvType) GetLcdconvyuvmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvyuvmodeMask) >> RegisterLcdrgbyuvFieldLcdconvyuvmodeShift)
}

// SetLcdconvyuvmode In YUV-to-YUV mode and YUV-to-RGB mode, LCD_CAM_LCD_CONV_YUV_MODE decides the YUV mode of input data. 0: input data is in YUV422 format. 1: input data is in YUV420 format. 2: input data is in YUV411 format. In RGB-to-YUV mode, 0: data is converted to YUV422 format. 1: data is converted to YUV420 format. 2: data is converted to YUV411 format.
func (r *RegisterLcdrgbyuvType) SetLcdconvyuvmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvyuvmodeMask)|(uint32(value)<<RegisterLcdrgbyuvFieldLcdconvyuvmodeShift))
}

const (
	RegisterLcdrgbyuvFieldLcdconvprotocolmodeShift = 26
	RegisterLcdrgbyuvFieldLcdconvprotocolmodeMask  = 0x4000000
)

// GetLcdconvprotocolmode 0: BT601. 1: BT709.
func (r *RegisterLcdrgbyuvType) GetLcdconvprotocolmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvprotocolmodeMask) != 0
}

// SetLcdconvprotocolmode 0: BT601. 1: BT709.
func (r *RegisterLcdrgbyuvType) SetLcdconvprotocolmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvprotocolmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvprotocolmodeMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvdataoutmodeShift = 27
	RegisterLcdrgbyuvFieldLcdconvdataoutmodeMask  = 0x8000000
)

// GetLcdconvdataoutmode Configure color range for output data. 0: limited color range. 1: full color range.
func (r *RegisterLcdrgbyuvType) GetLcdconvdataoutmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvdataoutmodeMask) != 0
}

// SetLcdconvdataoutmode Configure color range for output data. 0: limited color range. 1: full color range.
func (r *RegisterLcdrgbyuvType) SetLcdconvdataoutmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvdataoutmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvdataoutmodeMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvdatainmodeShift = 28
	RegisterLcdrgbyuvFieldLcdconvdatainmodeMask  = 0x10000000
)

// GetLcdconvdatainmode Configure color range for input data. 0: limited color range. 1: full color range.
func (r *RegisterLcdrgbyuvType) GetLcdconvdatainmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvdatainmodeMask) != 0
}

// SetLcdconvdatainmode Configure color range for input data. 0: limited color range. 1: full color range.
func (r *RegisterLcdrgbyuvType) SetLcdconvdatainmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvdatainmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvdatainmodeMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvmode8bitsonShift = 29
	RegisterLcdrgbyuvFieldLcdconvmode8bitsonMask  = 0x20000000
)

// GetLcdconvmode8bitson 0: 16-bit mode. 1: 8-bit mode.
func (r *RegisterLcdrgbyuvType) GetLcdconvmode8bitson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvmode8bitsonMask) != 0
}

// SetLcdconvmode8bitson 0: 16-bit mode. 1: 8-bit mode.
func (r *RegisterLcdrgbyuvType) SetLcdconvmode8bitson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvmode8bitsonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvmode8bitsonMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvtransmodeShift = 30
	RegisterLcdrgbyuvFieldLcdconvtransmodeMask  = 0x40000000
)

// GetLcdconvtransmode 0: converted to RGB format. 1: converted to YUV format.
func (r *RegisterLcdrgbyuvType) GetLcdconvtransmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvtransmodeMask) != 0
}

// SetLcdconvtransmode 0: converted to RGB format. 1: converted to YUV format.
func (r *RegisterLcdrgbyuvType) SetLcdconvtransmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvtransmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvtransmodeMask)
	}
}

const (
	RegisterLcdrgbyuvFieldLcdconvbypassShift = 31
	RegisterLcdrgbyuvFieldLcdconvbypassMask  = 0x80000000
)

// GetLcdconvbypass 0: Bypass converter. 1: Enable converter.
func (r *RegisterLcdrgbyuvType) GetLcdconvbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdrgbyuvFieldLcdconvbypassMask) != 0
}

// SetLcdconvbypass 0: Bypass converter. 1: Enable converter.
func (r *RegisterLcdrgbyuvType) SetLcdconvbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdrgbyuvFieldLcdconvbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdrgbyuvFieldLcdconvbypassMask)
	}
}

// RegisterLcduserType LCD user configuration register
type RegisterLcduserType uint32

func (r *RegisterLcduserType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcduserType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcduserType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcduserType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcduserType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcduserFieldLcddoutcyclelenShift = 0
	RegisterLcduserFieldLcddoutcyclelenMask  = 0x1fff
)

// GetLcddoutcyclelen Configure the cycles for DOUT phase of LCD module. The cycles = this value + 1.
func (r *RegisterLcduserType) GetLcddoutcyclelen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcddoutcyclelenMask) >> RegisterLcduserFieldLcddoutcyclelenShift)
}

// SetLcddoutcyclelen Configure the cycles for DOUT phase of LCD module. The cycles = this value + 1.
func (r *RegisterLcduserType) SetLcddoutcyclelen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcddoutcyclelenMask)|(uint32(value)<<RegisterLcduserFieldLcddoutcyclelenShift))
}

const (
	RegisterLcduserFieldLcdalwaysoutenShift = 13
	RegisterLcduserFieldLcdalwaysoutenMask  = 0x2000
)

// GetLcdalwaysouten LCD continues outputting data when LCD is in DOUT phase, till LCD_CAM_LCD_START is cleared or LCD_CAM_LCD_RESET is set.
func (r *RegisterLcduserType) GetLcdalwaysouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdalwaysoutenMask) != 0
}

// SetLcdalwaysouten LCD continues outputting data when LCD is in DOUT phase, till LCD_CAM_LCD_START is cleared or LCD_CAM_LCD_RESET is set.
func (r *RegisterLcduserType) SetLcdalwaysouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdalwaysoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdalwaysoutenMask)
	}
}

const (
	RegisterLcduserFieldLcd8bitsorderShift = 19
	RegisterLcduserFieldLcd8bitsorderMask  = 0x80000
)

// GetLcd8bitsorder 1: Swap every two data bytes, valid in 8-bit mode. 0: Do not swap.
func (r *RegisterLcduserType) GetLcd8bitsorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcd8bitsorderMask) != 0
}

// SetLcd8bitsorder 1: Swap every two data bytes, valid in 8-bit mode. 0: Do not swap.
func (r *RegisterLcduserType) SetLcd8bitsorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcd8bitsorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcd8bitsorderMask)
	}
}

const (
	RegisterLcduserFieldLcdupdateShift = 20
	RegisterLcduserFieldLcdupdateMask  = 0x100000
)

// GetLcdupdate 1: Update LCD registers. This bit is cleared by hardware. 0: Do not care.
func (r *RegisterLcduserType) GetLcdupdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdupdateMask) != 0
}

// SetLcdupdate 1: Update LCD registers. This bit is cleared by hardware. 0: Do not care.
func (r *RegisterLcduserType) SetLcdupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdupdateMask)
	}
}

const (
	RegisterLcduserFieldLcdbitorderShift = 21
	RegisterLcduserFieldLcdbitorderMask  = 0x200000
)

// GetLcdbitorder 1: Change data bit order. Change LCD_DATA_out[7:0] to LCD_DATA_out[0:7] in 8-bit mode, and bits[15:0] to bits[0:15] in 16-bit mode. 0: Do not change.
func (r *RegisterLcduserType) GetLcdbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdbitorderMask) != 0
}

// SetLcdbitorder 1: Change data bit order. Change LCD_DATA_out[7:0] to LCD_DATA_out[0:7] in 8-bit mode, and bits[15:0] to bits[0:15] in 16-bit mode. 0: Do not change.
func (r *RegisterLcduserType) SetLcdbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdbitorderMask)
	}
}

const (
	RegisterLcduserFieldLcdbyteorderShift = 22
	RegisterLcduserFieldLcdbyteorderMask  = 0x400000
)

// GetLcdbyteorder 1: Invert data byte order, only valid in 16-bit mode. 0: Do not invert.
func (r *RegisterLcduserType) GetLcdbyteorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdbyteorderMask) != 0
}

// SetLcdbyteorder 1: Invert data byte order, only valid in 16-bit mode. 0: Do not invert.
func (r *RegisterLcduserType) SetLcdbyteorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdbyteorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdbyteorderMask)
	}
}

const (
	RegisterLcduserFieldLcd2byteenShift = 23
	RegisterLcduserFieldLcd2byteenMask  = 0x800000
)

// GetLcd2byteen 1: The width of output LCD data is 16 bits. 0: The width of output LCD data is 8 bits.
func (r *RegisterLcduserType) GetLcd2byteen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcd2byteenMask) != 0
}

// SetLcd2byteen 1: The width of output LCD data is 16 bits. 0: The width of output LCD data is 8 bits.
func (r *RegisterLcduserType) SetLcd2byteen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcd2byteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcd2byteenMask)
	}
}

const (
	RegisterLcduserFieldLcddoutShift = 24
	RegisterLcduserFieldLcddoutMask  = 0x1000000
)

// GetLcddout 1: Be able to send data out in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) GetLcddout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcddoutMask) != 0
}

// SetLcddout 1: Be able to send data out in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) SetLcddout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcddoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcddoutMask)
	}
}

const (
	RegisterLcduserFieldLcddummyShift = 25
	RegisterLcduserFieldLcddummyMask  = 0x2000000
)

// GetLcddummy 1: Enable DUMMY phase in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) GetLcddummy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcddummyMask) != 0
}

// SetLcddummy 1: Enable DUMMY phase in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) SetLcddummy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcddummyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcddummyMask)
	}
}

const (
	RegisterLcduserFieldLcdcmdShift = 26
	RegisterLcduserFieldLcdcmdMask  = 0x4000000
)

// GetLcdcmd 1: Be able to send command in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) GetLcdcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdcmdMask) != 0
}

// SetLcdcmd 1: Be able to send command in LCD sequence when LCD starts. 0: Disable.
func (r *RegisterLcduserType) SetLcdcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdcmdMask)
	}
}

const (
	RegisterLcduserFieldLcdstartShift = 27
	RegisterLcduserFieldLcdstartMask  = 0x8000000
)

// GetLcdstart LCD starts sending data enable signal, valid in high level.
func (r *RegisterLcduserType) GetLcdstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdstartMask) != 0
}

// SetLcdstart LCD starts sending data enable signal, valid in high level.
func (r *RegisterLcduserType) SetLcdstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdstartMask)
	}
}

const (
	RegisterLcduserFieldLcdresetShift = 28
	RegisterLcduserFieldLcdresetMask  = 0x10000000
)

// SetLcdreset Reset LCD module.
func (r *RegisterLcduserType) SetLcdreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdresetMask)
	}
}

const (
	RegisterLcduserFieldLcddummycyclelenShift = 29
	RegisterLcduserFieldLcddummycyclelenMask  = 0x60000000
)

// GetLcddummycyclelen Configure DUMMY cycles. DUMMY cycles = this value + 1.
func (r *RegisterLcduserType) GetLcddummycyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcddummycyclelenMask) >> RegisterLcduserFieldLcddummycyclelenShift)
}

// SetLcddummycyclelen Configure DUMMY cycles. DUMMY cycles = this value + 1.
func (r *RegisterLcduserType) SetLcddummycyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcddummycyclelenMask)|(uint32(value)<<RegisterLcduserFieldLcddummycyclelenShift))
}

const (
	RegisterLcduserFieldLcdcmd2cycleenShift = 31
	RegisterLcduserFieldLcdcmd2cycleenMask  = 0x80000000
)

// GetLcdcmd2cycleen The cycle length of command phase. 1: 2 cycles. 0: 1 cycle.
func (r *RegisterLcduserType) GetLcdcmd2cycleen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcduserFieldLcdcmd2cycleenMask) != 0
}

// SetLcdcmd2cycleen The cycle length of command phase. 1: 2 cycles. 0: 1 cycle.
func (r *RegisterLcduserType) SetLcdcmd2cycleen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcduserFieldLcdcmd2cycleenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcduserFieldLcdcmd2cycleenMask)
	}
}

// RegisterLcdmiscType LCD MISC configuration register
type RegisterLcdmiscType uint32

func (r *RegisterLcdmiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdmiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdmiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdmiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdmiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdmiscFieldLcdafifothresholdnumShift = 1
	RegisterLcdmiscFieldLcdafifothresholdnumMask  = 0x3e
)

// GetLcdafifothresholdnum Set the threshold for Async Tx FIFO full event.
func (r *RegisterLcdmiscType) GetLcdafifothresholdnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdafifothresholdnumMask) >> RegisterLcdmiscFieldLcdafifothresholdnumShift)
}

// SetLcdafifothresholdnum Set the threshold for Async Tx FIFO full event.
func (r *RegisterLcdmiscType) SetLcdafifothresholdnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdafifothresholdnumMask)|(uint32(value)<<RegisterLcdmiscFieldLcdafifothresholdnumShift))
}

const (
	RegisterLcdmiscFieldLcdvfkcyclelenShift = 6
	RegisterLcdmiscFieldLcdvfkcyclelenMask  = 0xfc0
)

// GetLcdvfkcyclelen Configure the setup cycles in LCD non-RGB mode. Setup cycles expected = this value + 1.
func (r *RegisterLcdmiscType) GetLcdvfkcyclelen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdvfkcyclelenMask) >> RegisterLcdmiscFieldLcdvfkcyclelenShift)
}

// SetLcdvfkcyclelen Configure the setup cycles in LCD non-RGB mode. Setup cycles expected = this value + 1.
func (r *RegisterLcdmiscType) SetLcdvfkcyclelen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdvfkcyclelenMask)|(uint32(value)<<RegisterLcdmiscFieldLcdvfkcyclelenShift))
}

const (
	RegisterLcdmiscFieldLcdvbkcyclelenShift = 12
	RegisterLcdmiscFieldLcdvbkcyclelenMask  = 0x1fff000
)

// GetLcdvbkcyclelen Configure the hold time cycles in LCD non-RGB mode. Hold cycles expected = this value + 1. %Configure the cycles for vertical back blank region in LCD RGB mode, the cycles = this value + 1. Or configure the hold time cycles in LCD non-RGB mode, the cycles = this value + 1.
func (r *RegisterLcdmiscType) GetLcdvbkcyclelen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdvbkcyclelenMask) >> RegisterLcdmiscFieldLcdvbkcyclelenShift)
}

// SetLcdvbkcyclelen Configure the hold time cycles in LCD non-RGB mode. Hold cycles expected = this value + 1. %Configure the cycles for vertical back blank region in LCD RGB mode, the cycles = this value + 1. Or configure the hold time cycles in LCD non-RGB mode, the cycles = this value + 1.
func (r *RegisterLcdmiscType) SetLcdvbkcyclelen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdvbkcyclelenMask)|(uint32(value)<<RegisterLcdmiscFieldLcdvbkcyclelenShift))
}

const (
	RegisterLcdmiscFieldLcdnextframeenShift = 25
	RegisterLcdmiscFieldLcdnextframeenMask  = 0x2000000
)

// GetLcdnextframeen 1: Send the next frame data when the current frame is sent out. 0: LCD stops when the current frame is sent out.
func (r *RegisterLcdmiscType) GetLcdnextframeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdnextframeenMask) != 0
}

// SetLcdnextframeen 1: Send the next frame data when the current frame is sent out. 0: LCD stops when the current frame is sent out.
func (r *RegisterLcdmiscType) SetLcdnextframeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdnextframeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdnextframeenMask)
	}
}

const (
	RegisterLcdmiscFieldLcdbkenShift = 26
	RegisterLcdmiscFieldLcdbkenMask  = 0x4000000
)

// GetLcdbken 1: Enable blank region when LCD sends data out. 0: No blank region.
func (r *RegisterLcdmiscType) GetLcdbken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdbkenMask) != 0
}

// SetLcdbken 1: Enable blank region when LCD sends data out. 0: No blank region.
func (r *RegisterLcdmiscType) SetLcdbken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdbkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdbkenMask)
	}
}

const (
	RegisterLcdmiscFieldLcdafiforesetShift = 27
	RegisterLcdmiscFieldLcdafiforesetMask  = 0x8000000
)

// SetLcdafiforeset Async Tx FIFO reset signal.
func (r *RegisterLcdmiscType) SetLcdafiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdafiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdafiforesetMask)
	}
}

const (
	RegisterLcdmiscFieldLcdcddatasetShift = 28
	RegisterLcdmiscFieldLcdcddatasetMask  = 0x10000000
)

// GetLcdcddataset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in DOUT phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) GetLcdcddataset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdcddatasetMask) != 0
}

// SetLcdcddataset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in DOUT phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) SetLcdcddataset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdcddatasetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdcddatasetMask)
	}
}

const (
	RegisterLcdmiscFieldLcdcddummysetShift = 29
	RegisterLcdmiscFieldLcdcddummysetMask  = 0x20000000
)

// GetLcdcddummyset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in DUMMY phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) GetLcdcddummyset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdcddummysetMask) != 0
}

// SetLcdcddummyset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in DUMMY phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) SetLcdcddummyset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdcddummysetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdcddummysetMask)
	}
}

const (
	RegisterLcdmiscFieldLcdcdcmdsetShift = 30
	RegisterLcdmiscFieldLcdcdcmdsetMask  = 0x40000000
)

// GetLcdcdcmdset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in CMD phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) GetLcdcdcmdset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdcdcmdsetMask) != 0
}

// SetLcdcdcmdset 1: LCD_CD = !LCD_CAM_LCD_CD_IDLE_EDGE when LCD is in CMD phase. 0: LCD_CD = LCD_CAM_LCD_CD_IDLE_EDGE.
func (r *RegisterLcdmiscType) SetLcdcdcmdset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdcdcmdsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdcdcmdsetMask)
	}
}

const (
	RegisterLcdmiscFieldLcdcdidleedgeShift = 31
	RegisterLcdmiscFieldLcdcdidleedgeMask  = 0x80000000
)

// GetLcdcdidleedge The default value of LCD_CD.
func (r *RegisterLcdmiscType) GetLcdcdidleedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmiscFieldLcdcdidleedgeMask) != 0
}

// SetLcdcdidleedge The default value of LCD_CD.
func (r *RegisterLcdmiscType) SetLcdcdidleedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmiscFieldLcdcdidleedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmiscFieldLcdcdidleedgeMask)
	}
}

// RegisterLcdctrlType LCD signal configuration register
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

// GetLcdhbfront It is the horizontal blank front porch of a frame.
func (r *RegisterLcdctrlType) GetLcdhbfront() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdhbfrontMask) >> RegisterLcdctrlFieldLcdhbfrontShift)
}

// SetLcdhbfront It is the horizontal blank front porch of a frame.
func (r *RegisterLcdctrlType) SetLcdhbfront(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdhbfrontMask)|(uint32(value)<<RegisterLcdctrlFieldLcdhbfrontShift))
}

const (
	RegisterLcdctrlFieldLcdvaheightShift = 11
	RegisterLcdctrlFieldLcdvaheightMask  = 0x1ff800
)

// GetLcdvaheight It is the vertical active height of a frame.
func (r *RegisterLcdctrlType) GetLcdvaheight() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdvaheightMask) >> RegisterLcdctrlFieldLcdvaheightShift)
}

// SetLcdvaheight It is the vertical active height of a frame.
func (r *RegisterLcdctrlType) SetLcdvaheight(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdvaheightMask)|(uint32(value)<<RegisterLcdctrlFieldLcdvaheightShift))
}

const (
	RegisterLcdctrlFieldLcdvtheightShift = 21
	RegisterLcdctrlFieldLcdvtheightMask  = 0x7fe00000
)

// GetLcdvtheight It is the vertical total height of a frame.
func (r *RegisterLcdctrlType) GetLcdvtheight() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdvtheightMask) >> RegisterLcdctrlFieldLcdvtheightShift)
}

// SetLcdvtheight It is the vertical total height of a frame.
func (r *RegisterLcdctrlType) SetLcdvtheight(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdvtheightMask)|(uint32(value)<<RegisterLcdctrlFieldLcdvtheightShift))
}

const (
	RegisterLcdctrlFieldLcdrgbmodeenShift = 31
	RegisterLcdctrlFieldLcdrgbmodeenMask  = 0x80000000
)

// GetLcdrgbmodeen 1: Enable RGB mode, and input VSYNC, HSYNC, and DE signals. 0: Disable.
func (r *RegisterLcdctrlType) GetLcdrgbmodeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrlFieldLcdrgbmodeenMask) != 0
}

// SetLcdrgbmodeen 1: Enable RGB mode, and input VSYNC, HSYNC, and DE signals. 0: Disable.
func (r *RegisterLcdctrlType) SetLcdrgbmodeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrlFieldLcdrgbmodeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrlFieldLcdrgbmodeenMask)
	}
}

// RegisterLcdctrl1Type LCD signal configuration register 1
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

// GetLcdvbfront It is the vertical blank front porch of a frame.
func (r *RegisterLcdctrl1Type) GetLcdvbfront() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdvbfrontMask) >> RegisterLcdctrl1FieldLcdvbfrontShift)
}

// SetLcdvbfront It is the vertical blank front porch of a frame.
func (r *RegisterLcdctrl1Type) SetLcdvbfront(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdvbfrontMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdvbfrontShift))
}

const (
	RegisterLcdctrl1FieldLcdhawidthShift = 8
	RegisterLcdctrl1FieldLcdhawidthMask  = 0xfff00
)

// GetLcdhawidth It is the horizontal active width of a frame.
func (r *RegisterLcdctrl1Type) GetLcdhawidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdhawidthMask) >> RegisterLcdctrl1FieldLcdhawidthShift)
}

// SetLcdhawidth It is the horizontal active width of a frame.
func (r *RegisterLcdctrl1Type) SetLcdhawidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdhawidthMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdhawidthShift))
}

const (
	RegisterLcdctrl1FieldLcdhtwidthShift = 20
	RegisterLcdctrl1FieldLcdhtwidthMask  = 0xfff00000
)

// GetLcdhtwidth It is the horizontal total width of a frame.
func (r *RegisterLcdctrl1Type) GetLcdhtwidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl1FieldLcdhtwidthMask) >> RegisterLcdctrl1FieldLcdhtwidthShift)
}

// SetLcdhtwidth It is the horizontal total width of a frame.
func (r *RegisterLcdctrl1Type) SetLcdhtwidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl1FieldLcdhtwidthMask)|(uint32(value)<<RegisterLcdctrl1FieldLcdhtwidthShift))
}

// RegisterLcdctrl2Type LCD signal configuration register 2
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

// GetLcdvsyncwidth It is the width of LCD_VSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) GetLcdvsyncwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdvsyncwidthMask) >> RegisterLcdctrl2FieldLcdvsyncwidthShift)
}

// SetLcdvsyncwidth It is the width of LCD_VSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) SetLcdvsyncwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdvsyncwidthMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdvsyncwidthShift))
}

const (
	RegisterLcdctrl2FieldLcdvsyncidlepolShift = 7
	RegisterLcdctrl2FieldLcdvsyncidlepolMask  = 0x80
)

// GetLcdvsyncidlepol It is the idle value of LCD_VSYNC.
func (r *RegisterLcdctrl2Type) GetLcdvsyncidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdvsyncidlepolMask) != 0
}

// SetLcdvsyncidlepol It is the idle value of LCD_VSYNC.
func (r *RegisterLcdctrl2Type) SetLcdvsyncidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldLcdvsyncidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdvsyncidlepolMask)
	}
}

const (
	RegisterLcdctrl2FieldLcddeidlepolShift = 8
	RegisterLcdctrl2FieldLcddeidlepolMask  = 0x100
)

// GetLcddeidlepol It is the idle value of LCD_DE.
func (r *RegisterLcdctrl2Type) GetLcddeidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcddeidlepolMask) != 0
}

// SetLcddeidlepol It is the idle value of LCD_DE.
func (r *RegisterLcdctrl2Type) SetLcddeidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldLcddeidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcddeidlepolMask)
	}
}

const (
	RegisterLcdctrl2FieldLcdhsblankenShift = 9
	RegisterLcdctrl2FieldLcdhsblankenMask  = 0x200
)

// GetLcdhsblanken 1: The pulse of LCD_HSYNC is out in vertical blanking lines in RGB mode. 0: LCD_HSYNC pulse is valid only in active region lines in RGB mode.
func (r *RegisterLcdctrl2Type) GetLcdhsblanken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsblankenMask) != 0
}

// SetLcdhsblanken 1: The pulse of LCD_HSYNC is out in vertical blanking lines in RGB mode. 0: LCD_HSYNC pulse is valid only in active region lines in RGB mode.
func (r *RegisterLcdctrl2Type) SetLcdhsblanken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldLcdhsblankenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsblankenMask)
	}
}

const (
	RegisterLcdctrl2FieldLcdhsyncwidthShift = 16
	RegisterLcdctrl2FieldLcdhsyncwidthMask  = 0x7f0000
)

// GetLcdhsyncwidth It is the width of LCD_HSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) GetLcdhsyncwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsyncwidthMask) >> RegisterLcdctrl2FieldLcdhsyncwidthShift)
}

// SetLcdhsyncwidth It is the width of LCD_HSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) SetLcdhsyncwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsyncwidthMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdhsyncwidthShift))
}

const (
	RegisterLcdctrl2FieldLcdhsyncidlepolShift = 23
	RegisterLcdctrl2FieldLcdhsyncidlepolMask  = 0x800000
)

// GetLcdhsyncidlepol It is the idle value of LCD_HSYNC.
func (r *RegisterLcdctrl2Type) GetLcdhsyncidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsyncidlepolMask) != 0
}

// SetLcdhsyncidlepol It is the idle value of LCD_HSYNC.
func (r *RegisterLcdctrl2Type) SetLcdhsyncidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdctrl2FieldLcdhsyncidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsyncidlepolMask)
	}
}

const (
	RegisterLcdctrl2FieldLcdhsyncpositionShift = 24
	RegisterLcdctrl2FieldLcdhsyncpositionMask  = 0xff000000
)

// GetLcdhsyncposition It is the position of LCD_HSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) GetLcdhsyncposition() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdctrl2FieldLcdhsyncpositionMask) >> RegisterLcdctrl2FieldLcdhsyncpositionShift)
}

// SetLcdhsyncposition It is the position of LCD_HSYNC active pulse in a line.
func (r *RegisterLcdctrl2Type) SetLcdhsyncposition(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdctrl2FieldLcdhsyncpositionMask)|(uint32(value)<<RegisterLcdctrl2FieldLcdhsyncpositionShift))
}

// RegisterLcdcmdvalType LCD command value configuration register
type RegisterLcdcmdvalType uint32

func (r *RegisterLcdcmdvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdcmdvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdcmdvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdcmdvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdcmdvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdcmdvalFieldLcdcmdvalueShift = 0
	RegisterLcdcmdvalFieldLcdcmdvalueMask  = 0xffffffff
)

// GetLcdcmdvalue The LCD write command value.
func (r *RegisterLcdcmdvalType) GetLcdcmdvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcdcmdvalFieldLcdcmdvalueMask) >> RegisterLcdcmdvalFieldLcdcmdvalueShift)
}

// SetLcdcmdvalue The LCD write command value.
func (r *RegisterLcdcmdvalType) SetLcdcmdvalue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdcmdvalFieldLcdcmdvalueMask)|(uint32(value)<<RegisterLcdcmdvalFieldLcdcmdvalueShift))
}

// RegisterLcddlymodeType LCD signal delay configuration register
type RegisterLcddlymodeType uint32

func (r *RegisterLcddlymodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcddlymodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcddlymodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcddlymodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcddlymodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcddlymodeFieldLcdcdmodeShift = 0
	RegisterLcddlymodeFieldLcdcdmodeMask  = 0x3
)

// GetLcdcdmode The output LCD_CD is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) GetLcdcdmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddlymodeFieldLcdcdmodeMask) >> RegisterLcddlymodeFieldLcdcdmodeShift)
}

// SetLcdcdmode The output LCD_CD is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) SetLcdcdmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddlymodeFieldLcdcdmodeMask)|(uint32(value)<<RegisterLcddlymodeFieldLcdcdmodeShift))
}

const (
	RegisterLcddlymodeFieldLcddemodeShift = 2
	RegisterLcddlymodeFieldLcddemodeMask  = 0xc
)

// GetLcddemode The output LCD_DE is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) GetLcddemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddlymodeFieldLcddemodeMask) >> RegisterLcddlymodeFieldLcddemodeShift)
}

// SetLcddemode The output LCD_DE is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) SetLcddemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddlymodeFieldLcddemodeMask)|(uint32(value)<<RegisterLcddlymodeFieldLcddemodeShift))
}

const (
	RegisterLcddlymodeFieldLcdhsyncmodeShift = 4
	RegisterLcddlymodeFieldLcdhsyncmodeMask  = 0x30
)

// GetLcdhsyncmode The output LCD_HSYNC is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) GetLcdhsyncmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddlymodeFieldLcdhsyncmodeMask) >> RegisterLcddlymodeFieldLcdhsyncmodeShift)
}

// SetLcdhsyncmode The output LCD_HSYNC is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) SetLcdhsyncmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddlymodeFieldLcdhsyncmodeMask)|(uint32(value)<<RegisterLcddlymodeFieldLcdhsyncmodeShift))
}

const (
	RegisterLcddlymodeFieldLcdvsyncmodeShift = 6
	RegisterLcddlymodeFieldLcdvsyncmodeMask  = 0xc0
)

// GetLcdvsyncmode The output LCD_VSYNC is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delay by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) GetLcdvsyncmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddlymodeFieldLcdvsyncmodeMask) >> RegisterLcddlymodeFieldLcdvsyncmodeShift)
}

// SetLcdvsyncmode The output LCD_VSYNC is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delay by the falling edge of LCD_CLK.
func (r *RegisterLcddlymodeType) SetLcdvsyncmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddlymodeFieldLcdvsyncmodeMask)|(uint32(value)<<RegisterLcddlymodeFieldLcdvsyncmodeShift))
}

// RegisterLcddatadoutmodeType LCD data delay configuration register
type RegisterLcddatadoutmodeType uint32

func (r *RegisterLcddatadoutmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcddatadoutmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcddatadoutmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcddatadoutmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcddatadoutmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcddatadoutmodeFieldDout0modeShift = 0
	RegisterLcddatadoutmodeFieldDout0modeMask  = 0x3
)

// GetDout0mode The output data bit 0 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout0mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout0modeMask) >> RegisterLcddatadoutmodeFieldDout0modeShift)
}

// SetDout0mode The output data bit 0 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout0mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout0modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout0modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout1modeShift = 2
	RegisterLcddatadoutmodeFieldDout1modeMask  = 0xc
)

// GetDout1mode The output data bit 1 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout1mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout1modeMask) >> RegisterLcddatadoutmodeFieldDout1modeShift)
}

// SetDout1mode The output data bit 1 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout1mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout1modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout1modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout2modeShift = 4
	RegisterLcddatadoutmodeFieldDout2modeMask  = 0x30
)

// GetDout2mode The output data bit 2 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout2mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout2modeMask) >> RegisterLcddatadoutmodeFieldDout2modeShift)
}

// SetDout2mode The output data bit 2 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout2mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout2modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout2modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout3modeShift = 6
	RegisterLcddatadoutmodeFieldDout3modeMask  = 0xc0
)

// GetDout3mode The output data bit 3 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout3mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout3modeMask) >> RegisterLcddatadoutmodeFieldDout3modeShift)
}

// SetDout3mode The output data bit 3 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout3mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout3modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout3modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout4modeShift = 8
	RegisterLcddatadoutmodeFieldDout4modeMask  = 0x300
)

// GetDout4mode The output data bit 4 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout4mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout4modeMask) >> RegisterLcddatadoutmodeFieldDout4modeShift)
}

// SetDout4mode The output data bit 4 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout4mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout4modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout4modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout5modeShift = 10
	RegisterLcddatadoutmodeFieldDout5modeMask  = 0xc00
)

// GetDout5mode The output data bit 5 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout5mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout5modeMask) >> RegisterLcddatadoutmodeFieldDout5modeShift)
}

// SetDout5mode The output data bit 5 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout5mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout5modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout5modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout6modeShift = 12
	RegisterLcddatadoutmodeFieldDout6modeMask  = 0x3000
)

// GetDout6mode The output data bit 6 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout6mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout6modeMask) >> RegisterLcddatadoutmodeFieldDout6modeShift)
}

// SetDout6mode The output data bit 6 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout6mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout6modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout6modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout7modeShift = 14
	RegisterLcddatadoutmodeFieldDout7modeMask  = 0xc000
)

// GetDout7mode The output data bit 7 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout7mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout7modeMask) >> RegisterLcddatadoutmodeFieldDout7modeShift)
}

// SetDout7mode The output data bit 7 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout7mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout7modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout7modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout8modeShift = 16
	RegisterLcddatadoutmodeFieldDout8modeMask  = 0x30000
)

// GetDout8mode The output data bit 8 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout8mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout8modeMask) >> RegisterLcddatadoutmodeFieldDout8modeShift)
}

// SetDout8mode The output data bit 8 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout8mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout8modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout8modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout9modeShift = 18
	RegisterLcddatadoutmodeFieldDout9modeMask  = 0xc0000
)

// GetDout9mode The output data bit 9 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout9mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout9modeMask) >> RegisterLcddatadoutmodeFieldDout9modeShift)
}

// SetDout9mode The output data bit 9 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout9mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout9modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout9modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout10modeShift = 20
	RegisterLcddatadoutmodeFieldDout10modeMask  = 0x300000
)

// GetDout10mode The output data bit 10 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout10mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout10modeMask) >> RegisterLcddatadoutmodeFieldDout10modeShift)
}

// SetDout10mode The output data bit 10 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout10mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout10modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout10modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout11modeShift = 22
	RegisterLcddatadoutmodeFieldDout11modeMask  = 0xc00000
)

// GetDout11mode The output data bit 11 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout11mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout11modeMask) >> RegisterLcddatadoutmodeFieldDout11modeShift)
}

// SetDout11mode The output data bit 11 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout11mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout11modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout11modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout12modeShift = 24
	RegisterLcddatadoutmodeFieldDout12modeMask  = 0x3000000
)

// GetDout12mode The output data bit 12 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout12mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout12modeMask) >> RegisterLcddatadoutmodeFieldDout12modeShift)
}

// SetDout12mode The output data bit 12 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout12mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout12modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout12modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout13modeShift = 26
	RegisterLcddatadoutmodeFieldDout13modeMask  = 0xc000000
)

// GetDout13mode The output data bit 13 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout13mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout13modeMask) >> RegisterLcddatadoutmodeFieldDout13modeShift)
}

// SetDout13mode The output data bit 13 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout13mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout13modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout13modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout14modeShift = 28
	RegisterLcddatadoutmodeFieldDout14modeMask  = 0x30000000
)

// GetDout14mode The output data bit 14 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout14mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout14modeMask) >> RegisterLcddatadoutmodeFieldDout14modeShift)
}

// SetDout14mode The output data bit 14 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout14mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout14modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout14modeShift))
}

const (
	RegisterLcddatadoutmodeFieldDout15modeShift = 30
	RegisterLcddatadoutmodeFieldDout15modeMask  = 0xc0000000
)

// GetDout15mode The output data bit 15 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) GetDout15mode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcddatadoutmodeFieldDout15modeMask) >> RegisterLcddatadoutmodeFieldDout15modeShift)
}

// SetDout15mode The output data bit 15 is delayed by module clock LCD_CLK. 0: output without delay. 1: delayed by the rising edge of LCD_CLK. 2: delayed by the falling edge of LCD_CLK.
func (r *RegisterLcddatadoutmodeType) SetDout15mode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcddatadoutmodeFieldDout15modeMask)|(uint32(value)<<RegisterLcddatadoutmodeFieldDout15modeShift))
}

// RegisterLcdmaintenaType LCD_CAM GDMA interrupt enable register
type RegisterLcdmaintenaType uint32

func (r *RegisterLcdmaintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdmaintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdmaintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdmaintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdmaintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdmaintenaFieldLcdvsyncintenaShift = 0
	RegisterLcdmaintenaFieldLcdvsyncintenaMask  = 0x1
)

// GetLcdvsyncintena The enable bit for LCD_CAM_LCD_VSYNC_INT interrupt.
func (r *RegisterLcdmaintenaType) GetLcdvsyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintenaFieldLcdvsyncintenaMask) != 0
}

// SetLcdvsyncintena The enable bit for LCD_CAM_LCD_VSYNC_INT interrupt.
func (r *RegisterLcdmaintenaType) SetLcdvsyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintenaFieldLcdvsyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintenaFieldLcdvsyncintenaMask)
	}
}

const (
	RegisterLcdmaintenaFieldLcdtransdoneintenaShift = 1
	RegisterLcdmaintenaFieldLcdtransdoneintenaMask  = 0x2
)

// GetLcdtransdoneintena The enable bit for LCD_CAM_LCD_TRANS_DONE_INT interrupt.
func (r *RegisterLcdmaintenaType) GetLcdtransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintenaFieldLcdtransdoneintenaMask) != 0
}

// SetLcdtransdoneintena The enable bit for LCD_CAM_LCD_TRANS_DONE_INT interrupt.
func (r *RegisterLcdmaintenaType) SetLcdtransdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintenaFieldLcdtransdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintenaFieldLcdtransdoneintenaMask)
	}
}

const (
	RegisterLcdmaintenaFieldCamvsyncintenaShift = 2
	RegisterLcdmaintenaFieldCamvsyncintenaMask  = 0x4
)

// GetCamvsyncintena The enable bit for LCD_CAM_CAM_VSYNC_INT interrupt.
func (r *RegisterLcdmaintenaType) GetCamvsyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintenaFieldCamvsyncintenaMask) != 0
}

// SetCamvsyncintena The enable bit for LCD_CAM_CAM_VSYNC_INT interrupt.
func (r *RegisterLcdmaintenaType) SetCamvsyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintenaFieldCamvsyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintenaFieldCamvsyncintenaMask)
	}
}

const (
	RegisterLcdmaintenaFieldCamhsintenaShift = 3
	RegisterLcdmaintenaFieldCamhsintenaMask  = 0x8
)

// GetCamhsintena The enable bit for LCD_CAM_CAM_HS_INT interrupt.
func (r *RegisterLcdmaintenaType) GetCamhsintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintenaFieldCamhsintenaMask) != 0
}

// SetCamhsintena The enable bit for LCD_CAM_CAM_HS_INT interrupt.
func (r *RegisterLcdmaintenaType) SetCamhsintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintenaFieldCamhsintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintenaFieldCamhsintenaMask)
	}
}

// RegisterLcdmaintrawType LCD_CAM GDMA raw interrupt status register
type RegisterLcdmaintrawType uint32

func (r *RegisterLcdmaintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdmaintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdmaintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdmaintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdmaintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdmaintrawFieldLcdvsyncintrawShift = 0
	RegisterLcdmaintrawFieldLcdvsyncintrawMask  = 0x1
)

// GetLcdvsyncintraw The raw bit for LCD_CAM_LCD_VSYNC_INT interrupt.
func (r *RegisterLcdmaintrawType) GetLcdvsyncintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintrawFieldLcdvsyncintrawMask) != 0
}

const (
	RegisterLcdmaintrawFieldLcdtransdoneintrawShift = 1
	RegisterLcdmaintrawFieldLcdtransdoneintrawMask  = 0x2
)

// GetLcdtransdoneintraw The raw bit for LCD_CAM_LCD_TRANS_DONE_INT interrupt.
func (r *RegisterLcdmaintrawType) GetLcdtransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintrawFieldLcdtransdoneintrawMask) != 0
}

const (
	RegisterLcdmaintrawFieldCamvsyncintrawShift = 2
	RegisterLcdmaintrawFieldCamvsyncintrawMask  = 0x4
)

// GetCamvsyncintraw The raw bit for LCD_CAM_CAM_VSYNC_INT interrupt.
func (r *RegisterLcdmaintrawType) GetCamvsyncintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintrawFieldCamvsyncintrawMask) != 0
}

const (
	RegisterLcdmaintrawFieldCamhsintrawShift = 3
	RegisterLcdmaintrawFieldCamhsintrawMask  = 0x8
)

// GetCamhsintraw The raw bit for LCD_CAM_CAM_HS_INT interrupt.
func (r *RegisterLcdmaintrawType) GetCamhsintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintrawFieldCamhsintrawMask) != 0
}

// RegisterLcdmaintstType LCD_CAM GDMA masked interrupt status register
type RegisterLcdmaintstType uint32

func (r *RegisterLcdmaintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdmaintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdmaintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdmaintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdmaintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdmaintstFieldLcdvsyncintstShift = 0
	RegisterLcdmaintstFieldLcdvsyncintstMask  = 0x1
)

// GetLcdvsyncintst The status bit for LCD_CAM_LCD_VSYNC_INT interrupt.
func (r *RegisterLcdmaintstType) GetLcdvsyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintstFieldLcdvsyncintstMask) != 0
}

const (
	RegisterLcdmaintstFieldLcdtransdoneintstShift = 1
	RegisterLcdmaintstFieldLcdtransdoneintstMask  = 0x2
)

// GetLcdtransdoneintst The status bit for LCD_CAM_LCD_TRANS_DONE_INT interrupt.
func (r *RegisterLcdmaintstType) GetLcdtransdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintstFieldLcdtransdoneintstMask) != 0
}

const (
	RegisterLcdmaintstFieldCamvsyncintstShift = 2
	RegisterLcdmaintstFieldCamvsyncintstMask  = 0x4
)

// GetCamvsyncintst The status bit for LCD_CAM_CAM_VSYNC_INT interrupt.
func (r *RegisterLcdmaintstType) GetCamvsyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintstFieldCamvsyncintstMask) != 0
}

const (
	RegisterLcdmaintstFieldCamhsintstShift = 3
	RegisterLcdmaintstFieldCamhsintstMask  = 0x8
)

// GetCamhsintst The status bit for LCD_CAM_CAM_HS_INT interrupt.
func (r *RegisterLcdmaintstType) GetCamhsintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcdmaintstFieldCamhsintstMask) != 0
}

// RegisterLcdmaintclrType LCD_CAM GDMA interrupt clear register
type RegisterLcdmaintclrType uint32

func (r *RegisterLcdmaintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdmaintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdmaintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdmaintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdmaintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdmaintclrFieldLcdvsyncintclrShift = 0
	RegisterLcdmaintclrFieldLcdvsyncintclrMask  = 0x1
)

// SetLcdvsyncintclr The clear bit for LCD_CAM_LCD_VSYNC_INT interrupt.
func (r *RegisterLcdmaintclrType) SetLcdvsyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintclrFieldLcdvsyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintclrFieldLcdvsyncintclrMask)
	}
}

const (
	RegisterLcdmaintclrFieldLcdtransdoneintclrShift = 1
	RegisterLcdmaintclrFieldLcdtransdoneintclrMask  = 0x2
)

// SetLcdtransdoneintclr The clear bit for LCD_CAM_LCD_TRANS_DONE_INT interrupt.
func (r *RegisterLcdmaintclrType) SetLcdtransdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintclrFieldLcdtransdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintclrFieldLcdtransdoneintclrMask)
	}
}

const (
	RegisterLcdmaintclrFieldCamvsyncintclrShift = 2
	RegisterLcdmaintclrFieldCamvsyncintclrMask  = 0x4
)

// SetCamvsyncintclr The clear bit for LCD_CAM_CAM_VSYNC_INT interrupt.
func (r *RegisterLcdmaintclrType) SetCamvsyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintclrFieldCamvsyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintclrFieldCamvsyncintclrMask)
	}
}

const (
	RegisterLcdmaintclrFieldCamhsintclrShift = 3
	RegisterLcdmaintclrFieldCamhsintclrMask  = 0x8
)

// SetCamhsintclr The clear bit for LCD_CAM_CAM_HS_INT interrupt.
func (r *RegisterLcdmaintclrType) SetCamhsintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcdmaintclrFieldCamhsintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcdmaintclrFieldCamhsintclrMask)
	}
}

// RegisterLcregdateType Version control register
type RegisterLcregdateType uint32

func (r *RegisterLcregdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcregdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcregdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcregdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcregdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcregdateFieldLcdateShift = 0
	RegisterLcregdateFieldLcdateMask  = 0xfffffff
)

// GetLcdate Version control register
func (r *RegisterLcregdateType) GetLcdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcregdateFieldLcdateMask) >> RegisterLcregdateFieldLcdateShift)
}

// SetLcdate Version control register
func (r *RegisterLcregdateType) SetLcdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcregdateFieldLcdateMask)|(uint32(value)<<RegisterLcregdateFieldLcdateShift))
}
