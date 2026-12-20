//go:build stm32h7

package ltdc

import (
	"unsafe"
	"volatile"
)

var (
	Ltdc = (*_ltdc)(unsafe.Pointer(uintptr(0x50001000)))
)

type _ltdc struct {
	_        [8]byte
	Sscr     RegisterSscrType
	Bpcr     RegisterBpcrType
	Awcr     RegisterAwcrType
	Twcr     RegisterTwcrType
	Gcr      RegisterGcrType
	_        [8]byte
	Srcr     RegisterSrcrType
	_        [4]byte
	Bccr     RegisterBccrType
	_        [4]byte
	Ier      RegisterIerType
	Isr      RegisterIsrType
	Icr      RegisterIcrType
	Lipcr    RegisterLipcrType
	Cpsr     RegisterCpsrType
	Cdsr     RegisterCdsrType
	_        [56]byte
	L1cr     RegisterL1crType
	L1whpcr  RegisterL1whpcrType
	L1wvpcr  RegisterL1wvpcrType
	L1ckcr   RegisterL1ckcrType
	L1pfcr   RegisterL1pfcrType
	L1cacr   RegisterL1cacrType
	L1dccr   RegisterL1dccrType
	L1bfcr   RegisterL1bfcrType
	_        [8]byte
	L1cfbar  RegisterL1cfbarType
	L1cfblr  RegisterL1cfblrType
	L1cfblnr RegisterL1cfblnrType
	_        [12]byte
	L1clutwr RegisterL1clutwrType
	_        [60]byte
	L2cr     RegisterL2crType
	L2whpcr  RegisterL2whpcrType
	L2wvpcr  RegisterL2wvpcrType
	L2ckcr   RegisterL2ckcrType
	L2pfcr   RegisterL2pfcrType
	L2cacr   RegisterL2cacrType
	L2dccr   RegisterL2dccrType
	L2bfcr   RegisterL2bfcrType
	_        [8]byte
	L2cfbar  RegisterL2cfbarType
	L2cfblr  RegisterL2cfblrType
	L2cfblnr RegisterL2cfblnrType
	_        [12]byte
	L2clutwr RegisterL2clutwrType
}

// RegisterSscrType Synchronization Size Configuration Register
type RegisterSscrType uint32

func (r *RegisterSscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSscrFieldVshShift = 0
	RegisterSscrFieldVshMask  = 0x7ff
)

// GetVsh Vertical Synchronization Height (in units of horizontal scan line)
func (r *RegisterSscrType) GetVsh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSscrFieldVshMask) >> RegisterSscrFieldVshShift)
}

// SetVsh Vertical Synchronization Height (in units of horizontal scan line)
func (r *RegisterSscrType) SetVsh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSscrFieldVshMask)|(uint32(value)<<RegisterSscrFieldVshShift))
}

const (
	RegisterSscrFieldHswShift = 16
	RegisterSscrFieldHswMask  = 0x3ff0000
)

// GetHsw Horizontal Synchronization Width (in units of pixel clock period)
func (r *RegisterSscrType) GetHsw() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSscrFieldHswMask) >> RegisterSscrFieldHswShift)
}

// SetHsw Horizontal Synchronization Width (in units of pixel clock period)
func (r *RegisterSscrType) SetHsw(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSscrFieldHswMask)|(uint32(value)<<RegisterSscrFieldHswShift))
}

// RegisterBpcrType Back Porch Configuration Register
type RegisterBpcrType uint32

func (r *RegisterBpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBpcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBpcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBpcrFieldAvbpShift = 0
	RegisterBpcrFieldAvbpMask  = 0x7ff
)

// GetAvbp Accumulated Vertical back porch (in units of horizontal scan line)
func (r *RegisterBpcrType) GetAvbp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBpcrFieldAvbpMask) >> RegisterBpcrFieldAvbpShift)
}

// SetAvbp Accumulated Vertical back porch (in units of horizontal scan line)
func (r *RegisterBpcrType) SetAvbp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBpcrFieldAvbpMask)|(uint32(value)<<RegisterBpcrFieldAvbpShift))
}

const (
	RegisterBpcrFieldAhbpShift = 16
	RegisterBpcrFieldAhbpMask  = 0xfff0000
)

// GetAhbp Accumulated Horizontal back porch (in units of pixel clock period)
func (r *RegisterBpcrType) GetAhbp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBpcrFieldAhbpMask) >> RegisterBpcrFieldAhbpShift)
}

// SetAhbp Accumulated Horizontal back porch (in units of pixel clock period)
func (r *RegisterBpcrType) SetAhbp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBpcrFieldAhbpMask)|(uint32(value)<<RegisterBpcrFieldAhbpShift))
}

// RegisterAwcrType Active Width Configuration Register
type RegisterAwcrType uint32

func (r *RegisterAwcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAwcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAwcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAwcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAwcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAwcrFieldAahShift = 0
	RegisterAwcrFieldAahMask  = 0x7ff
)

// GetAah Accumulated Active Height (in units of horizontal scan line)
func (r *RegisterAwcrType) GetAah() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAwcrFieldAahMask) >> RegisterAwcrFieldAahShift)
}

// SetAah Accumulated Active Height (in units of horizontal scan line)
func (r *RegisterAwcrType) SetAah(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAwcrFieldAahMask)|(uint32(value)<<RegisterAwcrFieldAahShift))
}

const (
	RegisterAwcrFieldAavShift = 16
	RegisterAwcrFieldAavMask  = 0xfff0000
)

// GetAav AAV
func (r *RegisterAwcrType) GetAav() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAwcrFieldAavMask) >> RegisterAwcrFieldAavShift)
}

// SetAav AAV
func (r *RegisterAwcrType) SetAav(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAwcrFieldAavMask)|(uint32(value)<<RegisterAwcrFieldAavShift))
}

// RegisterTwcrType Total Width Configuration Register
type RegisterTwcrType uint32

func (r *RegisterTwcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTwcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTwcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTwcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTwcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTwcrFieldTotalhShift = 0
	RegisterTwcrFieldTotalhMask  = 0x7ff
)

// GetTotalh Total Height (in units of horizontal scan line)
func (r *RegisterTwcrType) GetTotalh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTwcrFieldTotalhMask) >> RegisterTwcrFieldTotalhShift)
}

// SetTotalh Total Height (in units of horizontal scan line)
func (r *RegisterTwcrType) SetTotalh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTwcrFieldTotalhMask)|(uint32(value)<<RegisterTwcrFieldTotalhShift))
}

const (
	RegisterTwcrFieldTotalwShift = 16
	RegisterTwcrFieldTotalwMask  = 0xfff0000
)

// GetTotalw Total Width (in units of pixel clock period)
func (r *RegisterTwcrType) GetTotalw() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTwcrFieldTotalwMask) >> RegisterTwcrFieldTotalwShift)
}

// SetTotalw Total Width (in units of pixel clock period)
func (r *RegisterTwcrType) SetTotalw(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTwcrFieldTotalwMask)|(uint32(value)<<RegisterTwcrFieldTotalwShift))
}

// RegisterGcrType Global Control Register
type RegisterGcrType uint32

func (r *RegisterGcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGcrFieldLtdcenShift = 0
	RegisterGcrFieldLtdcenMask  = 0x1
)

// GetLtdcen LCD-TFT controller enable bit
func (r *RegisterGcrType) GetLtdcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldLtdcenMask) != 0
}

// SetLtdcen LCD-TFT controller enable bit
func (r *RegisterGcrType) SetLtdcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldLtdcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldLtdcenMask)
	}
}

const (
	RegisterGcrFieldDbwShift = 4
	RegisterGcrFieldDbwMask  = 0x70
)

// GetDbw Dither Blue Width
func (r *RegisterGcrType) GetDbw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldDbwMask) >> RegisterGcrFieldDbwShift)
}

const (
	RegisterGcrFieldDgwShift = 8
	RegisterGcrFieldDgwMask  = 0x700
)

// GetDgw Dither Green Width
func (r *RegisterGcrType) GetDgw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldDgwMask) >> RegisterGcrFieldDgwShift)
}

const (
	RegisterGcrFieldDrwShift = 12
	RegisterGcrFieldDrwMask  = 0x7000
)

// GetDrw Dither Red Width
func (r *RegisterGcrType) GetDrw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldDrwMask) >> RegisterGcrFieldDrwShift)
}

const (
	RegisterGcrFieldDenShift = 16
	RegisterGcrFieldDenMask  = 0x10000
)

// GetDen Dither Enable
func (r *RegisterGcrType) GetDen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldDenMask) != 0
}

// SetDen Dither Enable
func (r *RegisterGcrType) SetDen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldDenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldDenMask)
	}
}

const (
	RegisterGcrFieldPcpolShift = 28
	RegisterGcrFieldPcpolMask  = 0x10000000
)

// GetPcpol Pixel Clock Polarity
func (r *RegisterGcrType) GetPcpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldPcpolMask) != 0
}

// SetPcpol Pixel Clock Polarity
func (r *RegisterGcrType) SetPcpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldPcpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldPcpolMask)
	}
}

const (
	RegisterGcrFieldDepolShift = 29
	RegisterGcrFieldDepolMask  = 0x20000000
)

