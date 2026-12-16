//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package iomuxc_gpr

import (
	"unsafe"
	"volatile"
)

var (
	IomuxcGpr = (*_iomuxcGpr)(unsafe.Pointer(uintptr(0x400ac000)))
)

type _iomuxcGpr struct {
	Gpr0  RegisterGpr0Type
	Gpr1  RegisterGpr1Type
	Gpr2  RegisterGpr2Type
	Gpr3  RegisterGpr3Type
	Gpr4  RegisterGpr4Type
	Gpr5  RegisterGpr5Type
	Gpr6  RegisterGpr6Type
	Gpr7  RegisterGpr7Type
	Gpr8  RegisterGpr8Type
	Gpr9  RegisterGpr9Type
	Gpr10 RegisterGpr10Type
	Gpr11 RegisterGpr11Type
	Gpr12 RegisterGpr12Type
	Gpr13 RegisterGpr13Type
	Gpr14 RegisterGpr14Type
	Gpr15 RegisterGpr15Type
	Gpr16 RegisterGpr16Type
	Gpr17 RegisterGpr17Type
	Gpr18 RegisterGpr18Type
	Gpr19 RegisterGpr19Type
	Gpr20 RegisterGpr20Type
	Gpr21 RegisterGpr21Type
	Gpr22 RegisterGpr22Type
	Gpr23 RegisterGpr23Type
	Gpr24 RegisterGpr24Type
	Gpr25 RegisterGpr25Type
	Gpr26 RegisterGpr26Type
	Gpr27 RegisterGpr27Type
	Gpr28 RegisterGpr28Type
	Gpr29 RegisterGpr29Type
	Gpr30 RegisterGpr30Type
	Gpr31 RegisterGpr31Type
	Gpr32 RegisterGpr32Type
	Gpr33 RegisterGpr33Type
	Gpr34 RegisterGpr34Type
}

// RegisterGpr0Type GPR0 General Purpose Register
type RegisterGpr0Type uint32

func (r *RegisterGpr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr1Type GPR1 General Purpose Register
type RegisterGpr1Type uint32

func (r *RegisterGpr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr1FieldSai1_mclk1_selEnumType uint8

const (
	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_0 ccm.ssi1_clk_root
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_0 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x0

	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_1 ccm.ssi2_clk_root
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_1 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x1

	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_2 ccm.ssi3_clk_root
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_2 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x2

	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_3 iomux.sai1_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_3 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x3

	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_4 iomux.sai2_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_4 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x4

	// RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_5 iomux.sai3_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk1selEnumSai1_mclk1_sel_5 RegisterGpr1FieldSai1_mclk1_selEnumType = 0x5

	RegisterGpr1FieldSai1mclk1selShift = 0
	RegisterGpr1FieldSai1mclk1selMask  = 0x7
)

// GetSai1mclk1sel SAI1 MCLK1 source select
func (r *RegisterGpr1Type) GetSai1mclk1sel() RegisterGpr1FieldSai1_mclk1_selEnumType {
	return RegisterGpr1FieldSai1_mclk1_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai1mclk1selMask) >> RegisterGpr1FieldSai1mclk1selShift)
}

// SetSai1mclk1sel SAI1 MCLK1 source select
func (r *RegisterGpr1Type) SetSai1mclk1sel(value RegisterGpr1FieldSai1_mclk1_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai1mclk1selMask)|(uint32(value)<<RegisterGpr1FieldSai1mclk1selShift))
}

type RegisterGpr1FieldSai1_mclk2_selEnumType uint8

const (
	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_0 ccm.ssi1_clk_root
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_0 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x0

	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_1 ccm.ssi2_clk_root
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_1 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x1

	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_2 ccm.ssi3_clk_root
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_2 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x2

	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_3 iomux.sai1_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_3 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x3

	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_4 iomux.sai2_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_4 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x4

	// RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_5 iomux.sai3_ipg_clk_sai_mclk
	RegisterGpr1FieldSai1mclk2selEnumSai1_mclk2_sel_5 RegisterGpr1FieldSai1_mclk2_selEnumType = 0x5

	RegisterGpr1FieldSai1mclk2selShift = 3
	RegisterGpr1FieldSai1mclk2selMask  = 0x38
)

// GetSai1mclk2sel SAI1 MCLK2 source select
func (r *RegisterGpr1Type) GetSai1mclk2sel() RegisterGpr1FieldSai1_mclk2_selEnumType {
	return RegisterGpr1FieldSai1_mclk2_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai1mclk2selMask) >> RegisterGpr1FieldSai1mclk2selShift)
}

// SetSai1mclk2sel SAI1 MCLK2 source select
func (r *RegisterGpr1Type) SetSai1mclk2sel(value RegisterGpr1FieldSai1_mclk2_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai1mclk2selMask)|(uint32(value)<<RegisterGpr1FieldSai1mclk2selShift))
}

type RegisterGpr1FieldSai1_mclk3_selEnumType uint8

const (
	// RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_0 ccm.spdif0_clk_root
	RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_0 RegisterGpr1FieldSai1_mclk3_selEnumType = 0x0

	// RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_1 iomux.spdif_tx_clk2
	RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_1 RegisterGpr1FieldSai1_mclk3_selEnumType = 0x1

	// RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_2 spdif.spdif_srclk
	RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_2 RegisterGpr1FieldSai1_mclk3_selEnumType = 0x2

	// RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_3 spdif.spdif_outclock
	RegisterGpr1FieldSai1mclk3selEnumSai1_mclk3_sel_3 RegisterGpr1FieldSai1_mclk3_selEnumType = 0x3

	RegisterGpr1FieldSai1mclk3selShift = 6
	RegisterGpr1FieldSai1mclk3selMask  = 0xc0
)

// GetSai1mclk3sel SAI1 MCLK3 source select
func (r *RegisterGpr1Type) GetSai1mclk3sel() RegisterGpr1FieldSai1_mclk3_selEnumType {
	return RegisterGpr1FieldSai1_mclk3_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai1mclk3selMask) >> RegisterGpr1FieldSai1mclk3selShift)
}

// SetSai1mclk3sel SAI1 MCLK3 source select
func (r *RegisterGpr1Type) SetSai1mclk3sel(value RegisterGpr1FieldSai1_mclk3_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai1mclk3selMask)|(uint32(value)<<RegisterGpr1FieldSai1mclk3selShift))
}

type RegisterGpr1FieldSai2_mclk3_selEnumType uint8

const (
	// RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_0 ccm.spdif0_clk_root
	RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_0 RegisterGpr1FieldSai2_mclk3_selEnumType = 0x0

	// RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_1 iomux.spdif_tx_clk2
	RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_1 RegisterGpr1FieldSai2_mclk3_selEnumType = 0x1

	// RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_2 spdif.spdif_srclk
	RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_2 RegisterGpr1FieldSai2_mclk3_selEnumType = 0x2

	// RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_3 spdif.spdif_outclock
	RegisterGpr1FieldSai2mclk3selEnumSai2_mclk3_sel_3 RegisterGpr1FieldSai2_mclk3_selEnumType = 0x3

	RegisterGpr1FieldSai2mclk3selShift = 8
	RegisterGpr1FieldSai2mclk3selMask  = 0x300
)

// GetSai2mclk3sel SAI2 MCLK3 source select
func (r *RegisterGpr1Type) GetSai2mclk3sel() RegisterGpr1FieldSai2_mclk3_selEnumType {
	return RegisterGpr1FieldSai2_mclk3_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai2mclk3selMask) >> RegisterGpr1FieldSai2mclk3selShift)
}

// SetSai2mclk3sel SAI2 MCLK3 source select
func (r *RegisterGpr1Type) SetSai2mclk3sel(value RegisterGpr1FieldSai2_mclk3_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai2mclk3selMask)|(uint32(value)<<RegisterGpr1FieldSai2mclk3selShift))
}

type RegisterGpr1FieldSai3_mclk3_selEnumType uint8

const (
	// RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_0 ccm.spdif0_clk_root
	RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_0 RegisterGpr1FieldSai3_mclk3_selEnumType = 0x0

	// RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_1 iomux.spdif_tx_clk2
	RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_1 RegisterGpr1FieldSai3_mclk3_selEnumType = 0x1

	// RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_2 spdif.spdif_srclk
	RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_2 RegisterGpr1FieldSai3_mclk3_selEnumType = 0x2

	// RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_3 spdif.spdif_outclock
	RegisterGpr1FieldSai3mclk3selEnumSai3_mclk3_sel_3 RegisterGpr1FieldSai3_mclk3_selEnumType = 0x3

	RegisterGpr1FieldSai3mclk3selShift = 10
	RegisterGpr1FieldSai3mclk3selMask  = 0xc00
)

// GetSai3mclk3sel SAI3 MCLK3 source select
func (r *RegisterGpr1Type) GetSai3mclk3sel() RegisterGpr1FieldSai3_mclk3_selEnumType {
	return RegisterGpr1FieldSai3_mclk3_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai3mclk3selMask) >> RegisterGpr1FieldSai3mclk3selShift)
}

// SetSai3mclk3sel SAI3 MCLK3 source select
func (r *RegisterGpr1Type) SetSai3mclk3sel(value RegisterGpr1FieldSai3_mclk3_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai3mclk3selMask)|(uint32(value)<<RegisterGpr1FieldSai3mclk3selShift))
}

type RegisterGpr1FieldGintEnumType bool

const (
	// RegisterGpr1FieldGintEnumGint_0 Global interrupt request is not asserted.
	RegisterGpr1FieldGintEnumGint_0 RegisterGpr1FieldGintEnumType = false

	// RegisterGpr1FieldGintEnumGint_1 Global interrupt request is asserted.
	RegisterGpr1FieldGintEnumGint_1 RegisterGpr1FieldGintEnumType = true

	RegisterGpr1FieldGintShift = 12
	RegisterGpr1FieldGintMask  = 0x1000
)

// GetGint Global interrupt "0" bit (connected to ARM M7 IRQ#0 and GPC)
func (r *RegisterGpr1Type) GetGint() RegisterGpr1FieldGintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldGintMask) != 0
}

// SetGint Global interrupt "0" bit (connected to ARM M7 IRQ#0 and GPC)
func (r *RegisterGpr1Type) SetGint(value RegisterGpr1FieldGintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldGintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldGintMask)
	}
}

type RegisterGpr1FieldEnet1_clk_selEnumType bool

const (
	// RegisterGpr1FieldEnet1clkselEnumEnet1_clk_sel_0 ENET1 TX reference clock driven by ref_enetpll. This clock is also output to pins via the IOMUX. ENET_REF_CLK1 function.
	RegisterGpr1FieldEnet1clkselEnumEnet1_clk_sel_0 RegisterGpr1FieldEnet1_clk_selEnumType = false

	// RegisterGpr1FieldEnet1clkselEnumEnet1_clk_sel_1 Gets ENET1 TX reference clock from the ENET1_TX_CLK pin. In this use case, an external OSC provides the clock for both the external PHY and the internal controller.
	RegisterGpr1FieldEnet1clkselEnumEnet1_clk_sel_1 RegisterGpr1FieldEnet1_clk_selEnumType = true

	RegisterGpr1FieldEnet1clkselShift = 13
	RegisterGpr1FieldEnet1clkselMask  = 0x2000
)

// GetEnet1clksel ENET1 reference clock mode select.
func (r *RegisterGpr1Type) GetEnet1clksel() RegisterGpr1FieldEnet1_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldEnet1clkselMask) != 0
}

// SetEnet1clksel ENET1 reference clock mode select.
func (r *RegisterGpr1Type) SetEnet1clksel(value RegisterGpr1FieldEnet1_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldEnet1clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldEnet1clkselMask)
	}
}

type RegisterGpr1FieldEnet2_clk_selEnumType bool

const (
	// RegisterGpr1FieldEnet2clkselEnumEnet2_clk_sel_0 ENET2 TX reference clock driven by ref_enetpll. This clock is also output to pins via the IOMUX. ENET2_REF_CLK function.
	RegisterGpr1FieldEnet2clkselEnumEnet2_clk_sel_0 RegisterGpr1FieldEnet2_clk_selEnumType = false

	// RegisterGpr1FieldEnet2clkselEnumEnet2_clk_sel_1 Gets ENET2 TX reference clock from the ENET2_TX_CLK pin. In this use case, an external OSC provides the clock for both the external PHY and the internal controller.
	RegisterGpr1FieldEnet2clkselEnumEnet2_clk_sel_1 RegisterGpr1FieldEnet2_clk_selEnumType = true

	RegisterGpr1FieldEnet2clkselShift = 14
	RegisterGpr1FieldEnet2clkselMask  = 0x4000
)

// GetEnet2clksel ENET2 reference clock mode select.
func (r *RegisterGpr1Type) GetEnet2clksel() RegisterGpr1FieldEnet2_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldEnet2clkselMask) != 0
}

// SetEnet2clksel ENET2 reference clock mode select.
func (r *RegisterGpr1Type) SetEnet2clksel(value RegisterGpr1FieldEnet2_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldEnet2clkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldEnet2clkselMask)
	}
}

type RegisterGpr1FieldUsb_exp_modeEnumType bool

const (
	// RegisterGpr1FieldUsbexpmodeEnumUsb_exp_mode_0 Exposure mode is disabled.
	RegisterGpr1FieldUsbexpmodeEnumUsb_exp_mode_0 RegisterGpr1FieldUsb_exp_modeEnumType = false

	// RegisterGpr1FieldUsbexpmodeEnumUsb_exp_mode_1 Exposure mode is enabled.
	RegisterGpr1FieldUsbexpmodeEnumUsb_exp_mode_1 RegisterGpr1FieldUsb_exp_modeEnumType = true

	RegisterGpr1FieldUsbexpmodeShift = 15
	RegisterGpr1FieldUsbexpmodeMask  = 0x8000
)

// GetUsbexpmode USB Exposure mode
func (r *RegisterGpr1Type) GetUsbexpmode() RegisterGpr1FieldUsb_exp_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldUsbexpmodeMask) != 0
}

// SetUsbexpmode USB Exposure mode
func (r *RegisterGpr1Type) SetUsbexpmode(value RegisterGpr1FieldUsb_exp_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldUsbexpmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldUsbexpmodeMask)
	}
}

type RegisterGpr1FieldEnet1_tx_clk_dirEnumType bool

const (
	// RegisterGpr1FieldEnet1txclkdirEnumEnet1_tx_clk_dir_0 ENET1_TX_CLK output driver is disabled
	RegisterGpr1FieldEnet1txclkdirEnumEnet1_tx_clk_dir_0 RegisterGpr1FieldEnet1_tx_clk_dirEnumType = false

	// RegisterGpr1FieldEnet1txclkdirEnumEnet1_tx_clk_dir_1 ENET1_TX_CLK output driver is enabled
	RegisterGpr1FieldEnet1txclkdirEnumEnet1_tx_clk_dir_1 RegisterGpr1FieldEnet1_tx_clk_dirEnumType = true

	RegisterGpr1FieldEnet1txclkdirShift = 17
	RegisterGpr1FieldEnet1txclkdirMask  = 0x20000
)

// GetEnet1txclkdir ENET1_TX_CLK data direction control
func (r *RegisterGpr1Type) GetEnet1txclkdir() RegisterGpr1FieldEnet1_tx_clk_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldEnet1txclkdirMask) != 0
}

// SetEnet1txclkdir ENET1_TX_CLK data direction control
func (r *RegisterGpr1Type) SetEnet1txclkdir(value RegisterGpr1FieldEnet1_tx_clk_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldEnet1txclkdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldEnet1txclkdirMask)
	}
}

type RegisterGpr1FieldEnet2_tx_clk_dirEnumType bool

const (
	// RegisterGpr1FieldEnet2txclkdirEnumEnet2_tx_clk_dir_0 ENET2_TX_CLK output driver is disabled
	RegisterGpr1FieldEnet2txclkdirEnumEnet2_tx_clk_dir_0 RegisterGpr1FieldEnet2_tx_clk_dirEnumType = false

	// RegisterGpr1FieldEnet2txclkdirEnumEnet2_tx_clk_dir_1 ENET2_TX_CLK output driver is enabled
	RegisterGpr1FieldEnet2txclkdirEnumEnet2_tx_clk_dir_1 RegisterGpr1FieldEnet2_tx_clk_dirEnumType = true

	RegisterGpr1FieldEnet2txclkdirShift = 18
	RegisterGpr1FieldEnet2txclkdirMask  = 0x40000
)

// GetEnet2txclkdir ENET2_TX_CLK data direction control
func (r *RegisterGpr1Type) GetEnet2txclkdir() RegisterGpr1FieldEnet2_tx_clk_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldEnet2txclkdirMask) != 0
}

// SetEnet2txclkdir ENET2_TX_CLK data direction control
func (r *RegisterGpr1Type) SetEnet2txclkdir(value RegisterGpr1FieldEnet2_tx_clk_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldEnet2txclkdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldEnet2txclkdirMask)
	}
}

type RegisterGpr1FieldSai1_mclk_dirEnumType bool

const (
	// RegisterGpr1FieldSai1mclkdirEnumSai1_mclk_dir_0 sai1.MCLK is input signal
	RegisterGpr1FieldSai1mclkdirEnumSai1_mclk_dir_0 RegisterGpr1FieldSai1_mclk_dirEnumType = false

	// RegisterGpr1FieldSai1mclkdirEnumSai1_mclk_dir_1 sai1.MCLK is output signal
	RegisterGpr1FieldSai1mclkdirEnumSai1_mclk_dir_1 RegisterGpr1FieldSai1_mclk_dirEnumType = true

	RegisterGpr1FieldSai1mclkdirShift = 19
	RegisterGpr1FieldSai1mclkdirMask  = 0x80000
)

// GetSai1mclkdir sai1.MCLK signal direction control
func (r *RegisterGpr1Type) GetSai1mclkdir() RegisterGpr1FieldSai1_mclk_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai1mclkdirMask) != 0
}

// SetSai1mclkdir sai1.MCLK signal direction control
func (r *RegisterGpr1Type) SetSai1mclkdir(value RegisterGpr1FieldSai1_mclk_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldSai1mclkdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai1mclkdirMask)
	}
}

type RegisterGpr1FieldSai2_mclk_dirEnumType bool

const (
	// RegisterGpr1FieldSai2mclkdirEnumSai2_mclk_dir_0 sai2.MCLK is input signal
	RegisterGpr1FieldSai2mclkdirEnumSai2_mclk_dir_0 RegisterGpr1FieldSai2_mclk_dirEnumType = false

	// RegisterGpr1FieldSai2mclkdirEnumSai2_mclk_dir_1 sai2.MCLK is output signal
	RegisterGpr1FieldSai2mclkdirEnumSai2_mclk_dir_1 RegisterGpr1FieldSai2_mclk_dirEnumType = true

	RegisterGpr1FieldSai2mclkdirShift = 20
	RegisterGpr1FieldSai2mclkdirMask  = 0x100000
)

// GetSai2mclkdir sai2.MCLK signal direction control
func (r *RegisterGpr1Type) GetSai2mclkdir() RegisterGpr1FieldSai2_mclk_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai2mclkdirMask) != 0
}

// SetSai2mclkdir sai2.MCLK signal direction control
func (r *RegisterGpr1Type) SetSai2mclkdir(value RegisterGpr1FieldSai2_mclk_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldSai2mclkdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai2mclkdirMask)
	}
}

type RegisterGpr1FieldSai3_mclk_dirEnumType bool

const (
	// RegisterGpr1FieldSai3mclkdirEnumSai3_mclk_dir_0 sai3.MCLK is input signal
	RegisterGpr1FieldSai3mclkdirEnumSai3_mclk_dir_0 RegisterGpr1FieldSai3_mclk_dirEnumType = false

	// RegisterGpr1FieldSai3mclkdirEnumSai3_mclk_dir_1 sai3.MCLK is output signal
	RegisterGpr1FieldSai3mclkdirEnumSai3_mclk_dir_1 RegisterGpr1FieldSai3_mclk_dirEnumType = true

	RegisterGpr1FieldSai3mclkdirShift = 21
	RegisterGpr1FieldSai3mclkdirMask  = 0x200000
)

// GetSai3mclkdir sai3.MCLK signal direction control
func (r *RegisterGpr1Type) GetSai3mclkdir() RegisterGpr1FieldSai3_mclk_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldSai3mclkdirMask) != 0
}

// SetSai3mclkdir sai3.MCLK signal direction control
func (r *RegisterGpr1Type) SetSai3mclkdir(value RegisterGpr1FieldSai3_mclk_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldSai3mclkdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldSai3mclkdirMask)
	}
}

type RegisterGpr1FieldExc_monEnumType bool

const (
	// RegisterGpr1FieldExcmonEnumExc_mon_0 OKAY response
	RegisterGpr1FieldExcmonEnumExc_mon_0 RegisterGpr1FieldExc_monEnumType = false

	// RegisterGpr1FieldExcmonEnumExc_mon_1 SLVError response (default)
	RegisterGpr1FieldExcmonEnumExc_mon_1 RegisterGpr1FieldExc_monEnumType = true

	RegisterGpr1FieldExcmonShift = 22
	RegisterGpr1FieldExcmonMask  = 0x400000
)

// GetExcmon Exclusive monitor response select of illegal command
func (r *RegisterGpr1Type) GetExcmon() RegisterGpr1FieldExc_monEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldExcmonMask) != 0
}

// SetExcmon Exclusive monitor response select of illegal command
func (r *RegisterGpr1Type) SetExcmon(value RegisterGpr1FieldExc_monEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldExcmonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldExcmonMask)
	}
}

type RegisterGpr1FieldEnet_ipg_clk_s_enEnumType bool

const (
	// RegisterGpr1FieldEnetipgclksenEnumEnet_ipg_clk_s_en_0 ipg_clk_s is gated when there is no IPS access
	RegisterGpr1FieldEnetipgclksenEnumEnet_ipg_clk_s_en_0 RegisterGpr1FieldEnet_ipg_clk_s_enEnumType = false

	// RegisterGpr1FieldEnetipgclksenEnumEnet_ipg_clk_s_en_1 ipg_clk_s is always on
	RegisterGpr1FieldEnetipgclksenEnumEnet_ipg_clk_s_en_1 RegisterGpr1FieldEnet_ipg_clk_s_enEnumType = true

	RegisterGpr1FieldEnetipgclksenShift = 23
	RegisterGpr1FieldEnetipgclksenMask  = 0x800000
)

// GetEnetipgclksen ENET and ENET2 ipg_clk_s clock gating enable
func (r *RegisterGpr1Type) GetEnetipgclksen() RegisterGpr1FieldEnet_ipg_clk_s_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldEnetipgclksenMask) != 0
}

// SetEnetipgclksen ENET and ENET2 ipg_clk_s clock gating enable
func (r *RegisterGpr1Type) SetEnetipgclksen(value RegisterGpr1FieldEnet_ipg_clk_s_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldEnetipgclksenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldEnetipgclksenMask)
	}
}

type RegisterGpr1FieldCm7_force_hclk_enEnumType bool

const (
	// RegisterGpr1FieldCm7forcehclkenEnumCm7_force_hclk_en_0 AHB clock is not running (gated)
	RegisterGpr1FieldCm7forcehclkenEnumCm7_force_hclk_en_0 RegisterGpr1FieldCm7_force_hclk_enEnumType = false

	// RegisterGpr1FieldCm7forcehclkenEnumCm7_force_hclk_en_1 AHB clock is running (enabled)
	RegisterGpr1FieldCm7forcehclkenEnumCm7_force_hclk_en_1 RegisterGpr1FieldCm7_force_hclk_enEnumType = true

	RegisterGpr1FieldCm7forcehclkenShift = 31
	RegisterGpr1FieldCm7forcehclkenMask  = 0x80000000
)

// GetCm7forcehclken ARM CM7 platform AHB clock enable
func (r *RegisterGpr1Type) GetCm7forcehclken() RegisterGpr1FieldCm7_force_hclk_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr1FieldCm7forcehclkenMask) != 0
}

// SetCm7forcehclken ARM CM7 platform AHB clock enable
func (r *RegisterGpr1Type) SetCm7forcehclken(value RegisterGpr1FieldCm7_force_hclk_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr1FieldCm7forcehclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr1FieldCm7forcehclkenMask)
	}
}

// RegisterGpr2Type GPR2 General Purpose Register
type RegisterGpr2Type uint32

func (r *RegisterGpr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr2FieldAxbs_l_ahbxl_high_priorityEnumType bool

const (
	// RegisterGpr2FieldAxbslahbxlhighpriorityEnumAxbs_l_ahbxl_high_priority_0 AXBS_L AHBXL master does not have high priority
	RegisterGpr2FieldAxbslahbxlhighpriorityEnumAxbs_l_ahbxl_high_priority_0 RegisterGpr2FieldAxbs_l_ahbxl_high_priorityEnumType = false

	// RegisterGpr2FieldAxbslahbxlhighpriorityEnumAxbs_l_ahbxl_high_priority_1 AXBS_P AHBXL master has high priority
	RegisterGpr2FieldAxbslahbxlhighpriorityEnumAxbs_l_ahbxl_high_priority_1 RegisterGpr2FieldAxbs_l_ahbxl_high_priorityEnumType = true

	RegisterGpr2FieldAxbslahbxlhighpriorityShift = 0
	RegisterGpr2FieldAxbslahbxlhighpriorityMask  = 0x1
)

// GetAxbslahbxlhighpriority AXBS_L AHBXL master has higher priority.Do not set both DMA and AHBXL to high priority.
func (r *RegisterGpr2Type) GetAxbslahbxlhighpriority() RegisterGpr2FieldAxbs_l_ahbxl_high_priorityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbslahbxlhighpriorityMask) != 0
}

// SetAxbslahbxlhighpriority AXBS_L AHBXL master has higher priority.Do not set both DMA and AHBXL to high priority.
func (r *RegisterGpr2Type) SetAxbslahbxlhighpriority(value RegisterGpr2FieldAxbs_l_ahbxl_high_priorityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbslahbxlhighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbslahbxlhighpriorityMask)
	}
}

type RegisterGpr2FieldAxbs_l_dma_high_priorityEnumType bool

const (
	// RegisterGpr2FieldAxbsldmahighpriorityEnumAxbs_l_dma_high_priority_0 AXBS_L DMA master does not have high priority
	RegisterGpr2FieldAxbsldmahighpriorityEnumAxbs_l_dma_high_priority_0 RegisterGpr2FieldAxbs_l_dma_high_priorityEnumType = false

	// RegisterGpr2FieldAxbsldmahighpriorityEnumAxbs_l_dma_high_priority_1 AXBS_L DMA master has high priority
	RegisterGpr2FieldAxbsldmahighpriorityEnumAxbs_l_dma_high_priority_1 RegisterGpr2FieldAxbs_l_dma_high_priorityEnumType = true

	RegisterGpr2FieldAxbsldmahighpriorityShift = 1
	RegisterGpr2FieldAxbsldmahighpriorityMask  = 0x2
)

// GetAxbsldmahighpriority AXBS_L DMA master has higher priority.Do not set both DMA and AHBXL to high priority.
func (r *RegisterGpr2Type) GetAxbsldmahighpriority() RegisterGpr2FieldAxbs_l_dma_high_priorityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbsldmahighpriorityMask) != 0
}

// SetAxbsldmahighpriority AXBS_L DMA master has higher priority.Do not set both DMA and AHBXL to high priority.
func (r *RegisterGpr2Type) SetAxbsldmahighpriority(value RegisterGpr2FieldAxbs_l_dma_high_priorityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbsldmahighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbsldmahighpriorityMask)
	}
}

type RegisterGpr2FieldAxbs_l_force_round_robinEnumType bool

const (
	// RegisterGpr2FieldAxbslforceroundrobinEnumAxbs_l_force_round_robin_0 AXBS_L masters are not arbitored in round robin, depending on DMA and AHBXL master priority settings.
	RegisterGpr2FieldAxbslforceroundrobinEnumAxbs_l_force_round_robin_0 RegisterGpr2FieldAxbs_l_force_round_robinEnumType = false

	// RegisterGpr2FieldAxbslforceroundrobinEnumAxbs_l_force_round_robin_1 AXBS_L masters are arbitored in round robin
	RegisterGpr2FieldAxbslforceroundrobinEnumAxbs_l_force_round_robin_1 RegisterGpr2FieldAxbs_l_force_round_robinEnumType = true

	RegisterGpr2FieldAxbslforceroundrobinShift = 2
	RegisterGpr2FieldAxbslforceroundrobinMask  = 0x4
)

// GetAxbslforceroundrobin Force Round Robin in AXBS_L
func (r *RegisterGpr2Type) GetAxbslforceroundrobin() RegisterGpr2FieldAxbs_l_force_round_robinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbslforceroundrobinMask) != 0
}

// SetAxbslforceroundrobin Force Round Robin in AXBS_L
func (r *RegisterGpr2Type) SetAxbslforceroundrobin(value RegisterGpr2FieldAxbs_l_force_round_robinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbslforceroundrobinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbslforceroundrobinMask)
	}
}

type RegisterGpr2FieldAxbs_p_m0_high_priorityEnumType bool

const (
	// RegisterGpr2FieldAxbspm0highpriorityEnumAxbs_p_m0_high_priority_0 AXBS_P M0 master doesn't have high priority
	RegisterGpr2FieldAxbspm0highpriorityEnumAxbs_p_m0_high_priority_0 RegisterGpr2FieldAxbs_p_m0_high_priorityEnumType = false

	// RegisterGpr2FieldAxbspm0highpriorityEnumAxbs_p_m0_high_priority_1 AXBS_P M0 master has high priority
	RegisterGpr2FieldAxbspm0highpriorityEnumAxbs_p_m0_high_priority_1 RegisterGpr2FieldAxbs_p_m0_high_priorityEnumType = true

	RegisterGpr2FieldAxbspm0highpriorityShift = 3
	RegisterGpr2FieldAxbspm0highpriorityMask  = 0x8
)

// GetAxbspm0highpriority AXBS_P M0 master has higher priority.Do not set both M1 and M0 to high priority.
func (r *RegisterGpr2Type) GetAxbspm0highpriority() RegisterGpr2FieldAxbs_p_m0_high_priorityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbspm0highpriorityMask) != 0
}

// SetAxbspm0highpriority AXBS_P M0 master has higher priority.Do not set both M1 and M0 to high priority.
func (r *RegisterGpr2Type) SetAxbspm0highpriority(value RegisterGpr2FieldAxbs_p_m0_high_priorityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbspm0highpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbspm0highpriorityMask)
	}
}

type RegisterGpr2FieldAxbs_p_m1_high_priorityEnumType bool

const (
	// RegisterGpr2FieldAxbspm1highpriorityEnumAxbs_p_m1_high_priority_0 AXBS_P M1 master does not have high priority
	RegisterGpr2FieldAxbspm1highpriorityEnumAxbs_p_m1_high_priority_0 RegisterGpr2FieldAxbs_p_m1_high_priorityEnumType = false

	// RegisterGpr2FieldAxbspm1highpriorityEnumAxbs_p_m1_high_priority_1 AXBS_P M1 master has high priority
	RegisterGpr2FieldAxbspm1highpriorityEnumAxbs_p_m1_high_priority_1 RegisterGpr2FieldAxbs_p_m1_high_priorityEnumType = true

	RegisterGpr2FieldAxbspm1highpriorityShift = 4
	RegisterGpr2FieldAxbspm1highpriorityMask  = 0x10
)

// GetAxbspm1highpriority AXBS_P M1 master has higher priority.Do not set both M1 and M0 to high priority.
func (r *RegisterGpr2Type) GetAxbspm1highpriority() RegisterGpr2FieldAxbs_p_m1_high_priorityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbspm1highpriorityMask) != 0
}

// SetAxbspm1highpriority AXBS_P M1 master has higher priority.Do not set both M1 and M0 to high priority.
func (r *RegisterGpr2Type) SetAxbspm1highpriority(value RegisterGpr2FieldAxbs_p_m1_high_priorityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbspm1highpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbspm1highpriorityMask)
	}
}

type RegisterGpr2FieldAxbs_p_force_round_robinEnumType bool

const (
	// RegisterGpr2FieldAxbspforceroundrobinEnumAxbs_p_force_round_robin_0 AXBS_P masters are not arbitored in round robin, depending on M0/M1 master priority settings.
	RegisterGpr2FieldAxbspforceroundrobinEnumAxbs_p_force_round_robin_0 RegisterGpr2FieldAxbs_p_force_round_robinEnumType = false

	// RegisterGpr2FieldAxbspforceroundrobinEnumAxbs_p_force_round_robin_1 AXBS_P masters are arbitored in round robin
	RegisterGpr2FieldAxbspforceroundrobinEnumAxbs_p_force_round_robin_1 RegisterGpr2FieldAxbs_p_force_round_robinEnumType = true

	RegisterGpr2FieldAxbspforceroundrobinShift = 5
	RegisterGpr2FieldAxbspforceroundrobinMask  = 0x20
)

// GetAxbspforceroundrobin Force Round Robin in AXBS_P. This bit can override master M0 M1 high priority configuration.
func (r *RegisterGpr2Type) GetAxbspforceroundrobin() RegisterGpr2FieldAxbs_p_force_round_robinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldAxbspforceroundrobinMask) != 0
}

// SetAxbspforceroundrobin Force Round Robin in AXBS_P. This bit can override master M0 M1 high priority configuration.
func (r *RegisterGpr2Type) SetAxbspforceroundrobin(value RegisterGpr2FieldAxbs_p_force_round_robinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldAxbspforceroundrobinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldAxbspforceroundrobinMask)
	}
}

type RegisterGpr2FieldCanfd_filter_bypassEnumType bool

const (
	// RegisterGpr2FieldCanfdfilterbypassEnumCanfd_filter_bypass_0 enable CANFD filter
	RegisterGpr2FieldCanfdfilterbypassEnumCanfd_filter_bypass_0 RegisterGpr2FieldCanfd_filter_bypassEnumType = false

	// RegisterGpr2FieldCanfdfilterbypassEnumCanfd_filter_bypass_1 disable CANFD filter
	RegisterGpr2FieldCanfdfilterbypassEnumCanfd_filter_bypass_1 RegisterGpr2FieldCanfd_filter_bypassEnumType = true

	RegisterGpr2FieldCanfdfilterbypassShift = 6
	RegisterGpr2FieldCanfdfilterbypassMask  = 0x40
)

// GetCanfdfilterbypass Disable CANFD filter
func (r *RegisterGpr2Type) GetCanfdfilterbypass() RegisterGpr2FieldCanfd_filter_bypassEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldCanfdfilterbypassMask) != 0
}

// SetCanfdfilterbypass Disable CANFD filter
func (r *RegisterGpr2Type) SetCanfdfilterbypass(value RegisterGpr2FieldCanfd_filter_bypassEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldCanfdfilterbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldCanfdfilterbypassMask)
	}
}

type RegisterGpr2FieldL2_mem_en_powersavingEnumType bool

const (
	// RegisterGpr2FieldL2memenpowersavingEnumL2_mem_en_powersaving_0 none memory power saving features enabled, SHUTDOWN/DEEPSLEEP/LIGHTSLEEP will have no effect
	RegisterGpr2FieldL2memenpowersavingEnumL2_mem_en_powersaving_0 RegisterGpr2FieldL2_mem_en_powersavingEnumType = false

	// RegisterGpr2FieldL2memenpowersavingEnumL2_mem_en_powersaving_1 memory power saving features enabled, set SHUTDOWN/DEEPSLEEP/LIGHTSLEEP (priority high to low) to enable power saving levels
	RegisterGpr2FieldL2memenpowersavingEnumL2_mem_en_powersaving_1 RegisterGpr2FieldL2_mem_en_powersavingEnumType = true

	RegisterGpr2FieldL2memenpowersavingShift = 12
	RegisterGpr2FieldL2memenpowersavingMask  = 0x1000
)

// GetL2memenpowersaving enable power saving features on L2 memory
func (r *RegisterGpr2Type) GetL2memenpowersaving() RegisterGpr2FieldL2_mem_en_powersavingEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldL2memenpowersavingMask) != 0
}

// SetL2memenpowersaving enable power saving features on L2 memory
func (r *RegisterGpr2Type) SetL2memenpowersaving(value RegisterGpr2FieldL2_mem_en_powersavingEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldL2memenpowersavingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldL2memenpowersavingMask)
	}
}

type RegisterGpr2FieldRam_auto_clk_gating_enEnumType bool

const (
	// RegisterGpr2FieldRamautoclkgatingenEnumRam_auto_clk_gating_en_0 disable automatically gate off RAM clock
	RegisterGpr2FieldRamautoclkgatingenEnumRam_auto_clk_gating_en_0 RegisterGpr2FieldRam_auto_clk_gating_enEnumType = false

	// RegisterGpr2FieldRamautoclkgatingenEnumRam_auto_clk_gating_en_1 enable automatically gate off RAM clock
	RegisterGpr2FieldRamautoclkgatingenEnumRam_auto_clk_gating_en_1 RegisterGpr2FieldRam_auto_clk_gating_enEnumType = true

	RegisterGpr2FieldRamautoclkgatingenShift = 13
	RegisterGpr2FieldRamautoclkgatingenMask  = 0x2000
)

// GetRamautoclkgatingen Automatically gate off RAM clock when RAM is not accessed.
func (r *RegisterGpr2Type) GetRamautoclkgatingen() RegisterGpr2FieldRam_auto_clk_gating_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldRamautoclkgatingenMask) != 0
}

// SetRamautoclkgatingen Automatically gate off RAM clock when RAM is not accessed.
func (r *RegisterGpr2Type) SetRamautoclkgatingen(value RegisterGpr2FieldRam_auto_clk_gating_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldRamautoclkgatingenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldRamautoclkgatingenMask)
	}
}

type RegisterGpr2FieldL2_mem_deepsleepEnumType bool

const (
	// RegisterGpr2FieldL2memdeepsleepEnumL2_mem_deepsleep_0 no force sleep control supported, memory deep sleep mode only entered when whole system in stop mode
	RegisterGpr2FieldL2memdeepsleepEnumL2_mem_deepsleep_0 RegisterGpr2FieldL2_mem_deepsleepEnumType = false

	// RegisterGpr2FieldL2memdeepsleepEnumL2_mem_deepsleep_1 force memory into deep sleep mode
	RegisterGpr2FieldL2memdeepsleepEnumL2_mem_deepsleep_1 RegisterGpr2FieldL2_mem_deepsleepEnumType = true

	RegisterGpr2FieldL2memdeepsleepShift = 14
	RegisterGpr2FieldL2memdeepsleepMask  = 0x4000
)

// GetL2memdeepsleep control how memory enter Deep Sleep mode (shutdown periphery power, but maintain memory contents, outputs of memory are pulled low)
func (r *RegisterGpr2Type) GetL2memdeepsleep() RegisterGpr2FieldL2_mem_deepsleepEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldL2memdeepsleepMask) != 0
}

// SetL2memdeepsleep control how memory enter Deep Sleep mode (shutdown periphery power, but maintain memory contents, outputs of memory are pulled low)
func (r *RegisterGpr2Type) SetL2memdeepsleep(value RegisterGpr2FieldL2_mem_deepsleepEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldL2memdeepsleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldL2memdeepsleepMask)
	}
}

type RegisterGpr2FieldMqs_clk_divEnumType uint8

const (
	// RegisterGpr2FieldMqsclkdivEnumDivide_1 mclk frequency = 1/1 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_1 RegisterGpr2FieldMqs_clk_divEnumType = 0x0

	// RegisterGpr2FieldMqsclkdivEnumDivide_2 mclk frequency = 1/2 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_2 RegisterGpr2FieldMqs_clk_divEnumType = 0x1

	// RegisterGpr2FieldMqsclkdivEnumDivide_3 mclk frequency = 1/3 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_3 RegisterGpr2FieldMqs_clk_divEnumType = 0x2

	// RegisterGpr2FieldMqsclkdivEnumDivide_4 mclk frequency = 1/4 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_4 RegisterGpr2FieldMqs_clk_divEnumType = 0x3

	// RegisterGpr2FieldMqsclkdivEnumDivide_5 mclk frequency = 1/5 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_5 RegisterGpr2FieldMqs_clk_divEnumType = 0x4

	// RegisterGpr2FieldMqsclkdivEnumDivide_6 mclk frequency = 1/6 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_6 RegisterGpr2FieldMqs_clk_divEnumType = 0x5

	// RegisterGpr2FieldMqsclkdivEnumDivide_7 mclk frequency = 1/7 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_7 RegisterGpr2FieldMqs_clk_divEnumType = 0x6

	// RegisterGpr2FieldMqsclkdivEnumDivide_8 mclk frequency = 1/8 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_8 RegisterGpr2FieldMqs_clk_divEnumType = 0x7

	// RegisterGpr2FieldMqsclkdivEnumDivide_9 mclk frequency = 1/9 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_9 RegisterGpr2FieldMqs_clk_divEnumType = 0x8

	// RegisterGpr2FieldMqsclkdivEnumDivide_10 mclk frequency = 1/10 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_10 RegisterGpr2FieldMqs_clk_divEnumType = 0x9

	// RegisterGpr2FieldMqsclkdivEnumDivide_11 mclk frequency = 1/11 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_11 RegisterGpr2FieldMqs_clk_divEnumType = 0xa

	// RegisterGpr2FieldMqsclkdivEnumDivide_12 mclk frequency = 1/12 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_12 RegisterGpr2FieldMqs_clk_divEnumType = 0xb

	// RegisterGpr2FieldMqsclkdivEnumDivide_13 mclk frequency = 1/13 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_13 RegisterGpr2FieldMqs_clk_divEnumType = 0xc

	// RegisterGpr2FieldMqsclkdivEnumDivide_14 mclk frequency = 1/14 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_14 RegisterGpr2FieldMqs_clk_divEnumType = 0xd

	// RegisterGpr2FieldMqsclkdivEnumDivide_15 mclk frequency = 1/15 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_15 RegisterGpr2FieldMqs_clk_divEnumType = 0xe

	// RegisterGpr2FieldMqsclkdivEnumDivide_16 mclk frequency = 1/16 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_16 RegisterGpr2FieldMqs_clk_divEnumType = 0xf

	// RegisterGpr2FieldMqsclkdivEnumDivide_17 mclk frequency = 1/17 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_17 RegisterGpr2FieldMqs_clk_divEnumType = 0x10

	// RegisterGpr2FieldMqsclkdivEnumDivide_18 mclk frequency = 1/18 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_18 RegisterGpr2FieldMqs_clk_divEnumType = 0x11

	// RegisterGpr2FieldMqsclkdivEnumDivide_19 mclk frequency = 1/19 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_19 RegisterGpr2FieldMqs_clk_divEnumType = 0x12

	// RegisterGpr2FieldMqsclkdivEnumDivide_20 mclk frequency = 1/20 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_20 RegisterGpr2FieldMqs_clk_divEnumType = 0x13

	// RegisterGpr2FieldMqsclkdivEnumDivide_21 mclk frequency = 1/21 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_21 RegisterGpr2FieldMqs_clk_divEnumType = 0x14

	// RegisterGpr2FieldMqsclkdivEnumDivide_22 mclk frequency = 1/22 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_22 RegisterGpr2FieldMqs_clk_divEnumType = 0x15

	// RegisterGpr2FieldMqsclkdivEnumDivide_23 mclk frequency = 1/23 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_23 RegisterGpr2FieldMqs_clk_divEnumType = 0x16

	// RegisterGpr2FieldMqsclkdivEnumDivide_24 mclk frequency = 1/24 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_24 RegisterGpr2FieldMqs_clk_divEnumType = 0x17

	// RegisterGpr2FieldMqsclkdivEnumDivide_25 mclk frequency = 1/25 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_25 RegisterGpr2FieldMqs_clk_divEnumType = 0x18

	// RegisterGpr2FieldMqsclkdivEnumDivide_26 mclk frequency = 1/26 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_26 RegisterGpr2FieldMqs_clk_divEnumType = 0x19

	// RegisterGpr2FieldMqsclkdivEnumDivide_27 mclk frequency = 1/27 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_27 RegisterGpr2FieldMqs_clk_divEnumType = 0x1a

	// RegisterGpr2FieldMqsclkdivEnumDivide_28 mclk frequency = 1/28 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_28 RegisterGpr2FieldMqs_clk_divEnumType = 0x1b

	// RegisterGpr2FieldMqsclkdivEnumDivide_29 mclk frequency = 1/29 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_29 RegisterGpr2FieldMqs_clk_divEnumType = 0x1c

	// RegisterGpr2FieldMqsclkdivEnumDivide_30 mclk frequency = 1/30 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_30 RegisterGpr2FieldMqs_clk_divEnumType = 0x1d

	// RegisterGpr2FieldMqsclkdivEnumDivide_31 mclk frequency = 1/31 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_31 RegisterGpr2FieldMqs_clk_divEnumType = 0x1e

	// RegisterGpr2FieldMqsclkdivEnumDivide_32 mclk frequency = 1/32 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_32 RegisterGpr2FieldMqs_clk_divEnumType = 0x1f

	// RegisterGpr2FieldMqsclkdivEnumDivide_33 mclk frequency = 1/33 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_33 RegisterGpr2FieldMqs_clk_divEnumType = 0x20

	// RegisterGpr2FieldMqsclkdivEnumDivide_34 mclk frequency = 1/34 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_34 RegisterGpr2FieldMqs_clk_divEnumType = 0x21

	// RegisterGpr2FieldMqsclkdivEnumDivide_35 mclk frequency = 1/35 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_35 RegisterGpr2FieldMqs_clk_divEnumType = 0x22

	// RegisterGpr2FieldMqsclkdivEnumDivide_36 mclk frequency = 1/36 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_36 RegisterGpr2FieldMqs_clk_divEnumType = 0x23

	// RegisterGpr2FieldMqsclkdivEnumDivide_37 mclk frequency = 1/37 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_37 RegisterGpr2FieldMqs_clk_divEnumType = 0x24

	// RegisterGpr2FieldMqsclkdivEnumDivide_38 mclk frequency = 1/38 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_38 RegisterGpr2FieldMqs_clk_divEnumType = 0x25

	// RegisterGpr2FieldMqsclkdivEnumDivide_39 mclk frequency = 1/39 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_39 RegisterGpr2FieldMqs_clk_divEnumType = 0x26

	// RegisterGpr2FieldMqsclkdivEnumDivide_40 mclk frequency = 1/40 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_40 RegisterGpr2FieldMqs_clk_divEnumType = 0x27

	// RegisterGpr2FieldMqsclkdivEnumDivide_41 mclk frequency = 1/41 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_41 RegisterGpr2FieldMqs_clk_divEnumType = 0x28

	// RegisterGpr2FieldMqsclkdivEnumDivide_42 mclk frequency = 1/42 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_42 RegisterGpr2FieldMqs_clk_divEnumType = 0x29

	// RegisterGpr2FieldMqsclkdivEnumDivide_43 mclk frequency = 1/43 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_43 RegisterGpr2FieldMqs_clk_divEnumType = 0x2a

	// RegisterGpr2FieldMqsclkdivEnumDivide_44 mclk frequency = 1/44 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_44 RegisterGpr2FieldMqs_clk_divEnumType = 0x2b

	// RegisterGpr2FieldMqsclkdivEnumDivide_45 mclk frequency = 1/45 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_45 RegisterGpr2FieldMqs_clk_divEnumType = 0x2c

	// RegisterGpr2FieldMqsclkdivEnumDivide_46 mclk frequency = 1/46 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_46 RegisterGpr2FieldMqs_clk_divEnumType = 0x2d

	// RegisterGpr2FieldMqsclkdivEnumDivide_47 mclk frequency = 1/47 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_47 RegisterGpr2FieldMqs_clk_divEnumType = 0x2e

	// RegisterGpr2FieldMqsclkdivEnumDivide_48 mclk frequency = 1/48 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_48 RegisterGpr2FieldMqs_clk_divEnumType = 0x2f

	// RegisterGpr2FieldMqsclkdivEnumDivide_49 mclk frequency = 1/49 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_49 RegisterGpr2FieldMqs_clk_divEnumType = 0x30

	// RegisterGpr2FieldMqsclkdivEnumDivide_50 mclk frequency = 1/50 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_50 RegisterGpr2FieldMqs_clk_divEnumType = 0x31

	// RegisterGpr2FieldMqsclkdivEnumDivide_51 mclk frequency = 1/51 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_51 RegisterGpr2FieldMqs_clk_divEnumType = 0x32

	// RegisterGpr2FieldMqsclkdivEnumDivide_52 mclk frequency = 1/52 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_52 RegisterGpr2FieldMqs_clk_divEnumType = 0x33

	// RegisterGpr2FieldMqsclkdivEnumDivide_53 mclk frequency = 1/53 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_53 RegisterGpr2FieldMqs_clk_divEnumType = 0x34

	// RegisterGpr2FieldMqsclkdivEnumDivide_54 mclk frequency = 1/54 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_54 RegisterGpr2FieldMqs_clk_divEnumType = 0x35

	// RegisterGpr2FieldMqsclkdivEnumDivide_55 mclk frequency = 1/55 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_55 RegisterGpr2FieldMqs_clk_divEnumType = 0x36

	// RegisterGpr2FieldMqsclkdivEnumDivide_56 mclk frequency = 1/56 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_56 RegisterGpr2FieldMqs_clk_divEnumType = 0x37

	// RegisterGpr2FieldMqsclkdivEnumDivide_57 mclk frequency = 1/57 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_57 RegisterGpr2FieldMqs_clk_divEnumType = 0x38

	// RegisterGpr2FieldMqsclkdivEnumDivide_58 mclk frequency = 1/58 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_58 RegisterGpr2FieldMqs_clk_divEnumType = 0x39

	// RegisterGpr2FieldMqsclkdivEnumDivide_59 mclk frequency = 1/59 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_59 RegisterGpr2FieldMqs_clk_divEnumType = 0x3a

	// RegisterGpr2FieldMqsclkdivEnumDivide_60 mclk frequency = 1/60 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_60 RegisterGpr2FieldMqs_clk_divEnumType = 0x3b

	// RegisterGpr2FieldMqsclkdivEnumDivide_61 mclk frequency = 1/61 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_61 RegisterGpr2FieldMqs_clk_divEnumType = 0x3c

	// RegisterGpr2FieldMqsclkdivEnumDivide_62 mclk frequency = 1/62 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_62 RegisterGpr2FieldMqs_clk_divEnumType = 0x3d

	// RegisterGpr2FieldMqsclkdivEnumDivide_63 mclk frequency = 1/63 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_63 RegisterGpr2FieldMqs_clk_divEnumType = 0x3e

	// RegisterGpr2FieldMqsclkdivEnumDivide_64 mclk frequency = 1/64 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_64 RegisterGpr2FieldMqs_clk_divEnumType = 0x3f

	// RegisterGpr2FieldMqsclkdivEnumDivide_65 mclk frequency = 1/65 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_65 RegisterGpr2FieldMqs_clk_divEnumType = 0x40

	// RegisterGpr2FieldMqsclkdivEnumDivide_66 mclk frequency = 1/66 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_66 RegisterGpr2FieldMqs_clk_divEnumType = 0x41

	// RegisterGpr2FieldMqsclkdivEnumDivide_67 mclk frequency = 1/67 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_67 RegisterGpr2FieldMqs_clk_divEnumType = 0x42

	// RegisterGpr2FieldMqsclkdivEnumDivide_68 mclk frequency = 1/68 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_68 RegisterGpr2FieldMqs_clk_divEnumType = 0x43

	// RegisterGpr2FieldMqsclkdivEnumDivide_69 mclk frequency = 1/69 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_69 RegisterGpr2FieldMqs_clk_divEnumType = 0x44

	// RegisterGpr2FieldMqsclkdivEnumDivide_70 mclk frequency = 1/70 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_70 RegisterGpr2FieldMqs_clk_divEnumType = 0x45

	// RegisterGpr2FieldMqsclkdivEnumDivide_71 mclk frequency = 1/71 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_71 RegisterGpr2FieldMqs_clk_divEnumType = 0x46

	// RegisterGpr2FieldMqsclkdivEnumDivide_72 mclk frequency = 1/72 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_72 RegisterGpr2FieldMqs_clk_divEnumType = 0x47

	// RegisterGpr2FieldMqsclkdivEnumDivide_73 mclk frequency = 1/73 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_73 RegisterGpr2FieldMqs_clk_divEnumType = 0x48

	// RegisterGpr2FieldMqsclkdivEnumDivide_74 mclk frequency = 1/74 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_74 RegisterGpr2FieldMqs_clk_divEnumType = 0x49

	// RegisterGpr2FieldMqsclkdivEnumDivide_75 mclk frequency = 1/75 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_75 RegisterGpr2FieldMqs_clk_divEnumType = 0x4a

	// RegisterGpr2FieldMqsclkdivEnumDivide_76 mclk frequency = 1/76 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_76 RegisterGpr2FieldMqs_clk_divEnumType = 0x4b

	// RegisterGpr2FieldMqsclkdivEnumDivide_77 mclk frequency = 1/77 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_77 RegisterGpr2FieldMqs_clk_divEnumType = 0x4c

	// RegisterGpr2FieldMqsclkdivEnumDivide_78 mclk frequency = 1/78 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_78 RegisterGpr2FieldMqs_clk_divEnumType = 0x4d

	// RegisterGpr2FieldMqsclkdivEnumDivide_79 mclk frequency = 1/79 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_79 RegisterGpr2FieldMqs_clk_divEnumType = 0x4e

	// RegisterGpr2FieldMqsclkdivEnumDivide_80 mclk frequency = 1/80 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_80 RegisterGpr2FieldMqs_clk_divEnumType = 0x4f

	// RegisterGpr2FieldMqsclkdivEnumDivide_81 mclk frequency = 1/81 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_81 RegisterGpr2FieldMqs_clk_divEnumType = 0x50

	// RegisterGpr2FieldMqsclkdivEnumDivide_82 mclk frequency = 1/82 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_82 RegisterGpr2FieldMqs_clk_divEnumType = 0x51

	// RegisterGpr2FieldMqsclkdivEnumDivide_83 mclk frequency = 1/83 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_83 RegisterGpr2FieldMqs_clk_divEnumType = 0x52

	// RegisterGpr2FieldMqsclkdivEnumDivide_84 mclk frequency = 1/84 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_84 RegisterGpr2FieldMqs_clk_divEnumType = 0x53

	// RegisterGpr2FieldMqsclkdivEnumDivide_85 mclk frequency = 1/85 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_85 RegisterGpr2FieldMqs_clk_divEnumType = 0x54

	// RegisterGpr2FieldMqsclkdivEnumDivide_86 mclk frequency = 1/86 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_86 RegisterGpr2FieldMqs_clk_divEnumType = 0x55

	// RegisterGpr2FieldMqsclkdivEnumDivide_87 mclk frequency = 1/87 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_87 RegisterGpr2FieldMqs_clk_divEnumType = 0x56

	// RegisterGpr2FieldMqsclkdivEnumDivide_88 mclk frequency = 1/88 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_88 RegisterGpr2FieldMqs_clk_divEnumType = 0x57

	// RegisterGpr2FieldMqsclkdivEnumDivide_89 mclk frequency = 1/89 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_89 RegisterGpr2FieldMqs_clk_divEnumType = 0x58

	// RegisterGpr2FieldMqsclkdivEnumDivide_90 mclk frequency = 1/90 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_90 RegisterGpr2FieldMqs_clk_divEnumType = 0x59

	// RegisterGpr2FieldMqsclkdivEnumDivide_91 mclk frequency = 1/91 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_91 RegisterGpr2FieldMqs_clk_divEnumType = 0x5a

	// RegisterGpr2FieldMqsclkdivEnumDivide_92 mclk frequency = 1/92 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_92 RegisterGpr2FieldMqs_clk_divEnumType = 0x5b

	// RegisterGpr2FieldMqsclkdivEnumDivide_93 mclk frequency = 1/93 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_93 RegisterGpr2FieldMqs_clk_divEnumType = 0x5c

	// RegisterGpr2FieldMqsclkdivEnumDivide_94 mclk frequency = 1/94 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_94 RegisterGpr2FieldMqs_clk_divEnumType = 0x5d

	// RegisterGpr2FieldMqsclkdivEnumDivide_95 mclk frequency = 1/95 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_95 RegisterGpr2FieldMqs_clk_divEnumType = 0x5e

	// RegisterGpr2FieldMqsclkdivEnumDivide_96 mclk frequency = 1/96 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_96 RegisterGpr2FieldMqs_clk_divEnumType = 0x5f

	// RegisterGpr2FieldMqsclkdivEnumDivide_97 mclk frequency = 1/97 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_97 RegisterGpr2FieldMqs_clk_divEnumType = 0x60

	// RegisterGpr2FieldMqsclkdivEnumDivide_98 mclk frequency = 1/98 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_98 RegisterGpr2FieldMqs_clk_divEnumType = 0x61

	// RegisterGpr2FieldMqsclkdivEnumDivide_99 mclk frequency = 1/99 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_99 RegisterGpr2FieldMqs_clk_divEnumType = 0x62

	// RegisterGpr2FieldMqsclkdivEnumDivide_100 mclk frequency = 1/100 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_100 RegisterGpr2FieldMqs_clk_divEnumType = 0x63

	// RegisterGpr2FieldMqsclkdivEnumDivide_101 mclk frequency = 1/101 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_101 RegisterGpr2FieldMqs_clk_divEnumType = 0x64

	// RegisterGpr2FieldMqsclkdivEnumDivide_102 mclk frequency = 1/102 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_102 RegisterGpr2FieldMqs_clk_divEnumType = 0x65

	// RegisterGpr2FieldMqsclkdivEnumDivide_103 mclk frequency = 1/103 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_103 RegisterGpr2FieldMqs_clk_divEnumType = 0x66

	// RegisterGpr2FieldMqsclkdivEnumDivide_104 mclk frequency = 1/104 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_104 RegisterGpr2FieldMqs_clk_divEnumType = 0x67

	// RegisterGpr2FieldMqsclkdivEnumDivide_105 mclk frequency = 1/105 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_105 RegisterGpr2FieldMqs_clk_divEnumType = 0x68

	// RegisterGpr2FieldMqsclkdivEnumDivide_106 mclk frequency = 1/106 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_106 RegisterGpr2FieldMqs_clk_divEnumType = 0x69

	// RegisterGpr2FieldMqsclkdivEnumDivide_107 mclk frequency = 1/107 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_107 RegisterGpr2FieldMqs_clk_divEnumType = 0x6a

	// RegisterGpr2FieldMqsclkdivEnumDivide_108 mclk frequency = 1/108 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_108 RegisterGpr2FieldMqs_clk_divEnumType = 0x6b

	// RegisterGpr2FieldMqsclkdivEnumDivide_109 mclk frequency = 1/109 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_109 RegisterGpr2FieldMqs_clk_divEnumType = 0x6c

	// RegisterGpr2FieldMqsclkdivEnumDivide_110 mclk frequency = 1/110 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_110 RegisterGpr2FieldMqs_clk_divEnumType = 0x6d

	// RegisterGpr2FieldMqsclkdivEnumDivide_111 mclk frequency = 1/111 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_111 RegisterGpr2FieldMqs_clk_divEnumType = 0x6e

	// RegisterGpr2FieldMqsclkdivEnumDivide_112 mclk frequency = 1/112 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_112 RegisterGpr2FieldMqs_clk_divEnumType = 0x6f

	// RegisterGpr2FieldMqsclkdivEnumDivide_113 mclk frequency = 1/113 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_113 RegisterGpr2FieldMqs_clk_divEnumType = 0x70

	// RegisterGpr2FieldMqsclkdivEnumDivide_114 mclk frequency = 1/114 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_114 RegisterGpr2FieldMqs_clk_divEnumType = 0x71

	// RegisterGpr2FieldMqsclkdivEnumDivide_115 mclk frequency = 1/115 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_115 RegisterGpr2FieldMqs_clk_divEnumType = 0x72

	// RegisterGpr2FieldMqsclkdivEnumDivide_116 mclk frequency = 1/116 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_116 RegisterGpr2FieldMqs_clk_divEnumType = 0x73

	// RegisterGpr2FieldMqsclkdivEnumDivide_117 mclk frequency = 1/117 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_117 RegisterGpr2FieldMqs_clk_divEnumType = 0x74

	// RegisterGpr2FieldMqsclkdivEnumDivide_118 mclk frequency = 1/118 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_118 RegisterGpr2FieldMqs_clk_divEnumType = 0x75

	// RegisterGpr2FieldMqsclkdivEnumDivide_119 mclk frequency = 1/119 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_119 RegisterGpr2FieldMqs_clk_divEnumType = 0x76

	// RegisterGpr2FieldMqsclkdivEnumDivide_120 mclk frequency = 1/120 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_120 RegisterGpr2FieldMqs_clk_divEnumType = 0x77

	// RegisterGpr2FieldMqsclkdivEnumDivide_121 mclk frequency = 1/121 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_121 RegisterGpr2FieldMqs_clk_divEnumType = 0x78

	// RegisterGpr2FieldMqsclkdivEnumDivide_122 mclk frequency = 1/122 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_122 RegisterGpr2FieldMqs_clk_divEnumType = 0x79

	// RegisterGpr2FieldMqsclkdivEnumDivide_123 mclk frequency = 1/123 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_123 RegisterGpr2FieldMqs_clk_divEnumType = 0x7a

	// RegisterGpr2FieldMqsclkdivEnumDivide_124 mclk frequency = 1/124 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_124 RegisterGpr2FieldMqs_clk_divEnumType = 0x7b

	// RegisterGpr2FieldMqsclkdivEnumDivide_125 mclk frequency = 1/125 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_125 RegisterGpr2FieldMqs_clk_divEnumType = 0x7c

	// RegisterGpr2FieldMqsclkdivEnumDivide_126 mclk frequency = 1/126 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_126 RegisterGpr2FieldMqs_clk_divEnumType = 0x7d

	// RegisterGpr2FieldMqsclkdivEnumDivide_127 mclk frequency = 1/127 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_127 RegisterGpr2FieldMqs_clk_divEnumType = 0x7e

	// RegisterGpr2FieldMqsclkdivEnumDivide_128 mclk frequency = 1/128 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_128 RegisterGpr2FieldMqs_clk_divEnumType = 0x7f

	// RegisterGpr2FieldMqsclkdivEnumDivide_129 mclk frequency = 1/129 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_129 RegisterGpr2FieldMqs_clk_divEnumType = 0x80

	// RegisterGpr2FieldMqsclkdivEnumDivide_130 mclk frequency = 1/130 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_130 RegisterGpr2FieldMqs_clk_divEnumType = 0x81

	// RegisterGpr2FieldMqsclkdivEnumDivide_131 mclk frequency = 1/131 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_131 RegisterGpr2FieldMqs_clk_divEnumType = 0x82

	// RegisterGpr2FieldMqsclkdivEnumDivide_132 mclk frequency = 1/132 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_132 RegisterGpr2FieldMqs_clk_divEnumType = 0x83

	// RegisterGpr2FieldMqsclkdivEnumDivide_133 mclk frequency = 1/133 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_133 RegisterGpr2FieldMqs_clk_divEnumType = 0x84

	// RegisterGpr2FieldMqsclkdivEnumDivide_134 mclk frequency = 1/134 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_134 RegisterGpr2FieldMqs_clk_divEnumType = 0x85

	// RegisterGpr2FieldMqsclkdivEnumDivide_135 mclk frequency = 1/135 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_135 RegisterGpr2FieldMqs_clk_divEnumType = 0x86

	// RegisterGpr2FieldMqsclkdivEnumDivide_136 mclk frequency = 1/136 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_136 RegisterGpr2FieldMqs_clk_divEnumType = 0x87

	// RegisterGpr2FieldMqsclkdivEnumDivide_137 mclk frequency = 1/137 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_137 RegisterGpr2FieldMqs_clk_divEnumType = 0x88

	// RegisterGpr2FieldMqsclkdivEnumDivide_138 mclk frequency = 1/138 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_138 RegisterGpr2FieldMqs_clk_divEnumType = 0x89

	// RegisterGpr2FieldMqsclkdivEnumDivide_139 mclk frequency = 1/139 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_139 RegisterGpr2FieldMqs_clk_divEnumType = 0x8a

	// RegisterGpr2FieldMqsclkdivEnumDivide_140 mclk frequency = 1/140 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_140 RegisterGpr2FieldMqs_clk_divEnumType = 0x8b

	// RegisterGpr2FieldMqsclkdivEnumDivide_141 mclk frequency = 1/141 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_141 RegisterGpr2FieldMqs_clk_divEnumType = 0x8c

	// RegisterGpr2FieldMqsclkdivEnumDivide_142 mclk frequency = 1/142 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_142 RegisterGpr2FieldMqs_clk_divEnumType = 0x8d

	// RegisterGpr2FieldMqsclkdivEnumDivide_143 mclk frequency = 1/143 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_143 RegisterGpr2FieldMqs_clk_divEnumType = 0x8e

	// RegisterGpr2FieldMqsclkdivEnumDivide_144 mclk frequency = 1/144 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_144 RegisterGpr2FieldMqs_clk_divEnumType = 0x8f

	// RegisterGpr2FieldMqsclkdivEnumDivide_145 mclk frequency = 1/145 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_145 RegisterGpr2FieldMqs_clk_divEnumType = 0x90

	// RegisterGpr2FieldMqsclkdivEnumDivide_146 mclk frequency = 1/146 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_146 RegisterGpr2FieldMqs_clk_divEnumType = 0x91

	// RegisterGpr2FieldMqsclkdivEnumDivide_147 mclk frequency = 1/147 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_147 RegisterGpr2FieldMqs_clk_divEnumType = 0x92

	// RegisterGpr2FieldMqsclkdivEnumDivide_148 mclk frequency = 1/148 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_148 RegisterGpr2FieldMqs_clk_divEnumType = 0x93

	// RegisterGpr2FieldMqsclkdivEnumDivide_149 mclk frequency = 1/149 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_149 RegisterGpr2FieldMqs_clk_divEnumType = 0x94

	// RegisterGpr2FieldMqsclkdivEnumDivide_150 mclk frequency = 1/150 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_150 RegisterGpr2FieldMqs_clk_divEnumType = 0x95

	// RegisterGpr2FieldMqsclkdivEnumDivide_151 mclk frequency = 1/151 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_151 RegisterGpr2FieldMqs_clk_divEnumType = 0x96

	// RegisterGpr2FieldMqsclkdivEnumDivide_152 mclk frequency = 1/152 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_152 RegisterGpr2FieldMqs_clk_divEnumType = 0x97

	// RegisterGpr2FieldMqsclkdivEnumDivide_153 mclk frequency = 1/153 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_153 RegisterGpr2FieldMqs_clk_divEnumType = 0x98

	// RegisterGpr2FieldMqsclkdivEnumDivide_154 mclk frequency = 1/154 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_154 RegisterGpr2FieldMqs_clk_divEnumType = 0x99

	// RegisterGpr2FieldMqsclkdivEnumDivide_155 mclk frequency = 1/155 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_155 RegisterGpr2FieldMqs_clk_divEnumType = 0x9a

	// RegisterGpr2FieldMqsclkdivEnumDivide_156 mclk frequency = 1/156 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_156 RegisterGpr2FieldMqs_clk_divEnumType = 0x9b

	// RegisterGpr2FieldMqsclkdivEnumDivide_157 mclk frequency = 1/157 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_157 RegisterGpr2FieldMqs_clk_divEnumType = 0x9c

	// RegisterGpr2FieldMqsclkdivEnumDivide_158 mclk frequency = 1/158 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_158 RegisterGpr2FieldMqs_clk_divEnumType = 0x9d

	// RegisterGpr2FieldMqsclkdivEnumDivide_159 mclk frequency = 1/159 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_159 RegisterGpr2FieldMqs_clk_divEnumType = 0x9e

	// RegisterGpr2FieldMqsclkdivEnumDivide_160 mclk frequency = 1/160 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_160 RegisterGpr2FieldMqs_clk_divEnumType = 0x9f

	// RegisterGpr2FieldMqsclkdivEnumDivide_161 mclk frequency = 1/161 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_161 RegisterGpr2FieldMqs_clk_divEnumType = 0xa0

	// RegisterGpr2FieldMqsclkdivEnumDivide_162 mclk frequency = 1/162 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_162 RegisterGpr2FieldMqs_clk_divEnumType = 0xa1

	// RegisterGpr2FieldMqsclkdivEnumDivide_163 mclk frequency = 1/163 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_163 RegisterGpr2FieldMqs_clk_divEnumType = 0xa2

	// RegisterGpr2FieldMqsclkdivEnumDivide_164 mclk frequency = 1/164 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_164 RegisterGpr2FieldMqs_clk_divEnumType = 0xa3

	// RegisterGpr2FieldMqsclkdivEnumDivide_165 mclk frequency = 1/165 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_165 RegisterGpr2FieldMqs_clk_divEnumType = 0xa4

	// RegisterGpr2FieldMqsclkdivEnumDivide_166 mclk frequency = 1/166 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_166 RegisterGpr2FieldMqs_clk_divEnumType = 0xa5

	// RegisterGpr2FieldMqsclkdivEnumDivide_167 mclk frequency = 1/167 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_167 RegisterGpr2FieldMqs_clk_divEnumType = 0xa6

	// RegisterGpr2FieldMqsclkdivEnumDivide_168 mclk frequency = 1/168 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_168 RegisterGpr2FieldMqs_clk_divEnumType = 0xa7

	// RegisterGpr2FieldMqsclkdivEnumDivide_169 mclk frequency = 1/169 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_169 RegisterGpr2FieldMqs_clk_divEnumType = 0xa8

	// RegisterGpr2FieldMqsclkdivEnumDivide_170 mclk frequency = 1/170 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_170 RegisterGpr2FieldMqs_clk_divEnumType = 0xa9

	// RegisterGpr2FieldMqsclkdivEnumDivide_171 mclk frequency = 1/171 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_171 RegisterGpr2FieldMqs_clk_divEnumType = 0xaa

	// RegisterGpr2FieldMqsclkdivEnumDivide_172 mclk frequency = 1/172 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_172 RegisterGpr2FieldMqs_clk_divEnumType = 0xab

	// RegisterGpr2FieldMqsclkdivEnumDivide_173 mclk frequency = 1/173 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_173 RegisterGpr2FieldMqs_clk_divEnumType = 0xac

	// RegisterGpr2FieldMqsclkdivEnumDivide_174 mclk frequency = 1/174 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_174 RegisterGpr2FieldMqs_clk_divEnumType = 0xad

	// RegisterGpr2FieldMqsclkdivEnumDivide_175 mclk frequency = 1/175 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_175 RegisterGpr2FieldMqs_clk_divEnumType = 0xae

	// RegisterGpr2FieldMqsclkdivEnumDivide_176 mclk frequency = 1/176 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_176 RegisterGpr2FieldMqs_clk_divEnumType = 0xaf

	// RegisterGpr2FieldMqsclkdivEnumDivide_177 mclk frequency = 1/177 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_177 RegisterGpr2FieldMqs_clk_divEnumType = 0xb0

	// RegisterGpr2FieldMqsclkdivEnumDivide_178 mclk frequency = 1/178 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_178 RegisterGpr2FieldMqs_clk_divEnumType = 0xb1

	// RegisterGpr2FieldMqsclkdivEnumDivide_179 mclk frequency = 1/179 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_179 RegisterGpr2FieldMqs_clk_divEnumType = 0xb2

	// RegisterGpr2FieldMqsclkdivEnumDivide_180 mclk frequency = 1/180 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_180 RegisterGpr2FieldMqs_clk_divEnumType = 0xb3

	// RegisterGpr2FieldMqsclkdivEnumDivide_181 mclk frequency = 1/181 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_181 RegisterGpr2FieldMqs_clk_divEnumType = 0xb4

	// RegisterGpr2FieldMqsclkdivEnumDivide_182 mclk frequency = 1/182 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_182 RegisterGpr2FieldMqs_clk_divEnumType = 0xb5

	// RegisterGpr2FieldMqsclkdivEnumDivide_183 mclk frequency = 1/183 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_183 RegisterGpr2FieldMqs_clk_divEnumType = 0xb6

	// RegisterGpr2FieldMqsclkdivEnumDivide_184 mclk frequency = 1/184 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_184 RegisterGpr2FieldMqs_clk_divEnumType = 0xb7

	// RegisterGpr2FieldMqsclkdivEnumDivide_185 mclk frequency = 1/185 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_185 RegisterGpr2FieldMqs_clk_divEnumType = 0xb8

	// RegisterGpr2FieldMqsclkdivEnumDivide_186 mclk frequency = 1/186 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_186 RegisterGpr2FieldMqs_clk_divEnumType = 0xb9

	// RegisterGpr2FieldMqsclkdivEnumDivide_187 mclk frequency = 1/187 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_187 RegisterGpr2FieldMqs_clk_divEnumType = 0xba

	// RegisterGpr2FieldMqsclkdivEnumDivide_188 mclk frequency = 1/188 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_188 RegisterGpr2FieldMqs_clk_divEnumType = 0xbb

	// RegisterGpr2FieldMqsclkdivEnumDivide_189 mclk frequency = 1/189 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_189 RegisterGpr2FieldMqs_clk_divEnumType = 0xbc

	// RegisterGpr2FieldMqsclkdivEnumDivide_190 mclk frequency = 1/190 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_190 RegisterGpr2FieldMqs_clk_divEnumType = 0xbd

	// RegisterGpr2FieldMqsclkdivEnumDivide_191 mclk frequency = 1/191 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_191 RegisterGpr2FieldMqs_clk_divEnumType = 0xbe

	// RegisterGpr2FieldMqsclkdivEnumDivide_192 mclk frequency = 1/192 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_192 RegisterGpr2FieldMqs_clk_divEnumType = 0xbf

	// RegisterGpr2FieldMqsclkdivEnumDivide_193 mclk frequency = 1/193 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_193 RegisterGpr2FieldMqs_clk_divEnumType = 0xc0

	// RegisterGpr2FieldMqsclkdivEnumDivide_194 mclk frequency = 1/194 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_194 RegisterGpr2FieldMqs_clk_divEnumType = 0xc1

	// RegisterGpr2FieldMqsclkdivEnumDivide_195 mclk frequency = 1/195 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_195 RegisterGpr2FieldMqs_clk_divEnumType = 0xc2

	// RegisterGpr2FieldMqsclkdivEnumDivide_196 mclk frequency = 1/196 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_196 RegisterGpr2FieldMqs_clk_divEnumType = 0xc3

	// RegisterGpr2FieldMqsclkdivEnumDivide_197 mclk frequency = 1/197 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_197 RegisterGpr2FieldMqs_clk_divEnumType = 0xc4

	// RegisterGpr2FieldMqsclkdivEnumDivide_198 mclk frequency = 1/198 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_198 RegisterGpr2FieldMqs_clk_divEnumType = 0xc5

	// RegisterGpr2FieldMqsclkdivEnumDivide_199 mclk frequency = 1/199 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_199 RegisterGpr2FieldMqs_clk_divEnumType = 0xc6

	// RegisterGpr2FieldMqsclkdivEnumDivide_200 mclk frequency = 1/200 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_200 RegisterGpr2FieldMqs_clk_divEnumType = 0xc7

	// RegisterGpr2FieldMqsclkdivEnumDivide_201 mclk frequency = 1/201 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_201 RegisterGpr2FieldMqs_clk_divEnumType = 0xc8

	// RegisterGpr2FieldMqsclkdivEnumDivide_202 mclk frequency = 1/202 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_202 RegisterGpr2FieldMqs_clk_divEnumType = 0xc9

	// RegisterGpr2FieldMqsclkdivEnumDivide_203 mclk frequency = 1/203 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_203 RegisterGpr2FieldMqs_clk_divEnumType = 0xca

	// RegisterGpr2FieldMqsclkdivEnumDivide_204 mclk frequency = 1/204 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_204 RegisterGpr2FieldMqs_clk_divEnumType = 0xcb

	// RegisterGpr2FieldMqsclkdivEnumDivide_205 mclk frequency = 1/205 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_205 RegisterGpr2FieldMqs_clk_divEnumType = 0xcc

	// RegisterGpr2FieldMqsclkdivEnumDivide_206 mclk frequency = 1/206 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_206 RegisterGpr2FieldMqs_clk_divEnumType = 0xcd

	// RegisterGpr2FieldMqsclkdivEnumDivide_207 mclk frequency = 1/207 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_207 RegisterGpr2FieldMqs_clk_divEnumType = 0xce

	// RegisterGpr2FieldMqsclkdivEnumDivide_208 mclk frequency = 1/208 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_208 RegisterGpr2FieldMqs_clk_divEnumType = 0xcf

	// RegisterGpr2FieldMqsclkdivEnumDivide_209 mclk frequency = 1/209 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_209 RegisterGpr2FieldMqs_clk_divEnumType = 0xd0

	// RegisterGpr2FieldMqsclkdivEnumDivide_210 mclk frequency = 1/210 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_210 RegisterGpr2FieldMqs_clk_divEnumType = 0xd1

	// RegisterGpr2FieldMqsclkdivEnumDivide_211 mclk frequency = 1/211 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_211 RegisterGpr2FieldMqs_clk_divEnumType = 0xd2

	// RegisterGpr2FieldMqsclkdivEnumDivide_212 mclk frequency = 1/212 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_212 RegisterGpr2FieldMqs_clk_divEnumType = 0xd3

	// RegisterGpr2FieldMqsclkdivEnumDivide_213 mclk frequency = 1/213 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_213 RegisterGpr2FieldMqs_clk_divEnumType = 0xd4

	// RegisterGpr2FieldMqsclkdivEnumDivide_214 mclk frequency = 1/214 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_214 RegisterGpr2FieldMqs_clk_divEnumType = 0xd5

	// RegisterGpr2FieldMqsclkdivEnumDivide_215 mclk frequency = 1/215 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_215 RegisterGpr2FieldMqs_clk_divEnumType = 0xd6

	// RegisterGpr2FieldMqsclkdivEnumDivide_216 mclk frequency = 1/216 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_216 RegisterGpr2FieldMqs_clk_divEnumType = 0xd7

	// RegisterGpr2FieldMqsclkdivEnumDivide_217 mclk frequency = 1/217 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_217 RegisterGpr2FieldMqs_clk_divEnumType = 0xd8

	// RegisterGpr2FieldMqsclkdivEnumDivide_218 mclk frequency = 1/218 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_218 RegisterGpr2FieldMqs_clk_divEnumType = 0xd9

	// RegisterGpr2FieldMqsclkdivEnumDivide_219 mclk frequency = 1/219 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_219 RegisterGpr2FieldMqs_clk_divEnumType = 0xda

	// RegisterGpr2FieldMqsclkdivEnumDivide_220 mclk frequency = 1/220 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_220 RegisterGpr2FieldMqs_clk_divEnumType = 0xdb

	// RegisterGpr2FieldMqsclkdivEnumDivide_221 mclk frequency = 1/221 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_221 RegisterGpr2FieldMqs_clk_divEnumType = 0xdc

	// RegisterGpr2FieldMqsclkdivEnumDivide_222 mclk frequency = 1/222 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_222 RegisterGpr2FieldMqs_clk_divEnumType = 0xdd

	// RegisterGpr2FieldMqsclkdivEnumDivide_223 mclk frequency = 1/223 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_223 RegisterGpr2FieldMqs_clk_divEnumType = 0xde

	// RegisterGpr2FieldMqsclkdivEnumDivide_224 mclk frequency = 1/224 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_224 RegisterGpr2FieldMqs_clk_divEnumType = 0xdf

	// RegisterGpr2FieldMqsclkdivEnumDivide_225 mclk frequency = 1/225 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_225 RegisterGpr2FieldMqs_clk_divEnumType = 0xe0

	// RegisterGpr2FieldMqsclkdivEnumDivide_226 mclk frequency = 1/226 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_226 RegisterGpr2FieldMqs_clk_divEnumType = 0xe1

	// RegisterGpr2FieldMqsclkdivEnumDivide_227 mclk frequency = 1/227 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_227 RegisterGpr2FieldMqs_clk_divEnumType = 0xe2

	// RegisterGpr2FieldMqsclkdivEnumDivide_228 mclk frequency = 1/228 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_228 RegisterGpr2FieldMqs_clk_divEnumType = 0xe3

	// RegisterGpr2FieldMqsclkdivEnumDivide_229 mclk frequency = 1/229 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_229 RegisterGpr2FieldMqs_clk_divEnumType = 0xe4

	// RegisterGpr2FieldMqsclkdivEnumDivide_230 mclk frequency = 1/230 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_230 RegisterGpr2FieldMqs_clk_divEnumType = 0xe5

	// RegisterGpr2FieldMqsclkdivEnumDivide_231 mclk frequency = 1/231 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_231 RegisterGpr2FieldMqs_clk_divEnumType = 0xe6

	// RegisterGpr2FieldMqsclkdivEnumDivide_232 mclk frequency = 1/232 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_232 RegisterGpr2FieldMqs_clk_divEnumType = 0xe7

	// RegisterGpr2FieldMqsclkdivEnumDivide_233 mclk frequency = 1/233 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_233 RegisterGpr2FieldMqs_clk_divEnumType = 0xe8

	// RegisterGpr2FieldMqsclkdivEnumDivide_234 mclk frequency = 1/234 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_234 RegisterGpr2FieldMqs_clk_divEnumType = 0xe9

	// RegisterGpr2FieldMqsclkdivEnumDivide_235 mclk frequency = 1/235 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_235 RegisterGpr2FieldMqs_clk_divEnumType = 0xea

	// RegisterGpr2FieldMqsclkdivEnumDivide_236 mclk frequency = 1/236 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_236 RegisterGpr2FieldMqs_clk_divEnumType = 0xeb

	// RegisterGpr2FieldMqsclkdivEnumDivide_237 mclk frequency = 1/237 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_237 RegisterGpr2FieldMqs_clk_divEnumType = 0xec

	// RegisterGpr2FieldMqsclkdivEnumDivide_238 mclk frequency = 1/238 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_238 RegisterGpr2FieldMqs_clk_divEnumType = 0xed

	// RegisterGpr2FieldMqsclkdivEnumDivide_239 mclk frequency = 1/239 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_239 RegisterGpr2FieldMqs_clk_divEnumType = 0xee

	// RegisterGpr2FieldMqsclkdivEnumDivide_240 mclk frequency = 1/240 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_240 RegisterGpr2FieldMqs_clk_divEnumType = 0xef

	// RegisterGpr2FieldMqsclkdivEnumDivide_241 mclk frequency = 1/241 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_241 RegisterGpr2FieldMqs_clk_divEnumType = 0xf0

	// RegisterGpr2FieldMqsclkdivEnumDivide_242 mclk frequency = 1/242 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_242 RegisterGpr2FieldMqs_clk_divEnumType = 0xf1

	// RegisterGpr2FieldMqsclkdivEnumDivide_243 mclk frequency = 1/243 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_243 RegisterGpr2FieldMqs_clk_divEnumType = 0xf2

	// RegisterGpr2FieldMqsclkdivEnumDivide_244 mclk frequency = 1/244 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_244 RegisterGpr2FieldMqs_clk_divEnumType = 0xf3

	// RegisterGpr2FieldMqsclkdivEnumDivide_245 mclk frequency = 1/245 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_245 RegisterGpr2FieldMqs_clk_divEnumType = 0xf4

	// RegisterGpr2FieldMqsclkdivEnumDivide_246 mclk frequency = 1/246 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_246 RegisterGpr2FieldMqs_clk_divEnumType = 0xf5

	// RegisterGpr2FieldMqsclkdivEnumDivide_247 mclk frequency = 1/247 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_247 RegisterGpr2FieldMqs_clk_divEnumType = 0xf6

	// RegisterGpr2FieldMqsclkdivEnumDivide_248 mclk frequency = 1/248 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_248 RegisterGpr2FieldMqs_clk_divEnumType = 0xf7

	// RegisterGpr2FieldMqsclkdivEnumDivide_249 mclk frequency = 1/249 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_249 RegisterGpr2FieldMqs_clk_divEnumType = 0xf8

	// RegisterGpr2FieldMqsclkdivEnumDivide_250 mclk frequency = 1/250 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_250 RegisterGpr2FieldMqs_clk_divEnumType = 0xf9

	// RegisterGpr2FieldMqsclkdivEnumDivide_251 mclk frequency = 1/251 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_251 RegisterGpr2FieldMqs_clk_divEnumType = 0xfa

	// RegisterGpr2FieldMqsclkdivEnumDivide_252 mclk frequency = 1/252 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_252 RegisterGpr2FieldMqs_clk_divEnumType = 0xfb

	// RegisterGpr2FieldMqsclkdivEnumDivide_253 mclk frequency = 1/253 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_253 RegisterGpr2FieldMqs_clk_divEnumType = 0xfc

	// RegisterGpr2FieldMqsclkdivEnumDivide_254 mclk frequency = 1/254 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_254 RegisterGpr2FieldMqs_clk_divEnumType = 0xfd

	// RegisterGpr2FieldMqsclkdivEnumDivide_255 mclk frequency = 1/255 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_255 RegisterGpr2FieldMqs_clk_divEnumType = 0xfe

	// RegisterGpr2FieldMqsclkdivEnumDivide_256 mclk frequency = 1/256 * hmclk frequency
	RegisterGpr2FieldMqsclkdivEnumDivide_256 RegisterGpr2FieldMqs_clk_divEnumType = 0xff

	RegisterGpr2FieldMqsclkdivShift = 16
	RegisterGpr2FieldMqsclkdivMask  = 0xff0000
)

// GetMqsclkdiv Divider ratio control for mclk from hmclk. mclk frequency = 1/(n+1) * hmclk frequency.
func (r *RegisterGpr2Type) GetMqsclkdiv() RegisterGpr2FieldMqs_clk_divEnumType {
	return RegisterGpr2FieldMqs_clk_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldMqsclkdivMask) >> RegisterGpr2FieldMqsclkdivShift)
}

// SetMqsclkdiv Divider ratio control for mclk from hmclk. mclk frequency = 1/(n+1) * hmclk frequency.
func (r *RegisterGpr2Type) SetMqsclkdiv(value RegisterGpr2FieldMqs_clk_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldMqsclkdivMask)|(uint32(value)<<RegisterGpr2FieldMqsclkdivShift))
}

type RegisterGpr2FieldMqs_sw_rstEnumType bool

const (
	// RegisterGpr2FieldMqsswrstEnumMqs_sw_rst_0 Exit software reset for MQS
	RegisterGpr2FieldMqsswrstEnumMqs_sw_rst_0 RegisterGpr2FieldMqs_sw_rstEnumType = false

	// RegisterGpr2FieldMqsswrstEnumMqs_sw_rst_1 Enable software reset for MQS
	RegisterGpr2FieldMqsswrstEnumMqs_sw_rst_1 RegisterGpr2FieldMqs_sw_rstEnumType = true

	RegisterGpr2FieldMqsswrstShift = 24
	RegisterGpr2FieldMqsswrstMask  = 0x1000000
)

// GetMqsswrst MQS software reset
func (r *RegisterGpr2Type) GetMqsswrst() RegisterGpr2FieldMqs_sw_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldMqsswrstMask) != 0
}

// SetMqsswrst MQS software reset
func (r *RegisterGpr2Type) SetMqsswrst(value RegisterGpr2FieldMqs_sw_rstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldMqsswrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldMqsswrstMask)
	}
}

type RegisterGpr2FieldMqs_enEnumType bool

const (
	// RegisterGpr2FieldMqsenEnumMqs_en_0 Disable MQS
	RegisterGpr2FieldMqsenEnumMqs_en_0 RegisterGpr2FieldMqs_enEnumType = false

	// RegisterGpr2FieldMqsenEnumMqs_en_1 Enable MQS
	RegisterGpr2FieldMqsenEnumMqs_en_1 RegisterGpr2FieldMqs_enEnumType = true

	RegisterGpr2FieldMqsenShift = 25
	RegisterGpr2FieldMqsenMask  = 0x2000000
)

// GetMqsen MQS enable.
func (r *RegisterGpr2Type) GetMqsen() RegisterGpr2FieldMqs_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldMqsenMask) != 0
}

// SetMqsen MQS enable.
func (r *RegisterGpr2Type) SetMqsen(value RegisterGpr2FieldMqs_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldMqsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldMqsenMask)
	}
}

type RegisterGpr2FieldMqs_oversampleEnumType bool

const (
	// RegisterGpr2FieldMqsoversampleEnumMqs_oversample_0 32
	RegisterGpr2FieldMqsoversampleEnumMqs_oversample_0 RegisterGpr2FieldMqs_oversampleEnumType = false

	// RegisterGpr2FieldMqsoversampleEnumMqs_oversample_1 64
	RegisterGpr2FieldMqsoversampleEnumMqs_oversample_1 RegisterGpr2FieldMqs_oversampleEnumType = true

	RegisterGpr2FieldMqsoversampleShift = 26
	RegisterGpr2FieldMqsoversampleMask  = 0x4000000
)

// GetMqsoversample Used to control the PWM oversampling rate compared with mclk.
func (r *RegisterGpr2Type) GetMqsoversample() RegisterGpr2FieldMqs_oversampleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldMqsoversampleMask) != 0
}

// SetMqsoversample Used to control the PWM oversampling rate compared with mclk.
func (r *RegisterGpr2Type) SetMqsoversample(value RegisterGpr2FieldMqs_oversampleEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldMqsoversampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldMqsoversampleMask)
	}
}

type RegisterGpr2FieldQtimer1_tmr_cnts_freezeEnumType bool

const (
	// RegisterGpr2FieldQtimer1tmrcntsfreezeEnumQtimer1_tmr_cnts_freeze_0 timer counter work normally
	RegisterGpr2FieldQtimer1tmrcntsfreezeEnumQtimer1_tmr_cnts_freeze_0 RegisterGpr2FieldQtimer1_tmr_cnts_freezeEnumType = false

	// RegisterGpr2FieldQtimer1tmrcntsfreezeEnumQtimer1_tmr_cnts_freeze_1 reset counter and ouput flags
	RegisterGpr2FieldQtimer1tmrcntsfreezeEnumQtimer1_tmr_cnts_freeze_1 RegisterGpr2FieldQtimer1_tmr_cnts_freezeEnumType = true

	RegisterGpr2FieldQtimer1tmrcntsfreezeShift = 28
	RegisterGpr2FieldQtimer1tmrcntsfreezeMask  = 0x10000000
)

// GetQtimer1tmrcntsfreeze QTIMER1 timer counter freeze
func (r *RegisterGpr2Type) GetQtimer1tmrcntsfreeze() RegisterGpr2FieldQtimer1_tmr_cnts_freezeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldQtimer1tmrcntsfreezeMask) != 0
}

// SetQtimer1tmrcntsfreeze QTIMER1 timer counter freeze
func (r *RegisterGpr2Type) SetQtimer1tmrcntsfreeze(value RegisterGpr2FieldQtimer1_tmr_cnts_freezeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldQtimer1tmrcntsfreezeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldQtimer1tmrcntsfreezeMask)
	}
}

type RegisterGpr2FieldQtimer2_tmr_cnts_freezeEnumType bool

const (
	// RegisterGpr2FieldQtimer2tmrcntsfreezeEnumQtimer2_tmr_cnts_freeze_0 timer counter work normally
	RegisterGpr2FieldQtimer2tmrcntsfreezeEnumQtimer2_tmr_cnts_freeze_0 RegisterGpr2FieldQtimer2_tmr_cnts_freezeEnumType = false

	// RegisterGpr2FieldQtimer2tmrcntsfreezeEnumQtimer2_tmr_cnts_freeze_1 reset counter and ouput flags
	RegisterGpr2FieldQtimer2tmrcntsfreezeEnumQtimer2_tmr_cnts_freeze_1 RegisterGpr2FieldQtimer2_tmr_cnts_freezeEnumType = true

	RegisterGpr2FieldQtimer2tmrcntsfreezeShift = 29
	RegisterGpr2FieldQtimer2tmrcntsfreezeMask  = 0x20000000
)

// GetQtimer2tmrcntsfreeze QTIMER2 timer counter freeze
func (r *RegisterGpr2Type) GetQtimer2tmrcntsfreeze() RegisterGpr2FieldQtimer2_tmr_cnts_freezeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldQtimer2tmrcntsfreezeMask) != 0
}

// SetQtimer2tmrcntsfreeze QTIMER2 timer counter freeze
func (r *RegisterGpr2Type) SetQtimer2tmrcntsfreeze(value RegisterGpr2FieldQtimer2_tmr_cnts_freezeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldQtimer2tmrcntsfreezeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldQtimer2tmrcntsfreezeMask)
	}
}

type RegisterGpr2FieldQtimer3_tmr_cnts_freezeEnumType bool

const (
	// RegisterGpr2FieldQtimer3tmrcntsfreezeEnumQtimer3_tmr_cnts_freeze_0 timer counter work normally
	RegisterGpr2FieldQtimer3tmrcntsfreezeEnumQtimer3_tmr_cnts_freeze_0 RegisterGpr2FieldQtimer3_tmr_cnts_freezeEnumType = false

	// RegisterGpr2FieldQtimer3tmrcntsfreezeEnumQtimer3_tmr_cnts_freeze_1 reset counter and ouput flags
	RegisterGpr2FieldQtimer3tmrcntsfreezeEnumQtimer3_tmr_cnts_freeze_1 RegisterGpr2FieldQtimer3_tmr_cnts_freezeEnumType = true

	RegisterGpr2FieldQtimer3tmrcntsfreezeShift = 30
	RegisterGpr2FieldQtimer3tmrcntsfreezeMask  = 0x40000000
)

// GetQtimer3tmrcntsfreeze QTIMER3 timer counter freeze
func (r *RegisterGpr2Type) GetQtimer3tmrcntsfreeze() RegisterGpr2FieldQtimer3_tmr_cnts_freezeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldQtimer3tmrcntsfreezeMask) != 0
}

// SetQtimer3tmrcntsfreeze QTIMER3 timer counter freeze
func (r *RegisterGpr2Type) SetQtimer3tmrcntsfreeze(value RegisterGpr2FieldQtimer3_tmr_cnts_freezeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldQtimer3tmrcntsfreezeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldQtimer3tmrcntsfreezeMask)
	}
}

type RegisterGpr2FieldQtimer4_tmr_cnts_freezeEnumType bool

const (
	// RegisterGpr2FieldQtimer4tmrcntsfreezeEnumQtimer4_tmr_cnts_freeze_0 timer counter work normally
	RegisterGpr2FieldQtimer4tmrcntsfreezeEnumQtimer4_tmr_cnts_freeze_0 RegisterGpr2FieldQtimer4_tmr_cnts_freezeEnumType = false

	// RegisterGpr2FieldQtimer4tmrcntsfreezeEnumQtimer4_tmr_cnts_freeze_1 reset counter and ouput flags
	RegisterGpr2FieldQtimer4tmrcntsfreezeEnumQtimer4_tmr_cnts_freeze_1 RegisterGpr2FieldQtimer4_tmr_cnts_freezeEnumType = true

	RegisterGpr2FieldQtimer4tmrcntsfreezeShift = 31
	RegisterGpr2FieldQtimer4tmrcntsfreezeMask  = 0x80000000
)

// GetQtimer4tmrcntsfreeze QTIMER4 timer counter freeze
func (r *RegisterGpr2Type) GetQtimer4tmrcntsfreeze() RegisterGpr2FieldQtimer4_tmr_cnts_freezeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr2FieldQtimer4tmrcntsfreezeMask) != 0
}

// SetQtimer4tmrcntsfreeze QTIMER4 timer counter freeze
func (r *RegisterGpr2Type) SetQtimer4tmrcntsfreeze(value RegisterGpr2FieldQtimer4_tmr_cnts_freezeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr2FieldQtimer4tmrcntsfreezeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr2FieldQtimer4tmrcntsfreezeMask)
	}
}

// RegisterGpr3Type GPR3 General Purpose Register
type RegisterGpr3Type uint32

func (r *RegisterGpr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr3FieldOcramctlShift = 0
	RegisterGpr3FieldOcramctlMask  = 0xf
)

// GetOcramctl OCRAM_CTL[3] - write address pipeline control bit
func (r *RegisterGpr3Type) GetOcramctl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldOcramctlMask) >> RegisterGpr3FieldOcramctlShift)
}

// SetOcramctl OCRAM_CTL[3] - write address pipeline control bit
func (r *RegisterGpr3Type) SetOcramctl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldOcramctlMask)|(uint32(value)<<RegisterGpr3FieldOcramctlShift))
}

type RegisterGpr3FieldDcp_key_selEnumType bool

const (
	// RegisterGpr3FieldDcpkeyselEnumDcp_key_sel_0 Select [127:0] from snvs/ocotp key as dcp key
	RegisterGpr3FieldDcpkeyselEnumDcp_key_sel_0 RegisterGpr3FieldDcp_key_selEnumType = false

	// RegisterGpr3FieldDcpkeyselEnumDcp_key_sel_1 Select [255:128] from snvs/ocotp key as dcp key
	RegisterGpr3FieldDcpkeyselEnumDcp_key_sel_1 RegisterGpr3FieldDcp_key_selEnumType = true

	RegisterGpr3FieldDcpkeyselShift = 4
	RegisterGpr3FieldDcpkeyselMask  = 0x10
)

// GetDcpkeysel Select 128-bit dcp key from 256-bit key from snvs/ocotp
func (r *RegisterGpr3Type) GetDcpkeysel() RegisterGpr3FieldDcp_key_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcpkeyselMask) != 0
}

// SetDcpkeysel Select 128-bit dcp key from 256-bit key from snvs/ocotp
func (r *RegisterGpr3Type) SetDcpkeysel(value RegisterGpr3FieldDcp_key_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr3FieldDcpkeyselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldDcpkeyselMask)
	}
}

const (
	RegisterGpr3FieldOcram2ctlShift = 8
	RegisterGpr3FieldOcram2ctlMask  = 0xf00
)

// GetOcram2ctl OCRAM2_CTL[3] - write address pipeline control bit
func (r *RegisterGpr3Type) GetOcram2ctl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldOcram2ctlMask) >> RegisterGpr3FieldOcram2ctlShift)
}

// SetOcram2ctl OCRAM2_CTL[3] - write address pipeline control bit
func (r *RegisterGpr3Type) SetOcram2ctl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldOcram2ctlMask)|(uint32(value)<<RegisterGpr3FieldOcram2ctlShift))
}

type RegisterGpr3FieldAxbs_l_halt_reqEnumType bool

const (
	// RegisterGpr3FieldAxbslhaltreqEnumAxbs_l_halt_req_0 axbs_l normal run
	RegisterGpr3FieldAxbslhaltreqEnumAxbs_l_halt_req_0 RegisterGpr3FieldAxbs_l_halt_reqEnumType = false

	// RegisterGpr3FieldAxbslhaltreqEnumAxbs_l_halt_req_1 request to halt axbs_l
	RegisterGpr3FieldAxbslhaltreqEnumAxbs_l_halt_req_1 RegisterGpr3FieldAxbs_l_halt_reqEnumType = true

	RegisterGpr3FieldAxbslhaltreqShift = 15
	RegisterGpr3FieldAxbslhaltreqMask  = 0x8000
)

// GetAxbslhaltreq Request to halt axbs_l
func (r *RegisterGpr3Type) GetAxbslhaltreq() RegisterGpr3FieldAxbs_l_halt_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldAxbslhaltreqMask) != 0
}

// SetAxbslhaltreq Request to halt axbs_l
func (r *RegisterGpr3Type) SetAxbslhaltreq(value RegisterGpr3FieldAxbs_l_halt_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr3FieldAxbslhaltreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldAxbslhaltreqMask)
	}
}

const (
	RegisterGpr3FieldOcramstatusShift = 16
	RegisterGpr3FieldOcramstatusMask  = 0xf0000
)

// GetOcramstatus This field shows the OCRAM pipeline settings status, controlled by OCRAM_CTL bits respectively
func (r *RegisterGpr3Type) GetOcramstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldOcramstatusMask) >> RegisterGpr3FieldOcramstatusShift)
}

const (
	RegisterGpr3FieldOcram2statusShift = 24
	RegisterGpr3FieldOcram2statusMask  = 0xf000000
)

// GetOcram2status This field shows the OCRAM2 pipeline settings status, controlled by OCRAM2_CTL bits respectively
func (r *RegisterGpr3Type) GetOcram2status() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldOcram2statusMask) >> RegisterGpr3FieldOcram2statusShift)
}

type RegisterGpr3FieldAxbs_l_haltedEnumType bool

const (
	// RegisterGpr3FieldAxbslhaltedEnumAxbs_l_halted_0 axbs_l is not halted
	RegisterGpr3FieldAxbslhaltedEnumAxbs_l_halted_0 RegisterGpr3FieldAxbs_l_haltedEnumType = false

	// RegisterGpr3FieldAxbslhaltedEnumAxbs_l_halted_1 axbs_l is in halted status
	RegisterGpr3FieldAxbslhaltedEnumAxbs_l_halted_1 RegisterGpr3FieldAxbs_l_haltedEnumType = true

	RegisterGpr3FieldAxbslhaltedShift = 31
	RegisterGpr3FieldAxbslhaltedMask  = 0x80000000
)

// GetAxbslhalted This bit shows the status of axbs_l
func (r *RegisterGpr3Type) GetAxbslhalted() RegisterGpr3FieldAxbs_l_haltedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldAxbslhaltedMask) != 0
}

// SetAxbslhalted This bit shows the status of axbs_l
func (r *RegisterGpr3Type) SetAxbslhalted(value RegisterGpr3FieldAxbs_l_haltedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr3FieldAxbslhaltedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldAxbslhaltedMask)
	}
}

// RegisterGpr4Type GPR4 General Purpose Register
type RegisterGpr4Type uint32

func (r *RegisterGpr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr4FieldEdma_stop_reqEnumType bool

const (
	// RegisterGpr4FieldEdmastopreqEnumEdma_stop_req_0 stop request off
	RegisterGpr4FieldEdmastopreqEnumEdma_stop_req_0 RegisterGpr4FieldEdma_stop_reqEnumType = false

	// RegisterGpr4FieldEdmastopreqEnumEdma_stop_req_1 stop request on
	RegisterGpr4FieldEdmastopreqEnumEdma_stop_req_1 RegisterGpr4FieldEdma_stop_reqEnumType = true

	RegisterGpr4FieldEdmastopreqShift = 0
	RegisterGpr4FieldEdmastopreqMask  = 0x1
)

// GetEdmastopreq EDMA stop request.
func (r *RegisterGpr4Type) GetEdmastopreq() RegisterGpr4FieldEdma_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEdmastopreqMask) != 0
}

// SetEdmastopreq EDMA stop request.
func (r *RegisterGpr4Type) SetEdmastopreq(value RegisterGpr4FieldEdma_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldEdmastopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldEdmastopreqMask)
	}
}

type RegisterGpr4FieldCan1_stop_reqEnumType bool

const (
	// RegisterGpr4FieldCan1stopreqEnumCan1_stop_req_0 stop request off
	RegisterGpr4FieldCan1stopreqEnumCan1_stop_req_0 RegisterGpr4FieldCan1_stop_reqEnumType = false

	// RegisterGpr4FieldCan1stopreqEnumCan1_stop_req_1 stop request on
	RegisterGpr4FieldCan1stopreqEnumCan1_stop_req_1 RegisterGpr4FieldCan1_stop_reqEnumType = true

	RegisterGpr4FieldCan1stopreqShift = 1
	RegisterGpr4FieldCan1stopreqMask  = 0x2
)

// GetCan1stopreq CAN1 stop request.
func (r *RegisterGpr4Type) GetCan1stopreq() RegisterGpr4FieldCan1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldCan1stopreqMask) != 0
}

// SetCan1stopreq CAN1 stop request.
func (r *RegisterGpr4Type) SetCan1stopreq(value RegisterGpr4FieldCan1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldCan1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldCan1stopreqMask)
	}
}

type RegisterGpr4FieldCan2_stop_reqEnumType bool

const (
	// RegisterGpr4FieldCan2stopreqEnumCan2_stop_req_0 stop request off
	RegisterGpr4FieldCan2stopreqEnumCan2_stop_req_0 RegisterGpr4FieldCan2_stop_reqEnumType = false

	// RegisterGpr4FieldCan2stopreqEnumCan2_stop_req_1 stop request on
	RegisterGpr4FieldCan2stopreqEnumCan2_stop_req_1 RegisterGpr4FieldCan2_stop_reqEnumType = true

	RegisterGpr4FieldCan2stopreqShift = 2
	RegisterGpr4FieldCan2stopreqMask  = 0x4
)

// GetCan2stopreq CAN2 stop request.
func (r *RegisterGpr4Type) GetCan2stopreq() RegisterGpr4FieldCan2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldCan2stopreqMask) != 0
}

// SetCan2stopreq CAN2 stop request.
func (r *RegisterGpr4Type) SetCan2stopreq(value RegisterGpr4FieldCan2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldCan2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldCan2stopreqMask)
	}
}

type RegisterGpr4FieldTrng_stop_reqEnumType bool

const (
	// RegisterGpr4FieldTrngstopreqEnumTrng_stop_req_0 stop request off
	RegisterGpr4FieldTrngstopreqEnumTrng_stop_req_0 RegisterGpr4FieldTrng_stop_reqEnumType = false

	// RegisterGpr4FieldTrngstopreqEnumTrng_stop_req_1 stop request on
	RegisterGpr4FieldTrngstopreqEnumTrng_stop_req_1 RegisterGpr4FieldTrng_stop_reqEnumType = true

	RegisterGpr4FieldTrngstopreqShift = 3
	RegisterGpr4FieldTrngstopreqMask  = 0x8
)

// GetTrngstopreq TRNG stop request.
func (r *RegisterGpr4Type) GetTrngstopreq() RegisterGpr4FieldTrng_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldTrngstopreqMask) != 0
}

// SetTrngstopreq TRNG stop request.
func (r *RegisterGpr4Type) SetTrngstopreq(value RegisterGpr4FieldTrng_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldTrngstopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldTrngstopreqMask)
	}
}

type RegisterGpr4FieldEnet_stop_reqEnumType bool

const (
	// RegisterGpr4FieldEnetstopreqEnumEnet_stop_req_0 stop request off
	RegisterGpr4FieldEnetstopreqEnumEnet_stop_req_0 RegisterGpr4FieldEnet_stop_reqEnumType = false

	// RegisterGpr4FieldEnetstopreqEnumEnet_stop_req_1 stop request on
	RegisterGpr4FieldEnetstopreqEnumEnet_stop_req_1 RegisterGpr4FieldEnet_stop_reqEnumType = true

	RegisterGpr4FieldEnetstopreqShift = 4
	RegisterGpr4FieldEnetstopreqMask  = 0x10
)

// GetEnetstopreq ENET stop request.
func (r *RegisterGpr4Type) GetEnetstopreq() RegisterGpr4FieldEnet_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEnetstopreqMask) != 0
}

// SetEnetstopreq ENET stop request.
func (r *RegisterGpr4Type) SetEnetstopreq(value RegisterGpr4FieldEnet_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldEnetstopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldEnetstopreqMask)
	}
}

type RegisterGpr4FieldSai1_stop_reqEnumType bool

const (
	// RegisterGpr4FieldSai1stopreqEnumSai1_stop_req_0 stop request off
	RegisterGpr4FieldSai1stopreqEnumSai1_stop_req_0 RegisterGpr4FieldSai1_stop_reqEnumType = false

	// RegisterGpr4FieldSai1stopreqEnumSai1_stop_req_1 stop request on
	RegisterGpr4FieldSai1stopreqEnumSai1_stop_req_1 RegisterGpr4FieldSai1_stop_reqEnumType = true

	RegisterGpr4FieldSai1stopreqShift = 5
	RegisterGpr4FieldSai1stopreqMask  = 0x20
)

// GetSai1stopreq SAI1 stop request.
func (r *RegisterGpr4Type) GetSai1stopreq() RegisterGpr4FieldSai1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai1stopreqMask) != 0
}

// SetSai1stopreq SAI1 stop request.
func (r *RegisterGpr4Type) SetSai1stopreq(value RegisterGpr4FieldSai1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldSai1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldSai1stopreqMask)
	}
}

type RegisterGpr4FieldSai2_stop_reqEnumType bool

const (
	// RegisterGpr4FieldSai2stopreqEnumSai2_stop_req_0 stop request off
	RegisterGpr4FieldSai2stopreqEnumSai2_stop_req_0 RegisterGpr4FieldSai2_stop_reqEnumType = false

	// RegisterGpr4FieldSai2stopreqEnumSai2_stop_req_1 stop request on
	RegisterGpr4FieldSai2stopreqEnumSai2_stop_req_1 RegisterGpr4FieldSai2_stop_reqEnumType = true

	RegisterGpr4FieldSai2stopreqShift = 6
	RegisterGpr4FieldSai2stopreqMask  = 0x40
)

// GetSai2stopreq SAI2 stop request.
func (r *RegisterGpr4Type) GetSai2stopreq() RegisterGpr4FieldSai2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai2stopreqMask) != 0
}

// SetSai2stopreq SAI2 stop request.
func (r *RegisterGpr4Type) SetSai2stopreq(value RegisterGpr4FieldSai2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldSai2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldSai2stopreqMask)
	}
}

type RegisterGpr4FieldSai3_stop_reqEnumType bool

const (
	// RegisterGpr4FieldSai3stopreqEnumSai3_stop_req_0 stop request off
	RegisterGpr4FieldSai3stopreqEnumSai3_stop_req_0 RegisterGpr4FieldSai3_stop_reqEnumType = false

	// RegisterGpr4FieldSai3stopreqEnumSai3_stop_req_1 stop request on
	RegisterGpr4FieldSai3stopreqEnumSai3_stop_req_1 RegisterGpr4FieldSai3_stop_reqEnumType = true

	RegisterGpr4FieldSai3stopreqShift = 7
	RegisterGpr4FieldSai3stopreqMask  = 0x80
)

// GetSai3stopreq SAI3 stop request.
func (r *RegisterGpr4Type) GetSai3stopreq() RegisterGpr4FieldSai3_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai3stopreqMask) != 0
}

// SetSai3stopreq SAI3 stop request.
func (r *RegisterGpr4Type) SetSai3stopreq(value RegisterGpr4FieldSai3_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldSai3stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldSai3stopreqMask)
	}
}

type RegisterGpr4FieldEnet2_stop_reqEnumType bool

const (
	// RegisterGpr4FieldEnet2stopreqEnumEnet2_stop_req_0 stop request off
	RegisterGpr4FieldEnet2stopreqEnumEnet2_stop_req_0 RegisterGpr4FieldEnet2_stop_reqEnumType = false

	// RegisterGpr4FieldEnet2stopreqEnumEnet2_stop_req_1 stop request on
	RegisterGpr4FieldEnet2stopreqEnumEnet2_stop_req_1 RegisterGpr4FieldEnet2_stop_reqEnumType = true

	RegisterGpr4FieldEnet2stopreqShift = 8
	RegisterGpr4FieldEnet2stopreqMask  = 0x100
)

// GetEnet2stopreq ENET2 stop request.
func (r *RegisterGpr4Type) GetEnet2stopreq() RegisterGpr4FieldEnet2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEnet2stopreqMask) != 0
}

// SetEnet2stopreq ENET2 stop request.
func (r *RegisterGpr4Type) SetEnet2stopreq(value RegisterGpr4FieldEnet2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldEnet2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldEnet2stopreqMask)
	}
}

type RegisterGpr4FieldSemc_stop_reqEnumType bool

const (
	// RegisterGpr4FieldSemcstopreqEnumSemc_stop_req_0 stop request off
	RegisterGpr4FieldSemcstopreqEnumSemc_stop_req_0 RegisterGpr4FieldSemc_stop_reqEnumType = false

	// RegisterGpr4FieldSemcstopreqEnumSemc_stop_req_1 stop request on
	RegisterGpr4FieldSemcstopreqEnumSemc_stop_req_1 RegisterGpr4FieldSemc_stop_reqEnumType = true

	RegisterGpr4FieldSemcstopreqShift = 9
	RegisterGpr4FieldSemcstopreqMask  = 0x200
)

// GetSemcstopreq SEMC stop request.
func (r *RegisterGpr4Type) GetSemcstopreq() RegisterGpr4FieldSemc_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSemcstopreqMask) != 0
}

// SetSemcstopreq SEMC stop request.
func (r *RegisterGpr4Type) SetSemcstopreq(value RegisterGpr4FieldSemc_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldSemcstopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldSemcstopreqMask)
	}
}

type RegisterGpr4FieldPit_stop_reqEnumType bool

const (
	// RegisterGpr4FieldPitstopreqEnumPit_stop_req_0 stop request off
	RegisterGpr4FieldPitstopreqEnumPit_stop_req_0 RegisterGpr4FieldPit_stop_reqEnumType = false

	// RegisterGpr4FieldPitstopreqEnumPit_stop_req_1 stop request on
	RegisterGpr4FieldPitstopreqEnumPit_stop_req_1 RegisterGpr4FieldPit_stop_reqEnumType = true

	RegisterGpr4FieldPitstopreqShift = 10
	RegisterGpr4FieldPitstopreqMask  = 0x400
)

// GetPitstopreq PIT stop request.
func (r *RegisterGpr4Type) GetPitstopreq() RegisterGpr4FieldPit_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldPitstopreqMask) != 0
}

// SetPitstopreq PIT stop request.
func (r *RegisterGpr4Type) SetPitstopreq(value RegisterGpr4FieldPit_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldPitstopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldPitstopreqMask)
	}
}

type RegisterGpr4FieldFlexspi_stop_reqEnumType bool

const (
	// RegisterGpr4FieldFlexspistopreqEnumFlexspi_stop_req_0 stop request off
	RegisterGpr4FieldFlexspistopreqEnumFlexspi_stop_req_0 RegisterGpr4FieldFlexspi_stop_reqEnumType = false

	// RegisterGpr4FieldFlexspistopreqEnumFlexspi_stop_req_1 stop request on
	RegisterGpr4FieldFlexspistopreqEnumFlexspi_stop_req_1 RegisterGpr4FieldFlexspi_stop_reqEnumType = true

	RegisterGpr4FieldFlexspistopreqShift = 11
	RegisterGpr4FieldFlexspistopreqMask  = 0x800
)

// GetFlexspistopreq FlexSPI stop request.
func (r *RegisterGpr4Type) GetFlexspistopreq() RegisterGpr4FieldFlexspi_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexspistopreqMask) != 0
}

// SetFlexspistopreq FlexSPI stop request.
func (r *RegisterGpr4Type) SetFlexspistopreq(value RegisterGpr4FieldFlexspi_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldFlexspistopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldFlexspistopreqMask)
	}
}

type RegisterGpr4FieldFlexio1_stop_reqEnumType bool

const (
	// RegisterGpr4FieldFlexio1stopreqEnumFlexio1_stop_req_0 stop request off
	RegisterGpr4FieldFlexio1stopreqEnumFlexio1_stop_req_0 RegisterGpr4FieldFlexio1_stop_reqEnumType = false

	// RegisterGpr4FieldFlexio1stopreqEnumFlexio1_stop_req_1 stop request on
	RegisterGpr4FieldFlexio1stopreqEnumFlexio1_stop_req_1 RegisterGpr4FieldFlexio1_stop_reqEnumType = true

	RegisterGpr4FieldFlexio1stopreqShift = 12
	RegisterGpr4FieldFlexio1stopreqMask  = 0x1000
)

// GetFlexio1stopreq FlexIO1 stop request.
func (r *RegisterGpr4Type) GetFlexio1stopreq() RegisterGpr4FieldFlexio1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio1stopreqMask) != 0
}

// SetFlexio1stopreq FlexIO1 stop request.
func (r *RegisterGpr4Type) SetFlexio1stopreq(value RegisterGpr4FieldFlexio1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldFlexio1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldFlexio1stopreqMask)
	}
}

type RegisterGpr4FieldFlexio2_stop_reqEnumType bool

const (
	// RegisterGpr4FieldFlexio2stopreqEnumFlexio2_stop_req_0 stop request off
	RegisterGpr4FieldFlexio2stopreqEnumFlexio2_stop_req_0 RegisterGpr4FieldFlexio2_stop_reqEnumType = false

	// RegisterGpr4FieldFlexio2stopreqEnumFlexio2_stop_req_1 stop request on
	RegisterGpr4FieldFlexio2stopreqEnumFlexio2_stop_req_1 RegisterGpr4FieldFlexio2_stop_reqEnumType = true

	RegisterGpr4FieldFlexio2stopreqShift = 13
	RegisterGpr4FieldFlexio2stopreqMask  = 0x2000
)

// GetFlexio2stopreq FlexIO2 stop request.
func (r *RegisterGpr4Type) GetFlexio2stopreq() RegisterGpr4FieldFlexio2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio2stopreqMask) != 0
}

// SetFlexio2stopreq FlexIO2 stop request.
func (r *RegisterGpr4Type) SetFlexio2stopreq(value RegisterGpr4FieldFlexio2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldFlexio2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldFlexio2stopreqMask)
	}
}

type RegisterGpr4FieldFlexio3_stop_reqEnumType bool

const (
	// RegisterGpr4FieldFlexio3stopreqEnumFlexio3_stop_req_0 stop request off
	RegisterGpr4FieldFlexio3stopreqEnumFlexio3_stop_req_0 RegisterGpr4FieldFlexio3_stop_reqEnumType = false

	// RegisterGpr4FieldFlexio3stopreqEnumFlexio3_stop_req_1 stop request on
	RegisterGpr4FieldFlexio3stopreqEnumFlexio3_stop_req_1 RegisterGpr4FieldFlexio3_stop_reqEnumType = true

	RegisterGpr4FieldFlexio3stopreqShift = 14
	RegisterGpr4FieldFlexio3stopreqMask  = 0x4000
)

// GetFlexio3stopreq On-platform flexio3 stop request.
func (r *RegisterGpr4Type) GetFlexio3stopreq() RegisterGpr4FieldFlexio3_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio3stopreqMask) != 0
}

// SetFlexio3stopreq On-platform flexio3 stop request.
func (r *RegisterGpr4Type) SetFlexio3stopreq(value RegisterGpr4FieldFlexio3_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldFlexio3stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldFlexio3stopreqMask)
	}
}

type RegisterGpr4FieldFlexspi2_stop_reqEnumType bool

const (
	// RegisterGpr4FieldFlexspi2stopreqEnumFlexspi2_stop_req_0 stop request off
	RegisterGpr4FieldFlexspi2stopreqEnumFlexspi2_stop_req_0 RegisterGpr4FieldFlexspi2_stop_reqEnumType = false

	// RegisterGpr4FieldFlexspi2stopreqEnumFlexspi2_stop_req_1 stop request on
	RegisterGpr4FieldFlexspi2stopreqEnumFlexspi2_stop_req_1 RegisterGpr4FieldFlexspi2_stop_reqEnumType = true

	RegisterGpr4FieldFlexspi2stopreqShift = 15
	RegisterGpr4FieldFlexspi2stopreqMask  = 0x8000
)

// GetFlexspi2stopreq FlexSPI2 stop request.
func (r *RegisterGpr4Type) GetFlexspi2stopreq() RegisterGpr4FieldFlexspi2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexspi2stopreqMask) != 0
}

// SetFlexspi2stopreq FlexSPI2 stop request.
func (r *RegisterGpr4Type) SetFlexspi2stopreq(value RegisterGpr4FieldFlexspi2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr4FieldFlexspi2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr4FieldFlexspi2stopreqMask)
	}
}

type RegisterGpr4FieldEdma_stop_ackEnumType bool

const (
	// RegisterGpr4FieldEdmastopackEnumEdma_stop_ack_0 EDMA stop acknowledge is not asserted
	RegisterGpr4FieldEdmastopackEnumEdma_stop_ack_0 RegisterGpr4FieldEdma_stop_ackEnumType = false

	// RegisterGpr4FieldEdmastopackEnumEdma_stop_ack_1 EDMA stop acknowledge is asserted (EDMA is in STOP mode).
	RegisterGpr4FieldEdmastopackEnumEdma_stop_ack_1 RegisterGpr4FieldEdma_stop_ackEnumType = true

	RegisterGpr4FieldEdmastopackShift = 16
	RegisterGpr4FieldEdmastopackMask  = 0x10000
)

// GetEdmastopack EDMA stop acknowledge. This is a status (read-only) bit
func (r *RegisterGpr4Type) GetEdmastopack() RegisterGpr4FieldEdma_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEdmastopackMask) != 0
}

type RegisterGpr4FieldCan1_stop_ackEnumType bool

const (
	// RegisterGpr4FieldCan1stopackEnumCan1_stop_ack_0 CAN1 stop acknowledge is not asserted
	RegisterGpr4FieldCan1stopackEnumCan1_stop_ack_0 RegisterGpr4FieldCan1_stop_ackEnumType = false

	// RegisterGpr4FieldCan1stopackEnumCan1_stop_ack_1 CAN1 stop acknowledge is asserted
	RegisterGpr4FieldCan1stopackEnumCan1_stop_ack_1 RegisterGpr4FieldCan1_stop_ackEnumType = true

	RegisterGpr4FieldCan1stopackShift = 17
	RegisterGpr4FieldCan1stopackMask  = 0x20000
)

// GetCan1stopack CAN1 stop acknowledge.
func (r *RegisterGpr4Type) GetCan1stopack() RegisterGpr4FieldCan1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldCan1stopackMask) != 0
}

type RegisterGpr4FieldCan2_stop_ackEnumType bool

const (
	// RegisterGpr4FieldCan2stopackEnumCan2_stop_ack_0 CAN2 stop acknowledge is not asserted
	RegisterGpr4FieldCan2stopackEnumCan2_stop_ack_0 RegisterGpr4FieldCan2_stop_ackEnumType = false

	// RegisterGpr4FieldCan2stopackEnumCan2_stop_ack_1 CAN2 stop acknowledge is asserted
	RegisterGpr4FieldCan2stopackEnumCan2_stop_ack_1 RegisterGpr4FieldCan2_stop_ackEnumType = true

	RegisterGpr4FieldCan2stopackShift = 18
	RegisterGpr4FieldCan2stopackMask  = 0x40000
)

// GetCan2stopack CAN2 stop acknowledge.
func (r *RegisterGpr4Type) GetCan2stopack() RegisterGpr4FieldCan2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldCan2stopackMask) != 0
}

type RegisterGpr4FieldTrng_stop_ackEnumType bool

const (
	// RegisterGpr4FieldTrngstopackEnumTrng_stop_ack_0 TRNG stop acknowledge is not asserted
	RegisterGpr4FieldTrngstopackEnumTrng_stop_ack_0 RegisterGpr4FieldTrng_stop_ackEnumType = false

	// RegisterGpr4FieldTrngstopackEnumTrng_stop_ack_1 TRNG stop acknowledge is asserted
	RegisterGpr4FieldTrngstopackEnumTrng_stop_ack_1 RegisterGpr4FieldTrng_stop_ackEnumType = true

	RegisterGpr4FieldTrngstopackShift = 19
	RegisterGpr4FieldTrngstopackMask  = 0x80000
)

// GetTrngstopack TRNG stop acknowledge
func (r *RegisterGpr4Type) GetTrngstopack() RegisterGpr4FieldTrng_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldTrngstopackMask) != 0
}

type RegisterGpr4FieldEnet_stop_ackEnumType bool

const (
	// RegisterGpr4FieldEnetstopackEnumEnet_stop_ack_0 ENET1 stop acknowledge is not asserted
	RegisterGpr4FieldEnetstopackEnumEnet_stop_ack_0 RegisterGpr4FieldEnet_stop_ackEnumType = false

	// RegisterGpr4FieldEnetstopackEnumEnet_stop_ack_1 ENET1 stop acknowledge is asserted
	RegisterGpr4FieldEnetstopackEnumEnet_stop_ack_1 RegisterGpr4FieldEnet_stop_ackEnumType = true

	RegisterGpr4FieldEnetstopackShift = 20
	RegisterGpr4FieldEnetstopackMask  = 0x100000
)

// GetEnetstopack ENET stop acknowledge.
func (r *RegisterGpr4Type) GetEnetstopack() RegisterGpr4FieldEnet_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEnetstopackMask) != 0
}

type RegisterGpr4FieldSai1_stop_ackEnumType bool

const (
	// RegisterGpr4FieldSai1stopackEnumSai1_stop_ack_0 SAI1 stop acknowledge is not asserted
	RegisterGpr4FieldSai1stopackEnumSai1_stop_ack_0 RegisterGpr4FieldSai1_stop_ackEnumType = false

	// RegisterGpr4FieldSai1stopackEnumSai1_stop_ack_1 SAI1 stop acknowledge is asserted
	RegisterGpr4FieldSai1stopackEnumSai1_stop_ack_1 RegisterGpr4FieldSai1_stop_ackEnumType = true

	RegisterGpr4FieldSai1stopackShift = 21
	RegisterGpr4FieldSai1stopackMask  = 0x200000
)

// GetSai1stopack SAI1 stop acknowledge
func (r *RegisterGpr4Type) GetSai1stopack() RegisterGpr4FieldSai1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai1stopackMask) != 0
}

type RegisterGpr4FieldSai2_stop_ackEnumType bool

const (
	// RegisterGpr4FieldSai2stopackEnumSai2_stop_ack_0 SAI2 stop acknowledge is not asserted
	RegisterGpr4FieldSai2stopackEnumSai2_stop_ack_0 RegisterGpr4FieldSai2_stop_ackEnumType = false

	// RegisterGpr4FieldSai2stopackEnumSai2_stop_ack_1 SAI2 stop acknowledge is asserted
	RegisterGpr4FieldSai2stopackEnumSai2_stop_ack_1 RegisterGpr4FieldSai2_stop_ackEnumType = true

	RegisterGpr4FieldSai2stopackShift = 22
	RegisterGpr4FieldSai2stopackMask  = 0x400000
)

// GetSai2stopack SAI2 stop acknowledge
func (r *RegisterGpr4Type) GetSai2stopack() RegisterGpr4FieldSai2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai2stopackMask) != 0
}

type RegisterGpr4FieldSai3_stop_ackEnumType bool

const (
	// RegisterGpr4FieldSai3stopackEnumSai3_stop_ack_0 SAI3 stop acknowledge is not asserted
	RegisterGpr4FieldSai3stopackEnumSai3_stop_ack_0 RegisterGpr4FieldSai3_stop_ackEnumType = false

	// RegisterGpr4FieldSai3stopackEnumSai3_stop_ack_1 SAI3 stop acknowledge is asserted
	RegisterGpr4FieldSai3stopackEnumSai3_stop_ack_1 RegisterGpr4FieldSai3_stop_ackEnumType = true

	RegisterGpr4FieldSai3stopackShift = 23
	RegisterGpr4FieldSai3stopackMask  = 0x800000
)

// GetSai3stopack SAI3 stop acknowledge
func (r *RegisterGpr4Type) GetSai3stopack() RegisterGpr4FieldSai3_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSai3stopackMask) != 0
}

type RegisterGpr4FieldEnet2_stop_ackEnumType bool

const (
	// RegisterGpr4FieldEnet2stopackEnumEnet2_stop_ack_0 ENET2 stop acknowledge is not asserted
	RegisterGpr4FieldEnet2stopackEnumEnet2_stop_ack_0 RegisterGpr4FieldEnet2_stop_ackEnumType = false

	// RegisterGpr4FieldEnet2stopackEnumEnet2_stop_ack_1 ENET2 stop acknowledge is asserted
	RegisterGpr4FieldEnet2stopackEnumEnet2_stop_ack_1 RegisterGpr4FieldEnet2_stop_ackEnumType = true

	RegisterGpr4FieldEnet2stopackShift = 24
	RegisterGpr4FieldEnet2stopackMask  = 0x1000000
)

// GetEnet2stopack ENET2 stop acknowledge.
func (r *RegisterGpr4Type) GetEnet2stopack() RegisterGpr4FieldEnet2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldEnet2stopackMask) != 0
}

type RegisterGpr4FieldSemc_stop_ackEnumType bool

const (
	// RegisterGpr4FieldSemcstopackEnumSemc_stop_ack_0 SEMC stop acknowledge is not asserted
	RegisterGpr4FieldSemcstopackEnumSemc_stop_ack_0 RegisterGpr4FieldSemc_stop_ackEnumType = false

	// RegisterGpr4FieldSemcstopackEnumSemc_stop_ack_1 SEMC stop acknowledge is asserted
	RegisterGpr4FieldSemcstopackEnumSemc_stop_ack_1 RegisterGpr4FieldSemc_stop_ackEnumType = true

	RegisterGpr4FieldSemcstopackShift = 25
	RegisterGpr4FieldSemcstopackMask  = 0x2000000
)

// GetSemcstopack SEMC stop acknowledge
func (r *RegisterGpr4Type) GetSemcstopack() RegisterGpr4FieldSemc_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldSemcstopackMask) != 0
}

type RegisterGpr4FieldPit_stop_ackEnumType bool

const (
	// RegisterGpr4FieldPitstopackEnumPit_stop_ack_0 PIT stop acknowledge is not asserted
	RegisterGpr4FieldPitstopackEnumPit_stop_ack_0 RegisterGpr4FieldPit_stop_ackEnumType = false

	// RegisterGpr4FieldPitstopackEnumPit_stop_ack_1 PIT stop acknowledge is asserted
	RegisterGpr4FieldPitstopackEnumPit_stop_ack_1 RegisterGpr4FieldPit_stop_ackEnumType = true

	RegisterGpr4FieldPitstopackShift = 26
	RegisterGpr4FieldPitstopackMask  = 0x4000000
)

// GetPitstopack PIT stop acknowledge
func (r *RegisterGpr4Type) GetPitstopack() RegisterGpr4FieldPit_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldPitstopackMask) != 0
}

type RegisterGpr4FieldFlexspi_stop_ackEnumType bool

const (
	// RegisterGpr4FieldFlexspistopackEnumFlexspi_stop_ack_0 FLEXSPI stop acknowledge is not asserted
	RegisterGpr4FieldFlexspistopackEnumFlexspi_stop_ack_0 RegisterGpr4FieldFlexspi_stop_ackEnumType = false

	// RegisterGpr4FieldFlexspistopackEnumFlexspi_stop_ack_1 FLEXSPI stop acknowledge is asserted
	RegisterGpr4FieldFlexspistopackEnumFlexspi_stop_ack_1 RegisterGpr4FieldFlexspi_stop_ackEnumType = true

	RegisterGpr4FieldFlexspistopackShift = 27
	RegisterGpr4FieldFlexspistopackMask  = 0x8000000
)

// GetFlexspistopack FLEXSPI stop acknowledge
func (r *RegisterGpr4Type) GetFlexspistopack() RegisterGpr4FieldFlexspi_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexspistopackMask) != 0
}

type RegisterGpr4FieldFlexio1_stop_ackEnumType bool

const (
	// RegisterGpr4FieldFlexio1stopackEnumFlexio1_stop_ack_0 FLEXIO1 stop acknowledge is not asserted
	RegisterGpr4FieldFlexio1stopackEnumFlexio1_stop_ack_0 RegisterGpr4FieldFlexio1_stop_ackEnumType = false

	// RegisterGpr4FieldFlexio1stopackEnumFlexio1_stop_ack_1 FLEXIO1 stop acknowledge is asserted
	RegisterGpr4FieldFlexio1stopackEnumFlexio1_stop_ack_1 RegisterGpr4FieldFlexio1_stop_ackEnumType = true

	RegisterGpr4FieldFlexio1stopackShift = 28
	RegisterGpr4FieldFlexio1stopackMask  = 0x10000000
)

// GetFlexio1stopack FLEXIO1 stop acknowledge
func (r *RegisterGpr4Type) GetFlexio1stopack() RegisterGpr4FieldFlexio1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio1stopackMask) != 0
}

type RegisterGpr4FieldFlexio2_stop_ackEnumType bool

const (
	// RegisterGpr4FieldFlexio2stopackEnumFlexio2_stop_ack_0 FLEXIO2 stop acknowledge is not asserted
	RegisterGpr4FieldFlexio2stopackEnumFlexio2_stop_ack_0 RegisterGpr4FieldFlexio2_stop_ackEnumType = false

	// RegisterGpr4FieldFlexio2stopackEnumFlexio2_stop_ack_1 FLEXIO2 stop acknowledge is asserted (FLEXIO2 is in STOP mode)
	RegisterGpr4FieldFlexio2stopackEnumFlexio2_stop_ack_1 RegisterGpr4FieldFlexio2_stop_ackEnumType = true

	RegisterGpr4FieldFlexio2stopackShift = 29
	RegisterGpr4FieldFlexio2stopackMask  = 0x20000000
)

// GetFlexio2stopack FLEXIO2 stop acknowledge
func (r *RegisterGpr4Type) GetFlexio2stopack() RegisterGpr4FieldFlexio2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio2stopackMask) != 0
}

type RegisterGpr4FieldFlexio3_stop_ackEnumType bool

const (
	// RegisterGpr4FieldFlexio3stopackEnumFlexio3_stop_ack_0 FLEXIO3 stop acknowledge is not asserted
	RegisterGpr4FieldFlexio3stopackEnumFlexio3_stop_ack_0 RegisterGpr4FieldFlexio3_stop_ackEnumType = false

	// RegisterGpr4FieldFlexio3stopackEnumFlexio3_stop_ack_1 FLEXIO3 stop acknowledge is asserted
	RegisterGpr4FieldFlexio3stopackEnumFlexio3_stop_ack_1 RegisterGpr4FieldFlexio3_stop_ackEnumType = true

	RegisterGpr4FieldFlexio3stopackShift = 30
	RegisterGpr4FieldFlexio3stopackMask  = 0x40000000
)

// GetFlexio3stopack On-platform FLEXIO3 stop acknowledge
func (r *RegisterGpr4Type) GetFlexio3stopack() RegisterGpr4FieldFlexio3_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexio3stopackMask) != 0
}

type RegisterGpr4FieldFlexspi2_stop_ackEnumType bool

const (
	// RegisterGpr4FieldFlexspi2stopackEnumFlexspi2_stop_ack_0 FLEXSPI2 stop acknowledge is not asserted
	RegisterGpr4FieldFlexspi2stopackEnumFlexspi2_stop_ack_0 RegisterGpr4FieldFlexspi2_stop_ackEnumType = false

	// RegisterGpr4FieldFlexspi2stopackEnumFlexspi2_stop_ack_1 FLEXSPI2 stop acknowledge is asserted
	RegisterGpr4FieldFlexspi2stopackEnumFlexspi2_stop_ack_1 RegisterGpr4FieldFlexspi2_stop_ackEnumType = true

	RegisterGpr4FieldFlexspi2stopackShift = 31
	RegisterGpr4FieldFlexspi2stopackMask  = 0x80000000
)

// GetFlexspi2stopack FLEXSPI2 stop acknowledge
func (r *RegisterGpr4Type) GetFlexspi2stopack() RegisterGpr4FieldFlexspi2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr4FieldFlexspi2stopackMask) != 0
}

// RegisterGpr5Type GPR5 General Purpose Register
type RegisterGpr5Type uint32

func (r *RegisterGpr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr5FieldWdog1_maskEnumType bool

const (
	// RegisterGpr5FieldWdog1maskEnumWdog1_mask_0 WDOG1 Timeout behaves normally
	RegisterGpr5FieldWdog1maskEnumWdog1_mask_0 RegisterGpr5FieldWdog1_maskEnumType = false

	// RegisterGpr5FieldWdog1maskEnumWdog1_mask_1 WDOG1 Timeout is masked
	RegisterGpr5FieldWdog1maskEnumWdog1_mask_1 RegisterGpr5FieldWdog1_maskEnumType = true

	RegisterGpr5FieldWdog1maskShift = 6
	RegisterGpr5FieldWdog1maskMask  = 0x40
)

// GetWdog1mask WDOG1 Timeout Mask
func (r *RegisterGpr5Type) GetWdog1mask() RegisterGpr5FieldWdog1_maskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldWdog1maskMask) != 0
}

// SetWdog1mask WDOG1 Timeout Mask
func (r *RegisterGpr5Type) SetWdog1mask(value RegisterGpr5FieldWdog1_maskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldWdog1maskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldWdog1maskMask)
	}
}

type RegisterGpr5FieldWdog2_maskEnumType bool

const (
	// RegisterGpr5FieldWdog2maskEnumWdog2_mask_0 WDOG2 Timeout behaves normally
	RegisterGpr5FieldWdog2maskEnumWdog2_mask_0 RegisterGpr5FieldWdog2_maskEnumType = false

	// RegisterGpr5FieldWdog2maskEnumWdog2_mask_1 WDOG2 Timeout is masked
	RegisterGpr5FieldWdog2maskEnumWdog2_mask_1 RegisterGpr5FieldWdog2_maskEnumType = true

	RegisterGpr5FieldWdog2maskShift = 7
	RegisterGpr5FieldWdog2maskMask  = 0x80
)

// GetWdog2mask WDOG2 Timeout Mask
func (r *RegisterGpr5Type) GetWdog2mask() RegisterGpr5FieldWdog2_maskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldWdog2maskMask) != 0
}

// SetWdog2mask WDOG2 Timeout Mask
func (r *RegisterGpr5Type) SetWdog2mask(value RegisterGpr5FieldWdog2_maskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldWdog2maskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldWdog2maskMask)
	}
}

type RegisterGpr5FieldGpt2_capin1_selEnumType bool

const (
	// RegisterGpr5FieldGpt2capin1selEnumGpt2_capin1_sel_0 source from GPT2_CAPTURE1
	RegisterGpr5FieldGpt2capin1selEnumGpt2_capin1_sel_0 RegisterGpr5FieldGpt2_capin1_selEnumType = false

	// RegisterGpr5FieldGpt2capin1selEnumGpt2_capin1_sel_1 source from ENET_1588_EVENT3_OUT (chnnal 3 of IEEE 1588 timer)
	RegisterGpr5FieldGpt2capin1selEnumGpt2_capin1_sel_1 RegisterGpr5FieldGpt2_capin1_selEnumType = true

	RegisterGpr5FieldGpt2capin1selShift = 23
	RegisterGpr5FieldGpt2capin1selMask  = 0x800000
)

// GetGpt2capin1sel GPT2 input capture channel 1 source select
func (r *RegisterGpr5Type) GetGpt2capin1sel() RegisterGpr5FieldGpt2_capin1_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldGpt2capin1selMask) != 0
}

// SetGpt2capin1sel GPT2 input capture channel 1 source select
func (r *RegisterGpr5Type) SetGpt2capin1sel(value RegisterGpr5FieldGpt2_capin1_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldGpt2capin1selMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldGpt2capin1selMask)
	}
}

type RegisterGpr5FieldGpt2_capin2_selEnumType bool

const (
	// RegisterGpr5FieldGpt2capin2selEnumGpt2_capin2_sel_0 source from GPT2_CAPTURE2
	RegisterGpr5FieldGpt2capin2selEnumGpt2_capin2_sel_0 RegisterGpr5FieldGpt2_capin2_selEnumType = false

	// RegisterGpr5FieldGpt2capin2selEnumGpt2_capin2_sel_1 source from ENET2_1588_EVENT3_OUT (chnnal 3 of IEEE 1588 timer)
	RegisterGpr5FieldGpt2capin2selEnumGpt2_capin2_sel_1 RegisterGpr5FieldGpt2_capin2_selEnumType = true

	RegisterGpr5FieldGpt2capin2selShift = 24
	RegisterGpr5FieldGpt2capin2selMask  = 0x1000000
)

// GetGpt2capin2sel GPT2 input capture channel 2 source select
func (r *RegisterGpr5Type) GetGpt2capin2sel() RegisterGpr5FieldGpt2_capin2_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldGpt2capin2selMask) != 0
}

// SetGpt2capin2sel GPT2 input capture channel 2 source select
func (r *RegisterGpr5Type) SetGpt2capin2sel(value RegisterGpr5FieldGpt2_capin2_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldGpt2capin2selMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldGpt2capin2selMask)
	}
}

type RegisterGpr5FieldEnet_event3in_selEnumType bool

const (
	// RegisterGpr5FieldEnetevent3inselEnumEnet_event3in_sel_0 event3 source input from ENET_1588_EVENT3_IN
	RegisterGpr5FieldEnetevent3inselEnumEnet_event3in_sel_0 RegisterGpr5FieldEnet_event3in_selEnumType = false

	// RegisterGpr5FieldEnetevent3inselEnumEnet_event3in_sel_1 event3 source input from GPT2.GPT_COMPARE1
	RegisterGpr5FieldEnetevent3inselEnumEnet_event3in_sel_1 RegisterGpr5FieldEnet_event3in_selEnumType = true

	RegisterGpr5FieldEnetevent3inselShift = 25
	RegisterGpr5FieldEnetevent3inselMask  = 0x2000000
)

// GetEnetevent3insel ENET input timer event3 source select
func (r *RegisterGpr5Type) GetEnetevent3insel() RegisterGpr5FieldEnet_event3in_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldEnetevent3inselMask) != 0
}

// SetEnetevent3insel ENET input timer event3 source select
func (r *RegisterGpr5Type) SetEnetevent3insel(value RegisterGpr5FieldEnet_event3in_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldEnetevent3inselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldEnetevent3inselMask)
	}
}

type RegisterGpr5FieldEnet2_event3in_selEnumType bool

const (
	// RegisterGpr5FieldEnet2event3inselEnumEnet2_event3in_sel_0 event3 source input from ENET2_1588_EVENT3_IN
	RegisterGpr5FieldEnet2event3inselEnumEnet2_event3in_sel_0 RegisterGpr5FieldEnet2_event3in_selEnumType = false

	// RegisterGpr5FieldEnet2event3inselEnumEnet2_event3in_sel_1 event3 source input from GPT2.GPT_COMPARE2
	RegisterGpr5FieldEnet2event3inselEnumEnet2_event3in_sel_1 RegisterGpr5FieldEnet2_event3in_selEnumType = true

	RegisterGpr5FieldEnet2event3inselShift = 26
	RegisterGpr5FieldEnet2event3inselMask  = 0x4000000
)

// GetEnet2event3insel ENET2 input timer event3 source select
func (r *RegisterGpr5Type) GetEnet2event3insel() RegisterGpr5FieldEnet2_event3in_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldEnet2event3inselMask) != 0
}

// SetEnet2event3insel ENET2 input timer event3 source select
func (r *RegisterGpr5Type) SetEnet2event3insel(value RegisterGpr5FieldEnet2_event3in_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldEnet2event3inselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldEnet2event3inselMask)
	}
}

type RegisterGpr5FieldVref_1m_clk_gpt1EnumType bool

const (
	// RegisterGpr5FieldVref1mclkgpt1EnumVref_1m_clk_gpt1_0 GPT1 ipg_clk_highfreq driven by IPG_PERCLK
	RegisterGpr5FieldVref1mclkgpt1EnumVref_1m_clk_gpt1_0 RegisterGpr5FieldVref_1m_clk_gpt1EnumType = false

	// RegisterGpr5FieldVref1mclkgpt1EnumVref_1m_clk_gpt1_1 GPT1 ipg_clk_highfreq driven by anatop 1 MHz clock
	RegisterGpr5FieldVref1mclkgpt1EnumVref_1m_clk_gpt1_1 RegisterGpr5FieldVref_1m_clk_gpt1EnumType = true

	RegisterGpr5FieldVref1mclkgpt1Shift = 28
	RegisterGpr5FieldVref1mclkgpt1Mask  = 0x10000000
)

// GetVref1mclkgpt1 GPT1 1 MHz clock source select
func (r *RegisterGpr5Type) GetVref1mclkgpt1() RegisterGpr5FieldVref_1m_clk_gpt1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldVref1mclkgpt1Mask) != 0
}

// SetVref1mclkgpt1 GPT1 1 MHz clock source select
func (r *RegisterGpr5Type) SetVref1mclkgpt1(value RegisterGpr5FieldVref_1m_clk_gpt1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldVref1mclkgpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldVref1mclkgpt1Mask)
	}
}

type RegisterGpr5FieldVref_1m_clk_gpt2EnumType bool

const (
	// RegisterGpr5FieldVref1mclkgpt2EnumVref_1m_clk_gpt2_0 GPT2 ipg_clk_highfreq driven by IPG_PERCLK
	RegisterGpr5FieldVref1mclkgpt2EnumVref_1m_clk_gpt2_0 RegisterGpr5FieldVref_1m_clk_gpt2EnumType = false

	// RegisterGpr5FieldVref1mclkgpt2EnumVref_1m_clk_gpt2_1 GPT2 ipg_clk_highfreq driven by anatop 1 MHz clock
	RegisterGpr5FieldVref1mclkgpt2EnumVref_1m_clk_gpt2_1 RegisterGpr5FieldVref_1m_clk_gpt2EnumType = true

	RegisterGpr5FieldVref1mclkgpt2Shift = 29
	RegisterGpr5FieldVref1mclkgpt2Mask  = 0x20000000
)

// GetVref1mclkgpt2 GPT2 1 MHz clock source select
func (r *RegisterGpr5Type) GetVref1mclkgpt2() RegisterGpr5FieldVref_1m_clk_gpt2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr5FieldVref1mclkgpt2Mask) != 0
}

// SetVref1mclkgpt2 GPT2 1 MHz clock source select
func (r *RegisterGpr5Type) SetVref1mclkgpt2(value RegisterGpr5FieldVref_1m_clk_gpt2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr5FieldVref1mclkgpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr5FieldVref1mclkgpt2Mask)
	}
}

// RegisterGpr6Type GPR6 General Purpose Register
type RegisterGpr6Type uint32

func (r *RegisterGpr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr6FieldQtimer1_trm0_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer1trm0inputselEnumQtimer1_trm0_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer1trm0inputselEnumQtimer1_trm0_input_sel_0 RegisterGpr6FieldQtimer1_trm0_input_selEnumType = false

	// RegisterGpr6FieldQtimer1trm0inputselEnumQtimer1_trm0_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer1trm0inputselEnumQtimer1_trm0_input_sel_1 RegisterGpr6FieldQtimer1_trm0_input_selEnumType = true

	RegisterGpr6FieldQtimer1trm0inputselShift = 0
	RegisterGpr6FieldQtimer1trm0inputselMask  = 0x1
)

// GetQtimer1trm0inputsel QTIMER1 TMR0 input select
func (r *RegisterGpr6Type) GetQtimer1trm0inputsel() RegisterGpr6FieldQtimer1_trm0_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer1trm0inputselMask) != 0
}

// SetQtimer1trm0inputsel QTIMER1 TMR0 input select
func (r *RegisterGpr6Type) SetQtimer1trm0inputsel(value RegisterGpr6FieldQtimer1_trm0_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer1trm0inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer1trm0inputselMask)
	}
}

type RegisterGpr6FieldQtimer1_trm1_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer1trm1inputselEnumQtimer1_trm1_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer1trm1inputselEnumQtimer1_trm1_input_sel_0 RegisterGpr6FieldQtimer1_trm1_input_selEnumType = false

	// RegisterGpr6FieldQtimer1trm1inputselEnumQtimer1_trm1_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer1trm1inputselEnumQtimer1_trm1_input_sel_1 RegisterGpr6FieldQtimer1_trm1_input_selEnumType = true

	RegisterGpr6FieldQtimer1trm1inputselShift = 1
	RegisterGpr6FieldQtimer1trm1inputselMask  = 0x2
)

// GetQtimer1trm1inputsel QTIMER1 TMR1 input select
func (r *RegisterGpr6Type) GetQtimer1trm1inputsel() RegisterGpr6FieldQtimer1_trm1_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer1trm1inputselMask) != 0
}

// SetQtimer1trm1inputsel QTIMER1 TMR1 input select
func (r *RegisterGpr6Type) SetQtimer1trm1inputsel(value RegisterGpr6FieldQtimer1_trm1_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer1trm1inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer1trm1inputselMask)
	}
}

type RegisterGpr6FieldQtimer1_trm2_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer1trm2inputselEnumQtimer1_trm2_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer1trm2inputselEnumQtimer1_trm2_input_sel_0 RegisterGpr6FieldQtimer1_trm2_input_selEnumType = false

	// RegisterGpr6FieldQtimer1trm2inputselEnumQtimer1_trm2_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer1trm2inputselEnumQtimer1_trm2_input_sel_1 RegisterGpr6FieldQtimer1_trm2_input_selEnumType = true

	RegisterGpr6FieldQtimer1trm2inputselShift = 2
	RegisterGpr6FieldQtimer1trm2inputselMask  = 0x4
)

// GetQtimer1trm2inputsel QTIMER1 TMR2 input select
func (r *RegisterGpr6Type) GetQtimer1trm2inputsel() RegisterGpr6FieldQtimer1_trm2_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer1trm2inputselMask) != 0
}

// SetQtimer1trm2inputsel QTIMER1 TMR2 input select
func (r *RegisterGpr6Type) SetQtimer1trm2inputsel(value RegisterGpr6FieldQtimer1_trm2_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer1trm2inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer1trm2inputselMask)
	}
}

type RegisterGpr6FieldQtimer1_trm3_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer1trm3inputselEnumQtimer1_trm3_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer1trm3inputselEnumQtimer1_trm3_input_sel_0 RegisterGpr6FieldQtimer1_trm3_input_selEnumType = false

	// RegisterGpr6FieldQtimer1trm3inputselEnumQtimer1_trm3_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer1trm3inputselEnumQtimer1_trm3_input_sel_1 RegisterGpr6FieldQtimer1_trm3_input_selEnumType = true

	RegisterGpr6FieldQtimer1trm3inputselShift = 3
	RegisterGpr6FieldQtimer1trm3inputselMask  = 0x8
)

// GetQtimer1trm3inputsel QTIMER1 TMR3 input select
func (r *RegisterGpr6Type) GetQtimer1trm3inputsel() RegisterGpr6FieldQtimer1_trm3_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer1trm3inputselMask) != 0
}

// SetQtimer1trm3inputsel QTIMER1 TMR3 input select
func (r *RegisterGpr6Type) SetQtimer1trm3inputsel(value RegisterGpr6FieldQtimer1_trm3_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer1trm3inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer1trm3inputselMask)
	}
}

type RegisterGpr6FieldQtimer2_trm0_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer2trm0inputselEnumQtimer2_trm0_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer2trm0inputselEnumQtimer2_trm0_input_sel_0 RegisterGpr6FieldQtimer2_trm0_input_selEnumType = false

	// RegisterGpr6FieldQtimer2trm0inputselEnumQtimer2_trm0_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer2trm0inputselEnumQtimer2_trm0_input_sel_1 RegisterGpr6FieldQtimer2_trm0_input_selEnumType = true

	RegisterGpr6FieldQtimer2trm0inputselShift = 4
	RegisterGpr6FieldQtimer2trm0inputselMask  = 0x10
)

// GetQtimer2trm0inputsel QTIMER2 TMR0 input select
func (r *RegisterGpr6Type) GetQtimer2trm0inputsel() RegisterGpr6FieldQtimer2_trm0_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer2trm0inputselMask) != 0
}

// SetQtimer2trm0inputsel QTIMER2 TMR0 input select
func (r *RegisterGpr6Type) SetQtimer2trm0inputsel(value RegisterGpr6FieldQtimer2_trm0_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer2trm0inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer2trm0inputselMask)
	}
}

type RegisterGpr6FieldQtimer2_trm1_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer2trm1inputselEnumQtimer2_trm1_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer2trm1inputselEnumQtimer2_trm1_input_sel_0 RegisterGpr6FieldQtimer2_trm1_input_selEnumType = false

	// RegisterGpr6FieldQtimer2trm1inputselEnumQtimer2_trm1_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer2trm1inputselEnumQtimer2_trm1_input_sel_1 RegisterGpr6FieldQtimer2_trm1_input_selEnumType = true

	RegisterGpr6FieldQtimer2trm1inputselShift = 5
	RegisterGpr6FieldQtimer2trm1inputselMask  = 0x20
)

// GetQtimer2trm1inputsel QTIMER2 TMR1 input select
func (r *RegisterGpr6Type) GetQtimer2trm1inputsel() RegisterGpr6FieldQtimer2_trm1_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer2trm1inputselMask) != 0
}

// SetQtimer2trm1inputsel QTIMER2 TMR1 input select
func (r *RegisterGpr6Type) SetQtimer2trm1inputsel(value RegisterGpr6FieldQtimer2_trm1_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer2trm1inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer2trm1inputselMask)
	}
}

type RegisterGpr6FieldQtimer2_trm2_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer2trm2inputselEnumQtimer2_trm2_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer2trm2inputselEnumQtimer2_trm2_input_sel_0 RegisterGpr6FieldQtimer2_trm2_input_selEnumType = false

	// RegisterGpr6FieldQtimer2trm2inputselEnumQtimer2_trm2_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer2trm2inputselEnumQtimer2_trm2_input_sel_1 RegisterGpr6FieldQtimer2_trm2_input_selEnumType = true

	RegisterGpr6FieldQtimer2trm2inputselShift = 6
	RegisterGpr6FieldQtimer2trm2inputselMask  = 0x40
)

// GetQtimer2trm2inputsel QTIMER2 TMR2 input select
func (r *RegisterGpr6Type) GetQtimer2trm2inputsel() RegisterGpr6FieldQtimer2_trm2_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer2trm2inputselMask) != 0
}

// SetQtimer2trm2inputsel QTIMER2 TMR2 input select
func (r *RegisterGpr6Type) SetQtimer2trm2inputsel(value RegisterGpr6FieldQtimer2_trm2_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer2trm2inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer2trm2inputselMask)
	}
}

type RegisterGpr6FieldQtimer2_trm3_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer2trm3inputselEnumQtimer2_trm3_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer2trm3inputselEnumQtimer2_trm3_input_sel_0 RegisterGpr6FieldQtimer2_trm3_input_selEnumType = false

	// RegisterGpr6FieldQtimer2trm3inputselEnumQtimer2_trm3_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer2trm3inputselEnumQtimer2_trm3_input_sel_1 RegisterGpr6FieldQtimer2_trm3_input_selEnumType = true

	RegisterGpr6FieldQtimer2trm3inputselShift = 7
	RegisterGpr6FieldQtimer2trm3inputselMask  = 0x80
)

// GetQtimer2trm3inputsel QTIMER2 TMR3 input select
func (r *RegisterGpr6Type) GetQtimer2trm3inputsel() RegisterGpr6FieldQtimer2_trm3_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer2trm3inputselMask) != 0
}

// SetQtimer2trm3inputsel QTIMER2 TMR3 input select
func (r *RegisterGpr6Type) SetQtimer2trm3inputsel(value RegisterGpr6FieldQtimer2_trm3_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer2trm3inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer2trm3inputselMask)
	}
}

type RegisterGpr6FieldQtimer3_trm0_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer3trm0inputselEnumQtimer3_trm0_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer3trm0inputselEnumQtimer3_trm0_input_sel_0 RegisterGpr6FieldQtimer3_trm0_input_selEnumType = false

	// RegisterGpr6FieldQtimer3trm0inputselEnumQtimer3_trm0_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer3trm0inputselEnumQtimer3_trm0_input_sel_1 RegisterGpr6FieldQtimer3_trm0_input_selEnumType = true

	RegisterGpr6FieldQtimer3trm0inputselShift = 8
	RegisterGpr6FieldQtimer3trm0inputselMask  = 0x100
)

// GetQtimer3trm0inputsel QTIMER3 TMR0 input select
func (r *RegisterGpr6Type) GetQtimer3trm0inputsel() RegisterGpr6FieldQtimer3_trm0_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer3trm0inputselMask) != 0
}

// SetQtimer3trm0inputsel QTIMER3 TMR0 input select
func (r *RegisterGpr6Type) SetQtimer3trm0inputsel(value RegisterGpr6FieldQtimer3_trm0_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer3trm0inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer3trm0inputselMask)
	}
}

type RegisterGpr6FieldQtimer3_trm1_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer3trm1inputselEnumQtimer3_trm1_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer3trm1inputselEnumQtimer3_trm1_input_sel_0 RegisterGpr6FieldQtimer3_trm1_input_selEnumType = false

	// RegisterGpr6FieldQtimer3trm1inputselEnumQtimer3_trm1_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer3trm1inputselEnumQtimer3_trm1_input_sel_1 RegisterGpr6FieldQtimer3_trm1_input_selEnumType = true

	RegisterGpr6FieldQtimer3trm1inputselShift = 9
	RegisterGpr6FieldQtimer3trm1inputselMask  = 0x200
)

// GetQtimer3trm1inputsel QTIMER3 TMR1 input select
func (r *RegisterGpr6Type) GetQtimer3trm1inputsel() RegisterGpr6FieldQtimer3_trm1_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer3trm1inputselMask) != 0
}

// SetQtimer3trm1inputsel QTIMER3 TMR1 input select
func (r *RegisterGpr6Type) SetQtimer3trm1inputsel(value RegisterGpr6FieldQtimer3_trm1_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer3trm1inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer3trm1inputselMask)
	}
}

type RegisterGpr6FieldQtimer3_trm2_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer3trm2inputselEnumQtimer3_trm2_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer3trm2inputselEnumQtimer3_trm2_input_sel_0 RegisterGpr6FieldQtimer3_trm2_input_selEnumType = false

	// RegisterGpr6FieldQtimer3trm2inputselEnumQtimer3_trm2_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer3trm2inputselEnumQtimer3_trm2_input_sel_1 RegisterGpr6FieldQtimer3_trm2_input_selEnumType = true

	RegisterGpr6FieldQtimer3trm2inputselShift = 10
	RegisterGpr6FieldQtimer3trm2inputselMask  = 0x400
)

// GetQtimer3trm2inputsel QTIMER3 TMR2 input select
func (r *RegisterGpr6Type) GetQtimer3trm2inputsel() RegisterGpr6FieldQtimer3_trm2_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer3trm2inputselMask) != 0
}

// SetQtimer3trm2inputsel QTIMER3 TMR2 input select
func (r *RegisterGpr6Type) SetQtimer3trm2inputsel(value RegisterGpr6FieldQtimer3_trm2_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer3trm2inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer3trm2inputselMask)
	}
}

type RegisterGpr6FieldQtimer3_trm3_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer3trm3inputselEnumQtimer3_trm3_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer3trm3inputselEnumQtimer3_trm3_input_sel_0 RegisterGpr6FieldQtimer3_trm3_input_selEnumType = false

	// RegisterGpr6FieldQtimer3trm3inputselEnumQtimer3_trm3_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer3trm3inputselEnumQtimer3_trm3_input_sel_1 RegisterGpr6FieldQtimer3_trm3_input_selEnumType = true

	RegisterGpr6FieldQtimer3trm3inputselShift = 11
	RegisterGpr6FieldQtimer3trm3inputselMask  = 0x800
)

// GetQtimer3trm3inputsel QTIMER3 TMR3 input select
func (r *RegisterGpr6Type) GetQtimer3trm3inputsel() RegisterGpr6FieldQtimer3_trm3_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer3trm3inputselMask) != 0
}

// SetQtimer3trm3inputsel QTIMER3 TMR3 input select
func (r *RegisterGpr6Type) SetQtimer3trm3inputsel(value RegisterGpr6FieldQtimer3_trm3_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer3trm3inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer3trm3inputselMask)
	}
}

type RegisterGpr6FieldQtimer4_trm0_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer4trm0inputselEnumQtimer4_trm0_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer4trm0inputselEnumQtimer4_trm0_input_sel_0 RegisterGpr6FieldQtimer4_trm0_input_selEnumType = false

	// RegisterGpr6FieldQtimer4trm0inputselEnumQtimer4_trm0_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer4trm0inputselEnumQtimer4_trm0_input_sel_1 RegisterGpr6FieldQtimer4_trm0_input_selEnumType = true

	RegisterGpr6FieldQtimer4trm0inputselShift = 12
	RegisterGpr6FieldQtimer4trm0inputselMask  = 0x1000
)

// GetQtimer4trm0inputsel QTIMER4 TMR0 input select
func (r *RegisterGpr6Type) GetQtimer4trm0inputsel() RegisterGpr6FieldQtimer4_trm0_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer4trm0inputselMask) != 0
}

// SetQtimer4trm0inputsel QTIMER4 TMR0 input select
func (r *RegisterGpr6Type) SetQtimer4trm0inputsel(value RegisterGpr6FieldQtimer4_trm0_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer4trm0inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer4trm0inputselMask)
	}
}

type RegisterGpr6FieldQtimer4_trm1_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer4trm1inputselEnumQtimer4_trm1_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer4trm1inputselEnumQtimer4_trm1_input_sel_0 RegisterGpr6FieldQtimer4_trm1_input_selEnumType = false

	// RegisterGpr6FieldQtimer4trm1inputselEnumQtimer4_trm1_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer4trm1inputselEnumQtimer4_trm1_input_sel_1 RegisterGpr6FieldQtimer4_trm1_input_selEnumType = true

	RegisterGpr6FieldQtimer4trm1inputselShift = 13
	RegisterGpr6FieldQtimer4trm1inputselMask  = 0x2000
)

// GetQtimer4trm1inputsel QTIMER4 TMR1 input select
func (r *RegisterGpr6Type) GetQtimer4trm1inputsel() RegisterGpr6FieldQtimer4_trm1_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer4trm1inputselMask) != 0
}

// SetQtimer4trm1inputsel QTIMER4 TMR1 input select
func (r *RegisterGpr6Type) SetQtimer4trm1inputsel(value RegisterGpr6FieldQtimer4_trm1_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer4trm1inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer4trm1inputselMask)
	}
}

type RegisterGpr6FieldQtimer4_trm2_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer4trm2inputselEnumQtimer4_trm2_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer4trm2inputselEnumQtimer4_trm2_input_sel_0 RegisterGpr6FieldQtimer4_trm2_input_selEnumType = false

	// RegisterGpr6FieldQtimer4trm2inputselEnumQtimer4_trm2_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer4trm2inputselEnumQtimer4_trm2_input_sel_1 RegisterGpr6FieldQtimer4_trm2_input_selEnumType = true

	RegisterGpr6FieldQtimer4trm2inputselShift = 14
	RegisterGpr6FieldQtimer4trm2inputselMask  = 0x4000
)

// GetQtimer4trm2inputsel QTIMER4 TMR2 input select
func (r *RegisterGpr6Type) GetQtimer4trm2inputsel() RegisterGpr6FieldQtimer4_trm2_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer4trm2inputselMask) != 0
}

// SetQtimer4trm2inputsel QTIMER4 TMR2 input select
func (r *RegisterGpr6Type) SetQtimer4trm2inputsel(value RegisterGpr6FieldQtimer4_trm2_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer4trm2inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer4trm2inputselMask)
	}
}

type RegisterGpr6FieldQtimer4_trm3_input_selEnumType bool

const (
	// RegisterGpr6FieldQtimer4trm3inputselEnumQtimer4_trm3_input_sel_0 input from IOMUX
	RegisterGpr6FieldQtimer4trm3inputselEnumQtimer4_trm3_input_sel_0 RegisterGpr6FieldQtimer4_trm3_input_selEnumType = false

	// RegisterGpr6FieldQtimer4trm3inputselEnumQtimer4_trm3_input_sel_1 input from XBAR
	RegisterGpr6FieldQtimer4trm3inputselEnumQtimer4_trm3_input_sel_1 RegisterGpr6FieldQtimer4_trm3_input_selEnumType = true

	RegisterGpr6FieldQtimer4trm3inputselShift = 15
	RegisterGpr6FieldQtimer4trm3inputselMask  = 0x8000
)

// GetQtimer4trm3inputsel QTIMER4 TMR3 input select
func (r *RegisterGpr6Type) GetQtimer4trm3inputsel() RegisterGpr6FieldQtimer4_trm3_input_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldQtimer4trm3inputselMask) != 0
}

// SetQtimer4trm3inputsel QTIMER4 TMR3 input select
func (r *RegisterGpr6Type) SetQtimer4trm3inputsel(value RegisterGpr6FieldQtimer4_trm3_input_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldQtimer4trm3inputselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldQtimer4trm3inputselMask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_4EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel4EnumIomuxc_xbar_dir_sel_4_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel4EnumIomuxc_xbar_dir_sel_4_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_4EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel4EnumIomuxc_xbar_dir_sel_4_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel4EnumIomuxc_xbar_dir_sel_4_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_4EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel4Shift = 16
	RegisterGpr6FieldIomuxcxbardirsel4Mask  = 0x10000
)

// GetIomuxcxbardirsel4 IOMUXC XBAR_INOUT4 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel4() RegisterGpr6FieldIomuxc_xbar_dir_sel_4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel4Mask) != 0
}

// SetIomuxcxbardirsel4 IOMUXC XBAR_INOUT4 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel4(value RegisterGpr6FieldIomuxc_xbar_dir_sel_4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel4Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_5EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel5EnumIomuxc_xbar_dir_sel_5_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel5EnumIomuxc_xbar_dir_sel_5_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_5EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel5EnumIomuxc_xbar_dir_sel_5_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel5EnumIomuxc_xbar_dir_sel_5_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_5EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel5Shift = 17
	RegisterGpr6FieldIomuxcxbardirsel5Mask  = 0x20000
)

// GetIomuxcxbardirsel5 IOMUXC XBAR_INOUT5 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel5() RegisterGpr6FieldIomuxc_xbar_dir_sel_5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel5Mask) != 0
}

// SetIomuxcxbardirsel5 IOMUXC XBAR_INOUT5 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel5(value RegisterGpr6FieldIomuxc_xbar_dir_sel_5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel5Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_6EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel6EnumIomuxc_xbar_dir_sel_6_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel6EnumIomuxc_xbar_dir_sel_6_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_6EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel6EnumIomuxc_xbar_dir_sel_6_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel6EnumIomuxc_xbar_dir_sel_6_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_6EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel6Shift = 18
	RegisterGpr6FieldIomuxcxbardirsel6Mask  = 0x40000
)

// GetIomuxcxbardirsel6 IOMUXC XBAR_INOUT6 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel6() RegisterGpr6FieldIomuxc_xbar_dir_sel_6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel6Mask) != 0
}

// SetIomuxcxbardirsel6 IOMUXC XBAR_INOUT6 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel6(value RegisterGpr6FieldIomuxc_xbar_dir_sel_6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel6Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_7EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel7EnumIomuxc_xbar_dir_sel_7_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel7EnumIomuxc_xbar_dir_sel_7_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_7EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel7EnumIomuxc_xbar_dir_sel_7_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel7EnumIomuxc_xbar_dir_sel_7_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_7EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel7Shift = 19
	RegisterGpr6FieldIomuxcxbardirsel7Mask  = 0x80000
)

// GetIomuxcxbardirsel7 IOMUXC XBAR_INOUT7 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel7() RegisterGpr6FieldIomuxc_xbar_dir_sel_7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel7Mask) != 0
}

// SetIomuxcxbardirsel7 IOMUXC XBAR_INOUT7 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel7(value RegisterGpr6FieldIomuxc_xbar_dir_sel_7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel7Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_8EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel8EnumIomuxc_xbar_dir_sel_8_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel8EnumIomuxc_xbar_dir_sel_8_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_8EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel8EnumIomuxc_xbar_dir_sel_8_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel8EnumIomuxc_xbar_dir_sel_8_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_8EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel8Shift = 20
	RegisterGpr6FieldIomuxcxbardirsel8Mask  = 0x100000
)

// GetIomuxcxbardirsel8 IOMUXC XBAR_INOUT8 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel8() RegisterGpr6FieldIomuxc_xbar_dir_sel_8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel8Mask) != 0
}

// SetIomuxcxbardirsel8 IOMUXC XBAR_INOUT8 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel8(value RegisterGpr6FieldIomuxc_xbar_dir_sel_8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel8Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_9EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel9EnumIomuxc_xbar_dir_sel_9_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel9EnumIomuxc_xbar_dir_sel_9_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_9EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel9EnumIomuxc_xbar_dir_sel_9_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel9EnumIomuxc_xbar_dir_sel_9_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_9EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel9Shift = 21
	RegisterGpr6FieldIomuxcxbardirsel9Mask  = 0x200000
)

// GetIomuxcxbardirsel9 IOMUXC XBAR_INOUT9 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel9() RegisterGpr6FieldIomuxc_xbar_dir_sel_9EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel9Mask) != 0
}

// SetIomuxcxbardirsel9 IOMUXC XBAR_INOUT9 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel9(value RegisterGpr6FieldIomuxc_xbar_dir_sel_9EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel9Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_10EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel10EnumIomuxc_xbar_dir_sel_10_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel10EnumIomuxc_xbar_dir_sel_10_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_10EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel10EnumIomuxc_xbar_dir_sel_10_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel10EnumIomuxc_xbar_dir_sel_10_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_10EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel10Shift = 22
	RegisterGpr6FieldIomuxcxbardirsel10Mask  = 0x400000
)

// GetIomuxcxbardirsel10 IOMUXC XBAR_INOUT10 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel10() RegisterGpr6FieldIomuxc_xbar_dir_sel_10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel10Mask) != 0
}

// SetIomuxcxbardirsel10 IOMUXC XBAR_INOUT10 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel10(value RegisterGpr6FieldIomuxc_xbar_dir_sel_10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel10Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_11EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel11EnumIomuxc_xbar_dir_sel_11_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel11EnumIomuxc_xbar_dir_sel_11_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_11EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel11EnumIomuxc_xbar_dir_sel_11_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel11EnumIomuxc_xbar_dir_sel_11_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_11EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel11Shift = 23
	RegisterGpr6FieldIomuxcxbardirsel11Mask  = 0x800000
)

// GetIomuxcxbardirsel11 IOMUXC XBAR_INOUT11 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel11() RegisterGpr6FieldIomuxc_xbar_dir_sel_11EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel11Mask) != 0
}

// SetIomuxcxbardirsel11 IOMUXC XBAR_INOUT11 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel11(value RegisterGpr6FieldIomuxc_xbar_dir_sel_11EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel11Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_12EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel12EnumIomuxc_xbar_dir_sel_12_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel12EnumIomuxc_xbar_dir_sel_12_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_12EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel12EnumIomuxc_xbar_dir_sel_12_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel12EnumIomuxc_xbar_dir_sel_12_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_12EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel12Shift = 24
	RegisterGpr6FieldIomuxcxbardirsel12Mask  = 0x1000000
)

// GetIomuxcxbardirsel12 IOMUXC XBAR_INOUT12 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel12() RegisterGpr6FieldIomuxc_xbar_dir_sel_12EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel12Mask) != 0
}

// SetIomuxcxbardirsel12 IOMUXC XBAR_INOUT12 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel12(value RegisterGpr6FieldIomuxc_xbar_dir_sel_12EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel12Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_13EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel13EnumIomuxc_xbar_dir_sel_13_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel13EnumIomuxc_xbar_dir_sel_13_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_13EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel13EnumIomuxc_xbar_dir_sel_13_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel13EnumIomuxc_xbar_dir_sel_13_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_13EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel13Shift = 25
	RegisterGpr6FieldIomuxcxbardirsel13Mask  = 0x2000000
)

// GetIomuxcxbardirsel13 IOMUXC XBAR_INOUT13 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel13() RegisterGpr6FieldIomuxc_xbar_dir_sel_13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel13Mask) != 0
}

// SetIomuxcxbardirsel13 IOMUXC XBAR_INOUT13 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel13(value RegisterGpr6FieldIomuxc_xbar_dir_sel_13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel13Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_14EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel14EnumIomuxc_xbar_dir_sel_14_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel14EnumIomuxc_xbar_dir_sel_14_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_14EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel14EnumIomuxc_xbar_dir_sel_14_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel14EnumIomuxc_xbar_dir_sel_14_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_14EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel14Shift = 26
	RegisterGpr6FieldIomuxcxbardirsel14Mask  = 0x4000000
)

// GetIomuxcxbardirsel14 IOMUXC XBAR_INOUT14 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel14() RegisterGpr6FieldIomuxc_xbar_dir_sel_14EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel14Mask) != 0
}

// SetIomuxcxbardirsel14 IOMUXC XBAR_INOUT14 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel14(value RegisterGpr6FieldIomuxc_xbar_dir_sel_14EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel14Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_15EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel15EnumIomuxc_xbar_dir_sel_15_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel15EnumIomuxc_xbar_dir_sel_15_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_15EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel15EnumIomuxc_xbar_dir_sel_15_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel15EnumIomuxc_xbar_dir_sel_15_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_15EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel15Shift = 27
	RegisterGpr6FieldIomuxcxbardirsel15Mask  = 0x8000000
)

// GetIomuxcxbardirsel15 IOMUXC XBAR_INOUT15 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel15() RegisterGpr6FieldIomuxc_xbar_dir_sel_15EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel15Mask) != 0
}

// SetIomuxcxbardirsel15 IOMUXC XBAR_INOUT15 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel15(value RegisterGpr6FieldIomuxc_xbar_dir_sel_15EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel15Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_16EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel16EnumIomuxc_xbar_dir_sel_16_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel16EnumIomuxc_xbar_dir_sel_16_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_16EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel16EnumIomuxc_xbar_dir_sel_16_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel16EnumIomuxc_xbar_dir_sel_16_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_16EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel16Shift = 28
	RegisterGpr6FieldIomuxcxbardirsel16Mask  = 0x10000000
)

// GetIomuxcxbardirsel16 IOMUXC XBAR_INOUT16 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel16() RegisterGpr6FieldIomuxc_xbar_dir_sel_16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel16Mask) != 0
}

// SetIomuxcxbardirsel16 IOMUXC XBAR_INOUT16 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel16(value RegisterGpr6FieldIomuxc_xbar_dir_sel_16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel16Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_17EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel17EnumIomuxc_xbar_dir_sel_17_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel17EnumIomuxc_xbar_dir_sel_17_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_17EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel17EnumIomuxc_xbar_dir_sel_17_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel17EnumIomuxc_xbar_dir_sel_17_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_17EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel17Shift = 29
	RegisterGpr6FieldIomuxcxbardirsel17Mask  = 0x20000000
)

// GetIomuxcxbardirsel17 IOMUXC XBAR_INOUT17 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel17() RegisterGpr6FieldIomuxc_xbar_dir_sel_17EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel17Mask) != 0
}

// SetIomuxcxbardirsel17 IOMUXC XBAR_INOUT17 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel17(value RegisterGpr6FieldIomuxc_xbar_dir_sel_17EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel17Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_18EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel18EnumIomuxc_xbar_dir_sel_18_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel18EnumIomuxc_xbar_dir_sel_18_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_18EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel18EnumIomuxc_xbar_dir_sel_18_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel18EnumIomuxc_xbar_dir_sel_18_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_18EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel18Shift = 30
	RegisterGpr6FieldIomuxcxbardirsel18Mask  = 0x40000000
)

// GetIomuxcxbardirsel18 IOMUXC XBAR_INOUT18 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel18() RegisterGpr6FieldIomuxc_xbar_dir_sel_18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel18Mask) != 0
}

// SetIomuxcxbardirsel18 IOMUXC XBAR_INOUT18 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel18(value RegisterGpr6FieldIomuxc_xbar_dir_sel_18EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel18Mask)
	}
}

type RegisterGpr6FieldIomuxc_xbar_dir_sel_19EnumType bool

const (
	// RegisterGpr6FieldIomuxcxbardirsel19EnumIomuxc_xbar_dir_sel_19_0 XBAR_INOUT as input
	RegisterGpr6FieldIomuxcxbardirsel19EnumIomuxc_xbar_dir_sel_19_0 RegisterGpr6FieldIomuxc_xbar_dir_sel_19EnumType = false

	// RegisterGpr6FieldIomuxcxbardirsel19EnumIomuxc_xbar_dir_sel_19_1 XBAR_INOUT as output
	RegisterGpr6FieldIomuxcxbardirsel19EnumIomuxc_xbar_dir_sel_19_1 RegisterGpr6FieldIomuxc_xbar_dir_sel_19EnumType = true

	RegisterGpr6FieldIomuxcxbardirsel19Shift = 31
	RegisterGpr6FieldIomuxcxbardirsel19Mask  = 0x80000000
)

// GetIomuxcxbardirsel19 IOMUXC XBAR_INOUT19 function direction select
func (r *RegisterGpr6Type) GetIomuxcxbardirsel19() RegisterGpr6FieldIomuxc_xbar_dir_sel_19EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr6FieldIomuxcxbardirsel19Mask) != 0
}

// SetIomuxcxbardirsel19 IOMUXC XBAR_INOUT19 function direction select
func (r *RegisterGpr6Type) SetIomuxcxbardirsel19(value RegisterGpr6FieldIomuxc_xbar_dir_sel_19EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr6FieldIomuxcxbardirsel19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr6FieldIomuxcxbardirsel19Mask)
	}
}

// RegisterGpr7Type GPR7 General Purpose Register
type RegisterGpr7Type uint32

func (r *RegisterGpr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr7FieldLpi2c1_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpi2c1stopreqEnumLpi2c1_stop_req_0 stop request off
	RegisterGpr7FieldLpi2c1stopreqEnumLpi2c1_stop_req_0 RegisterGpr7FieldLpi2c1_stop_reqEnumType = false

	// RegisterGpr7FieldLpi2c1stopreqEnumLpi2c1_stop_req_1 stop request on
	RegisterGpr7FieldLpi2c1stopreqEnumLpi2c1_stop_req_1 RegisterGpr7FieldLpi2c1_stop_reqEnumType = true

	RegisterGpr7FieldLpi2c1stopreqShift = 0
	RegisterGpr7FieldLpi2c1stopreqMask  = 0x1
)

// GetLpi2c1stopreq LPI2C1 stop request
func (r *RegisterGpr7Type) GetLpi2c1stopreq() RegisterGpr7FieldLpi2c1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c1stopreqMask) != 0
}

// SetLpi2c1stopreq LPI2C1 stop request
func (r *RegisterGpr7Type) SetLpi2c1stopreq(value RegisterGpr7FieldLpi2c1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpi2c1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpi2c1stopreqMask)
	}
}

type RegisterGpr7FieldLpi2c2_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpi2c2stopreqEnumLpi2c2_stop_req_0 stop request off
	RegisterGpr7FieldLpi2c2stopreqEnumLpi2c2_stop_req_0 RegisterGpr7FieldLpi2c2_stop_reqEnumType = false

	// RegisterGpr7FieldLpi2c2stopreqEnumLpi2c2_stop_req_1 stop request on
	RegisterGpr7FieldLpi2c2stopreqEnumLpi2c2_stop_req_1 RegisterGpr7FieldLpi2c2_stop_reqEnumType = true

	RegisterGpr7FieldLpi2c2stopreqShift = 1
	RegisterGpr7FieldLpi2c2stopreqMask  = 0x2
)

// GetLpi2c2stopreq LPI2C2 stop request
func (r *RegisterGpr7Type) GetLpi2c2stopreq() RegisterGpr7FieldLpi2c2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c2stopreqMask) != 0
}

// SetLpi2c2stopreq LPI2C2 stop request
func (r *RegisterGpr7Type) SetLpi2c2stopreq(value RegisterGpr7FieldLpi2c2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpi2c2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpi2c2stopreqMask)
	}
}

type RegisterGpr7FieldLpi2c3_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpi2c3stopreqEnumLpi2c3_stop_req_0 stop request off
	RegisterGpr7FieldLpi2c3stopreqEnumLpi2c3_stop_req_0 RegisterGpr7FieldLpi2c3_stop_reqEnumType = false

	// RegisterGpr7FieldLpi2c3stopreqEnumLpi2c3_stop_req_1 stop request on
	RegisterGpr7FieldLpi2c3stopreqEnumLpi2c3_stop_req_1 RegisterGpr7FieldLpi2c3_stop_reqEnumType = true

	RegisterGpr7FieldLpi2c3stopreqShift = 2
	RegisterGpr7FieldLpi2c3stopreqMask  = 0x4
)

// GetLpi2c3stopreq LPI2C3 stop request
func (r *RegisterGpr7Type) GetLpi2c3stopreq() RegisterGpr7FieldLpi2c3_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c3stopreqMask) != 0
}

// SetLpi2c3stopreq LPI2C3 stop request
func (r *RegisterGpr7Type) SetLpi2c3stopreq(value RegisterGpr7FieldLpi2c3_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpi2c3stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpi2c3stopreqMask)
	}
}

type RegisterGpr7FieldLpi2c4_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpi2c4stopreqEnumLpi2c4_stop_req_0 stop request off
	RegisterGpr7FieldLpi2c4stopreqEnumLpi2c4_stop_req_0 RegisterGpr7FieldLpi2c4_stop_reqEnumType = false

	// RegisterGpr7FieldLpi2c4stopreqEnumLpi2c4_stop_req_1 stop request on
	RegisterGpr7FieldLpi2c4stopreqEnumLpi2c4_stop_req_1 RegisterGpr7FieldLpi2c4_stop_reqEnumType = true

	RegisterGpr7FieldLpi2c4stopreqShift = 3
	RegisterGpr7FieldLpi2c4stopreqMask  = 0x8
)

// GetLpi2c4stopreq LPI2C4 stop request
func (r *RegisterGpr7Type) GetLpi2c4stopreq() RegisterGpr7FieldLpi2c4_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c4stopreqMask) != 0
}

// SetLpi2c4stopreq LPI2C4 stop request
func (r *RegisterGpr7Type) SetLpi2c4stopreq(value RegisterGpr7FieldLpi2c4_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpi2c4stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpi2c4stopreqMask)
	}
}

type RegisterGpr7FieldLpspi1_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpspi1stopreqEnumLpspi1_stop_req_0 stop request off
	RegisterGpr7FieldLpspi1stopreqEnumLpspi1_stop_req_0 RegisterGpr7FieldLpspi1_stop_reqEnumType = false

	// RegisterGpr7FieldLpspi1stopreqEnumLpspi1_stop_req_1 stop request on
	RegisterGpr7FieldLpspi1stopreqEnumLpspi1_stop_req_1 RegisterGpr7FieldLpspi1_stop_reqEnumType = true

	RegisterGpr7FieldLpspi1stopreqShift = 4
	RegisterGpr7FieldLpspi1stopreqMask  = 0x10
)

// GetLpspi1stopreq LPSPI1 stop request
func (r *RegisterGpr7Type) GetLpspi1stopreq() RegisterGpr7FieldLpspi1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi1stopreqMask) != 0
}

// SetLpspi1stopreq LPSPI1 stop request
func (r *RegisterGpr7Type) SetLpspi1stopreq(value RegisterGpr7FieldLpspi1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpspi1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpspi1stopreqMask)
	}
}

type RegisterGpr7FieldLpspi2_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpspi2stopreqEnumLpspi2_stop_req_0 stop request off
	RegisterGpr7FieldLpspi2stopreqEnumLpspi2_stop_req_0 RegisterGpr7FieldLpspi2_stop_reqEnumType = false

	// RegisterGpr7FieldLpspi2stopreqEnumLpspi2_stop_req_1 stop request on
	RegisterGpr7FieldLpspi2stopreqEnumLpspi2_stop_req_1 RegisterGpr7FieldLpspi2_stop_reqEnumType = true

	RegisterGpr7FieldLpspi2stopreqShift = 5
	RegisterGpr7FieldLpspi2stopreqMask  = 0x20
)

// GetLpspi2stopreq LPSPI2 stop request
func (r *RegisterGpr7Type) GetLpspi2stopreq() RegisterGpr7FieldLpspi2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi2stopreqMask) != 0
}

// SetLpspi2stopreq LPSPI2 stop request
func (r *RegisterGpr7Type) SetLpspi2stopreq(value RegisterGpr7FieldLpspi2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpspi2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpspi2stopreqMask)
	}
}

type RegisterGpr7FieldLpspi3_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpspi3stopreqEnumLpspi3_stop_req_0 stop request off
	RegisterGpr7FieldLpspi3stopreqEnumLpspi3_stop_req_0 RegisterGpr7FieldLpspi3_stop_reqEnumType = false

	// RegisterGpr7FieldLpspi3stopreqEnumLpspi3_stop_req_1 stop request on
	RegisterGpr7FieldLpspi3stopreqEnumLpspi3_stop_req_1 RegisterGpr7FieldLpspi3_stop_reqEnumType = true

	RegisterGpr7FieldLpspi3stopreqShift = 6
	RegisterGpr7FieldLpspi3stopreqMask  = 0x40
)

// GetLpspi3stopreq LPSPI3 stop request
func (r *RegisterGpr7Type) GetLpspi3stopreq() RegisterGpr7FieldLpspi3_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi3stopreqMask) != 0
}

// SetLpspi3stopreq LPSPI3 stop request
func (r *RegisterGpr7Type) SetLpspi3stopreq(value RegisterGpr7FieldLpspi3_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpspi3stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpspi3stopreqMask)
	}
}

type RegisterGpr7FieldLpspi4_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpspi4stopreqEnumLpspi4_stop_req_0 stop request off
	RegisterGpr7FieldLpspi4stopreqEnumLpspi4_stop_req_0 RegisterGpr7FieldLpspi4_stop_reqEnumType = false

	// RegisterGpr7FieldLpspi4stopreqEnumLpspi4_stop_req_1 stop request on
	RegisterGpr7FieldLpspi4stopreqEnumLpspi4_stop_req_1 RegisterGpr7FieldLpspi4_stop_reqEnumType = true

	RegisterGpr7FieldLpspi4stopreqShift = 7
	RegisterGpr7FieldLpspi4stopreqMask  = 0x80
)

// GetLpspi4stopreq LPSPI4 stop request
func (r *RegisterGpr7Type) GetLpspi4stopreq() RegisterGpr7FieldLpspi4_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi4stopreqMask) != 0
}

// SetLpspi4stopreq LPSPI4 stop request
func (r *RegisterGpr7Type) SetLpspi4stopreq(value RegisterGpr7FieldLpspi4_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpspi4stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpspi4stopreqMask)
	}
}

type RegisterGpr7FieldLpuart1_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart1stopreqEnumLpuart1_stop_req_0 stop request off
	RegisterGpr7FieldLpuart1stopreqEnumLpuart1_stop_req_0 RegisterGpr7FieldLpuart1_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart1stopreqEnumLpuart1_stop_req_1 stop request on
	RegisterGpr7FieldLpuart1stopreqEnumLpuart1_stop_req_1 RegisterGpr7FieldLpuart1_stop_reqEnumType = true

	RegisterGpr7FieldLpuart1stopreqShift = 8
	RegisterGpr7FieldLpuart1stopreqMask  = 0x100
)

// GetLpuart1stopreq LPUART1 stop request
func (r *RegisterGpr7Type) GetLpuart1stopreq() RegisterGpr7FieldLpuart1_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart1stopreqMask) != 0
}

// SetLpuart1stopreq LPUART1 stop request
func (r *RegisterGpr7Type) SetLpuart1stopreq(value RegisterGpr7FieldLpuart1_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart1stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart1stopreqMask)
	}
}

type RegisterGpr7FieldLpuart2_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart2stopreqEnumLpuart2_stop_req_0 stop request off
	RegisterGpr7FieldLpuart2stopreqEnumLpuart2_stop_req_0 RegisterGpr7FieldLpuart2_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart2stopreqEnumLpuart2_stop_req_1 stop request on
	RegisterGpr7FieldLpuart2stopreqEnumLpuart2_stop_req_1 RegisterGpr7FieldLpuart2_stop_reqEnumType = true

	RegisterGpr7FieldLpuart2stopreqShift = 9
	RegisterGpr7FieldLpuart2stopreqMask  = 0x200
)

// GetLpuart2stopreq LPUART1 stop request
func (r *RegisterGpr7Type) GetLpuart2stopreq() RegisterGpr7FieldLpuart2_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart2stopreqMask) != 0
}

// SetLpuart2stopreq LPUART1 stop request
func (r *RegisterGpr7Type) SetLpuart2stopreq(value RegisterGpr7FieldLpuart2_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart2stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart2stopreqMask)
	}
}

type RegisterGpr7FieldLpuart3_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart3stopreqEnumLpuart3_stop_req_0 stop request off
	RegisterGpr7FieldLpuart3stopreqEnumLpuart3_stop_req_0 RegisterGpr7FieldLpuart3_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart3stopreqEnumLpuart3_stop_req_1 stop request on
	RegisterGpr7FieldLpuart3stopreqEnumLpuart3_stop_req_1 RegisterGpr7FieldLpuart3_stop_reqEnumType = true

	RegisterGpr7FieldLpuart3stopreqShift = 10
	RegisterGpr7FieldLpuart3stopreqMask  = 0x400
)

// GetLpuart3stopreq LPUART3 stop request
func (r *RegisterGpr7Type) GetLpuart3stopreq() RegisterGpr7FieldLpuart3_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart3stopreqMask) != 0
}

// SetLpuart3stopreq LPUART3 stop request
func (r *RegisterGpr7Type) SetLpuart3stopreq(value RegisterGpr7FieldLpuart3_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart3stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart3stopreqMask)
	}
}

type RegisterGpr7FieldLpuart4_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart4stopreqEnumLpuart4_stop_req_0 stop request off
	RegisterGpr7FieldLpuart4stopreqEnumLpuart4_stop_req_0 RegisterGpr7FieldLpuart4_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart4stopreqEnumLpuart4_stop_req_1 stop request on
	RegisterGpr7FieldLpuart4stopreqEnumLpuart4_stop_req_1 RegisterGpr7FieldLpuart4_stop_reqEnumType = true

	RegisterGpr7FieldLpuart4stopreqShift = 11
	RegisterGpr7FieldLpuart4stopreqMask  = 0x800
)

// GetLpuart4stopreq LPUART4 stop request
func (r *RegisterGpr7Type) GetLpuart4stopreq() RegisterGpr7FieldLpuart4_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart4stopreqMask) != 0
}

// SetLpuart4stopreq LPUART4 stop request
func (r *RegisterGpr7Type) SetLpuart4stopreq(value RegisterGpr7FieldLpuart4_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart4stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart4stopreqMask)
	}
}

type RegisterGpr7FieldLpuart5_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart5stopreqEnumLpuart5_stop_req_0 stop request off
	RegisterGpr7FieldLpuart5stopreqEnumLpuart5_stop_req_0 RegisterGpr7FieldLpuart5_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart5stopreqEnumLpuart5_stop_req_1 stop request on
	RegisterGpr7FieldLpuart5stopreqEnumLpuart5_stop_req_1 RegisterGpr7FieldLpuart5_stop_reqEnumType = true

	RegisterGpr7FieldLpuart5stopreqShift = 12
	RegisterGpr7FieldLpuart5stopreqMask  = 0x1000
)

// GetLpuart5stopreq LPUART5 stop request
func (r *RegisterGpr7Type) GetLpuart5stopreq() RegisterGpr7FieldLpuart5_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart5stopreqMask) != 0
}

// SetLpuart5stopreq LPUART5 stop request
func (r *RegisterGpr7Type) SetLpuart5stopreq(value RegisterGpr7FieldLpuart5_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart5stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart5stopreqMask)
	}
}

type RegisterGpr7FieldLpuart6_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart6stopreqEnumLpuart6_stop_req_0 stop request off
	RegisterGpr7FieldLpuart6stopreqEnumLpuart6_stop_req_0 RegisterGpr7FieldLpuart6_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart6stopreqEnumLpuart6_stop_req_1 stop request on
	RegisterGpr7FieldLpuart6stopreqEnumLpuart6_stop_req_1 RegisterGpr7FieldLpuart6_stop_reqEnumType = true

	RegisterGpr7FieldLpuart6stopreqShift = 13
	RegisterGpr7FieldLpuart6stopreqMask  = 0x2000
)

// GetLpuart6stopreq LPUART6 stop request
func (r *RegisterGpr7Type) GetLpuart6stopreq() RegisterGpr7FieldLpuart6_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart6stopreqMask) != 0
}

// SetLpuart6stopreq LPUART6 stop request
func (r *RegisterGpr7Type) SetLpuart6stopreq(value RegisterGpr7FieldLpuart6_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart6stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart6stopreqMask)
	}
}

type RegisterGpr7FieldLpuart7_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart7stopreqEnumLpuart7_stop_req_0 stop request off
	RegisterGpr7FieldLpuart7stopreqEnumLpuart7_stop_req_0 RegisterGpr7FieldLpuart7_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart7stopreqEnumLpuart7_stop_req_1 stop request on
	RegisterGpr7FieldLpuart7stopreqEnumLpuart7_stop_req_1 RegisterGpr7FieldLpuart7_stop_reqEnumType = true

	RegisterGpr7FieldLpuart7stopreqShift = 14
	RegisterGpr7FieldLpuart7stopreqMask  = 0x4000
)

// GetLpuart7stopreq LPUART7 stop request
func (r *RegisterGpr7Type) GetLpuart7stopreq() RegisterGpr7FieldLpuart7_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart7stopreqMask) != 0
}

// SetLpuart7stopreq LPUART7 stop request
func (r *RegisterGpr7Type) SetLpuart7stopreq(value RegisterGpr7FieldLpuart7_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart7stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart7stopreqMask)
	}
}

type RegisterGpr7FieldLpuart8_stop_reqEnumType bool

const (
	// RegisterGpr7FieldLpuart8stopreqEnumLpuart8_stop_req_0 stop request off
	RegisterGpr7FieldLpuart8stopreqEnumLpuart8_stop_req_0 RegisterGpr7FieldLpuart8_stop_reqEnumType = false

	// RegisterGpr7FieldLpuart8stopreqEnumLpuart8_stop_req_1 stop request on
	RegisterGpr7FieldLpuart8stopreqEnumLpuart8_stop_req_1 RegisterGpr7FieldLpuart8_stop_reqEnumType = true

	RegisterGpr7FieldLpuart8stopreqShift = 15
	RegisterGpr7FieldLpuart8stopreqMask  = 0x8000
)

// GetLpuart8stopreq LPUART8 stop request
func (r *RegisterGpr7Type) GetLpuart8stopreq() RegisterGpr7FieldLpuart8_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart8stopreqMask) != 0
}

// SetLpuart8stopreq LPUART8 stop request
func (r *RegisterGpr7Type) SetLpuart8stopreq(value RegisterGpr7FieldLpuart8_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr7FieldLpuart8stopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr7FieldLpuart8stopreqMask)
	}
}

type RegisterGpr7FieldLpi2c1_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpi2c1stopackEnumLpi2c1_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpi2c1stopackEnumLpi2c1_stop_ack_0 RegisterGpr7FieldLpi2c1_stop_ackEnumType = false

	// RegisterGpr7FieldLpi2c1stopackEnumLpi2c1_stop_ack_1 stop acknowledge is asserted (the module is in Stop mode)
	RegisterGpr7FieldLpi2c1stopackEnumLpi2c1_stop_ack_1 RegisterGpr7FieldLpi2c1_stop_ackEnumType = true

	RegisterGpr7FieldLpi2c1stopackShift = 16
	RegisterGpr7FieldLpi2c1stopackMask  = 0x10000
)

// GetLpi2c1stopack LPI2C1 stop acknowledge
func (r *RegisterGpr7Type) GetLpi2c1stopack() RegisterGpr7FieldLpi2c1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c1stopackMask) != 0
}

type RegisterGpr7FieldLpi2c2_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpi2c2stopackEnumLpi2c2_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpi2c2stopackEnumLpi2c2_stop_ack_0 RegisterGpr7FieldLpi2c2_stop_ackEnumType = false

	// RegisterGpr7FieldLpi2c2stopackEnumLpi2c2_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpi2c2stopackEnumLpi2c2_stop_ack_1 RegisterGpr7FieldLpi2c2_stop_ackEnumType = true

	RegisterGpr7FieldLpi2c2stopackShift = 17
	RegisterGpr7FieldLpi2c2stopackMask  = 0x20000
)

// GetLpi2c2stopack LPI2C2 stop acknowledge
func (r *RegisterGpr7Type) GetLpi2c2stopack() RegisterGpr7FieldLpi2c2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c2stopackMask) != 0
}

type RegisterGpr7FieldLpi2c3_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpi2c3stopackEnumLpi2c3_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpi2c3stopackEnumLpi2c3_stop_ack_0 RegisterGpr7FieldLpi2c3_stop_ackEnumType = false

	// RegisterGpr7FieldLpi2c3stopackEnumLpi2c3_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpi2c3stopackEnumLpi2c3_stop_ack_1 RegisterGpr7FieldLpi2c3_stop_ackEnumType = true

	RegisterGpr7FieldLpi2c3stopackShift = 18
	RegisterGpr7FieldLpi2c3stopackMask  = 0x40000
)

// GetLpi2c3stopack LPI2C3 stop acknowledge
func (r *RegisterGpr7Type) GetLpi2c3stopack() RegisterGpr7FieldLpi2c3_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c3stopackMask) != 0
}

type RegisterGpr7FieldLpi2c4_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpi2c4stopackEnumLpi2c4_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpi2c4stopackEnumLpi2c4_stop_ack_0 RegisterGpr7FieldLpi2c4_stop_ackEnumType = false

	// RegisterGpr7FieldLpi2c4stopackEnumLpi2c4_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpi2c4stopackEnumLpi2c4_stop_ack_1 RegisterGpr7FieldLpi2c4_stop_ackEnumType = true

	RegisterGpr7FieldLpi2c4stopackShift = 19
	RegisterGpr7FieldLpi2c4stopackMask  = 0x80000
)

// GetLpi2c4stopack LPI2C4 stop acknowledge
func (r *RegisterGpr7Type) GetLpi2c4stopack() RegisterGpr7FieldLpi2c4_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpi2c4stopackMask) != 0
}

type RegisterGpr7FieldLpspi1_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpspi1stopackEnumLpspi1_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpspi1stopackEnumLpspi1_stop_ack_0 RegisterGpr7FieldLpspi1_stop_ackEnumType = false

	// RegisterGpr7FieldLpspi1stopackEnumLpspi1_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpspi1stopackEnumLpspi1_stop_ack_1 RegisterGpr7FieldLpspi1_stop_ackEnumType = true

	RegisterGpr7FieldLpspi1stopackShift = 20
	RegisterGpr7FieldLpspi1stopackMask  = 0x100000
)

// GetLpspi1stopack LPSPI1 stop acknowledge
func (r *RegisterGpr7Type) GetLpspi1stopack() RegisterGpr7FieldLpspi1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi1stopackMask) != 0
}

type RegisterGpr7FieldLpspi2_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpspi2stopackEnumLpspi2_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpspi2stopackEnumLpspi2_stop_ack_0 RegisterGpr7FieldLpspi2_stop_ackEnumType = false

	// RegisterGpr7FieldLpspi2stopackEnumLpspi2_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpspi2stopackEnumLpspi2_stop_ack_1 RegisterGpr7FieldLpspi2_stop_ackEnumType = true

	RegisterGpr7FieldLpspi2stopackShift = 21
	RegisterGpr7FieldLpspi2stopackMask  = 0x200000
)

// GetLpspi2stopack LPSPI2 stop acknowledge
func (r *RegisterGpr7Type) GetLpspi2stopack() RegisterGpr7FieldLpspi2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi2stopackMask) != 0
}

type RegisterGpr7FieldLpspi3_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpspi3stopackEnumLpspi3_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpspi3stopackEnumLpspi3_stop_ack_0 RegisterGpr7FieldLpspi3_stop_ackEnumType = false

	// RegisterGpr7FieldLpspi3stopackEnumLpspi3_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpspi3stopackEnumLpspi3_stop_ack_1 RegisterGpr7FieldLpspi3_stop_ackEnumType = true

	RegisterGpr7FieldLpspi3stopackShift = 22
	RegisterGpr7FieldLpspi3stopackMask  = 0x400000
)

// GetLpspi3stopack LPSPI3 stop acknowledge
func (r *RegisterGpr7Type) GetLpspi3stopack() RegisterGpr7FieldLpspi3_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi3stopackMask) != 0
}

type RegisterGpr7FieldLpspi4_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpspi4stopackEnumLpspi4_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpspi4stopackEnumLpspi4_stop_ack_0 RegisterGpr7FieldLpspi4_stop_ackEnumType = false

	// RegisterGpr7FieldLpspi4stopackEnumLpspi4_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpspi4stopackEnumLpspi4_stop_ack_1 RegisterGpr7FieldLpspi4_stop_ackEnumType = true

	RegisterGpr7FieldLpspi4stopackShift = 23
	RegisterGpr7FieldLpspi4stopackMask  = 0x800000
)

// GetLpspi4stopack LPSPI4 stop acknowledge
func (r *RegisterGpr7Type) GetLpspi4stopack() RegisterGpr7FieldLpspi4_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpspi4stopackMask) != 0
}

type RegisterGpr7FieldLpuart1_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart1stopackEnumLpuart1_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart1stopackEnumLpuart1_stop_ack_0 RegisterGpr7FieldLpuart1_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart1stopackEnumLpuart1_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart1stopackEnumLpuart1_stop_ack_1 RegisterGpr7FieldLpuart1_stop_ackEnumType = true

	RegisterGpr7FieldLpuart1stopackShift = 24
	RegisterGpr7FieldLpuart1stopackMask  = 0x1000000
)

// GetLpuart1stopack LPUART1 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart1stopack() RegisterGpr7FieldLpuart1_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart1stopackMask) != 0
}

type RegisterGpr7FieldLpuart2_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart2stopackEnumLpuart2_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart2stopackEnumLpuart2_stop_ack_0 RegisterGpr7FieldLpuart2_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart2stopackEnumLpuart2_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart2stopackEnumLpuart2_stop_ack_1 RegisterGpr7FieldLpuart2_stop_ackEnumType = true

	RegisterGpr7FieldLpuart2stopackShift = 25
	RegisterGpr7FieldLpuart2stopackMask  = 0x2000000
)

// GetLpuart2stopack LPUART1 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart2stopack() RegisterGpr7FieldLpuart2_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart2stopackMask) != 0
}

type RegisterGpr7FieldLpuart3_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart3stopackEnumLpuart3_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart3stopackEnumLpuart3_stop_ack_0 RegisterGpr7FieldLpuart3_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart3stopackEnumLpuart3_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart3stopackEnumLpuart3_stop_ack_1 RegisterGpr7FieldLpuart3_stop_ackEnumType = true

	RegisterGpr7FieldLpuart3stopackShift = 26
	RegisterGpr7FieldLpuart3stopackMask  = 0x4000000
)

// GetLpuart3stopack LPUART3 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart3stopack() RegisterGpr7FieldLpuart3_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart3stopackMask) != 0
}

type RegisterGpr7FieldLpuart4_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart4stopackEnumLpuart4_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart4stopackEnumLpuart4_stop_ack_0 RegisterGpr7FieldLpuart4_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart4stopackEnumLpuart4_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart4stopackEnumLpuart4_stop_ack_1 RegisterGpr7FieldLpuart4_stop_ackEnumType = true

	RegisterGpr7FieldLpuart4stopackShift = 27
	RegisterGpr7FieldLpuart4stopackMask  = 0x8000000
)

// GetLpuart4stopack LPUART4 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart4stopack() RegisterGpr7FieldLpuart4_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart4stopackMask) != 0
}

type RegisterGpr7FieldLpuart5_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart5stopackEnumLpuart5_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart5stopackEnumLpuart5_stop_ack_0 RegisterGpr7FieldLpuart5_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart5stopackEnumLpuart5_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart5stopackEnumLpuart5_stop_ack_1 RegisterGpr7FieldLpuart5_stop_ackEnumType = true

	RegisterGpr7FieldLpuart5stopackShift = 28
	RegisterGpr7FieldLpuart5stopackMask  = 0x10000000
)

// GetLpuart5stopack LPUART5 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart5stopack() RegisterGpr7FieldLpuart5_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart5stopackMask) != 0
}

type RegisterGpr7FieldLpuart6_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart6stopackEnumLpuart6_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart6stopackEnumLpuart6_stop_ack_0 RegisterGpr7FieldLpuart6_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart6stopackEnumLpuart6_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart6stopackEnumLpuart6_stop_ack_1 RegisterGpr7FieldLpuart6_stop_ackEnumType = true

	RegisterGpr7FieldLpuart6stopackShift = 29
	RegisterGpr7FieldLpuart6stopackMask  = 0x20000000
)

// GetLpuart6stopack LPUART6 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart6stopack() RegisterGpr7FieldLpuart6_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart6stopackMask) != 0
}

type RegisterGpr7FieldLpuart7_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart7stopackEnumLpuart7_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart7stopackEnumLpuart7_stop_ack_0 RegisterGpr7FieldLpuart7_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart7stopackEnumLpuart7_stop_ack_1 stop acknowledge is asserted
	RegisterGpr7FieldLpuart7stopackEnumLpuart7_stop_ack_1 RegisterGpr7FieldLpuart7_stop_ackEnumType = true

	RegisterGpr7FieldLpuart7stopackShift = 30
	RegisterGpr7FieldLpuart7stopackMask  = 0x40000000
)

// GetLpuart7stopack LPUART7 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart7stopack() RegisterGpr7FieldLpuart7_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart7stopackMask) != 0
}

type RegisterGpr7FieldLpuart8_stop_ackEnumType bool

const (
	// RegisterGpr7FieldLpuart8stopackEnumLpuart8_stop_ack_0 stop acknowledge is not asserted
	RegisterGpr7FieldLpuart8stopackEnumLpuart8_stop_ack_0 RegisterGpr7FieldLpuart8_stop_ackEnumType = false

	// RegisterGpr7FieldLpuart8stopackEnumLpuart8_stop_ack_1 stop acknowledge is asserted (the module is in Stop mode)
	RegisterGpr7FieldLpuart8stopackEnumLpuart8_stop_ack_1 RegisterGpr7FieldLpuart8_stop_ackEnumType = true

	RegisterGpr7FieldLpuart8stopackShift = 31
	RegisterGpr7FieldLpuart8stopackMask  = 0x80000000
)

// GetLpuart8stopack LPUART8 stop acknowledge
func (r *RegisterGpr7Type) GetLpuart8stopack() RegisterGpr7FieldLpuart8_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr7FieldLpuart8stopackMask) != 0
}

// RegisterGpr8Type GPR8 General Purpose Register
type RegisterGpr8Type uint32

func (r *RegisterGpr8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr8FieldLpi2c1_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpi2c1ipgstopmodeEnumLpi2c1_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpi2c1ipgstopmodeEnumLpi2c1_ipg_stop_mode_0 RegisterGpr8FieldLpi2c1_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpi2c1ipgstopmodeEnumLpi2c1_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpi2c1ipgstopmodeEnumLpi2c1_ipg_stop_mode_1 RegisterGpr8FieldLpi2c1_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpi2c1ipgstopmodeShift = 0
	RegisterGpr8FieldLpi2c1ipgstopmodeMask  = 0x1
)

// GetLpi2c1ipgstopmode LPI2C1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpi2c1ipgstopmode() RegisterGpr8FieldLpi2c1_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c1ipgstopmodeMask) != 0
}

// SetLpi2c1ipgstopmode LPI2C1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpi2c1ipgstopmode(value RegisterGpr8FieldLpi2c1_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c1ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c1ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpi2c1_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpi2c1ipgdozeEnumLpi2c1_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpi2c1ipgdozeEnumLpi2c1_ipg_doze_0 RegisterGpr8FieldLpi2c1_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpi2c1ipgdozeEnumLpi2c1_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpi2c1ipgdozeEnumLpi2c1_ipg_doze_1 RegisterGpr8FieldLpi2c1_ipg_dozeEnumType = true

	RegisterGpr8FieldLpi2c1ipgdozeShift = 1
	RegisterGpr8FieldLpi2c1ipgdozeMask  = 0x2
)

// GetLpi2c1ipgdoze LPI2C1 ipg_doze mode
func (r *RegisterGpr8Type) GetLpi2c1ipgdoze() RegisterGpr8FieldLpi2c1_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c1ipgdozeMask) != 0
}

// SetLpi2c1ipgdoze LPI2C1 ipg_doze mode
func (r *RegisterGpr8Type) SetLpi2c1ipgdoze(value RegisterGpr8FieldLpi2c1_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c1ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c1ipgdozeMask)
	}
}

type RegisterGpr8FieldLpi2c2_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpi2c2ipgstopmodeEnumLpi2c2_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpi2c2ipgstopmodeEnumLpi2c2_ipg_stop_mode_0 RegisterGpr8FieldLpi2c2_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpi2c2ipgstopmodeEnumLpi2c2_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpi2c2ipgstopmodeEnumLpi2c2_ipg_stop_mode_1 RegisterGpr8FieldLpi2c2_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpi2c2ipgstopmodeShift = 2
	RegisterGpr8FieldLpi2c2ipgstopmodeMask  = 0x4
)

// GetLpi2c2ipgstopmode LPI2C2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpi2c2ipgstopmode() RegisterGpr8FieldLpi2c2_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c2ipgstopmodeMask) != 0
}

// SetLpi2c2ipgstopmode LPI2C2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpi2c2ipgstopmode(value RegisterGpr8FieldLpi2c2_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c2ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c2ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpi2c2_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpi2c2ipgdozeEnumLpi2c2_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpi2c2ipgdozeEnumLpi2c2_ipg_doze_0 RegisterGpr8FieldLpi2c2_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpi2c2ipgdozeEnumLpi2c2_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpi2c2ipgdozeEnumLpi2c2_ipg_doze_1 RegisterGpr8FieldLpi2c2_ipg_dozeEnumType = true

	RegisterGpr8FieldLpi2c2ipgdozeShift = 3
	RegisterGpr8FieldLpi2c2ipgdozeMask  = 0x8
)

// GetLpi2c2ipgdoze LPI2C2 ipg_doze mode
func (r *RegisterGpr8Type) GetLpi2c2ipgdoze() RegisterGpr8FieldLpi2c2_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c2ipgdozeMask) != 0
}

// SetLpi2c2ipgdoze LPI2C2 ipg_doze mode
func (r *RegisterGpr8Type) SetLpi2c2ipgdoze(value RegisterGpr8FieldLpi2c2_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c2ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c2ipgdozeMask)
	}
}

type RegisterGpr8FieldLpi2c3_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpi2c3ipgstopmodeEnumLpi2c3_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpi2c3ipgstopmodeEnumLpi2c3_ipg_stop_mode_0 RegisterGpr8FieldLpi2c3_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpi2c3ipgstopmodeEnumLpi2c3_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpi2c3ipgstopmodeEnumLpi2c3_ipg_stop_mode_1 RegisterGpr8FieldLpi2c3_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpi2c3ipgstopmodeShift = 4
	RegisterGpr8FieldLpi2c3ipgstopmodeMask  = 0x10
)

// GetLpi2c3ipgstopmode LPI2C3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpi2c3ipgstopmode() RegisterGpr8FieldLpi2c3_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c3ipgstopmodeMask) != 0
}

// SetLpi2c3ipgstopmode LPI2C3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpi2c3ipgstopmode(value RegisterGpr8FieldLpi2c3_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c3ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c3ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpi2c3_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpi2c3ipgdozeEnumLpi2c3_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpi2c3ipgdozeEnumLpi2c3_ipg_doze_0 RegisterGpr8FieldLpi2c3_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpi2c3ipgdozeEnumLpi2c3_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpi2c3ipgdozeEnumLpi2c3_ipg_doze_1 RegisterGpr8FieldLpi2c3_ipg_dozeEnumType = true

	RegisterGpr8FieldLpi2c3ipgdozeShift = 5
	RegisterGpr8FieldLpi2c3ipgdozeMask  = 0x20
)

// GetLpi2c3ipgdoze LPI2C3 ipg_doze mode
func (r *RegisterGpr8Type) GetLpi2c3ipgdoze() RegisterGpr8FieldLpi2c3_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c3ipgdozeMask) != 0
}

// SetLpi2c3ipgdoze LPI2C3 ipg_doze mode
func (r *RegisterGpr8Type) SetLpi2c3ipgdoze(value RegisterGpr8FieldLpi2c3_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c3ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c3ipgdozeMask)
	}
}

type RegisterGpr8FieldLpi2c4_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpi2c4ipgstopmodeEnumLpi2c4_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpi2c4ipgstopmodeEnumLpi2c4_ipg_stop_mode_0 RegisterGpr8FieldLpi2c4_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpi2c4ipgstopmodeEnumLpi2c4_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpi2c4ipgstopmodeEnumLpi2c4_ipg_stop_mode_1 RegisterGpr8FieldLpi2c4_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpi2c4ipgstopmodeShift = 6
	RegisterGpr8FieldLpi2c4ipgstopmodeMask  = 0x40
)

// GetLpi2c4ipgstopmode LPI2C4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpi2c4ipgstopmode() RegisterGpr8FieldLpi2c4_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c4ipgstopmodeMask) != 0
}

// SetLpi2c4ipgstopmode LPI2C4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpi2c4ipgstopmode(value RegisterGpr8FieldLpi2c4_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c4ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c4ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpi2c4_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpi2c4ipgdozeEnumLpi2c4_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpi2c4ipgdozeEnumLpi2c4_ipg_doze_0 RegisterGpr8FieldLpi2c4_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpi2c4ipgdozeEnumLpi2c4_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpi2c4ipgdozeEnumLpi2c4_ipg_doze_1 RegisterGpr8FieldLpi2c4_ipg_dozeEnumType = true

	RegisterGpr8FieldLpi2c4ipgdozeShift = 7
	RegisterGpr8FieldLpi2c4ipgdozeMask  = 0x80
)

// GetLpi2c4ipgdoze LPI2C4 ipg_doze mode
func (r *RegisterGpr8Type) GetLpi2c4ipgdoze() RegisterGpr8FieldLpi2c4_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpi2c4ipgdozeMask) != 0
}

// SetLpi2c4ipgdoze LPI2C4 ipg_doze mode
func (r *RegisterGpr8Type) SetLpi2c4ipgdoze(value RegisterGpr8FieldLpi2c4_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpi2c4ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpi2c4ipgdozeMask)
	}
}

type RegisterGpr8FieldLpspi1_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpspi1ipgstopmodeEnumLpspi1_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpspi1ipgstopmodeEnumLpspi1_ipg_stop_mode_0 RegisterGpr8FieldLpspi1_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpspi1ipgstopmodeEnumLpspi1_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpspi1ipgstopmodeEnumLpspi1_ipg_stop_mode_1 RegisterGpr8FieldLpspi1_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpspi1ipgstopmodeShift = 8
	RegisterGpr8FieldLpspi1ipgstopmodeMask  = 0x100
)

// GetLpspi1ipgstopmode LPSPI1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpspi1ipgstopmode() RegisterGpr8FieldLpspi1_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi1ipgstopmodeMask) != 0
}

// SetLpspi1ipgstopmode LPSPI1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpspi1ipgstopmode(value RegisterGpr8FieldLpspi1_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi1ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi1ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpspi1_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpspi1ipgdozeEnumLpspi1_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpspi1ipgdozeEnumLpspi1_ipg_doze_0 RegisterGpr8FieldLpspi1_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpspi1ipgdozeEnumLpspi1_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpspi1ipgdozeEnumLpspi1_ipg_doze_1 RegisterGpr8FieldLpspi1_ipg_dozeEnumType = true

	RegisterGpr8FieldLpspi1ipgdozeShift = 9
	RegisterGpr8FieldLpspi1ipgdozeMask  = 0x200
)

// GetLpspi1ipgdoze LPSPI1 ipg_doze mode
func (r *RegisterGpr8Type) GetLpspi1ipgdoze() RegisterGpr8FieldLpspi1_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi1ipgdozeMask) != 0
}

// SetLpspi1ipgdoze LPSPI1 ipg_doze mode
func (r *RegisterGpr8Type) SetLpspi1ipgdoze(value RegisterGpr8FieldLpspi1_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi1ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi1ipgdozeMask)
	}
}

type RegisterGpr8FieldLpspi2_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpspi2ipgstopmodeEnumLpspi2_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpspi2ipgstopmodeEnumLpspi2_ipg_stop_mode_0 RegisterGpr8FieldLpspi2_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpspi2ipgstopmodeEnumLpspi2_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpspi2ipgstopmodeEnumLpspi2_ipg_stop_mode_1 RegisterGpr8FieldLpspi2_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpspi2ipgstopmodeShift = 10
	RegisterGpr8FieldLpspi2ipgstopmodeMask  = 0x400
)

// GetLpspi2ipgstopmode LPSPI2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpspi2ipgstopmode() RegisterGpr8FieldLpspi2_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi2ipgstopmodeMask) != 0
}

// SetLpspi2ipgstopmode LPSPI2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpspi2ipgstopmode(value RegisterGpr8FieldLpspi2_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi2ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi2ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpspi2_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpspi2ipgdozeEnumLpspi2_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpspi2ipgdozeEnumLpspi2_ipg_doze_0 RegisterGpr8FieldLpspi2_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpspi2ipgdozeEnumLpspi2_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpspi2ipgdozeEnumLpspi2_ipg_doze_1 RegisterGpr8FieldLpspi2_ipg_dozeEnumType = true

	RegisterGpr8FieldLpspi2ipgdozeShift = 11
	RegisterGpr8FieldLpspi2ipgdozeMask  = 0x800
)

// GetLpspi2ipgdoze LPSPI2 ipg_doze mode
func (r *RegisterGpr8Type) GetLpspi2ipgdoze() RegisterGpr8FieldLpspi2_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi2ipgdozeMask) != 0
}

// SetLpspi2ipgdoze LPSPI2 ipg_doze mode
func (r *RegisterGpr8Type) SetLpspi2ipgdoze(value RegisterGpr8FieldLpspi2_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi2ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi2ipgdozeMask)
	}
}

type RegisterGpr8FieldLpspi3_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpspi3ipgstopmodeEnumLpspi3_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpspi3ipgstopmodeEnumLpspi3_ipg_stop_mode_0 RegisterGpr8FieldLpspi3_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpspi3ipgstopmodeEnumLpspi3_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpspi3ipgstopmodeEnumLpspi3_ipg_stop_mode_1 RegisterGpr8FieldLpspi3_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpspi3ipgstopmodeShift = 12
	RegisterGpr8FieldLpspi3ipgstopmodeMask  = 0x1000
)

// GetLpspi3ipgstopmode LPSPI3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpspi3ipgstopmode() RegisterGpr8FieldLpspi3_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi3ipgstopmodeMask) != 0
}

// SetLpspi3ipgstopmode LPSPI3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpspi3ipgstopmode(value RegisterGpr8FieldLpspi3_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi3ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi3ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpspi3_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpspi3ipgdozeEnumLpspi3_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpspi3ipgdozeEnumLpspi3_ipg_doze_0 RegisterGpr8FieldLpspi3_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpspi3ipgdozeEnumLpspi3_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpspi3ipgdozeEnumLpspi3_ipg_doze_1 RegisterGpr8FieldLpspi3_ipg_dozeEnumType = true

	RegisterGpr8FieldLpspi3ipgdozeShift = 13
	RegisterGpr8FieldLpspi3ipgdozeMask  = 0x2000
)

// GetLpspi3ipgdoze LPSPI3 ipg_doze mode
func (r *RegisterGpr8Type) GetLpspi3ipgdoze() RegisterGpr8FieldLpspi3_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi3ipgdozeMask) != 0
}

// SetLpspi3ipgdoze LPSPI3 ipg_doze mode
func (r *RegisterGpr8Type) SetLpspi3ipgdoze(value RegisterGpr8FieldLpspi3_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi3ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi3ipgdozeMask)
	}
}

type RegisterGpr8FieldLpspi4_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpspi4ipgstopmodeEnumLpspi4_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpspi4ipgstopmodeEnumLpspi4_ipg_stop_mode_0 RegisterGpr8FieldLpspi4_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpspi4ipgstopmodeEnumLpspi4_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpspi4ipgstopmodeEnumLpspi4_ipg_stop_mode_1 RegisterGpr8FieldLpspi4_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpspi4ipgstopmodeShift = 14
	RegisterGpr8FieldLpspi4ipgstopmodeMask  = 0x4000
)

// GetLpspi4ipgstopmode LPSPI4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpspi4ipgstopmode() RegisterGpr8FieldLpspi4_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi4ipgstopmodeMask) != 0
}

// SetLpspi4ipgstopmode LPSPI4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpspi4ipgstopmode(value RegisterGpr8FieldLpspi4_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi4ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi4ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpspi4_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpspi4ipgdozeEnumLpspi4_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpspi4ipgdozeEnumLpspi4_ipg_doze_0 RegisterGpr8FieldLpspi4_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpspi4ipgdozeEnumLpspi4_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpspi4ipgdozeEnumLpspi4_ipg_doze_1 RegisterGpr8FieldLpspi4_ipg_dozeEnumType = true

	RegisterGpr8FieldLpspi4ipgdozeShift = 15
	RegisterGpr8FieldLpspi4ipgdozeMask  = 0x8000
)

// GetLpspi4ipgdoze LPSPI4 ipg_doze mode
func (r *RegisterGpr8Type) GetLpspi4ipgdoze() RegisterGpr8FieldLpspi4_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpspi4ipgdozeMask) != 0
}

// SetLpspi4ipgdoze LPSPI4 ipg_doze mode
func (r *RegisterGpr8Type) SetLpspi4ipgdoze(value RegisterGpr8FieldLpspi4_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpspi4ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpspi4ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart1_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart1ipgstopmodeEnumLpuart1_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart1ipgstopmodeEnumLpuart1_ipg_stop_mode_0 RegisterGpr8FieldLpuart1_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart1ipgstopmodeEnumLpuart1_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart1ipgstopmodeEnumLpuart1_ipg_stop_mode_1 RegisterGpr8FieldLpuart1_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart1ipgstopmodeShift = 16
	RegisterGpr8FieldLpuart1ipgstopmodeMask  = 0x10000
)

// GetLpuart1ipgstopmode LPUART1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart1ipgstopmode() RegisterGpr8FieldLpuart1_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart1ipgstopmodeMask) != 0
}

// SetLpuart1ipgstopmode LPUART1 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart1ipgstopmode(value RegisterGpr8FieldLpuart1_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart1ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart1ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart1_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart1ipgdozeEnumLpuart1_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart1ipgdozeEnumLpuart1_ipg_doze_0 RegisterGpr8FieldLpuart1_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart1ipgdozeEnumLpuart1_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart1ipgdozeEnumLpuart1_ipg_doze_1 RegisterGpr8FieldLpuart1_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart1ipgdozeShift = 17
	RegisterGpr8FieldLpuart1ipgdozeMask  = 0x20000
)

// GetLpuart1ipgdoze LPUART1 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart1ipgdoze() RegisterGpr8FieldLpuart1_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart1ipgdozeMask) != 0
}

// SetLpuart1ipgdoze LPUART1 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart1ipgdoze(value RegisterGpr8FieldLpuart1_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart1ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart1ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart2_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart2ipgstopmodeEnumLpuart2_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart2ipgstopmodeEnumLpuart2_ipg_stop_mode_0 RegisterGpr8FieldLpuart2_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart2ipgstopmodeEnumLpuart2_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart2ipgstopmodeEnumLpuart2_ipg_stop_mode_1 RegisterGpr8FieldLpuart2_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart2ipgstopmodeShift = 18
	RegisterGpr8FieldLpuart2ipgstopmodeMask  = 0x40000
)

// GetLpuart2ipgstopmode LPUART2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart2ipgstopmode() RegisterGpr8FieldLpuart2_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart2ipgstopmodeMask) != 0
}

// SetLpuart2ipgstopmode LPUART2 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart2ipgstopmode(value RegisterGpr8FieldLpuart2_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart2ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart2ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart2_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart2ipgdozeEnumLpuart2_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart2ipgdozeEnumLpuart2_ipg_doze_0 RegisterGpr8FieldLpuart2_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart2ipgdozeEnumLpuart2_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart2ipgdozeEnumLpuart2_ipg_doze_1 RegisterGpr8FieldLpuart2_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart2ipgdozeShift = 19
	RegisterGpr8FieldLpuart2ipgdozeMask  = 0x80000
)

// GetLpuart2ipgdoze LPUART2 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart2ipgdoze() RegisterGpr8FieldLpuart2_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart2ipgdozeMask) != 0
}

// SetLpuart2ipgdoze LPUART2 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart2ipgdoze(value RegisterGpr8FieldLpuart2_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart2ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart2ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart3_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart3ipgstopmodeEnumLpuart3_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart3ipgstopmodeEnumLpuart3_ipg_stop_mode_0 RegisterGpr8FieldLpuart3_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart3ipgstopmodeEnumLpuart3_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart3ipgstopmodeEnumLpuart3_ipg_stop_mode_1 RegisterGpr8FieldLpuart3_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart3ipgstopmodeShift = 20
	RegisterGpr8FieldLpuart3ipgstopmodeMask  = 0x100000
)

// GetLpuart3ipgstopmode LPUART3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart3ipgstopmode() RegisterGpr8FieldLpuart3_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart3ipgstopmodeMask) != 0
}

// SetLpuart3ipgstopmode LPUART3 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart3ipgstopmode(value RegisterGpr8FieldLpuart3_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart3ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart3ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart3_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart3ipgdozeEnumLpuart3_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart3ipgdozeEnumLpuart3_ipg_doze_0 RegisterGpr8FieldLpuart3_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart3ipgdozeEnumLpuart3_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart3ipgdozeEnumLpuart3_ipg_doze_1 RegisterGpr8FieldLpuart3_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart3ipgdozeShift = 21
	RegisterGpr8FieldLpuart3ipgdozeMask  = 0x200000
)

// GetLpuart3ipgdoze LPUART3 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart3ipgdoze() RegisterGpr8FieldLpuart3_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart3ipgdozeMask) != 0
}

// SetLpuart3ipgdoze LPUART3 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart3ipgdoze(value RegisterGpr8FieldLpuart3_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart3ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart3ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart4_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart4ipgstopmodeEnumLpuart4_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart4ipgstopmodeEnumLpuart4_ipg_stop_mode_0 RegisterGpr8FieldLpuart4_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart4ipgstopmodeEnumLpuart4_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart4ipgstopmodeEnumLpuart4_ipg_stop_mode_1 RegisterGpr8FieldLpuart4_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart4ipgstopmodeShift = 22
	RegisterGpr8FieldLpuart4ipgstopmodeMask  = 0x400000
)

// GetLpuart4ipgstopmode LPUART4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart4ipgstopmode() RegisterGpr8FieldLpuart4_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart4ipgstopmodeMask) != 0
}

// SetLpuart4ipgstopmode LPUART4 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart4ipgstopmode(value RegisterGpr8FieldLpuart4_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart4ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart4ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart4_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart4ipgdozeEnumLpuart4_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart4ipgdozeEnumLpuart4_ipg_doze_0 RegisterGpr8FieldLpuart4_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart4ipgdozeEnumLpuart4_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart4ipgdozeEnumLpuart4_ipg_doze_1 RegisterGpr8FieldLpuart4_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart4ipgdozeShift = 23
	RegisterGpr8FieldLpuart4ipgdozeMask  = 0x800000
)

// GetLpuart4ipgdoze LPUART4 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart4ipgdoze() RegisterGpr8FieldLpuart4_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart4ipgdozeMask) != 0
}

// SetLpuart4ipgdoze LPUART4 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart4ipgdoze(value RegisterGpr8FieldLpuart4_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart4ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart4ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart5_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart5ipgstopmodeEnumLpuart5_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart5ipgstopmodeEnumLpuart5_ipg_stop_mode_0 RegisterGpr8FieldLpuart5_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart5ipgstopmodeEnumLpuart5_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart5ipgstopmodeEnumLpuart5_ipg_stop_mode_1 RegisterGpr8FieldLpuart5_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart5ipgstopmodeShift = 24
	RegisterGpr8FieldLpuart5ipgstopmodeMask  = 0x1000000
)

// GetLpuart5ipgstopmode LPUART5 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart5ipgstopmode() RegisterGpr8FieldLpuart5_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart5ipgstopmodeMask) != 0
}

// SetLpuart5ipgstopmode LPUART5 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart5ipgstopmode(value RegisterGpr8FieldLpuart5_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart5ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart5ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart5_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart5ipgdozeEnumLpuart5_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart5ipgdozeEnumLpuart5_ipg_doze_0 RegisterGpr8FieldLpuart5_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart5ipgdozeEnumLpuart5_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart5ipgdozeEnumLpuart5_ipg_doze_1 RegisterGpr8FieldLpuart5_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart5ipgdozeShift = 25
	RegisterGpr8FieldLpuart5ipgdozeMask  = 0x2000000
)

// GetLpuart5ipgdoze LPUART5 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart5ipgdoze() RegisterGpr8FieldLpuart5_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart5ipgdozeMask) != 0
}

// SetLpuart5ipgdoze LPUART5 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart5ipgdoze(value RegisterGpr8FieldLpuart5_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart5ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart5ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart6_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart6ipgstopmodeEnumLpuart6_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart6ipgstopmodeEnumLpuart6_ipg_stop_mode_0 RegisterGpr8FieldLpuart6_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart6ipgstopmodeEnumLpuart6_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart6ipgstopmodeEnumLpuart6_ipg_stop_mode_1 RegisterGpr8FieldLpuart6_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart6ipgstopmodeShift = 26
	RegisterGpr8FieldLpuart6ipgstopmodeMask  = 0x4000000
)

// GetLpuart6ipgstopmode LPUART6 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart6ipgstopmode() RegisterGpr8FieldLpuart6_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart6ipgstopmodeMask) != 0
}

// SetLpuart6ipgstopmode LPUART6 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart6ipgstopmode(value RegisterGpr8FieldLpuart6_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart6ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart6ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart6_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart6ipgdozeEnumLpuart6_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart6ipgdozeEnumLpuart6_ipg_doze_0 RegisterGpr8FieldLpuart6_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart6ipgdozeEnumLpuart6_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart6ipgdozeEnumLpuart6_ipg_doze_1 RegisterGpr8FieldLpuart6_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart6ipgdozeShift = 27
	RegisterGpr8FieldLpuart6ipgdozeMask  = 0x8000000
)

// GetLpuart6ipgdoze LPUART6 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart6ipgdoze() RegisterGpr8FieldLpuart6_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart6ipgdozeMask) != 0
}

// SetLpuart6ipgdoze LPUART6 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart6ipgdoze(value RegisterGpr8FieldLpuart6_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart6ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart6ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart7_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart7ipgstopmodeEnumLpuart7_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart7ipgstopmodeEnumLpuart7_ipg_stop_mode_0 RegisterGpr8FieldLpuart7_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart7ipgstopmodeEnumLpuart7_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart7ipgstopmodeEnumLpuart7_ipg_stop_mode_1 RegisterGpr8FieldLpuart7_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart7ipgstopmodeShift = 28
	RegisterGpr8FieldLpuart7ipgstopmodeMask  = 0x10000000
)

// GetLpuart7ipgstopmode LPUART7 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart7ipgstopmode() RegisterGpr8FieldLpuart7_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart7ipgstopmodeMask) != 0
}

// SetLpuart7ipgstopmode LPUART7 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart7ipgstopmode(value RegisterGpr8FieldLpuart7_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart7ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart7ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart7_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart7ipgdozeEnumLpuart7_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart7ipgdozeEnumLpuart7_ipg_doze_0 RegisterGpr8FieldLpuart7_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart7ipgdozeEnumLpuart7_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart7ipgdozeEnumLpuart7_ipg_doze_1 RegisterGpr8FieldLpuart7_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart7ipgdozeShift = 29
	RegisterGpr8FieldLpuart7ipgdozeMask  = 0x20000000
)

// GetLpuart7ipgdoze LPUART7 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart7ipgdoze() RegisterGpr8FieldLpuart7_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart7ipgdozeMask) != 0
}

// SetLpuart7ipgdoze LPUART7 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart7ipgdoze(value RegisterGpr8FieldLpuart7_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart7ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart7ipgdozeMask)
	}
}

type RegisterGpr8FieldLpuart8_ipg_stop_modeEnumType bool

const (
	// RegisterGpr8FieldLpuart8ipgstopmodeEnumLpuart8_ipg_stop_mode_0 the module is functional in Stop mode
	RegisterGpr8FieldLpuart8ipgstopmodeEnumLpuart8_ipg_stop_mode_0 RegisterGpr8FieldLpuart8_ipg_stop_modeEnumType = false

	// RegisterGpr8FieldLpuart8ipgstopmodeEnumLpuart8_ipg_stop_mode_1 the module is NOT functional in Stop mode, when this bit is equal to 1 and ipg_stop is asserted
	RegisterGpr8FieldLpuart8ipgstopmodeEnumLpuart8_ipg_stop_mode_1 RegisterGpr8FieldLpuart8_ipg_stop_modeEnumType = true

	RegisterGpr8FieldLpuart8ipgstopmodeShift = 30
	RegisterGpr8FieldLpuart8ipgstopmodeMask  = 0x40000000
)

// GetLpuart8ipgstopmode LPUART8 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) GetLpuart8ipgstopmode() RegisterGpr8FieldLpuart8_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart8ipgstopmodeMask) != 0
}

// SetLpuart8ipgstopmode LPUART8 stop mode selection, cannot change when ipg_stop is asserted.
func (r *RegisterGpr8Type) SetLpuart8ipgstopmode(value RegisterGpr8FieldLpuart8_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart8ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart8ipgstopmodeMask)
	}
}

type RegisterGpr8FieldLpuart8_ipg_dozeEnumType bool

const (
	// RegisterGpr8FieldLpuart8ipgdozeEnumLpuart8_ipg_doze_0 not in doze mode
	RegisterGpr8FieldLpuart8ipgdozeEnumLpuart8_ipg_doze_0 RegisterGpr8FieldLpuart8_ipg_dozeEnumType = false

	// RegisterGpr8FieldLpuart8ipgdozeEnumLpuart8_ipg_doze_1 in doze mode
	RegisterGpr8FieldLpuart8ipgdozeEnumLpuart8_ipg_doze_1 RegisterGpr8FieldLpuart8_ipg_dozeEnumType = true

	RegisterGpr8FieldLpuart8ipgdozeShift = 31
	RegisterGpr8FieldLpuart8ipgdozeMask  = 0x80000000
)

// GetLpuart8ipgdoze LPUART8 ipg_doze mode
func (r *RegisterGpr8Type) GetLpuart8ipgdoze() RegisterGpr8FieldLpuart8_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr8FieldLpuart8ipgdozeMask) != 0
}

// SetLpuart8ipgdoze LPUART8 ipg_doze mode
func (r *RegisterGpr8Type) SetLpuart8ipgdoze(value RegisterGpr8FieldLpuart8_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr8FieldLpuart8ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr8FieldLpuart8ipgdozeMask)
	}
}

// RegisterGpr9Type GPR9 General Purpose Register
type RegisterGpr9Type uint32

func (r *RegisterGpr9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr10Type GPR10 General Purpose Register
type RegisterGpr10Type uint32

func (r *RegisterGpr10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr10FieldNidenEnumType bool

const (
	// RegisterGpr10FieldNidenEnumNiden_0 Debug turned off.
	RegisterGpr10FieldNidenEnumNiden_0 RegisterGpr10FieldNidenEnumType = false

	// RegisterGpr10FieldNidenEnumNiden_1 Debug enabled (default).
	RegisterGpr10FieldNidenEnumNiden_1 RegisterGpr10FieldNidenEnumType = true

	RegisterGpr10FieldNidenShift = 0
	RegisterGpr10FieldNidenMask  = 0x1
)

// GetNiden ARM non-secure (non-invasive) debug enable
func (r *RegisterGpr10Type) GetNiden() RegisterGpr10FieldNidenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldNidenMask) != 0
}

// SetNiden ARM non-secure (non-invasive) debug enable
func (r *RegisterGpr10Type) SetNiden(value RegisterGpr10FieldNidenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldNidenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldNidenMask)
	}
}

type RegisterGpr10FieldDbg_enEnumType bool

const (
	// RegisterGpr10FieldDbgenEnumDbg_en_0 Debug turned off.
	RegisterGpr10FieldDbgenEnumDbg_en_0 RegisterGpr10FieldDbg_enEnumType = false

	// RegisterGpr10FieldDbgenEnumDbg_en_1 Debug enabled (default).
	RegisterGpr10FieldDbgenEnumDbg_en_1 RegisterGpr10FieldDbg_enEnumType = true

	RegisterGpr10FieldDbgenShift = 1
	RegisterGpr10FieldDbgenMask  = 0x2
)

// GetDbgen ARM invasive debug enable
func (r *RegisterGpr10Type) GetDbgen() RegisterGpr10FieldDbg_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldDbgenMask) != 0
}

// SetDbgen ARM invasive debug enable
func (r *RegisterGpr10Type) SetDbgen(value RegisterGpr10FieldDbg_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldDbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldDbgenMask)
	}
}

type RegisterGpr10FieldSec_err_respEnumType bool

const (
	// RegisterGpr10FieldSecerrrespEnumSec_err_resp_0 OKEY response
	RegisterGpr10FieldSecerrrespEnumSec_err_resp_0 RegisterGpr10FieldSec_err_respEnumType = false

	// RegisterGpr10FieldSecerrrespEnumSec_err_resp_1 SLVError (default)
	RegisterGpr10FieldSecerrrespEnumSec_err_resp_1 RegisterGpr10FieldSec_err_respEnumType = true

	RegisterGpr10FieldSecerrrespShift = 2
	RegisterGpr10FieldSecerrrespMask  = 0x4
)

// GetSecerrresp Security error response enable for all security gaskets (on both AHB and AXI buses)
func (r *RegisterGpr10Type) GetSecerrresp() RegisterGpr10FieldSec_err_respEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldSecerrrespMask) != 0
}

// SetSecerrresp Security error response enable for all security gaskets (on both AHB and AXI buses)
func (r *RegisterGpr10Type) SetSecerrresp(value RegisterGpr10FieldSec_err_respEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldSecerrrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldSecerrrespMask)
	}
}

type RegisterGpr10FieldDcpkey_ocotp_or_keymuxEnumType bool

const (
	// RegisterGpr10FieldDcpkeyocotporkeymuxEnumDcpkey_ocotp_or_keymux_0 Select key from Key MUX (SNVS/OTPMK).
	RegisterGpr10FieldDcpkeyocotporkeymuxEnumDcpkey_ocotp_or_keymux_0 RegisterGpr10FieldDcpkey_ocotp_or_keymuxEnumType = false

	// RegisterGpr10FieldDcpkeyocotporkeymuxEnumDcpkey_ocotp_or_keymux_1 Select key from OCOTP (SW_GP2).
	RegisterGpr10FieldDcpkeyocotporkeymuxEnumDcpkey_ocotp_or_keymux_1 RegisterGpr10FieldDcpkey_ocotp_or_keymuxEnumType = true

	RegisterGpr10FieldDcpkeyocotporkeymuxShift = 4
	RegisterGpr10FieldDcpkeyocotporkeymuxMask  = 0x10
)

// GetDcpkeyocotporkeymux DCP Key selection bit.
func (r *RegisterGpr10Type) GetDcpkeyocotporkeymux() RegisterGpr10FieldDcpkey_ocotp_or_keymuxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldDcpkeyocotporkeymuxMask) != 0
}

// SetDcpkeyocotporkeymux DCP Key selection bit.
func (r *RegisterGpr10Type) SetDcpkeyocotporkeymux(value RegisterGpr10FieldDcpkey_ocotp_or_keymuxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldDcpkeyocotporkeymuxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldDcpkeyocotporkeymuxMask)
	}
}

type RegisterGpr10FieldOcram_tz_enEnumType bool

const (
	// RegisterGpr10FieldOcramtzenEnumOcram_tz_en_0 The TrustZone feature is disabled. Entire OCRAM space is available for all access types (secure/non-secure/user/supervisor).
	RegisterGpr10FieldOcramtzenEnumOcram_tz_en_0 RegisterGpr10FieldOcram_tz_enEnumType = false

	// RegisterGpr10FieldOcramtzenEnumOcram_tz_en_1 The TrustZone feature is enabled. Access to address in the range specified by [ENDADDR:STARTADDR] follows the execution mode access policy described in CSU chapter.
	RegisterGpr10FieldOcramtzenEnumOcram_tz_en_1 RegisterGpr10FieldOcram_tz_enEnumType = true

	RegisterGpr10FieldOcramtzenShift = 8
	RegisterGpr10FieldOcramtzenMask  = 0x100
)

// GetOcramtzen OCRAM TrustZone (TZ) enable.
func (r *RegisterGpr10Type) GetOcramtzen() RegisterGpr10FieldOcram_tz_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldOcramtzenMask) != 0
}

// SetOcramtzen OCRAM TrustZone (TZ) enable.
func (r *RegisterGpr10Type) SetOcramtzen(value RegisterGpr10FieldOcram_tz_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldOcramtzenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldOcramtzenMask)
	}
}

const (
	RegisterGpr10FieldOcramtzaddrShift = 9
	RegisterGpr10FieldOcramtzaddrMask  = 0xfe00
)

// GetOcramtzaddr OCRAM TrustZone (TZ) start address
func (r *RegisterGpr10Type) GetOcramtzaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldOcramtzaddrMask) >> RegisterGpr10FieldOcramtzaddrShift)
}

// SetOcramtzaddr OCRAM TrustZone (TZ) start address
func (r *RegisterGpr10Type) SetOcramtzaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldOcramtzaddrMask)|(uint32(value)<<RegisterGpr10FieldOcramtzaddrShift))
}

type RegisterGpr10FieldLock_nidenEnumType bool

const (
	// RegisterGpr10FieldLocknidenEnumLock_niden_0 Field is not locked
	RegisterGpr10FieldLocknidenEnumLock_niden_0 RegisterGpr10FieldLock_nidenEnumType = false

	// RegisterGpr10FieldLocknidenEnumLock_niden_1 Field is locked (read access only)
	RegisterGpr10FieldLocknidenEnumLock_niden_1 RegisterGpr10FieldLock_nidenEnumType = true

	RegisterGpr10FieldLocknidenShift = 16
	RegisterGpr10FieldLocknidenMask  = 0x10000
)

// GetLockniden Lock NIDEN field for changes
func (r *RegisterGpr10Type) GetLockniden() RegisterGpr10FieldLock_nidenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLocknidenMask) != 0
}

// SetLockniden Lock NIDEN field for changes
func (r *RegisterGpr10Type) SetLockniden(value RegisterGpr10FieldLock_nidenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldLocknidenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLocknidenMask)
	}
}

type RegisterGpr10FieldLock_dbg_enEnumType bool

const (
	// RegisterGpr10FieldLockdbgenEnumLock_dbg_en_0 Field is not locked
	RegisterGpr10FieldLockdbgenEnumLock_dbg_en_0 RegisterGpr10FieldLock_dbg_enEnumType = false

	// RegisterGpr10FieldLockdbgenEnumLock_dbg_en_1 Field is locked (read access only)
	RegisterGpr10FieldLockdbgenEnumLock_dbg_en_1 RegisterGpr10FieldLock_dbg_enEnumType = true

	RegisterGpr10FieldLockdbgenShift = 17
	RegisterGpr10FieldLockdbgenMask  = 0x20000
)

// GetLockdbgen Lock DBG_EN field for changes
func (r *RegisterGpr10Type) GetLockdbgen() RegisterGpr10FieldLock_dbg_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLockdbgenMask) != 0
}

// SetLockdbgen Lock DBG_EN field for changes
func (r *RegisterGpr10Type) SetLockdbgen(value RegisterGpr10FieldLock_dbg_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldLockdbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLockdbgenMask)
	}
}

type RegisterGpr10FieldLock_sec_err_respEnumType bool

const (
	// RegisterGpr10FieldLocksecerrrespEnumLock_sec_err_resp_0 Field is not locked
	RegisterGpr10FieldLocksecerrrespEnumLock_sec_err_resp_0 RegisterGpr10FieldLock_sec_err_respEnumType = false

	// RegisterGpr10FieldLocksecerrrespEnumLock_sec_err_resp_1 Field is locked (read access only)
	RegisterGpr10FieldLocksecerrrespEnumLock_sec_err_resp_1 RegisterGpr10FieldLock_sec_err_respEnumType = true

	RegisterGpr10FieldLocksecerrrespShift = 18
	RegisterGpr10FieldLocksecerrrespMask  = 0x40000
)

// GetLocksecerrresp Lock SEC_ERR_RESP field for changes
func (r *RegisterGpr10Type) GetLocksecerrresp() RegisterGpr10FieldLock_sec_err_respEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLocksecerrrespMask) != 0
}

// SetLocksecerrresp Lock SEC_ERR_RESP field for changes
func (r *RegisterGpr10Type) SetLocksecerrresp(value RegisterGpr10FieldLock_sec_err_respEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldLocksecerrrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLocksecerrrespMask)
	}
}

type RegisterGpr10FieldLock_dcpkey_ocotp_or_keymuxEnumType bool

const (
	// RegisterGpr10FieldLockdcpkeyocotporkeymuxEnumLock_dcpkey_ocotp_or_keymux_0 Field is not locked
	RegisterGpr10FieldLockdcpkeyocotporkeymuxEnumLock_dcpkey_ocotp_or_keymux_0 RegisterGpr10FieldLock_dcpkey_ocotp_or_keymuxEnumType = false

	// RegisterGpr10FieldLockdcpkeyocotporkeymuxEnumLock_dcpkey_ocotp_or_keymux_1 Field is locked (read access only)
	RegisterGpr10FieldLockdcpkeyocotporkeymuxEnumLock_dcpkey_ocotp_or_keymux_1 RegisterGpr10FieldLock_dcpkey_ocotp_or_keymuxEnumType = true

	RegisterGpr10FieldLockdcpkeyocotporkeymuxShift = 20
	RegisterGpr10FieldLockdcpkeyocotporkeymuxMask  = 0x100000
)

// GetLockdcpkeyocotporkeymux Lock DCP Key OCOTP/Key MUX selection bit
func (r *RegisterGpr10Type) GetLockdcpkeyocotporkeymux() RegisterGpr10FieldLock_dcpkey_ocotp_or_keymuxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLockdcpkeyocotporkeymuxMask) != 0
}

// SetLockdcpkeyocotporkeymux Lock DCP Key OCOTP/Key MUX selection bit
func (r *RegisterGpr10Type) SetLockdcpkeyocotporkeymux(value RegisterGpr10FieldLock_dcpkey_ocotp_or_keymuxEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldLockdcpkeyocotporkeymuxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLockdcpkeyocotporkeymuxMask)
	}
}

type RegisterGpr10FieldLock_ocram_tz_enEnumType bool

const (
	// RegisterGpr10FieldLockocramtzenEnumLock_ocram_tz_en_0 Field is not locked
	RegisterGpr10FieldLockocramtzenEnumLock_ocram_tz_en_0 RegisterGpr10FieldLock_ocram_tz_enEnumType = false

	// RegisterGpr10FieldLockocramtzenEnumLock_ocram_tz_en_1 Field is locked (read access only)
	RegisterGpr10FieldLockocramtzenEnumLock_ocram_tz_en_1 RegisterGpr10FieldLock_ocram_tz_enEnumType = true

	RegisterGpr10FieldLockocramtzenShift = 24
	RegisterGpr10FieldLockocramtzenMask  = 0x1000000
)

// GetLockocramtzen Lock OCRAM_TZ_EN field for changes
func (r *RegisterGpr10Type) GetLockocramtzen() RegisterGpr10FieldLock_ocram_tz_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLockocramtzenMask) != 0
}

// SetLockocramtzen Lock OCRAM_TZ_EN field for changes
func (r *RegisterGpr10Type) SetLockocramtzen(value RegisterGpr10FieldLock_ocram_tz_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr10FieldLockocramtzenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLockocramtzenMask)
	}
}

type RegisterGpr10FieldLock_ocram_tz_addrEnumType uint8

const (
	// RegisterGpr10FieldLockocramtzaddrEnumLock_ocram_tz_addr_0 Field is not locked
	RegisterGpr10FieldLockocramtzaddrEnumLock_ocram_tz_addr_0 RegisterGpr10FieldLock_ocram_tz_addrEnumType = 0x0

	// RegisterGpr10FieldLockocramtzaddrEnumLock_ocram_tz_addr_1 Field is locked (read access only)
	RegisterGpr10FieldLockocramtzaddrEnumLock_ocram_tz_addr_1 RegisterGpr10FieldLock_ocram_tz_addrEnumType = 0x1

	RegisterGpr10FieldLockocramtzaddrShift = 25
	RegisterGpr10FieldLockocramtzaddrMask  = 0xfe000000
)

// GetLockocramtzaddr Lock OCRAM_TZ_ADDR field for changes
func (r *RegisterGpr10Type) GetLockocramtzaddr() RegisterGpr10FieldLock_ocram_tz_addrEnumType {
	return RegisterGpr10FieldLock_ocram_tz_addrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr10FieldLockocramtzaddrMask) >> RegisterGpr10FieldLockocramtzaddrShift)
}

// SetLockocramtzaddr Lock OCRAM_TZ_ADDR field for changes
func (r *RegisterGpr10Type) SetLockocramtzaddr(value RegisterGpr10FieldLock_ocram_tz_addrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr10FieldLockocramtzaddrMask)|(uint32(value)<<RegisterGpr10FieldLockocramtzaddrShift))
}

// RegisterGpr11Type GPR11 General Purpose Register
type RegisterGpr11Type uint32

func (r *RegisterGpr11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType uint8

const (
	// RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_0 No access protection
	RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_0 RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType = 0x0

	// RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_1 M7 debug protection enabled
	RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_1 RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType = 0x1

	// RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_2 FlexSPI access protection
	RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_2 RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType = 0x2

	// RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_3 Both M7 debug and FlexSPI access are protected
	RegisterGpr11FieldM7apcacr0ctrlEnumM7_apc_ac_r0_ctrl_3 RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType = 0x3

	RegisterGpr11FieldM7apcacr0ctrlShift = 0
	RegisterGpr11FieldM7apcacr0ctrlMask  = 0x3
)

// GetM7apcacr0ctrl Access control of memory region-0
func (r *RegisterGpr11Type) GetM7apcacr0ctrl() RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType {
	return RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr11FieldM7apcacr0ctrlMask) >> RegisterGpr11FieldM7apcacr0ctrlShift)
}

// SetM7apcacr0ctrl Access control of memory region-0
func (r *RegisterGpr11Type) SetM7apcacr0ctrl(value RegisterGpr11FieldM7_apc_ac_r0_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr11FieldM7apcacr0ctrlMask)|(uint32(value)<<RegisterGpr11FieldM7apcacr0ctrlShift))
}

type RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType uint8

const (
	// RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_0 No access protection
	RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_0 RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType = 0x0

	// RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_1 M7 debug protection enabled
	RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_1 RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType = 0x1

	// RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_2 FlexSPI access protection
	RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_2 RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType = 0x2

	// RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_3 Both M7 debug and FlexSPI access are protected
	RegisterGpr11FieldM7apcacr1ctrlEnumM7_apc_ac_r1_ctrl_3 RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType = 0x3

	RegisterGpr11FieldM7apcacr1ctrlShift = 2
	RegisterGpr11FieldM7apcacr1ctrlMask  = 0xc
)

// GetM7apcacr1ctrl Access control of memory region-1
func (r *RegisterGpr11Type) GetM7apcacr1ctrl() RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType {
	return RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr11FieldM7apcacr1ctrlMask) >> RegisterGpr11FieldM7apcacr1ctrlShift)
}

// SetM7apcacr1ctrl Access control of memory region-1
func (r *RegisterGpr11Type) SetM7apcacr1ctrl(value RegisterGpr11FieldM7_apc_ac_r1_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr11FieldM7apcacr1ctrlMask)|(uint32(value)<<RegisterGpr11FieldM7apcacr1ctrlShift))
}

type RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType uint8

const (
	// RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_0 No access protection
	RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_0 RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType = 0x0

	// RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_1 M7 debug protection enabled
	RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_1 RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType = 0x1

	// RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_2 FlexSPI access protection
	RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_2 RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType = 0x2

	// RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_3 Both M7 debug and FlexSPI access are protected
	RegisterGpr11FieldM7apcacr2ctrlEnumM7_apc_ac_r2_ctrl_3 RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType = 0x3

	RegisterGpr11FieldM7apcacr2ctrlShift = 4
	RegisterGpr11FieldM7apcacr2ctrlMask  = 0x30
)

// GetM7apcacr2ctrl Access control of memory region-2
func (r *RegisterGpr11Type) GetM7apcacr2ctrl() RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType {
	return RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr11FieldM7apcacr2ctrlMask) >> RegisterGpr11FieldM7apcacr2ctrlShift)
}

// SetM7apcacr2ctrl Access control of memory region-2
func (r *RegisterGpr11Type) SetM7apcacr2ctrl(value RegisterGpr11FieldM7_apc_ac_r2_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr11FieldM7apcacr2ctrlMask)|(uint32(value)<<RegisterGpr11FieldM7apcacr2ctrlShift))
}

type RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType uint8

const (
	// RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_0 No access protection
	RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_0 RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType = 0x0

	// RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_1 M7 debug protection enabled
	RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_1 RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType = 0x1

	// RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_2 FlexSPI access protection
	RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_2 RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType = 0x2

	// RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_3 Both M7 debug and FlexSPI access are protected
	RegisterGpr11FieldM7apcacr3ctrlEnumM7_apc_ac_r3_ctrl_3 RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType = 0x3

	RegisterGpr11FieldM7apcacr3ctrlShift = 6
	RegisterGpr11FieldM7apcacr3ctrlMask  = 0xc0
)

// GetM7apcacr3ctrl Access control of memory region-3
func (r *RegisterGpr11Type) GetM7apcacr3ctrl() RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType {
	return RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr11FieldM7apcacr3ctrlMask) >> RegisterGpr11FieldM7apcacr3ctrlShift)
}

// SetM7apcacr3ctrl Access control of memory region-3
func (r *RegisterGpr11Type) SetM7apcacr3ctrl(value RegisterGpr11FieldM7_apc_ac_r3_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr11FieldM7apcacr3ctrlMask)|(uint32(value)<<RegisterGpr11FieldM7apcacr3ctrlShift))
}

const (
	RegisterGpr11FieldBeederxenShift = 8
	RegisterGpr11FieldBeederxenMask  = 0xf00
)

// GetBeederxen BEE data decryption of memory region-n (n = 3 to 0)
func (r *RegisterGpr11Type) GetBeederxen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr11FieldBeederxenMask) >> RegisterGpr11FieldBeederxenShift)
}

// SetBeederxen BEE data decryption of memory region-n (n = 3 to 0)
func (r *RegisterGpr11Type) SetBeederxen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr11FieldBeederxenMask)|(uint32(value)<<RegisterGpr11FieldBeederxenShift))
}

// RegisterGpr12Type GPR12 General Purpose Register
type RegisterGpr12Type uint32

func (r *RegisterGpr12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr12FieldFlexio1_ipg_stop_modeEnumType bool

const (
	// RegisterGpr12FieldFlexio1ipgstopmodeEnumFlexio1_ipg_stop_mode_0 FlexIO1 is functional in Stop mode.
	RegisterGpr12FieldFlexio1ipgstopmodeEnumFlexio1_ipg_stop_mode_0 RegisterGpr12FieldFlexio1_ipg_stop_modeEnumType = false

	// RegisterGpr12FieldFlexio1ipgstopmodeEnumFlexio1_ipg_stop_mode_1 When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO1 is not functional in Stop mode.
	RegisterGpr12FieldFlexio1ipgstopmodeEnumFlexio1_ipg_stop_mode_1 RegisterGpr12FieldFlexio1_ipg_stop_modeEnumType = true

	RegisterGpr12FieldFlexio1ipgstopmodeShift = 0
	RegisterGpr12FieldFlexio1ipgstopmodeMask  = 0x1
)

// GetFlexio1ipgstopmode FlexIO1 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) GetFlexio1ipgstopmode() RegisterGpr12FieldFlexio1_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio1ipgstopmodeMask) != 0
}

// SetFlexio1ipgstopmode FlexIO1 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) SetFlexio1ipgstopmode(value RegisterGpr12FieldFlexio1_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio1ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio1ipgstopmodeMask)
	}
}

type RegisterGpr12FieldFlexio1_ipg_dozeEnumType bool

const (
	// RegisterGpr12FieldFlexio1ipgdozeEnumFlexio1_ipg_doze_0 FLEXIO1 is not in doze mode
	RegisterGpr12FieldFlexio1ipgdozeEnumFlexio1_ipg_doze_0 RegisterGpr12FieldFlexio1_ipg_dozeEnumType = false

	// RegisterGpr12FieldFlexio1ipgdozeEnumFlexio1_ipg_doze_1 FLEXIO1 is in doze mode
	RegisterGpr12FieldFlexio1ipgdozeEnumFlexio1_ipg_doze_1 RegisterGpr12FieldFlexio1_ipg_dozeEnumType = true

	RegisterGpr12FieldFlexio1ipgdozeShift = 1
	RegisterGpr12FieldFlexio1ipgdozeMask  = 0x2
)

// GetFlexio1ipgdoze FLEXIO1 ipg_doze mode
func (r *RegisterGpr12Type) GetFlexio1ipgdoze() RegisterGpr12FieldFlexio1_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio1ipgdozeMask) != 0
}

// SetFlexio1ipgdoze FLEXIO1 ipg_doze mode
func (r *RegisterGpr12Type) SetFlexio1ipgdoze(value RegisterGpr12FieldFlexio1_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio1ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio1ipgdozeMask)
	}
}

type RegisterGpr12FieldFlexio2_ipg_stop_modeEnumType bool

const (
	// RegisterGpr12FieldFlexio2ipgstopmodeEnumFlexio2_ipg_stop_mode_0 FlexIO2 is functional in Stop mode.
	RegisterGpr12FieldFlexio2ipgstopmodeEnumFlexio2_ipg_stop_mode_0 RegisterGpr12FieldFlexio2_ipg_stop_modeEnumType = false

	// RegisterGpr12FieldFlexio2ipgstopmodeEnumFlexio2_ipg_stop_mode_1 When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO2 is not functional in Stop mode.
	RegisterGpr12FieldFlexio2ipgstopmodeEnumFlexio2_ipg_stop_mode_1 RegisterGpr12FieldFlexio2_ipg_stop_modeEnumType = true

	RegisterGpr12FieldFlexio2ipgstopmodeShift = 2
	RegisterGpr12FieldFlexio2ipgstopmodeMask  = 0x4
)

// GetFlexio2ipgstopmode FlexIO2 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) GetFlexio2ipgstopmode() RegisterGpr12FieldFlexio2_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio2ipgstopmodeMask) != 0
}

// SetFlexio2ipgstopmode FlexIO2 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) SetFlexio2ipgstopmode(value RegisterGpr12FieldFlexio2_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio2ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio2ipgstopmodeMask)
	}
}

type RegisterGpr12FieldFlexio2_ipg_dozeEnumType bool

const (
	// RegisterGpr12FieldFlexio2ipgdozeEnumFlexio2_ipg_doze_0 FLEXIO2 is not in doze mode
	RegisterGpr12FieldFlexio2ipgdozeEnumFlexio2_ipg_doze_0 RegisterGpr12FieldFlexio2_ipg_dozeEnumType = false

	// RegisterGpr12FieldFlexio2ipgdozeEnumFlexio2_ipg_doze_1 FLEXIO2 is in doze mode
	RegisterGpr12FieldFlexio2ipgdozeEnumFlexio2_ipg_doze_1 RegisterGpr12FieldFlexio2_ipg_dozeEnumType = true

	RegisterGpr12FieldFlexio2ipgdozeShift = 3
	RegisterGpr12FieldFlexio2ipgdozeMask  = 0x8
)

// GetFlexio2ipgdoze FLEXIO2 ipg_doze mode
func (r *RegisterGpr12Type) GetFlexio2ipgdoze() RegisterGpr12FieldFlexio2_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio2ipgdozeMask) != 0
}

// SetFlexio2ipgdoze FLEXIO2 ipg_doze mode
func (r *RegisterGpr12Type) SetFlexio2ipgdoze(value RegisterGpr12FieldFlexio2_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio2ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio2ipgdozeMask)
	}
}

type RegisterGpr12FieldAcmp_ipg_stop_modeEnumType bool

const (
	// RegisterGpr12FieldAcmpipgstopmodeEnumAcmp_ipg_stop_mode_0 ACMP is functional in Stop mode.
	RegisterGpr12FieldAcmpipgstopmodeEnumAcmp_ipg_stop_mode_0 RegisterGpr12FieldAcmp_ipg_stop_modeEnumType = false

	// RegisterGpr12FieldAcmpipgstopmodeEnumAcmp_ipg_stop_mode_1 When this bit is equal to 1'b1 and ipg_stop is asserted, ACMP is not functional in Stop mode.
	RegisterGpr12FieldAcmpipgstopmodeEnumAcmp_ipg_stop_mode_1 RegisterGpr12FieldAcmp_ipg_stop_modeEnumType = true

	RegisterGpr12FieldAcmpipgstopmodeShift = 4
	RegisterGpr12FieldAcmpipgstopmodeMask  = 0x10
)

// GetAcmpipgstopmode ACMP stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) GetAcmpipgstopmode() RegisterGpr12FieldAcmp_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldAcmpipgstopmodeMask) != 0
}

// SetAcmpipgstopmode ACMP stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) SetAcmpipgstopmode(value RegisterGpr12FieldAcmp_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldAcmpipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldAcmpipgstopmodeMask)
	}
}

type RegisterGpr12FieldFlexio3_ipg_stop_modeEnumType bool

const (
	// RegisterGpr12FieldFlexio3ipgstopmodeEnumFlexio3_ipg_stop_mode_0 FlexIO3 is functional in Stop mode.
	RegisterGpr12FieldFlexio3ipgstopmodeEnumFlexio3_ipg_stop_mode_0 RegisterGpr12FieldFlexio3_ipg_stop_modeEnumType = false

	// RegisterGpr12FieldFlexio3ipgstopmodeEnumFlexio3_ipg_stop_mode_1 When this bit is equal to 1'b1 and ipg_stop is asserted, FlexIO3 is not functional in Stop mode.
	RegisterGpr12FieldFlexio3ipgstopmodeEnumFlexio3_ipg_stop_mode_1 RegisterGpr12FieldFlexio3_ipg_stop_modeEnumType = true

	RegisterGpr12FieldFlexio3ipgstopmodeShift = 5
	RegisterGpr12FieldFlexio3ipgstopmodeMask  = 0x20
)

// GetFlexio3ipgstopmode FlexIO3 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) GetFlexio3ipgstopmode() RegisterGpr12FieldFlexio3_ipg_stop_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio3ipgstopmodeMask) != 0
}

// SetFlexio3ipgstopmode FlexIO3 stop mode selection. Cannot change when ipg_stop is asserted.
func (r *RegisterGpr12Type) SetFlexio3ipgstopmode(value RegisterGpr12FieldFlexio3_ipg_stop_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio3ipgstopmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio3ipgstopmodeMask)
	}
}

type RegisterGpr12FieldFlexio3_ipg_dozeEnumType bool

const (
	// RegisterGpr12FieldFlexio3ipgdozeEnumFlexio3_ipg_doze_0 FLEXIO3 is not in doze mode
	RegisterGpr12FieldFlexio3ipgdozeEnumFlexio3_ipg_doze_0 RegisterGpr12FieldFlexio3_ipg_dozeEnumType = false

	// RegisterGpr12FieldFlexio3ipgdozeEnumFlexio3_ipg_doze_1 FLEXIO3 is in doze mode
	RegisterGpr12FieldFlexio3ipgdozeEnumFlexio3_ipg_doze_1 RegisterGpr12FieldFlexio3_ipg_dozeEnumType = true

	RegisterGpr12FieldFlexio3ipgdozeShift = 6
	RegisterGpr12FieldFlexio3ipgdozeMask  = 0x40
)

// GetFlexio3ipgdoze FLEXIO3 ipg_doze mode
func (r *RegisterGpr12Type) GetFlexio3ipgdoze() RegisterGpr12FieldFlexio3_ipg_dozeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr12FieldFlexio3ipgdozeMask) != 0
}

// SetFlexio3ipgdoze FLEXIO3 ipg_doze mode
func (r *RegisterGpr12Type) SetFlexio3ipgdoze(value RegisterGpr12FieldFlexio3_ipg_dozeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr12FieldFlexio3ipgdozeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr12FieldFlexio3ipgdozeMask)
	}
}

// RegisterGpr13Type GPR13 General Purpose Register
type RegisterGpr13Type uint32

func (r *RegisterGpr13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr13FieldArcache_usdhcEnumType bool

const (
	// RegisterGpr13FieldArcacheusdhcEnumArcache_usdhc_0 Cacheable attribute is off for read transactions.
	RegisterGpr13FieldArcacheusdhcEnumArcache_usdhc_0 RegisterGpr13FieldArcache_usdhcEnumType = false

	// RegisterGpr13FieldArcacheusdhcEnumArcache_usdhc_1 Cacheable attribute is on for read transactions.
	RegisterGpr13FieldArcacheusdhcEnumArcache_usdhc_1 RegisterGpr13FieldArcache_usdhcEnumType = true

	RegisterGpr13FieldArcacheusdhcShift = 0
	RegisterGpr13FieldArcacheusdhcMask  = 0x1
)

// GetArcacheusdhc uSDHC block cacheable attribute value of AXI read transactions
func (r *RegisterGpr13Type) GetArcacheusdhc() RegisterGpr13FieldArcache_usdhcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldArcacheusdhcMask) != 0
}

// SetArcacheusdhc uSDHC block cacheable attribute value of AXI read transactions
func (r *RegisterGpr13Type) SetArcacheusdhc(value RegisterGpr13FieldArcache_usdhcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr13FieldArcacheusdhcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr13FieldArcacheusdhcMask)
	}
}

type RegisterGpr13FieldAwcache_usdhcEnumType bool

const (
	// RegisterGpr13FieldAwcacheusdhcEnumAwcache_usdhc_0 Cacheable attribute is off for write transactions.
	RegisterGpr13FieldAwcacheusdhcEnumAwcache_usdhc_0 RegisterGpr13FieldAwcache_usdhcEnumType = false

	// RegisterGpr13FieldAwcacheusdhcEnumAwcache_usdhc_1 Cacheable attribute is on for write transactions.
	RegisterGpr13FieldAwcacheusdhcEnumAwcache_usdhc_1 RegisterGpr13FieldAwcache_usdhcEnumType = true

	RegisterGpr13FieldAwcacheusdhcShift = 1
	RegisterGpr13FieldAwcacheusdhcMask  = 0x2
)

// GetAwcacheusdhc uSDHC block cacheable attribute value of AXI write transactions
func (r *RegisterGpr13Type) GetAwcacheusdhc() RegisterGpr13FieldAwcache_usdhcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldAwcacheusdhcMask) != 0
}

// SetAwcacheusdhc uSDHC block cacheable attribute value of AXI write transactions
func (r *RegisterGpr13Type) SetAwcacheusdhc(value RegisterGpr13FieldAwcache_usdhcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr13FieldAwcacheusdhcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr13FieldAwcacheusdhcMask)
	}
}

type RegisterGpr13FieldCanfd_stop_reqEnumType bool

const (
	// RegisterGpr13FieldCanfdstopreqEnumCanfd_stop_req_0 stop request off
	RegisterGpr13FieldCanfdstopreqEnumCanfd_stop_req_0 RegisterGpr13FieldCanfd_stop_reqEnumType = false

	// RegisterGpr13FieldCanfdstopreqEnumCanfd_stop_req_1 stop request on
	RegisterGpr13FieldCanfdstopreqEnumCanfd_stop_req_1 RegisterGpr13FieldCanfd_stop_reqEnumType = true

	RegisterGpr13FieldCanfdstopreqShift = 4
	RegisterGpr13FieldCanfdstopreqMask  = 0x10
)

// GetCanfdstopreq CANFD stop request.
func (r *RegisterGpr13Type) GetCanfdstopreq() RegisterGpr13FieldCanfd_stop_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldCanfdstopreqMask) != 0
}

// SetCanfdstopreq CANFD stop request.
func (r *RegisterGpr13Type) SetCanfdstopreq(value RegisterGpr13FieldCanfd_stop_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr13FieldCanfdstopreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr13FieldCanfdstopreqMask)
	}
}

type RegisterGpr13FieldCache_enetEnumType bool

const (
	// RegisterGpr13FieldCacheenetEnumCache_enet_0 Cacheable attribute is off for read/write transactions.
	RegisterGpr13FieldCacheenetEnumCache_enet_0 RegisterGpr13FieldCache_enetEnumType = false

	// RegisterGpr13FieldCacheenetEnumCache_enet_1 Cacheable attribute is on for read/write transactions.
	RegisterGpr13FieldCacheenetEnumCache_enet_1 RegisterGpr13FieldCache_enetEnumType = true

	RegisterGpr13FieldCacheenetShift = 7
	RegisterGpr13FieldCacheenetMask  = 0x80
)

// GetCacheenet ENET block cacheable attribute value of AXI transactions
func (r *RegisterGpr13Type) GetCacheenet() RegisterGpr13FieldCache_enetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldCacheenetMask) != 0
}

// SetCacheenet ENET block cacheable attribute value of AXI transactions
func (r *RegisterGpr13Type) SetCacheenet(value RegisterGpr13FieldCache_enetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr13FieldCacheenetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr13FieldCacheenetMask)
	}
}

type RegisterGpr13FieldCache_usbEnumType bool

const (
	// RegisterGpr13FieldCacheusbEnumCache_usb_0 Cacheable attribute is off for read/write transactions.
	RegisterGpr13FieldCacheusbEnumCache_usb_0 RegisterGpr13FieldCache_usbEnumType = false

	// RegisterGpr13FieldCacheusbEnumCache_usb_1 Cacheable attribute is on for read/write transactions.
	RegisterGpr13FieldCacheusbEnumCache_usb_1 RegisterGpr13FieldCache_usbEnumType = true

	RegisterGpr13FieldCacheusbShift = 13
	RegisterGpr13FieldCacheusbMask  = 0x2000
)

// GetCacheusb USB block cacheable attribute value of AXI transactions
func (r *RegisterGpr13Type) GetCacheusb() RegisterGpr13FieldCache_usbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldCacheusbMask) != 0
}

// SetCacheusb USB block cacheable attribute value of AXI transactions
func (r *RegisterGpr13Type) SetCacheusb(value RegisterGpr13FieldCache_usbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr13FieldCacheusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr13FieldCacheusbMask)
	}
}

type RegisterGpr13FieldCanfd_stop_ackEnumType bool

const (
	// RegisterGpr13FieldCanfdstopackEnumCanfd_stop_ack_0 CANFD stop acknowledge is not asserted
	RegisterGpr13FieldCanfdstopackEnumCanfd_stop_ack_0 RegisterGpr13FieldCanfd_stop_ackEnumType = false

	// RegisterGpr13FieldCanfdstopackEnumCanfd_stop_ack_1 CANFD stop acknowledge is asserted
	RegisterGpr13FieldCanfdstopackEnumCanfd_stop_ack_1 RegisterGpr13FieldCanfd_stop_ackEnumType = true

	RegisterGpr13FieldCanfdstopackShift = 20
	RegisterGpr13FieldCanfdstopackMask  = 0x100000
)

// GetCanfdstopack CANFD stop acknowledge.
func (r *RegisterGpr13Type) GetCanfdstopack() RegisterGpr13FieldCanfd_stop_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr13FieldCanfdstopackMask) != 0
}

// RegisterGpr14Type GPR14 General Purpose Register
type RegisterGpr14Type uint32

func (r *RegisterGpr14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr14FieldAcmp1_cmp_igen_trim_dnEnumType bool

const (
	// RegisterGpr14FieldAcmp1cmpigentrimdnEnumAcmp1_cmp_igen_trim_dn_0 no reduce
	RegisterGpr14FieldAcmp1cmpigentrimdnEnumAcmp1_cmp_igen_trim_dn_0 RegisterGpr14FieldAcmp1_cmp_igen_trim_dnEnumType = false

	// RegisterGpr14FieldAcmp1cmpigentrimdnEnumAcmp1_cmp_igen_trim_dn_1 reduces
	RegisterGpr14FieldAcmp1cmpigentrimdnEnumAcmp1_cmp_igen_trim_dn_1 RegisterGpr14FieldAcmp1_cmp_igen_trim_dnEnumType = true

	RegisterGpr14FieldAcmp1cmpigentrimdnShift = 0
	RegisterGpr14FieldAcmp1cmpigentrimdnMask  = 0x1
)

// GetAcmp1cmpigentrimdn reduces ACMP1 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp1cmpigentrimdn() RegisterGpr14FieldAcmp1_cmp_igen_trim_dnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp1cmpigentrimdnMask) != 0
}

// SetAcmp1cmpigentrimdn reduces ACMP1 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp1cmpigentrimdn(value RegisterGpr14FieldAcmp1_cmp_igen_trim_dnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp1cmpigentrimdnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp1cmpigentrimdnMask)
	}
}

type RegisterGpr14FieldAcmp2_cmp_igen_trim_dnEnumType bool

const (
	// RegisterGpr14FieldAcmp2cmpigentrimdnEnumAcmp2_cmp_igen_trim_dn_0 no reduce
	RegisterGpr14FieldAcmp2cmpigentrimdnEnumAcmp2_cmp_igen_trim_dn_0 RegisterGpr14FieldAcmp2_cmp_igen_trim_dnEnumType = false

	// RegisterGpr14FieldAcmp2cmpigentrimdnEnumAcmp2_cmp_igen_trim_dn_1 reduces
	RegisterGpr14FieldAcmp2cmpigentrimdnEnumAcmp2_cmp_igen_trim_dn_1 RegisterGpr14FieldAcmp2_cmp_igen_trim_dnEnumType = true

	RegisterGpr14FieldAcmp2cmpigentrimdnShift = 1
	RegisterGpr14FieldAcmp2cmpigentrimdnMask  = 0x2
)

// GetAcmp2cmpigentrimdn reduces ACMP2 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp2cmpigentrimdn() RegisterGpr14FieldAcmp2_cmp_igen_trim_dnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp2cmpigentrimdnMask) != 0
}

// SetAcmp2cmpigentrimdn reduces ACMP2 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp2cmpigentrimdn(value RegisterGpr14FieldAcmp2_cmp_igen_trim_dnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp2cmpigentrimdnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp2cmpigentrimdnMask)
	}
}

type RegisterGpr14FieldAcmp3_cmp_igen_trim_dnEnumType bool

const (
	// RegisterGpr14FieldAcmp3cmpigentrimdnEnumAcmp3_cmp_igen_trim_dn_0 no reduce
	RegisterGpr14FieldAcmp3cmpigentrimdnEnumAcmp3_cmp_igen_trim_dn_0 RegisterGpr14FieldAcmp3_cmp_igen_trim_dnEnumType = false

	// RegisterGpr14FieldAcmp3cmpigentrimdnEnumAcmp3_cmp_igen_trim_dn_1 reduces
	RegisterGpr14FieldAcmp3cmpigentrimdnEnumAcmp3_cmp_igen_trim_dn_1 RegisterGpr14FieldAcmp3_cmp_igen_trim_dnEnumType = true

	RegisterGpr14FieldAcmp3cmpigentrimdnShift = 2
	RegisterGpr14FieldAcmp3cmpigentrimdnMask  = 0x4
)

// GetAcmp3cmpigentrimdn reduces ACMP3 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp3cmpigentrimdn() RegisterGpr14FieldAcmp3_cmp_igen_trim_dnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp3cmpigentrimdnMask) != 0
}

// SetAcmp3cmpigentrimdn reduces ACMP3 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp3cmpigentrimdn(value RegisterGpr14FieldAcmp3_cmp_igen_trim_dnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp3cmpigentrimdnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp3cmpigentrimdnMask)
	}
}

type RegisterGpr14FieldAcmp4_cmp_igen_trim_dnEnumType bool

const (
	// RegisterGpr14FieldAcmp4cmpigentrimdnEnumAcmp4_cmp_igen_trim_dn_0 no reduce
	RegisterGpr14FieldAcmp4cmpigentrimdnEnumAcmp4_cmp_igen_trim_dn_0 RegisterGpr14FieldAcmp4_cmp_igen_trim_dnEnumType = false

	// RegisterGpr14FieldAcmp4cmpigentrimdnEnumAcmp4_cmp_igen_trim_dn_1 reduces
	RegisterGpr14FieldAcmp4cmpigentrimdnEnumAcmp4_cmp_igen_trim_dn_1 RegisterGpr14FieldAcmp4_cmp_igen_trim_dnEnumType = true

	RegisterGpr14FieldAcmp4cmpigentrimdnShift = 3
	RegisterGpr14FieldAcmp4cmpigentrimdnMask  = 0x8
)

// GetAcmp4cmpigentrimdn reduces ACMP4 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp4cmpigentrimdn() RegisterGpr14FieldAcmp4_cmp_igen_trim_dnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp4cmpigentrimdnMask) != 0
}

// SetAcmp4cmpigentrimdn reduces ACMP4 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp4cmpigentrimdn(value RegisterGpr14FieldAcmp4_cmp_igen_trim_dnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp4cmpigentrimdnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp4cmpigentrimdnMask)
	}
}

type RegisterGpr14FieldAcmp1_cmp_igen_trim_upEnumType bool

const (
	// RegisterGpr14FieldAcmp1cmpigentrimupEnumAcmp1_cmp_igen_trim_up_0 no increase
	RegisterGpr14FieldAcmp1cmpigentrimupEnumAcmp1_cmp_igen_trim_up_0 RegisterGpr14FieldAcmp1_cmp_igen_trim_upEnumType = false

	// RegisterGpr14FieldAcmp1cmpigentrimupEnumAcmp1_cmp_igen_trim_up_1 increases
	RegisterGpr14FieldAcmp1cmpigentrimupEnumAcmp1_cmp_igen_trim_up_1 RegisterGpr14FieldAcmp1_cmp_igen_trim_upEnumType = true

	RegisterGpr14FieldAcmp1cmpigentrimupShift = 4
	RegisterGpr14FieldAcmp1cmpigentrimupMask  = 0x10
)

// GetAcmp1cmpigentrimup increases ACMP1 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp1cmpigentrimup() RegisterGpr14FieldAcmp1_cmp_igen_trim_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp1cmpigentrimupMask) != 0
}

// SetAcmp1cmpigentrimup increases ACMP1 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp1cmpigentrimup(value RegisterGpr14FieldAcmp1_cmp_igen_trim_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp1cmpigentrimupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp1cmpigentrimupMask)
	}
}

type RegisterGpr14FieldAcmp2_cmp_igen_trim_upEnumType bool

const (
	// RegisterGpr14FieldAcmp2cmpigentrimupEnumAcmp2_cmp_igen_trim_up_0 no increase
	RegisterGpr14FieldAcmp2cmpigentrimupEnumAcmp2_cmp_igen_trim_up_0 RegisterGpr14FieldAcmp2_cmp_igen_trim_upEnumType = false

	// RegisterGpr14FieldAcmp2cmpigentrimupEnumAcmp2_cmp_igen_trim_up_1 increases
	RegisterGpr14FieldAcmp2cmpigentrimupEnumAcmp2_cmp_igen_trim_up_1 RegisterGpr14FieldAcmp2_cmp_igen_trim_upEnumType = true

	RegisterGpr14FieldAcmp2cmpigentrimupShift = 5
	RegisterGpr14FieldAcmp2cmpigentrimupMask  = 0x20
)

// GetAcmp2cmpigentrimup increases ACMP2 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp2cmpigentrimup() RegisterGpr14FieldAcmp2_cmp_igen_trim_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp2cmpigentrimupMask) != 0
}

// SetAcmp2cmpigentrimup increases ACMP2 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp2cmpigentrimup(value RegisterGpr14FieldAcmp2_cmp_igen_trim_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp2cmpigentrimupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp2cmpigentrimupMask)
	}
}

type RegisterGpr14FieldAcmp3_cmp_igen_trim_upEnumType bool

const (
	// RegisterGpr14FieldAcmp3cmpigentrimupEnumAcmp3_cmp_igen_trim_up_0 no increase
	RegisterGpr14FieldAcmp3cmpigentrimupEnumAcmp3_cmp_igen_trim_up_0 RegisterGpr14FieldAcmp3_cmp_igen_trim_upEnumType = false

	// RegisterGpr14FieldAcmp3cmpigentrimupEnumAcmp3_cmp_igen_trim_up_1 increases
	RegisterGpr14FieldAcmp3cmpigentrimupEnumAcmp3_cmp_igen_trim_up_1 RegisterGpr14FieldAcmp3_cmp_igen_trim_upEnumType = true

	RegisterGpr14FieldAcmp3cmpigentrimupShift = 6
	RegisterGpr14FieldAcmp3cmpigentrimupMask  = 0x40
)

// GetAcmp3cmpigentrimup increases ACMP3 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp3cmpigentrimup() RegisterGpr14FieldAcmp3_cmp_igen_trim_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp3cmpigentrimupMask) != 0
}

// SetAcmp3cmpigentrimup increases ACMP3 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp3cmpigentrimup(value RegisterGpr14FieldAcmp3_cmp_igen_trim_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp3cmpigentrimupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp3cmpigentrimupMask)
	}
}

type RegisterGpr14FieldAcmp4_cmp_igen_trim_upEnumType bool

const (
	// RegisterGpr14FieldAcmp4cmpigentrimupEnumAcmp4_cmp_igen_trim_up_0 no increase
	RegisterGpr14FieldAcmp4cmpigentrimupEnumAcmp4_cmp_igen_trim_up_0 RegisterGpr14FieldAcmp4_cmp_igen_trim_upEnumType = false

	// RegisterGpr14FieldAcmp4cmpigentrimupEnumAcmp4_cmp_igen_trim_up_1 increases
	RegisterGpr14FieldAcmp4cmpigentrimupEnumAcmp4_cmp_igen_trim_up_1 RegisterGpr14FieldAcmp4_cmp_igen_trim_upEnumType = true

	RegisterGpr14FieldAcmp4cmpigentrimupShift = 7
	RegisterGpr14FieldAcmp4cmpigentrimupMask  = 0x80
)

// GetAcmp4cmpigentrimup increases ACMP4 internal bias current by 30%
func (r *RegisterGpr14Type) GetAcmp4cmpigentrimup() RegisterGpr14FieldAcmp4_cmp_igen_trim_upEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp4cmpigentrimupMask) != 0
}

// SetAcmp4cmpigentrimup increases ACMP4 internal bias current by 30%
func (r *RegisterGpr14Type) SetAcmp4cmpigentrimup(value RegisterGpr14FieldAcmp4_cmp_igen_trim_upEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp4cmpigentrimupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp4cmpigentrimupMask)
	}
}

type RegisterGpr14FieldAcmp1_sample_sync_enEnumType bool

const (
	// RegisterGpr14FieldAcmp1samplesyncenEnumAcmp1_sample_sync_en_0 select XBAR output
	RegisterGpr14FieldAcmp1samplesyncenEnumAcmp1_sample_sync_en_0 RegisterGpr14FieldAcmp1_sample_sync_enEnumType = false

	// RegisterGpr14FieldAcmp1samplesyncenEnumAcmp1_sample_sync_en_1 select synced sample_lv
	RegisterGpr14FieldAcmp1samplesyncenEnumAcmp1_sample_sync_en_1 RegisterGpr14FieldAcmp1_sample_sync_enEnumType = true

	RegisterGpr14FieldAcmp1samplesyncenShift = 8
	RegisterGpr14FieldAcmp1samplesyncenMask  = 0x100
)

// GetAcmp1samplesyncen ACMP1 sample_lv source select
func (r *RegisterGpr14Type) GetAcmp1samplesyncen() RegisterGpr14FieldAcmp1_sample_sync_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp1samplesyncenMask) != 0
}

// SetAcmp1samplesyncen ACMP1 sample_lv source select
func (r *RegisterGpr14Type) SetAcmp1samplesyncen(value RegisterGpr14FieldAcmp1_sample_sync_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp1samplesyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp1samplesyncenMask)
	}
}

type RegisterGpr14FieldAcmp2_sample_sync_enEnumType bool

const (
	// RegisterGpr14FieldAcmp2samplesyncenEnumAcmp2_sample_sync_en_0 select XBAR output
	RegisterGpr14FieldAcmp2samplesyncenEnumAcmp2_sample_sync_en_0 RegisterGpr14FieldAcmp2_sample_sync_enEnumType = false

	// RegisterGpr14FieldAcmp2samplesyncenEnumAcmp2_sample_sync_en_1 select synced sample_lv
	RegisterGpr14FieldAcmp2samplesyncenEnumAcmp2_sample_sync_en_1 RegisterGpr14FieldAcmp2_sample_sync_enEnumType = true

	RegisterGpr14FieldAcmp2samplesyncenShift = 9
	RegisterGpr14FieldAcmp2samplesyncenMask  = 0x200
)

// GetAcmp2samplesyncen ACMP2 sample_lv source select
func (r *RegisterGpr14Type) GetAcmp2samplesyncen() RegisterGpr14FieldAcmp2_sample_sync_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp2samplesyncenMask) != 0
}

// SetAcmp2samplesyncen ACMP2 sample_lv source select
func (r *RegisterGpr14Type) SetAcmp2samplesyncen(value RegisterGpr14FieldAcmp2_sample_sync_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp2samplesyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp2samplesyncenMask)
	}
}

type RegisterGpr14FieldAcmp3_sample_sync_enEnumType bool

const (
	// RegisterGpr14FieldAcmp3samplesyncenEnumAcmp3_sample_sync_en_0 select XBAR output
	RegisterGpr14FieldAcmp3samplesyncenEnumAcmp3_sample_sync_en_0 RegisterGpr14FieldAcmp3_sample_sync_enEnumType = false

	// RegisterGpr14FieldAcmp3samplesyncenEnumAcmp3_sample_sync_en_1 select synced sample_lv
	RegisterGpr14FieldAcmp3samplesyncenEnumAcmp3_sample_sync_en_1 RegisterGpr14FieldAcmp3_sample_sync_enEnumType = true

	RegisterGpr14FieldAcmp3samplesyncenShift = 10
	RegisterGpr14FieldAcmp3samplesyncenMask  = 0x400
)

// GetAcmp3samplesyncen ACMP3 sample_lv source select
func (r *RegisterGpr14Type) GetAcmp3samplesyncen() RegisterGpr14FieldAcmp3_sample_sync_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp3samplesyncenMask) != 0
}

// SetAcmp3samplesyncen ACMP3 sample_lv source select
func (r *RegisterGpr14Type) SetAcmp3samplesyncen(value RegisterGpr14FieldAcmp3_sample_sync_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp3samplesyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp3samplesyncenMask)
	}
}

type RegisterGpr14FieldAcmp4_sample_sync_enEnumType bool

const (
	// RegisterGpr14FieldAcmp4samplesyncenEnumAcmp4_sample_sync_en_0 select XBAR output
	RegisterGpr14FieldAcmp4samplesyncenEnumAcmp4_sample_sync_en_0 RegisterGpr14FieldAcmp4_sample_sync_enEnumType = false

	// RegisterGpr14FieldAcmp4samplesyncenEnumAcmp4_sample_sync_en_1 select synced sample_lv
	RegisterGpr14FieldAcmp4samplesyncenEnumAcmp4_sample_sync_en_1 RegisterGpr14FieldAcmp4_sample_sync_enEnumType = true

	RegisterGpr14FieldAcmp4samplesyncenShift = 11
	RegisterGpr14FieldAcmp4samplesyncenMask  = 0x800
)

// GetAcmp4samplesyncen ACMP4 sample_lv source select
func (r *RegisterGpr14Type) GetAcmp4samplesyncen() RegisterGpr14FieldAcmp4_sample_sync_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldAcmp4samplesyncenMask) != 0
}

// SetAcmp4samplesyncen ACMP4 sample_lv source select
func (r *RegisterGpr14Type) SetAcmp4samplesyncen(value RegisterGpr14FieldAcmp4_sample_sync_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr14FieldAcmp4samplesyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldAcmp4samplesyncenMask)
	}
}

type RegisterGpr14FieldCm7_cfgitcmszEnumType uint8

const (
	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_0 0 KB (No ITCM)
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_0 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x0

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_3 4 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_3 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x3

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_4 8 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_4 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x4

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_5 16 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_5 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x5

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_6 32 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_6 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x6

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_7 64 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_7 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x7

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_8 128 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_8 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x8

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_9 256 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_9 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0x9

	// RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_10 512 KB
	RegisterGpr14FieldCm7cfgitcmszEnumCm7_cfgitcmsz_10 RegisterGpr14FieldCm7_cfgitcmszEnumType = 0xa

	RegisterGpr14FieldCm7cfgitcmszShift = 16
	RegisterGpr14FieldCm7cfgitcmszMask  = 0xf0000
)

// GetCm7cfgitcmsz ITCM total size configuration
func (r *RegisterGpr14Type) GetCm7cfgitcmsz() RegisterGpr14FieldCm7_cfgitcmszEnumType {
	return RegisterGpr14FieldCm7_cfgitcmszEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldCm7cfgitcmszMask) >> RegisterGpr14FieldCm7cfgitcmszShift)
}

// SetCm7cfgitcmsz ITCM total size configuration
func (r *RegisterGpr14Type) SetCm7cfgitcmsz(value RegisterGpr14FieldCm7_cfgitcmszEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldCm7cfgitcmszMask)|(uint32(value)<<RegisterGpr14FieldCm7cfgitcmszShift))
}

type RegisterGpr14FieldCm7_cfgdtcmszEnumType uint8

const (
	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_0 0 KB (No DTCM)
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_0 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x0

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_3 4 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_3 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x3

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_4 8 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_4 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x4

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_5 16 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_5 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x5

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_6 32 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_6 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x6

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_7 64 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_7 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x7

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_8 128 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_8 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x8

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_9 256 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_9 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0x9

	// RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_10 512 KB
	RegisterGpr14FieldCm7cfgdtcmszEnumCm7_cfgdtcmsz_10 RegisterGpr14FieldCm7_cfgdtcmszEnumType = 0xa

	RegisterGpr14FieldCm7cfgdtcmszShift = 20
	RegisterGpr14FieldCm7cfgdtcmszMask  = 0xf00000
)

// GetCm7cfgdtcmsz DTCM total size configuration
func (r *RegisterGpr14Type) GetCm7cfgdtcmsz() RegisterGpr14FieldCm7_cfgdtcmszEnumType {
	return RegisterGpr14FieldCm7_cfgdtcmszEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr14FieldCm7cfgdtcmszMask) >> RegisterGpr14FieldCm7cfgdtcmszShift)
}

// SetCm7cfgdtcmsz DTCM total size configuration
func (r *RegisterGpr14Type) SetCm7cfgdtcmsz(value RegisterGpr14FieldCm7_cfgdtcmszEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr14FieldCm7cfgdtcmszMask)|(uint32(value)<<RegisterGpr14FieldCm7cfgdtcmszShift))
}

// RegisterGpr15Type GPR15 General Purpose Register
type RegisterGpr15Type uint32

func (r *RegisterGpr15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr16Type GPR16 General Purpose Register
type RegisterGpr16Type uint32

func (r *RegisterGpr16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr16FieldInit_itcm_enEnumType bool

const (
	// RegisterGpr16FieldInititcmenEnumInit_itcm_en_0 ITCM is disabled
	RegisterGpr16FieldInititcmenEnumInit_itcm_en_0 RegisterGpr16FieldInit_itcm_enEnumType = false

	// RegisterGpr16FieldInititcmenEnumInit_itcm_en_1 ITCM is enabled
	RegisterGpr16FieldInititcmenEnumInit_itcm_en_1 RegisterGpr16FieldInit_itcm_enEnumType = true

	RegisterGpr16FieldInititcmenShift = 0
	RegisterGpr16FieldInititcmenMask  = 0x1
)

// GetInititcmen ITCM enable initialization out of reset
func (r *RegisterGpr16Type) GetInititcmen() RegisterGpr16FieldInit_itcm_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr16FieldInititcmenMask) != 0
}

// SetInititcmen ITCM enable initialization out of reset
func (r *RegisterGpr16Type) SetInititcmen(value RegisterGpr16FieldInit_itcm_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr16FieldInititcmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr16FieldInititcmenMask)
	}
}

type RegisterGpr16FieldInit_dtcm_enEnumType bool

const (
	// RegisterGpr16FieldInitdtcmenEnumInit_dtcm_en_0 DTCM is disabled
	RegisterGpr16FieldInitdtcmenEnumInit_dtcm_en_0 RegisterGpr16FieldInit_dtcm_enEnumType = false

	// RegisterGpr16FieldInitdtcmenEnumInit_dtcm_en_1 DTCM is enabled
	RegisterGpr16FieldInitdtcmenEnumInit_dtcm_en_1 RegisterGpr16FieldInit_dtcm_enEnumType = true

	RegisterGpr16FieldInitdtcmenShift = 1
	RegisterGpr16FieldInitdtcmenMask  = 0x2
)

// GetInitdtcmen DTCM enable initialization out of reset
func (r *RegisterGpr16Type) GetInitdtcmen() RegisterGpr16FieldInit_dtcm_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr16FieldInitdtcmenMask) != 0
}

// SetInitdtcmen DTCM enable initialization out of reset
func (r *RegisterGpr16Type) SetInitdtcmen(value RegisterGpr16FieldInit_dtcm_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr16FieldInitdtcmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr16FieldInitdtcmenMask)
	}
}

type RegisterGpr16FieldFlexram_bank_cfg_selEnumType bool

const (
	// RegisterGpr16FieldFlexrambankcfgselEnumFlexram_bank_cfg_sel_0 use fuse value to config
	RegisterGpr16FieldFlexrambankcfgselEnumFlexram_bank_cfg_sel_0 RegisterGpr16FieldFlexram_bank_cfg_selEnumType = false

	// RegisterGpr16FieldFlexrambankcfgselEnumFlexram_bank_cfg_sel_1 use FLEXRAM_BANK_CFG to config
	RegisterGpr16FieldFlexrambankcfgselEnumFlexram_bank_cfg_sel_1 RegisterGpr16FieldFlexram_bank_cfg_selEnumType = true

	RegisterGpr16FieldFlexrambankcfgselShift = 2
	RegisterGpr16FieldFlexrambankcfgselMask  = 0x4
)

// GetFlexrambankcfgsel FlexRAM bank config source select
func (r *RegisterGpr16Type) GetFlexrambankcfgsel() RegisterGpr16FieldFlexram_bank_cfg_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr16FieldFlexrambankcfgselMask) != 0
}

// SetFlexrambankcfgsel FlexRAM bank config source select
func (r *RegisterGpr16Type) SetFlexrambankcfgsel(value RegisterGpr16FieldFlexram_bank_cfg_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr16FieldFlexrambankcfgselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr16FieldFlexrambankcfgselMask)
	}
}

// RegisterGpr17Type GPR17 General Purpose Register
type RegisterGpr17Type uint32

func (r *RegisterGpr17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr17FieldFlexrambankcfgShift = 0
	RegisterGpr17FieldFlexrambankcfgMask  = 0xffffffff
)

// GetFlexrambankcfg FlexRAM bank config value
func (r *RegisterGpr17Type) GetFlexrambankcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr17FieldFlexrambankcfgMask) >> RegisterGpr17FieldFlexrambankcfgShift)
}

// SetFlexrambankcfg FlexRAM bank config value
func (r *RegisterGpr17Type) SetFlexrambankcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr17FieldFlexrambankcfgMask)|(uint32(value)<<RegisterGpr17FieldFlexrambankcfgShift))
}

// RegisterGpr18Type GPR18 General Purpose Register
type RegisterGpr18Type uint32

func (r *RegisterGpr18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr18FieldLock_m7_apc_ac_r0_botEnumType bool

const (
	// RegisterGpr18FieldLockm7apcacr0botEnumLock_m7_apc_ac_r0_bot_0 Register field [31:1] is not locked
	RegisterGpr18FieldLockm7apcacr0botEnumLock_m7_apc_ac_r0_bot_0 RegisterGpr18FieldLock_m7_apc_ac_r0_botEnumType = false

	// RegisterGpr18FieldLockm7apcacr0botEnumLock_m7_apc_ac_r0_bot_1 Register field [31:1] is locked (read access only)
	RegisterGpr18FieldLockm7apcacr0botEnumLock_m7_apc_ac_r0_bot_1 RegisterGpr18FieldLock_m7_apc_ac_r0_botEnumType = true

	RegisterGpr18FieldLockm7apcacr0botShift = 0
	RegisterGpr18FieldLockm7apcacr0botMask  = 0x1
)

// GetLockm7apcacr0bot lock M7_APC_AC_R0_BOT field for changes
func (r *RegisterGpr18Type) GetLockm7apcacr0bot() RegisterGpr18FieldLock_m7_apc_ac_r0_botEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr18FieldLockm7apcacr0botMask) != 0
}

// SetLockm7apcacr0bot lock M7_APC_AC_R0_BOT field for changes
func (r *RegisterGpr18Type) SetLockm7apcacr0bot(value RegisterGpr18FieldLock_m7_apc_ac_r0_botEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr18FieldLockm7apcacr0botMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr18FieldLockm7apcacr0botMask)
	}
}

const (
	RegisterGpr18FieldM7apcacr0botShift = 3
	RegisterGpr18FieldM7apcacr0botMask  = 0xfffffff8
)

// GetM7apcacr0bot APC end address of memory region-0
func (r *RegisterGpr18Type) GetM7apcacr0bot() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr18FieldM7apcacr0botMask) >> RegisterGpr18FieldM7apcacr0botShift)
}

// SetM7apcacr0bot APC end address of memory region-0
func (r *RegisterGpr18Type) SetM7apcacr0bot(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr18FieldM7apcacr0botMask)|(uint32(value)<<RegisterGpr18FieldM7apcacr0botShift))
}

// RegisterGpr19Type GPR19 General Purpose Register
type RegisterGpr19Type uint32

func (r *RegisterGpr19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr19FieldLock_m7_apc_ac_r0_topEnumType bool

const (
	// RegisterGpr19FieldLockm7apcacr0topEnumLock_m7_apc_ac_r0_top_0 Register field [31:1] is not locked
	RegisterGpr19FieldLockm7apcacr0topEnumLock_m7_apc_ac_r0_top_0 RegisterGpr19FieldLock_m7_apc_ac_r0_topEnumType = false

	// RegisterGpr19FieldLockm7apcacr0topEnumLock_m7_apc_ac_r0_top_1 Register field [31:1] is locked (read access only)
	RegisterGpr19FieldLockm7apcacr0topEnumLock_m7_apc_ac_r0_top_1 RegisterGpr19FieldLock_m7_apc_ac_r0_topEnumType = true

	RegisterGpr19FieldLockm7apcacr0topShift = 0
	RegisterGpr19FieldLockm7apcacr0topMask  = 0x1
)

// GetLockm7apcacr0top lock M7_APC_AC_R0_TOP field for changes
func (r *RegisterGpr19Type) GetLockm7apcacr0top() RegisterGpr19FieldLock_m7_apc_ac_r0_topEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr19FieldLockm7apcacr0topMask) != 0
}

// SetLockm7apcacr0top lock M7_APC_AC_R0_TOP field for changes
func (r *RegisterGpr19Type) SetLockm7apcacr0top(value RegisterGpr19FieldLock_m7_apc_ac_r0_topEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr19FieldLockm7apcacr0topMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr19FieldLockm7apcacr0topMask)
	}
}

const (
	RegisterGpr19FieldM7apcacr0topShift = 3
	RegisterGpr19FieldM7apcacr0topMask  = 0xfffffff8
)

// GetM7apcacr0top APC start address of memory region-0
func (r *RegisterGpr19Type) GetM7apcacr0top() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr19FieldM7apcacr0topMask) >> RegisterGpr19FieldM7apcacr0topShift)
}

// SetM7apcacr0top APC start address of memory region-0
func (r *RegisterGpr19Type) SetM7apcacr0top(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr19FieldM7apcacr0topMask)|(uint32(value)<<RegisterGpr19FieldM7apcacr0topShift))
}

// RegisterGpr20Type GPR20 General Purpose Register
type RegisterGpr20Type uint32

func (r *RegisterGpr20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr20FieldLock_m7_apc_ac_r1_botEnumType bool

const (
	// RegisterGpr20FieldLockm7apcacr1botEnumLock_m7_apc_ac_r1_bot_0 Register field [31:1] is not locked
	RegisterGpr20FieldLockm7apcacr1botEnumLock_m7_apc_ac_r1_bot_0 RegisterGpr20FieldLock_m7_apc_ac_r1_botEnumType = false

	// RegisterGpr20FieldLockm7apcacr1botEnumLock_m7_apc_ac_r1_bot_1 Register field [31:1] is locked (read access only)
	RegisterGpr20FieldLockm7apcacr1botEnumLock_m7_apc_ac_r1_bot_1 RegisterGpr20FieldLock_m7_apc_ac_r1_botEnumType = true

	RegisterGpr20FieldLockm7apcacr1botShift = 0
	RegisterGpr20FieldLockm7apcacr1botMask  = 0x1
)

// GetLockm7apcacr1bot lock M7_APC_AC_R1_BOT field for changes
func (r *RegisterGpr20Type) GetLockm7apcacr1bot() RegisterGpr20FieldLock_m7_apc_ac_r1_botEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr20FieldLockm7apcacr1botMask) != 0
}

// SetLockm7apcacr1bot lock M7_APC_AC_R1_BOT field for changes
func (r *RegisterGpr20Type) SetLockm7apcacr1bot(value RegisterGpr20FieldLock_m7_apc_ac_r1_botEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr20FieldLockm7apcacr1botMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr20FieldLockm7apcacr1botMask)
	}
}

const (
	RegisterGpr20FieldM7apcacr1botShift = 3
	RegisterGpr20FieldM7apcacr1botMask  = 0xfffffff8
)

// GetM7apcacr1bot APC end address of memory region-1
func (r *RegisterGpr20Type) GetM7apcacr1bot() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr20FieldM7apcacr1botMask) >> RegisterGpr20FieldM7apcacr1botShift)
}

// SetM7apcacr1bot APC end address of memory region-1
func (r *RegisterGpr20Type) SetM7apcacr1bot(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr20FieldM7apcacr1botMask)|(uint32(value)<<RegisterGpr20FieldM7apcacr1botShift))
}

// RegisterGpr21Type GPR21 General Purpose Register
type RegisterGpr21Type uint32

func (r *RegisterGpr21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr21FieldLock_m7_apc_ac_r1_topEnumType bool

const (
	// RegisterGpr21FieldLockm7apcacr1topEnumLock_m7_apc_ac_r1_top_0 Register field [31:1] is not locked
	RegisterGpr21FieldLockm7apcacr1topEnumLock_m7_apc_ac_r1_top_0 RegisterGpr21FieldLock_m7_apc_ac_r1_topEnumType = false

	// RegisterGpr21FieldLockm7apcacr1topEnumLock_m7_apc_ac_r1_top_1 Register field [31:1] is locked (read access only)
	RegisterGpr21FieldLockm7apcacr1topEnumLock_m7_apc_ac_r1_top_1 RegisterGpr21FieldLock_m7_apc_ac_r1_topEnumType = true

	RegisterGpr21FieldLockm7apcacr1topShift = 0
	RegisterGpr21FieldLockm7apcacr1topMask  = 0x1
)

// GetLockm7apcacr1top lock M7_APC_AC_R1_TOP field for changes
func (r *RegisterGpr21Type) GetLockm7apcacr1top() RegisterGpr21FieldLock_m7_apc_ac_r1_topEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr21FieldLockm7apcacr1topMask) != 0
}

// SetLockm7apcacr1top lock M7_APC_AC_R1_TOP field for changes
func (r *RegisterGpr21Type) SetLockm7apcacr1top(value RegisterGpr21FieldLock_m7_apc_ac_r1_topEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr21FieldLockm7apcacr1topMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr21FieldLockm7apcacr1topMask)
	}
}

const (
	RegisterGpr21FieldM7apcacr1topShift = 3
	RegisterGpr21FieldM7apcacr1topMask  = 0xfffffff8
)

// GetM7apcacr1top APC start address of memory region-1
func (r *RegisterGpr21Type) GetM7apcacr1top() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr21FieldM7apcacr1topMask) >> RegisterGpr21FieldM7apcacr1topShift)
}

// SetM7apcacr1top APC start address of memory region-1
func (r *RegisterGpr21Type) SetM7apcacr1top(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr21FieldM7apcacr1topMask)|(uint32(value)<<RegisterGpr21FieldM7apcacr1topShift))
}

// RegisterGpr22Type GPR22 General Purpose Register
type RegisterGpr22Type uint32

func (r *RegisterGpr22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr22FieldLock_m7_apc_ac_r2_botEnumType bool

const (
	// RegisterGpr22FieldLockm7apcacr2botEnumLock_m7_apc_ac_r2_bot_0 Register field [31:1] is not locked
	RegisterGpr22FieldLockm7apcacr2botEnumLock_m7_apc_ac_r2_bot_0 RegisterGpr22FieldLock_m7_apc_ac_r2_botEnumType = false

	// RegisterGpr22FieldLockm7apcacr2botEnumLock_m7_apc_ac_r2_bot_1 Register field [31:1] is locked (read access only)
	RegisterGpr22FieldLockm7apcacr2botEnumLock_m7_apc_ac_r2_bot_1 RegisterGpr22FieldLock_m7_apc_ac_r2_botEnumType = true

	RegisterGpr22FieldLockm7apcacr2botShift = 0
	RegisterGpr22FieldLockm7apcacr2botMask  = 0x1
)

// GetLockm7apcacr2bot lock M7_APC_AC_R2_BOT field for changes
func (r *RegisterGpr22Type) GetLockm7apcacr2bot() RegisterGpr22FieldLock_m7_apc_ac_r2_botEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr22FieldLockm7apcacr2botMask) != 0
}

// SetLockm7apcacr2bot lock M7_APC_AC_R2_BOT field for changes
func (r *RegisterGpr22Type) SetLockm7apcacr2bot(value RegisterGpr22FieldLock_m7_apc_ac_r2_botEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr22FieldLockm7apcacr2botMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr22FieldLockm7apcacr2botMask)
	}
}

const (
	RegisterGpr22FieldM7apcacr2botShift = 3
	RegisterGpr22FieldM7apcacr2botMask  = 0xfffffff8
)

// GetM7apcacr2bot APC end address of memory region-2
func (r *RegisterGpr22Type) GetM7apcacr2bot() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr22FieldM7apcacr2botMask) >> RegisterGpr22FieldM7apcacr2botShift)
}

// SetM7apcacr2bot APC end address of memory region-2
func (r *RegisterGpr22Type) SetM7apcacr2bot(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr22FieldM7apcacr2botMask)|(uint32(value)<<RegisterGpr22FieldM7apcacr2botShift))
}

// RegisterGpr23Type GPR23 General Purpose Register
type RegisterGpr23Type uint32

func (r *RegisterGpr23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr23FieldLock_m7_apc_ac_r2_topEnumType bool

const (
	// RegisterGpr23FieldLockm7apcacr2topEnumLock_m7_apc_ac_r2_top_0 Register field [31:1] is not locked
	RegisterGpr23FieldLockm7apcacr2topEnumLock_m7_apc_ac_r2_top_0 RegisterGpr23FieldLock_m7_apc_ac_r2_topEnumType = false

	// RegisterGpr23FieldLockm7apcacr2topEnumLock_m7_apc_ac_r2_top_1 Register field [31:1] is locked (read access only)
	RegisterGpr23FieldLockm7apcacr2topEnumLock_m7_apc_ac_r2_top_1 RegisterGpr23FieldLock_m7_apc_ac_r2_topEnumType = true

	RegisterGpr23FieldLockm7apcacr2topShift = 0
	RegisterGpr23FieldLockm7apcacr2topMask  = 0x1
)

// GetLockm7apcacr2top lock M7_APC_AC_R2_TOP field for changes
func (r *RegisterGpr23Type) GetLockm7apcacr2top() RegisterGpr23FieldLock_m7_apc_ac_r2_topEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr23FieldLockm7apcacr2topMask) != 0
}

// SetLockm7apcacr2top lock M7_APC_AC_R2_TOP field for changes
func (r *RegisterGpr23Type) SetLockm7apcacr2top(value RegisterGpr23FieldLock_m7_apc_ac_r2_topEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr23FieldLockm7apcacr2topMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr23FieldLockm7apcacr2topMask)
	}
}

const (
	RegisterGpr23FieldM7apcacr2topShift = 3
	RegisterGpr23FieldM7apcacr2topMask  = 0xfffffff8
)

// GetM7apcacr2top APC start address of memory region-2
func (r *RegisterGpr23Type) GetM7apcacr2top() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr23FieldM7apcacr2topMask) >> RegisterGpr23FieldM7apcacr2topShift)
}

// SetM7apcacr2top APC start address of memory region-2
func (r *RegisterGpr23Type) SetM7apcacr2top(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr23FieldM7apcacr2topMask)|(uint32(value)<<RegisterGpr23FieldM7apcacr2topShift))
}

// RegisterGpr24Type GPR24 General Purpose Register
type RegisterGpr24Type uint32

func (r *RegisterGpr24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr24FieldLock_m7_apc_ac_r3_botEnumType bool

const (
	// RegisterGpr24FieldLockm7apcacr3botEnumLock_m7_apc_ac_r3_bot_0 Register field [31:1] is not locked
	RegisterGpr24FieldLockm7apcacr3botEnumLock_m7_apc_ac_r3_bot_0 RegisterGpr24FieldLock_m7_apc_ac_r3_botEnumType = false

	// RegisterGpr24FieldLockm7apcacr3botEnumLock_m7_apc_ac_r3_bot_1 Register field [31:1] is locked (read access only)
	RegisterGpr24FieldLockm7apcacr3botEnumLock_m7_apc_ac_r3_bot_1 RegisterGpr24FieldLock_m7_apc_ac_r3_botEnumType = true

	RegisterGpr24FieldLockm7apcacr3botShift = 0
	RegisterGpr24FieldLockm7apcacr3botMask  = 0x1
)

// GetLockm7apcacr3bot lock M7_APC_AC_R3_BOT field for changes
func (r *RegisterGpr24Type) GetLockm7apcacr3bot() RegisterGpr24FieldLock_m7_apc_ac_r3_botEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr24FieldLockm7apcacr3botMask) != 0
}

// SetLockm7apcacr3bot lock M7_APC_AC_R3_BOT field for changes
func (r *RegisterGpr24Type) SetLockm7apcacr3bot(value RegisterGpr24FieldLock_m7_apc_ac_r3_botEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr24FieldLockm7apcacr3botMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr24FieldLockm7apcacr3botMask)
	}
}

const (
	RegisterGpr24FieldM7apcacr3botShift = 3
	RegisterGpr24FieldM7apcacr3botMask  = 0xfffffff8
)

// GetM7apcacr3bot APC end address of memory region-3
func (r *RegisterGpr24Type) GetM7apcacr3bot() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr24FieldM7apcacr3botMask) >> RegisterGpr24FieldM7apcacr3botShift)
}

// SetM7apcacr3bot APC end address of memory region-3
func (r *RegisterGpr24Type) SetM7apcacr3bot(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr24FieldM7apcacr3botMask)|(uint32(value)<<RegisterGpr24FieldM7apcacr3botShift))
}

// RegisterGpr25Type GPR25 General Purpose Register
type RegisterGpr25Type uint32

func (r *RegisterGpr25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr25FieldLock_m7_apc_ac_r3_topEnumType bool

const (
	// RegisterGpr25FieldLockm7apcacr3topEnumLock_m7_apc_ac_r3_top_0 Register field [31:1] is not locked
	RegisterGpr25FieldLockm7apcacr3topEnumLock_m7_apc_ac_r3_top_0 RegisterGpr25FieldLock_m7_apc_ac_r3_topEnumType = false

	// RegisterGpr25FieldLockm7apcacr3topEnumLock_m7_apc_ac_r3_top_1 Register field [31:1] is locked (read access only)
	RegisterGpr25FieldLockm7apcacr3topEnumLock_m7_apc_ac_r3_top_1 RegisterGpr25FieldLock_m7_apc_ac_r3_topEnumType = true

	RegisterGpr25FieldLockm7apcacr3topShift = 0
	RegisterGpr25FieldLockm7apcacr3topMask  = 0x1
)

// GetLockm7apcacr3top lock M7_APC_AC_R3_TOP field for changes
func (r *RegisterGpr25Type) GetLockm7apcacr3top() RegisterGpr25FieldLock_m7_apc_ac_r3_topEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr25FieldLockm7apcacr3topMask) != 0
}

// SetLockm7apcacr3top lock M7_APC_AC_R3_TOP field for changes
func (r *RegisterGpr25Type) SetLockm7apcacr3top(value RegisterGpr25FieldLock_m7_apc_ac_r3_topEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr25FieldLockm7apcacr3topMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr25FieldLockm7apcacr3topMask)
	}
}

const (
	RegisterGpr25FieldM7apcacr3topShift = 3
	RegisterGpr25FieldM7apcacr3topMask  = 0xfffffff8
)

// GetM7apcacr3top APC start address of memory region-3
func (r *RegisterGpr25Type) GetM7apcacr3top() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr25FieldM7apcacr3topMask) >> RegisterGpr25FieldM7apcacr3topShift)
}

// SetM7apcacr3top APC start address of memory region-3
func (r *RegisterGpr25Type) SetM7apcacr3top(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr25FieldM7apcacr3topMask)|(uint32(value)<<RegisterGpr25FieldM7apcacr3topShift))
}

// RegisterGpr26Type GPR26 General Purpose Register
type RegisterGpr26Type uint32

func (r *RegisterGpr26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr26FieldGpiomux1gpioselShift = 0
	RegisterGpr26FieldGpiomux1gpioselMask  = 0xffffffff
)

// GetGpiomux1gpiosel GPIO1 and GPIO6 share same IO MUX function, GPIO_MUX1 selects one GPIO function.
func (r *RegisterGpr26Type) GetGpiomux1gpiosel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr26FieldGpiomux1gpioselMask) >> RegisterGpr26FieldGpiomux1gpioselShift)
}

// SetGpiomux1gpiosel GPIO1 and GPIO6 share same IO MUX function, GPIO_MUX1 selects one GPIO function.
func (r *RegisterGpr26Type) SetGpiomux1gpiosel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr26FieldGpiomux1gpioselMask)|(uint32(value)<<RegisterGpr26FieldGpiomux1gpioselShift))
}

// RegisterGpr27Type GPR27 General Purpose Register
type RegisterGpr27Type uint32

func (r *RegisterGpr27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr27FieldGpiomux2gpioselShift = 0
	RegisterGpr27FieldGpiomux2gpioselMask  = 0xffffffff
)

// GetGpiomux2gpiosel GPIO2 and GPIO7 share same IO MUX function, GPIO_MUX2 selects one GPIO function.
func (r *RegisterGpr27Type) GetGpiomux2gpiosel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr27FieldGpiomux2gpioselMask) >> RegisterGpr27FieldGpiomux2gpioselShift)
}

// SetGpiomux2gpiosel GPIO2 and GPIO7 share same IO MUX function, GPIO_MUX2 selects one GPIO function.
func (r *RegisterGpr27Type) SetGpiomux2gpiosel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr27FieldGpiomux2gpioselMask)|(uint32(value)<<RegisterGpr27FieldGpiomux2gpioselShift))
}

// RegisterGpr28Type GPR28 General Purpose Register
type RegisterGpr28Type uint32

func (r *RegisterGpr28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr28FieldGpiomux3gpioselShift = 0
	RegisterGpr28FieldGpiomux3gpioselMask  = 0xffffffff
)

// GetGpiomux3gpiosel GPIO3 and GPIO8 share same IO MUX function, GPIO_MUX3 selects one GPIO function.
func (r *RegisterGpr28Type) GetGpiomux3gpiosel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr28FieldGpiomux3gpioselMask) >> RegisterGpr28FieldGpiomux3gpioselShift)
}

// SetGpiomux3gpiosel GPIO3 and GPIO8 share same IO MUX function, GPIO_MUX3 selects one GPIO function.
func (r *RegisterGpr28Type) SetGpiomux3gpiosel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr28FieldGpiomux3gpioselMask)|(uint32(value)<<RegisterGpr28FieldGpiomux3gpioselShift))
}

// RegisterGpr29Type GPR29 General Purpose Register
type RegisterGpr29Type uint32

func (r *RegisterGpr29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr29FieldGpiomux4gpioselShift = 0
	RegisterGpr29FieldGpiomux4gpioselMask  = 0xffffffff
)

// GetGpiomux4gpiosel GPIO4 and GPIO9 share same IO MUX function, GPIO_MUX4 selects one GPIO function.
func (r *RegisterGpr29Type) GetGpiomux4gpiosel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr29FieldGpiomux4gpioselMask) >> RegisterGpr29FieldGpiomux4gpioselShift)
}

// SetGpiomux4gpiosel GPIO4 and GPIO9 share same IO MUX function, GPIO_MUX4 selects one GPIO function.
func (r *RegisterGpr29Type) SetGpiomux4gpiosel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr29FieldGpiomux4gpioselMask)|(uint32(value)<<RegisterGpr29FieldGpiomux4gpioselShift))
}

// RegisterGpr30Type GPR30 General Purpose Register
type RegisterGpr30Type uint32

func (r *RegisterGpr30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr30FieldFlexspiremapaddrstartShift = 12
	RegisterGpr30FieldFlexspiremapaddrstartMask  = 0xfffff000
)

// GetFlexspiremapaddrstart Start address of flexspi1 and flexspi2
func (r *RegisterGpr30Type) GetFlexspiremapaddrstart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr30FieldFlexspiremapaddrstartMask) >> RegisterGpr30FieldFlexspiremapaddrstartShift)
}

// SetFlexspiremapaddrstart Start address of flexspi1 and flexspi2
func (r *RegisterGpr30Type) SetFlexspiremapaddrstart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr30FieldFlexspiremapaddrstartMask)|(uint32(value)<<RegisterGpr30FieldFlexspiremapaddrstartShift))
}

// RegisterGpr31Type GPR31 General Purpose Register
type RegisterGpr31Type uint32

func (r *RegisterGpr31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr31FieldFlexspiremapaddrendShift = 12
	RegisterGpr31FieldFlexspiremapaddrendMask  = 0xfffff000
)

// GetFlexspiremapaddrend End address of flexspi1 and flexspi2
func (r *RegisterGpr31Type) GetFlexspiremapaddrend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr31FieldFlexspiremapaddrendMask) >> RegisterGpr31FieldFlexspiremapaddrendShift)
}

// SetFlexspiremapaddrend End address of flexspi1 and flexspi2
func (r *RegisterGpr31Type) SetFlexspiremapaddrend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr31FieldFlexspiremapaddrendMask)|(uint32(value)<<RegisterGpr31FieldFlexspiremapaddrendShift))
}

// RegisterGpr32Type GPR32 General Purpose Register
type RegisterGpr32Type uint32

func (r *RegisterGpr32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr32FieldFlexspiremapaddroffsetShift = 12
	RegisterGpr32FieldFlexspiremapaddroffsetMask  = 0xfffff000
)

// GetFlexspiremapaddroffset Offset address of flexspi1 and flexspi2
func (r *RegisterGpr32Type) GetFlexspiremapaddroffset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpr32FieldFlexspiremapaddroffsetMask) >> RegisterGpr32FieldFlexspiremapaddroffsetShift)
}

// SetFlexspiremapaddroffset Offset address of flexspi1 and flexspi2
func (r *RegisterGpr32Type) SetFlexspiremapaddroffset(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr32FieldFlexspiremapaddroffsetMask)|(uint32(value)<<RegisterGpr32FieldFlexspiremapaddroffsetShift))
}

// RegisterGpr33Type GPR33 General Purpose Register
type RegisterGpr33Type uint32

func (r *RegisterGpr33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGpr33FieldOcram2_tz_enEnumType bool

const (
	// RegisterGpr33FieldOcram2tzenEnumOcram2_tz_en_0 The TrustZone feature is disabled. Entire OCRAM2 space is available for all access types (secure/non-secure/user/supervisor).
	RegisterGpr33FieldOcram2tzenEnumOcram2_tz_en_0 RegisterGpr33FieldOcram2_tz_enEnumType = false

	// RegisterGpr33FieldOcram2tzenEnumOcram2_tz_en_1 The TrustZone feature is enabled. Access to address in the range specified by [ENDADDR:STARTADDR] follows the execution mode access policy described in CSU chapter.
	RegisterGpr33FieldOcram2tzenEnumOcram2_tz_en_1 RegisterGpr33FieldOcram2_tz_enEnumType = true

	RegisterGpr33FieldOcram2tzenShift = 0
	RegisterGpr33FieldOcram2tzenMask  = 0x1
)

// GetOcram2tzen OCRAM2 TrustZone (TZ) enable.
func (r *RegisterGpr33Type) GetOcram2tzen() RegisterGpr33FieldOcram2_tz_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr33FieldOcram2tzenMask) != 0
}

// SetOcram2tzen OCRAM2 TrustZone (TZ) enable.
func (r *RegisterGpr33Type) SetOcram2tzen(value RegisterGpr33FieldOcram2_tz_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr33FieldOcram2tzenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr33FieldOcram2tzenMask)
	}
}

const (
	RegisterGpr33FieldOcram2tzaddrShift = 1
	RegisterGpr33FieldOcram2tzaddrMask  = 0xfe
)

// GetOcram2tzaddr OCRAM2 TrustZone (TZ) start address
func (r *RegisterGpr33Type) GetOcram2tzaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr33FieldOcram2tzaddrMask) >> RegisterGpr33FieldOcram2tzaddrShift)
}

// SetOcram2tzaddr OCRAM2 TrustZone (TZ) start address
func (r *RegisterGpr33Type) SetOcram2tzaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr33FieldOcram2tzaddrMask)|(uint32(value)<<RegisterGpr33FieldOcram2tzaddrShift))
}

type RegisterGpr33FieldLock_ocram2_tz_enEnumType bool

const (
	// RegisterGpr33FieldLockocram2tzenEnumLock_ocram2_tz_en_0 Field is not locked
	RegisterGpr33FieldLockocram2tzenEnumLock_ocram2_tz_en_0 RegisterGpr33FieldLock_ocram2_tz_enEnumType = false

	// RegisterGpr33FieldLockocram2tzenEnumLock_ocram2_tz_en_1 Field is locked (read access only)
	RegisterGpr33FieldLockocram2tzenEnumLock_ocram2_tz_en_1 RegisterGpr33FieldLock_ocram2_tz_enEnumType = true

	RegisterGpr33FieldLockocram2tzenShift = 16
	RegisterGpr33FieldLockocram2tzenMask  = 0x10000
)

// GetLockocram2tzen Lock OCRAM2_TZ_EN field for changes
func (r *RegisterGpr33Type) GetLockocram2tzen() RegisterGpr33FieldLock_ocram2_tz_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr33FieldLockocram2tzenMask) != 0
}

// SetLockocram2tzen Lock OCRAM2_TZ_EN field for changes
func (r *RegisterGpr33Type) SetLockocram2tzen(value RegisterGpr33FieldLock_ocram2_tz_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr33FieldLockocram2tzenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr33FieldLockocram2tzenMask)
	}
}

type RegisterGpr33FieldLock_ocram2_tz_addrEnumType uint8

const (
	// RegisterGpr33FieldLockocram2tzaddrEnumLock_ocram2_tz_addr_0 Field is not locked
	RegisterGpr33FieldLockocram2tzaddrEnumLock_ocram2_tz_addr_0 RegisterGpr33FieldLock_ocram2_tz_addrEnumType = 0x0

	// RegisterGpr33FieldLockocram2tzaddrEnumLock_ocram2_tz_addr_1 Field is locked (read access only)
	RegisterGpr33FieldLockocram2tzaddrEnumLock_ocram2_tz_addr_1 RegisterGpr33FieldLock_ocram2_tz_addrEnumType = 0x1

	RegisterGpr33FieldLockocram2tzaddrShift = 17
	RegisterGpr33FieldLockocram2tzaddrMask  = 0xfe0000
)

// GetLockocram2tzaddr Lock OCRAM2_TZ_ADDR field for changes
func (r *RegisterGpr33Type) GetLockocram2tzaddr() RegisterGpr33FieldLock_ocram2_tz_addrEnumType {
	return RegisterGpr33FieldLock_ocram2_tz_addrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpr33FieldLockocram2tzaddrMask) >> RegisterGpr33FieldLockocram2tzaddrShift)
}

// SetLockocram2tzaddr Lock OCRAM2_TZ_ADDR field for changes
func (r *RegisterGpr33Type) SetLockocram2tzaddr(value RegisterGpr33FieldLock_ocram2_tz_addrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr33FieldLockocram2tzaddrMask)|(uint32(value)<<RegisterGpr33FieldLockocram2tzaddrShift))
}

// RegisterGpr34Type GPR34 General Purpose Register
type RegisterGpr34Type uint32

func (r *RegisterGpr34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr34FieldSiptestmuxbootpinselShift = 0
	RegisterGpr34FieldSiptestmuxbootpinselMask  = 0xff
)

// GetSiptestmuxbootpinsel Boot Pin select in SIP_TEST_MUX
func (r *RegisterGpr34Type) GetSiptestmuxbootpinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr34FieldSiptestmuxbootpinselMask) >> RegisterGpr34FieldSiptestmuxbootpinselShift)
}

// SetSiptestmuxbootpinsel Boot Pin select in SIP_TEST_MUX
func (r *RegisterGpr34Type) SetSiptestmuxbootpinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr34FieldSiptestmuxbootpinselMask)|(uint32(value)<<RegisterGpr34FieldSiptestmuxbootpinselShift))
}

type RegisterGpr34FieldSip_test_mux_qspi_sip_enEnumType bool

const (
	// RegisterGpr34FieldSiptestmuxqspisipenEnumSip_test_mux_qspi_sip_en_0 SIP_TEST_MUX is disabled
	RegisterGpr34FieldSiptestmuxqspisipenEnumSip_test_mux_qspi_sip_en_0 RegisterGpr34FieldSip_test_mux_qspi_sip_enEnumType = false

	// RegisterGpr34FieldSiptestmuxqspisipenEnumSip_test_mux_qspi_sip_en_1 SIP_TEST_MUX is enabled
	RegisterGpr34FieldSiptestmuxqspisipenEnumSip_test_mux_qspi_sip_en_1 RegisterGpr34FieldSip_test_mux_qspi_sip_enEnumType = true

	RegisterGpr34FieldSiptestmuxqspisipenShift = 8
	RegisterGpr34FieldSiptestmuxqspisipenMask  = 0x100
)

// GetSiptestmuxqspisipen Enable SIP_TEST_MUX
func (r *RegisterGpr34Type) GetSiptestmuxqspisipen() RegisterGpr34FieldSip_test_mux_qspi_sip_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr34FieldSiptestmuxqspisipenMask) != 0
}

// SetSiptestmuxqspisipen Enable SIP_TEST_MUX
func (r *RegisterGpr34Type) SetSiptestmuxqspisipen(value RegisterGpr34FieldSip_test_mux_qspi_sip_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr34FieldSiptestmuxqspisipenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr34FieldSiptestmuxqspisipenMask)
	}
}
