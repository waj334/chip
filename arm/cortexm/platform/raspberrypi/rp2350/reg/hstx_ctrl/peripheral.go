//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package hstx_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	HstxCtrl = (*_hstxCtrl)(unsafe.Pointer(uintptr(0x400c0000)))
)

type _hstxCtrl struct {
	Csr         RegisterCsrType
	Bit0        RegisterBit0Type
	Bit1        RegisterBit1Type
	Bit2        RegisterBit2Type
	Bit3        RegisterBit3Type
	Bit4        RegisterBit4Type
	Bit5        RegisterBit5Type
	Bit6        RegisterBit6Type
	Bit7        RegisterBit7Type
	Expandshift RegisterExpandshiftType
	Expandtmds  RegisterExpandtmdsType
}

type RegisterCsrType uint32

func (r *RegisterCsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsrFieldEnShift = 0
	RegisterCsrFieldEnMask  = 0x1
)

// GetEn When EN is 1, the HSTX will shift out data as it appears in the FIFO. As long as there is data, the HSTX shift register will shift once per clock cycle, and the frequency of popping from the FIFO is determined by the ratio of SHIFT and SHIFT_THRESH. When EN is 0, the FIFO is not popped. The shift counter and clock generator are also reset to their initial state for as long as EN is low. Note the initial phase of the clock generator can be configured by the CLKPHASE field. Once the HSTX is enabled again, and data is pushed to the FIFO, the generated clock's first rising edge will be one half-period after the first data is launched.
func (r *RegisterCsrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldEnMask) != 0
}

// SetEn When EN is 1, the HSTX will shift out data as it appears in the FIFO. As long as there is data, the HSTX shift register will shift once per clock cycle, and the frequency of popping from the FIFO is determined by the ratio of SHIFT and SHIFT_THRESH. When EN is 0, the FIFO is not popped. The shift counter and clock generator are also reset to their initial state for as long as EN is low. Note the initial phase of the clock generator can be configured by the CLKPHASE field. Once the HSTX is enabled again, and data is pushed to the FIFO, the generated clock's first rising edge will be one half-period after the first data is launched.
func (r *RegisterCsrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldEnMask)
	}
}

const (
	RegisterCsrFieldExpandenShift = 1
	RegisterCsrFieldExpandenMask  = 0x2
)

// GetExpanden Enable the command expander. When 0, raw FIFO data is passed directly to the output shift register. When 1, the command expander can perform simple operations such as run length decoding on data between the FIFO and the shift register. Do not change CXPD_EN whilst EN is set. It's safe to set CXPD_EN simultaneously with setting EN.
func (r *RegisterCsrType) GetExpanden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldExpandenMask) != 0
}

// SetExpanden Enable the command expander. When 0, raw FIFO data is passed directly to the output shift register. When 1, the command expander can perform simple operations such as run length decoding on data between the FIFO and the shift register. Do not change CXPD_EN whilst EN is set. It's safe to set CXPD_EN simultaneously with setting EN.
func (r *RegisterCsrType) SetExpanden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsrFieldExpandenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldExpandenMask)
	}
}

const (
	RegisterCsrFieldCoupledmodeShift = 4
	RegisterCsrFieldCoupledmodeMask  = 0x10
)

// GetCoupledmode Enable the PIO-to-HSTX 1:1 connection. The HSTX must be clocked *directly* from the system clock (not just from some other clock source of the same frequency) for this synchronous interface to function correctly. When COUPLED_MODE is set, BITx_SEL_P and SEL_N indices 24 through 31 will select bits from the 8-bit PIO-to-HSTX path, rather than shifter bits. Indices of 0 through 23 will still index the shift register as normal. The PIO outputs connected to the PIO-to-HSTX bus are those same outputs that would appear on the HSTX-capable pins if those pins' FUNCSELs were set to PIO instead of HSTX. For example, if HSTX is on GPIOs 12 through 19, then PIO outputs 12 through 19 are connected to the HSTX when coupled mode is engaged.
func (r *RegisterCsrType) GetCoupledmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldCoupledmodeMask) != 0
}