// GetDepol Data Enable Polarity
func (r *RegisterGcrType) GetDepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldDepolMask) != 0
}

// SetDepol Data Enable Polarity
func (r *RegisterGcrType) SetDepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldDepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldDepolMask)
	}
}

const (
	RegisterGcrFieldVspolShift = 30
	RegisterGcrFieldVspolMask  = 0x40000000
)

// GetVspol Vertical Synchronization Polarity
func (r *RegisterGcrType) GetVspol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldVspolMask) != 0
}

// SetVspol Vertical Synchronization Polarity
func (r *RegisterGcrType) SetVspol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldVspolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldVspolMask)
	}
}

const (
	RegisterGcrFieldHspolShift = 31
	RegisterGcrFieldHspolMask  = 0x80000000
)

// GetHspol Horizontal Synchronization Polarity
func (r *RegisterGcrType) GetHspol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGcrFieldHspolMask) != 0
}

// SetHspol Horizontal Synchronization Polarity
func (r *RegisterGcrType) SetHspol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGcrFieldHspolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGcrFieldHspolMask)
	}
}

// RegisterSrcrType Shadow Reload Configuration Register
type RegisterSrcrType uint32

func (r *RegisterSrcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSrcrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSrcrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSrcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrcrFieldImrShift = 0
	RegisterSrcrFieldImrMask  = 0x1
)

// GetImr Immediate Reload
func (r *RegisterSrcrType) GetImr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrcrFieldImrMask) != 0
}

// SetImr Immediate Reload
//
// SetImr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSrcrType) SetImr() {
	volatile.StoreUint32((*uint32)(r), RegisterSrcrFieldImrMask)
}

const (
	RegisterSrcrFieldVbrShift = 1
	RegisterSrcrFieldVbrMask  = 0x2
)

// GetVbr Vertical Blanking Reload
func (r *RegisterSrcrType) GetVbr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrcrFieldVbrMask) != 0
}

// SetVbr Vertical Blanking Reload
//
// SetVbr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSrcrType) SetVbr() {
	volatile.StoreUint32((*uint32)(r), RegisterSrcrFieldVbrMask)
}

// RegisterBccrType Background Color Configuration Register
type RegisterBccrType uint32

func (r *RegisterBccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBccrFieldBcblueShift = 0
	RegisterBccrFieldBcblueMask  = 0xff
)

// GetBcblue Background Color Blue value
func (r *RegisterBccrType) GetBcblue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBccrFieldBcblueMask) >> RegisterBccrFieldBcblueShift)
}

// SetBcblue Background Color Blue value
func (r *RegisterBccrType) SetBcblue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBccrFieldBcblueMask)|(uint32(value)<<RegisterBccrFieldBcblueShift))
}

const (
	RegisterBccrFieldBcgreenShift = 8
	RegisterBccrFieldBcgreenMask  = 0xff00
)

// GetBcgreen Background Color Green value
func (r *RegisterBccrType) GetBcgreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBccrFieldBcgreenMask) >> RegisterBccrFieldBcgreenShift)
}

// SetBcgreen Background Color Green value
func (r *RegisterBccrType) SetBcgreen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBccrFieldBcgreenMask)|(uint32(value)<<RegisterBccrFieldBcgreenShift))
}

const (
	RegisterBccrFieldBcredShift = 16
	RegisterBccrFieldBcredMask  = 0xff0000
)

// GetBcred Background Color Red value
func (r *RegisterBccrType) GetBcred() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBccrFieldBcredMask) >> RegisterBccrFieldBcredShift)
}

// SetBcred Background Color Red value
func (r *RegisterBccrType) SetBcred(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBccrFieldBcredMask)|(uint32(value)<<RegisterBccrFieldBcredShift))
}

// RegisterIerType Interrupt Enable Register
type RegisterIerType uint32

func (r *RegisterIerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIerFieldLieShift = 0
	RegisterIerFieldLieMask  = 0x1
)

// GetLie Line Interrupt Enable
func (r *RegisterIerType) GetLie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldLieMask) != 0
}

// SetLie Line Interrupt Enable
func (r *RegisterIerType) SetLie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldLieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldLieMask)
	}
}

const (
	RegisterIerFieldFuieShift = 1
	RegisterIerFieldFuieMask  = 0x2
)

// GetFuie FIFO Underrun Interrupt Enable
func (r *RegisterIerType) GetFuie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldFuieMask) != 0
}

// SetFuie FIFO Underrun Interrupt Enable
func (r *RegisterIerType) SetFuie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldFuieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldFuieMask)
	}
}

const (
	RegisterIerFieldTerrieShift = 2
	RegisterIerFieldTerrieMask  = 0x4
)

// GetTerrie Transfer Error Interrupt Enable
func (r *RegisterIerType) GetTerrie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldTerrieMask) != 0
}

// SetTerrie Transfer Error Interrupt Enable
func (r *RegisterIerType) SetTerrie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTerrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTerrieMask)
	}
}

const (
	RegisterIerFieldRrieShift = 3
	RegisterIerFieldRrieMask  = 0x8
)

// GetRrie Register Reload interrupt enable
func (r *RegisterIerType) GetRrie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIerFieldRrieMask) != 0
}

// SetRrie Register Reload interrupt enable
func (r *RegisterIerType) SetRrie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRrieMask)
	}
}

// RegisterIsrType Interrupt Status Register
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldLifShift = 0
	RegisterIsrFieldLifMask  = 0x1
)

// GetLif Line Interrupt flag
func (r *RegisterIsrType) GetLif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldLifMask) != 0
}

// SetLif Line Interrupt flag
func (r *RegisterIsrType) SetLif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldLifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldLifMask)
	}
}

const (
	RegisterIsrFieldFuifShift = 1
	RegisterIsrFieldFuifMask  = 0x2
)

// GetFuif FIFO Underrun Interrupt flag
func (r *RegisterIsrType) GetFuif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldFuifMask) != 0
}

// SetFuif FIFO Underrun Interrupt flag
func (r *RegisterIsrType) SetFuif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldFuifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldFuifMask)
	}
}

const (
	RegisterIsrFieldTerrifShift = 2
	RegisterIsrFieldTerrifMask  = 0x4
)

// GetTerrif Transfer Error interrupt flag
func (r *RegisterIsrType) GetTerrif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTerrifMask) != 0
}

// SetTerrif Transfer Error interrupt flag
func (r *RegisterIsrType) SetTerrif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTerrifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTerrifMask)
	}
}

const (
	RegisterIsrFieldRrifShift = 3
	RegisterIsrFieldRrifMask  = 0x8
)

// GetRrif Register Reload Interrupt Flag
func (r *RegisterIsrType) GetRrif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRrifMask) != 0
}

// SetRrif Register Reload Interrupt Flag
func (r *RegisterIsrType) SetRrif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldRrifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldRrifMask)
	}
}

// RegisterIcrType Interrupt Clear Register
type RegisterIcrType uint32

func (r *RegisterIcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIcrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIcrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcrFieldClifShift = 0
	RegisterIcrFieldClifMask  = 0x1
)

// ClearClif Clears the Line Interrupt Flag
//
// ClearClif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcrType) ClearClif() {
	volatile.StoreUint32((*uint32)(r), RegisterIcrFieldClifMask)
}

const (
	RegisterIcrFieldCfuifShift = 1
	RegisterIcrFieldCfuifMask  = 0x2
)

// ClearCfuif Clears the FIFO Underrun Interrupt flag
//
// ClearCfuif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcrType) ClearCfuif() {
	volatile.StoreUint32((*uint32)(r), RegisterIcrFieldCfuifMask)
}

const (
	RegisterIcrFieldCterrifShift = 2
	RegisterIcrFieldCterrifMask  = 0x4
)

// ClearCterrif Clears the Transfer Error Interrupt Flag
//
// ClearCterrif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcrType) ClearCterrif() {
	volatile.StoreUint32((*uint32)(r), RegisterIcrFieldCterrifMask)
}

const (
	RegisterIcrFieldCrrifShift = 3
	RegisterIcrFieldCrrifMask  = 0x8
)

// ClearCrrif Clears Register Reload Interrupt Flag
//
// ClearCrrif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcrType) ClearCrrif() {
	volatile.StoreUint32((*uint32)(r), RegisterIcrFieldCrrifMask)
}

// RegisterLipcrType Line Interrupt Position Configuration Register
type RegisterLipcrType uint32

func (r *RegisterLipcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLipcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLipcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLipcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLipcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLipcrFieldLiposShift = 0
	RegisterLipcrFieldLiposMask  = 0x7ff
)

// GetLipos Line Interrupt Position
func (r *RegisterLipcrType) GetLipos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLipcrFieldLiposMask) >> RegisterLipcrFieldLiposShift)
}

// SetLipos Line Interrupt Position
func (r *RegisterLipcrType) SetLipos(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLipcrFieldLiposMask)|(uint32(value)<<RegisterLipcrFieldLiposShift))
}

// RegisterCpsrType Current Position Status Register
type RegisterCpsrType uint32

func (r *RegisterCpsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpsrFieldCyposShift = 0
	RegisterCpsrFieldCyposMask  = 0xffff
)

