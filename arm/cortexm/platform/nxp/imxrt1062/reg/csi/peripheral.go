//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package csi

import (
	"unsafe"
	"volatile"
)

var (
	Csi = (*_csi)(unsafe.Pointer(uintptr(0x402bc000)))
)

type _csi struct {
	Csicr1           RegisterCsicr1Type
	Csicr2           RegisterCsicr2Type
	Csicr3           RegisterCsicr3Type
	Csistatfifo      RegisterCsistatfifoType
	Csirfifo         RegisterCsirfifoType
	Csirxcnt         RegisterCsirxcntType
	Csisr            RegisterCsisrType
	_                [4]byte
	Csidmasastatfifo RegisterCsidmasastatfifoType
	Csidmatsstatfifo RegisterCsidmatsstatfifoType
	Csidmasafb1      RegisterCsidmasafb1Type
	Csidmasafb2      RegisterCsidmasafb2Type
	Csifbufpara      RegisterCsifbufparaType
	Csiimagpara      RegisterCsiimagparaType
	_                [16]byte
	Csicr18          RegisterCsicr18Type
	Csicr19          RegisterCsicr19Type
}

// RegisterCsicr1Type CSI Control Register 1
type RegisterCsicr1Type uint32

func (r *RegisterCsicr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsicr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsicr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsicr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsicr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsicr1FieldPixel_bitEnumType bool

const (
	// RegisterCsicr1FieldPixelbitEnumPixel_bit_0 8-bit data for each pixel
	RegisterCsicr1FieldPixelbitEnumPixel_bit_0 RegisterCsicr1FieldPixel_bitEnumType = false

	// RegisterCsicr1FieldPixelbitEnumPixel_bit_1 10-bit data for each pixel
	RegisterCsicr1FieldPixelbitEnumPixel_bit_1 RegisterCsicr1FieldPixel_bitEnumType = true

	RegisterCsicr1FieldPixelbitShift = 0
	RegisterCsicr1FieldPixelbitMask  = 0x1
)

// GetPixelbit Pixel Bit
func (r *RegisterCsicr1Type) GetPixelbit() RegisterCsicr1FieldPixel_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldPixelbitMask) != 0
}

// SetPixelbit Pixel Bit
func (r *RegisterCsicr1Type) SetPixelbit(value RegisterCsicr1FieldPixel_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldPixelbitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldPixelbitMask)
	}
}

type RegisterCsicr1FieldRedgeEnumType bool

const (
	// RegisterCsicr1FieldRedgeEnumRedge_0 Pixel data is latched at the falling edge of CSI_PIXCLK
	RegisterCsicr1FieldRedgeEnumRedge_0 RegisterCsicr1FieldRedgeEnumType = false

	// RegisterCsicr1FieldRedgeEnumRedge_1 Pixel data is latched at the rising edge of CSI_PIXCLK
	RegisterCsicr1FieldRedgeEnumRedge_1 RegisterCsicr1FieldRedgeEnumType = true

	RegisterCsicr1FieldRedgeShift = 1
	RegisterCsicr1FieldRedgeMask  = 0x2
)

// GetRedge Valid Pixel Clock Edge Select
func (r *RegisterCsicr1Type) GetRedge() RegisterCsicr1FieldRedgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldRedgeMask) != 0
}

// SetRedge Valid Pixel Clock Edge Select
func (r *RegisterCsicr1Type) SetRedge(value RegisterCsicr1FieldRedgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldRedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldRedgeMask)
	}
}

type RegisterCsicr1FieldInv_pclkEnumType bool

const (
	// RegisterCsicr1FieldInvpclkEnumInv_pclk_0 CSI_PIXCLK is directly applied to internal circuitry
	RegisterCsicr1FieldInvpclkEnumInv_pclk_0 RegisterCsicr1FieldInv_pclkEnumType = false

	// RegisterCsicr1FieldInvpclkEnumInv_pclk_1 CSI_PIXCLK is inverted before applied to internal circuitry
	RegisterCsicr1FieldInvpclkEnumInv_pclk_1 RegisterCsicr1FieldInv_pclkEnumType = true

	RegisterCsicr1FieldInvpclkShift = 2
	RegisterCsicr1FieldInvpclkMask  = 0x4
)

// GetInvpclk Invert Pixel Clock Input
func (r *RegisterCsicr1Type) GetInvpclk() RegisterCsicr1FieldInv_pclkEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldInvpclkMask) != 0
}

// SetInvpclk Invert Pixel Clock Input
func (r *RegisterCsicr1Type) SetInvpclk(value RegisterCsicr1FieldInv_pclkEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldInvpclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldInvpclkMask)
	}
}

type RegisterCsicr1FieldInv_dataEnumType bool

const (
	// RegisterCsicr1FieldInvdataEnumInv_data_0 CSI_D[7:0] data lines are directly applied to internal circuitry
	RegisterCsicr1FieldInvdataEnumInv_data_0 RegisterCsicr1FieldInv_dataEnumType = false

	// RegisterCsicr1FieldInvdataEnumInv_data_1 CSI_D[7:0] data lines are inverted before applied to internal circuitry
	RegisterCsicr1FieldInvdataEnumInv_data_1 RegisterCsicr1FieldInv_dataEnumType = true

	RegisterCsicr1FieldInvdataShift = 3
	RegisterCsicr1FieldInvdataMask  = 0x8
)

// GetInvdata Invert Data Input. This bit enables or disables internal inverters on the data lines.
func (r *RegisterCsicr1Type) GetInvdata() RegisterCsicr1FieldInv_dataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldInvdataMask) != 0
}

// SetInvdata Invert Data Input. This bit enables or disables internal inverters on the data lines.
func (r *RegisterCsicr1Type) SetInvdata(value RegisterCsicr1FieldInv_dataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldInvdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldInvdataMask)
	}
}

type RegisterCsicr1FieldGclk_modeEnumType bool

const (
	// RegisterCsicr1FieldGclkmodeEnumGclk_mode_0 Non-gated clock mode. All incoming pixel clocks are valid. HSYNC is ignored.
	RegisterCsicr1FieldGclkmodeEnumGclk_mode_0 RegisterCsicr1FieldGclk_modeEnumType = false

	// RegisterCsicr1FieldGclkmodeEnumGclk_mode_1 Gated clock mode. Pixel clock signal is valid only when HSYNC is active.
	RegisterCsicr1FieldGclkmodeEnumGclk_mode_1 RegisterCsicr1FieldGclk_modeEnumType = true

	RegisterCsicr1FieldGclkmodeShift = 4
	RegisterCsicr1FieldGclkmodeMask  = 0x10
)

// GetGclkmode Gated Clock Mode Enable
func (r *RegisterCsicr1Type) GetGclkmode() RegisterCsicr1FieldGclk_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldGclkmodeMask) != 0
}

// SetGclkmode Gated Clock Mode Enable
func (r *RegisterCsicr1Type) SetGclkmode(value RegisterCsicr1FieldGclk_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldGclkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldGclkmodeMask)
	}
}

const (
	RegisterCsicr1FieldClrrxfifoShift = 5
	RegisterCsicr1FieldClrrxfifoMask  = 0x20
)

// GetClrrxfifo Asynchronous RXFIFO Clear
func (r *RegisterCsicr1Type) GetClrrxfifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldClrrxfifoMask) != 0
}

// SetClrrxfifo Asynchronous RXFIFO Clear
func (r *RegisterCsicr1Type) SetClrrxfifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldClrrxfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldClrrxfifoMask)
	}
}

const (
	RegisterCsicr1FieldClrstatfifoShift = 6
	RegisterCsicr1FieldClrstatfifoMask  = 0x40
)

// GetClrstatfifo Asynchronous STATFIFO Clear
func (r *RegisterCsicr1Type) GetClrstatfifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldClrstatfifoMask) != 0
}

// SetClrstatfifo Asynchronous STATFIFO Clear
func (r *RegisterCsicr1Type) SetClrstatfifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldClrstatfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldClrstatfifoMask)
	}
}

type RegisterCsicr1FieldPack_dirEnumType bool

const (
	// RegisterCsicr1FieldPackdirEnumPack_dir_0 Pack from LSB first. For image data, 0x11, 0x22, 0x33, 0x44, it will appear as 0x44332211 in RX FIFO. For stat data, 0xAAAA, 0xBBBB, it will appear as 0xBBBBAAAA in STAT FIFO.
	RegisterCsicr1FieldPackdirEnumPack_dir_0 RegisterCsicr1FieldPack_dirEnumType = false

	// RegisterCsicr1FieldPackdirEnumPack_dir_1 Pack from MSB first. For image data, 0x11, 0x22, 0x33, 0x44, it will appear as 0x11223344 in RX FIFO. For stat data, 0xAAAA, 0xBBBB, it will appear as 0xAAAABBBB in STAT FIFO.
	RegisterCsicr1FieldPackdirEnumPack_dir_1 RegisterCsicr1FieldPack_dirEnumType = true

	RegisterCsicr1FieldPackdirShift = 7
	RegisterCsicr1FieldPackdirMask  = 0x80
)

// GetPackdir Data Packing Direction
func (r *RegisterCsicr1Type) GetPackdir() RegisterCsicr1FieldPack_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldPackdirMask) != 0
}

// SetPackdir Data Packing Direction
func (r *RegisterCsicr1Type) SetPackdir(value RegisterCsicr1FieldPack_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldPackdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldPackdirMask)
	}
}

type RegisterCsicr1FieldFccEnumType bool

const (
	// RegisterCsicr1FieldFccEnumFcc_0 Asynchronous FIFO clear is selected.
	RegisterCsicr1FieldFccEnumFcc_0 RegisterCsicr1FieldFccEnumType = false

	// RegisterCsicr1FieldFccEnumFcc_1 Synchronous FIFO clear is selected.
	RegisterCsicr1FieldFccEnumFcc_1 RegisterCsicr1FieldFccEnumType = true

	RegisterCsicr1FieldFccShift = 8
	RegisterCsicr1FieldFccMask  = 0x100
)

// GetFcc FIFO Clear Control
func (r *RegisterCsicr1Type) GetFcc() RegisterCsicr1FieldFccEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldFccMask) != 0
}

// SetFcc FIFO Clear Control
func (r *RegisterCsicr1Type) SetFcc(value RegisterCsicr1FieldFccEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldFccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldFccMask)
	}
}

type RegisterCsicr1FieldCcir_enEnumType bool

const (
	// RegisterCsicr1FieldCcirenEnumCcir_en_0 Traditional interface is selected. Timing interface logic is used to latch data.
	RegisterCsicr1FieldCcirenEnumCcir_en_0 RegisterCsicr1FieldCcir_enEnumType = false

	// RegisterCsicr1FieldCcirenEnumCcir_en_1 CCIR656 interface is selected.
	RegisterCsicr1FieldCcirenEnumCcir_en_1 RegisterCsicr1FieldCcir_enEnumType = true

	RegisterCsicr1FieldCcirenShift = 10
	RegisterCsicr1FieldCcirenMask  = 0x400
)

// GetCciren CCIR656 Interface Enable
func (r *RegisterCsicr1Type) GetCciren() RegisterCsicr1FieldCcir_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldCcirenMask) != 0
}

// SetCciren CCIR656 Interface Enable
func (r *RegisterCsicr1Type) SetCciren(value RegisterCsicr1FieldCcir_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldCcirenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldCcirenMask)
	}
}

type RegisterCsicr1FieldHsync_polEnumType bool

const (
	// RegisterCsicr1FieldHsyncpolEnumHsync_pol_0 HSYNC is active low
	RegisterCsicr1FieldHsyncpolEnumHsync_pol_0 RegisterCsicr1FieldHsync_polEnumType = false

	// RegisterCsicr1FieldHsyncpolEnumHsync_pol_1 HSYNC is active high
	RegisterCsicr1FieldHsyncpolEnumHsync_pol_1 RegisterCsicr1FieldHsync_polEnumType = true

	RegisterCsicr1FieldHsyncpolShift = 11
	RegisterCsicr1FieldHsyncpolMask  = 0x800
)

// GetHsyncpol HSYNC Polarity Select
func (r *RegisterCsicr1Type) GetHsyncpol() RegisterCsicr1FieldHsync_polEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldHsyncpolMask) != 0
}