// SetCoupledmode Enable the PIO-to-HSTX 1:1 connection. The HSTX must be clocked *directly* from the system clock (not just from some other clock source of the same frequency) for this synchronous interface to function correctly. When COUPLED_MODE is set, BITx_SEL_P and SEL_N indices 24 through 31 will select bits from the 8-bit PIO-to-HSTX path, rather than shifter bits. Indices of 0 through 23 will still index the shift register as normal. The PIO outputs connected to the PIO-to-HSTX bus are those same outputs that would appear on the HSTX-capable pins if those pins' FUNCSELs were set to PIO instead of HSTX. For example, if HSTX is on GPIOs 12 through 19, then PIO outputs 12 through 19 are connected to the HSTX when coupled mode is engaged.
func (r *RegisterCsrType) SetCoupledmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsrFieldCoupledmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldCoupledmodeMask)
	}
}

const (
	RegisterCsrFieldCoupledselShift = 5
	RegisterCsrFieldCoupledselMask  = 0x60
)

// GetCoupledsel Select which PIO to use for coupled mode operation.
func (r *RegisterCsrType) GetCoupledsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldCoupledselMask) >> RegisterCsrFieldCoupledselShift)
}

// SetCoupledsel Select which PIO to use for coupled mode operation.
func (r *RegisterCsrType) SetCoupledsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldCoupledselMask)|(uint32(value)<<RegisterCsrFieldCoupledselShift))
}

const (
	RegisterCsrFieldShiftShift = 8
	RegisterCsrFieldShiftMask  = 0x1f00
)

// GetShift How many bits to right-rotate the shift register by each cycle. The use of a rotate rather than a shift allows left shifts to be emulated, by subtracting the left-shift amount from 32. It also allows data to be repeated, when the product of SHIFT and N_SHIFTS is greater than 32.
func (r *RegisterCsrType) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldShiftMask) >> RegisterCsrFieldShiftShift)
}

// SetShift How many bits to right-rotate the shift register by each cycle. The use of a rotate rather than a shift allows left shifts to be emulated, by subtracting the left-shift amount from 32. It also allows data to be repeated, when the product of SHIFT and N_SHIFTS is greater than 32.
func (r *RegisterCsrType) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldShiftMask)|(uint32(value)<<RegisterCsrFieldShiftShift))
}

const (
	RegisterCsrFieldNshiftsShift = 16
	RegisterCsrFieldNshiftsMask  = 0x1f0000
)

// GetNshifts Number of times to shift the shift register before refilling it from the FIFO. (A count of how many times it has been shifted, *not* the total shift distance.) A register value of 0 means shift 32 times.
func (r *RegisterCsrType) GetNshifts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldNshiftsMask) >> RegisterCsrFieldNshiftsShift)
}

// SetNshifts Number of times to shift the shift register before refilling it from the FIFO. (A count of how many times it has been shifted, *not* the total shift distance.) A register value of 0 means shift 32 times.
func (r *RegisterCsrType) SetNshifts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldNshiftsMask)|(uint32(value)<<RegisterCsrFieldNshiftsShift))
}

const (
	RegisterCsrFieldClkphaseShift = 24
	RegisterCsrFieldClkphaseMask  = 0xf000000
)

// GetClkphase Set the initial phase of the generated clock. A CLKPHASE of 0 means the clock is initially low, and the first rising edge occurs after one half period of the generated clock (i.e. CLKDIV/2 cycles of clk_hstx). Incrementing CLKPHASE by 1 will advance the initial clock phase by one half clk_hstx period. For example, if CLKDIV=2 and CLKPHASE=1: * The clock will be initially low * The first rising edge will be 0.5 clk_hstx cycles after asserting first data * The first falling edge will be 1.5 clk_hstx cycles after asserting first data This configuration would be suitable for serialising at a bit rate of clk_hstx with a centre-aligned DDR clock. When the HSTX is halted by clearing CSR_EN, the clock generator will return to its initial phase as configured by the CLKPHASE field. Note CLKPHASE must be strictly less than double the value of CLKDIV (one full period), else its operation is undefined.
func (r *RegisterCsrType) GetClkphase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldClkphaseMask) >> RegisterCsrFieldClkphaseShift)
}