// GetCypos Current Y Position
func (r *RegisterCpsrType) GetCypos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpsrFieldCyposMask) >> RegisterCpsrFieldCyposShift)
}

// SetCypos Current Y Position
func (r *RegisterCpsrType) SetCypos(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpsrFieldCyposMask)|(uint32(value)<<RegisterCpsrFieldCyposShift))
}

const (
	RegisterCpsrFieldCxposShift = 16
	RegisterCpsrFieldCxposMask  = 0xffff0000
)

// GetCxpos Current X Position
func (r *RegisterCpsrType) GetCxpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpsrFieldCxposMask) >> RegisterCpsrFieldCxposShift)
}

// SetCxpos Current X Position
func (r *RegisterCpsrType) SetCxpos(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpsrFieldCxposMask)|(uint32(value)<<RegisterCpsrFieldCxposShift))
}

// RegisterCdsrType Current Display Status Register
type RegisterCdsrType uint32

func (r *RegisterCdsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCdsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCdsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCdsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCdsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCdsrFieldVdesShift = 0
	RegisterCdsrFieldVdesMask  = 0x1
)

// GetVdes Vertical Data Enable display Status
func (r *RegisterCdsrType) GetVdes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdsrFieldVdesMask) != 0
}

// SetVdes Vertical Data Enable display Status
func (r *RegisterCdsrType) SetVdes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCdsrFieldVdesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCdsrFieldVdesMask)
	}
}

const (
	RegisterCdsrFieldHdesShift = 1
	RegisterCdsrFieldHdesMask  = 0x2
)

// GetHdes Horizontal Data Enable display Status
func (r *RegisterCdsrType) GetHdes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdsrFieldHdesMask) != 0
}

// SetHdes Horizontal Data Enable display Status
func (r *RegisterCdsrType) SetHdes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCdsrFieldHdesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCdsrFieldHdesMask)
	}
}

const (
	RegisterCdsrFieldVsyncsShift = 2
	RegisterCdsrFieldVsyncsMask  = 0x4
)

// GetVsyncs Vertical Synchronization display Status
func (r *RegisterCdsrType) GetVsyncs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdsrFieldVsyncsMask) != 0
}

// SetVsyncs Vertical Synchronization display Status
func (r *RegisterCdsrType) SetVsyncs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCdsrFieldVsyncsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCdsrFieldVsyncsMask)
	}
}

const (
	RegisterCdsrFieldHsyncsShift = 3
	RegisterCdsrFieldHsyncsMask  = 0x8
)

// GetHsyncs Horizontal Synchronization display Status
func (r *RegisterCdsrType) GetHsyncs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCdsrFieldHsyncsMask) != 0
}

// SetHsyncs Horizontal Synchronization display Status
func (r *RegisterCdsrType) SetHsyncs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCdsrFieldHsyncsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCdsrFieldHsyncsMask)
	}
}

// RegisterL1crType Layerx Control Register
type RegisterL1crType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1crFieldLenShift = 0
	RegisterL1crFieldLenMask  = 0x1
)

// GetLen Layer Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1crType) GetLen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL1crFieldLenMask) != 0
}

const (
	RegisterL1crFieldColkenShift = 1
	RegisterL1crFieldColkenMask  = 0x2
)

// GetColken Color Keying Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1crType) GetColken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL1crFieldColkenMask) != 0
}

const (
	RegisterL1crFieldClutenShift = 4
	RegisterL1crFieldClutenMask  = 0x10
)

// GetCluten Color Look-Up Table Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1crType) GetCluten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL1crFieldClutenMask) != 0
}

// RegisterL1crValue is a whole value of the L1CR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1crValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1crType) LoadValue() RegisterL1crValue {
	return RegisterL1crValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1crType) StoreValue(v RegisterL1crValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetLen returns the LEN field of v.
func (v RegisterL1crValue) GetLen() bool {
	return v&RegisterL1crFieldLenMask != 0
}

// WithLen returns v with the LEN field set to value.
func (v RegisterL1crValue) WithLen(value bool) RegisterL1crValue {
	if value {
		return v | RegisterL1crFieldLenMask
	}
	return v &^ RegisterL1crFieldLenMask
}

// GetColken returns the COLKEN field of v.
func (v RegisterL1crValue) GetColken() bool {
	return v&RegisterL1crFieldColkenMask != 0
}

// WithColken returns v with the COLKEN field set to value.
func (v RegisterL1crValue) WithColken(value bool) RegisterL1crValue {
	if value {
		return v | RegisterL1crFieldColkenMask
	}
	return v &^ RegisterL1crFieldColkenMask
}

// GetCluten returns the CLUTEN field of v.
func (v RegisterL1crValue) GetCluten() bool {
	return v&RegisterL1crFieldClutenMask != 0
}

// WithCluten returns v with the CLUTEN field set to value.
func (v RegisterL1crValue) WithCluten(value bool) RegisterL1crValue {
	if value {
		return v | RegisterL1crFieldClutenMask
	}
	return v &^ RegisterL1crFieldClutenMask
}

// RegisterL1whpcrType Layerx Window Horizontal Position Configuration Register
type RegisterL1whpcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1whpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1whpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1whpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1whpcrFieldWhstposShift = 0
	RegisterL1whpcrFieldWhstposMask  = 0xfff
)

// GetWhstpos Window Horizontal Start Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1whpcrType) GetWhstpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1whpcrFieldWhstposMask) >> RegisterL1whpcrFieldWhstposShift)
}

const (
	RegisterL1whpcrFieldWhspposShift = 16
	RegisterL1whpcrFieldWhspposMask  = 0xfff0000
)

// GetWhsppos Window Horizontal Stop Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1whpcrType) GetWhsppos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1whpcrFieldWhspposMask) >> RegisterL1whpcrFieldWhspposShift)
}

// RegisterL1whpcrValue is a whole value of the L1WHPCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1whpcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1whpcrType) LoadValue() RegisterL1whpcrValue {
	return RegisterL1whpcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1whpcrType) StoreValue(v RegisterL1whpcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetWhstpos returns the WHSTPOS field of v.
func (v RegisterL1whpcrValue) GetWhstpos() uint16 {
	return uint16((v & RegisterL1whpcrFieldWhstposMask) >> RegisterL1whpcrFieldWhstposShift)
}

// WithWhstpos returns v with the WHSTPOS field set to value.
func (v RegisterL1whpcrValue) WithWhstpos(value uint16) RegisterL1whpcrValue {
	return (v &^ RegisterL1whpcrFieldWhstposMask) | ((RegisterL1whpcrValue(value) << RegisterL1whpcrFieldWhstposShift) & RegisterL1whpcrFieldWhstposMask)
}

// GetWhsppos returns the WHSPPOS field of v.
func (v RegisterL1whpcrValue) GetWhsppos() uint16 {
	return uint16((v & RegisterL1whpcrFieldWhspposMask) >> RegisterL1whpcrFieldWhspposShift)
}

// WithWhsppos returns v with the WHSPPOS field set to value.
func (v RegisterL1whpcrValue) WithWhsppos(value uint16) RegisterL1whpcrValue {
	return (v &^ RegisterL1whpcrFieldWhspposMask) | ((RegisterL1whpcrValue(value) << RegisterL1whpcrFieldWhspposShift) & RegisterL1whpcrFieldWhspposMask)
}

// RegisterL1wvpcrType Layerx Window Vertical Position Configuration Register
type RegisterL1wvpcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1wvpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1wvpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1wvpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1wvpcrFieldWvstposShift = 0
	RegisterL1wvpcrFieldWvstposMask  = 0x7ff
)

// GetWvstpos Window Vertical Start Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1wvpcrType) GetWvstpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1wvpcrFieldWvstposMask) >> RegisterL1wvpcrFieldWvstposShift)
}

const (
	RegisterL1wvpcrFieldWvspposShift = 16
	RegisterL1wvpcrFieldWvspposMask  = 0x7ff0000
)

// GetWvsppos Window Vertical Stop Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1wvpcrType) GetWvsppos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1wvpcrFieldWvspposMask) >> RegisterL1wvpcrFieldWvspposShift)
}

// RegisterL1wvpcrValue is a whole value of the L1WVPCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1wvpcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1wvpcrType) LoadValue() RegisterL1wvpcrValue {
	return RegisterL1wvpcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1wvpcrType) StoreValue(v RegisterL1wvpcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetWvstpos returns the WVSTPOS field of v.
func (v RegisterL1wvpcrValue) GetWvstpos() uint16 {
	return uint16((v & RegisterL1wvpcrFieldWvstposMask) >> RegisterL1wvpcrFieldWvstposShift)
}

// WithWvstpos returns v with the WVSTPOS field set to value.
func (v RegisterL1wvpcrValue) WithWvstpos(value uint16) RegisterL1wvpcrValue {
	return (v &^ RegisterL1wvpcrFieldWvstposMask) | ((RegisterL1wvpcrValue(value) << RegisterL1wvpcrFieldWvstposShift) & RegisterL1wvpcrFieldWvstposMask)
}

// GetWvsppos returns the WVSPPOS field of v.
func (v RegisterL1wvpcrValue) GetWvsppos() uint16 {
	return uint16((v & RegisterL1wvpcrFieldWvspposMask) >> RegisterL1wvpcrFieldWvspposShift)
}

// WithWvsppos returns v with the WVSPPOS field set to value.
func (v RegisterL1wvpcrValue) WithWvsppos(value uint16) RegisterL1wvpcrValue {
	return (v &^ RegisterL1wvpcrFieldWvspposMask) | ((RegisterL1wvpcrValue(value) << RegisterL1wvpcrFieldWvspposShift) & RegisterL1wvpcrFieldWvspposMask)
}

// RegisterL1ckcrType Layerx Color Keying Configuration Register
type RegisterL1ckcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1ckcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1ckcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1ckcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1ckcrFieldCkblueShift = 0
	RegisterL1ckcrFieldCkblueMask  = 0xff
)