// SetHsyncpol HSYNC Polarity Select
func (r *RegisterCsicr1Type) SetHsyncpol(value RegisterCsicr1FieldHsync_polEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldHsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldHsyncpolMask)
	}
}

type RegisterCsicr1FieldSof_intenEnumType bool

const (
	// RegisterCsicr1FieldSofintenEnumSof_inten_0 SOF interrupt disable
	RegisterCsicr1FieldSofintenEnumSof_inten_0 RegisterCsicr1FieldSof_intenEnumType = false

	// RegisterCsicr1FieldSofintenEnumSof_inten_1 SOF interrupt enable
	RegisterCsicr1FieldSofintenEnumSof_inten_1 RegisterCsicr1FieldSof_intenEnumType = true

	RegisterCsicr1FieldSofintenShift = 16
	RegisterCsicr1FieldSofintenMask  = 0x10000
)

// GetSofinten Start Of Frame (SOF) Interrupt Enable. This bit enables the SOF interrupt.
func (r *RegisterCsicr1Type) GetSofinten() RegisterCsicr1FieldSof_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldSofintenMask) != 0
}

// SetSofinten Start Of Frame (SOF) Interrupt Enable. This bit enables the SOF interrupt.
func (r *RegisterCsicr1Type) SetSofinten(value RegisterCsicr1FieldSof_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldSofintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldSofintenMask)
	}
}

type RegisterCsicr1FieldSof_polEnumType bool

const (
	// RegisterCsicr1FieldSofpolEnumSof_pol_0 SOF interrupt is generated on SOF falling edge
	RegisterCsicr1FieldSofpolEnumSof_pol_0 RegisterCsicr1FieldSof_polEnumType = false

	// RegisterCsicr1FieldSofpolEnumSof_pol_1 SOF interrupt is generated on SOF rising edge
	RegisterCsicr1FieldSofpolEnumSof_pol_1 RegisterCsicr1FieldSof_polEnumType = true

	RegisterCsicr1FieldSofpolShift = 17
	RegisterCsicr1FieldSofpolMask  = 0x20000
)

// GetSofpol SOF Interrupt Polarity. This bit controls the condition that generates an SOF interrupt.
func (r *RegisterCsicr1Type) GetSofpol() RegisterCsicr1FieldSof_polEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldSofpolMask) != 0
}

// SetSofpol SOF Interrupt Polarity. This bit controls the condition that generates an SOF interrupt.
func (r *RegisterCsicr1Type) SetSofpol(value RegisterCsicr1FieldSof_polEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldSofpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldSofpolMask)
	}
}

type RegisterCsicr1FieldRxff_intenEnumType bool

const (
	// RegisterCsicr1FieldRxffintenEnumRxff_inten_0 RxFIFO full interrupt disable
	RegisterCsicr1FieldRxffintenEnumRxff_inten_0 RegisterCsicr1FieldRxff_intenEnumType = false

	// RegisterCsicr1FieldRxffintenEnumRxff_inten_1 RxFIFO full interrupt enable
	RegisterCsicr1FieldRxffintenEnumRxff_inten_1 RegisterCsicr1FieldRxff_intenEnumType = true

	RegisterCsicr1FieldRxffintenShift = 18
	RegisterCsicr1FieldRxffintenMask  = 0x40000
)

// GetRxffinten RxFIFO Full Interrupt Enable. This bit enables the RxFIFO full interrupt.
func (r *RegisterCsicr1Type) GetRxffinten() RegisterCsicr1FieldRxff_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldRxffintenMask) != 0
}

// SetRxffinten RxFIFO Full Interrupt Enable. This bit enables the RxFIFO full interrupt.
func (r *RegisterCsicr1Type) SetRxffinten(value RegisterCsicr1FieldRxff_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldRxffintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldRxffintenMask)
	}
}

type RegisterCsicr1FieldFb1_dma_done_intenEnumType bool

const (
	// RegisterCsicr1FieldFb1dmadoneintenEnumFb1_dma_done_inten_0 Frame Buffer1 DMA Transfer Done interrupt disable
	RegisterCsicr1FieldFb1dmadoneintenEnumFb1_dma_done_inten_0 RegisterCsicr1FieldFb1_dma_done_intenEnumType = false

	// RegisterCsicr1FieldFb1dmadoneintenEnumFb1_dma_done_inten_1 Frame Buffer1 DMA Transfer Done interrupt enable
	RegisterCsicr1FieldFb1dmadoneintenEnumFb1_dma_done_inten_1 RegisterCsicr1FieldFb1_dma_done_intenEnumType = true

	RegisterCsicr1FieldFb1dmadoneintenShift = 19
	RegisterCsicr1FieldFb1dmadoneintenMask  = 0x80000
)

// GetFb1dmadoneinten Frame Buffer1 DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) GetFb1dmadoneinten() RegisterCsicr1FieldFb1_dma_done_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldFb1dmadoneintenMask) != 0
}

// SetFb1dmadoneinten Frame Buffer1 DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) SetFb1dmadoneinten(value RegisterCsicr1FieldFb1_dma_done_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldFb1dmadoneintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldFb1dmadoneintenMask)
	}
}

type RegisterCsicr1FieldFb2_dma_done_intenEnumType bool

const (
	// RegisterCsicr1FieldFb2dmadoneintenEnumFb2_dma_done_inten_0 Frame Buffer2 DMA Transfer Done interrupt disable
	RegisterCsicr1FieldFb2dmadoneintenEnumFb2_dma_done_inten_0 RegisterCsicr1FieldFb2_dma_done_intenEnumType = false

	// RegisterCsicr1FieldFb2dmadoneintenEnumFb2_dma_done_inten_1 Frame Buffer2 DMA Transfer Done interrupt enable
	RegisterCsicr1FieldFb2dmadoneintenEnumFb2_dma_done_inten_1 RegisterCsicr1FieldFb2_dma_done_intenEnumType = true

	RegisterCsicr1FieldFb2dmadoneintenShift = 20
	RegisterCsicr1FieldFb2dmadoneintenMask  = 0x100000
)

// GetFb2dmadoneinten Frame Buffer2 DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) GetFb2dmadoneinten() RegisterCsicr1FieldFb2_dma_done_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldFb2dmadoneintenMask) != 0
}

// SetFb2dmadoneinten Frame Buffer2 DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) SetFb2dmadoneinten(value RegisterCsicr1FieldFb2_dma_done_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldFb2dmadoneintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldFb2dmadoneintenMask)
	}
}

type RegisterCsicr1FieldStatff_intenEnumType bool

const (
	// RegisterCsicr1FieldStatffintenEnumStatff_inten_0 STATFIFO full interrupt disable
	RegisterCsicr1FieldStatffintenEnumStatff_inten_0 RegisterCsicr1FieldStatff_intenEnumType = false

	// RegisterCsicr1FieldStatffintenEnumStatff_inten_1 STATFIFO full interrupt enable
	RegisterCsicr1FieldStatffintenEnumStatff_inten_1 RegisterCsicr1FieldStatff_intenEnumType = true

	RegisterCsicr1FieldStatffintenShift = 21
	RegisterCsicr1FieldStatffintenMask  = 0x200000
)

// GetStatffinten STATFIFO Full Interrupt Enable. This bit enables the STAT FIFO interrupt.
func (r *RegisterCsicr1Type) GetStatffinten() RegisterCsicr1FieldStatff_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldStatffintenMask) != 0
}

// SetStatffinten STATFIFO Full Interrupt Enable. This bit enables the STAT FIFO interrupt.
func (r *RegisterCsicr1Type) SetStatffinten(value RegisterCsicr1FieldStatff_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldStatffintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldStatffintenMask)
	}
}

type RegisterCsicr1FieldSff_dma_done_intenEnumType bool

const (
	// RegisterCsicr1FieldSffdmadoneintenEnumSff_dma_done_inten_0 STATFIFO DMA Transfer Done interrupt disable
	RegisterCsicr1FieldSffdmadoneintenEnumSff_dma_done_inten_0 RegisterCsicr1FieldSff_dma_done_intenEnumType = false

	// RegisterCsicr1FieldSffdmadoneintenEnumSff_dma_done_inten_1 STATFIFO DMA Transfer Done interrupt enable
	RegisterCsicr1FieldSffdmadoneintenEnumSff_dma_done_inten_1 RegisterCsicr1FieldSff_dma_done_intenEnumType = true

	RegisterCsicr1FieldSffdmadoneintenShift = 22
	RegisterCsicr1FieldSffdmadoneintenMask  = 0x400000
)

// GetSffdmadoneinten STATFIFO DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) GetSffdmadoneinten() RegisterCsicr1FieldSff_dma_done_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldSffdmadoneintenMask) != 0
}

// SetSffdmadoneinten STATFIFO DMA Transfer Done Interrupt Enable
func (r *RegisterCsicr1Type) SetSffdmadoneinten(value RegisterCsicr1FieldSff_dma_done_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldSffdmadoneintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldSffdmadoneintenMask)
	}
}

type RegisterCsicr1FieldRf_or_intenEnumType bool

const (
	// RegisterCsicr1FieldRforintenEnumRf_or_inten_0 RxFIFO overrun interrupt is disabled
	RegisterCsicr1FieldRforintenEnumRf_or_inten_0 RegisterCsicr1FieldRf_or_intenEnumType = false

	// RegisterCsicr1FieldRforintenEnumRf_or_inten_1 RxFIFO overrun interrupt is enabled
	RegisterCsicr1FieldRforintenEnumRf_or_inten_1 RegisterCsicr1FieldRf_or_intenEnumType = true

	RegisterCsicr1FieldRforintenShift = 24
	RegisterCsicr1FieldRforintenMask  = 0x1000000
)

// GetRforinten RxFIFO Overrun Interrupt Enable. This bit enables the RX FIFO overrun interrupt.
func (r *RegisterCsicr1Type) GetRforinten() RegisterCsicr1FieldRf_or_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldRforintenMask) != 0
}

// SetRforinten RxFIFO Overrun Interrupt Enable. This bit enables the RX FIFO overrun interrupt.
func (r *RegisterCsicr1Type) SetRforinten(value RegisterCsicr1FieldRf_or_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldRforintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldRforintenMask)
	}
}

type RegisterCsicr1FieldSf_or_intenEnumType bool

const (
	// RegisterCsicr1FieldSforintenEnumSf_or_inten_0 STATFIFO overrun interrupt is disabled
	RegisterCsicr1FieldSforintenEnumSf_or_inten_0 RegisterCsicr1FieldSf_or_intenEnumType = false

	// RegisterCsicr1FieldSforintenEnumSf_or_inten_1 STATFIFO overrun interrupt is enabled
	RegisterCsicr1FieldSforintenEnumSf_or_inten_1 RegisterCsicr1FieldSf_or_intenEnumType = true

	RegisterCsicr1FieldSforintenShift = 25
	RegisterCsicr1FieldSforintenMask  = 0x2000000
)

// GetSforinten STAT FIFO Overrun Interrupt Enable. This bit enables the STATFIFO overrun interrupt.
func (r *RegisterCsicr1Type) GetSforinten() RegisterCsicr1FieldSf_or_intenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldSforintenMask) != 0
}

// SetSforinten STAT FIFO Overrun Interrupt Enable. This bit enables the STATFIFO overrun interrupt.
func (r *RegisterCsicr1Type) SetSforinten(value RegisterCsicr1FieldSf_or_intenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldSforintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldSforintenMask)
	}
}

type RegisterCsicr1FieldCof_int_enEnumType bool

const (
	// RegisterCsicr1FieldCofintenEnumCof_int_en_0 COF interrupt is disabled
	RegisterCsicr1FieldCofintenEnumCof_int_en_0 RegisterCsicr1FieldCof_int_enEnumType = false

	// RegisterCsicr1FieldCofintenEnumCof_int_en_1 COF interrupt is enabled
	RegisterCsicr1FieldCofintenEnumCof_int_en_1 RegisterCsicr1FieldCof_int_enEnumType = true

	RegisterCsicr1FieldCofintenShift = 26
	RegisterCsicr1FieldCofintenMask  = 0x4000000
)

// GetCofinten Change Of Image Field (COF) Interrupt Enable
func (r *RegisterCsicr1Type) GetCofinten() RegisterCsicr1FieldCof_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldCofintenMask) != 0
}

// SetCofinten Change Of Image Field (COF) Interrupt Enable
func (r *RegisterCsicr1Type) SetCofinten(value RegisterCsicr1FieldCof_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldCofintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldCofintenMask)
	}
}