// SetClkphase Set the initial phase of the generated clock. A CLKPHASE of 0 means the clock is initially low, and the first rising edge occurs after one half period of the generated clock (i.e. CLKDIV/2 cycles of clk_hstx). Incrementing CLKPHASE by 1 will advance the initial clock phase by one half clk_hstx period. For example, if CLKDIV=2 and CLKPHASE=1: * The clock will be initially low * The first rising edge will be 0.5 clk_hstx cycles after asserting first data * The first falling edge will be 1.5 clk_hstx cycles after asserting first data This configuration would be suitable for serialising at a bit rate of clk_hstx with a centre-aligned DDR clock. When the HSTX is halted by clearing CSR_EN, the clock generator will return to its initial phase as configured by the CLKPHASE field. Note CLKPHASE must be strictly less than double the value of CLKDIV (one full period), else its operation is undefined.
func (r *RegisterCsrType) SetClkphase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldClkphaseMask)|(uint32(value)<<RegisterCsrFieldClkphaseShift))
}

const (
	RegisterCsrFieldClkdivShift = 28
	RegisterCsrFieldClkdivMask  = 0xf0000000
)

// GetClkdiv Clock period of the generated clock, measured in HSTX clock cycles. Can be odd or even. The generated clock advances only on cycles where the shift register shifts. For example, a clkdiv of 5 would generate a complete output clock period for every 5 HSTX clocks (or every 10 half-clocks). A CLKDIV value of 0 is mapped to a period of 16 HSTX clock cycles.
func (r *RegisterCsrType) GetClkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsrFieldClkdivMask) >> RegisterCsrFieldClkdivShift)
}

// SetClkdiv Clock period of the generated clock, measured in HSTX clock cycles. Can be odd or even. The generated clock advances only on cycles where the shift register shifts. For example, a clkdiv of 5 would generate a complete output clock period for every 5 HSTX clocks (or every 10 half-clocks). A CLKDIV value of 0 is mapped to a period of 16 HSTX clock cycles.
func (r *RegisterCsrType) SetClkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsrFieldClkdivMask)|(uint32(value)<<RegisterCsrFieldClkdivShift))
}

// RegisterBit0Type Data control register for output bit 0
type RegisterBit0Type uint32

func (r *RegisterBit0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit0FieldSelpShift = 0
	RegisterBit0FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit0Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit0FieldSelpMask) >> RegisterBit0FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit0Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit0FieldSelpMask)|(uint32(value)<<RegisterBit0FieldSelpShift))
}

const (
	RegisterBit0FieldSelnShift = 8
	RegisterBit0FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit0Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit0FieldSelnMask) >> RegisterBit0FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit0Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit0FieldSelnMask)|(uint32(value)<<RegisterBit0FieldSelnShift))
}

const (
	RegisterBit0FieldInvShift = 16
	RegisterBit0FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit0Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit0FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit0Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit0FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit0FieldInvMask)
	}
}

const (
	RegisterBit0FieldClkShift = 17
	RegisterBit0FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit0Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit0FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit0Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit0FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit0FieldClkMask)
	}
}

// RegisterBit1Type Data control register for output bit 1
type RegisterBit1Type uint32

func (r *RegisterBit1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit1FieldSelpShift = 0
	RegisterBit1FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit1Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit1FieldSelpMask) >> RegisterBit1FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit1Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit1FieldSelpMask)|(uint32(value)<<RegisterBit1FieldSelpShift))
}

const (
	RegisterBit1FieldSelnShift = 8
	RegisterBit1FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit1Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit1FieldSelnMask) >> RegisterBit1FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit1Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit1FieldSelnMask)|(uint32(value)<<RegisterBit1FieldSelnShift))
}

const (
	RegisterBit1FieldInvShift = 16
	RegisterBit1FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit1Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit1FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit1Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit1FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit1FieldInvMask)
	}
}

const (
	RegisterBit1FieldClkShift = 17
	RegisterBit1FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit1Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit1FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit1Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit1FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit1FieldClkMask)
	}
}

// RegisterBit2Type Data control register for output bit 2
type RegisterBit2Type uint32

func (r *RegisterBit2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit2FieldSelpShift = 0
	RegisterBit2FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit2Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit2FieldSelpMask) >> RegisterBit2FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit2Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit2FieldSelpMask)|(uint32(value)<<RegisterBit2FieldSelpShift))
}

const (
	RegisterBit2FieldSelnShift = 8
	RegisterBit2FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit2Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit2FieldSelnMask) >> RegisterBit2FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit2Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit2FieldSelnMask)|(uint32(value)<<RegisterBit2FieldSelnShift))
}