// GetCkblue Color Key Blue value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1ckcrType) GetCkblue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1ckcrFieldCkblueMask) >> RegisterL1ckcrFieldCkblueShift)
}

const (
	RegisterL1ckcrFieldCkgreenShift = 8
	RegisterL1ckcrFieldCkgreenMask  = 0xff00
)

// GetCkgreen Color Key Green value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1ckcrType) GetCkgreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1ckcrFieldCkgreenMask) >> RegisterL1ckcrFieldCkgreenShift)
}

const (
	RegisterL1ckcrFieldCkredShift = 16
	RegisterL1ckcrFieldCkredMask  = 0xff0000
)

// GetCkred Color Key Red value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1ckcrType) GetCkred() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1ckcrFieldCkredMask) >> RegisterL1ckcrFieldCkredShift)
}

// RegisterL1ckcrValue is a whole value of the L1CKCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1ckcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1ckcrType) LoadValue() RegisterL1ckcrValue {
	return RegisterL1ckcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1ckcrType) StoreValue(v RegisterL1ckcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCkblue returns the CKBLUE field of v.
func (v RegisterL1ckcrValue) GetCkblue() uint8 {
	return uint8((v & RegisterL1ckcrFieldCkblueMask) >> RegisterL1ckcrFieldCkblueShift)
}

// WithCkblue returns v with the CKBLUE field set to value.
func (v RegisterL1ckcrValue) WithCkblue(value uint8) RegisterL1ckcrValue {
	return (v &^ RegisterL1ckcrFieldCkblueMask) | ((RegisterL1ckcrValue(value) << RegisterL1ckcrFieldCkblueShift) & RegisterL1ckcrFieldCkblueMask)
}

// GetCkgreen returns the CKGREEN field of v.
func (v RegisterL1ckcrValue) GetCkgreen() uint8 {
	return uint8((v & RegisterL1ckcrFieldCkgreenMask) >> RegisterL1ckcrFieldCkgreenShift)
}

// WithCkgreen returns v with the CKGREEN field set to value.
func (v RegisterL1ckcrValue) WithCkgreen(value uint8) RegisterL1ckcrValue {
	return (v &^ RegisterL1ckcrFieldCkgreenMask) | ((RegisterL1ckcrValue(value) << RegisterL1ckcrFieldCkgreenShift) & RegisterL1ckcrFieldCkgreenMask)
}

// GetCkred returns the CKRED field of v.
func (v RegisterL1ckcrValue) GetCkred() uint8 {
	return uint8((v & RegisterL1ckcrFieldCkredMask) >> RegisterL1ckcrFieldCkredShift)
}

// WithCkred returns v with the CKRED field set to value.
func (v RegisterL1ckcrValue) WithCkred(value uint8) RegisterL1ckcrValue {
	return (v &^ RegisterL1ckcrFieldCkredMask) | ((RegisterL1ckcrValue(value) << RegisterL1ckcrFieldCkredShift) & RegisterL1ckcrFieldCkredMask)
}

// RegisterL1pfcrType Layerx Pixel Format Configuration Register
type RegisterL1pfcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1pfcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1pfcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1pfcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1pfcrFieldPfShift = 0
	RegisterL1pfcrFieldPfMask  = 0x7
)

// GetPf Pixel Format
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1pfcrType) GetPf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1pfcrFieldPfMask) >> RegisterL1pfcrFieldPfShift)
}

// RegisterL1pfcrValue is a whole value of the L1PFCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1pfcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1pfcrType) LoadValue() RegisterL1pfcrValue {
	return RegisterL1pfcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1pfcrType) StoreValue(v RegisterL1pfcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetPf returns the PF field of v.
func (v RegisterL1pfcrValue) GetPf() uint8 {
	return uint8((v & RegisterL1pfcrFieldPfMask) >> RegisterL1pfcrFieldPfShift)
}

// WithPf returns v with the PF field set to value.
func (v RegisterL1pfcrValue) WithPf(value uint8) RegisterL1pfcrValue {
	return (v &^ RegisterL1pfcrFieldPfMask) | ((RegisterL1pfcrValue(value) << RegisterL1pfcrFieldPfShift) & RegisterL1pfcrFieldPfMask)
}

// RegisterL1cacrType Layerx Constant Alpha Configuration Register
type RegisterL1cacrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1cacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1cacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1cacrFieldConstaShift = 0
	RegisterL1cacrFieldConstaMask  = 0xff
)

// GetConsta Constant Alpha
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cacrType) GetConsta() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1cacrFieldConstaMask) >> RegisterL1cacrFieldConstaShift)
}

// RegisterL1cacrValue is a whole value of the L1CACR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1cacrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cacrType) LoadValue() RegisterL1cacrValue {
	return RegisterL1cacrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1cacrType) StoreValue(v RegisterL1cacrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetConsta returns the CONSTA field of v.
func (v RegisterL1cacrValue) GetConsta() uint8 {
	return uint8((v & RegisterL1cacrFieldConstaMask) >> RegisterL1cacrFieldConstaShift)
}

// WithConsta returns v with the CONSTA field set to value.
func (v RegisterL1cacrValue) WithConsta(value uint8) RegisterL1cacrValue {
	return (v &^ RegisterL1cacrFieldConstaMask) | ((RegisterL1cacrValue(value) << RegisterL1cacrFieldConstaShift) & RegisterL1cacrFieldConstaMask)
}

// RegisterL1dccrType Layerx Default Color Configuration Register
type RegisterL1dccrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1dccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1dccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1dccrFieldDcblueShift = 0
	RegisterL1dccrFieldDcblueMask  = 0xff
)

// GetDcblue Default Color Blue
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) GetDcblue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1dccrFieldDcblueMask) >> RegisterL1dccrFieldDcblueShift)
}

const (
	RegisterL1dccrFieldDcgreenShift = 8
	RegisterL1dccrFieldDcgreenMask  = 0xff00
)

// GetDcgreen Default Color Green
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) GetDcgreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1dccrFieldDcgreenMask) >> RegisterL1dccrFieldDcgreenShift)
}

const (
	RegisterL1dccrFieldDcredShift = 16
	RegisterL1dccrFieldDcredMask  = 0xff0000
)

// GetDcred Default Color Red
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) GetDcred() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1dccrFieldDcredMask) >> RegisterL1dccrFieldDcredShift)
}

const (
	RegisterL1dccrFieldDcalphaShift = 24
	RegisterL1dccrFieldDcalphaMask  = 0xff000000
)

// GetDcalpha Default Color Alpha
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) GetDcalpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1dccrFieldDcalphaMask) >> RegisterL1dccrFieldDcalphaShift)
}

// RegisterL1dccrValue is a whole value of the L1DCCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1dccrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1dccrType) LoadValue() RegisterL1dccrValue {
	return RegisterL1dccrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1dccrType) StoreValue(v RegisterL1dccrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetDcblue returns the DCBLUE field of v.
func (v RegisterL1dccrValue) GetDcblue() uint8 {
	return uint8((v & RegisterL1dccrFieldDcblueMask) >> RegisterL1dccrFieldDcblueShift)
}

// WithDcblue returns v with the DCBLUE field set to value.
func (v RegisterL1dccrValue) WithDcblue(value uint8) RegisterL1dccrValue {
	return (v &^ RegisterL1dccrFieldDcblueMask) | ((RegisterL1dccrValue(value) << RegisterL1dccrFieldDcblueShift) & RegisterL1dccrFieldDcblueMask)
}

// GetDcgreen returns the DCGREEN field of v.
func (v RegisterL1dccrValue) GetDcgreen() uint8 {
	return uint8((v & RegisterL1dccrFieldDcgreenMask) >> RegisterL1dccrFieldDcgreenShift)
}

// WithDcgreen returns v with the DCGREEN field set to value.
func (v RegisterL1dccrValue) WithDcgreen(value uint8) RegisterL1dccrValue {
	return (v &^ RegisterL1dccrFieldDcgreenMask) | ((RegisterL1dccrValue(value) << RegisterL1dccrFieldDcgreenShift) & RegisterL1dccrFieldDcgreenMask)
}

// GetDcred returns the DCRED field of v.
func (v RegisterL1dccrValue) GetDcred() uint8 {
	return uint8((v & RegisterL1dccrFieldDcredMask) >> RegisterL1dccrFieldDcredShift)
}

// WithDcred returns v with the DCRED field set to value.
func (v RegisterL1dccrValue) WithDcred(value uint8) RegisterL1dccrValue {
	return (v &^ RegisterL1dccrFieldDcredMask) | ((RegisterL1dccrValue(value) << RegisterL1dccrFieldDcredShift) & RegisterL1dccrFieldDcredMask)
}

// GetDcalpha returns the DCALPHA field of v.
func (v RegisterL1dccrValue) GetDcalpha() uint8 {
	return uint8((v & RegisterL1dccrFieldDcalphaMask) >> RegisterL1dccrFieldDcalphaShift)
}

// WithDcalpha returns v with the DCALPHA field set to value.
func (v RegisterL1dccrValue) WithDcalpha(value uint8) RegisterL1dccrValue {
	return (v &^ RegisterL1dccrFieldDcalphaMask) | ((RegisterL1dccrValue(value) << RegisterL1dccrFieldDcalphaShift) & RegisterL1dccrFieldDcalphaMask)
}

// RegisterL1bfcrType Layerx Blending Factors Configuration Register
type RegisterL1bfcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1bfcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1bfcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1bfcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1bfcrFieldBf2Shift = 0
	RegisterL1bfcrFieldBf2Mask  = 0x7
)