type RegisterCsicr1FieldCcir_modeEnumType bool

const (
	// RegisterCsicr1FieldCcirmodeEnumCcir_mode_0 Progressive mode is selected
	RegisterCsicr1FieldCcirmodeEnumCcir_mode_0 RegisterCsicr1FieldCcir_modeEnumType = false

	// RegisterCsicr1FieldCcirmodeEnumCcir_mode_1 Interlace mode is selected
	RegisterCsicr1FieldCcirmodeEnumCcir_mode_1 RegisterCsicr1FieldCcir_modeEnumType = true

	RegisterCsicr1FieldCcirmodeShift = 27
	RegisterCsicr1FieldCcirmodeMask  = 0x8000000
)

// GetCcirmode CCIR Mode Select
func (r *RegisterCsicr1Type) GetCcirmode() RegisterCsicr1FieldCcir_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldCcirmodeMask) != 0
}

// SetCcirmode CCIR Mode Select
func (r *RegisterCsicr1Type) SetCcirmode(value RegisterCsicr1FieldCcir_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldCcirmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldCcirmodeMask)
	}
}

type RegisterCsicr1FieldPrp_if_enEnumType bool

const (
	// RegisterCsicr1FieldPrpifenEnumPrp_if_en_0 CSI to PrP bus is disabled
	RegisterCsicr1FieldPrpifenEnumPrp_if_en_0 RegisterCsicr1FieldPrp_if_enEnumType = false

	// RegisterCsicr1FieldPrpifenEnumPrp_if_en_1 CSI to PrP bus is enabled
	RegisterCsicr1FieldPrpifenEnumPrp_if_en_1 RegisterCsicr1FieldPrp_if_enEnumType = true

	RegisterCsicr1FieldPrpifenShift = 28
	RegisterCsicr1FieldPrpifenMask  = 0x10000000
)

// GetPrpifen CSI-PrP Interface Enable
func (r *RegisterCsicr1Type) GetPrpifen() RegisterCsicr1FieldPrp_if_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldPrpifenMask) != 0
}

// SetPrpifen CSI-PrP Interface Enable
func (r *RegisterCsicr1Type) SetPrpifen(value RegisterCsicr1FieldPrp_if_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldPrpifenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldPrpifenMask)
	}
}

type RegisterCsicr1FieldEof_int_enEnumType bool

const (
	// RegisterCsicr1FieldEofintenEnumEof_int_en_0 EOF interrupt is disabled.
	RegisterCsicr1FieldEofintenEnumEof_int_en_0 RegisterCsicr1FieldEof_int_enEnumType = false

	// RegisterCsicr1FieldEofintenEnumEof_int_en_1 EOF interrupt is generated when RX count value is reached.
	RegisterCsicr1FieldEofintenEnumEof_int_en_1 RegisterCsicr1FieldEof_int_enEnumType = true

	RegisterCsicr1FieldEofintenShift = 29
	RegisterCsicr1FieldEofintenMask  = 0x20000000
)

// GetEofinten End-of-Frame Interrupt Enable. This bit enables and disables the EOF interrupt.
func (r *RegisterCsicr1Type) GetEofinten() RegisterCsicr1FieldEof_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldEofintenMask) != 0
}

// SetEofinten End-of-Frame Interrupt Enable. This bit enables and disables the EOF interrupt.
func (r *RegisterCsicr1Type) SetEofinten(value RegisterCsicr1FieldEof_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldEofintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldEofintenMask)
	}
}

type RegisterCsicr1FieldExt_vsyncEnumType bool

const (
	// RegisterCsicr1FieldExtvsyncEnumExt_vsync_0 Internal VSYNC mode
	RegisterCsicr1FieldExtvsyncEnumExt_vsync_0 RegisterCsicr1FieldExt_vsyncEnumType = false

	// RegisterCsicr1FieldExtvsyncEnumExt_vsync_1 External VSYNC mode
	RegisterCsicr1FieldExtvsyncEnumExt_vsync_1 RegisterCsicr1FieldExt_vsyncEnumType = true

	RegisterCsicr1FieldExtvsyncShift = 30
	RegisterCsicr1FieldExtvsyncMask  = 0x40000000
)

// GetExtvsync External VSYNC Enable
func (r *RegisterCsicr1Type) GetExtvsync() RegisterCsicr1FieldExt_vsyncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldExtvsyncMask) != 0
}

// SetExtvsync External VSYNC Enable
func (r *RegisterCsicr1Type) SetExtvsync(value RegisterCsicr1FieldExt_vsyncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldExtvsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldExtvsyncMask)
	}
}

type RegisterCsicr1FieldSwap16_enEnumType bool

const (
	// RegisterCsicr1FieldSwap16enEnumSwap16_en_0 Disable swapping
	RegisterCsicr1FieldSwap16enEnumSwap16_en_0 RegisterCsicr1FieldSwap16_enEnumType = false

	// RegisterCsicr1FieldSwap16enEnumSwap16_en_1 Enable swapping
	RegisterCsicr1FieldSwap16enEnumSwap16_en_1 RegisterCsicr1FieldSwap16_enEnumType = true

	RegisterCsicr1FieldSwap16enShift = 31
	RegisterCsicr1FieldSwap16enMask  = 0x80000000
)

// GetSwap16en SWAP 16-Bit Enable
func (r *RegisterCsicr1Type) GetSwap16en() RegisterCsicr1FieldSwap16_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr1FieldSwap16enMask) != 0
}

// SetSwap16en SWAP 16-Bit Enable
func (r *RegisterCsicr1Type) SetSwap16en(value RegisterCsicr1FieldSwap16_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr1FieldSwap16enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr1FieldSwap16enMask)
	}
}

// RegisterCsicr2Type CSI Control Register 2
type RegisterCsicr2Type uint32

func (r *RegisterCsicr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsicr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsicr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsicr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsicr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsicr2FieldHscShift = 0
	RegisterCsicr2FieldHscMask  = 0xff
)

// GetHsc Horizontal Skip Count
func (r *RegisterCsicr2Type) GetHsc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldHscMask) >> RegisterCsicr2FieldHscShift)
}

// SetHsc Horizontal Skip Count
func (r *RegisterCsicr2Type) SetHsc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldHscMask)|(uint32(value)<<RegisterCsicr2FieldHscShift))
}

const (
	RegisterCsicr2FieldVscShift = 8
	RegisterCsicr2FieldVscMask  = 0xff00
)

// GetVsc Vertical Skip Count. Contains the number of rows to skip. SCE must be 1, otherwise VSC is ignored.
func (r *RegisterCsicr2Type) GetVsc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldVscMask) >> RegisterCsicr2FieldVscShift)
}

// SetVsc Vertical Skip Count. Contains the number of rows to skip. SCE must be 1, otherwise VSC is ignored.
func (r *RegisterCsicr2Type) SetVsc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldVscMask)|(uint32(value)<<RegisterCsicr2FieldVscShift))
}

type RegisterCsicr2FieldLvrmEnumType uint8

const (
	// RegisterCsicr2FieldLvrmEnumLvrm_0 512 x 384
	RegisterCsicr2FieldLvrmEnumLvrm_0 RegisterCsicr2FieldLvrmEnumType = 0x0

	// RegisterCsicr2FieldLvrmEnumLvrm_1 448 x 336
	RegisterCsicr2FieldLvrmEnumLvrm_1 RegisterCsicr2FieldLvrmEnumType = 0x1

	// RegisterCsicr2FieldLvrmEnumLvrm_2 384 x 288
	RegisterCsicr2FieldLvrmEnumLvrm_2 RegisterCsicr2FieldLvrmEnumType = 0x2

	// RegisterCsicr2FieldLvrmEnumLvrm_3 384 x 256
	RegisterCsicr2FieldLvrmEnumLvrm_3 RegisterCsicr2FieldLvrmEnumType = 0x3

	// RegisterCsicr2FieldLvrmEnumLvrm_4 320 x 240
	RegisterCsicr2FieldLvrmEnumLvrm_4 RegisterCsicr2FieldLvrmEnumType = 0x4

	// RegisterCsicr2FieldLvrmEnumLvrm_5 288 x 216
	RegisterCsicr2FieldLvrmEnumLvrm_5 RegisterCsicr2FieldLvrmEnumType = 0x5

	// RegisterCsicr2FieldLvrmEnumLvrm_6 400 x 300
	RegisterCsicr2FieldLvrmEnumLvrm_6 RegisterCsicr2FieldLvrmEnumType = 0x6

	RegisterCsicr2FieldLvrmShift = 16
	RegisterCsicr2FieldLvrmMask  = 0x70000
)

// GetLvrm Live View Resolution Mode. Selects the grid size used for live view resolution.
func (r *RegisterCsicr2Type) GetLvrm() RegisterCsicr2FieldLvrmEnumType {
	return RegisterCsicr2FieldLvrmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldLvrmMask) >> RegisterCsicr2FieldLvrmShift)
}

// SetLvrm Live View Resolution Mode. Selects the grid size used for live view resolution.
func (r *RegisterCsicr2Type) SetLvrm(value RegisterCsicr2FieldLvrmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldLvrmMask)|(uint32(value)<<RegisterCsicr2FieldLvrmShift))
}

type RegisterCsicr2FieldBtsEnumType uint8

const (
	// RegisterCsicr2FieldBtsEnumBts_0 GR
	RegisterCsicr2FieldBtsEnumBts_0 RegisterCsicr2FieldBtsEnumType = 0x0

	// RegisterCsicr2FieldBtsEnumBts_1 RG
	RegisterCsicr2FieldBtsEnumBts_1 RegisterCsicr2FieldBtsEnumType = 0x1

	// RegisterCsicr2FieldBtsEnumBts_2 BG
	RegisterCsicr2FieldBtsEnumBts_2 RegisterCsicr2FieldBtsEnumType = 0x2

	// RegisterCsicr2FieldBtsEnumBts_3 GB
	RegisterCsicr2FieldBtsEnumBts_3 RegisterCsicr2FieldBtsEnumType = 0x3

	RegisterCsicr2FieldBtsShift = 19
	RegisterCsicr2FieldBtsMask  = 0x180000
)

// GetBts Bayer Tile Start. Controls the Bayer pattern starting point.
func (r *RegisterCsicr2Type) GetBts() RegisterCsicr2FieldBtsEnumType {
	return RegisterCsicr2FieldBtsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldBtsMask) >> RegisterCsicr2FieldBtsShift)
}

// SetBts Bayer Tile Start. Controls the Bayer pattern starting point.
func (r *RegisterCsicr2Type) SetBts(value RegisterCsicr2FieldBtsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldBtsMask)|(uint32(value)<<RegisterCsicr2FieldBtsShift))
}

type RegisterCsicr2FieldSceEnumType bool

const (
	// RegisterCsicr2FieldSceEnumSce_0 Skip count disable
	RegisterCsicr2FieldSceEnumSce_0 RegisterCsicr2FieldSceEnumType = false

	// RegisterCsicr2FieldSceEnumSce_1 Skip count enable
	RegisterCsicr2FieldSceEnumSce_1 RegisterCsicr2FieldSceEnumType = true

	RegisterCsicr2FieldSceShift = 23
	RegisterCsicr2FieldSceMask  = 0x800000
)

// GetSce Skip Count Enable. Enables or disables the skip count feature.
func (r *RegisterCsicr2Type) GetSce() RegisterCsicr2FieldSceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldSceMask) != 0
}

// SetSce Skip Count Enable. Enables or disables the skip count feature.
func (r *RegisterCsicr2Type) SetSce(value RegisterCsicr2FieldSceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr2FieldSceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldSceMask)
	}
}

type RegisterCsicr2FieldAfsEnumType uint8

const (
	// RegisterCsicr2FieldAfsEnumAfs_0 Abs Diff on consecutive green pixels
	RegisterCsicr2FieldAfsEnumAfs_0 RegisterCsicr2FieldAfsEnumType = 0x0

	// RegisterCsicr2FieldAfsEnumAfs_1 Abs Diff on every third green pixels
	RegisterCsicr2FieldAfsEnumAfs_1 RegisterCsicr2FieldAfsEnumType = 0x1

	RegisterCsicr2FieldAfsShift = 24
	RegisterCsicr2FieldAfsMask  = 0x3000000
)