const (
	RegisterBit2FieldInvShift = 16
	RegisterBit2FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit2Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit2FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit2Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit2FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit2FieldInvMask)
	}
}

const (
	RegisterBit2FieldClkShift = 17
	RegisterBit2FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit2Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit2FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit2Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit2FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit2FieldClkMask)
	}
}

// RegisterBit3Type Data control register for output bit 3
type RegisterBit3Type uint32

func (r *RegisterBit3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit3FieldSelpShift = 0
	RegisterBit3FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit3Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit3FieldSelpMask) >> RegisterBit3FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit3Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit3FieldSelpMask)|(uint32(value)<<RegisterBit3FieldSelpShift))
}

const (
	RegisterBit3FieldSelnShift = 8
	RegisterBit3FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit3Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit3FieldSelnMask) >> RegisterBit3FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit3Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit3FieldSelnMask)|(uint32(value)<<RegisterBit3FieldSelnShift))
}

const (
	RegisterBit3FieldInvShift = 16
	RegisterBit3FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit3Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit3FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit3Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit3FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit3FieldInvMask)
	}
}

const (
	RegisterBit3FieldClkShift = 17
	RegisterBit3FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit3Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit3FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit3Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit3FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit3FieldClkMask)
	}
}

// RegisterBit4Type Data control register for output bit 4
type RegisterBit4Type uint32

func (r *RegisterBit4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit4FieldSelpShift = 0
	RegisterBit4FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit4Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit4FieldSelpMask) >> RegisterBit4FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit4Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit4FieldSelpMask)|(uint32(value)<<RegisterBit4FieldSelpShift))
}

const (
	RegisterBit4FieldSelnShift = 8
	RegisterBit4FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit4Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit4FieldSelnMask) >> RegisterBit4FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit4Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit4FieldSelnMask)|(uint32(value)<<RegisterBit4FieldSelnShift))
}

const (
	RegisterBit4FieldInvShift = 16
	RegisterBit4FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit4Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit4FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit4Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit4FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit4FieldInvMask)
	}
}

const (
	RegisterBit4FieldClkShift = 17
	RegisterBit4FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit4Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit4FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit4Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit4FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit4FieldClkMask)
	}
}

// RegisterBit5Type Data control register for output bit 5
type RegisterBit5Type uint32

func (r *RegisterBit5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit5FieldSelpShift = 0
	RegisterBit5FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit5Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit5FieldSelpMask) >> RegisterBit5FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit5Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit5FieldSelpMask)|(uint32(value)<<RegisterBit5FieldSelpShift))
}

const (
	RegisterBit5FieldSelnShift = 8
	RegisterBit5FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit5Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit5FieldSelnMask) >> RegisterBit5FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit5Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit5FieldSelnMask)|(uint32(value)<<RegisterBit5FieldSelnShift))
}

const (
	RegisterBit5FieldInvShift = 16
	RegisterBit5FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit5Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit5FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit5Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit5FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit5FieldInvMask)
	}
}

const (
	RegisterBit5FieldClkShift = 17
	RegisterBit5FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit5Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit5FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit5Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit5FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit5FieldClkMask)
	}
}

// RegisterBit6Type Data control register for output bit 6
type RegisterBit6Type uint32

func (r *RegisterBit6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit6FieldSelpShift = 0
	RegisterBit6FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit6Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit6FieldSelpMask) >> RegisterBit6FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit6Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit6FieldSelpMask)|(uint32(value)<<RegisterBit6FieldSelpShift))
}

const (
	RegisterBit6FieldSelnShift = 8
	RegisterBit6FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit6Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit6FieldSelnMask) >> RegisterBit6FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit6Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit6FieldSelnMask)|(uint32(value)<<RegisterBit6FieldSelnShift))
}

const (
	RegisterBit6FieldInvShift = 16
	RegisterBit6FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit6Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit6FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit6Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit6FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit6FieldInvMask)
	}
}

const (
	RegisterBit6FieldClkShift = 17
	RegisterBit6FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit6Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit6FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit6Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit6FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit6FieldClkMask)
	}
}

// RegisterBit7Type Data control register for output bit 7
type RegisterBit7Type uint32