// GetBf2 Blending Factor 2
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1bfcrType) GetBf2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1bfcrFieldBf2Mask) >> RegisterL1bfcrFieldBf2Shift)
}

const (
	RegisterL1bfcrFieldBf1Shift = 8
	RegisterL1bfcrFieldBf1Mask  = 0x700
)

// GetBf1 Blending Factor 1
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1bfcrType) GetBf1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1bfcrFieldBf1Mask) >> RegisterL1bfcrFieldBf1Shift)
}

// RegisterL1bfcrValue is a whole value of the L1BFCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1bfcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1bfcrType) LoadValue() RegisterL1bfcrValue {
	return RegisterL1bfcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1bfcrType) StoreValue(v RegisterL1bfcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetBf2 returns the BF2 field of v.
func (v RegisterL1bfcrValue) GetBf2() uint8 {
	return uint8((v & RegisterL1bfcrFieldBf2Mask) >> RegisterL1bfcrFieldBf2Shift)
}

// WithBf2 returns v with the BF2 field set to value.
func (v RegisterL1bfcrValue) WithBf2(value uint8) RegisterL1bfcrValue {
	return (v &^ RegisterL1bfcrFieldBf2Mask) | ((RegisterL1bfcrValue(value) << RegisterL1bfcrFieldBf2Shift) & RegisterL1bfcrFieldBf2Mask)
}

// GetBf1 returns the BF1 field of v.
func (v RegisterL1bfcrValue) GetBf1() uint8 {
	return uint8((v & RegisterL1bfcrFieldBf1Mask) >> RegisterL1bfcrFieldBf1Shift)
}

// WithBf1 returns v with the BF1 field set to value.
func (v RegisterL1bfcrValue) WithBf1(value uint8) RegisterL1bfcrValue {
	return (v &^ RegisterL1bfcrFieldBf1Mask) | ((RegisterL1bfcrValue(value) << RegisterL1bfcrFieldBf1Shift) & RegisterL1bfcrFieldBf1Mask)
}

// RegisterL1cfbarType Layerx Color Frame Buffer Address Register
type RegisterL1cfbarType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1cfbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1cfbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1cfbarFieldCfbaddShift = 0
	RegisterL1cfbarFieldCfbaddMask  = 0xffffffff
)

// GetCfbadd Color Frame Buffer Start Address
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfbarType) GetCfbadd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterL1cfbarFieldCfbaddMask) >> RegisterL1cfbarFieldCfbaddShift)
}

// RegisterL1cfbarValue is a whole value of the L1CFBAR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1cfbarValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfbarType) LoadValue() RegisterL1cfbarValue {
	return RegisterL1cfbarValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1cfbarType) StoreValue(v RegisterL1cfbarValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfbadd returns the CFBADD field of v.
func (v RegisterL1cfbarValue) GetCfbadd() uint32 {
	return uint32((v & RegisterL1cfbarFieldCfbaddMask) >> RegisterL1cfbarFieldCfbaddShift)
}

// WithCfbadd returns v with the CFBADD field set to value.
func (v RegisterL1cfbarValue) WithCfbadd(value uint32) RegisterL1cfbarValue {
	return (v &^ RegisterL1cfbarFieldCfbaddMask) | ((RegisterL1cfbarValue(value) << RegisterL1cfbarFieldCfbaddShift) & RegisterL1cfbarFieldCfbaddMask)
}

// RegisterL1cfblrType Layerx Color Frame Buffer Length Register
type RegisterL1cfblrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1cfblrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1cfblrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1cfblrFieldCfbllShift = 0
	RegisterL1cfblrFieldCfbllMask  = 0x1fff
)

// GetCfbll Color Frame Buffer Line Length
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblrType) GetCfbll() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1cfblrFieldCfbllMask) >> RegisterL1cfblrFieldCfbllShift)
}

const (
	RegisterL1cfblrFieldCfbpShift = 16
	RegisterL1cfblrFieldCfbpMask  = 0x1fff0000
)

// GetCfbp Color Frame Buffer Pitch in bytes
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblrType) GetCfbp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1cfblrFieldCfbpMask) >> RegisterL1cfblrFieldCfbpShift)
}

// RegisterL1cfblrValue is a whole value of the L1CFBLR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1cfblrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblrType) LoadValue() RegisterL1cfblrValue {
	return RegisterL1cfblrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1cfblrType) StoreValue(v RegisterL1cfblrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfbll returns the CFBLL field of v.
func (v RegisterL1cfblrValue) GetCfbll() uint16 {
	return uint16((v & RegisterL1cfblrFieldCfbllMask) >> RegisterL1cfblrFieldCfbllShift)
}

// WithCfbll returns v with the CFBLL field set to value.
func (v RegisterL1cfblrValue) WithCfbll(value uint16) RegisterL1cfblrValue {
	return (v &^ RegisterL1cfblrFieldCfbllMask) | ((RegisterL1cfblrValue(value) << RegisterL1cfblrFieldCfbllShift) & RegisterL1cfblrFieldCfbllMask)
}

// GetCfbp returns the CFBP field of v.
func (v RegisterL1cfblrValue) GetCfbp() uint16 {
	return uint16((v & RegisterL1cfblrFieldCfbpMask) >> RegisterL1cfblrFieldCfbpShift)
}

// WithCfbp returns v with the CFBP field set to value.
func (v RegisterL1cfblrValue) WithCfbp(value uint16) RegisterL1cfblrValue {
	return (v &^ RegisterL1cfblrFieldCfbpMask) | ((RegisterL1cfblrValue(value) << RegisterL1cfblrFieldCfbpShift) & RegisterL1cfblrFieldCfbpMask)
}

// RegisterL1cfblnrType Layerx ColorFrame Buffer Line Number Register
type RegisterL1cfblnrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblnrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1cfblnrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1cfblnrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1cfblnrFieldCfblnbrShift = 0
	RegisterL1cfblnrFieldCfblnbrMask  = 0x7ff
)

// GetCfblnbr Frame Buffer Line Number
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblnrType) GetCfblnbr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL1cfblnrFieldCfblnbrMask) >> RegisterL1cfblnrFieldCfblnbrShift)
}

// RegisterL1cfblnrValue is a whole value of the L1CFBLNR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL1cfblnrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL1cfblnrType) LoadValue() RegisterL1cfblnrValue {
	return RegisterL1cfblnrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL1cfblnrType) StoreValue(v RegisterL1cfblnrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfblnbr returns the CFBLNBR field of v.
func (v RegisterL1cfblnrValue) GetCfblnbr() uint16 {
	return uint16((v & RegisterL1cfblnrFieldCfblnbrMask) >> RegisterL1cfblnrFieldCfblnbrShift)
}

// WithCfblnbr returns v with the CFBLNBR field set to value.
func (v RegisterL1cfblnrValue) WithCfblnbr(value uint16) RegisterL1cfblnrValue {
	return (v &^ RegisterL1cfblnrFieldCfblnbrMask) | ((RegisterL1cfblnrValue(value) << RegisterL1cfblnrFieldCfblnbrShift) & RegisterL1cfblnrFieldCfblnbrMask)
}

// RegisterL1clutwrType Layerx CLUT Write Register
type RegisterL1clutwrType uint32

func (r *RegisterL1clutwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL1clutwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL1clutwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterL1clutwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterL1clutwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL1clutwrFieldBlueShift = 0
	RegisterL1clutwrFieldBlueMask  = 0xff
)

// GetBlue Blue value
func (r *RegisterL1clutwrType) GetBlue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1clutwrFieldBlueMask) >> RegisterL1clutwrFieldBlueShift)
}

// SetBlue Blue value
func (r *RegisterL1clutwrType) SetBlue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL1clutwrFieldBlueMask)|(uint32(value)<<RegisterL1clutwrFieldBlueShift))
}

const (
	RegisterL1clutwrFieldGreenShift = 8
	RegisterL1clutwrFieldGreenMask  = 0xff00
)

// GetGreen Green value
func (r *RegisterL1clutwrType) GetGreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1clutwrFieldGreenMask) >> RegisterL1clutwrFieldGreenShift)
}