// GetAfs Auto Focus Spread. Selects which green pixels are used for auto-focus.
func (r *RegisterCsicr2Type) GetAfs() RegisterCsicr2FieldAfsEnumType {
	return RegisterCsicr2FieldAfsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldAfsMask) >> RegisterCsicr2FieldAfsShift)
}

// SetAfs Auto Focus Spread. Selects which green pixels are used for auto-focus.
func (r *RegisterCsicr2Type) SetAfs(value RegisterCsicr2FieldAfsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldAfsMask)|(uint32(value)<<RegisterCsicr2FieldAfsShift))
}

type RegisterCsicr2FieldDrmEnumType bool

const (
	// RegisterCsicr2FieldDrmEnumDrm_0 Stats grid of 8 x 6
	RegisterCsicr2FieldDrmEnumDrm_0 RegisterCsicr2FieldDrmEnumType = false

	// RegisterCsicr2FieldDrmEnumDrm_1 Stats grid of 8 x 12
	RegisterCsicr2FieldDrmEnumDrm_1 RegisterCsicr2FieldDrmEnumType = true

	RegisterCsicr2FieldDrmShift = 26
	RegisterCsicr2FieldDrmMask  = 0x4000000
)

// GetDrm Double Resolution Mode. Controls size of statistics grid.
func (r *RegisterCsicr2Type) GetDrm() RegisterCsicr2FieldDrmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldDrmMask) != 0
}

// SetDrm Double Resolution Mode. Controls size of statistics grid.
func (r *RegisterCsicr2Type) SetDrm(value RegisterCsicr2FieldDrmEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr2FieldDrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldDrmMask)
	}
}

type RegisterCsicr2FieldDma_burst_type_sffEnumType uint8

const (
	// RegisterCsicr2FieldDmabursttypesffEnumDma_burst_type_sff_1 INCR4
	RegisterCsicr2FieldDmabursttypesffEnumDma_burst_type_sff_1 RegisterCsicr2FieldDma_burst_type_sffEnumType = 0x1

	// RegisterCsicr2FieldDmabursttypesffEnumDma_burst_type_sff_3 INCR16
	RegisterCsicr2FieldDmabursttypesffEnumDma_burst_type_sff_3 RegisterCsicr2FieldDma_burst_type_sffEnumType = 0x3

	RegisterCsicr2FieldDmabursttypesffShift = 28
	RegisterCsicr2FieldDmabursttypesffMask  = 0x30000000
)

// GetDmabursttypesff Burst Type of DMA Transfer from STATFIFO. Selects the burst type of DMA transfer from STATFIFO.
func (r *RegisterCsicr2Type) GetDmabursttypesff() RegisterCsicr2FieldDma_burst_type_sffEnumType {
	return RegisterCsicr2FieldDma_burst_type_sffEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldDmabursttypesffMask) >> RegisterCsicr2FieldDmabursttypesffShift)
}

// SetDmabursttypesff Burst Type of DMA Transfer from STATFIFO. Selects the burst type of DMA transfer from STATFIFO.
func (r *RegisterCsicr2Type) SetDmabursttypesff(value RegisterCsicr2FieldDma_burst_type_sffEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldDmabursttypesffMask)|(uint32(value)<<RegisterCsicr2FieldDmabursttypesffShift))
}

type RegisterCsicr2FieldDma_burst_type_rffEnumType uint8

const (
	// RegisterCsicr2FieldDmabursttyperffEnumDma_burst_type_rff_1 INCR4
	RegisterCsicr2FieldDmabursttyperffEnumDma_burst_type_rff_1 RegisterCsicr2FieldDma_burst_type_rffEnumType = 0x1

	// RegisterCsicr2FieldDmabursttyperffEnumDma_burst_type_rff_3 INCR16
	RegisterCsicr2FieldDmabursttyperffEnumDma_burst_type_rff_3 RegisterCsicr2FieldDma_burst_type_rffEnumType = 0x3

	RegisterCsicr2FieldDmabursttyperffShift = 30
	RegisterCsicr2FieldDmabursttyperffMask  = 0xc0000000
)

// GetDmabursttyperff Burst Type of DMA Transfer from RxFIFO. Selects the burst type of DMA transfer from RxFIFO.
func (r *RegisterCsicr2Type) GetDmabursttyperff() RegisterCsicr2FieldDma_burst_type_rffEnumType {
	return RegisterCsicr2FieldDma_burst_type_rffEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr2FieldDmabursttyperffMask) >> RegisterCsicr2FieldDmabursttyperffShift)
}

// SetDmabursttyperff Burst Type of DMA Transfer from RxFIFO. Selects the burst type of DMA transfer from RxFIFO.
func (r *RegisterCsicr2Type) SetDmabursttyperff(value RegisterCsicr2FieldDma_burst_type_rffEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr2FieldDmabursttyperffMask)|(uint32(value)<<RegisterCsicr2FieldDmabursttyperffShift))
}

// RegisterCsicr3Type CSI Control Register 3
type RegisterCsicr3Type uint32

func (r *RegisterCsicr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsicr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsicr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsicr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsicr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsicr3FieldEcc_auto_enEnumType bool

const (
	// RegisterCsicr3FieldEccautoenEnumEcc_auto_en_0 Auto Error correction is disabled.
	RegisterCsicr3FieldEccautoenEnumEcc_auto_en_0 RegisterCsicr3FieldEcc_auto_enEnumType = false

	// RegisterCsicr3FieldEccautoenEnumEcc_auto_en_1 Auto Error correction is enabled.
	RegisterCsicr3FieldEccautoenEnumEcc_auto_en_1 RegisterCsicr3FieldEcc_auto_enEnumType = true

	RegisterCsicr3FieldEccautoenShift = 0
	RegisterCsicr3FieldEccautoenMask  = 0x1
)

// GetEccautoen Automatic Error Correction Enable
func (r *RegisterCsicr3Type) GetEccautoen() RegisterCsicr3FieldEcc_auto_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldEccautoenMask) != 0
}

// SetEccautoen Automatic Error Correction Enable
func (r *RegisterCsicr3Type) SetEccautoen(value RegisterCsicr3FieldEcc_auto_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldEccautoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldEccautoenMask)
	}
}

type RegisterCsicr3FieldEcc_int_enEnumType bool

const (
	// RegisterCsicr3FieldEccintenEnumEcc_int_en_0 No interrupt is generated when error is detected. Only the status bit ECC_INT is set.
	RegisterCsicr3FieldEccintenEnumEcc_int_en_0 RegisterCsicr3FieldEcc_int_enEnumType = false

	// RegisterCsicr3FieldEccintenEnumEcc_int_en_1 Interrupt is generated when error is detected.
	RegisterCsicr3FieldEccintenEnumEcc_int_en_1 RegisterCsicr3FieldEcc_int_enEnumType = true

	RegisterCsicr3FieldEccintenShift = 1
	RegisterCsicr3FieldEccintenMask  = 0x2
)

// GetEccinten Error Detection Interrupt Enable
func (r *RegisterCsicr3Type) GetEccinten() RegisterCsicr3FieldEcc_int_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldEccintenMask) != 0
}

// SetEccinten Error Detection Interrupt Enable
func (r *RegisterCsicr3Type) SetEccinten(value RegisterCsicr3FieldEcc_int_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldEccintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldEccintenMask)
	}
}

type RegisterCsicr3FieldZero_pack_enEnumType bool

const (
	// RegisterCsicr3FieldZeropackenEnumZero_pack_en_0 Zero packing disabled
	RegisterCsicr3FieldZeropackenEnumZero_pack_en_0 RegisterCsicr3FieldZero_pack_enEnumType = false

	// RegisterCsicr3FieldZeropackenEnumZero_pack_en_1 Zero packing enabled
	RegisterCsicr3FieldZeropackenEnumZero_pack_en_1 RegisterCsicr3FieldZero_pack_enEnumType = true

	RegisterCsicr3FieldZeropackenShift = 2
	RegisterCsicr3FieldZeropackenMask  = 0x4
)

// GetZeropacken Dummy Zero Packing Enable
func (r *RegisterCsicr3Type) GetZeropacken() RegisterCsicr3FieldZero_pack_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldZeropackenMask) != 0
}

// SetZeropacken Dummy Zero Packing Enable
func (r *RegisterCsicr3Type) SetZeropacken(value RegisterCsicr3FieldZero_pack_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldZeropackenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldZeropackenMask)
	}
}

type RegisterCsicr3FieldTwo_8bit_sensorEnumType bool

const (
	// RegisterCsicr3FieldTwo8bitsensorEnumTwo_8bit_sensor_0 Only one sensor is connected.
	RegisterCsicr3FieldTwo8bitsensorEnumTwo_8bit_sensor_0 RegisterCsicr3FieldTwo_8bit_sensorEnumType = false

	// RegisterCsicr3FieldTwo8bitsensorEnumTwo_8bit_sensor_1 Two 8-bit sensors are connected or one 16-bit sensor is connected.
	RegisterCsicr3FieldTwo8bitsensorEnumTwo_8bit_sensor_1 RegisterCsicr3FieldTwo_8bit_sensorEnumType = true

	RegisterCsicr3FieldTwo8bitsensorShift = 3
	RegisterCsicr3FieldTwo8bitsensorMask  = 0x8
)

// GetTwo8bitsensor Two 8-bit Sensor Mode
func (r *RegisterCsicr3Type) GetTwo8bitsensor() RegisterCsicr3FieldTwo_8bit_sensorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldTwo8bitsensorMask) != 0
}

// SetTwo8bitsensor Two 8-bit Sensor Mode
func (r *RegisterCsicr3Type) SetTwo8bitsensor(value RegisterCsicr3FieldTwo_8bit_sensorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldTwo8bitsensorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldTwo8bitsensorMask)
	}
}

type RegisterCsicr3FieldRxff_levelEnumType uint8

const (
	// RegisterCsicr3FieldRxfflevelEnumRxff_level_0 4 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_0 RegisterCsicr3FieldRxff_levelEnumType = 0x0

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_1 8 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_1 RegisterCsicr3FieldRxff_levelEnumType = 0x1

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_2 16 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_2 RegisterCsicr3FieldRxff_levelEnumType = 0x2

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_3 24 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_3 RegisterCsicr3FieldRxff_levelEnumType = 0x3

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_4 32 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_4 RegisterCsicr3FieldRxff_levelEnumType = 0x4

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_5 48 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_5 RegisterCsicr3FieldRxff_levelEnumType = 0x5

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_6 64 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_6 RegisterCsicr3FieldRxff_levelEnumType = 0x6

	// RegisterCsicr3FieldRxfflevelEnumRxff_level_7 96 Double words
	RegisterCsicr3FieldRxfflevelEnumRxff_level_7 RegisterCsicr3FieldRxff_levelEnumType = 0x7

	RegisterCsicr3FieldRxfflevelShift = 4
	RegisterCsicr3FieldRxfflevelMask  = 0x70
)

// GetRxfflevel RxFIFO Full Level
func (r *RegisterCsicr3Type) GetRxfflevel() RegisterCsicr3FieldRxff_levelEnumType {
	return RegisterCsicr3FieldRxff_levelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldRxfflevelMask) >> RegisterCsicr3FieldRxfflevelShift)
}

// SetRxfflevel RxFIFO Full Level
func (r *RegisterCsicr3Type) SetRxfflevel(value RegisterCsicr3FieldRxff_levelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldRxfflevelMask)|(uint32(value)<<RegisterCsicr3FieldRxfflevelShift))
}

type RegisterCsicr3FieldHresp_err_enEnumType bool

const (
	// RegisterCsicr3FieldHresperrenEnumHresp_err_en_0 Disable hresponse error interrupt
	RegisterCsicr3FieldHresperrenEnumHresp_err_en_0 RegisterCsicr3FieldHresp_err_enEnumType = false

	// RegisterCsicr3FieldHresperrenEnumHresp_err_en_1 Enable hresponse error interrupt
	RegisterCsicr3FieldHresperrenEnumHresp_err_en_1 RegisterCsicr3FieldHresp_err_enEnumType = true

	RegisterCsicr3FieldHresperrenShift = 7
	RegisterCsicr3FieldHresperrenMask  = 0x80
)

// GetHresperren Hresponse Error Enable. This bit enables the hresponse error interrupt.
func (r *RegisterCsicr3Type) GetHresperren() RegisterCsicr3FieldHresp_err_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldHresperrenMask) != 0
}