func (r *RegisterBit7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBit7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBit7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBit7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBit7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBit7FieldSelpShift = 0
	RegisterBit7FieldSelpMask  = 0x1f
)

// GetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit7Type) GetSelp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit7FieldSelpMask) >> RegisterBit7FieldSelpShift)
}

// SetSelp Shift register data bit select for the first half of the HSTX clock cycle
func (r *RegisterBit7Type) SetSelp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit7FieldSelpMask)|(uint32(value)<<RegisterBit7FieldSelpShift))
}

const (
	RegisterBit7FieldSelnShift = 8
	RegisterBit7FieldSelnMask  = 0x1f00
)

// GetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit7Type) GetSeln() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBit7FieldSelnMask) >> RegisterBit7FieldSelnShift)
}

// SetSeln Shift register data bit select for the second half of the HSTX clock cycle
func (r *RegisterBit7Type) SetSeln(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBit7FieldSelnMask)|(uint32(value)<<RegisterBit7FieldSelnShift))
}

const (
	RegisterBit7FieldInvShift = 16
	RegisterBit7FieldInvMask  = 0x10000
)

// GetInv Invert this data output (logical NOT)
func (r *RegisterBit7Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit7FieldInvMask) != 0
}

// SetInv Invert this data output (logical NOT)
func (r *RegisterBit7Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit7FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit7FieldInvMask)
	}
}

const (
	RegisterBit7FieldClkShift = 17
	RegisterBit7FieldClkMask  = 0x20000
)

// GetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit7Type) GetClk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBit7FieldClkMask) != 0
}

// SetClk Connect this output to the generated clock, rather than the data shift register. SEL_P and SEL_N are ignored if this bit is set, but INV can still be set to generate an antiphase clock.
func (r *RegisterBit7Type) SetClk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBit7FieldClkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBit7FieldClkMask)
	}
}

// RegisterExpandshiftType Configure the optional shifter inside the command expander
type RegisterExpandshiftType uint32

func (r *RegisterExpandshiftType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExpandshiftType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExpandshiftType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExpandshiftType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExpandshiftType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExpandshiftFieldRawshiftShift = 0
	RegisterExpandshiftFieldRawshiftMask  = 0x1f
)

// GetRawshift How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is a raw data command.
func (r *RegisterExpandshiftType) GetRawshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandshiftFieldRawshiftMask) >> RegisterExpandshiftFieldRawshiftShift)
}

// SetRawshift How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is a raw data command.
func (r *RegisterExpandshiftType) SetRawshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandshiftFieldRawshiftMask)|(uint32(value)<<RegisterExpandshiftFieldRawshiftShift))
}

const (
	RegisterExpandshiftFieldRawnshiftsShift = 8
	RegisterExpandshiftFieldRawnshiftsMask  = 0x1f00
)

// GetRawnshifts Number of times to consume from the shift register before refilling it from the FIFO, when the current command is a raw data command. A register value of 0 means shift 32 times.
func (r *RegisterExpandshiftType) GetRawnshifts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandshiftFieldRawnshiftsMask) >> RegisterExpandshiftFieldRawnshiftsShift)
}

// SetRawnshifts Number of times to consume from the shift register before refilling it from the FIFO, when the current command is a raw data command. A register value of 0 means shift 32 times.
func (r *RegisterExpandshiftType) SetRawnshifts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandshiftFieldRawnshiftsMask)|(uint32(value)<<RegisterExpandshiftFieldRawnshiftsShift))
}

const (
	RegisterExpandshiftFieldEncshiftShift = 16
	RegisterExpandshiftFieldEncshiftMask  = 0x1f0000
)

// GetEncshift How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is an encoded data command (e.g. TMDS).
func (r *RegisterExpandshiftType) GetEncshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandshiftFieldEncshiftMask) >> RegisterExpandshiftFieldEncshiftShift)
}

// SetEncshift How many bits to right-rotate the shift register by each time data is pushed to the output shifter, when the current command is an encoded data command (e.g. TMDS).
func (r *RegisterExpandshiftType) SetEncshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandshiftFieldEncshiftMask)|(uint32(value)<<RegisterExpandshiftFieldEncshiftShift))
}

const (
	RegisterExpandshiftFieldEncnshiftsShift = 24
	RegisterExpandshiftFieldEncnshiftsMask  = 0x1f000000
)