// SetGreen Green value
func (r *RegisterL1clutwrType) SetGreen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL1clutwrFieldGreenMask)|(uint32(value)<<RegisterL1clutwrFieldGreenShift))
}

const (
	RegisterL1clutwrFieldRedShift = 16
	RegisterL1clutwrFieldRedMask  = 0xff0000
)

// GetRed Red value
func (r *RegisterL1clutwrType) GetRed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1clutwrFieldRedMask) >> RegisterL1clutwrFieldRedShift)
}

// SetRed Red value
func (r *RegisterL1clutwrType) SetRed(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL1clutwrFieldRedMask)|(uint32(value)<<RegisterL1clutwrFieldRedShift))
}

const (
	RegisterL1clutwrFieldClutaddShift = 24
	RegisterL1clutwrFieldClutaddMask  = 0xff000000
)

// GetClutadd CLUT Address
func (r *RegisterL1clutwrType) GetClutadd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL1clutwrFieldClutaddMask) >> RegisterL1clutwrFieldClutaddShift)
}

// SetClutadd CLUT Address
func (r *RegisterL1clutwrType) SetClutadd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL1clutwrFieldClutaddMask)|(uint32(value)<<RegisterL1clutwrFieldClutaddShift))
}

// RegisterL2crType Layerx Control Register
type RegisterL2crType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2crFieldLenShift = 0
	RegisterL2crFieldLenMask  = 0x1
)

// GetLen Layer Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2crType) GetLen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL2crFieldLenMask) != 0
}

const (
	RegisterL2crFieldColkenShift = 1
	RegisterL2crFieldColkenMask  = 0x2
)

// GetColken Color Keying Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2crType) GetColken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL2crFieldColkenMask) != 0
}

const (
	RegisterL2crFieldClutenShift = 4
	RegisterL2crFieldClutenMask  = 0x10
)

// GetCluten Color Look-Up Table Enable
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2crType) GetCluten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterL2crFieldClutenMask) != 0
}

// RegisterL2crValue is a whole value of the L2CR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2crValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2crType) LoadValue() RegisterL2crValue {
	return RegisterL2crValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2crType) StoreValue(v RegisterL2crValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetLen returns the LEN field of v.
func (v RegisterL2crValue) GetLen() bool {
	return v&RegisterL2crFieldLenMask != 0
}

// WithLen returns v with the LEN field set to value.
func (v RegisterL2crValue) WithLen(value bool) RegisterL2crValue {
	if value {
		return v | RegisterL2crFieldLenMask
	}
	return v &^ RegisterL2crFieldLenMask
}

// GetColken returns the COLKEN field of v.
func (v RegisterL2crValue) GetColken() bool {
	return v&RegisterL2crFieldColkenMask != 0
}

// WithColken returns v with the COLKEN field set to value.
func (v RegisterL2crValue) WithColken(value bool) RegisterL2crValue {
	if value {
		return v | RegisterL2crFieldColkenMask
	}
	return v &^ RegisterL2crFieldColkenMask
}

// GetCluten returns the CLUTEN field of v.
func (v RegisterL2crValue) GetCluten() bool {
	return v&RegisterL2crFieldClutenMask != 0
}

// WithCluten returns v with the CLUTEN field set to value.
func (v RegisterL2crValue) WithCluten(value bool) RegisterL2crValue {
	if value {
		return v | RegisterL2crFieldClutenMask
	}
	return v &^ RegisterL2crFieldClutenMask
}

// RegisterL2whpcrType Layerx Window Horizontal Position Configuration Register
type RegisterL2whpcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2whpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2whpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2whpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2whpcrFieldWhstposShift = 0
	RegisterL2whpcrFieldWhstposMask  = 0xfff
)

// GetWhstpos Window Horizontal Start Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2whpcrType) GetWhstpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2whpcrFieldWhstposMask) >> RegisterL2whpcrFieldWhstposShift)
}

const (
	RegisterL2whpcrFieldWhspposShift = 16
	RegisterL2whpcrFieldWhspposMask  = 0xfff0000
)

// GetWhsppos Window Horizontal Stop Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2whpcrType) GetWhsppos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2whpcrFieldWhspposMask) >> RegisterL2whpcrFieldWhspposShift)
}

// RegisterL2whpcrValue is a whole value of the L2WHPCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2whpcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2whpcrType) LoadValue() RegisterL2whpcrValue {
	return RegisterL2whpcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2whpcrType) StoreValue(v RegisterL2whpcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetWhstpos returns the WHSTPOS field of v.
func (v RegisterL2whpcrValue) GetWhstpos() uint16 {
	return uint16((v & RegisterL2whpcrFieldWhstposMask) >> RegisterL2whpcrFieldWhstposShift)
}

// WithWhstpos returns v with the WHSTPOS field set to value.
func (v RegisterL2whpcrValue) WithWhstpos(value uint16) RegisterL2whpcrValue {
	return (v &^ RegisterL2whpcrFieldWhstposMask) | ((RegisterL2whpcrValue(value) << RegisterL2whpcrFieldWhstposShift) & RegisterL2whpcrFieldWhstposMask)
}

// GetWhsppos returns the WHSPPOS field of v.
func (v RegisterL2whpcrValue) GetWhsppos() uint16 {
	return uint16((v & RegisterL2whpcrFieldWhspposMask) >> RegisterL2whpcrFieldWhspposShift)
}

// WithWhsppos returns v with the WHSPPOS field set to value.
func (v RegisterL2whpcrValue) WithWhsppos(value uint16) RegisterL2whpcrValue {
	return (v &^ RegisterL2whpcrFieldWhspposMask) | ((RegisterL2whpcrValue(value) << RegisterL2whpcrFieldWhspposShift) & RegisterL2whpcrFieldWhspposMask)
}

// RegisterL2wvpcrType Layerx Window Vertical Position Configuration Register
type RegisterL2wvpcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2wvpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2wvpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2wvpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2wvpcrFieldWvstposShift = 0
	RegisterL2wvpcrFieldWvstposMask  = 0x7ff
)

// GetWvstpos Window Vertical Start Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2wvpcrType) GetWvstpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2wvpcrFieldWvstposMask) >> RegisterL2wvpcrFieldWvstposShift)
}

const (
	RegisterL2wvpcrFieldWvspposShift = 16
	RegisterL2wvpcrFieldWvspposMask  = 0x7ff0000
)

// GetWvsppos Window Vertical Stop Position
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2wvpcrType) GetWvsppos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2wvpcrFieldWvspposMask) >> RegisterL2wvpcrFieldWvspposShift)
}

// RegisterL2wvpcrValue is a whole value of the L2WVPCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2wvpcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2wvpcrType) LoadValue() RegisterL2wvpcrValue {
	return RegisterL2wvpcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2wvpcrType) StoreValue(v RegisterL2wvpcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetWvstpos returns the WVSTPOS field of v.
func (v RegisterL2wvpcrValue) GetWvstpos() uint16 {
	return uint16((v & RegisterL2wvpcrFieldWvstposMask) >> RegisterL2wvpcrFieldWvstposShift)
}

// WithWvstpos returns v with the WVSTPOS field set to value.
func (v RegisterL2wvpcrValue) WithWvstpos(value uint16) RegisterL2wvpcrValue {
	return (v &^ RegisterL2wvpcrFieldWvstposMask) | ((RegisterL2wvpcrValue(value) << RegisterL2wvpcrFieldWvstposShift) & RegisterL2wvpcrFieldWvstposMask)
}

// GetWvsppos returns the WVSPPOS field of v.
func (v RegisterL2wvpcrValue) GetWvsppos() uint16 {
	return uint16((v & RegisterL2wvpcrFieldWvspposMask) >> RegisterL2wvpcrFieldWvspposShift)
}

// WithWvsppos returns v with the WVSPPOS field set to value.
func (v RegisterL2wvpcrValue) WithWvsppos(value uint16) RegisterL2wvpcrValue {
	return (v &^ RegisterL2wvpcrFieldWvspposMask) | ((RegisterL2wvpcrValue(value) << RegisterL2wvpcrFieldWvspposShift) & RegisterL2wvpcrFieldWvspposMask)
}

// RegisterL2ckcrType Layerx Color Keying Configuration Register
type RegisterL2ckcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2ckcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2ckcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2ckcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2ckcrFieldCkblueShift = 0
	RegisterL2ckcrFieldCkblueMask  = 0xff
)

// GetCkblue Color Key Blue value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2ckcrType) GetCkblue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2ckcrFieldCkblueMask) >> RegisterL2ckcrFieldCkblueShift)
}

const (
	RegisterL2ckcrFieldCkgreenShift = 8
	RegisterL2ckcrFieldCkgreenMask  = 0xff00
)

// GetCkgreen Color Key Green value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2ckcrType) GetCkgreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2ckcrFieldCkgreenMask) >> RegisterL2ckcrFieldCkgreenShift)
}

const (
	RegisterL2ckcrFieldCkredShift = 16
	RegisterL2ckcrFieldCkredMask  = 0xff0000
)

// GetCkred Color Key Red value
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2ckcrType) GetCkred() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2ckcrFieldCkredMask) >> RegisterL2ckcrFieldCkredShift)
}