// SetHresperren Hresponse Error Enable. This bit enables the hresponse error interrupt.
func (r *RegisterCsicr3Type) SetHresperren(value RegisterCsicr3FieldHresp_err_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldHresperrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldHresperrenMask)
	}
}

type RegisterCsicr3FieldStatff_levelEnumType uint8

const (
	// RegisterCsicr3FieldStatfflevelEnumStatff_level_0 4 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_0 RegisterCsicr3FieldStatff_levelEnumType = 0x0

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_1 8 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_1 RegisterCsicr3FieldStatff_levelEnumType = 0x1

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_2 12 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_2 RegisterCsicr3FieldStatff_levelEnumType = 0x2

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_3 16 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_3 RegisterCsicr3FieldStatff_levelEnumType = 0x3

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_4 24 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_4 RegisterCsicr3FieldStatff_levelEnumType = 0x4

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_5 32 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_5 RegisterCsicr3FieldStatff_levelEnumType = 0x5

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_6 48 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_6 RegisterCsicr3FieldStatff_levelEnumType = 0x6

	// RegisterCsicr3FieldStatfflevelEnumStatff_level_7 64 Double words
	RegisterCsicr3FieldStatfflevelEnumStatff_level_7 RegisterCsicr3FieldStatff_levelEnumType = 0x7

	RegisterCsicr3FieldStatfflevelShift = 8
	RegisterCsicr3FieldStatfflevelMask  = 0x700
)

// GetStatfflevel STATFIFO Full Level
func (r *RegisterCsicr3Type) GetStatfflevel() RegisterCsicr3FieldStatff_levelEnumType {
	return RegisterCsicr3FieldStatff_levelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldStatfflevelMask) >> RegisterCsicr3FieldStatfflevelShift)
}

// SetStatfflevel STATFIFO Full Level
func (r *RegisterCsicr3Type) SetStatfflevel(value RegisterCsicr3FieldStatff_levelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldStatfflevelMask)|(uint32(value)<<RegisterCsicr3FieldStatfflevelShift))
}

type RegisterCsicr3FieldDma_req_en_sffEnumType bool

const (
	// RegisterCsicr3FieldDmareqensffEnumDma_req_en_sff_0 Disable the dma request
	RegisterCsicr3FieldDmareqensffEnumDma_req_en_sff_0 RegisterCsicr3FieldDma_req_en_sffEnumType = false

	// RegisterCsicr3FieldDmareqensffEnumDma_req_en_sff_1 Enable the dma request
	RegisterCsicr3FieldDmareqensffEnumDma_req_en_sff_1 RegisterCsicr3FieldDma_req_en_sffEnumType = true

	RegisterCsicr3FieldDmareqensffShift = 11
	RegisterCsicr3FieldDmareqensffMask  = 0x800
)

// GetDmareqensff DMA Request Enable for STATFIFO
func (r *RegisterCsicr3Type) GetDmareqensff() RegisterCsicr3FieldDma_req_en_sffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldDmareqensffMask) != 0
}

// SetDmareqensff DMA Request Enable for STATFIFO
func (r *RegisterCsicr3Type) SetDmareqensff(value RegisterCsicr3FieldDma_req_en_sffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldDmareqensffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldDmareqensffMask)
	}
}

type RegisterCsicr3FieldDma_req_en_rffEnumType bool

const (
	// RegisterCsicr3FieldDmareqenrffEnumDma_req_en_rff_0 Disable the dma request
	RegisterCsicr3FieldDmareqenrffEnumDma_req_en_rff_0 RegisterCsicr3FieldDma_req_en_rffEnumType = false

	// RegisterCsicr3FieldDmareqenrffEnumDma_req_en_rff_1 Enable the dma request
	RegisterCsicr3FieldDmareqenrffEnumDma_req_en_rff_1 RegisterCsicr3FieldDma_req_en_rffEnumType = true

	RegisterCsicr3FieldDmareqenrffShift = 12
	RegisterCsicr3FieldDmareqenrffMask  = 0x1000
)

// GetDmareqenrff DMA Request Enable for RxFIFO
func (r *RegisterCsicr3Type) GetDmareqenrff() RegisterCsicr3FieldDma_req_en_rffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldDmareqenrffMask) != 0
}

// SetDmareqenrff DMA Request Enable for RxFIFO
func (r *RegisterCsicr3Type) SetDmareqenrff(value RegisterCsicr3FieldDma_req_en_rffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldDmareqenrffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldDmareqenrffMask)
	}
}

type RegisterCsicr3FieldDma_reflash_sffEnumType bool

const (
	// RegisterCsicr3FieldDmareflashsffEnumDma_reflash_sff_0 No reflashing
	RegisterCsicr3FieldDmareflashsffEnumDma_reflash_sff_0 RegisterCsicr3FieldDma_reflash_sffEnumType = false

	// RegisterCsicr3FieldDmareflashsffEnumDma_reflash_sff_1 Reflash the embedded DMA controller
	RegisterCsicr3FieldDmareflashsffEnumDma_reflash_sff_1 RegisterCsicr3FieldDma_reflash_sffEnumType = true

	RegisterCsicr3FieldDmareflashsffShift = 13
	RegisterCsicr3FieldDmareflashsffMask  = 0x2000
)

// GetDmareflashsff Reflash DMA Controller for STATFIFO
func (r *RegisterCsicr3Type) GetDmareflashsff() RegisterCsicr3FieldDma_reflash_sffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldDmareflashsffMask) != 0
}

// SetDmareflashsff Reflash DMA Controller for STATFIFO
func (r *RegisterCsicr3Type) SetDmareflashsff(value RegisterCsicr3FieldDma_reflash_sffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldDmareflashsffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldDmareflashsffMask)
	}
}

type RegisterCsicr3FieldDma_reflash_rffEnumType bool

const (
	// RegisterCsicr3FieldDmareflashrffEnumDma_reflash_rff_0 No reflashing
	RegisterCsicr3FieldDmareflashrffEnumDma_reflash_rff_0 RegisterCsicr3FieldDma_reflash_rffEnumType = false

	// RegisterCsicr3FieldDmareflashrffEnumDma_reflash_rff_1 Reflash the embedded DMA controller
	RegisterCsicr3FieldDmareflashrffEnumDma_reflash_rff_1 RegisterCsicr3FieldDma_reflash_rffEnumType = true

	RegisterCsicr3FieldDmareflashrffShift = 14
	RegisterCsicr3FieldDmareflashrffMask  = 0x4000
)

// GetDmareflashrff Reflash DMA Controller for RxFIFO
func (r *RegisterCsicr3Type) GetDmareflashrff() RegisterCsicr3FieldDma_reflash_rffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldDmareflashrffMask) != 0
}

// SetDmareflashrff Reflash DMA Controller for RxFIFO
func (r *RegisterCsicr3Type) SetDmareflashrff(value RegisterCsicr3FieldDma_reflash_rffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldDmareflashrffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldDmareflashrffMask)
	}
}

type RegisterCsicr3FieldFrmcnt_rstEnumType bool

const (
	// RegisterCsicr3FieldFrmcntrstEnumFrmcnt_rst_0 Do not reset
	RegisterCsicr3FieldFrmcntrstEnumFrmcnt_rst_0 RegisterCsicr3FieldFrmcnt_rstEnumType = false

	// RegisterCsicr3FieldFrmcntrstEnumFrmcnt_rst_1 Reset frame counter immediately
	RegisterCsicr3FieldFrmcntrstEnumFrmcnt_rst_1 RegisterCsicr3FieldFrmcnt_rstEnumType = true

	RegisterCsicr3FieldFrmcntrstShift = 15
	RegisterCsicr3FieldFrmcntrstMask  = 0x8000
)

// GetFrmcntrst Frame Count Reset. Resets the Frame Counter. (Cleared automatically after reset is done)
func (r *RegisterCsicr3Type) GetFrmcntrst() RegisterCsicr3FieldFrmcnt_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldFrmcntrstMask) != 0
}

// SetFrmcntrst Frame Count Reset. Resets the Frame Counter. (Cleared automatically after reset is done)
func (r *RegisterCsicr3Type) SetFrmcntrst(value RegisterCsicr3FieldFrmcnt_rstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr3FieldFrmcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldFrmcntrstMask)
	}
}

const (
	RegisterCsicr3FieldFrmcntShift = 16
	RegisterCsicr3FieldFrmcntMask  = 0xffff0000
)

// GetFrmcnt Frame Counter
func (r *RegisterCsicr3Type) GetFrmcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr3FieldFrmcntMask) >> RegisterCsicr3FieldFrmcntShift)
}

// SetFrmcnt Frame Counter
func (r *RegisterCsicr3Type) SetFrmcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr3FieldFrmcntMask)|(uint32(value)<<RegisterCsicr3FieldFrmcntShift))
}

// RegisterCsistatfifoType CSI Statistic FIFO Register
type RegisterCsistatfifoType uint32

func (r *RegisterCsistatfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsistatfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsistatfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsistatfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsistatfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsistatfifoFieldStatShift = 0
	RegisterCsistatfifoFieldStatMask  = 0xffffffff
)

// GetStat Static data from sensor
func (r *RegisterCsistatfifoType) GetStat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsistatfifoFieldStatMask) >> RegisterCsistatfifoFieldStatShift)
}

// RegisterCsirfifoType CSI RX FIFO Register
type RegisterCsirfifoType uint32

func (r *RegisterCsirfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsirfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsirfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsirfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsirfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsirfifoFieldImageShift = 0
	RegisterCsirfifoFieldImageMask  = 0xffffffff
)

// GetImage Received image data
func (r *RegisterCsirfifoType) GetImage() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsirfifoFieldImageMask) >> RegisterCsirfifoFieldImageShift)
}

// RegisterCsirxcntType CSI RX Count Register
type RegisterCsirxcntType uint32

func (r *RegisterCsirxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsirxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsirxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsirxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsirxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsirxcntFieldRxcntShift = 0
	RegisterCsirxcntFieldRxcntMask  = 0x3fffff
)

// GetRxcnt RxFIFO Count
func (r *RegisterCsirxcntType) GetRxcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsirxcntFieldRxcntMask) >> RegisterCsirxcntFieldRxcntShift)
}

// SetRxcnt RxFIFO Count
func (r *RegisterCsirxcntType) SetRxcnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsirxcntFieldRxcntMask)|(uint32(value)<<RegisterCsirxcntFieldRxcntShift))
}

// RegisterCsisrType CSI Status Register
type RegisterCsisrType uint32

func (r *RegisterCsisrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsisrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsisrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsisrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsisrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsisrFieldDrdyEnumType bool

const (
	// RegisterCsisrFieldDrdyEnumDrdy_0 No data (word) is ready
	RegisterCsisrFieldDrdyEnumDrdy_0 RegisterCsisrFieldDrdyEnumType = false

	// RegisterCsisrFieldDrdyEnumDrdy_1 At least 1 datum (word) is ready in RXFIFO.
	RegisterCsisrFieldDrdyEnumDrdy_1 RegisterCsisrFieldDrdyEnumType = true

	RegisterCsisrFieldDrdyShift = 0
	RegisterCsisrFieldDrdyMask  = 0x1
)

// GetDrdy RXFIFO Data Ready
func (r *RegisterCsisrType) GetDrdy() RegisterCsisrFieldDrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDrdyMask) != 0
}

// SetDrdy RXFIFO Data Ready
func (r *RegisterCsisrType) SetDrdy(value RegisterCsisrFieldDrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDrdyMask)
	}
}

type RegisterCsisrFieldEcc_intEnumType bool

const (
	// RegisterCsisrFieldEccintEnumEcc_int_0 No error detected
	RegisterCsisrFieldEccintEnumEcc_int_0 RegisterCsisrFieldEcc_intEnumType = false

	// RegisterCsisrFieldEccintEnumEcc_int_1 Error is detected in CCIR coding
	RegisterCsisrFieldEccintEnumEcc_int_1 RegisterCsisrFieldEcc_intEnumType = true

	RegisterCsisrFieldEccintShift = 1
	RegisterCsisrFieldEccintMask  = 0x2
)

// GetEccint CCIR Error Interrupt
func (r *RegisterCsisrType) GetEccint() RegisterCsisrFieldEcc_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldEccintMask) != 0
}

// SetEccint CCIR Error Interrupt
func (r *RegisterCsisrType) SetEccint(value RegisterCsisrFieldEcc_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldEccintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldEccintMask)
	}
}