// GetEncnshifts Number of times to consume from the shift register before refilling it from the FIFO, when the current command is an encoded data command (e.g. TMDS). A register value of 0 means shift 32 times.
func (r *RegisterExpandshiftType) GetEncnshifts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandshiftFieldEncnshiftsMask) >> RegisterExpandshiftFieldEncnshiftsShift)
}

// SetEncnshifts Number of times to consume from the shift register before refilling it from the FIFO, when the current command is an encoded data command (e.g. TMDS). A register value of 0 means shift 32 times.
func (r *RegisterExpandshiftType) SetEncnshifts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandshiftFieldEncnshiftsMask)|(uint32(value)<<RegisterExpandshiftFieldEncnshiftsShift))
}

// RegisterExpandtmdsType Configure the optional TMDS encoder inside the command expander
type RegisterExpandtmdsType uint32

func (r *RegisterExpandtmdsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExpandtmdsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExpandtmdsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExpandtmdsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExpandtmdsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExpandtmdsFieldL0rotShift = 0
	RegisterExpandtmdsFieldL0rotMask  = 0x1f
)

// GetL0rot Right-rotate applied to the current shifter data before the lane 0 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL0rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL0rotMask) >> RegisterExpandtmdsFieldL0rotShift)
}

// SetL0rot Right-rotate applied to the current shifter data before the lane 0 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL0rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL0rotMask)|(uint32(value)<<RegisterExpandtmdsFieldL0rotShift))
}

const (
	RegisterExpandtmdsFieldL0nbitsShift = 5
	RegisterExpandtmdsFieldL0nbitsMask  = 0xe0
)

// GetL0nbits Number of valid data bits for the lane 0 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL0nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL0nbitsMask) >> RegisterExpandtmdsFieldL0nbitsShift)
}

// SetL0nbits Number of valid data bits for the lane 0 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL0nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL0nbitsMask)|(uint32(value)<<RegisterExpandtmdsFieldL0nbitsShift))
}

const (
	RegisterExpandtmdsFieldL1rotShift = 8
	RegisterExpandtmdsFieldL1rotMask  = 0x1f00
)

// GetL1rot Right-rotate applied to the current shifter data before the lane 1 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL1rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL1rotMask) >> RegisterExpandtmdsFieldL1rotShift)
}

// SetL1rot Right-rotate applied to the current shifter data before the lane 1 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL1rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL1rotMask)|(uint32(value)<<RegisterExpandtmdsFieldL1rotShift))
}

const (
	RegisterExpandtmdsFieldL1nbitsShift = 13
	RegisterExpandtmdsFieldL1nbitsMask  = 0xe000
)

// GetL1nbits Number of valid data bits for the lane 1 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL1nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL1nbitsMask) >> RegisterExpandtmdsFieldL1nbitsShift)
}

// SetL1nbits Number of valid data bits for the lane 1 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL1nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL1nbitsMask)|(uint32(value)<<RegisterExpandtmdsFieldL1nbitsShift))
}

const (
	RegisterExpandtmdsFieldL2rotShift = 16
	RegisterExpandtmdsFieldL2rotMask  = 0x1f0000
)

// GetL2rot Right-rotate applied to the current shifter data before the lane 2 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL2rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL2rotMask) >> RegisterExpandtmdsFieldL2rotShift)
}

// SetL2rot Right-rotate applied to the current shifter data before the lane 2 TMDS encoder. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL2rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL2rotMask)|(uint32(value)<<RegisterExpandtmdsFieldL2rotShift))
}

const (
	RegisterExpandtmdsFieldL2nbitsShift = 21
	RegisterExpandtmdsFieldL2nbitsMask  = 0xe00000
)

// GetL2nbits Number of valid data bits for the lane 2 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) GetL2nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExpandtmdsFieldL2nbitsMask) >> RegisterExpandtmdsFieldL2nbitsShift)
}

// SetL2nbits Number of valid data bits for the lane 2 TMDS encoder, starting from bit 7 of the rotated data. Field values of 0 -> 7 encode counts of 1 -> 8 bits. Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterExpandtmdsType) SetL2nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExpandtmdsFieldL2nbitsMask)|(uint32(value)<<RegisterExpandtmdsFieldL2nbitsShift))
}