// RegisterL2ckcrValue is a whole value of the L2CKCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2ckcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2ckcrType) LoadValue() RegisterL2ckcrValue {
	return RegisterL2ckcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2ckcrType) StoreValue(v RegisterL2ckcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCkblue returns the CKBLUE field of v.
func (v RegisterL2ckcrValue) GetCkblue() uint8 {
	return uint8((v & RegisterL2ckcrFieldCkblueMask) >> RegisterL2ckcrFieldCkblueShift)
}

// WithCkblue returns v with the CKBLUE field set to value.
func (v RegisterL2ckcrValue) WithCkblue(value uint8) RegisterL2ckcrValue {
	return (v &^ RegisterL2ckcrFieldCkblueMask) | ((RegisterL2ckcrValue(value) << RegisterL2ckcrFieldCkblueShift) & RegisterL2ckcrFieldCkblueMask)
}

// GetCkgreen returns the CKGREEN field of v.
func (v RegisterL2ckcrValue) GetCkgreen() uint8 {
	return uint8((v & RegisterL2ckcrFieldCkgreenMask) >> RegisterL2ckcrFieldCkgreenShift)
}

// WithCkgreen returns v with the CKGREEN field set to value.
func (v RegisterL2ckcrValue) WithCkgreen(value uint8) RegisterL2ckcrValue {
	return (v &^ RegisterL2ckcrFieldCkgreenMask) | ((RegisterL2ckcrValue(value) << RegisterL2ckcrFieldCkgreenShift) & RegisterL2ckcrFieldCkgreenMask)
}

// GetCkred returns the CKRED field of v.
func (v RegisterL2ckcrValue) GetCkred() uint8 {
	return uint8((v & RegisterL2ckcrFieldCkredMask) >> RegisterL2ckcrFieldCkredShift)
}

// WithCkred returns v with the CKRED field set to value.
func (v RegisterL2ckcrValue) WithCkred(value uint8) RegisterL2ckcrValue {
	return (v &^ RegisterL2ckcrFieldCkredMask) | ((RegisterL2ckcrValue(value) << RegisterL2ckcrFieldCkredShift) & RegisterL2ckcrFieldCkredMask)
}

// RegisterL2pfcrType Layerx Pixel Format Configuration Register
type RegisterL2pfcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2pfcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2pfcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2pfcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2pfcrFieldPfShift = 0
	RegisterL2pfcrFieldPfMask  = 0x7
)

// GetPf Pixel Format
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2pfcrType) GetPf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2pfcrFieldPfMask) >> RegisterL2pfcrFieldPfShift)
}

// RegisterL2pfcrValue is a whole value of the L2PFCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2pfcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2pfcrType) LoadValue() RegisterL2pfcrValue {
	return RegisterL2pfcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2pfcrType) StoreValue(v RegisterL2pfcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetPf returns the PF field of v.
func (v RegisterL2pfcrValue) GetPf() uint8 {
	return uint8((v & RegisterL2pfcrFieldPfMask) >> RegisterL2pfcrFieldPfShift)
}

// WithPf returns v with the PF field set to value.
func (v RegisterL2pfcrValue) WithPf(value uint8) RegisterL2pfcrValue {
	return (v &^ RegisterL2pfcrFieldPfMask) | ((RegisterL2pfcrValue(value) << RegisterL2pfcrFieldPfShift) & RegisterL2pfcrFieldPfMask)
}

// RegisterL2cacrType Layerx Constant Alpha Configuration Register
type RegisterL2cacrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2cacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2cacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2cacrFieldConstaShift = 0
	RegisterL2cacrFieldConstaMask  = 0xff
)

// GetConsta Constant Alpha
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cacrType) GetConsta() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2cacrFieldConstaMask) >> RegisterL2cacrFieldConstaShift)
}

// RegisterL2cacrValue is a whole value of the L2CACR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2cacrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cacrType) LoadValue() RegisterL2cacrValue {
	return RegisterL2cacrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2cacrType) StoreValue(v RegisterL2cacrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetConsta returns the CONSTA field of v.
func (v RegisterL2cacrValue) GetConsta() uint8 {
	return uint8((v & RegisterL2cacrFieldConstaMask) >> RegisterL2cacrFieldConstaShift)
}

// WithConsta returns v with the CONSTA field set to value.
func (v RegisterL2cacrValue) WithConsta(value uint8) RegisterL2cacrValue {
	return (v &^ RegisterL2cacrFieldConstaMask) | ((RegisterL2cacrValue(value) << RegisterL2cacrFieldConstaShift) & RegisterL2cacrFieldConstaMask)
}

// RegisterL2dccrType Layerx Default Color Configuration Register
type RegisterL2dccrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2dccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2dccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2dccrFieldDcblueShift = 0
	RegisterL2dccrFieldDcblueMask  = 0xff
)

// GetDcblue Default Color Blue
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) GetDcblue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2dccrFieldDcblueMask) >> RegisterL2dccrFieldDcblueShift)
}

const (
	RegisterL2dccrFieldDcgreenShift = 8
	RegisterL2dccrFieldDcgreenMask  = 0xff00
)

// GetDcgreen Default Color Green
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) GetDcgreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2dccrFieldDcgreenMask) >> RegisterL2dccrFieldDcgreenShift)
}

const (
	RegisterL2dccrFieldDcredShift = 16
	RegisterL2dccrFieldDcredMask  = 0xff0000
)

// GetDcred Default Color Red
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) GetDcred() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2dccrFieldDcredMask) >> RegisterL2dccrFieldDcredShift)
}

const (
	RegisterL2dccrFieldDcalphaShift = 24
	RegisterL2dccrFieldDcalphaMask  = 0xff000000
)

// GetDcalpha Default Color Alpha
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) GetDcalpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2dccrFieldDcalphaMask) >> RegisterL2dccrFieldDcalphaShift)
}

// RegisterL2dccrValue is a whole value of the L2DCCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2dccrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2dccrType) LoadValue() RegisterL2dccrValue {
	return RegisterL2dccrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2dccrType) StoreValue(v RegisterL2dccrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetDcblue returns the DCBLUE field of v.
func (v RegisterL2dccrValue) GetDcblue() uint8 {
	return uint8((v & RegisterL2dccrFieldDcblueMask) >> RegisterL2dccrFieldDcblueShift)
}

// WithDcblue returns v with the DCBLUE field set to value.
func (v RegisterL2dccrValue) WithDcblue(value uint8) RegisterL2dccrValue {
	return (v &^ RegisterL2dccrFieldDcblueMask) | ((RegisterL2dccrValue(value) << RegisterL2dccrFieldDcblueShift) & RegisterL2dccrFieldDcblueMask)
}

// GetDcgreen returns the DCGREEN field of v.
func (v RegisterL2dccrValue) GetDcgreen() uint8 {
	return uint8((v & RegisterL2dccrFieldDcgreenMask) >> RegisterL2dccrFieldDcgreenShift)
}

// WithDcgreen returns v with the DCGREEN field set to value.
func (v RegisterL2dccrValue) WithDcgreen(value uint8) RegisterL2dccrValue {
	return (v &^ RegisterL2dccrFieldDcgreenMask) | ((RegisterL2dccrValue(value) << RegisterL2dccrFieldDcgreenShift) & RegisterL2dccrFieldDcgreenMask)
}

// GetDcred returns the DCRED field of v.
func (v RegisterL2dccrValue) GetDcred() uint8 {
	return uint8((v & RegisterL2dccrFieldDcredMask) >> RegisterL2dccrFieldDcredShift)
}

// WithDcred returns v with the DCRED field set to value.
func (v RegisterL2dccrValue) WithDcred(value uint8) RegisterL2dccrValue {
	return (v &^ RegisterL2dccrFieldDcredMask) | ((RegisterL2dccrValue(value) << RegisterL2dccrFieldDcredShift) & RegisterL2dccrFieldDcredMask)
}

// GetDcalpha returns the DCALPHA field of v.
func (v RegisterL2dccrValue) GetDcalpha() uint8 {
	return uint8((v & RegisterL2dccrFieldDcalphaMask) >> RegisterL2dccrFieldDcalphaShift)
}

// WithDcalpha returns v with the DCALPHA field set to value.
func (v RegisterL2dccrValue) WithDcalpha(value uint8) RegisterL2dccrValue {
	return (v &^ RegisterL2dccrFieldDcalphaMask) | ((RegisterL2dccrValue(value) << RegisterL2dccrFieldDcalphaShift) & RegisterL2dccrFieldDcalphaMask)
}

// RegisterL2bfcrType Layerx Blending Factors Configuration Register
type RegisterL2bfcrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2bfcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2bfcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2bfcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2bfcrFieldBf2Shift = 0
	RegisterL2bfcrFieldBf2Mask  = 0x7
)

// GetBf2 Blending Factor 2
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2bfcrType) GetBf2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2bfcrFieldBf2Mask) >> RegisterL2bfcrFieldBf2Shift)
}

const (
	RegisterL2bfcrFieldBf1Shift = 8
	RegisterL2bfcrFieldBf1Mask  = 0x700
)

// GetBf1 Blending Factor 1
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2bfcrType) GetBf1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2bfcrFieldBf1Mask) >> RegisterL2bfcrFieldBf1Shift)
}