type RegisterCsisrFieldHresp_err_intEnumType bool

const (
	// RegisterCsisrFieldHresperrintEnumHresp_err_int_0 No hresponse error.
	RegisterCsisrFieldHresperrintEnumHresp_err_int_0 RegisterCsisrFieldHresp_err_intEnumType = false

	// RegisterCsisrFieldHresperrintEnumHresp_err_int_1 Hresponse error is detected.
	RegisterCsisrFieldHresperrintEnumHresp_err_int_1 RegisterCsisrFieldHresp_err_intEnumType = true

	RegisterCsisrFieldHresperrintShift = 7
	RegisterCsisrFieldHresperrintMask  = 0x80
)

// GetHresperrint Hresponse Error Interrupt Status
func (r *RegisterCsisrType) GetHresperrint() RegisterCsisrFieldHresp_err_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldHresperrintMask) != 0
}

// SetHresperrint Hresponse Error Interrupt Status
func (r *RegisterCsisrType) SetHresperrint(value RegisterCsisrFieldHresp_err_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldHresperrintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldHresperrintMask)
	}
}

type RegisterCsisrFieldCof_intEnumType bool

const (
	// RegisterCsisrFieldCofintEnumCof_int_0 Video field has no change.
	RegisterCsisrFieldCofintEnumCof_int_0 RegisterCsisrFieldCof_intEnumType = false

	// RegisterCsisrFieldCofintEnumCof_int_1 Change of video field is detected.
	RegisterCsisrFieldCofintEnumCof_int_1 RegisterCsisrFieldCof_intEnumType = true

	RegisterCsisrFieldCofintShift = 13
	RegisterCsisrFieldCofintMask  = 0x2000
)

// GetCofint Change Of Field Interrupt Status
func (r *RegisterCsisrType) GetCofint() RegisterCsisrFieldCof_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldCofintMask) != 0
}

// SetCofint Change Of Field Interrupt Status
func (r *RegisterCsisrType) SetCofint(value RegisterCsisrFieldCof_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldCofintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldCofintMask)
	}
}

type RegisterCsisrFieldF1_intEnumType bool

const (
	// RegisterCsisrFieldF1intEnumF1_int_0 Field 1 of video is not detected.
	RegisterCsisrFieldF1intEnumF1_int_0 RegisterCsisrFieldF1_intEnumType = false

	// RegisterCsisrFieldF1intEnumF1_int_1 Field 1 of video is about to start.
	RegisterCsisrFieldF1intEnumF1_int_1 RegisterCsisrFieldF1_intEnumType = true

	RegisterCsisrFieldF1intShift = 14
	RegisterCsisrFieldF1intMask  = 0x4000
)

// GetF1int CCIR Field 1 Interrupt Status
func (r *RegisterCsisrType) GetF1int() RegisterCsisrFieldF1_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldF1intMask) != 0
}

// SetF1int CCIR Field 1 Interrupt Status
func (r *RegisterCsisrType) SetF1int(value RegisterCsisrFieldF1_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldF1intMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldF1intMask)
	}
}

type RegisterCsisrFieldF2_intEnumType bool

const (
	// RegisterCsisrFieldF2intEnumF2_int_0 Field 2 of video is not detected
	RegisterCsisrFieldF2intEnumF2_int_0 RegisterCsisrFieldF2_intEnumType = false

	// RegisterCsisrFieldF2intEnumF2_int_1 Field 2 of video is about to start
	RegisterCsisrFieldF2intEnumF2_int_1 RegisterCsisrFieldF2_intEnumType = true

	RegisterCsisrFieldF2intShift = 15
	RegisterCsisrFieldF2intMask  = 0x8000
)

// GetF2int CCIR Field 2 Interrupt Status
func (r *RegisterCsisrType) GetF2int() RegisterCsisrFieldF2_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldF2intMask) != 0
}

// SetF2int CCIR Field 2 Interrupt Status
func (r *RegisterCsisrType) SetF2int(value RegisterCsisrFieldF2_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldF2intMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldF2intMask)
	}
}

type RegisterCsisrFieldSof_intEnumType bool

const (
	// RegisterCsisrFieldSofintEnumSof_int_0 SOF is not detected.
	RegisterCsisrFieldSofintEnumSof_int_0 RegisterCsisrFieldSof_intEnumType = false

	// RegisterCsisrFieldSofintEnumSof_int_1 SOF is detected.
	RegisterCsisrFieldSofintEnumSof_int_1 RegisterCsisrFieldSof_intEnumType = true

	RegisterCsisrFieldSofintShift = 16
	RegisterCsisrFieldSofintMask  = 0x10000
)

// GetSofint Start of Frame Interrupt Status. Indicates when SOF is detected. (Cleared by writing 1)
func (r *RegisterCsisrType) GetSofint() RegisterCsisrFieldSof_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldSofintMask) != 0
}

// SetSofint Start of Frame Interrupt Status. Indicates when SOF is detected. (Cleared by writing 1)
func (r *RegisterCsisrType) SetSofint(value RegisterCsisrFieldSof_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldSofintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldSofintMask)
	}
}

type RegisterCsisrFieldEof_intEnumType bool

const (
	// RegisterCsisrFieldEofintEnumEof_int_0 EOF is not detected.
	RegisterCsisrFieldEofintEnumEof_int_0 RegisterCsisrFieldEof_intEnumType = false

	// RegisterCsisrFieldEofintEnumEof_int_1 EOF is detected.
	RegisterCsisrFieldEofintEnumEof_int_1 RegisterCsisrFieldEof_intEnumType = true

	RegisterCsisrFieldEofintShift = 17
	RegisterCsisrFieldEofintMask  = 0x20000
)

// GetEofint End of Frame (EOF) Interrupt Status. Indicates when EOF is detected. (Cleared by writing 1)
func (r *RegisterCsisrType) GetEofint() RegisterCsisrFieldEof_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldEofintMask) != 0
}

// SetEofint End of Frame (EOF) Interrupt Status. Indicates when EOF is detected. (Cleared by writing 1)
func (r *RegisterCsisrType) SetEofint(value RegisterCsisrFieldEof_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldEofintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldEofintMask)
	}
}

type RegisterCsisrFieldRxff_intEnumType bool

const (
	// RegisterCsisrFieldRxffintEnumRxff_int_0 RxFIFO is not full.
	RegisterCsisrFieldRxffintEnumRxff_int_0 RegisterCsisrFieldRxff_intEnumType = false

	// RegisterCsisrFieldRxffintEnumRxff_int_1 RxFIFO is full.
	RegisterCsisrFieldRxffintEnumRxff_int_1 RegisterCsisrFieldRxff_intEnumType = true

	RegisterCsisrFieldRxffintShift = 18
	RegisterCsisrFieldRxffintMask  = 0x40000
)

// GetRxffint RXFIFO Full Interrupt Status
func (r *RegisterCsisrType) GetRxffint() RegisterCsisrFieldRxff_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldRxffintMask) != 0
}

// SetRxffint RXFIFO Full Interrupt Status
func (r *RegisterCsisrType) SetRxffint(value RegisterCsisrFieldRxff_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldRxffintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldRxffintMask)
	}
}

type RegisterCsisrFieldDma_tsf_done_fb1EnumType bool

const (
	// RegisterCsisrFieldDmatsfdonefb1EnumDma_tsf_done_fb1_0 DMA transfer is not completed.
	RegisterCsisrFieldDmatsfdonefb1EnumDma_tsf_done_fb1_0 RegisterCsisrFieldDma_tsf_done_fb1EnumType = false

	// RegisterCsisrFieldDmatsfdonefb1EnumDma_tsf_done_fb1_1 DMA transfer is completed.
	RegisterCsisrFieldDmatsfdonefb1EnumDma_tsf_done_fb1_1 RegisterCsisrFieldDma_tsf_done_fb1EnumType = true

	RegisterCsisrFieldDmatsfdonefb1Shift = 19
	RegisterCsisrFieldDmatsfdonefb1Mask  = 0x80000
)

// GetDmatsfdonefb1 DMA Transfer Done in Frame Buffer1
func (r *RegisterCsisrType) GetDmatsfdonefb1() RegisterCsisrFieldDma_tsf_done_fb1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDmatsfdonefb1Mask) != 0
}

// SetDmatsfdonefb1 DMA Transfer Done in Frame Buffer1
func (r *RegisterCsisrType) SetDmatsfdonefb1(value RegisterCsisrFieldDma_tsf_done_fb1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDmatsfdonefb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDmatsfdonefb1Mask)
	}
}

type RegisterCsisrFieldDma_tsf_done_fb2EnumType bool

const (
	// RegisterCsisrFieldDmatsfdonefb2EnumDma_tsf_done_fb2_0 DMA transfer is not completed.
	RegisterCsisrFieldDmatsfdonefb2EnumDma_tsf_done_fb2_0 RegisterCsisrFieldDma_tsf_done_fb2EnumType = false

	// RegisterCsisrFieldDmatsfdonefb2EnumDma_tsf_done_fb2_1 DMA transfer is completed.
	RegisterCsisrFieldDmatsfdonefb2EnumDma_tsf_done_fb2_1 RegisterCsisrFieldDma_tsf_done_fb2EnumType = true

	RegisterCsisrFieldDmatsfdonefb2Shift = 20
	RegisterCsisrFieldDmatsfdonefb2Mask  = 0x100000
)

// GetDmatsfdonefb2 DMA Transfer Done in Frame Buffer2
func (r *RegisterCsisrType) GetDmatsfdonefb2() RegisterCsisrFieldDma_tsf_done_fb2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDmatsfdonefb2Mask) != 0
}

// SetDmatsfdonefb2 DMA Transfer Done in Frame Buffer2
func (r *RegisterCsisrType) SetDmatsfdonefb2(value RegisterCsisrFieldDma_tsf_done_fb2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDmatsfdonefb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDmatsfdonefb2Mask)
	}
}

type RegisterCsisrFieldStatff_intEnumType bool

const (
	// RegisterCsisrFieldStatffintEnumStatff_int_0 STATFIFO is not full.
	RegisterCsisrFieldStatffintEnumStatff_int_0 RegisterCsisrFieldStatff_intEnumType = false

	// RegisterCsisrFieldStatffintEnumStatff_int_1 STATFIFO is full.
	RegisterCsisrFieldStatffintEnumStatff_int_1 RegisterCsisrFieldStatff_intEnumType = true

	RegisterCsisrFieldStatffintShift = 21
	RegisterCsisrFieldStatffintMask  = 0x200000
)

// GetStatffint STATFIFO Full Interrupt Status
func (r *RegisterCsisrType) GetStatffint() RegisterCsisrFieldStatff_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldStatffintMask) != 0
}

// SetStatffint STATFIFO Full Interrupt Status
func (r *RegisterCsisrType) SetStatffint(value RegisterCsisrFieldStatff_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldStatffintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldStatffintMask)
	}
}

type RegisterCsisrFieldDma_tsf_done_sffEnumType bool

const (
	// RegisterCsisrFieldDmatsfdonesffEnumDma_tsf_done_sff_0 DMA transfer is not completed.
	RegisterCsisrFieldDmatsfdonesffEnumDma_tsf_done_sff_0 RegisterCsisrFieldDma_tsf_done_sffEnumType = false

	// RegisterCsisrFieldDmatsfdonesffEnumDma_tsf_done_sff_1 DMA transfer is completed.
	RegisterCsisrFieldDmatsfdonesffEnumDma_tsf_done_sff_1 RegisterCsisrFieldDma_tsf_done_sffEnumType = true

	RegisterCsisrFieldDmatsfdonesffShift = 22
	RegisterCsisrFieldDmatsfdonesffMask  = 0x400000
)

// GetDmatsfdonesff DMA Transfer Done from StatFIFO
func (r *RegisterCsisrType) GetDmatsfdonesff() RegisterCsisrFieldDma_tsf_done_sffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDmatsfdonesffMask) != 0
}

// SetDmatsfdonesff DMA Transfer Done from StatFIFO
func (r *RegisterCsisrType) SetDmatsfdonesff(value RegisterCsisrFieldDma_tsf_done_sffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDmatsfdonesffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDmatsfdonesffMask)
	}
}

type RegisterCsisrFieldRf_or_intEnumType bool

const (
	// RegisterCsisrFieldRforintEnumRf_or_int_0 RXFIFO has not overflowed.
	RegisterCsisrFieldRforintEnumRf_or_int_0 RegisterCsisrFieldRf_or_intEnumType = false

	// RegisterCsisrFieldRforintEnumRf_or_int_1 RXFIFO has overflowed.
	RegisterCsisrFieldRforintEnumRf_or_int_1 RegisterCsisrFieldRf_or_intEnumType = true

	RegisterCsisrFieldRforintShift = 24
	RegisterCsisrFieldRforintMask  = 0x1000000
)

// GetRforint RxFIFO Overrun Interrupt Status
func (r *RegisterCsisrType) GetRforint() RegisterCsisrFieldRf_or_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldRforintMask) != 0
}

// SetRforint RxFIFO Overrun Interrupt Status
func (r *RegisterCsisrType) SetRforint(value RegisterCsisrFieldRf_or_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldRforintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldRforintMask)
	}
}

type RegisterCsisrFieldSf_or_intEnumType bool

const (
	// RegisterCsisrFieldSforintEnumSf_or_int_0 STATFIFO has not overflowed.
	RegisterCsisrFieldSforintEnumSf_or_int_0 RegisterCsisrFieldSf_or_intEnumType = false

	// RegisterCsisrFieldSforintEnumSf_or_int_1 STATFIFO has overflowed.
	RegisterCsisrFieldSforintEnumSf_or_int_1 RegisterCsisrFieldSf_or_intEnumType = true

	RegisterCsisrFieldSforintShift = 25
	RegisterCsisrFieldSforintMask  = 0x2000000
)

// GetSforint STATFIFO Overrun Interrupt Status
func (r *RegisterCsisrType) GetSforint() RegisterCsisrFieldSf_or_intEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldSforintMask) != 0
}

// SetSforint STATFIFO Overrun Interrupt Status
func (r *RegisterCsisrType) SetSforint(value RegisterCsisrFieldSf_or_intEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldSforintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldSforintMask)
	}
}

const (
	RegisterCsisrFieldDmafield1doneShift = 26
	RegisterCsisrFieldDmafield1doneMask  = 0x4000000
)

// GetDmafield1done When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).
func (r *RegisterCsisrType) GetDmafield1done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDmafield1doneMask) != 0
}

// SetDmafield1done When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).
func (r *RegisterCsisrType) SetDmafield1done(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDmafield1doneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDmafield1doneMask)
	}
}

const (
	RegisterCsisrFieldDmafield0doneShift = 27
	RegisterCsisrFieldDmafield0doneMask  = 0x8000000
)

// GetDmafield0done When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).
func (r *RegisterCsisrType) GetDmafield0done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldDmafield0doneMask) != 0
}

// SetDmafield0done When DMA field 0 is complete, this bit will be set to 1(clear by writing 1).
func (r *RegisterCsisrType) SetDmafield0done(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldDmafield0doneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldDmafield0doneMask)
	}
}

const (
	RegisterCsisrFieldBaseaddrchhangeerrorShift = 28
	RegisterCsisrFieldBaseaddrchhangeerrorMask  = 0x10000000
)

// GetBaseaddrchhangeerror When using base address switching enable, this bit will be 1 when switching occur before DMA complete
func (r *RegisterCsisrType) GetBaseaddrchhangeerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsisrFieldBaseaddrchhangeerrorMask) != 0
}

// SetBaseaddrchhangeerror When using base address switching enable, this bit will be 1 when switching occur before DMA complete
func (r *RegisterCsisrType) SetBaseaddrchhangeerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsisrFieldBaseaddrchhangeerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsisrFieldBaseaddrchhangeerrorMask)
	}
}

// RegisterCsidmasastatfifoType CSI DMA Start Address Register - for STATFIFO
type RegisterCsidmasastatfifoType uint32

func (r *RegisterCsidmasastatfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsidmasastatfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsidmasastatfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsidmasastatfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsidmasastatfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsidmasastatfifoFieldDmastartaddrsffShift = 2
	RegisterCsidmasastatfifoFieldDmastartaddrsffMask  = 0xfffffffc
)

// GetDmastartaddrsff DMA Start Address for STATFIFO
func (r *RegisterCsidmasastatfifoType) GetDmastartaddrsff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsidmasastatfifoFieldDmastartaddrsffMask) >> RegisterCsidmasastatfifoFieldDmastartaddrsffShift)
}

// SetDmastartaddrsff DMA Start Address for STATFIFO
func (r *RegisterCsidmasastatfifoType) SetDmastartaddrsff(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsidmasastatfifoFieldDmastartaddrsffMask)|(uint32(value)<<RegisterCsidmasastatfifoFieldDmastartaddrsffShift))
}

// RegisterCsidmatsstatfifoType CSI DMA Transfer Size Register - for STATFIFO
type RegisterCsidmatsstatfifoType uint32

func (r *RegisterCsidmatsstatfifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsidmatsstatfifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsidmatsstatfifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsidmatsstatfifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsidmatsstatfifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsidmatsstatfifoFieldDmatsfsizesffShift = 0
	RegisterCsidmatsstatfifoFieldDmatsfsizesffMask  = 0xffffffff
)

// GetDmatsfsizesff DMA Transfer Size for STATFIFO
func (r *RegisterCsidmatsstatfifoType) GetDmatsfsizesff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsidmatsstatfifoFieldDmatsfsizesffMask) >> RegisterCsidmatsstatfifoFieldDmatsfsizesffShift)
}

// SetDmatsfsizesff DMA Transfer Size for STATFIFO
func (r *RegisterCsidmatsstatfifoType) SetDmatsfsizesff(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsidmatsstatfifoFieldDmatsfsizesffMask)|(uint32(value)<<RegisterCsidmatsstatfifoFieldDmatsfsizesffShift))
}

// RegisterCsidmasafb1Type CSI DMA Start Address Register - for Frame Buffer1
type RegisterCsidmasafb1Type uint32

func (r *RegisterCsidmasafb1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsidmasafb1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsidmasafb1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsidmasafb1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsidmasafb1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsidmasafb1FieldDmastartaddrfb1Shift = 2
	RegisterCsidmasafb1FieldDmastartaddrfb1Mask  = 0xfffffffc
)

// GetDmastartaddrfb1 DMA Start Address in Frame Buffer1
func (r *RegisterCsidmasafb1Type) GetDmastartaddrfb1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsidmasafb1FieldDmastartaddrfb1Mask) >> RegisterCsidmasafb1FieldDmastartaddrfb1Shift)
}

// SetDmastartaddrfb1 DMA Start Address in Frame Buffer1
func (r *RegisterCsidmasafb1Type) SetDmastartaddrfb1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsidmasafb1FieldDmastartaddrfb1Mask)|(uint32(value)<<RegisterCsidmasafb1FieldDmastartaddrfb1Shift))
}

// RegisterCsidmasafb2Type CSI DMA Transfer Size Register - for Frame Buffer2
type RegisterCsidmasafb2Type uint32

func (r *RegisterCsidmasafb2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsidmasafb2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsidmasafb2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsidmasafb2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsidmasafb2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsidmasafb2FieldDmastartaddrfb2Shift = 2
	RegisterCsidmasafb2FieldDmastartaddrfb2Mask  = 0xfffffffc
)

// GetDmastartaddrfb2 DMA Start Address in Frame Buffer2
func (r *RegisterCsidmasafb2Type) GetDmastartaddrfb2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCsidmasafb2FieldDmastartaddrfb2Mask) >> RegisterCsidmasafb2FieldDmastartaddrfb2Shift)
}

// SetDmastartaddrfb2 DMA Start Address in Frame Buffer2
func (r *RegisterCsidmasafb2Type) SetDmastartaddrfb2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsidmasafb2FieldDmastartaddrfb2Mask)|(uint32(value)<<RegisterCsidmasafb2FieldDmastartaddrfb2Shift))
}

// RegisterCsifbufparaType CSI Frame Buffer Parameter Register
type RegisterCsifbufparaType uint32

func (r *RegisterCsifbufparaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsifbufparaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsifbufparaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsifbufparaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsifbufparaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsifbufparaFieldFbufstrideShift = 0
	RegisterCsifbufparaFieldFbufstrideMask  = 0xffff
)

// GetFbufstride Frame Buffer Parameter
func (r *RegisterCsifbufparaType) GetFbufstride() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsifbufparaFieldFbufstrideMask) >> RegisterCsifbufparaFieldFbufstrideShift)
}

// SetFbufstride Frame Buffer Parameter
func (r *RegisterCsifbufparaType) SetFbufstride(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsifbufparaFieldFbufstrideMask)|(uint32(value)<<RegisterCsifbufparaFieldFbufstrideShift))
}

const (
	RegisterCsifbufparaFieldDeinterlacestrideShift = 16
	RegisterCsifbufparaFieldDeinterlacestrideMask  = 0xffff0000
)

// GetDeinterlacestride DEINTERLACE_STRIDE is only used in the deinterlace mode
func (r *RegisterCsifbufparaType) GetDeinterlacestride() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsifbufparaFieldDeinterlacestrideMask) >> RegisterCsifbufparaFieldDeinterlacestrideShift)
}

// SetDeinterlacestride DEINTERLACE_STRIDE is only used in the deinterlace mode
func (r *RegisterCsifbufparaType) SetDeinterlacestride(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsifbufparaFieldDeinterlacestrideMask)|(uint32(value)<<RegisterCsifbufparaFieldDeinterlacestrideShift))
}

// RegisterCsiimagparaType CSI Image Parameter Register
type RegisterCsiimagparaType uint32

func (r *RegisterCsiimagparaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsiimagparaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsiimagparaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsiimagparaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsiimagparaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsiimagparaFieldImageheightShift = 0
	RegisterCsiimagparaFieldImageheightMask  = 0xffff
)

// GetImageheight Image Height. Indicates how many pixels in a column of the image from the sensor.
func (r *RegisterCsiimagparaType) GetImageheight() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsiimagparaFieldImageheightMask) >> RegisterCsiimagparaFieldImageheightShift)
}

// SetImageheight Image Height. Indicates how many pixels in a column of the image from the sensor.
func (r *RegisterCsiimagparaType) SetImageheight(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsiimagparaFieldImageheightMask)|(uint32(value)<<RegisterCsiimagparaFieldImageheightShift))
}

const (
	RegisterCsiimagparaFieldImagewidthShift = 16
	RegisterCsiimagparaFieldImagewidthMask  = 0xffff0000
)

// GetImagewidth Image Width
func (r *RegisterCsiimagparaType) GetImagewidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsiimagparaFieldImagewidthMask) >> RegisterCsiimagparaFieldImagewidthShift)
}

// SetImagewidth Image Width
func (r *RegisterCsiimagparaType) SetImagewidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsiimagparaFieldImagewidthMask)|(uint32(value)<<RegisterCsiimagparaFieldImagewidthShift))
}

// RegisterCsicr18Type CSI Control Register 18
type RegisterCsicr18Type uint32

func (r *RegisterCsicr18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsicr18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsicr18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsicr18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsicr18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsicr18FieldDeinterlace_enEnumType bool

const (
	// RegisterCsicr18FieldDeinterlaceenEnumDeinterlace_en_0 Deinterlace disabled
	RegisterCsicr18FieldDeinterlaceenEnumDeinterlace_en_0 RegisterCsicr18FieldDeinterlace_enEnumType = false

	// RegisterCsicr18FieldDeinterlaceenEnumDeinterlace_en_1 Deinterlace enabled
	RegisterCsicr18FieldDeinterlaceenEnumDeinterlace_en_1 RegisterCsicr18FieldDeinterlace_enEnumType = true

	RegisterCsicr18FieldDeinterlaceenShift = 2
	RegisterCsicr18FieldDeinterlaceenMask  = 0x4
)

// GetDeinterlaceen This bit is used to select the output method When input is standard CCIR656 video.
func (r *RegisterCsicr18Type) GetDeinterlaceen() RegisterCsicr18FieldDeinterlace_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldDeinterlaceenMask) != 0
}

// SetDeinterlaceen This bit is used to select the output method When input is standard CCIR656 video.
func (r *RegisterCsicr18Type) SetDeinterlaceen(value RegisterCsicr18FieldDeinterlace_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldDeinterlaceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldDeinterlaceenMask)
	}
}

const (
	RegisterCsicr18FieldParallel24enShift = 3
	RegisterCsicr18FieldParallel24enMask  = 0x8
)