// RegisterL2bfcrValue is a whole value of the L2BFCR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2bfcrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2bfcrType) LoadValue() RegisterL2bfcrValue {
	return RegisterL2bfcrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2bfcrType) StoreValue(v RegisterL2bfcrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetBf2 returns the BF2 field of v.
func (v RegisterL2bfcrValue) GetBf2() uint8 {
	return uint8((v & RegisterL2bfcrFieldBf2Mask) >> RegisterL2bfcrFieldBf2Shift)
}

// WithBf2 returns v with the BF2 field set to value.
func (v RegisterL2bfcrValue) WithBf2(value uint8) RegisterL2bfcrValue {
	return (v &^ RegisterL2bfcrFieldBf2Mask) | ((RegisterL2bfcrValue(value) << RegisterL2bfcrFieldBf2Shift) & RegisterL2bfcrFieldBf2Mask)
}

// GetBf1 returns the BF1 field of v.
func (v RegisterL2bfcrValue) GetBf1() uint8 {
	return uint8((v & RegisterL2bfcrFieldBf1Mask) >> RegisterL2bfcrFieldBf1Shift)
}

// WithBf1 returns v with the BF1 field set to value.
func (v RegisterL2bfcrValue) WithBf1(value uint8) RegisterL2bfcrValue {
	return (v &^ RegisterL2bfcrFieldBf1Mask) | ((RegisterL2bfcrValue(value) << RegisterL2bfcrFieldBf1Shift) & RegisterL2bfcrFieldBf1Mask)
}

// RegisterL2cfbarType Layerx Color Frame Buffer Address Register
type RegisterL2cfbarType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2cfbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2cfbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2cfbarFieldCfbaddShift = 0
	RegisterL2cfbarFieldCfbaddMask  = 0xffffffff
)

// GetCfbadd Color Frame Buffer Start Address
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfbarType) GetCfbadd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterL2cfbarFieldCfbaddMask) >> RegisterL2cfbarFieldCfbaddShift)
}

// RegisterL2cfbarValue is a whole value of the L2CFBAR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2cfbarValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfbarType) LoadValue() RegisterL2cfbarValue {
	return RegisterL2cfbarValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2cfbarType) StoreValue(v RegisterL2cfbarValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfbadd returns the CFBADD field of v.
func (v RegisterL2cfbarValue) GetCfbadd() uint32 {
	return uint32((v & RegisterL2cfbarFieldCfbaddMask) >> RegisterL2cfbarFieldCfbaddShift)
}

// WithCfbadd returns v with the CFBADD field set to value.
func (v RegisterL2cfbarValue) WithCfbadd(value uint32) RegisterL2cfbarValue {
	return (v &^ RegisterL2cfbarFieldCfbaddMask) | ((RegisterL2cfbarValue(value) << RegisterL2cfbarFieldCfbaddShift) & RegisterL2cfbarFieldCfbaddMask)
}

// RegisterL2cfblrType Layerx Color Frame Buffer Length Register
type RegisterL2cfblrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2cfblrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2cfblrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2cfblrFieldCfbllShift = 0
	RegisterL2cfblrFieldCfbllMask  = 0x1fff
)

// GetCfbll Color Frame Buffer Line Length
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblrType) GetCfbll() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2cfblrFieldCfbllMask) >> RegisterL2cfblrFieldCfbllShift)
}

const (
	RegisterL2cfblrFieldCfbpShift = 16
	RegisterL2cfblrFieldCfbpMask  = 0x1fff0000
)

// GetCfbp Color Frame Buffer Pitch in bytes
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblrType) GetCfbp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2cfblrFieldCfbpMask) >> RegisterL2cfblrFieldCfbpShift)
}

// RegisterL2cfblrValue is a whole value of the L2CFBLR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2cfblrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblrType) LoadValue() RegisterL2cfblrValue {
	return RegisterL2cfblrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2cfblrType) StoreValue(v RegisterL2cfblrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfbll returns the CFBLL field of v.
func (v RegisterL2cfblrValue) GetCfbll() uint16 {
	return uint16((v & RegisterL2cfblrFieldCfbllMask) >> RegisterL2cfblrFieldCfbllShift)
}

// WithCfbll returns v with the CFBLL field set to value.
func (v RegisterL2cfblrValue) WithCfbll(value uint16) RegisterL2cfblrValue {
	return (v &^ RegisterL2cfblrFieldCfbllMask) | ((RegisterL2cfblrValue(value) << RegisterL2cfblrFieldCfbllShift) & RegisterL2cfblrFieldCfbllMask)
}

// GetCfbp returns the CFBP field of v.
func (v RegisterL2cfblrValue) GetCfbp() uint16 {
	return uint16((v & RegisterL2cfblrFieldCfbpMask) >> RegisterL2cfblrFieldCfbpShift)
}

// WithCfbp returns v with the CFBP field set to value.
func (v RegisterL2cfblrValue) WithCfbp(value uint16) RegisterL2cfblrValue {
	return (v &^ RegisterL2cfblrFieldCfbpMask) | ((RegisterL2cfblrValue(value) << RegisterL2cfblrFieldCfbpShift) & RegisterL2cfblrFieldCfbpMask)
}

// RegisterL2cfblnrType Layerx ColorFrame Buffer Line Number Register
type RegisterL2cfblnrType uint32

// Load reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblnrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2cfblnrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2cfblnrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2cfblnrFieldCfblnbrShift = 0
	RegisterL2cfblnrFieldCfblnbrMask  = 0x7ff
)

// GetCfblnbr Frame Buffer Line Number
//
// The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblnrType) GetCfblnbr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterL2cfblnrFieldCfblnbrMask) >> RegisterL2cfblnrFieldCfblnbrShift)
}

// RegisterL2cfblnrValue is a whole value of the L2CFBLNR register, built with the With
// methods and written with StoreValue. The register has no per-field
// setters, because they would rebuild the value from a read:
// the register is shadowed: a read returns the active value, not a value written since the last reload.
type RegisterL2cfblnrValue uint32

// LoadValue reads the register. The register is shadowed: a read returns the active value, not a value written since the last reload.
func (r *RegisterL2cfblnrType) LoadValue() RegisterL2cfblnrValue {
	return RegisterL2cfblnrValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store.
func (r *RegisterL2cfblnrType) StoreValue(v RegisterL2cfblnrValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
}

// GetCfblnbr returns the CFBLNBR field of v.
func (v RegisterL2cfblnrValue) GetCfblnbr() uint16 {
	return uint16((v & RegisterL2cfblnrFieldCfblnbrMask) >> RegisterL2cfblnrFieldCfblnbrShift)
}

// WithCfblnbr returns v with the CFBLNBR field set to value.
func (v RegisterL2cfblnrValue) WithCfblnbr(value uint16) RegisterL2cfblnrValue {
	return (v &^ RegisterL2cfblnrFieldCfblnbrMask) | ((RegisterL2cfblnrValue(value) << RegisterL2cfblnrFieldCfblnbrShift) & RegisterL2cfblnrFieldCfblnbrMask)
}

// RegisterL2clutwrType Layerx CLUT Write Register
type RegisterL2clutwrType uint32

func (r *RegisterL2clutwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterL2clutwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterL2clutwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterL2clutwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterL2clutwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterL2clutwrFieldBlueShift = 0
	RegisterL2clutwrFieldBlueMask  = 0xff
)

// GetBlue Blue value
func (r *RegisterL2clutwrType) GetBlue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2clutwrFieldBlueMask) >> RegisterL2clutwrFieldBlueShift)
}

// SetBlue Blue value
func (r *RegisterL2clutwrType) SetBlue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL2clutwrFieldBlueMask)|(uint32(value)<<RegisterL2clutwrFieldBlueShift))
}

const (
	RegisterL2clutwrFieldGreenShift = 8
	RegisterL2clutwrFieldGreenMask  = 0xff00
)

// GetGreen Green value
func (r *RegisterL2clutwrType) GetGreen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2clutwrFieldGreenMask) >> RegisterL2clutwrFieldGreenShift)
}

// SetGreen Green value
func (r *RegisterL2clutwrType) SetGreen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL2clutwrFieldGreenMask)|(uint32(value)<<RegisterL2clutwrFieldGreenShift))
}

const (
	RegisterL2clutwrFieldRedShift = 16
	RegisterL2clutwrFieldRedMask  = 0xff0000
)

// GetRed Red value
func (r *RegisterL2clutwrType) GetRed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2clutwrFieldRedMask) >> RegisterL2clutwrFieldRedShift)
}

// SetRed Red value
func (r *RegisterL2clutwrType) SetRed(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL2clutwrFieldRedMask)|(uint32(value)<<RegisterL2clutwrFieldRedShift))
}

const (
	RegisterL2clutwrFieldClutaddShift = 24
	RegisterL2clutwrFieldClutaddMask  = 0xff000000
)

// GetClutadd CLUT Address
func (r *RegisterL2clutwrType) GetClutadd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterL2clutwrFieldClutaddMask) >> RegisterL2clutwrFieldClutaddShift)
}

// SetClutadd CLUT Address
func (r *RegisterL2clutwrType) SetClutadd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterL2clutwrFieldClutaddMask)|(uint32(value)<<RegisterL2clutwrFieldClutaddShift))
}