// GetParallel24en When input is parallel rgb888/yuv444 24bit, this bit can be enabled.
func (r *RegisterCsicr18Type) GetParallel24en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldParallel24enMask) != 0
}

// SetParallel24en When input is parallel rgb888/yuv444 24bit, this bit can be enabled.
func (r *RegisterCsicr18Type) SetParallel24en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldParallel24enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldParallel24enMask)
	}
}

const (
	RegisterCsicr18FieldBaseaddrswitchenShift = 4
	RegisterCsicr18FieldBaseaddrswitchenMask  = 0x10
)

// GetBaseaddrswitchen When this bit is enabled, CSI DMA will switch the base address according to BASEADDR_SWITCH_SEL rather than atomically by DMA completed
func (r *RegisterCsicr18Type) GetBaseaddrswitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldBaseaddrswitchenMask) != 0
}

// SetBaseaddrswitchen When this bit is enabled, CSI DMA will switch the base address according to BASEADDR_SWITCH_SEL rather than atomically by DMA completed
func (r *RegisterCsicr18Type) SetBaseaddrswitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldBaseaddrswitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldBaseaddrswitchenMask)
	}
}

type RegisterCsicr18FieldBaseaddr_switch_selEnumType bool

const (
	// RegisterCsicr18FieldBaseaddrswitchselEnumBaseaddr_switch_sel_0 Switching base address at the edge of the vsync
	RegisterCsicr18FieldBaseaddrswitchselEnumBaseaddr_switch_sel_0 RegisterCsicr18FieldBaseaddr_switch_selEnumType = false

	// RegisterCsicr18FieldBaseaddrswitchselEnumBaseaddr_switch_sel_1 Switching base address at the edge of the first data of each frame
	RegisterCsicr18FieldBaseaddrswitchselEnumBaseaddr_switch_sel_1 RegisterCsicr18FieldBaseaddr_switch_selEnumType = true

	RegisterCsicr18FieldBaseaddrswitchselShift = 5
	RegisterCsicr18FieldBaseaddrswitchselMask  = 0x20
)

// GetBaseaddrswitchsel CSI 2 base addresses switching method. When using this bit, BASEADDR_SWITCH_EN is 1.
func (r *RegisterCsicr18Type) GetBaseaddrswitchsel() RegisterCsicr18FieldBaseaddr_switch_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldBaseaddrswitchselMask) != 0
}

// SetBaseaddrswitchsel CSI 2 base addresses switching method. When using this bit, BASEADDR_SWITCH_EN is 1.
func (r *RegisterCsicr18Type) SetBaseaddrswitchsel(value RegisterCsicr18FieldBaseaddr_switch_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldBaseaddrswitchselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldBaseaddrswitchselMask)
	}
}

type RegisterCsicr18FieldField0_done_ieEnumType bool

const (
	// RegisterCsicr18FieldField0doneieEnumField0_done_ie_0 Interrupt disabled
	RegisterCsicr18FieldField0doneieEnumField0_done_ie_0 RegisterCsicr18FieldField0_done_ieEnumType = false

	// RegisterCsicr18FieldField0doneieEnumField0_done_ie_1 Interrupt enabled
	RegisterCsicr18FieldField0doneieEnumField0_done_ie_1 RegisterCsicr18FieldField0_done_ieEnumType = true

	RegisterCsicr18FieldField0doneieShift = 6
	RegisterCsicr18FieldField0doneieMask  = 0x40
)

// GetField0doneie In interlace mode, fileld 0 means interrupt enabled.
func (r *RegisterCsicr18Type) GetField0doneie() RegisterCsicr18FieldField0_done_ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldField0doneieMask) != 0
}

// SetField0doneie In interlace mode, fileld 0 means interrupt enabled.
func (r *RegisterCsicr18Type) SetField0doneie(value RegisterCsicr18FieldField0_done_ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldField0doneieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldField0doneieMask)
	}
}

type RegisterCsicr18FieldDma_field1_done_ieEnumType bool

const (
	// RegisterCsicr18FieldDmafield1doneieEnumDma_field1_done_ie_0 Interrupt disabled
	RegisterCsicr18FieldDmafield1doneieEnumDma_field1_done_ie_0 RegisterCsicr18FieldDma_field1_done_ieEnumType = false

	// RegisterCsicr18FieldDmafield1doneieEnumDma_field1_done_ie_1 Interrupt enabled
	RegisterCsicr18FieldDmafield1doneieEnumDma_field1_done_ie_1 RegisterCsicr18FieldDma_field1_done_ieEnumType = true

	RegisterCsicr18FieldDmafield1doneieShift = 7
	RegisterCsicr18FieldDmafield1doneieMask  = 0x80
)

// GetDmafield1doneie When in interlace mode, field 1 done interrupt enable.
func (r *RegisterCsicr18Type) GetDmafield1doneie() RegisterCsicr18FieldDma_field1_done_ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldDmafield1doneieMask) != 0
}

// SetDmafield1doneie When in interlace mode, field 1 done interrupt enable.
func (r *RegisterCsicr18Type) SetDmafield1doneie(value RegisterCsicr18FieldDma_field1_done_ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldDmafield1doneieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldDmafield1doneieMask)
	}
}

type RegisterCsicr18FieldLast_dma_req_selEnumType bool

const (
	// RegisterCsicr18FieldLastdmareqselEnumLast_dma_req_sel_0 fifo_full_level
	RegisterCsicr18FieldLastdmareqselEnumLast_dma_req_sel_0 RegisterCsicr18FieldLast_dma_req_selEnumType = false

	// RegisterCsicr18FieldLastdmareqselEnumLast_dma_req_sel_1 hburst_length
	RegisterCsicr18FieldLastdmareqselEnumLast_dma_req_sel_1 RegisterCsicr18FieldLast_dma_req_selEnumType = true

	RegisterCsicr18FieldLastdmareqselShift = 8
	RegisterCsicr18FieldLastdmareqselMask  = 0x100
)

// GetLastdmareqsel Choosing the last DMA request condition.
func (r *RegisterCsicr18Type) GetLastdmareqsel() RegisterCsicr18FieldLast_dma_req_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldLastdmareqselMask) != 0
}

// SetLastdmareqsel Choosing the last DMA request condition.
func (r *RegisterCsicr18Type) SetLastdmareqsel(value RegisterCsicr18FieldLast_dma_req_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldLastdmareqselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldLastdmareqselMask)
	}
}

const (
	RegisterCsicr18FieldBaseaddrchangeerrorieShift = 9
	RegisterCsicr18FieldBaseaddrchangeerrorieMask  = 0x200
)

// GetBaseaddrchangeerrorie Base address change error interrupt enable signal.
func (r *RegisterCsicr18Type) GetBaseaddrchangeerrorie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldBaseaddrchangeerrorieMask) != 0
}

// SetBaseaddrchangeerrorie Base address change error interrupt enable signal.
func (r *RegisterCsicr18Type) SetBaseaddrchangeerrorie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldBaseaddrchangeerrorieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldBaseaddrchangeerrorieMask)
	}
}

type RegisterCsicr18FieldRgb888a_format_selEnumType bool

const (
	// RegisterCsicr18FieldRgb888aformatselEnumRgb888a_format_sel_0 {8'h0, data[23:0]}
	RegisterCsicr18FieldRgb888aformatselEnumRgb888a_format_sel_0 RegisterCsicr18FieldRgb888a_format_selEnumType = false

	// RegisterCsicr18FieldRgb888aformatselEnumRgb888a_format_sel_1 {data[23:0], 8'h0}
	RegisterCsicr18FieldRgb888aformatselEnumRgb888a_format_sel_1 RegisterCsicr18FieldRgb888a_format_selEnumType = true

	RegisterCsicr18FieldRgb888aformatselShift = 10
	RegisterCsicr18FieldRgb888aformatselMask  = 0x400
)

// GetRgb888aformatsel Output is 32-bit format.
func (r *RegisterCsicr18Type) GetRgb888aformatsel() RegisterCsicr18FieldRgb888a_format_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldRgb888aformatselMask) != 0
}

// SetRgb888aformatsel Output is 32-bit format.
func (r *RegisterCsicr18Type) SetRgb888aformatsel(value RegisterCsicr18FieldRgb888a_format_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldRgb888aformatselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldRgb888aformatselMask)
	}
}

const (
	RegisterCsicr18FieldAhbhprotShift = 12
	RegisterCsicr18FieldAhbhprotMask  = 0xf000
)

// GetAhbhprot Hprot value in AHB bus protocol.
func (r *RegisterCsicr18Type) GetAhbhprot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldAhbhprotMask) >> RegisterCsicr18FieldAhbhprotShift)
}

// SetAhbhprot Hprot value in AHB bus protocol.
func (r *RegisterCsicr18Type) SetAhbhprot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldAhbhprotMask)|(uint32(value)<<RegisterCsicr18FieldAhbhprotShift))
}

type RegisterCsicr18FieldMask_optionEnumType uint8

const (
	// RegisterCsicr18FieldMaskoptionEnumMask_option_0 Writing to memory from first completely frame, when using this option, the CSI_ENABLE should be 1.
	RegisterCsicr18FieldMaskoptionEnumMask_option_0 RegisterCsicr18FieldMask_optionEnumType = 0x0

	// RegisterCsicr18FieldMaskoptionEnumMask_option_1 Writing to memory when CSI_ENABLE is 1.
	RegisterCsicr18FieldMaskoptionEnumMask_option_1 RegisterCsicr18FieldMask_optionEnumType = 0x1

	// RegisterCsicr18FieldMaskoptionEnumMask_option_2 Writing to memory from second completely frame, when using this option, the CSI_ENABLE should be 1.
	RegisterCsicr18FieldMaskoptionEnumMask_option_2 RegisterCsicr18FieldMask_optionEnumType = 0x2

	// RegisterCsicr18FieldMaskoptionEnumMask_option_3 Writing to memory when data comes in, not matter the CSI_ENABLE is 1 or 0.
	RegisterCsicr18FieldMaskoptionEnumMask_option_3 RegisterCsicr18FieldMask_optionEnumType = 0x3

	RegisterCsicr18FieldMaskoptionShift = 18
	RegisterCsicr18FieldMaskoptionMask  = 0xc0000
)

// GetMaskoption These bits used to choose the method to mask the CSI input.
func (r *RegisterCsicr18Type) GetMaskoption() RegisterCsicr18FieldMask_optionEnumType {
	return RegisterCsicr18FieldMask_optionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldMaskoptionMask) >> RegisterCsicr18FieldMaskoptionShift)
}

// SetMaskoption These bits used to choose the method to mask the CSI input.
func (r *RegisterCsicr18Type) SetMaskoption(value RegisterCsicr18FieldMask_optionEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldMaskoptionMask)|(uint32(value)<<RegisterCsicr18FieldMaskoptionShift))
}

const (
	RegisterCsicr18FieldCsienableShift = 31
	RegisterCsicr18FieldCsienableMask  = 0x80000000
)

// GetCsienable CSI global enable signal
func (r *RegisterCsicr18Type) GetCsienable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsicr18FieldCsienableMask) != 0
}

// SetCsienable CSI global enable signal
func (r *RegisterCsicr18Type) SetCsienable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsicr18FieldCsienableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsicr18FieldCsienableMask)
	}
}

// RegisterCsicr19Type CSI Control Register 19
type RegisterCsicr19Type uint32

func (r *RegisterCsicr19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsicr19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsicr19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsicr19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsicr19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsicr19FieldDmarfifohighestfifolevelShift = 0
	RegisterCsicr19FieldDmarfifohighestfifolevelMask  = 0xff
)

// GetDmarfifohighestfifolevel This byte stores the highest FIFO level achieved by CSI FIFO timely and will be clear by writing 8'ff to it
func (r *RegisterCsicr19Type) GetDmarfifohighestfifolevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsicr19FieldDmarfifohighestfifolevelMask) >> RegisterCsicr19FieldDmarfifohighestfifolevelShift)
}

// SetDmarfifohighestfifolevel This byte stores the highest FIFO level achieved by CSI FIFO timely and will be clear by writing 8'ff to it
func (r *RegisterCsicr19Type) SetDmarfifohighestfifolevel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsicr19FieldDmarfifohighestfifolevelMask)|(uint32(value)<<RegisterCsicr19FieldDmarfifohighestfifolevelShift))
}
