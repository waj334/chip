//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package lcdif

import (
	"unsafe"
	"volatile"
)

var (
	Lcdif = (*_lcdif)(unsafe.Pointer(uintptr(0x402b8000)))
)

type _lcdif struct {
	Ctrl           RegisterCtrlType
	Ctrlset        RegisterCtrlsetType
	Ctrlclr        RegisterCtrlclrType
	Ctrltog        RegisterCtrltogType
	Ctrl1          RegisterCtrl1Type
	Ctrl1set       RegisterCtrl1setType
	Ctrl1clr       RegisterCtrl1clrType
	Ctrl1tog       RegisterCtrl1togType
	Ctrl2          RegisterCtrl2Type
	Ctrl2set       RegisterCtrl2setType
	Ctrl2clr       RegisterCtrl2clrType
	Ctrl2tog       RegisterCtrl2togType
	Transfercount  RegisterTransfercountType
	_              [12]byte
	Curbuf         RegisterCurbufType
	_              [12]byte
	Nextbuf        RegisterNextbufType
	_              [28]byte
	Vdctrl0        RegisterVdctrl0Type
	Vdctrl0set     RegisterVdctrl0setType
	Vdctrl0clr     RegisterVdctrl0clrType
	Vdctrl0tog     RegisterVdctrl0togType
	Vdctrl1        RegisterVdctrl1Type
	_              [12]byte
	Vdctrl2        RegisterVdctrl2Type
	_              [12]byte
	Vdctrl3        RegisterVdctrl3Type
	_              [12]byte
	Vdctrl4        RegisterVdctrl4Type
	_              [220]byte
	Bmerrorstat    RegisterBmerrorstatType
	_              [12]byte
	Crcstat        RegisterCrcstatType
	_              [12]byte
	Stat           RegisterStatType
	_              [460]byte
	Pigeonctrl0    RegisterPigeonctrl0Type
	Pigeonctrl0set RegisterPigeonctrl0setType
	Pigeonctrl0clr RegisterPigeonctrl0clrType
	Pigeonctrl0tog RegisterPigeonctrl0togType
	Pigeonctrl1    RegisterPigeonctrl1Type
	Pigeonctrl1set RegisterPigeonctrl1setType
	Pigeonctrl1clr RegisterPigeonctrl1clrType
	Pigeonctrl1tog RegisterPigeonctrl1togType
	Pigeonctrl2    RegisterPigeonctrl2Type
	Pigeonctrl2set RegisterPigeonctrl2setType
	Pigeonctrl2clr RegisterPigeonctrl2clrType
	Pigeonctrl2tog RegisterPigeonctrl2togType
	_              [1104]byte
	Pigeon00       RegisterPigeon00Type
	_              [12]byte
	Pigeon01       RegisterPigeon01Type
	_              [12]byte
	Pigeon02       RegisterPigeon02Type
	_              [28]byte
	Pigeon10       RegisterPigeon10Type
	_              [12]byte
	Pigeon11       RegisterPigeon11Type
	_              [12]byte
	Pigeon12       RegisterPigeon12Type
	_              [28]byte
	Pigeon20       RegisterPigeon20Type
	_              [12]byte
	Pigeon21       RegisterPigeon21Type
	_              [12]byte
	Pigeon22       RegisterPigeon22Type
	_              [28]byte
	Pigeon30       RegisterPigeon30Type
	_              [12]byte
	Pigeon31       RegisterPigeon31Type
	_              [12]byte
	Pigeon32       RegisterPigeon32Type
	_              [28]byte
	Pigeon40       RegisterPigeon40Type
	_              [12]byte
	Pigeon41       RegisterPigeon41Type
	_              [12]byte
	Pigeon42       RegisterPigeon42Type
	_              [28]byte
	Pigeon50       RegisterPigeon50Type
	_              [12]byte
	Pigeon51       RegisterPigeon51Type
	_              [12]byte
	Pigeon52       RegisterPigeon52Type
	_              [28]byte
	Pigeon60       RegisterPigeon60Type
	_              [12]byte
	Pigeon61       RegisterPigeon61Type
	_              [12]byte
	Pigeon62       RegisterPigeon62Type
	_              [28]byte
	Pigeon70       RegisterPigeon70Type
	_              [12]byte
	Pigeon71       RegisterPigeon71Type
	_              [12]byte
	Pigeon72       RegisterPigeon72Type
	_              [28]byte
	Pigeon80       RegisterPigeon80Type
	_              [12]byte
	Pigeon81       RegisterPigeon81Type
	_              [12]byte
	Pigeon82       RegisterPigeon82Type
	_              [28]byte
	Pigeon90       RegisterPigeon90Type
	_              [12]byte
	Pigeon91       RegisterPigeon91Type
	_              [12]byte
	Pigeon92       RegisterPigeon92Type
	_              [28]byte
	Pigeon100      RegisterPigeon100Type
	_              [12]byte
	Pigeon101      RegisterPigeon101Type
	_              [12]byte
	Pigeon102      RegisterPigeon102Type
	_              [28]byte
	Pigeon110      RegisterPigeon110Type
	_              [12]byte
	Pigeon111      RegisterPigeon111Type
	_              [12]byte
	Pigeon112      RegisterPigeon112Type
	_              [28]byte
	Lutctrl        RegisterLutctrlType
	_              [12]byte
	Lut0addr       RegisterLut0addrType
	_              [12]byte
	Lut0data       RegisterLut0dataType
	_              [12]byte
	Lut1addr       RegisterLut1addrType
	_              [12]byte
	Lut1data       RegisterLut1dataType
}

// RegisterCtrlType LCDIF General Control Register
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
	RegisterCtrlFieldRunShift = 0
	RegisterCtrlFieldRunMask  = 0x1
)

// GetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlType) GetRun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRunMask) != 0
}

// SetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlType) SetRun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRunMask)
	}
}

type RegisterCtrlFieldData_format_24_bitEnumType bool

const (
	// RegisterCtrlFieldDataformat24bitEnumAll_24_bits_valid Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.
	RegisterCtrlFieldDataformat24bitEnumAll_24_bits_valid RegisterCtrlFieldData_format_24_bitEnumType = false

	// RegisterCtrlFieldDataformat24bitEnumDrop_upper_2_bits_per_byte Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.
	RegisterCtrlFieldDataformat24bitEnumDrop_upper_2_bits_per_byte RegisterCtrlFieldData_format_24_bitEnumType = true

	RegisterCtrlFieldDataformat24bitShift = 1
	RegisterCtrlFieldDataformat24bitMask  = 0x2
)

// GetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlType) GetDataformat24bit() RegisterCtrlFieldData_format_24_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDataformat24bitMask) != 0
}

// SetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlType) SetDataformat24bit(value RegisterCtrlFieldData_format_24_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDataformat24bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDataformat24bitMask)
	}
}

type RegisterCtrlFieldData_format_18_bitEnumType bool

const (
	// RegisterCtrlFieldDataformat18bitEnumLower_18_bits_valid Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.
	RegisterCtrlFieldDataformat18bitEnumLower_18_bits_valid RegisterCtrlFieldData_format_18_bitEnumType = false

	// RegisterCtrlFieldDataformat18bitEnumUpper_18_bits_valid Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.
	RegisterCtrlFieldDataformat18bitEnumUpper_18_bits_valid RegisterCtrlFieldData_format_18_bitEnumType = true

	RegisterCtrlFieldDataformat18bitShift = 2
	RegisterCtrlFieldDataformat18bitMask  = 0x4
)

// GetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlType) GetDataformat18bit() RegisterCtrlFieldData_format_18_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDataformat18bitMask) != 0
}

// SetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlType) SetDataformat18bit(value RegisterCtrlFieldData_format_18_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDataformat18bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDataformat18bitMask)
	}
}

const (
	RegisterCtrlFieldDataformat16bitShift = 3
	RegisterCtrlFieldDataformat16bitMask  = 0x8
)

// GetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlType) GetDataformat16bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDataformat16bitMask) != 0
}

// SetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlType) SetDataformat16bit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDataformat16bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDataformat16bitMask)
	}
}

const (
	RegisterCtrlFieldMasterShift = 5
	RegisterCtrlFieldMasterMask  = 0x20
)

// GetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlType) GetMaster() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMasterMask) != 0
}

// SetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlType) SetMaster(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMasterMask)
	}
}

const (
	RegisterCtrlFieldEnablepxphandshakeShift = 6
	RegisterCtrlFieldEnablepxphandshakeMask  = 0x40
)

// GetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlType) GetEnablepxphandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnablepxphandshakeMask) != 0
}

// SetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlType) SetEnablepxphandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnablepxphandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnablepxphandshakeMask)
	}
}

type RegisterCtrlFieldWord_lengthEnumType uint8

const (
	// RegisterCtrlFieldWordlengthEnum16_bit Input data is 16 bits per pixel.
	RegisterCtrlFieldWordlengthEnum16_bit RegisterCtrlFieldWord_lengthEnumType = 0x0

	// RegisterCtrlFieldWordlengthEnum8_bit Input data is 8 bits wide.
	RegisterCtrlFieldWordlengthEnum8_bit RegisterCtrlFieldWord_lengthEnumType = 0x1

	// RegisterCtrlFieldWordlengthEnum18_bit Input data is 18 bits per pixel.
	RegisterCtrlFieldWordlengthEnum18_bit RegisterCtrlFieldWord_lengthEnumType = 0x2

	// RegisterCtrlFieldWordlengthEnum24_bit Input data is 24 bits per pixel.
	RegisterCtrlFieldWordlengthEnum24_bit RegisterCtrlFieldWord_lengthEnumType = 0x3

	RegisterCtrlFieldWordlengthShift = 8
	RegisterCtrlFieldWordlengthMask  = 0x300
)

// GetWordlength Input data format.
func (r *RegisterCtrlType) GetWordlength() RegisterCtrlFieldWord_lengthEnumType {
	return RegisterCtrlFieldWord_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWordlengthMask) >> RegisterCtrlFieldWordlengthShift)
}

// SetWordlength Input data format.
func (r *RegisterCtrlType) SetWordlength(value RegisterCtrlFieldWord_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWordlengthMask)|(uint32(value)<<RegisterCtrlFieldWordlengthShift))
}

type RegisterCtrlFieldLcd_databus_widthEnumType uint8

const (
	// RegisterCtrlFieldLcddatabuswidthEnum16_bit 16-bit data bus mode.
	RegisterCtrlFieldLcddatabuswidthEnum16_bit RegisterCtrlFieldLcd_databus_widthEnumType = 0x0

	// RegisterCtrlFieldLcddatabuswidthEnum8_bit 8-bit data bus mode.
	RegisterCtrlFieldLcddatabuswidthEnum8_bit RegisterCtrlFieldLcd_databus_widthEnumType = 0x1

	// RegisterCtrlFieldLcddatabuswidthEnum18_bit 18-bit data bus mode.
	RegisterCtrlFieldLcddatabuswidthEnum18_bit RegisterCtrlFieldLcd_databus_widthEnumType = 0x2

	// RegisterCtrlFieldLcddatabuswidthEnum24_bit 24-bit data bus mode.
	RegisterCtrlFieldLcddatabuswidthEnum24_bit RegisterCtrlFieldLcd_databus_widthEnumType = 0x3

	RegisterCtrlFieldLcddatabuswidthShift = 10
	RegisterCtrlFieldLcddatabuswidthMask  = 0xc00
)

// GetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlType) GetLcddatabuswidth() RegisterCtrlFieldLcd_databus_widthEnumType {
	return RegisterCtrlFieldLcd_databus_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldLcddatabuswidthMask) >> RegisterCtrlFieldLcddatabuswidthShift)
}

// SetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlType) SetLcddatabuswidth(value RegisterCtrlFieldLcd_databus_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldLcddatabuswidthMask)|(uint32(value)<<RegisterCtrlFieldLcddatabuswidthShift))
}

type RegisterCtrlFieldCsc_data_swizzleEnumType uint8

const (
	// RegisterCtrlFieldCscdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlFieldCscdataswizzleEnumNo_swap RegisterCtrlFieldCsc_data_swizzleEnumType = 0x0

	// RegisterCtrlFieldCscdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlFieldCscdataswizzleEnumBig_endian_swap RegisterCtrlFieldCsc_data_swizzleEnumType = 0x1

	// RegisterCtrlFieldCscdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlFieldCscdataswizzleEnumHwd_swap RegisterCtrlFieldCsc_data_swizzleEnumType = 0x2

	// RegisterCtrlFieldCscdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlFieldCscdataswizzleEnumHwd_byte_swap RegisterCtrlFieldCsc_data_swizzleEnumType = 0x3

	RegisterCtrlFieldCscdataswizzleShift = 12
	RegisterCtrlFieldCscdataswizzleMask  = 0x3000
)

// GetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlType) GetCscdataswizzle() RegisterCtrlFieldCsc_data_swizzleEnumType {
	return RegisterCtrlFieldCsc_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCscdataswizzleMask) >> RegisterCtrlFieldCscdataswizzleShift)
}

// SetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlType) SetCscdataswizzle(value RegisterCtrlFieldCsc_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCscdataswizzleMask)|(uint32(value)<<RegisterCtrlFieldCscdataswizzleShift))
}

type RegisterCtrlFieldInput_data_swizzleEnumType uint8

const (
	// RegisterCtrlFieldInputdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlFieldInputdataswizzleEnumNo_swap RegisterCtrlFieldInput_data_swizzleEnumType = 0x0

	// RegisterCtrlFieldInputdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlFieldInputdataswizzleEnumBig_endian_swap RegisterCtrlFieldInput_data_swizzleEnumType = 0x1

	// RegisterCtrlFieldInputdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlFieldInputdataswizzleEnumHwd_swap RegisterCtrlFieldInput_data_swizzleEnumType = 0x2

	// RegisterCtrlFieldInputdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlFieldInputdataswizzleEnumHwd_byte_swap RegisterCtrlFieldInput_data_swizzleEnumType = 0x3

	RegisterCtrlFieldInputdataswizzleShift = 14
	RegisterCtrlFieldInputdataswizzleMask  = 0xc000
)

// GetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlType) GetInputdataswizzle() RegisterCtrlFieldInput_data_swizzleEnumType {
	return RegisterCtrlFieldInput_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldInputdataswizzleMask) >> RegisterCtrlFieldInputdataswizzleShift)
}

// SetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlType) SetInputdataswizzle(value RegisterCtrlFieldInput_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldInputdataswizzleMask)|(uint32(value)<<RegisterCtrlFieldInputdataswizzleShift))
}

const (
	RegisterCtrlFieldDotclkmodeShift = 17
	RegisterCtrlFieldDotclkmodeMask  = 0x20000
)

// GetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlType) GetDotclkmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDotclkmodeMask) != 0
}

// SetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlType) SetDotclkmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDotclkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDotclkmodeMask)
	}
}

const (
	RegisterCtrlFieldBypasscountShift = 19
	RegisterCtrlFieldBypasscountMask  = 0x80000
)

// GetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlType) GetBypasscount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldBypasscountMask) != 0
}

// SetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlType) SetBypasscount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldBypasscountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldBypasscountMask)
	}
}

const (
	RegisterCtrlFieldShiftnumbitsShift = 21
	RegisterCtrlFieldShiftnumbitsMask  = 0x3e00000
)

// GetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlType) GetShiftnumbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldShiftnumbitsMask) >> RegisterCtrlFieldShiftnumbitsShift)
}

// SetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlType) SetShiftnumbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldShiftnumbitsMask)|(uint32(value)<<RegisterCtrlFieldShiftnumbitsShift))
}

type RegisterCtrlFieldData_shift_dirEnumType bool

const (
	// RegisterCtrlFieldDatashiftdirEnumTxdata_shift_left Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.
	RegisterCtrlFieldDatashiftdirEnumTxdata_shift_left RegisterCtrlFieldData_shift_dirEnumType = false

	// RegisterCtrlFieldDatashiftdirEnumTxdata_shift_right Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.
	RegisterCtrlFieldDatashiftdirEnumTxdata_shift_right RegisterCtrlFieldData_shift_dirEnumType = true

	RegisterCtrlFieldDatashiftdirShift = 26
	RegisterCtrlFieldDatashiftdirMask  = 0x4000000
)

// GetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlType) GetDatashiftdir() RegisterCtrlFieldData_shift_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDatashiftdirMask) != 0
}

// SetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlType) SetDatashiftdir(value RegisterCtrlFieldData_shift_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDatashiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDatashiftdirMask)
	}
}

const (
	RegisterCtrlFieldClkgateShift = 30
	RegisterCtrlFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkgateMask)
	}
}

const (
	RegisterCtrlFieldSftrstShift = 31
	RegisterCtrlFieldSftrstMask  = 0x80000000
)

// GetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSftrstMask) != 0
}

// SetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSftrstMask)
	}
}

// RegisterCtrlsetType LCDIF General Control Register
type RegisterCtrlsetType uint32

func (r *RegisterCtrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlsetFieldRunShift = 0
	RegisterCtrlsetFieldRunMask  = 0x1
)

// GetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlsetType) GetRun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRunMask) != 0
}

// SetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlsetType) SetRun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldRunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldRunMask)
	}
}

type RegisterCtrlsetFieldData_format_24_bitEnumType bool

const (
	// RegisterCtrlsetFieldDataformat24bitEnumAll_24_bits_valid Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.
	RegisterCtrlsetFieldDataformat24bitEnumAll_24_bits_valid RegisterCtrlsetFieldData_format_24_bitEnumType = false

	// RegisterCtrlsetFieldDataformat24bitEnumDrop_upper_2_bits_per_byte Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.
	RegisterCtrlsetFieldDataformat24bitEnumDrop_upper_2_bits_per_byte RegisterCtrlsetFieldData_format_24_bitEnumType = true

	RegisterCtrlsetFieldDataformat24bitShift = 1
	RegisterCtrlsetFieldDataformat24bitMask  = 0x2
)

// GetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlsetType) GetDataformat24bit() RegisterCtrlsetFieldData_format_24_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDataformat24bitMask) != 0
}

// SetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlsetType) SetDataformat24bit(value RegisterCtrlsetFieldData_format_24_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDataformat24bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDataformat24bitMask)
	}
}

type RegisterCtrlsetFieldData_format_18_bitEnumType bool

const (
	// RegisterCtrlsetFieldDataformat18bitEnumLower_18_bits_valid Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.
	RegisterCtrlsetFieldDataformat18bitEnumLower_18_bits_valid RegisterCtrlsetFieldData_format_18_bitEnumType = false

	// RegisterCtrlsetFieldDataformat18bitEnumUpper_18_bits_valid Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.
	RegisterCtrlsetFieldDataformat18bitEnumUpper_18_bits_valid RegisterCtrlsetFieldData_format_18_bitEnumType = true

	RegisterCtrlsetFieldDataformat18bitShift = 2
	RegisterCtrlsetFieldDataformat18bitMask  = 0x4
)

// GetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlsetType) GetDataformat18bit() RegisterCtrlsetFieldData_format_18_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDataformat18bitMask) != 0
}

// SetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlsetType) SetDataformat18bit(value RegisterCtrlsetFieldData_format_18_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDataformat18bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDataformat18bitMask)
	}
}

const (
	RegisterCtrlsetFieldDataformat16bitShift = 3
	RegisterCtrlsetFieldDataformat16bitMask  = 0x8
)

// GetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlsetType) GetDataformat16bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDataformat16bitMask) != 0
}

// SetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlsetType) SetDataformat16bit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDataformat16bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDataformat16bitMask)
	}
}

const (
	RegisterCtrlsetFieldMasterShift = 5
	RegisterCtrlsetFieldMasterMask  = 0x20
)

// GetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlsetType) GetMaster() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldMasterMask) != 0
}

// SetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlsetType) SetMaster(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldMasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldMasterMask)
	}
}

const (
	RegisterCtrlsetFieldEnablepxphandshakeShift = 6
	RegisterCtrlsetFieldEnablepxphandshakeMask  = 0x40
)

// GetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlsetType) GetEnablepxphandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnablepxphandshakeMask) != 0
}

// SetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlsetType) SetEnablepxphandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnablepxphandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnablepxphandshakeMask)
	}
}

type RegisterCtrlsetFieldWord_lengthEnumType uint8

const (
	// RegisterCtrlsetFieldWordlengthEnum16_bit Input data is 16 bits per pixel.
	RegisterCtrlsetFieldWordlengthEnum16_bit RegisterCtrlsetFieldWord_lengthEnumType = 0x0

	// RegisterCtrlsetFieldWordlengthEnum8_bit Input data is 8 bits wide.
	RegisterCtrlsetFieldWordlengthEnum8_bit RegisterCtrlsetFieldWord_lengthEnumType = 0x1

	// RegisterCtrlsetFieldWordlengthEnum18_bit Input data is 18 bits per pixel.
	RegisterCtrlsetFieldWordlengthEnum18_bit RegisterCtrlsetFieldWord_lengthEnumType = 0x2

	// RegisterCtrlsetFieldWordlengthEnum24_bit Input data is 24 bits per pixel.
	RegisterCtrlsetFieldWordlengthEnum24_bit RegisterCtrlsetFieldWord_lengthEnumType = 0x3

	RegisterCtrlsetFieldWordlengthShift = 8
	RegisterCtrlsetFieldWordlengthMask  = 0x300
)

// GetWordlength Input data format.
func (r *RegisterCtrlsetType) GetWordlength() RegisterCtrlsetFieldWord_lengthEnumType {
	return RegisterCtrlsetFieldWord_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldWordlengthMask) >> RegisterCtrlsetFieldWordlengthShift)
}

// SetWordlength Input data format.
func (r *RegisterCtrlsetType) SetWordlength(value RegisterCtrlsetFieldWord_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldWordlengthMask)|(uint32(value)<<RegisterCtrlsetFieldWordlengthShift))
}

type RegisterCtrlsetFieldLcd_databus_widthEnumType uint8

const (
	// RegisterCtrlsetFieldLcddatabuswidthEnum16_bit 16-bit data bus mode.
	RegisterCtrlsetFieldLcddatabuswidthEnum16_bit RegisterCtrlsetFieldLcd_databus_widthEnumType = 0x0

	// RegisterCtrlsetFieldLcddatabuswidthEnum8_bit 8-bit data bus mode.
	RegisterCtrlsetFieldLcddatabuswidthEnum8_bit RegisterCtrlsetFieldLcd_databus_widthEnumType = 0x1

	// RegisterCtrlsetFieldLcddatabuswidthEnum18_bit 18-bit data bus mode.
	RegisterCtrlsetFieldLcddatabuswidthEnum18_bit RegisterCtrlsetFieldLcd_databus_widthEnumType = 0x2

	// RegisterCtrlsetFieldLcddatabuswidthEnum24_bit 24-bit data bus mode.
	RegisterCtrlsetFieldLcddatabuswidthEnum24_bit RegisterCtrlsetFieldLcd_databus_widthEnumType = 0x3

	RegisterCtrlsetFieldLcddatabuswidthShift = 10
	RegisterCtrlsetFieldLcddatabuswidthMask  = 0xc00
)

// GetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlsetType) GetLcddatabuswidth() RegisterCtrlsetFieldLcd_databus_widthEnumType {
	return RegisterCtrlsetFieldLcd_databus_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldLcddatabuswidthMask) >> RegisterCtrlsetFieldLcddatabuswidthShift)
}

// SetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlsetType) SetLcddatabuswidth(value RegisterCtrlsetFieldLcd_databus_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldLcddatabuswidthMask)|(uint32(value)<<RegisterCtrlsetFieldLcddatabuswidthShift))
}

type RegisterCtrlsetFieldCsc_data_swizzleEnumType uint8

const (
	// RegisterCtrlsetFieldCscdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlsetFieldCscdataswizzleEnumNo_swap RegisterCtrlsetFieldCsc_data_swizzleEnumType = 0x0

	// RegisterCtrlsetFieldCscdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlsetFieldCscdataswizzleEnumBig_endian_swap RegisterCtrlsetFieldCsc_data_swizzleEnumType = 0x1

	// RegisterCtrlsetFieldCscdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlsetFieldCscdataswizzleEnumHwd_swap RegisterCtrlsetFieldCsc_data_swizzleEnumType = 0x2

	// RegisterCtrlsetFieldCscdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlsetFieldCscdataswizzleEnumHwd_byte_swap RegisterCtrlsetFieldCsc_data_swizzleEnumType = 0x3

	RegisterCtrlsetFieldCscdataswizzleShift = 12
	RegisterCtrlsetFieldCscdataswizzleMask  = 0x3000
)

// GetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlsetType) GetCscdataswizzle() RegisterCtrlsetFieldCsc_data_swizzleEnumType {
	return RegisterCtrlsetFieldCsc_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldCscdataswizzleMask) >> RegisterCtrlsetFieldCscdataswizzleShift)
}

// SetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlsetType) SetCscdataswizzle(value RegisterCtrlsetFieldCsc_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldCscdataswizzleMask)|(uint32(value)<<RegisterCtrlsetFieldCscdataswizzleShift))
}

type RegisterCtrlsetFieldInput_data_swizzleEnumType uint8

const (
	// RegisterCtrlsetFieldInputdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlsetFieldInputdataswizzleEnumNo_swap RegisterCtrlsetFieldInput_data_swizzleEnumType = 0x0

	// RegisterCtrlsetFieldInputdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlsetFieldInputdataswizzleEnumBig_endian_swap RegisterCtrlsetFieldInput_data_swizzleEnumType = 0x1

	// RegisterCtrlsetFieldInputdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlsetFieldInputdataswizzleEnumHwd_swap RegisterCtrlsetFieldInput_data_swizzleEnumType = 0x2

	// RegisterCtrlsetFieldInputdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlsetFieldInputdataswizzleEnumHwd_byte_swap RegisterCtrlsetFieldInput_data_swizzleEnumType = 0x3

	RegisterCtrlsetFieldInputdataswizzleShift = 14
	RegisterCtrlsetFieldInputdataswizzleMask  = 0xc000
)

// GetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlsetType) GetInputdataswizzle() RegisterCtrlsetFieldInput_data_swizzleEnumType {
	return RegisterCtrlsetFieldInput_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldInputdataswizzleMask) >> RegisterCtrlsetFieldInputdataswizzleShift)
}

// SetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlsetType) SetInputdataswizzle(value RegisterCtrlsetFieldInput_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldInputdataswizzleMask)|(uint32(value)<<RegisterCtrlsetFieldInputdataswizzleShift))
}

const (
	RegisterCtrlsetFieldDotclkmodeShift = 17
	RegisterCtrlsetFieldDotclkmodeMask  = 0x20000
)

// GetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlsetType) GetDotclkmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDotclkmodeMask) != 0
}

// SetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlsetType) SetDotclkmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDotclkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDotclkmodeMask)
	}
}

const (
	RegisterCtrlsetFieldBypasscountShift = 19
	RegisterCtrlsetFieldBypasscountMask  = 0x80000
)

// GetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlsetType) GetBypasscount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldBypasscountMask) != 0
}

// SetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlsetType) SetBypasscount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldBypasscountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldBypasscountMask)
	}
}

const (
	RegisterCtrlsetFieldShiftnumbitsShift = 21
	RegisterCtrlsetFieldShiftnumbitsMask  = 0x3e00000
)

// GetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlsetType) GetShiftnumbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldShiftnumbitsMask) >> RegisterCtrlsetFieldShiftnumbitsShift)
}

// SetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlsetType) SetShiftnumbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldShiftnumbitsMask)|(uint32(value)<<RegisterCtrlsetFieldShiftnumbitsShift))
}

type RegisterCtrlsetFieldData_shift_dirEnumType bool

const (
	// RegisterCtrlsetFieldDatashiftdirEnumTxdata_shift_left Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.
	RegisterCtrlsetFieldDatashiftdirEnumTxdata_shift_left RegisterCtrlsetFieldData_shift_dirEnumType = false

	// RegisterCtrlsetFieldDatashiftdirEnumTxdata_shift_right Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.
	RegisterCtrlsetFieldDatashiftdirEnumTxdata_shift_right RegisterCtrlsetFieldData_shift_dirEnumType = true

	RegisterCtrlsetFieldDatashiftdirShift = 26
	RegisterCtrlsetFieldDatashiftdirMask  = 0x4000000
)

// GetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlsetType) GetDatashiftdir() RegisterCtrlsetFieldData_shift_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDatashiftdirMask) != 0
}

// SetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlsetType) SetDatashiftdir(value RegisterCtrlsetFieldData_shift_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDatashiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDatashiftdirMask)
	}
}

const (
	RegisterCtrlsetFieldClkgateShift = 30
	RegisterCtrlsetFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlsetType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlsetType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldClkgateMask)
	}
}

const (
	RegisterCtrlsetFieldSftrstShift = 31
	RegisterCtrlsetFieldSftrstMask  = 0x80000000
)

// GetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlsetType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldSftrstMask) != 0
}

// SetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlsetType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldSftrstMask)
	}
}

// RegisterCtrlclrType LCDIF General Control Register
type RegisterCtrlclrType uint32

func (r *RegisterCtrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlclrFieldRunShift = 0
	RegisterCtrlclrFieldRunMask  = 0x1
)

// GetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlclrType) GetRun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRunMask) != 0
}

// SetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrlclrType) SetRun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldRunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldRunMask)
	}
}

type RegisterCtrlclrFieldData_format_24_bitEnumType bool

const (
	// RegisterCtrlclrFieldDataformat24bitEnumAll_24_bits_valid Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.
	RegisterCtrlclrFieldDataformat24bitEnumAll_24_bits_valid RegisterCtrlclrFieldData_format_24_bitEnumType = false

	// RegisterCtrlclrFieldDataformat24bitEnumDrop_upper_2_bits_per_byte Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.
	RegisterCtrlclrFieldDataformat24bitEnumDrop_upper_2_bits_per_byte RegisterCtrlclrFieldData_format_24_bitEnumType = true

	RegisterCtrlclrFieldDataformat24bitShift = 1
	RegisterCtrlclrFieldDataformat24bitMask  = 0x2
)

// GetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlclrType) GetDataformat24bit() RegisterCtrlclrFieldData_format_24_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDataformat24bitMask) != 0
}

// SetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrlclrType) SetDataformat24bit(value RegisterCtrlclrFieldData_format_24_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDataformat24bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDataformat24bitMask)
	}
}

type RegisterCtrlclrFieldData_format_18_bitEnumType bool

const (
	// RegisterCtrlclrFieldDataformat18bitEnumLower_18_bits_valid Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.
	RegisterCtrlclrFieldDataformat18bitEnumLower_18_bits_valid RegisterCtrlclrFieldData_format_18_bitEnumType = false

	// RegisterCtrlclrFieldDataformat18bitEnumUpper_18_bits_valid Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.
	RegisterCtrlclrFieldDataformat18bitEnumUpper_18_bits_valid RegisterCtrlclrFieldData_format_18_bitEnumType = true

	RegisterCtrlclrFieldDataformat18bitShift = 2
	RegisterCtrlclrFieldDataformat18bitMask  = 0x4
)

// GetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlclrType) GetDataformat18bit() RegisterCtrlclrFieldData_format_18_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDataformat18bitMask) != 0
}

// SetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrlclrType) SetDataformat18bit(value RegisterCtrlclrFieldData_format_18_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDataformat18bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDataformat18bitMask)
	}
}

const (
	RegisterCtrlclrFieldDataformat16bitShift = 3
	RegisterCtrlclrFieldDataformat16bitMask  = 0x8
)

// GetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlclrType) GetDataformat16bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDataformat16bitMask) != 0
}

// SetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrlclrType) SetDataformat16bit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDataformat16bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDataformat16bitMask)
	}
}

const (
	RegisterCtrlclrFieldMasterShift = 5
	RegisterCtrlclrFieldMasterMask  = 0x20
)

// GetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlclrType) GetMaster() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldMasterMask) != 0
}

// SetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrlclrType) SetMaster(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldMasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldMasterMask)
	}
}

const (
	RegisterCtrlclrFieldEnablepxphandshakeShift = 6
	RegisterCtrlclrFieldEnablepxphandshakeMask  = 0x40
)

// GetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlclrType) GetEnablepxphandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnablepxphandshakeMask) != 0
}

// SetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrlclrType) SetEnablepxphandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnablepxphandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnablepxphandshakeMask)
	}
}

type RegisterCtrlclrFieldWord_lengthEnumType uint8

const (
	// RegisterCtrlclrFieldWordlengthEnum16_bit Input data is 16 bits per pixel.
	RegisterCtrlclrFieldWordlengthEnum16_bit RegisterCtrlclrFieldWord_lengthEnumType = 0x0

	// RegisterCtrlclrFieldWordlengthEnum8_bit Input data is 8 bits wide.
	RegisterCtrlclrFieldWordlengthEnum8_bit RegisterCtrlclrFieldWord_lengthEnumType = 0x1

	// RegisterCtrlclrFieldWordlengthEnum18_bit Input data is 18 bits per pixel.
	RegisterCtrlclrFieldWordlengthEnum18_bit RegisterCtrlclrFieldWord_lengthEnumType = 0x2

	// RegisterCtrlclrFieldWordlengthEnum24_bit Input data is 24 bits per pixel.
	RegisterCtrlclrFieldWordlengthEnum24_bit RegisterCtrlclrFieldWord_lengthEnumType = 0x3

	RegisterCtrlclrFieldWordlengthShift = 8
	RegisterCtrlclrFieldWordlengthMask  = 0x300
)

// GetWordlength Input data format.
func (r *RegisterCtrlclrType) GetWordlength() RegisterCtrlclrFieldWord_lengthEnumType {
	return RegisterCtrlclrFieldWord_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldWordlengthMask) >> RegisterCtrlclrFieldWordlengthShift)
}

// SetWordlength Input data format.
func (r *RegisterCtrlclrType) SetWordlength(value RegisterCtrlclrFieldWord_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldWordlengthMask)|(uint32(value)<<RegisterCtrlclrFieldWordlengthShift))
}

type RegisterCtrlclrFieldLcd_databus_widthEnumType uint8

const (
	// RegisterCtrlclrFieldLcddatabuswidthEnum16_bit 16-bit data bus mode.
	RegisterCtrlclrFieldLcddatabuswidthEnum16_bit RegisterCtrlclrFieldLcd_databus_widthEnumType = 0x0

	// RegisterCtrlclrFieldLcddatabuswidthEnum8_bit 8-bit data bus mode.
	RegisterCtrlclrFieldLcddatabuswidthEnum8_bit RegisterCtrlclrFieldLcd_databus_widthEnumType = 0x1

	// RegisterCtrlclrFieldLcddatabuswidthEnum18_bit 18-bit data bus mode.
	RegisterCtrlclrFieldLcddatabuswidthEnum18_bit RegisterCtrlclrFieldLcd_databus_widthEnumType = 0x2

	// RegisterCtrlclrFieldLcddatabuswidthEnum24_bit 24-bit data bus mode.
	RegisterCtrlclrFieldLcddatabuswidthEnum24_bit RegisterCtrlclrFieldLcd_databus_widthEnumType = 0x3

	RegisterCtrlclrFieldLcddatabuswidthShift = 10
	RegisterCtrlclrFieldLcddatabuswidthMask  = 0xc00
)

// GetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlclrType) GetLcddatabuswidth() RegisterCtrlclrFieldLcd_databus_widthEnumType {
	return RegisterCtrlclrFieldLcd_databus_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldLcddatabuswidthMask) >> RegisterCtrlclrFieldLcddatabuswidthShift)
}

// SetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrlclrType) SetLcddatabuswidth(value RegisterCtrlclrFieldLcd_databus_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldLcddatabuswidthMask)|(uint32(value)<<RegisterCtrlclrFieldLcddatabuswidthShift))
}

type RegisterCtrlclrFieldCsc_data_swizzleEnumType uint8

const (
	// RegisterCtrlclrFieldCscdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlclrFieldCscdataswizzleEnumNo_swap RegisterCtrlclrFieldCsc_data_swizzleEnumType = 0x0

	// RegisterCtrlclrFieldCscdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlclrFieldCscdataswizzleEnumBig_endian_swap RegisterCtrlclrFieldCsc_data_swizzleEnumType = 0x1

	// RegisterCtrlclrFieldCscdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlclrFieldCscdataswizzleEnumHwd_swap RegisterCtrlclrFieldCsc_data_swizzleEnumType = 0x2

	// RegisterCtrlclrFieldCscdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlclrFieldCscdataswizzleEnumHwd_byte_swap RegisterCtrlclrFieldCsc_data_swizzleEnumType = 0x3

	RegisterCtrlclrFieldCscdataswizzleShift = 12
	RegisterCtrlclrFieldCscdataswizzleMask  = 0x3000
)

// GetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlclrType) GetCscdataswizzle() RegisterCtrlclrFieldCsc_data_swizzleEnumType {
	return RegisterCtrlclrFieldCsc_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldCscdataswizzleMask) >> RegisterCtrlclrFieldCscdataswizzleShift)
}

// SetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrlclrType) SetCscdataswizzle(value RegisterCtrlclrFieldCsc_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldCscdataswizzleMask)|(uint32(value)<<RegisterCtrlclrFieldCscdataswizzleShift))
}

type RegisterCtrlclrFieldInput_data_swizzleEnumType uint8

const (
	// RegisterCtrlclrFieldInputdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrlclrFieldInputdataswizzleEnumNo_swap RegisterCtrlclrFieldInput_data_swizzleEnumType = 0x0

	// RegisterCtrlclrFieldInputdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrlclrFieldInputdataswizzleEnumBig_endian_swap RegisterCtrlclrFieldInput_data_swizzleEnumType = 0x1

	// RegisterCtrlclrFieldInputdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrlclrFieldInputdataswizzleEnumHwd_swap RegisterCtrlclrFieldInput_data_swizzleEnumType = 0x2

	// RegisterCtrlclrFieldInputdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrlclrFieldInputdataswizzleEnumHwd_byte_swap RegisterCtrlclrFieldInput_data_swizzleEnumType = 0x3

	RegisterCtrlclrFieldInputdataswizzleShift = 14
	RegisterCtrlclrFieldInputdataswizzleMask  = 0xc000
)

// GetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlclrType) GetInputdataswizzle() RegisterCtrlclrFieldInput_data_swizzleEnumType {
	return RegisterCtrlclrFieldInput_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldInputdataswizzleMask) >> RegisterCtrlclrFieldInputdataswizzleShift)
}

// SetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrlclrType) SetInputdataswizzle(value RegisterCtrlclrFieldInput_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldInputdataswizzleMask)|(uint32(value)<<RegisterCtrlclrFieldInputdataswizzleShift))
}

const (
	RegisterCtrlclrFieldDotclkmodeShift = 17
	RegisterCtrlclrFieldDotclkmodeMask  = 0x20000
)

// GetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlclrType) GetDotclkmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDotclkmodeMask) != 0
}

// SetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrlclrType) SetDotclkmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDotclkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDotclkmodeMask)
	}
}

const (
	RegisterCtrlclrFieldBypasscountShift = 19
	RegisterCtrlclrFieldBypasscountMask  = 0x80000
)

// GetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlclrType) GetBypasscount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldBypasscountMask) != 0
}

// SetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrlclrType) SetBypasscount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldBypasscountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldBypasscountMask)
	}
}

const (
	RegisterCtrlclrFieldShiftnumbitsShift = 21
	RegisterCtrlclrFieldShiftnumbitsMask  = 0x3e00000
)

// GetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlclrType) GetShiftnumbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldShiftnumbitsMask) >> RegisterCtrlclrFieldShiftnumbitsShift)
}

// SetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrlclrType) SetShiftnumbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldShiftnumbitsMask)|(uint32(value)<<RegisterCtrlclrFieldShiftnumbitsShift))
}

type RegisterCtrlclrFieldData_shift_dirEnumType bool

const (
	// RegisterCtrlclrFieldDatashiftdirEnumTxdata_shift_left Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.
	RegisterCtrlclrFieldDatashiftdirEnumTxdata_shift_left RegisterCtrlclrFieldData_shift_dirEnumType = false

	// RegisterCtrlclrFieldDatashiftdirEnumTxdata_shift_right Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.
	RegisterCtrlclrFieldDatashiftdirEnumTxdata_shift_right RegisterCtrlclrFieldData_shift_dirEnumType = true

	RegisterCtrlclrFieldDatashiftdirShift = 26
	RegisterCtrlclrFieldDatashiftdirMask  = 0x4000000
)

// GetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlclrType) GetDatashiftdir() RegisterCtrlclrFieldData_shift_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDatashiftdirMask) != 0
}

// SetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrlclrType) SetDatashiftdir(value RegisterCtrlclrFieldData_shift_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDatashiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDatashiftdirMask)
	}
}

const (
	RegisterCtrlclrFieldClkgateShift = 30
	RegisterCtrlclrFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlclrType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlclrType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldClkgateMask)
	}
}

const (
	RegisterCtrlclrFieldSftrstShift = 31
	RegisterCtrlclrFieldSftrstMask  = 0x80000000
)

// GetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlclrType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldSftrstMask) != 0
}

// SetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrlclrType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldSftrstMask)
	}
}

// RegisterCtrltogType LCDIF General Control Register
type RegisterCtrltogType uint32

func (r *RegisterCtrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrltogFieldRunShift = 0
	RegisterCtrltogFieldRunMask  = 0x1
)

// GetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrltogType) GetRun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRunMask) != 0
}

// SetRun When this bit is set by software, the LCDIF will begin transferring data between the SoC and the display
func (r *RegisterCtrltogType) SetRun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldRunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldRunMask)
	}
}

type RegisterCtrltogFieldData_format_24_bitEnumType bool

const (
	// RegisterCtrltogFieldDataformat24bitEnumAll_24_bits_valid Data input to the block is in 24 bpp format, such that all RGB 888 data is contained in 24 bits.
	RegisterCtrltogFieldDataformat24bitEnumAll_24_bits_valid RegisterCtrltogFieldData_format_24_bitEnumType = false

	// RegisterCtrltogFieldDataformat24bitEnumDrop_upper_2_bits_per_byte Data input to the block is actually RGB 18 bpp, but there is 1 color per byte, hence the upper 2 bits in each byte do not contain any useful data, and should be dropped.
	RegisterCtrltogFieldDataformat24bitEnumDrop_upper_2_bits_per_byte RegisterCtrltogFieldData_format_24_bitEnumType = true

	RegisterCtrltogFieldDataformat24bitShift = 1
	RegisterCtrltogFieldDataformat24bitMask  = 0x2
)

// GetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrltogType) GetDataformat24bit() RegisterCtrltogFieldData_format_24_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDataformat24bitMask) != 0
}

// SetDataformat24bit Used only when WORD_LENGTH = 3, i
func (r *RegisterCtrltogType) SetDataformat24bit(value RegisterCtrltogFieldData_format_24_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDataformat24bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDataformat24bitMask)
	}
}

type RegisterCtrltogFieldData_format_18_bitEnumType bool

const (
	// RegisterCtrltogFieldDataformat18bitEnumLower_18_bits_valid Data input to the block is in 18 bpp format, such that lower 18 bits contain RGB 666 and upper 14 bits do not contain any useful data.
	RegisterCtrltogFieldDataformat18bitEnumLower_18_bits_valid RegisterCtrltogFieldData_format_18_bitEnumType = false

	// RegisterCtrltogFieldDataformat18bitEnumUpper_18_bits_valid Data input to the block is in 18 bpp format, such that upper 18 bits contain RGB 666 and lower 14 bits do not contain any useful data.
	RegisterCtrltogFieldDataformat18bitEnumUpper_18_bits_valid RegisterCtrltogFieldData_format_18_bitEnumType = true

	RegisterCtrltogFieldDataformat18bitShift = 2
	RegisterCtrltogFieldDataformat18bitMask  = 0x4
)

// GetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrltogType) GetDataformat18bit() RegisterCtrltogFieldData_format_18_bitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDataformat18bitMask) != 0
}

// SetDataformat18bit Used only when WORD_LENGTH = 2, i.e. 18-bit.
func (r *RegisterCtrltogType) SetDataformat18bit(value RegisterCtrltogFieldData_format_18_bitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDataformat18bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDataformat18bitMask)
	}
}

const (
	RegisterCtrltogFieldDataformat16bitShift = 3
	RegisterCtrltogFieldDataformat16bitMask  = 0x8
)

// GetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrltogType) GetDataformat16bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDataformat16bitMask) != 0
}

// SetDataformat16bit When this bit is 1 and WORD_LENGTH = 0, it implies that the 16-bit data is in ARGB555 format
func (r *RegisterCtrltogType) SetDataformat16bit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDataformat16bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDataformat16bitMask)
	}
}

const (
	RegisterCtrltogFieldMasterShift = 5
	RegisterCtrltogFieldMasterMask  = 0x20
)

// GetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrltogType) GetMaster() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldMasterMask) != 0
}

// SetMaster Set this bit to make the LCDIF act as a bus master
func (r *RegisterCtrltogType) SetMaster(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldMasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldMasterMask)
	}
}

const (
	RegisterCtrltogFieldEnablepxphandshakeShift = 6
	RegisterCtrltogFieldEnablepxphandshakeMask  = 0x40
)

// GetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrltogType) GetEnablepxphandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnablepxphandshakeMask) != 0
}

// SetEnablepxphandshake If this bit is set and LCDIF_MASTER bit is set, the LCDIF will act as bus master and the handshake mechanism between LCDIF and PXP will be turned on
func (r *RegisterCtrltogType) SetEnablepxphandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnablepxphandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnablepxphandshakeMask)
	}
}

type RegisterCtrltogFieldWord_lengthEnumType uint8

const (
	// RegisterCtrltogFieldWordlengthEnum16_bit Input data is 16 bits per pixel.
	RegisterCtrltogFieldWordlengthEnum16_bit RegisterCtrltogFieldWord_lengthEnumType = 0x0

	// RegisterCtrltogFieldWordlengthEnum8_bit Input data is 8 bits wide.
	RegisterCtrltogFieldWordlengthEnum8_bit RegisterCtrltogFieldWord_lengthEnumType = 0x1

	// RegisterCtrltogFieldWordlengthEnum18_bit Input data is 18 bits per pixel.
	RegisterCtrltogFieldWordlengthEnum18_bit RegisterCtrltogFieldWord_lengthEnumType = 0x2

	// RegisterCtrltogFieldWordlengthEnum24_bit Input data is 24 bits per pixel.
	RegisterCtrltogFieldWordlengthEnum24_bit RegisterCtrltogFieldWord_lengthEnumType = 0x3

	RegisterCtrltogFieldWordlengthShift = 8
	RegisterCtrltogFieldWordlengthMask  = 0x300
)

// GetWordlength Input data format.
func (r *RegisterCtrltogType) GetWordlength() RegisterCtrltogFieldWord_lengthEnumType {
	return RegisterCtrltogFieldWord_lengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldWordlengthMask) >> RegisterCtrltogFieldWordlengthShift)
}

// SetWordlength Input data format.
func (r *RegisterCtrltogType) SetWordlength(value RegisterCtrltogFieldWord_lengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldWordlengthMask)|(uint32(value)<<RegisterCtrltogFieldWordlengthShift))
}

type RegisterCtrltogFieldLcd_databus_widthEnumType uint8

const (
	// RegisterCtrltogFieldLcddatabuswidthEnum16_bit 16-bit data bus mode.
	RegisterCtrltogFieldLcddatabuswidthEnum16_bit RegisterCtrltogFieldLcd_databus_widthEnumType = 0x0

	// RegisterCtrltogFieldLcddatabuswidthEnum8_bit 8-bit data bus mode.
	RegisterCtrltogFieldLcddatabuswidthEnum8_bit RegisterCtrltogFieldLcd_databus_widthEnumType = 0x1

	// RegisterCtrltogFieldLcddatabuswidthEnum18_bit 18-bit data bus mode.
	RegisterCtrltogFieldLcddatabuswidthEnum18_bit RegisterCtrltogFieldLcd_databus_widthEnumType = 0x2

	// RegisterCtrltogFieldLcddatabuswidthEnum24_bit 24-bit data bus mode.
	RegisterCtrltogFieldLcddatabuswidthEnum24_bit RegisterCtrltogFieldLcd_databus_widthEnumType = 0x3

	RegisterCtrltogFieldLcddatabuswidthShift = 10
	RegisterCtrltogFieldLcddatabuswidthMask  = 0xc00
)

// GetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrltogType) GetLcddatabuswidth() RegisterCtrltogFieldLcd_databus_widthEnumType {
	return RegisterCtrltogFieldLcd_databus_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldLcddatabuswidthMask) >> RegisterCtrltogFieldLcddatabuswidthShift)
}

// SetLcddatabuswidth LCD Data bus transfer width.
func (r *RegisterCtrltogType) SetLcddatabuswidth(value RegisterCtrltogFieldLcd_databus_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldLcddatabuswidthMask)|(uint32(value)<<RegisterCtrltogFieldLcddatabuswidthShift))
}

type RegisterCtrltogFieldCsc_data_swizzleEnumType uint8

const (
	// RegisterCtrltogFieldCscdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrltogFieldCscdataswizzleEnumNo_swap RegisterCtrltogFieldCsc_data_swizzleEnumType = 0x0

	// RegisterCtrltogFieldCscdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrltogFieldCscdataswizzleEnumBig_endian_swap RegisterCtrltogFieldCsc_data_swizzleEnumType = 0x1

	// RegisterCtrltogFieldCscdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrltogFieldCscdataswizzleEnumHwd_swap RegisterCtrltogFieldCsc_data_swizzleEnumType = 0x2

	// RegisterCtrltogFieldCscdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrltogFieldCscdataswizzleEnumHwd_byte_swap RegisterCtrltogFieldCsc_data_swizzleEnumType = 0x3

	RegisterCtrltogFieldCscdataswizzleShift = 12
	RegisterCtrltogFieldCscdataswizzleMask  = 0x3000
)

// GetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrltogType) GetCscdataswizzle() RegisterCtrltogFieldCsc_data_swizzleEnumType {
	return RegisterCtrltogFieldCsc_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldCscdataswizzleMask) >> RegisterCtrltogFieldCscdataswizzleShift)
}

// SetCscdataswizzle This field specifies how to swap the bytes after the data has been converted into an internal representation of 24 bits per pixel and before it is transmitted over the LCD interface bus
func (r *RegisterCtrltogType) SetCscdataswizzle(value RegisterCtrltogFieldCsc_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldCscdataswizzleMask)|(uint32(value)<<RegisterCtrltogFieldCscdataswizzleShift))
}

type RegisterCtrltogFieldInput_data_swizzleEnumType uint8

const (
	// RegisterCtrltogFieldInputdataswizzleEnumNo_swap No byte swapping.(Little endian)
	RegisterCtrltogFieldInputdataswizzleEnumNo_swap RegisterCtrltogFieldInput_data_swizzleEnumType = 0x0

	// RegisterCtrltogFieldInputdataswizzleEnumBig_endian_swap Big Endian swap (swap bytes 0,3 and 1,2).
	RegisterCtrltogFieldInputdataswizzleEnumBig_endian_swap RegisterCtrltogFieldInput_data_swizzleEnumType = 0x1

	// RegisterCtrltogFieldInputdataswizzleEnumHwd_swap Swap half-words.
	RegisterCtrltogFieldInputdataswizzleEnumHwd_swap RegisterCtrltogFieldInput_data_swizzleEnumType = 0x2

	// RegisterCtrltogFieldInputdataswizzleEnumHwd_byte_swap Swap bytes within each half-word.
	RegisterCtrltogFieldInputdataswizzleEnumHwd_byte_swap RegisterCtrltogFieldInput_data_swizzleEnumType = 0x3

	RegisterCtrltogFieldInputdataswizzleShift = 14
	RegisterCtrltogFieldInputdataswizzleMask  = 0xc000
)

// GetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrltogType) GetInputdataswizzle() RegisterCtrltogFieldInput_data_swizzleEnumType {
	return RegisterCtrltogFieldInput_data_swizzleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldInputdataswizzleMask) >> RegisterCtrltogFieldInputdataswizzleShift)
}

// SetInputdataswizzle This field specifies how to swap the bytes fetched by the bus master interface
func (r *RegisterCtrltogType) SetInputdataswizzle(value RegisterCtrltogFieldInput_data_swizzleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldInputdataswizzleMask)|(uint32(value)<<RegisterCtrltogFieldInputdataswizzleShift))
}

const (
	RegisterCtrltogFieldDotclkmodeShift = 17
	RegisterCtrltogFieldDotclkmodeMask  = 0x20000
)

// GetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrltogType) GetDotclkmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDotclkmodeMask) != 0
}

// SetDotclkmode Set this bit to 1 to make the hardware go into the DOTCLK mode, i
func (r *RegisterCtrltogType) SetDotclkmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDotclkmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDotclkmodeMask)
	}
}

const (
	RegisterCtrltogFieldBypasscountShift = 19
	RegisterCtrltogFieldBypasscountMask  = 0x80000
)

// GetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrltogType) GetBypasscount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldBypasscountMask) != 0
}

// SetBypasscount When this bit is 0, it means that LCDIF will stop the block operation and turn off the RUN bit after the amount of data indicated by the LCDIF_TRANSFER_COUNT register has been transferred out
func (r *RegisterCtrltogType) SetBypasscount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldBypasscountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldBypasscountMask)
	}
}

const (
	RegisterCtrltogFieldShiftnumbitsShift = 21
	RegisterCtrltogFieldShiftnumbitsMask  = 0x3e00000
)

// GetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrltogType) GetShiftnumbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldShiftnumbitsMask) >> RegisterCtrltogFieldShiftnumbitsShift)
}

// SetShiftnumbits The data to be transmitted is shifted left or right by this number of bits.
func (r *RegisterCtrltogType) SetShiftnumbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldShiftnumbitsMask)|(uint32(value)<<RegisterCtrltogFieldShiftnumbitsShift))
}

type RegisterCtrltogFieldData_shift_dirEnumType bool

const (
	// RegisterCtrltogFieldDatashiftdirEnumTxdata_shift_left Data to be transmitted is shifted LEFT by SHIFT_NUM_BITS bits.
	RegisterCtrltogFieldDatashiftdirEnumTxdata_shift_left RegisterCtrltogFieldData_shift_dirEnumType = false

	// RegisterCtrltogFieldDatashiftdirEnumTxdata_shift_right Data to be transmitted is shifted RIGHT by SHIFT_NUM_BITS bits.
	RegisterCtrltogFieldDatashiftdirEnumTxdata_shift_right RegisterCtrltogFieldData_shift_dirEnumType = true

	RegisterCtrltogFieldDatashiftdirShift = 26
	RegisterCtrltogFieldDatashiftdirMask  = 0x4000000
)

// GetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrltogType) GetDatashiftdir() RegisterCtrltogFieldData_shift_dirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDatashiftdirMask) != 0
}

// SetDatashiftdir Use this bit to determine the direction of shift of transmit data.
func (r *RegisterCtrltogType) SetDatashiftdir(value RegisterCtrltogFieldData_shift_dirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDatashiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDatashiftdirMask)
	}
}

const (
	RegisterCtrltogFieldClkgateShift = 30
	RegisterCtrltogFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrltogType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrltogType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldClkgateMask)
	}
}

const (
	RegisterCtrltogFieldSftrstShift = 31
	RegisterCtrltogFieldSftrstMask  = 0x80000000
)

// GetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrltogType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldSftrstMask) != 0
}

// SetSftrst This bit must be set to zero to enable normal operation of the LCDIF
func (r *RegisterCtrltogType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldSftrstMask)
	}
}

// RegisterCtrl1Type LCDIF General Control1 Register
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

type RegisterCtrl1FieldVsync_edge_irqEnumType bool

const (
	// RegisterCtrl1FieldVsyncedgeirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1FieldVsyncedgeirqEnumNo_request RegisterCtrl1FieldVsync_edge_irqEnumType = false

	// RegisterCtrl1FieldVsyncedgeirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1FieldVsyncedgeirqEnumRequest RegisterCtrl1FieldVsync_edge_irqEnumType = true

	RegisterCtrl1FieldVsyncedgeirqShift = 8
	RegisterCtrl1FieldVsyncedgeirqMask  = 0x100
)

// GetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) GetVsyncedgeirq() RegisterCtrl1FieldVsync_edge_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldVsyncedgeirqMask) != 0
}

// SetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) SetVsyncedgeirq(value RegisterCtrl1FieldVsync_edge_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldVsyncedgeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldVsyncedgeirqMask)
	}
}

type RegisterCtrl1FieldCur_frame_done_irqEnumType bool

const (
	// RegisterCtrl1FieldCurframedoneirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1FieldCurframedoneirqEnumNo_request RegisterCtrl1FieldCur_frame_done_irqEnumType = false

	// RegisterCtrl1FieldCurframedoneirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1FieldCurframedoneirqEnumRequest RegisterCtrl1FieldCur_frame_done_irqEnumType = true

	RegisterCtrl1FieldCurframedoneirqShift = 9
	RegisterCtrl1FieldCurframedoneirqMask  = 0x200
)

// GetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) GetCurframedoneirq() RegisterCtrl1FieldCur_frame_done_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCurframedoneirqMask) != 0
}

// SetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) SetCurframedoneirq(value RegisterCtrl1FieldCur_frame_done_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldCurframedoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCurframedoneirqMask)
	}
}

type RegisterCtrl1FieldUnderflow_irqEnumType bool

const (
	// RegisterCtrl1FieldUnderflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1FieldUnderflowirqEnumNo_request RegisterCtrl1FieldUnderflow_irqEnumType = false

	// RegisterCtrl1FieldUnderflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1FieldUnderflowirqEnumRequest RegisterCtrl1FieldUnderflow_irqEnumType = true

	RegisterCtrl1FieldUnderflowirqShift = 10
	RegisterCtrl1FieldUnderflowirqMask  = 0x400
)

// GetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) GetUnderflowirq() RegisterCtrl1FieldUnderflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldUnderflowirqMask) != 0
}

// SetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) SetUnderflowirq(value RegisterCtrl1FieldUnderflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldUnderflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldUnderflowirqMask)
	}
}

type RegisterCtrl1FieldOverflow_irqEnumType bool

const (
	// RegisterCtrl1FieldOverflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1FieldOverflowirqEnumNo_request RegisterCtrl1FieldOverflow_irqEnumType = false

	// RegisterCtrl1FieldOverflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1FieldOverflowirqEnumRequest RegisterCtrl1FieldOverflow_irqEnumType = true

	RegisterCtrl1FieldOverflowirqShift = 11
	RegisterCtrl1FieldOverflowirqMask  = 0x800
)

// GetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) GetOverflowirq() RegisterCtrl1FieldOverflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldOverflowirqMask) != 0
}

// SetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) SetOverflowirq(value RegisterCtrl1FieldOverflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldOverflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldOverflowirqMask)
	}
}

const (
	RegisterCtrl1FieldVsyncedgeirqenShift = 12
	RegisterCtrl1FieldVsyncedgeirqenMask  = 0x1000
)

// GetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1Type) GetVsyncedgeirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldVsyncedgeirqenMask) != 0
}

// SetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1Type) SetVsyncedgeirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldVsyncedgeirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldVsyncedgeirqenMask)
	}
}

const (
	RegisterCtrl1FieldCurframedoneirqenShift = 13
	RegisterCtrl1FieldCurframedoneirqenMask  = 0x2000
)

// GetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1Type) GetCurframedoneirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCurframedoneirqenMask) != 0
}

// SetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1Type) SetCurframedoneirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldCurframedoneirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCurframedoneirqenMask)
	}
}

const (
	RegisterCtrl1FieldUnderflowirqenShift = 14
	RegisterCtrl1FieldUnderflowirqenMask  = 0x4000
)

// GetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1Type) GetUnderflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldUnderflowirqenMask) != 0
}

// SetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1Type) SetUnderflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldUnderflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldUnderflowirqenMask)
	}
}

const (
	RegisterCtrl1FieldOverflowirqenShift = 15
	RegisterCtrl1FieldOverflowirqenMask  = 0x8000
)

// GetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1Type) GetOverflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldOverflowirqenMask) != 0
}

// SetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1Type) SetOverflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldOverflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldOverflowirqenMask)
	}
}

const (
	RegisterCtrl1FieldBytepackingformatShift = 16
	RegisterCtrl1FieldBytepackingformatMask  = 0xf0000
)

// GetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1Type) GetBytepackingformat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldBytepackingformatMask) >> RegisterCtrl1FieldBytepackingformatShift)
}

// SetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1Type) SetBytepackingformat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldBytepackingformatMask)|(uint32(value)<<RegisterCtrl1FieldBytepackingformatShift))
}

const (
	RegisterCtrl1FieldIrqonalternatefieldsShift = 20
	RegisterCtrl1FieldIrqonalternatefieldsMask  = 0x100000
)

// GetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1Type) GetIrqonalternatefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldIrqonalternatefieldsMask) != 0
}

// SetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1Type) SetIrqonalternatefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldIrqonalternatefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldIrqonalternatefieldsMask)
	}
}

const (
	RegisterCtrl1FieldFifoclearShift = 21
	RegisterCtrl1FieldFifoclearMask  = 0x200000
)

// GetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1Type) GetFifoclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldFifoclearMask) != 0
}

// SetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1Type) SetFifoclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldFifoclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldFifoclearMask)
	}
}

const (
	RegisterCtrl1FieldStartinterlacefromsecondfieldShift = 22
	RegisterCtrl1FieldStartinterlacefromsecondfieldMask  = 0x400000
)

// GetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1Type) GetStartinterlacefromsecondfield() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldStartinterlacefromsecondfieldMask) != 0
}

// SetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1Type) SetStartinterlacefromsecondfield(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldStartinterlacefromsecondfieldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldStartinterlacefromsecondfieldMask)
	}
}

const (
	RegisterCtrl1FieldInterlacefieldsShift = 23
	RegisterCtrl1FieldInterlacefieldsMask  = 0x800000
)

// GetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1Type) GetInterlacefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldInterlacefieldsMask) != 0
}

// SetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1Type) SetInterlacefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldInterlacefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldInterlacefieldsMask)
	}
}

const (
	RegisterCtrl1FieldRecoveronunderflowShift = 24
	RegisterCtrl1FieldRecoveronunderflowMask  = 0x1000000
)

// GetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1Type) GetRecoveronunderflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldRecoveronunderflowMask) != 0
}

// SetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1Type) SetRecoveronunderflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldRecoveronunderflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldRecoveronunderflowMask)
	}
}

type RegisterCtrl1FieldBm_error_irqEnumType bool

const (
	// RegisterCtrl1FieldBmerrorirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1FieldBmerrorirqEnumNo_request RegisterCtrl1FieldBm_error_irqEnumType = false

	// RegisterCtrl1FieldBmerrorirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1FieldBmerrorirqEnumRequest RegisterCtrl1FieldBm_error_irqEnumType = true

	RegisterCtrl1FieldBmerrorirqShift = 25
	RegisterCtrl1FieldBmerrorirqMask  = 0x2000000
)

// GetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) GetBmerrorirq() RegisterCtrl1FieldBm_error_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldBmerrorirqMask) != 0
}

// SetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1Type) SetBmerrorirq(value RegisterCtrl1FieldBm_error_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldBmerrorirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldBmerrorirqMask)
	}
}

const (
	RegisterCtrl1FieldBmerrorirqenShift = 26
	RegisterCtrl1FieldBmerrorirqenMask  = 0x4000000
)

// GetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1Type) GetBmerrorirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldBmerrorirqenMask) != 0
}

// SetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1Type) SetBmerrorirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldBmerrorirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldBmerrorirqenMask)
	}
}

const (
	RegisterCtrl1FieldCsoutselectShift = 30
	RegisterCtrl1FieldCsoutselectMask  = 0x40000000
)

// GetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1Type) GetCsoutselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldCsoutselectMask) != 0
}

// SetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1Type) SetCsoutselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldCsoutselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldCsoutselectMask)
	}
}

const (
	RegisterCtrl1FieldImagedataselectShift = 31
	RegisterCtrl1FieldImagedataselectMask  = 0x80000000
)

// GetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1Type) GetImagedataselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldImagedataselectMask) != 0
}

// SetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1Type) SetImagedataselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldImagedataselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldImagedataselectMask)
	}
}

// RegisterCtrl1setType LCDIF General Control1 Register
type RegisterCtrl1setType uint32

func (r *RegisterCtrl1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl1setFieldVsync_edge_irqEnumType bool

const (
	// RegisterCtrl1setFieldVsyncedgeirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1setFieldVsyncedgeirqEnumNo_request RegisterCtrl1setFieldVsync_edge_irqEnumType = false

	// RegisterCtrl1setFieldVsyncedgeirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1setFieldVsyncedgeirqEnumRequest RegisterCtrl1setFieldVsync_edge_irqEnumType = true

	RegisterCtrl1setFieldVsyncedgeirqShift = 8
	RegisterCtrl1setFieldVsyncedgeirqMask  = 0x100
)

// GetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) GetVsyncedgeirq() RegisterCtrl1setFieldVsync_edge_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldVsyncedgeirqMask) != 0
}

// SetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) SetVsyncedgeirq(value RegisterCtrl1setFieldVsync_edge_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldVsyncedgeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldVsyncedgeirqMask)
	}
}

type RegisterCtrl1setFieldCur_frame_done_irqEnumType bool

const (
	// RegisterCtrl1setFieldCurframedoneirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1setFieldCurframedoneirqEnumNo_request RegisterCtrl1setFieldCur_frame_done_irqEnumType = false

	// RegisterCtrl1setFieldCurframedoneirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1setFieldCurframedoneirqEnumRequest RegisterCtrl1setFieldCur_frame_done_irqEnumType = true

	RegisterCtrl1setFieldCurframedoneirqShift = 9
	RegisterCtrl1setFieldCurframedoneirqMask  = 0x200
)

// GetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) GetCurframedoneirq() RegisterCtrl1setFieldCur_frame_done_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldCurframedoneirqMask) != 0
}

// SetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) SetCurframedoneirq(value RegisterCtrl1setFieldCur_frame_done_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldCurframedoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldCurframedoneirqMask)
	}
}

type RegisterCtrl1setFieldUnderflow_irqEnumType bool

const (
	// RegisterCtrl1setFieldUnderflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1setFieldUnderflowirqEnumNo_request RegisterCtrl1setFieldUnderflow_irqEnumType = false

	// RegisterCtrl1setFieldUnderflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1setFieldUnderflowirqEnumRequest RegisterCtrl1setFieldUnderflow_irqEnumType = true

	RegisterCtrl1setFieldUnderflowirqShift = 10
	RegisterCtrl1setFieldUnderflowirqMask  = 0x400
)

// GetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) GetUnderflowirq() RegisterCtrl1setFieldUnderflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldUnderflowirqMask) != 0
}

// SetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) SetUnderflowirq(value RegisterCtrl1setFieldUnderflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldUnderflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldUnderflowirqMask)
	}
}

type RegisterCtrl1setFieldOverflow_irqEnumType bool

const (
	// RegisterCtrl1setFieldOverflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1setFieldOverflowirqEnumNo_request RegisterCtrl1setFieldOverflow_irqEnumType = false

	// RegisterCtrl1setFieldOverflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1setFieldOverflowirqEnumRequest RegisterCtrl1setFieldOverflow_irqEnumType = true

	RegisterCtrl1setFieldOverflowirqShift = 11
	RegisterCtrl1setFieldOverflowirqMask  = 0x800
)

// GetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) GetOverflowirq() RegisterCtrl1setFieldOverflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldOverflowirqMask) != 0
}

// SetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) SetOverflowirq(value RegisterCtrl1setFieldOverflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldOverflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldOverflowirqMask)
	}
}

const (
	RegisterCtrl1setFieldVsyncedgeirqenShift = 12
	RegisterCtrl1setFieldVsyncedgeirqenMask  = 0x1000
)

// GetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1setType) GetVsyncedgeirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldVsyncedgeirqenMask) != 0
}

// SetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1setType) SetVsyncedgeirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldVsyncedgeirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldVsyncedgeirqenMask)
	}
}

const (
	RegisterCtrl1setFieldCurframedoneirqenShift = 13
	RegisterCtrl1setFieldCurframedoneirqenMask  = 0x2000
)

// GetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1setType) GetCurframedoneirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldCurframedoneirqenMask) != 0
}

// SetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1setType) SetCurframedoneirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldCurframedoneirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldCurframedoneirqenMask)
	}
}

const (
	RegisterCtrl1setFieldUnderflowirqenShift = 14
	RegisterCtrl1setFieldUnderflowirqenMask  = 0x4000
)

// GetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1setType) GetUnderflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldUnderflowirqenMask) != 0
}

// SetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1setType) SetUnderflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldUnderflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldUnderflowirqenMask)
	}
}

const (
	RegisterCtrl1setFieldOverflowirqenShift = 15
	RegisterCtrl1setFieldOverflowirqenMask  = 0x8000
)

// GetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1setType) GetOverflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldOverflowirqenMask) != 0
}

// SetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1setType) SetOverflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldOverflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldOverflowirqenMask)
	}
}

const (
	RegisterCtrl1setFieldBytepackingformatShift = 16
	RegisterCtrl1setFieldBytepackingformatMask  = 0xf0000
)

// GetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1setType) GetBytepackingformat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldBytepackingformatMask) >> RegisterCtrl1setFieldBytepackingformatShift)
}

// SetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1setType) SetBytepackingformat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldBytepackingformatMask)|(uint32(value)<<RegisterCtrl1setFieldBytepackingformatShift))
}

const (
	RegisterCtrl1setFieldIrqonalternatefieldsShift = 20
	RegisterCtrl1setFieldIrqonalternatefieldsMask  = 0x100000
)

// GetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1setType) GetIrqonalternatefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldIrqonalternatefieldsMask) != 0
}

// SetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1setType) SetIrqonalternatefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldIrqonalternatefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldIrqonalternatefieldsMask)
	}
}

const (
	RegisterCtrl1setFieldFifoclearShift = 21
	RegisterCtrl1setFieldFifoclearMask  = 0x200000
)

// GetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1setType) GetFifoclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldFifoclearMask) != 0
}

// SetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1setType) SetFifoclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldFifoclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldFifoclearMask)
	}
}

const (
	RegisterCtrl1setFieldStartinterlacefromsecondfieldShift = 22
	RegisterCtrl1setFieldStartinterlacefromsecondfieldMask  = 0x400000
)

// GetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1setType) GetStartinterlacefromsecondfield() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldStartinterlacefromsecondfieldMask) != 0
}

// SetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1setType) SetStartinterlacefromsecondfield(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldStartinterlacefromsecondfieldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldStartinterlacefromsecondfieldMask)
	}
}

const (
	RegisterCtrl1setFieldInterlacefieldsShift = 23
	RegisterCtrl1setFieldInterlacefieldsMask  = 0x800000
)

// GetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1setType) GetInterlacefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldInterlacefieldsMask) != 0
}

// SetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1setType) SetInterlacefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldInterlacefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldInterlacefieldsMask)
	}
}

const (
	RegisterCtrl1setFieldRecoveronunderflowShift = 24
	RegisterCtrl1setFieldRecoveronunderflowMask  = 0x1000000
)

// GetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1setType) GetRecoveronunderflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldRecoveronunderflowMask) != 0
}

// SetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1setType) SetRecoveronunderflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldRecoveronunderflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldRecoveronunderflowMask)
	}
}

type RegisterCtrl1setFieldBm_error_irqEnumType bool

const (
	// RegisterCtrl1setFieldBmerrorirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1setFieldBmerrorirqEnumNo_request RegisterCtrl1setFieldBm_error_irqEnumType = false

	// RegisterCtrl1setFieldBmerrorirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1setFieldBmerrorirqEnumRequest RegisterCtrl1setFieldBm_error_irqEnumType = true

	RegisterCtrl1setFieldBmerrorirqShift = 25
	RegisterCtrl1setFieldBmerrorirqMask  = 0x2000000
)

// GetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) GetBmerrorirq() RegisterCtrl1setFieldBm_error_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldBmerrorirqMask) != 0
}

// SetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1setType) SetBmerrorirq(value RegisterCtrl1setFieldBm_error_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldBmerrorirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldBmerrorirqMask)
	}
}

const (
	RegisterCtrl1setFieldBmerrorirqenShift = 26
	RegisterCtrl1setFieldBmerrorirqenMask  = 0x4000000
)

// GetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1setType) GetBmerrorirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldBmerrorirqenMask) != 0
}

// SetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1setType) SetBmerrorirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldBmerrorirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldBmerrorirqenMask)
	}
}

const (
	RegisterCtrl1setFieldCsoutselectShift = 30
	RegisterCtrl1setFieldCsoutselectMask  = 0x40000000
)

// GetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1setType) GetCsoutselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldCsoutselectMask) != 0
}

// SetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1setType) SetCsoutselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldCsoutselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldCsoutselectMask)
	}
}

const (
	RegisterCtrl1setFieldImagedataselectShift = 31
	RegisterCtrl1setFieldImagedataselectMask  = 0x80000000
)

// GetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1setType) GetImagedataselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1setFieldImagedataselectMask) != 0
}

// SetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1setType) SetImagedataselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1setFieldImagedataselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1setFieldImagedataselectMask)
	}
}

// RegisterCtrl1clrType LCDIF General Control1 Register
type RegisterCtrl1clrType uint32

func (r *RegisterCtrl1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl1clrFieldVsync_edge_irqEnumType bool

const (
	// RegisterCtrl1clrFieldVsyncedgeirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1clrFieldVsyncedgeirqEnumNo_request RegisterCtrl1clrFieldVsync_edge_irqEnumType = false

	// RegisterCtrl1clrFieldVsyncedgeirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1clrFieldVsyncedgeirqEnumRequest RegisterCtrl1clrFieldVsync_edge_irqEnumType = true

	RegisterCtrl1clrFieldVsyncedgeirqShift = 8
	RegisterCtrl1clrFieldVsyncedgeirqMask  = 0x100
)

// GetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) GetVsyncedgeirq() RegisterCtrl1clrFieldVsync_edge_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldVsyncedgeirqMask) != 0
}

// SetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) SetVsyncedgeirq(value RegisterCtrl1clrFieldVsync_edge_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldVsyncedgeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldVsyncedgeirqMask)
	}
}

type RegisterCtrl1clrFieldCur_frame_done_irqEnumType bool

const (
	// RegisterCtrl1clrFieldCurframedoneirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1clrFieldCurframedoneirqEnumNo_request RegisterCtrl1clrFieldCur_frame_done_irqEnumType = false

	// RegisterCtrl1clrFieldCurframedoneirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1clrFieldCurframedoneirqEnumRequest RegisterCtrl1clrFieldCur_frame_done_irqEnumType = true

	RegisterCtrl1clrFieldCurframedoneirqShift = 9
	RegisterCtrl1clrFieldCurframedoneirqMask  = 0x200
)

// GetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) GetCurframedoneirq() RegisterCtrl1clrFieldCur_frame_done_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldCurframedoneirqMask) != 0
}

// SetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) SetCurframedoneirq(value RegisterCtrl1clrFieldCur_frame_done_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldCurframedoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldCurframedoneirqMask)
	}
}

type RegisterCtrl1clrFieldUnderflow_irqEnumType bool

const (
	// RegisterCtrl1clrFieldUnderflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1clrFieldUnderflowirqEnumNo_request RegisterCtrl1clrFieldUnderflow_irqEnumType = false

	// RegisterCtrl1clrFieldUnderflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1clrFieldUnderflowirqEnumRequest RegisterCtrl1clrFieldUnderflow_irqEnumType = true

	RegisterCtrl1clrFieldUnderflowirqShift = 10
	RegisterCtrl1clrFieldUnderflowirqMask  = 0x400
)

// GetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) GetUnderflowirq() RegisterCtrl1clrFieldUnderflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldUnderflowirqMask) != 0
}

// SetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) SetUnderflowirq(value RegisterCtrl1clrFieldUnderflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldUnderflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldUnderflowirqMask)
	}
}

type RegisterCtrl1clrFieldOverflow_irqEnumType bool

const (
	// RegisterCtrl1clrFieldOverflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1clrFieldOverflowirqEnumNo_request RegisterCtrl1clrFieldOverflow_irqEnumType = false

	// RegisterCtrl1clrFieldOverflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1clrFieldOverflowirqEnumRequest RegisterCtrl1clrFieldOverflow_irqEnumType = true

	RegisterCtrl1clrFieldOverflowirqShift = 11
	RegisterCtrl1clrFieldOverflowirqMask  = 0x800
)

// GetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) GetOverflowirq() RegisterCtrl1clrFieldOverflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldOverflowirqMask) != 0
}

// SetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) SetOverflowirq(value RegisterCtrl1clrFieldOverflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldOverflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldOverflowirqMask)
	}
}

const (
	RegisterCtrl1clrFieldVsyncedgeirqenShift = 12
	RegisterCtrl1clrFieldVsyncedgeirqenMask  = 0x1000
)

// GetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1clrType) GetVsyncedgeirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldVsyncedgeirqenMask) != 0
}

// SetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1clrType) SetVsyncedgeirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldVsyncedgeirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldVsyncedgeirqenMask)
	}
}

const (
	RegisterCtrl1clrFieldCurframedoneirqenShift = 13
	RegisterCtrl1clrFieldCurframedoneirqenMask  = 0x2000
)

// GetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1clrType) GetCurframedoneirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldCurframedoneirqenMask) != 0
}

// SetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1clrType) SetCurframedoneirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldCurframedoneirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldCurframedoneirqenMask)
	}
}

const (
	RegisterCtrl1clrFieldUnderflowirqenShift = 14
	RegisterCtrl1clrFieldUnderflowirqenMask  = 0x4000
)

// GetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1clrType) GetUnderflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldUnderflowirqenMask) != 0
}

// SetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1clrType) SetUnderflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldUnderflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldUnderflowirqenMask)
	}
}

const (
	RegisterCtrl1clrFieldOverflowirqenShift = 15
	RegisterCtrl1clrFieldOverflowirqenMask  = 0x8000
)

// GetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1clrType) GetOverflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldOverflowirqenMask) != 0
}

// SetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1clrType) SetOverflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldOverflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldOverflowirqenMask)
	}
}

const (
	RegisterCtrl1clrFieldBytepackingformatShift = 16
	RegisterCtrl1clrFieldBytepackingformatMask  = 0xf0000
)

// GetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1clrType) GetBytepackingformat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldBytepackingformatMask) >> RegisterCtrl1clrFieldBytepackingformatShift)
}

// SetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1clrType) SetBytepackingformat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldBytepackingformatMask)|(uint32(value)<<RegisterCtrl1clrFieldBytepackingformatShift))
}

const (
	RegisterCtrl1clrFieldIrqonalternatefieldsShift = 20
	RegisterCtrl1clrFieldIrqonalternatefieldsMask  = 0x100000
)

// GetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1clrType) GetIrqonalternatefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldIrqonalternatefieldsMask) != 0
}

// SetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1clrType) SetIrqonalternatefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldIrqonalternatefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldIrqonalternatefieldsMask)
	}
}

const (
	RegisterCtrl1clrFieldFifoclearShift = 21
	RegisterCtrl1clrFieldFifoclearMask  = 0x200000
)

// GetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1clrType) GetFifoclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldFifoclearMask) != 0
}

// SetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1clrType) SetFifoclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldFifoclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldFifoclearMask)
	}
}

const (
	RegisterCtrl1clrFieldStartinterlacefromsecondfieldShift = 22
	RegisterCtrl1clrFieldStartinterlacefromsecondfieldMask  = 0x400000
)

// GetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1clrType) GetStartinterlacefromsecondfield() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldStartinterlacefromsecondfieldMask) != 0
}

// SetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1clrType) SetStartinterlacefromsecondfield(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldStartinterlacefromsecondfieldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldStartinterlacefromsecondfieldMask)
	}
}

const (
	RegisterCtrl1clrFieldInterlacefieldsShift = 23
	RegisterCtrl1clrFieldInterlacefieldsMask  = 0x800000
)

// GetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1clrType) GetInterlacefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldInterlacefieldsMask) != 0
}

// SetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1clrType) SetInterlacefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldInterlacefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldInterlacefieldsMask)
	}
}

const (
	RegisterCtrl1clrFieldRecoveronunderflowShift = 24
	RegisterCtrl1clrFieldRecoveronunderflowMask  = 0x1000000
)

// GetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1clrType) GetRecoveronunderflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldRecoveronunderflowMask) != 0
}

// SetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1clrType) SetRecoveronunderflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldRecoveronunderflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldRecoveronunderflowMask)
	}
}

type RegisterCtrl1clrFieldBm_error_irqEnumType bool

const (
	// RegisterCtrl1clrFieldBmerrorirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1clrFieldBmerrorirqEnumNo_request RegisterCtrl1clrFieldBm_error_irqEnumType = false

	// RegisterCtrl1clrFieldBmerrorirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1clrFieldBmerrorirqEnumRequest RegisterCtrl1clrFieldBm_error_irqEnumType = true

	RegisterCtrl1clrFieldBmerrorirqShift = 25
	RegisterCtrl1clrFieldBmerrorirqMask  = 0x2000000
)

// GetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) GetBmerrorirq() RegisterCtrl1clrFieldBm_error_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldBmerrorirqMask) != 0
}

// SetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1clrType) SetBmerrorirq(value RegisterCtrl1clrFieldBm_error_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldBmerrorirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldBmerrorirqMask)
	}
}

const (
	RegisterCtrl1clrFieldBmerrorirqenShift = 26
	RegisterCtrl1clrFieldBmerrorirqenMask  = 0x4000000
)

// GetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1clrType) GetBmerrorirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldBmerrorirqenMask) != 0
}

// SetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1clrType) SetBmerrorirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldBmerrorirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldBmerrorirqenMask)
	}
}

const (
	RegisterCtrl1clrFieldCsoutselectShift = 30
	RegisterCtrl1clrFieldCsoutselectMask  = 0x40000000
)

// GetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1clrType) GetCsoutselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldCsoutselectMask) != 0
}

// SetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1clrType) SetCsoutselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldCsoutselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldCsoutselectMask)
	}
}

const (
	RegisterCtrl1clrFieldImagedataselectShift = 31
	RegisterCtrl1clrFieldImagedataselectMask  = 0x80000000
)

// GetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1clrType) GetImagedataselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1clrFieldImagedataselectMask) != 0
}

// SetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1clrType) SetImagedataselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1clrFieldImagedataselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1clrFieldImagedataselectMask)
	}
}

// RegisterCtrl1togType LCDIF General Control1 Register
type RegisterCtrl1togType uint32

func (r *RegisterCtrl1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl1togFieldVsync_edge_irqEnumType bool

const (
	// RegisterCtrl1togFieldVsyncedgeirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1togFieldVsyncedgeirqEnumNo_request RegisterCtrl1togFieldVsync_edge_irqEnumType = false

	// RegisterCtrl1togFieldVsyncedgeirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1togFieldVsyncedgeirqEnumRequest RegisterCtrl1togFieldVsync_edge_irqEnumType = true

	RegisterCtrl1togFieldVsyncedgeirqShift = 8
	RegisterCtrl1togFieldVsyncedgeirqMask  = 0x100
)

// GetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) GetVsyncedgeirq() RegisterCtrl1togFieldVsync_edge_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldVsyncedgeirqMask) != 0
}

// SetVsyncedgeirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) SetVsyncedgeirq(value RegisterCtrl1togFieldVsync_edge_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldVsyncedgeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldVsyncedgeirqMask)
	}
}

type RegisterCtrl1togFieldCur_frame_done_irqEnumType bool

const (
	// RegisterCtrl1togFieldCurframedoneirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1togFieldCurframedoneirqEnumNo_request RegisterCtrl1togFieldCur_frame_done_irqEnumType = false

	// RegisterCtrl1togFieldCurframedoneirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1togFieldCurframedoneirqEnumRequest RegisterCtrl1togFieldCur_frame_done_irqEnumType = true

	RegisterCtrl1togFieldCurframedoneirqShift = 9
	RegisterCtrl1togFieldCurframedoneirqMask  = 0x200
)

// GetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) GetCurframedoneirq() RegisterCtrl1togFieldCur_frame_done_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldCurframedoneirqMask) != 0
}

// SetCurframedoneirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) SetCurframedoneirq(value RegisterCtrl1togFieldCur_frame_done_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldCurframedoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldCurframedoneirqMask)
	}
}

type RegisterCtrl1togFieldUnderflow_irqEnumType bool

const (
	// RegisterCtrl1togFieldUnderflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1togFieldUnderflowirqEnumNo_request RegisterCtrl1togFieldUnderflow_irqEnumType = false

	// RegisterCtrl1togFieldUnderflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1togFieldUnderflowirqEnumRequest RegisterCtrl1togFieldUnderflow_irqEnumType = true

	RegisterCtrl1togFieldUnderflowirqShift = 10
	RegisterCtrl1togFieldUnderflowirqMask  = 0x400
)

// GetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) GetUnderflowirq() RegisterCtrl1togFieldUnderflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldUnderflowirqMask) != 0
}

// SetUnderflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) SetUnderflowirq(value RegisterCtrl1togFieldUnderflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldUnderflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldUnderflowirqMask)
	}
}

type RegisterCtrl1togFieldOverflow_irqEnumType bool

const (
	// RegisterCtrl1togFieldOverflowirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1togFieldOverflowirqEnumNo_request RegisterCtrl1togFieldOverflow_irqEnumType = false

	// RegisterCtrl1togFieldOverflowirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1togFieldOverflowirqEnumRequest RegisterCtrl1togFieldOverflow_irqEnumType = true

	RegisterCtrl1togFieldOverflowirqShift = 11
	RegisterCtrl1togFieldOverflowirqMask  = 0x800
)

// GetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) GetOverflowirq() RegisterCtrl1togFieldOverflow_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldOverflowirqMask) != 0
}

// SetOverflowirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) SetOverflowirq(value RegisterCtrl1togFieldOverflow_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldOverflowirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldOverflowirqMask)
	}
}

const (
	RegisterCtrl1togFieldVsyncedgeirqenShift = 12
	RegisterCtrl1togFieldVsyncedgeirqenMask  = 0x1000
)

// GetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1togType) GetVsyncedgeirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldVsyncedgeirqenMask) != 0
}

// SetVsyncedgeirqen This bit is set to enable an interrupt every time the hardware encounters the leading VSYNC edge in the VSYNC and DOTCLK modes, or the beginning of every field in DVI mode
func (r *RegisterCtrl1togType) SetVsyncedgeirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldVsyncedgeirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldVsyncedgeirqenMask)
	}
}

const (
	RegisterCtrl1togFieldCurframedoneirqenShift = 13
	RegisterCtrl1togFieldCurframedoneirqenMask  = 0x2000
)

// GetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1togType) GetCurframedoneirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldCurframedoneirqenMask) != 0
}

// SetCurframedoneirqen This bit is set to 1 enable an interrupt every time the hardware enters in the vertical blanking state
func (r *RegisterCtrl1togType) SetCurframedoneirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldCurframedoneirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldCurframedoneirqenMask)
	}
}

const (
	RegisterCtrl1togFieldUnderflowirqenShift = 14
	RegisterCtrl1togFieldUnderflowirqenMask  = 0x4000
)

// GetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1togType) GetUnderflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldUnderflowirqenMask) != 0
}

// SetUnderflowirqen This bit is set to enable an underflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1togType) SetUnderflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldUnderflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldUnderflowirqenMask)
	}
}

const (
	RegisterCtrl1togFieldOverflowirqenShift = 15
	RegisterCtrl1togFieldOverflowirqenMask  = 0x8000
)

// GetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1togType) GetOverflowirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldOverflowirqenMask) != 0
}

// SetOverflowirqen This bit is set to enable an overflow interrupt in the TXFIFO in the write mode.
func (r *RegisterCtrl1togType) SetOverflowirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldOverflowirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldOverflowirqenMask)
	}
}

const (
	RegisterCtrl1togFieldBytepackingformatShift = 16
	RegisterCtrl1togFieldBytepackingformatMask  = 0xf0000
)

// GetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1togType) GetBytepackingformat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldBytepackingformatMask) >> RegisterCtrl1togFieldBytepackingformatShift)
}

// SetBytepackingformat This bitfield is used to show which data bytes in a 32-bit word are valid
func (r *RegisterCtrl1togType) SetBytepackingformat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldBytepackingformatMask)|(uint32(value)<<RegisterCtrl1togFieldBytepackingformatShift))
}

const (
	RegisterCtrl1togFieldIrqonalternatefieldsShift = 20
	RegisterCtrl1togFieldIrqonalternatefieldsMask  = 0x100000
)

// GetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1togType) GetIrqonalternatefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldIrqonalternatefieldsMask) != 0
}

// SetIrqonalternatefields If this bit is set, the LCDIF block will assert the cur_frame_done interrupt only on alternate fields, otherwise it will issue the interrupt on both odd and even field
func (r *RegisterCtrl1togType) SetIrqonalternatefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldIrqonalternatefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldIrqonalternatefieldsMask)
	}
}

const (
	RegisterCtrl1togFieldFifoclearShift = 21
	RegisterCtrl1togFieldFifoclearMask  = 0x200000
)

// GetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1togType) GetFifoclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldFifoclearMask) != 0
}

// SetFifoclear Set this bit to clear all the data in the latency FIFO (LFIFO), TXFIFO and the RXFIFO.
func (r *RegisterCtrl1togType) SetFifoclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldFifoclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldFifoclearMask)
	}
}

const (
	RegisterCtrl1togFieldStartinterlacefromsecondfieldShift = 22
	RegisterCtrl1togFieldStartinterlacefromsecondfieldMask  = 0x400000
)

// GetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1togType) GetStartinterlacefromsecondfield() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldStartinterlacefromsecondfieldMask) != 0
}

// SetStartinterlacefromsecondfield The default is to grab the odd lines first and then the even lines
func (r *RegisterCtrl1togType) SetStartinterlacefromsecondfield(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldStartinterlacefromsecondfieldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldStartinterlacefromsecondfieldMask)
	}
}

const (
	RegisterCtrl1togFieldInterlacefieldsShift = 23
	RegisterCtrl1togFieldInterlacefieldsMask  = 0x800000
)

// GetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1togType) GetInterlacefields() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldInterlacefieldsMask) != 0
}

// SetInterlacefields Set this bit if it is required that the LCDIF block fetches odd lines in one field and even lines in the other field
func (r *RegisterCtrl1togType) SetInterlacefields(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldInterlacefieldsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldInterlacefieldsMask)
	}
}

const (
	RegisterCtrl1togFieldRecoveronunderflowShift = 24
	RegisterCtrl1togFieldRecoveronunderflowMask  = 0x1000000
)

// GetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1togType) GetRecoveronunderflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldRecoveronunderflowMask) != 0
}

// SetRecoveronunderflow Set this bit to enable the LCDIF block to recover in the next field/frame if there was an underflow in the current field/frame
func (r *RegisterCtrl1togType) SetRecoveronunderflow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldRecoveronunderflowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldRecoveronunderflowMask)
	}
}

type RegisterCtrl1togFieldBm_error_irqEnumType bool

const (
	// RegisterCtrl1togFieldBmerrorirqEnumNo_request No Interrupt Request Pending.
	RegisterCtrl1togFieldBmerrorirqEnumNo_request RegisterCtrl1togFieldBm_error_irqEnumType = false

	// RegisterCtrl1togFieldBmerrorirqEnumRequest Interrupt Request Pending.
	RegisterCtrl1togFieldBmerrorirqEnumRequest RegisterCtrl1togFieldBm_error_irqEnumType = true

	RegisterCtrl1togFieldBmerrorirqShift = 25
	RegisterCtrl1togFieldBmerrorirqMask  = 0x2000000
)

// GetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) GetBmerrorirq() RegisterCtrl1togFieldBm_error_irqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldBmerrorirqMask) != 0
}

// SetBmerrorirq This bit is set to indicate that an interrupt is requested by the LCDIF block
func (r *RegisterCtrl1togType) SetBmerrorirq(value RegisterCtrl1togFieldBm_error_irqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldBmerrorirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldBmerrorirqMask)
	}
}

const (
	RegisterCtrl1togFieldBmerrorirqenShift = 26
	RegisterCtrl1togFieldBmerrorirqenMask  = 0x4000000
)

// GetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1togType) GetBmerrorirqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldBmerrorirqenMask) != 0
}

// SetBmerrorirqen This bit is set to enable bus master error interrupt in the LCDIF master mode.
func (r *RegisterCtrl1togType) SetBmerrorirqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldBmerrorirqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldBmerrorirqenMask)
	}
}

const (
	RegisterCtrl1togFieldCsoutselectShift = 30
	RegisterCtrl1togFieldCsoutselectMask  = 0x40000000
)

// GetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1togType) GetCsoutselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldCsoutselectMask) != 0
}

// SetCsoutselect This bit is CS0/CS1 valid select signals
func (r *RegisterCtrl1togType) SetCsoutselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldCsoutselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldCsoutselectMask)
	}
}

const (
	RegisterCtrl1togFieldImagedataselectShift = 31
	RegisterCtrl1togFieldImagedataselectMask  = 0x80000000
)

// GetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1togType) GetImagedataselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1togFieldImagedataselectMask) != 0
}

// SetImagedataselect Command Mode MIPI image data select bit
func (r *RegisterCtrl1togType) SetImagedataselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1togFieldImagedataselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1togFieldImagedataselectMask)
	}
}

// RegisterCtrl2Type LCDIF General Control2 Register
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

type RegisterCtrl2FieldEven_line_patternEnumType uint8

const (
	// RegisterCtrl2FieldEvenlinepatternEnumRgb RGB
	RegisterCtrl2FieldEvenlinepatternEnumRgb RegisterCtrl2FieldEven_line_patternEnumType = 0x0

	// RegisterCtrl2FieldEvenlinepatternEnumRbg RBG
	RegisterCtrl2FieldEvenlinepatternEnumRbg RegisterCtrl2FieldEven_line_patternEnumType = 0x1

	// RegisterCtrl2FieldEvenlinepatternEnumGbr GBR
	RegisterCtrl2FieldEvenlinepatternEnumGbr RegisterCtrl2FieldEven_line_patternEnumType = 0x2

	// RegisterCtrl2FieldEvenlinepatternEnumGrb GRB
	RegisterCtrl2FieldEvenlinepatternEnumGrb RegisterCtrl2FieldEven_line_patternEnumType = 0x3

	// RegisterCtrl2FieldEvenlinepatternEnumBrg BRG
	RegisterCtrl2FieldEvenlinepatternEnumBrg RegisterCtrl2FieldEven_line_patternEnumType = 0x4

	// RegisterCtrl2FieldEvenlinepatternEnumBgr BGR
	RegisterCtrl2FieldEvenlinepatternEnumBgr RegisterCtrl2FieldEven_line_patternEnumType = 0x5

	RegisterCtrl2FieldEvenlinepatternShift = 12
	RegisterCtrl2FieldEvenlinepatternMask  = 0x7000
)

// GetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2Type) GetEvenlinepattern() RegisterCtrl2FieldEven_line_patternEnumType {
	return RegisterCtrl2FieldEven_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldEvenlinepatternMask) >> RegisterCtrl2FieldEvenlinepatternShift)
}

// SetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2Type) SetEvenlinepattern(value RegisterCtrl2FieldEven_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldEvenlinepatternMask)|(uint32(value)<<RegisterCtrl2FieldEvenlinepatternShift))
}

type RegisterCtrl2FieldOdd_line_patternEnumType uint8

const (
	// RegisterCtrl2FieldOddlinepatternEnumRgb RGB
	RegisterCtrl2FieldOddlinepatternEnumRgb RegisterCtrl2FieldOdd_line_patternEnumType = 0x0

	// RegisterCtrl2FieldOddlinepatternEnumRbg RBG
	RegisterCtrl2FieldOddlinepatternEnumRbg RegisterCtrl2FieldOdd_line_patternEnumType = 0x1

	// RegisterCtrl2FieldOddlinepatternEnumGbr GBR
	RegisterCtrl2FieldOddlinepatternEnumGbr RegisterCtrl2FieldOdd_line_patternEnumType = 0x2

	// RegisterCtrl2FieldOddlinepatternEnumGrb GRB
	RegisterCtrl2FieldOddlinepatternEnumGrb RegisterCtrl2FieldOdd_line_patternEnumType = 0x3

	// RegisterCtrl2FieldOddlinepatternEnumBrg BRG
	RegisterCtrl2FieldOddlinepatternEnumBrg RegisterCtrl2FieldOdd_line_patternEnumType = 0x4

	// RegisterCtrl2FieldOddlinepatternEnumBgr BGR
	RegisterCtrl2FieldOddlinepatternEnumBgr RegisterCtrl2FieldOdd_line_patternEnumType = 0x5

	RegisterCtrl2FieldOddlinepatternShift = 16
	RegisterCtrl2FieldOddlinepatternMask  = 0x70000
)

// GetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2Type) GetOddlinepattern() RegisterCtrl2FieldOdd_line_patternEnumType {
	return RegisterCtrl2FieldOdd_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldOddlinepatternMask) >> RegisterCtrl2FieldOddlinepatternShift)
}

// SetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2Type) SetOddlinepattern(value RegisterCtrl2FieldOdd_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldOddlinepatternMask)|(uint32(value)<<RegisterCtrl2FieldOddlinepatternShift))
}

const (
	RegisterCtrl2FieldBurstlen8Shift = 20
	RegisterCtrl2FieldBurstlen8Mask  = 0x100000
)

// GetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2Type) GetBurstlen8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldBurstlen8Mask) != 0
}

// SetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2Type) SetBurstlen8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldBurstlen8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldBurstlen8Mask)
	}
}

type RegisterCtrl2FieldOutstanding_reqsEnumType uint8

const (
	// RegisterCtrl2FieldOutstandingreqsEnumReq_1 REQ_1
	RegisterCtrl2FieldOutstandingreqsEnumReq_1 RegisterCtrl2FieldOutstanding_reqsEnumType = 0x0

	// RegisterCtrl2FieldOutstandingreqsEnumReq_2 REQ_2
	RegisterCtrl2FieldOutstandingreqsEnumReq_2 RegisterCtrl2FieldOutstanding_reqsEnumType = 0x1

	// RegisterCtrl2FieldOutstandingreqsEnumReq_4 REQ_4
	RegisterCtrl2FieldOutstandingreqsEnumReq_4 RegisterCtrl2FieldOutstanding_reqsEnumType = 0x2

	// RegisterCtrl2FieldOutstandingreqsEnumReq_8 REQ_8
	RegisterCtrl2FieldOutstandingreqsEnumReq_8 RegisterCtrl2FieldOutstanding_reqsEnumType = 0x3

	// RegisterCtrl2FieldOutstandingreqsEnumReq_16 REQ_16
	RegisterCtrl2FieldOutstandingreqsEnumReq_16 RegisterCtrl2FieldOutstanding_reqsEnumType = 0x4

	RegisterCtrl2FieldOutstandingreqsShift = 21
	RegisterCtrl2FieldOutstandingreqsMask  = 0xe00000
)

// GetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2Type) GetOutstandingreqs() RegisterCtrl2FieldOutstanding_reqsEnumType {
	return RegisterCtrl2FieldOutstanding_reqsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldOutstandingreqsMask) >> RegisterCtrl2FieldOutstandingreqsShift)
}

// SetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2Type) SetOutstandingreqs(value RegisterCtrl2FieldOutstanding_reqsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldOutstandingreqsMask)|(uint32(value)<<RegisterCtrl2FieldOutstandingreqsShift))
}

// RegisterCtrl2setType LCDIF General Control2 Register
type RegisterCtrl2setType uint32

func (r *RegisterCtrl2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl2setFieldEven_line_patternEnumType uint8

const (
	// RegisterCtrl2setFieldEvenlinepatternEnumRgb RGB
	RegisterCtrl2setFieldEvenlinepatternEnumRgb RegisterCtrl2setFieldEven_line_patternEnumType = 0x0

	// RegisterCtrl2setFieldEvenlinepatternEnumRbg RBG
	RegisterCtrl2setFieldEvenlinepatternEnumRbg RegisterCtrl2setFieldEven_line_patternEnumType = 0x1

	// RegisterCtrl2setFieldEvenlinepatternEnumGbr GBR
	RegisterCtrl2setFieldEvenlinepatternEnumGbr RegisterCtrl2setFieldEven_line_patternEnumType = 0x2

	// RegisterCtrl2setFieldEvenlinepatternEnumGrb GRB
	RegisterCtrl2setFieldEvenlinepatternEnumGrb RegisterCtrl2setFieldEven_line_patternEnumType = 0x3

	// RegisterCtrl2setFieldEvenlinepatternEnumBrg BRG
	RegisterCtrl2setFieldEvenlinepatternEnumBrg RegisterCtrl2setFieldEven_line_patternEnumType = 0x4

	// RegisterCtrl2setFieldEvenlinepatternEnumBgr BGR
	RegisterCtrl2setFieldEvenlinepatternEnumBgr RegisterCtrl2setFieldEven_line_patternEnumType = 0x5

	RegisterCtrl2setFieldEvenlinepatternShift = 12
	RegisterCtrl2setFieldEvenlinepatternMask  = 0x7000
)

// GetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2setType) GetEvenlinepattern() RegisterCtrl2setFieldEven_line_patternEnumType {
	return RegisterCtrl2setFieldEven_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2setFieldEvenlinepatternMask) >> RegisterCtrl2setFieldEvenlinepatternShift)
}

// SetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2setType) SetEvenlinepattern(value RegisterCtrl2setFieldEven_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2setFieldEvenlinepatternMask)|(uint32(value)<<RegisterCtrl2setFieldEvenlinepatternShift))
}

type RegisterCtrl2setFieldOdd_line_patternEnumType uint8

const (
	// RegisterCtrl2setFieldOddlinepatternEnumRgb RGB
	RegisterCtrl2setFieldOddlinepatternEnumRgb RegisterCtrl2setFieldOdd_line_patternEnumType = 0x0

	// RegisterCtrl2setFieldOddlinepatternEnumRbg RBG
	RegisterCtrl2setFieldOddlinepatternEnumRbg RegisterCtrl2setFieldOdd_line_patternEnumType = 0x1

	// RegisterCtrl2setFieldOddlinepatternEnumGbr GBR
	RegisterCtrl2setFieldOddlinepatternEnumGbr RegisterCtrl2setFieldOdd_line_patternEnumType = 0x2

	// RegisterCtrl2setFieldOddlinepatternEnumGrb GRB
	RegisterCtrl2setFieldOddlinepatternEnumGrb RegisterCtrl2setFieldOdd_line_patternEnumType = 0x3

	// RegisterCtrl2setFieldOddlinepatternEnumBrg BRG
	RegisterCtrl2setFieldOddlinepatternEnumBrg RegisterCtrl2setFieldOdd_line_patternEnumType = 0x4

	// RegisterCtrl2setFieldOddlinepatternEnumBgr BGR
	RegisterCtrl2setFieldOddlinepatternEnumBgr RegisterCtrl2setFieldOdd_line_patternEnumType = 0x5

	RegisterCtrl2setFieldOddlinepatternShift = 16
	RegisterCtrl2setFieldOddlinepatternMask  = 0x70000
)

// GetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2setType) GetOddlinepattern() RegisterCtrl2setFieldOdd_line_patternEnumType {
	return RegisterCtrl2setFieldOdd_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2setFieldOddlinepatternMask) >> RegisterCtrl2setFieldOddlinepatternShift)
}

// SetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2setType) SetOddlinepattern(value RegisterCtrl2setFieldOdd_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2setFieldOddlinepatternMask)|(uint32(value)<<RegisterCtrl2setFieldOddlinepatternShift))
}

const (
	RegisterCtrl2setFieldBurstlen8Shift = 20
	RegisterCtrl2setFieldBurstlen8Mask  = 0x100000
)

// GetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2setType) GetBurstlen8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2setFieldBurstlen8Mask) != 0
}

// SetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2setType) SetBurstlen8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2setFieldBurstlen8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2setFieldBurstlen8Mask)
	}
}

type RegisterCtrl2setFieldOutstanding_reqsEnumType uint8

const (
	// RegisterCtrl2setFieldOutstandingreqsEnumReq_1 REQ_1
	RegisterCtrl2setFieldOutstandingreqsEnumReq_1 RegisterCtrl2setFieldOutstanding_reqsEnumType = 0x0

	// RegisterCtrl2setFieldOutstandingreqsEnumReq_2 REQ_2
	RegisterCtrl2setFieldOutstandingreqsEnumReq_2 RegisterCtrl2setFieldOutstanding_reqsEnumType = 0x1

	// RegisterCtrl2setFieldOutstandingreqsEnumReq_4 REQ_4
	RegisterCtrl2setFieldOutstandingreqsEnumReq_4 RegisterCtrl2setFieldOutstanding_reqsEnumType = 0x2

	// RegisterCtrl2setFieldOutstandingreqsEnumReq_8 REQ_8
	RegisterCtrl2setFieldOutstandingreqsEnumReq_8 RegisterCtrl2setFieldOutstanding_reqsEnumType = 0x3

	// RegisterCtrl2setFieldOutstandingreqsEnumReq_16 REQ_16
	RegisterCtrl2setFieldOutstandingreqsEnumReq_16 RegisterCtrl2setFieldOutstanding_reqsEnumType = 0x4

	RegisterCtrl2setFieldOutstandingreqsShift = 21
	RegisterCtrl2setFieldOutstandingreqsMask  = 0xe00000
)

// GetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2setType) GetOutstandingreqs() RegisterCtrl2setFieldOutstanding_reqsEnumType {
	return RegisterCtrl2setFieldOutstanding_reqsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2setFieldOutstandingreqsMask) >> RegisterCtrl2setFieldOutstandingreqsShift)
}

// SetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2setType) SetOutstandingreqs(value RegisterCtrl2setFieldOutstanding_reqsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2setFieldOutstandingreqsMask)|(uint32(value)<<RegisterCtrl2setFieldOutstandingreqsShift))
}

// RegisterCtrl2clrType LCDIF General Control2 Register
type RegisterCtrl2clrType uint32

func (r *RegisterCtrl2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl2clrFieldEven_line_patternEnumType uint8

const (
	// RegisterCtrl2clrFieldEvenlinepatternEnumRgb RGB
	RegisterCtrl2clrFieldEvenlinepatternEnumRgb RegisterCtrl2clrFieldEven_line_patternEnumType = 0x0

	// RegisterCtrl2clrFieldEvenlinepatternEnumRbg RBG
	RegisterCtrl2clrFieldEvenlinepatternEnumRbg RegisterCtrl2clrFieldEven_line_patternEnumType = 0x1

	// RegisterCtrl2clrFieldEvenlinepatternEnumGbr GBR
	RegisterCtrl2clrFieldEvenlinepatternEnumGbr RegisterCtrl2clrFieldEven_line_patternEnumType = 0x2

	// RegisterCtrl2clrFieldEvenlinepatternEnumGrb GRB
	RegisterCtrl2clrFieldEvenlinepatternEnumGrb RegisterCtrl2clrFieldEven_line_patternEnumType = 0x3

	// RegisterCtrl2clrFieldEvenlinepatternEnumBrg BRG
	RegisterCtrl2clrFieldEvenlinepatternEnumBrg RegisterCtrl2clrFieldEven_line_patternEnumType = 0x4

	// RegisterCtrl2clrFieldEvenlinepatternEnumBgr BGR
	RegisterCtrl2clrFieldEvenlinepatternEnumBgr RegisterCtrl2clrFieldEven_line_patternEnumType = 0x5

	RegisterCtrl2clrFieldEvenlinepatternShift = 12
	RegisterCtrl2clrFieldEvenlinepatternMask  = 0x7000
)

// GetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2clrType) GetEvenlinepattern() RegisterCtrl2clrFieldEven_line_patternEnumType {
	return RegisterCtrl2clrFieldEven_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2clrFieldEvenlinepatternMask) >> RegisterCtrl2clrFieldEvenlinepatternShift)
}

// SetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2clrType) SetEvenlinepattern(value RegisterCtrl2clrFieldEven_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2clrFieldEvenlinepatternMask)|(uint32(value)<<RegisterCtrl2clrFieldEvenlinepatternShift))
}

type RegisterCtrl2clrFieldOdd_line_patternEnumType uint8

const (
	// RegisterCtrl2clrFieldOddlinepatternEnumRgb RGB
	RegisterCtrl2clrFieldOddlinepatternEnumRgb RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x0

	// RegisterCtrl2clrFieldOddlinepatternEnumRbg RBG
	RegisterCtrl2clrFieldOddlinepatternEnumRbg RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x1

	// RegisterCtrl2clrFieldOddlinepatternEnumGbr GBR
	RegisterCtrl2clrFieldOddlinepatternEnumGbr RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x2

	// RegisterCtrl2clrFieldOddlinepatternEnumGrb GRB
	RegisterCtrl2clrFieldOddlinepatternEnumGrb RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x3

	// RegisterCtrl2clrFieldOddlinepatternEnumBrg BRG
	RegisterCtrl2clrFieldOddlinepatternEnumBrg RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x4

	// RegisterCtrl2clrFieldOddlinepatternEnumBgr BGR
	RegisterCtrl2clrFieldOddlinepatternEnumBgr RegisterCtrl2clrFieldOdd_line_patternEnumType = 0x5

	RegisterCtrl2clrFieldOddlinepatternShift = 16
	RegisterCtrl2clrFieldOddlinepatternMask  = 0x70000
)

// GetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2clrType) GetOddlinepattern() RegisterCtrl2clrFieldOdd_line_patternEnumType {
	return RegisterCtrl2clrFieldOdd_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2clrFieldOddlinepatternMask) >> RegisterCtrl2clrFieldOddlinepatternShift)
}

// SetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2clrType) SetOddlinepattern(value RegisterCtrl2clrFieldOdd_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2clrFieldOddlinepatternMask)|(uint32(value)<<RegisterCtrl2clrFieldOddlinepatternShift))
}

const (
	RegisterCtrl2clrFieldBurstlen8Shift = 20
	RegisterCtrl2clrFieldBurstlen8Mask  = 0x100000
)

// GetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2clrType) GetBurstlen8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2clrFieldBurstlen8Mask) != 0
}

// SetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2clrType) SetBurstlen8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2clrFieldBurstlen8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2clrFieldBurstlen8Mask)
	}
}

type RegisterCtrl2clrFieldOutstanding_reqsEnumType uint8

const (
	// RegisterCtrl2clrFieldOutstandingreqsEnumReq_1 REQ_1
	RegisterCtrl2clrFieldOutstandingreqsEnumReq_1 RegisterCtrl2clrFieldOutstanding_reqsEnumType = 0x0

	// RegisterCtrl2clrFieldOutstandingreqsEnumReq_2 REQ_2
	RegisterCtrl2clrFieldOutstandingreqsEnumReq_2 RegisterCtrl2clrFieldOutstanding_reqsEnumType = 0x1

	// RegisterCtrl2clrFieldOutstandingreqsEnumReq_4 REQ_4
	RegisterCtrl2clrFieldOutstandingreqsEnumReq_4 RegisterCtrl2clrFieldOutstanding_reqsEnumType = 0x2

	// RegisterCtrl2clrFieldOutstandingreqsEnumReq_8 REQ_8
	RegisterCtrl2clrFieldOutstandingreqsEnumReq_8 RegisterCtrl2clrFieldOutstanding_reqsEnumType = 0x3

	// RegisterCtrl2clrFieldOutstandingreqsEnumReq_16 REQ_16
	RegisterCtrl2clrFieldOutstandingreqsEnumReq_16 RegisterCtrl2clrFieldOutstanding_reqsEnumType = 0x4

	RegisterCtrl2clrFieldOutstandingreqsShift = 21
	RegisterCtrl2clrFieldOutstandingreqsMask  = 0xe00000
)

// GetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2clrType) GetOutstandingreqs() RegisterCtrl2clrFieldOutstanding_reqsEnumType {
	return RegisterCtrl2clrFieldOutstanding_reqsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2clrFieldOutstandingreqsMask) >> RegisterCtrl2clrFieldOutstandingreqsShift)
}

// SetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2clrType) SetOutstandingreqs(value RegisterCtrl2clrFieldOutstanding_reqsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2clrFieldOutstandingreqsMask)|(uint32(value)<<RegisterCtrl2clrFieldOutstandingreqsShift))
}

// RegisterCtrl2togType LCDIF General Control2 Register
type RegisterCtrl2togType uint32

func (r *RegisterCtrl2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl2togFieldEven_line_patternEnumType uint8

const (
	// RegisterCtrl2togFieldEvenlinepatternEnumRgb RGB
	RegisterCtrl2togFieldEvenlinepatternEnumRgb RegisterCtrl2togFieldEven_line_patternEnumType = 0x0

	// RegisterCtrl2togFieldEvenlinepatternEnumRbg RBG
	RegisterCtrl2togFieldEvenlinepatternEnumRbg RegisterCtrl2togFieldEven_line_patternEnumType = 0x1

	// RegisterCtrl2togFieldEvenlinepatternEnumGbr GBR
	RegisterCtrl2togFieldEvenlinepatternEnumGbr RegisterCtrl2togFieldEven_line_patternEnumType = 0x2

	// RegisterCtrl2togFieldEvenlinepatternEnumGrb GRB
	RegisterCtrl2togFieldEvenlinepatternEnumGrb RegisterCtrl2togFieldEven_line_patternEnumType = 0x3

	// RegisterCtrl2togFieldEvenlinepatternEnumBrg BRG
	RegisterCtrl2togFieldEvenlinepatternEnumBrg RegisterCtrl2togFieldEven_line_patternEnumType = 0x4

	// RegisterCtrl2togFieldEvenlinepatternEnumBgr BGR
	RegisterCtrl2togFieldEvenlinepatternEnumBgr RegisterCtrl2togFieldEven_line_patternEnumType = 0x5

	RegisterCtrl2togFieldEvenlinepatternShift = 12
	RegisterCtrl2togFieldEvenlinepatternMask  = 0x7000
)

// GetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2togType) GetEvenlinepattern() RegisterCtrl2togFieldEven_line_patternEnumType {
	return RegisterCtrl2togFieldEven_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2togFieldEvenlinepatternMask) >> RegisterCtrl2togFieldEvenlinepatternShift)
}

// SetEvenlinepattern This field determines the order of the RGB components of each pixel in EVEN lines (line numbers 2,4,6,
func (r *RegisterCtrl2togType) SetEvenlinepattern(value RegisterCtrl2togFieldEven_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2togFieldEvenlinepatternMask)|(uint32(value)<<RegisterCtrl2togFieldEvenlinepatternShift))
}

type RegisterCtrl2togFieldOdd_line_patternEnumType uint8

const (
	// RegisterCtrl2togFieldOddlinepatternEnumRgb RGB
	RegisterCtrl2togFieldOddlinepatternEnumRgb RegisterCtrl2togFieldOdd_line_patternEnumType = 0x0

	// RegisterCtrl2togFieldOddlinepatternEnumRbg RBG
	RegisterCtrl2togFieldOddlinepatternEnumRbg RegisterCtrl2togFieldOdd_line_patternEnumType = 0x1

	// RegisterCtrl2togFieldOddlinepatternEnumGbr GBR
	RegisterCtrl2togFieldOddlinepatternEnumGbr RegisterCtrl2togFieldOdd_line_patternEnumType = 0x2

	// RegisterCtrl2togFieldOddlinepatternEnumGrb GRB
	RegisterCtrl2togFieldOddlinepatternEnumGrb RegisterCtrl2togFieldOdd_line_patternEnumType = 0x3

	// RegisterCtrl2togFieldOddlinepatternEnumBrg BRG
	RegisterCtrl2togFieldOddlinepatternEnumBrg RegisterCtrl2togFieldOdd_line_patternEnumType = 0x4

	// RegisterCtrl2togFieldOddlinepatternEnumBgr BGR
	RegisterCtrl2togFieldOddlinepatternEnumBgr RegisterCtrl2togFieldOdd_line_patternEnumType = 0x5

	RegisterCtrl2togFieldOddlinepatternShift = 16
	RegisterCtrl2togFieldOddlinepatternMask  = 0x70000
)

// GetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2togType) GetOddlinepattern() RegisterCtrl2togFieldOdd_line_patternEnumType {
	return RegisterCtrl2togFieldOdd_line_patternEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2togFieldOddlinepatternMask) >> RegisterCtrl2togFieldOddlinepatternShift)
}

// SetOddlinepattern This field determines the order of the RGB components of each pixel in ODD lines (line numbers 1,3,5,
func (r *RegisterCtrl2togType) SetOddlinepattern(value RegisterCtrl2togFieldOdd_line_patternEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2togFieldOddlinepatternMask)|(uint32(value)<<RegisterCtrl2togFieldOddlinepatternShift))
}

const (
	RegisterCtrl2togFieldBurstlen8Shift = 20
	RegisterCtrl2togFieldBurstlen8Mask  = 0x100000
)

// GetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2togType) GetBurstlen8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2togFieldBurstlen8Mask) != 0
}

// SetBurstlen8 By default, when the LCDIF is in the bus master mode, it will issue AXI bursts of length 16 (except when in packed 24 bpp mode, it will issue bursts of length 15)
func (r *RegisterCtrl2togType) SetBurstlen8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2togFieldBurstlen8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2togFieldBurstlen8Mask)
	}
}

type RegisterCtrl2togFieldOutstanding_reqsEnumType uint8

const (
	// RegisterCtrl2togFieldOutstandingreqsEnumReq_1 REQ_1
	RegisterCtrl2togFieldOutstandingreqsEnumReq_1 RegisterCtrl2togFieldOutstanding_reqsEnumType = 0x0

	// RegisterCtrl2togFieldOutstandingreqsEnumReq_2 REQ_2
	RegisterCtrl2togFieldOutstandingreqsEnumReq_2 RegisterCtrl2togFieldOutstanding_reqsEnumType = 0x1

	// RegisterCtrl2togFieldOutstandingreqsEnumReq_4 REQ_4
	RegisterCtrl2togFieldOutstandingreqsEnumReq_4 RegisterCtrl2togFieldOutstanding_reqsEnumType = 0x2

	// RegisterCtrl2togFieldOutstandingreqsEnumReq_8 REQ_8
	RegisterCtrl2togFieldOutstandingreqsEnumReq_8 RegisterCtrl2togFieldOutstanding_reqsEnumType = 0x3

	// RegisterCtrl2togFieldOutstandingreqsEnumReq_16 REQ_16
	RegisterCtrl2togFieldOutstandingreqsEnumReq_16 RegisterCtrl2togFieldOutstanding_reqsEnumType = 0x4

	RegisterCtrl2togFieldOutstandingreqsShift = 21
	RegisterCtrl2togFieldOutstandingreqsMask  = 0xe00000
)

// GetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2togType) GetOutstandingreqs() RegisterCtrl2togFieldOutstanding_reqsEnumType {
	return RegisterCtrl2togFieldOutstanding_reqsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2togFieldOutstandingreqsMask) >> RegisterCtrl2togFieldOutstandingreqsShift)
}

// SetOutstandingreqs This bitfield indicates the maximum number of outstanding transactions that LCDIF should request when it is acting as a bus master
func (r *RegisterCtrl2togType) SetOutstandingreqs(value RegisterCtrl2togFieldOutstanding_reqsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2togFieldOutstandingreqsMask)|(uint32(value)<<RegisterCtrl2togFieldOutstandingreqsShift))
}

// RegisterTransfercountType LCDIF Horizontal and Vertical Valid Data Count Register
type RegisterTransfercountType uint32

func (r *RegisterTransfercountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTransfercountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTransfercountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTransfercountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTransfercountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTransfercountFieldHcountShift = 0
	RegisterTransfercountFieldHcountMask  = 0xffff
)

// GetHcount Total valid data (pixels) in each horizontal line
func (r *RegisterTransfercountType) GetHcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTransfercountFieldHcountMask) >> RegisterTransfercountFieldHcountShift)
}

// SetHcount Total valid data (pixels) in each horizontal line
func (r *RegisterTransfercountType) SetHcount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTransfercountFieldHcountMask)|(uint32(value)<<RegisterTransfercountFieldHcountShift))
}

const (
	RegisterTransfercountFieldVcountShift = 16
	RegisterTransfercountFieldVcountMask  = 0xffff0000
)

// GetVcount Number of horizontal lines per frame which contain valid data
func (r *RegisterTransfercountType) GetVcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTransfercountFieldVcountMask) >> RegisterTransfercountFieldVcountShift)
}

// SetVcount Number of horizontal lines per frame which contain valid data
func (r *RegisterTransfercountType) SetVcount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTransfercountFieldVcountMask)|(uint32(value)<<RegisterTransfercountFieldVcountShift))
}

// RegisterCurbufType LCD Interface Current Buffer Address Register
type RegisterCurbufType uint32

func (r *RegisterCurbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCurbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCurbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCurbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCurbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCurbufFieldAddrShift = 0
	RegisterCurbufFieldAddrMask  = 0xffffffff
)

// GetAddr Address of the current frame being transmitted by LCDIF.
func (r *RegisterCurbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCurbufFieldAddrMask) >> RegisterCurbufFieldAddrShift)
}

// SetAddr Address of the current frame being transmitted by LCDIF.
func (r *RegisterCurbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCurbufFieldAddrMask)|(uint32(value)<<RegisterCurbufFieldAddrShift))
}

// RegisterNextbufType LCD Interface Next Buffer Address Register
type RegisterNextbufType uint32

func (r *RegisterNextbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNextbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNextbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNextbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNextbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNextbufFieldAddrShift = 0
	RegisterNextbufFieldAddrMask  = 0xffffffff
)

// GetAddr Address of the next frame that will be transmitted by LCDIF.
func (r *RegisterNextbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNextbufFieldAddrMask) >> RegisterNextbufFieldAddrShift)
}

// SetAddr Address of the next frame that will be transmitted by LCDIF.
func (r *RegisterNextbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNextbufFieldAddrMask)|(uint32(value)<<RegisterNextbufFieldAddrShift))
}

// RegisterVdctrl0Type LCDIF VSYNC Mode and Dotclk Mode Control Register0
type RegisterVdctrl0Type uint32

func (r *RegisterVdctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl0FieldVsyncpulsewidthShift = 0
	RegisterVdctrl0FieldVsyncpulsewidthMask  = 0x3ffff
)

// GetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0Type) GetVsyncpulsewidth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldVsyncpulsewidthMask) >> RegisterVdctrl0FieldVsyncpulsewidthShift)
}

// SetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0Type) SetVsyncpulsewidth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldVsyncpulsewidthMask)|(uint32(value)<<RegisterVdctrl0FieldVsyncpulsewidthShift))
}

const (
	RegisterVdctrl0FieldHalflinemodeShift = 18
	RegisterVdctrl0FieldHalflinemodeMask  = 0x40000
)

// GetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0Type) GetHalflinemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldHalflinemodeMask) != 0
}

// SetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0Type) SetHalflinemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldHalflinemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldHalflinemodeMask)
	}
}

const (
	RegisterVdctrl0FieldHalflineShift = 19
	RegisterVdctrl0FieldHalflineMask  = 0x80000
)

// GetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0Type) GetHalfline() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldHalflineMask) != 0
}

// SetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0Type) SetHalfline(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldHalflineMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldHalflineMask)
	}
}

const (
	RegisterVdctrl0FieldVsyncpulsewidthunitShift = 20
	RegisterVdctrl0FieldVsyncpulsewidthunitMask  = 0x100000
)

// GetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0Type) GetVsyncpulsewidthunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldVsyncpulsewidthunitMask) != 0
}

// SetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0Type) SetVsyncpulsewidthunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldVsyncpulsewidthunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldVsyncpulsewidthunitMask)
	}
}

const (
	RegisterVdctrl0FieldVsyncperiodunitShift = 21
	RegisterVdctrl0FieldVsyncperiodunitMask  = 0x200000
)

// GetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0Type) GetVsyncperiodunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldVsyncperiodunitMask) != 0
}

// SetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0Type) SetVsyncperiodunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldVsyncperiodunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldVsyncperiodunitMask)
	}
}

const (
	RegisterVdctrl0FieldEnablepolShift = 24
	RegisterVdctrl0FieldEnablepolMask  = 0x1000000
)

// GetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0Type) GetEnablepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldEnablepolMask) != 0
}

// SetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0Type) SetEnablepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldEnablepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldEnablepolMask)
	}
}

const (
	RegisterVdctrl0FieldDotclkpolShift = 25
	RegisterVdctrl0FieldDotclkpolMask  = 0x2000000
)

// GetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0Type) GetDotclkpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldDotclkpolMask) != 0
}

// SetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0Type) SetDotclkpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldDotclkpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldDotclkpolMask)
	}
}

const (
	RegisterVdctrl0FieldHsyncpolShift = 26
	RegisterVdctrl0FieldHsyncpolMask  = 0x4000000
)

// GetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0Type) GetHsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldHsyncpolMask) != 0
}

// SetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0Type) SetHsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldHsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldHsyncpolMask)
	}
}

const (
	RegisterVdctrl0FieldVsyncpolShift = 27
	RegisterVdctrl0FieldVsyncpolMask  = 0x8000000
)

// GetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0Type) GetVsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldVsyncpolMask) != 0
}

// SetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0Type) SetVsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldVsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldVsyncpolMask)
	}
}

const (
	RegisterVdctrl0FieldEnablepresentShift = 28
	RegisterVdctrl0FieldEnablepresentMask  = 0x10000000
)

// GetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0Type) GetEnablepresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0FieldEnablepresentMask) != 0
}

// SetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0Type) SetEnablepresent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0FieldEnablepresentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0FieldEnablepresentMask)
	}
}

// RegisterVdctrl0setType LCDIF VSYNC Mode and Dotclk Mode Control Register0
type RegisterVdctrl0setType uint32

func (r *RegisterVdctrl0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl0setFieldVsyncpulsewidthShift = 0
	RegisterVdctrl0setFieldVsyncpulsewidthMask  = 0x3ffff
)

// GetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0setType) GetVsyncpulsewidth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldVsyncpulsewidthMask) >> RegisterVdctrl0setFieldVsyncpulsewidthShift)
}

// SetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0setType) SetVsyncpulsewidth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldVsyncpulsewidthMask)|(uint32(value)<<RegisterVdctrl0setFieldVsyncpulsewidthShift))
}

const (
	RegisterVdctrl0setFieldHalflinemodeShift = 18
	RegisterVdctrl0setFieldHalflinemodeMask  = 0x40000
)

// GetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0setType) GetHalflinemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldHalflinemodeMask) != 0
}

// SetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0setType) SetHalflinemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldHalflinemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldHalflinemodeMask)
	}
}

const (
	RegisterVdctrl0setFieldHalflineShift = 19
	RegisterVdctrl0setFieldHalflineMask  = 0x80000
)

// GetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0setType) GetHalfline() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldHalflineMask) != 0
}

// SetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0setType) SetHalfline(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldHalflineMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldHalflineMask)
	}
}

const (
	RegisterVdctrl0setFieldVsyncpulsewidthunitShift = 20
	RegisterVdctrl0setFieldVsyncpulsewidthunitMask  = 0x100000
)

// GetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0setType) GetVsyncpulsewidthunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldVsyncpulsewidthunitMask) != 0
}

// SetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0setType) SetVsyncpulsewidthunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldVsyncpulsewidthunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldVsyncpulsewidthunitMask)
	}
}

const (
	RegisterVdctrl0setFieldVsyncperiodunitShift = 21
	RegisterVdctrl0setFieldVsyncperiodunitMask  = 0x200000
)

// GetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0setType) GetVsyncperiodunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldVsyncperiodunitMask) != 0
}

// SetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0setType) SetVsyncperiodunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldVsyncperiodunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldVsyncperiodunitMask)
	}
}

const (
	RegisterVdctrl0setFieldEnablepolShift = 24
	RegisterVdctrl0setFieldEnablepolMask  = 0x1000000
)

// GetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0setType) GetEnablepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldEnablepolMask) != 0
}

// SetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0setType) SetEnablepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldEnablepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldEnablepolMask)
	}
}

const (
	RegisterVdctrl0setFieldDotclkpolShift = 25
	RegisterVdctrl0setFieldDotclkpolMask  = 0x2000000
)

// GetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0setType) GetDotclkpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldDotclkpolMask) != 0
}

// SetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0setType) SetDotclkpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldDotclkpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldDotclkpolMask)
	}
}

const (
	RegisterVdctrl0setFieldHsyncpolShift = 26
	RegisterVdctrl0setFieldHsyncpolMask  = 0x4000000
)

// GetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0setType) GetHsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldHsyncpolMask) != 0
}

// SetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0setType) SetHsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldHsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldHsyncpolMask)
	}
}

const (
	RegisterVdctrl0setFieldVsyncpolShift = 27
	RegisterVdctrl0setFieldVsyncpolMask  = 0x8000000
)

// GetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0setType) GetVsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldVsyncpolMask) != 0
}

// SetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0setType) SetVsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldVsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldVsyncpolMask)
	}
}

const (
	RegisterVdctrl0setFieldEnablepresentShift = 28
	RegisterVdctrl0setFieldEnablepresentMask  = 0x10000000
)

// GetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0setType) GetEnablepresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0setFieldEnablepresentMask) != 0
}

// SetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0setType) SetEnablepresent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0setFieldEnablepresentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0setFieldEnablepresentMask)
	}
}

// RegisterVdctrl0clrType LCDIF VSYNC Mode and Dotclk Mode Control Register0
type RegisterVdctrl0clrType uint32

func (r *RegisterVdctrl0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl0clrFieldVsyncpulsewidthShift = 0
	RegisterVdctrl0clrFieldVsyncpulsewidthMask  = 0x3ffff
)

// GetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0clrType) GetVsyncpulsewidth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldVsyncpulsewidthMask) >> RegisterVdctrl0clrFieldVsyncpulsewidthShift)
}

// SetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0clrType) SetVsyncpulsewidth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldVsyncpulsewidthMask)|(uint32(value)<<RegisterVdctrl0clrFieldVsyncpulsewidthShift))
}

const (
	RegisterVdctrl0clrFieldHalflinemodeShift = 18
	RegisterVdctrl0clrFieldHalflinemodeMask  = 0x40000
)

// GetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0clrType) GetHalflinemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldHalflinemodeMask) != 0
}

// SetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0clrType) SetHalflinemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldHalflinemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldHalflinemodeMask)
	}
}

const (
	RegisterVdctrl0clrFieldHalflineShift = 19
	RegisterVdctrl0clrFieldHalflineMask  = 0x80000
)

// GetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0clrType) GetHalfline() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldHalflineMask) != 0
}

// SetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0clrType) SetHalfline(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldHalflineMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldHalflineMask)
	}
}

const (
	RegisterVdctrl0clrFieldVsyncpulsewidthunitShift = 20
	RegisterVdctrl0clrFieldVsyncpulsewidthunitMask  = 0x100000
)

// GetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0clrType) GetVsyncpulsewidthunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldVsyncpulsewidthunitMask) != 0
}

// SetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0clrType) SetVsyncpulsewidthunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldVsyncpulsewidthunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldVsyncpulsewidthunitMask)
	}
}

const (
	RegisterVdctrl0clrFieldVsyncperiodunitShift = 21
	RegisterVdctrl0clrFieldVsyncperiodunitMask  = 0x200000
)

// GetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0clrType) GetVsyncperiodunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldVsyncperiodunitMask) != 0
}

// SetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0clrType) SetVsyncperiodunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldVsyncperiodunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldVsyncperiodunitMask)
	}
}

const (
	RegisterVdctrl0clrFieldEnablepolShift = 24
	RegisterVdctrl0clrFieldEnablepolMask  = 0x1000000
)

// GetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0clrType) GetEnablepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldEnablepolMask) != 0
}

// SetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0clrType) SetEnablepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldEnablepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldEnablepolMask)
	}
}

const (
	RegisterVdctrl0clrFieldDotclkpolShift = 25
	RegisterVdctrl0clrFieldDotclkpolMask  = 0x2000000
)

// GetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0clrType) GetDotclkpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldDotclkpolMask) != 0
}

// SetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0clrType) SetDotclkpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldDotclkpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldDotclkpolMask)
	}
}

const (
	RegisterVdctrl0clrFieldHsyncpolShift = 26
	RegisterVdctrl0clrFieldHsyncpolMask  = 0x4000000
)

// GetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0clrType) GetHsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldHsyncpolMask) != 0
}

// SetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0clrType) SetHsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldHsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldHsyncpolMask)
	}
}

const (
	RegisterVdctrl0clrFieldVsyncpolShift = 27
	RegisterVdctrl0clrFieldVsyncpolMask  = 0x8000000
)

// GetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0clrType) GetVsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldVsyncpolMask) != 0
}

// SetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0clrType) SetVsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldVsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldVsyncpolMask)
	}
}

const (
	RegisterVdctrl0clrFieldEnablepresentShift = 28
	RegisterVdctrl0clrFieldEnablepresentMask  = 0x10000000
)

// GetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0clrType) GetEnablepresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0clrFieldEnablepresentMask) != 0
}

// SetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0clrType) SetEnablepresent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0clrFieldEnablepresentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0clrFieldEnablepresentMask)
	}
}

// RegisterVdctrl0togType LCDIF VSYNC Mode and Dotclk Mode Control Register0
type RegisterVdctrl0togType uint32

func (r *RegisterVdctrl0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl0togFieldVsyncpulsewidthShift = 0
	RegisterVdctrl0togFieldVsyncpulsewidthMask  = 0x3ffff
)

// GetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0togType) GetVsyncpulsewidth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldVsyncpulsewidthMask) >> RegisterVdctrl0togFieldVsyncpulsewidthShift)
}

// SetVsyncpulsewidth Number of units for which VSYNC signal is active
func (r *RegisterVdctrl0togType) SetVsyncpulsewidth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldVsyncpulsewidthMask)|(uint32(value)<<RegisterVdctrl0togFieldVsyncpulsewidthShift))
}

const (
	RegisterVdctrl0togFieldHalflinemodeShift = 18
	RegisterVdctrl0togFieldHalflinemodeMask  = 0x40000
)

// GetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0togType) GetHalflinemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldHalflinemodeMask) != 0
}

// SetHalflinemode When this bit is 0, the first field (VSYNC period) will end in half a horizontal line and the second field will begin with half a horizontal line
func (r *RegisterVdctrl0togType) SetHalflinemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldHalflinemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldHalflinemodeMask)
	}
}

const (
	RegisterVdctrl0togFieldHalflineShift = 19
	RegisterVdctrl0togFieldHalflineMask  = 0x80000
)

// GetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0togType) GetHalfline() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldHalflineMask) != 0
}

// SetHalfline Setting this bit to 1 will make the total VSYNC period equal to the VSYNC_PERIOD field plus half the HORIZONTAL_PERIOD field (i
func (r *RegisterVdctrl0togType) SetHalfline(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldHalflineMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldHalflineMask)
	}
}

const (
	RegisterVdctrl0togFieldVsyncpulsewidthunitShift = 20
	RegisterVdctrl0togFieldVsyncpulsewidthunitMask  = 0x100000
)

// GetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0togType) GetVsyncpulsewidthunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldVsyncpulsewidthunitMask) != 0
}

// SetVsyncpulsewidthunit Default 0 for counting VSYNC_PULSE_WIDTH in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0togType) SetVsyncpulsewidthunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldVsyncpulsewidthunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldVsyncpulsewidthunitMask)
	}
}

const (
	RegisterVdctrl0togFieldVsyncperiodunitShift = 21
	RegisterVdctrl0togFieldVsyncperiodunitMask  = 0x200000
)

// GetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0togType) GetVsyncperiodunit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldVsyncperiodunitMask) != 0
}

// SetVsyncperiodunit Default 0 for counting VSYNC_PERIOD in terms of DISPLAY CLOCK (pix_clk) cycles
func (r *RegisterVdctrl0togType) SetVsyncperiodunit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldVsyncperiodunitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldVsyncperiodunitMask)
	}
}

const (
	RegisterVdctrl0togFieldEnablepolShift = 24
	RegisterVdctrl0togFieldEnablepolMask  = 0x1000000
)

// GetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0togType) GetEnablepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldEnablepolMask) != 0
}

// SetEnablepol Default 0 active low during valid data transfer on each horizontal line.
func (r *RegisterVdctrl0togType) SetEnablepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldEnablepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldEnablepolMask)
	}
}

const (
	RegisterVdctrl0togFieldDotclkpolShift = 25
	RegisterVdctrl0togFieldDotclkpolMask  = 0x2000000
)

// GetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0togType) GetDotclkpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldDotclkpolMask) != 0
}

// SetDotclkpol Default is data launched at negative edge of DOTCLK and captured at positive edge
func (r *RegisterVdctrl0togType) SetDotclkpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldDotclkpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldDotclkpolMask)
	}
}

const (
	RegisterVdctrl0togFieldHsyncpolShift = 26
	RegisterVdctrl0togFieldHsyncpolMask  = 0x4000000
)

// GetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0togType) GetHsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldHsyncpolMask) != 0
}

// SetHsyncpol Default 0 active low during HSYNC_PULSE_WIDTH time and will be high during the rest of the HSYNC period
func (r *RegisterVdctrl0togType) SetHsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldHsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldHsyncpolMask)
	}
}

const (
	RegisterVdctrl0togFieldVsyncpolShift = 27
	RegisterVdctrl0togFieldVsyncpolMask  = 0x8000000
)

// GetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0togType) GetVsyncpol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldVsyncpolMask) != 0
}

// SetVsyncpol Default 0 active low during VSYNC_PULSE_WIDTH time and will be high during the rest of the VSYNC period
func (r *RegisterVdctrl0togType) SetVsyncpol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldVsyncpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldVsyncpolMask)
	}
}

const (
	RegisterVdctrl0togFieldEnablepresentShift = 28
	RegisterVdctrl0togFieldEnablepresentMask  = 0x10000000
)

// GetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0togType) GetEnablepresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl0togFieldEnablepresentMask) != 0
}

// SetEnablepresent Setting this bit to 1 will make the hardware generate the ENABLE signal in the DOTCLK mode, thereby making it the true RGB interface along with the remaining three signals VSYNC, HSYNC and DOTCLK
func (r *RegisterVdctrl0togType) SetEnablepresent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl0togFieldEnablepresentMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl0togFieldEnablepresentMask)
	}
}

// RegisterVdctrl1Type LCDIF VSYNC Mode and Dotclk Mode Control Register1
type RegisterVdctrl1Type uint32

func (r *RegisterVdctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl1FieldVsyncperiodShift = 0
	RegisterVdctrl1FieldVsyncperiodMask  = 0xffffffff
)

// GetVsyncperiod Total number of units between two positive or two negative edges of the VSYNC signal
func (r *RegisterVdctrl1Type) GetVsyncperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl1FieldVsyncperiodMask) >> RegisterVdctrl1FieldVsyncperiodShift)
}

// SetVsyncperiod Total number of units between two positive or two negative edges of the VSYNC signal
func (r *RegisterVdctrl1Type) SetVsyncperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl1FieldVsyncperiodMask)|(uint32(value)<<RegisterVdctrl1FieldVsyncperiodShift))
}

// RegisterVdctrl2Type LCDIF VSYNC Mode and Dotclk Mode Control Register2
type RegisterVdctrl2Type uint32

func (r *RegisterVdctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl2FieldHsyncperiodShift = 0
	RegisterVdctrl2FieldHsyncperiodMask  = 0x3ffff
)

// GetHsyncperiod Total number of DISPLAY CLOCK (pix_clk) cycles between two positive or two negative edges of the HSYNC signal
func (r *RegisterVdctrl2Type) GetHsyncperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl2FieldHsyncperiodMask) >> RegisterVdctrl2FieldHsyncperiodShift)
}

// SetHsyncperiod Total number of DISPLAY CLOCK (pix_clk) cycles between two positive or two negative edges of the HSYNC signal
func (r *RegisterVdctrl2Type) SetHsyncperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl2FieldHsyncperiodMask)|(uint32(value)<<RegisterVdctrl2FieldHsyncperiodShift))
}

const (
	RegisterVdctrl2FieldHsyncpulsewidthShift = 18
	RegisterVdctrl2FieldHsyncpulsewidthMask  = 0xfffc0000
)

// GetHsyncpulsewidth Number of DISPLAY CLOCK (pix_clk) cycles for which HSYNC signal is active.
func (r *RegisterVdctrl2Type) GetHsyncpulsewidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl2FieldHsyncpulsewidthMask) >> RegisterVdctrl2FieldHsyncpulsewidthShift)
}

// SetHsyncpulsewidth Number of DISPLAY CLOCK (pix_clk) cycles for which HSYNC signal is active.
func (r *RegisterVdctrl2Type) SetHsyncpulsewidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl2FieldHsyncpulsewidthMask)|(uint32(value)<<RegisterVdctrl2FieldHsyncpulsewidthShift))
}

// RegisterVdctrl3Type LCDIF VSYNC Mode and Dotclk Mode Control Register3
type RegisterVdctrl3Type uint32

func (r *RegisterVdctrl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl3FieldVerticalwaitcntShift = 0
	RegisterVdctrl3FieldVerticalwaitcntMask  = 0xffff
)

// GetVerticalwaitcnt In the VSYNC interface mode, wait for this number of DISPLAY CLOCK (pix_clk) cycles from the falling VSYNC edge (or rising if VSYNC_POL is 1) before starting LCD transactions and is applicable only if WAIT_FOR_VSYNC_EDGE is set
func (r *RegisterVdctrl3Type) GetVerticalwaitcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl3FieldVerticalwaitcntMask) >> RegisterVdctrl3FieldVerticalwaitcntShift)
}

// SetVerticalwaitcnt In the VSYNC interface mode, wait for this number of DISPLAY CLOCK (pix_clk) cycles from the falling VSYNC edge (or rising if VSYNC_POL is 1) before starting LCD transactions and is applicable only if WAIT_FOR_VSYNC_EDGE is set
func (r *RegisterVdctrl3Type) SetVerticalwaitcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl3FieldVerticalwaitcntMask)|(uint32(value)<<RegisterVdctrl3FieldVerticalwaitcntShift))
}

const (
	RegisterVdctrl3FieldHorizontalwaitcntShift = 16
	RegisterVdctrl3FieldHorizontalwaitcntMask  = 0xfff0000
)

// GetHorizontalwaitcnt In the DOTCLK mode, wait for this number of clocks from falling edge (or rising if HSYNC_POL is 1) of HSYNC signal to account for horizontal back porch plus the number of DOTCLKs before the moving picture information begins
func (r *RegisterVdctrl3Type) GetHorizontalwaitcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl3FieldHorizontalwaitcntMask) >> RegisterVdctrl3FieldHorizontalwaitcntShift)
}

// SetHorizontalwaitcnt In the DOTCLK mode, wait for this number of clocks from falling edge (or rising if HSYNC_POL is 1) of HSYNC signal to account for horizontal back porch plus the number of DOTCLKs before the moving picture information begins
func (r *RegisterVdctrl3Type) SetHorizontalwaitcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl3FieldHorizontalwaitcntMask)|(uint32(value)<<RegisterVdctrl3FieldHorizontalwaitcntShift))
}

const (
	RegisterVdctrl3FieldVsynconlyShift = 28
	RegisterVdctrl3FieldVsynconlyMask  = 0x10000000
)

// GetVsynconly This bit must be set to 1 in the VSYNC mode of operation, and 0 in the DOTCLK mode of operation.
func (r *RegisterVdctrl3Type) GetVsynconly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl3FieldVsynconlyMask) != 0
}

// SetVsynconly This bit must be set to 1 in the VSYNC mode of operation, and 0 in the DOTCLK mode of operation.
func (r *RegisterVdctrl3Type) SetVsynconly(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl3FieldVsynconlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl3FieldVsynconlyMask)
	}
}

const (
	RegisterVdctrl3FieldMuxsyncsignalsShift = 29
	RegisterVdctrl3FieldMuxsyncsignalsMask  = 0x20000000
)

// GetMuxsyncsignals When this bit is set, the LCDIF block will internally mux HSYNC with LCD_D14, DOTCLK with LCD_D13 and ENABLE with LCD_D12, otherwise these signals will go out on separate pins
func (r *RegisterVdctrl3Type) GetMuxsyncsignals() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl3FieldMuxsyncsignalsMask) != 0
}

// SetMuxsyncsignals When this bit is set, the LCDIF block will internally mux HSYNC with LCD_D14, DOTCLK with LCD_D13 and ENABLE with LCD_D12, otherwise these signals will go out on separate pins
func (r *RegisterVdctrl3Type) SetMuxsyncsignals(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl3FieldMuxsyncsignalsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl3FieldMuxsyncsignalsMask)
	}
}

// RegisterVdctrl4Type LCDIF VSYNC Mode and Dotclk Mode Control Register4
type RegisterVdctrl4Type uint32

func (r *RegisterVdctrl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVdctrl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVdctrl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVdctrl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVdctrl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVdctrl4FieldDotclkhvaliddatacntShift = 0
	RegisterVdctrl4FieldDotclkhvaliddatacntMask  = 0x3ffff
)

// GetDotclkhvaliddatacnt Total number of DISPLAY CLOCK (pix_clk) cycles on each horizontal line that carry valid data in DOTCLK mode
func (r *RegisterVdctrl4Type) GetDotclkhvaliddatacnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl4FieldDotclkhvaliddatacntMask) >> RegisterVdctrl4FieldDotclkhvaliddatacntShift)
}

// SetDotclkhvaliddatacnt Total number of DISPLAY CLOCK (pix_clk) cycles on each horizontal line that carry valid data in DOTCLK mode
func (r *RegisterVdctrl4Type) SetDotclkhvaliddatacnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl4FieldDotclkhvaliddatacntMask)|(uint32(value)<<RegisterVdctrl4FieldDotclkhvaliddatacntShift))
}

const (
	RegisterVdctrl4FieldSyncsignalsonShift = 18
	RegisterVdctrl4FieldSyncsignalsonMask  = 0x40000
)

// GetSyncsignalson Set this field to 1 if the LCD controller requires that the VSYNC or VSYNC/HSYNC/DOTCLK control signals should be active at least one frame before the data transfers actually start and remain active at least one frame after the data transfers end
func (r *RegisterVdctrl4Type) GetSyncsignalson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl4FieldSyncsignalsonMask) != 0
}

// SetSyncsignalson Set this field to 1 if the LCD controller requires that the VSYNC or VSYNC/HSYNC/DOTCLK control signals should be active at least one frame before the data transfers actually start and remain active at least one frame after the data transfers end
func (r *RegisterVdctrl4Type) SetSyncsignalson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVdctrl4FieldSyncsignalsonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl4FieldSyncsignalsonMask)
	}
}

const (
	RegisterVdctrl4FieldDotclkdlyselShift = 29
	RegisterVdctrl4FieldDotclkdlyselMask  = 0xe0000000
)

// GetDotclkdlysel This bitfield selects the amount of time by which the DOTCLK signal should be delayed before coming out of the LCD_DOTCK pin
func (r *RegisterVdctrl4Type) GetDotclkdlysel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVdctrl4FieldDotclkdlyselMask) >> RegisterVdctrl4FieldDotclkdlyselShift)
}

// SetDotclkdlysel This bitfield selects the amount of time by which the DOTCLK signal should be delayed before coming out of the LCD_DOTCK pin
func (r *RegisterVdctrl4Type) SetDotclkdlysel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVdctrl4FieldDotclkdlyselMask)|(uint32(value)<<RegisterVdctrl4FieldDotclkdlyselShift))
}

// RegisterBmerrorstatType Bus Master Error Status Register
type RegisterBmerrorstatType uint32

func (r *RegisterBmerrorstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBmerrorstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBmerrorstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBmerrorstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBmerrorstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBmerrorstatFieldAddrShift = 0
	RegisterBmerrorstatFieldAddrMask  = 0xffffffff
)

// GetAddr Virtual address at which bus master error occurred.
func (r *RegisterBmerrorstatType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBmerrorstatFieldAddrMask) >> RegisterBmerrorstatFieldAddrShift)
}

// SetAddr Virtual address at which bus master error occurred.
func (r *RegisterBmerrorstatType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmerrorstatFieldAddrMask)|(uint32(value)<<RegisterBmerrorstatFieldAddrShift))
}

// RegisterCrcstatType CRC Status Register
type RegisterCrcstatType uint32

func (r *RegisterCrcstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcstatFieldCrcvalueShift = 0
	RegisterCrcstatFieldCrcvalueMask  = 0xffffffff
)

// GetCrcvalue Calculated CRC value.
func (r *RegisterCrcstatType) GetCrcvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcstatFieldCrcvalueMask) >> RegisterCrcstatFieldCrcvalueShift)
}

// SetCrcvalue Calculated CRC value.
func (r *RegisterCrcstatType) SetCrcvalue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcstatFieldCrcvalueMask)|(uint32(value)<<RegisterCrcstatFieldCrcvalueShift))
}

// RegisterStatType LCD Interface Status Register
type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatFieldLfifocountShift = 0
	RegisterStatFieldLfifocountMask  = 0x1ff
)

// GetLfifocount Read only view of the current count in Latency buffer (LFIFO).
func (r *RegisterStatType) GetLfifocount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLfifocountMask) >> RegisterStatFieldLfifocountShift)
}

const (
	RegisterStatFieldTxfifoemptyShift = 26
	RegisterStatFieldTxfifoemptyMask  = 0x4000000
)

// GetTxfifoempty Read only view of the signals that indicates LCD TXFIFO is empty.
func (r *RegisterStatType) GetTxfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldTxfifoemptyMask) != 0
}

const (
	RegisterStatFieldTxfifofullShift = 27
	RegisterStatFieldTxfifofullMask  = 0x8000000
)

// GetTxfifofull Read only view of the signals that indicates LCD TXFIFO is full.
func (r *RegisterStatType) GetTxfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldTxfifofullMask) != 0
}

const (
	RegisterStatFieldLfifoemptyShift = 28
	RegisterStatFieldLfifoemptyMask  = 0x10000000
)

// GetLfifoempty Read only view of the signals that indicates LCD LFIFO is empty.
func (r *RegisterStatType) GetLfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLfifoemptyMask) != 0
}

const (
	RegisterStatFieldLfifofullShift = 29
	RegisterStatFieldLfifofullMask  = 0x20000000
)

// GetLfifofull Read only view of the signals that indicates LCD LFIFO is full.
func (r *RegisterStatType) GetLfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLfifofullMask) != 0
}

const (
	RegisterStatFieldDmareqShift = 30
	RegisterStatFieldDmareqMask  = 0x40000000
)

// GetDmareq Reflects the current state of the DMA Request line for the LCDIF
func (r *RegisterStatType) GetDmareq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldDmareqMask) != 0
}

const (
	RegisterStatFieldPresentShift = 31
	RegisterStatFieldPresentMask  = 0x80000000
)

// GetPresent 0: LCDIF not present on this product 1: LCDIF is present.
func (r *RegisterStatType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldPresentMask) != 0
}

// RegisterPigeonctrl0Type LCDIF Pigeon Mode Control0 Register
type RegisterPigeonctrl0Type uint32

func (r *RegisterPigeonctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl0FieldFdperiodShift = 0
	RegisterPigeonctrl0FieldFdperiodMask  = 0xfff
)

// GetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0Type) GetFdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0FieldFdperiodMask) >> RegisterPigeonctrl0FieldFdperiodShift)
}

// SetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0Type) SetFdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0FieldFdperiodMask)|(uint32(value)<<RegisterPigeonctrl0FieldFdperiodShift))
}

const (
	RegisterPigeonctrl0FieldLdperiodShift = 16
	RegisterPigeonctrl0FieldLdperiodMask  = 0xfff0000
)

// GetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0Type) GetLdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0FieldLdperiodMask) >> RegisterPigeonctrl0FieldLdperiodShift)
}

// SetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0Type) SetLdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0FieldLdperiodMask)|(uint32(value)<<RegisterPigeonctrl0FieldLdperiodShift))
}

// RegisterPigeonctrl0setType LCDIF Pigeon Mode Control0 Register
type RegisterPigeonctrl0setType uint32

func (r *RegisterPigeonctrl0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl0setFieldFdperiodShift = 0
	RegisterPigeonctrl0setFieldFdperiodMask  = 0xfff
)

// GetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0setType) GetFdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0setFieldFdperiodMask) >> RegisterPigeonctrl0setFieldFdperiodShift)
}

// SetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0setType) SetFdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0setFieldFdperiodMask)|(uint32(value)<<RegisterPigeonctrl0setFieldFdperiodShift))
}

const (
	RegisterPigeonctrl0setFieldLdperiodShift = 16
	RegisterPigeonctrl0setFieldLdperiodMask  = 0xfff0000
)

// GetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0setType) GetLdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0setFieldLdperiodMask) >> RegisterPigeonctrl0setFieldLdperiodShift)
}

// SetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0setType) SetLdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0setFieldLdperiodMask)|(uint32(value)<<RegisterPigeonctrl0setFieldLdperiodShift))
}

// RegisterPigeonctrl0clrType LCDIF Pigeon Mode Control0 Register
type RegisterPigeonctrl0clrType uint32

func (r *RegisterPigeonctrl0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl0clrFieldFdperiodShift = 0
	RegisterPigeonctrl0clrFieldFdperiodMask  = 0xfff
)

// GetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0clrType) GetFdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0clrFieldFdperiodMask) >> RegisterPigeonctrl0clrFieldFdperiodShift)
}

// SetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0clrType) SetFdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0clrFieldFdperiodMask)|(uint32(value)<<RegisterPigeonctrl0clrFieldFdperiodShift))
}

const (
	RegisterPigeonctrl0clrFieldLdperiodShift = 16
	RegisterPigeonctrl0clrFieldLdperiodMask  = 0xfff0000
)

// GetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0clrType) GetLdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0clrFieldLdperiodMask) >> RegisterPigeonctrl0clrFieldLdperiodShift)
}

// SetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0clrType) SetLdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0clrFieldLdperiodMask)|(uint32(value)<<RegisterPigeonctrl0clrFieldLdperiodShift))
}

// RegisterPigeonctrl0togType LCDIF Pigeon Mode Control0 Register
type RegisterPigeonctrl0togType uint32

func (r *RegisterPigeonctrl0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl0togFieldFdperiodShift = 0
	RegisterPigeonctrl0togFieldFdperiodMask  = 0xfff
)

// GetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0togType) GetFdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0togFieldFdperiodMask) >> RegisterPigeonctrl0togFieldFdperiodShift)
}

// SetFdperiod Period of line counter during FD phase
func (r *RegisterPigeonctrl0togType) SetFdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0togFieldFdperiodMask)|(uint32(value)<<RegisterPigeonctrl0togFieldFdperiodShift))
}

const (
	RegisterPigeonctrl0togFieldLdperiodShift = 16
	RegisterPigeonctrl0togFieldLdperiodMask  = 0xfff0000
)

// GetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0togType) GetLdperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl0togFieldLdperiodMask) >> RegisterPigeonctrl0togFieldLdperiodShift)
}

// SetLdperiod Period of pclk counter during LD phase
func (r *RegisterPigeonctrl0togType) SetLdperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl0togFieldLdperiodMask)|(uint32(value)<<RegisterPigeonctrl0togFieldLdperiodShift))
}

// RegisterPigeonctrl1Type LCDIF Pigeon Mode Control1 Register
type RegisterPigeonctrl1Type uint32

func (r *RegisterPigeonctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl1FieldFramecntperiodShift = 0
	RegisterPigeonctrl1FieldFramecntperiodMask  = 0xfff
)

// GetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1Type) GetFramecntperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1FieldFramecntperiodMask) >> RegisterPigeonctrl1FieldFramecntperiodShift)
}

// SetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1Type) SetFramecntperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1FieldFramecntperiodMask)|(uint32(value)<<RegisterPigeonctrl1FieldFramecntperiodShift))
}

const (
	RegisterPigeonctrl1FieldFramecntcyclesShift = 16
	RegisterPigeonctrl1FieldFramecntcyclesMask  = 0xfff0000
)

// GetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1Type) GetFramecntcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1FieldFramecntcyclesMask) >> RegisterPigeonctrl1FieldFramecntcyclesShift)
}

// SetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1Type) SetFramecntcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1FieldFramecntcyclesMask)|(uint32(value)<<RegisterPigeonctrl1FieldFramecntcyclesShift))
}

// RegisterPigeonctrl1setType LCDIF Pigeon Mode Control1 Register
type RegisterPigeonctrl1setType uint32

func (r *RegisterPigeonctrl1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl1setFieldFramecntperiodShift = 0
	RegisterPigeonctrl1setFieldFramecntperiodMask  = 0xfff
)

// GetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1setType) GetFramecntperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1setFieldFramecntperiodMask) >> RegisterPigeonctrl1setFieldFramecntperiodShift)
}

// SetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1setType) SetFramecntperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1setFieldFramecntperiodMask)|(uint32(value)<<RegisterPigeonctrl1setFieldFramecntperiodShift))
}

const (
	RegisterPigeonctrl1setFieldFramecntcyclesShift = 16
	RegisterPigeonctrl1setFieldFramecntcyclesMask  = 0xfff0000
)

// GetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1setType) GetFramecntcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1setFieldFramecntcyclesMask) >> RegisterPigeonctrl1setFieldFramecntcyclesShift)
}

// SetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1setType) SetFramecntcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1setFieldFramecntcyclesMask)|(uint32(value)<<RegisterPigeonctrl1setFieldFramecntcyclesShift))
}

// RegisterPigeonctrl1clrType LCDIF Pigeon Mode Control1 Register
type RegisterPigeonctrl1clrType uint32

func (r *RegisterPigeonctrl1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl1clrFieldFramecntperiodShift = 0
	RegisterPigeonctrl1clrFieldFramecntperiodMask  = 0xfff
)

// GetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1clrType) GetFramecntperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1clrFieldFramecntperiodMask) >> RegisterPigeonctrl1clrFieldFramecntperiodShift)
}

// SetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1clrType) SetFramecntperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1clrFieldFramecntperiodMask)|(uint32(value)<<RegisterPigeonctrl1clrFieldFramecntperiodShift))
}

const (
	RegisterPigeonctrl1clrFieldFramecntcyclesShift = 16
	RegisterPigeonctrl1clrFieldFramecntcyclesMask  = 0xfff0000
)

// GetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1clrType) GetFramecntcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1clrFieldFramecntcyclesMask) >> RegisterPigeonctrl1clrFieldFramecntcyclesShift)
}

// SetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1clrType) SetFramecntcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1clrFieldFramecntcyclesMask)|(uint32(value)<<RegisterPigeonctrl1clrFieldFramecntcyclesShift))
}

// RegisterPigeonctrl1togType LCDIF Pigeon Mode Control1 Register
type RegisterPigeonctrl1togType uint32

func (r *RegisterPigeonctrl1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl1togFieldFramecntperiodShift = 0
	RegisterPigeonctrl1togFieldFramecntperiodMask  = 0xfff
)

// GetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1togType) GetFramecntperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1togFieldFramecntperiodMask) >> RegisterPigeonctrl1togFieldFramecntperiodShift)
}

// SetFramecntperiod Period of frame counter
func (r *RegisterPigeonctrl1togType) SetFramecntperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1togFieldFramecntperiodMask)|(uint32(value)<<RegisterPigeonctrl1togFieldFramecntperiodShift))
}

const (
	RegisterPigeonctrl1togFieldFramecntcyclesShift = 16
	RegisterPigeonctrl1togFieldFramecntcyclesMask  = 0xfff0000
)

// GetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1togType) GetFramecntcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl1togFieldFramecntcyclesMask) >> RegisterPigeonctrl1togFieldFramecntcyclesShift)
}

// SetFramecntcycles Max cycles of frame counter
func (r *RegisterPigeonctrl1togType) SetFramecntcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl1togFieldFramecntcyclesMask)|(uint32(value)<<RegisterPigeonctrl1togFieldFramecntcyclesShift))
}

// RegisterPigeonctrl2Type LCDIF Pigeon Mode Control2 Register
type RegisterPigeonctrl2Type uint32

func (r *RegisterPigeonctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl2FieldPigeondataenShift = 0
	RegisterPigeonctrl2FieldPigeondataenMask  = 0x1
)

// GetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2Type) GetPigeondataen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2FieldPigeondataenMask) != 0
}

// SetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2Type) SetPigeondataen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2FieldPigeondataenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2FieldPigeondataenMask)
	}
}

const (
	RegisterPigeonctrl2FieldPigeonclkgateShift = 1
	RegisterPigeonctrl2FieldPigeonclkgateMask  = 0x2
)

// GetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2Type) GetPigeonclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2FieldPigeonclkgateMask) != 0
}

// SetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2Type) SetPigeonclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2FieldPigeonclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2FieldPigeonclkgateMask)
	}
}

// RegisterPigeonctrl2setType LCDIF Pigeon Mode Control2 Register
type RegisterPigeonctrl2setType uint32

func (r *RegisterPigeonctrl2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl2setFieldPigeondataenShift = 0
	RegisterPigeonctrl2setFieldPigeondataenMask  = 0x1
)

// GetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2setType) GetPigeondataen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2setFieldPigeondataenMask) != 0
}

// SetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2setType) SetPigeondataen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2setFieldPigeondataenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2setFieldPigeondataenMask)
	}
}

const (
	RegisterPigeonctrl2setFieldPigeonclkgateShift = 1
	RegisterPigeonctrl2setFieldPigeonclkgateMask  = 0x2
)

// GetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2setType) GetPigeonclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2setFieldPigeonclkgateMask) != 0
}

// SetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2setType) SetPigeonclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2setFieldPigeonclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2setFieldPigeonclkgateMask)
	}
}

// RegisterPigeonctrl2clrType LCDIF Pigeon Mode Control2 Register
type RegisterPigeonctrl2clrType uint32

func (r *RegisterPigeonctrl2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl2clrFieldPigeondataenShift = 0
	RegisterPigeonctrl2clrFieldPigeondataenMask  = 0x1
)

// GetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2clrType) GetPigeondataen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2clrFieldPigeondataenMask) != 0
}

// SetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2clrType) SetPigeondataen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2clrFieldPigeondataenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2clrFieldPigeondataenMask)
	}
}

const (
	RegisterPigeonctrl2clrFieldPigeonclkgateShift = 1
	RegisterPigeonctrl2clrFieldPigeonclkgateMask  = 0x2
)

// GetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2clrType) GetPigeonclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2clrFieldPigeonclkgateMask) != 0
}

// SetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2clrType) SetPigeonclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2clrFieldPigeonclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2clrFieldPigeonclkgateMask)
	}
}

// RegisterPigeonctrl2togType LCDIF Pigeon Mode Control2 Register
type RegisterPigeonctrl2togType uint32

func (r *RegisterPigeonctrl2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeonctrl2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeonctrl2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeonctrl2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeonctrl2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeonctrl2togFieldPigeondataenShift = 0
	RegisterPigeonctrl2togFieldPigeondataenMask  = 0x1
)

// GetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2togType) GetPigeondataen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2togFieldPigeondataenMask) != 0
}

// SetPigeondataen Pigeon mode data enable
func (r *RegisterPigeonctrl2togType) SetPigeondataen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2togFieldPigeondataenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2togFieldPigeondataenMask)
	}
}

const (
	RegisterPigeonctrl2togFieldPigeonclkgateShift = 1
	RegisterPigeonctrl2togFieldPigeonclkgateMask  = 0x2
)

// GetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2togType) GetPigeonclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeonctrl2togFieldPigeonclkgateMask) != 0
}

// SetPigeonclkgate Pigeon mode dot clock gate enable
func (r *RegisterPigeonctrl2togType) SetPigeonclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeonctrl2togFieldPigeonclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeonctrl2togFieldPigeonclkgateMask)
	}
}

// RegisterPigeon00Type Panel Interface Signal Generator Register
type RegisterPigeon00Type uint32

func (r *RegisterPigeon00Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon00Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon00Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon00Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon00Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon00FieldEnShift = 0
	RegisterPigeon00FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon00Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon00Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon00FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldEnMask)
	}
}

type RegisterPigeon00FieldPolEnumType bool

const (
	// RegisterPigeon00FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon00FieldPolEnumActive_high RegisterPigeon00FieldPolEnumType = false

	// RegisterPigeon00FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon00FieldPolEnumActive_low RegisterPigeon00FieldPolEnumType = true

	RegisterPigeon00FieldPolShift = 1
	RegisterPigeon00FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon00Type) GetPol() RegisterPigeon00FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon00Type) SetPol(value RegisterPigeon00FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon00FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldPolMask)
	}
}

type RegisterPigeon00FieldInc_selEnumType uint8

const (
	// RegisterPigeon00FieldIncselEnumPclk pclk
	RegisterPigeon00FieldIncselEnumPclk RegisterPigeon00FieldInc_selEnumType = 0x0

	// RegisterPigeon00FieldIncselEnumLine Line start pulse
	RegisterPigeon00FieldIncselEnumLine RegisterPigeon00FieldInc_selEnumType = 0x1

	// RegisterPigeon00FieldIncselEnumFrame Frame start pulse
	RegisterPigeon00FieldIncselEnumFrame RegisterPigeon00FieldInc_selEnumType = 0x2

	// RegisterPigeon00FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon00FieldIncselEnumSig_another RegisterPigeon00FieldInc_selEnumType = 0x3

	RegisterPigeon00FieldIncselShift = 2
	RegisterPigeon00FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon00Type) GetIncsel() RegisterPigeon00FieldInc_selEnumType {
	return RegisterPigeon00FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldIncselMask) >> RegisterPigeon00FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon00Type) SetIncsel(value RegisterPigeon00FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldIncselMask)|(uint32(value)<<RegisterPigeon00FieldIncselShift))
}

const (
	RegisterPigeon00FieldOffsetShift = 4
	RegisterPigeon00FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon00Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldOffsetMask) >> RegisterPigeon00FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon00Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldOffsetMask)|(uint32(value)<<RegisterPigeon00FieldOffsetShift))
}

type RegisterPigeon00FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon00FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon00FieldMaskcntselEnumHstate_cnt RegisterPigeon00FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon00FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon00FieldMaskcntselEnumHstate_cycle RegisterPigeon00FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon00FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon00FieldMaskcntselEnumVstate_cnt RegisterPigeon00FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon00FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon00FieldMaskcntselEnumVstate_cycle RegisterPigeon00FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon00FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon00FieldMaskcntselEnumFrame_cnt RegisterPigeon00FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon00FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon00FieldMaskcntselEnumFrame_cycle RegisterPigeon00FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon00FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon00FieldMaskcntselEnumHcnt RegisterPigeon00FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon00FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon00FieldMaskcntselEnumVcnt RegisterPigeon00FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon00FieldMaskcntselShift = 8
	RegisterPigeon00FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon00Type) GetMaskcntsel() RegisterPigeon00FieldMask_cnt_selEnumType {
	return RegisterPigeon00FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldMaskcntselMask) >> RegisterPigeon00FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon00Type) SetMaskcntsel(value RegisterPigeon00FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon00FieldMaskcntselShift))
}

const (
	RegisterPigeon00FieldMaskcntShift = 12
	RegisterPigeon00FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon00Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldMaskcntMask) >> RegisterPigeon00FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon00Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldMaskcntMask)|(uint32(value)<<RegisterPigeon00FieldMaskcntShift))
}

type RegisterPigeon00FieldState_maskEnumType uint8

const (
	// RegisterPigeon00FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon00FieldStatemaskEnumFs RegisterPigeon00FieldState_maskEnumType = 0x1

	// RegisterPigeon00FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon00FieldStatemaskEnumFb RegisterPigeon00FieldState_maskEnumType = 0x2

	// RegisterPigeon00FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon00FieldStatemaskEnumFd RegisterPigeon00FieldState_maskEnumType = 0x4

	// RegisterPigeon00FieldStatemaskEnumFe FRAME END
	RegisterPigeon00FieldStatemaskEnumFe RegisterPigeon00FieldState_maskEnumType = 0x8

	// RegisterPigeon00FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon00FieldStatemaskEnumLs RegisterPigeon00FieldState_maskEnumType = 0x10

	// RegisterPigeon00FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon00FieldStatemaskEnumLb RegisterPigeon00FieldState_maskEnumType = 0x20

	// RegisterPigeon00FieldStatemaskEnumLd LINE DATA
	RegisterPigeon00FieldStatemaskEnumLd RegisterPigeon00FieldState_maskEnumType = 0x40

	// RegisterPigeon00FieldStatemaskEnumLe LINE END
	RegisterPigeon00FieldStatemaskEnumLe RegisterPigeon00FieldState_maskEnumType = 0x80

	RegisterPigeon00FieldStatemaskShift = 24
	RegisterPigeon00FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon00Type) GetStatemask() RegisterPigeon00FieldState_maskEnumType {
	return RegisterPigeon00FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon00FieldStatemaskMask) >> RegisterPigeon00FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon00Type) SetStatemask(value RegisterPigeon00FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon00FieldStatemaskMask)|(uint32(value)<<RegisterPigeon00FieldStatemaskShift))
}

// RegisterPigeon01Type Panel Interface Signal Generator Register
type RegisterPigeon01Type uint32

func (r *RegisterPigeon01Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon01Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon01Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon01Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon01Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon01FieldSet_cntEnumType uint16

const (
	// RegisterPigeon01FieldSetcntEnumStart_active Start as active
	RegisterPigeon01FieldSetcntEnumStart_active RegisterPigeon01FieldSet_cntEnumType = 0x0

	RegisterPigeon01FieldSetcntShift = 0
	RegisterPigeon01FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon01Type) GetSetcnt() RegisterPigeon01FieldSet_cntEnumType {
	return RegisterPigeon01FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon01FieldSetcntMask) >> RegisterPigeon01FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon01Type) SetSetcnt(value RegisterPigeon01FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon01FieldSetcntMask)|(uint32(value)<<RegisterPigeon01FieldSetcntShift))
}

type RegisterPigeon01FieldClr_cntEnumType uint16

const (
	// RegisterPigeon01FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon01FieldClrcntEnumClear_using_mask RegisterPigeon01FieldClr_cntEnumType = 0x0

	RegisterPigeon01FieldClrcntShift = 16
	RegisterPigeon01FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon01Type) GetClrcnt() RegisterPigeon01FieldClr_cntEnumType {
	return RegisterPigeon01FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon01FieldClrcntMask) >> RegisterPigeon01FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon01Type) SetClrcnt(value RegisterPigeon01FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon01FieldClrcntMask)|(uint32(value)<<RegisterPigeon01FieldClrcntShift))
}

// RegisterPigeon02Type Panel Interface Signal Generator Register
type RegisterPigeon02Type uint32

func (r *RegisterPigeon02Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon02Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon02Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon02Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon02Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon02FieldSig_logicEnumType uint8

const (
	// RegisterPigeon02FieldSiglogicEnumDis No logic operation
	RegisterPigeon02FieldSiglogicEnumDis RegisterPigeon02FieldSig_logicEnumType = 0x0

	// RegisterPigeon02FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon02FieldSiglogicEnumAnd RegisterPigeon02FieldSig_logicEnumType = 0x1

	// RegisterPigeon02FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon02FieldSiglogicEnumOr RegisterPigeon02FieldSig_logicEnumType = 0x2

	// RegisterPigeon02FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon02FieldSiglogicEnumMask RegisterPigeon02FieldSig_logicEnumType = 0x3

	RegisterPigeon02FieldSiglogicShift = 0
	RegisterPigeon02FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon02Type) GetSiglogic() RegisterPigeon02FieldSig_logicEnumType {
	return RegisterPigeon02FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon02FieldSiglogicMask) >> RegisterPigeon02FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon02Type) SetSiglogic(value RegisterPigeon02FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon02FieldSiglogicMask)|(uint32(value)<<RegisterPigeon02FieldSiglogicShift))
}

type RegisterPigeon02FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon02FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon02FieldSiganotherEnumClear_using_mask RegisterPigeon02FieldSig_anotherEnumType = 0x0

	RegisterPigeon02FieldSiganotherShift = 4
	RegisterPigeon02FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon02Type) GetSiganother() RegisterPigeon02FieldSig_anotherEnumType {
	return RegisterPigeon02FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon02FieldSiganotherMask) >> RegisterPigeon02FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon02Type) SetSiganother(value RegisterPigeon02FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon02FieldSiganotherMask)|(uint32(value)<<RegisterPigeon02FieldSiganotherShift))
}

// RegisterPigeon10Type Panel Interface Signal Generator Register
type RegisterPigeon10Type uint32

func (r *RegisterPigeon10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon10FieldEnShift = 0
	RegisterPigeon10FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon10Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon10Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon10FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldEnMask)
	}
}

type RegisterPigeon10FieldPolEnumType bool

const (
	// RegisterPigeon10FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon10FieldPolEnumActive_high RegisterPigeon10FieldPolEnumType = false

	// RegisterPigeon10FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon10FieldPolEnumActive_low RegisterPigeon10FieldPolEnumType = true

	RegisterPigeon10FieldPolShift = 1
	RegisterPigeon10FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon10Type) GetPol() RegisterPigeon10FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon10Type) SetPol(value RegisterPigeon10FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon10FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldPolMask)
	}
}

type RegisterPigeon10FieldInc_selEnumType uint8

const (
	// RegisterPigeon10FieldIncselEnumPclk pclk
	RegisterPigeon10FieldIncselEnumPclk RegisterPigeon10FieldInc_selEnumType = 0x0

	// RegisterPigeon10FieldIncselEnumLine Line start pulse
	RegisterPigeon10FieldIncselEnumLine RegisterPigeon10FieldInc_selEnumType = 0x1

	// RegisterPigeon10FieldIncselEnumFrame Frame start pulse
	RegisterPigeon10FieldIncselEnumFrame RegisterPigeon10FieldInc_selEnumType = 0x2

	// RegisterPigeon10FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon10FieldIncselEnumSig_another RegisterPigeon10FieldInc_selEnumType = 0x3

	RegisterPigeon10FieldIncselShift = 2
	RegisterPigeon10FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon10Type) GetIncsel() RegisterPigeon10FieldInc_selEnumType {
	return RegisterPigeon10FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldIncselMask) >> RegisterPigeon10FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon10Type) SetIncsel(value RegisterPigeon10FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldIncselMask)|(uint32(value)<<RegisterPigeon10FieldIncselShift))
}

const (
	RegisterPigeon10FieldOffsetShift = 4
	RegisterPigeon10FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon10Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldOffsetMask) >> RegisterPigeon10FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon10Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldOffsetMask)|(uint32(value)<<RegisterPigeon10FieldOffsetShift))
}

type RegisterPigeon10FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon10FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon10FieldMaskcntselEnumHstate_cnt RegisterPigeon10FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon10FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon10FieldMaskcntselEnumHstate_cycle RegisterPigeon10FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon10FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon10FieldMaskcntselEnumVstate_cnt RegisterPigeon10FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon10FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon10FieldMaskcntselEnumVstate_cycle RegisterPigeon10FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon10FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon10FieldMaskcntselEnumFrame_cnt RegisterPigeon10FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon10FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon10FieldMaskcntselEnumFrame_cycle RegisterPigeon10FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon10FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon10FieldMaskcntselEnumHcnt RegisterPigeon10FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon10FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon10FieldMaskcntselEnumVcnt RegisterPigeon10FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon10FieldMaskcntselShift = 8
	RegisterPigeon10FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon10Type) GetMaskcntsel() RegisterPigeon10FieldMask_cnt_selEnumType {
	return RegisterPigeon10FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldMaskcntselMask) >> RegisterPigeon10FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon10Type) SetMaskcntsel(value RegisterPigeon10FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon10FieldMaskcntselShift))
}

const (
	RegisterPigeon10FieldMaskcntShift = 12
	RegisterPigeon10FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon10Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldMaskcntMask) >> RegisterPigeon10FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon10Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldMaskcntMask)|(uint32(value)<<RegisterPigeon10FieldMaskcntShift))
}

type RegisterPigeon10FieldState_maskEnumType uint8

const (
	// RegisterPigeon10FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon10FieldStatemaskEnumFs RegisterPigeon10FieldState_maskEnumType = 0x1

	// RegisterPigeon10FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon10FieldStatemaskEnumFb RegisterPigeon10FieldState_maskEnumType = 0x2

	// RegisterPigeon10FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon10FieldStatemaskEnumFd RegisterPigeon10FieldState_maskEnumType = 0x4

	// RegisterPigeon10FieldStatemaskEnumFe FRAME END
	RegisterPigeon10FieldStatemaskEnumFe RegisterPigeon10FieldState_maskEnumType = 0x8

	// RegisterPigeon10FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon10FieldStatemaskEnumLs RegisterPigeon10FieldState_maskEnumType = 0x10

	// RegisterPigeon10FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon10FieldStatemaskEnumLb RegisterPigeon10FieldState_maskEnumType = 0x20

	// RegisterPigeon10FieldStatemaskEnumLd LINE DATA
	RegisterPigeon10FieldStatemaskEnumLd RegisterPigeon10FieldState_maskEnumType = 0x40

	// RegisterPigeon10FieldStatemaskEnumLe LINE END
	RegisterPigeon10FieldStatemaskEnumLe RegisterPigeon10FieldState_maskEnumType = 0x80

	RegisterPigeon10FieldStatemaskShift = 24
	RegisterPigeon10FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon10Type) GetStatemask() RegisterPigeon10FieldState_maskEnumType {
	return RegisterPigeon10FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon10FieldStatemaskMask) >> RegisterPigeon10FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon10Type) SetStatemask(value RegisterPigeon10FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon10FieldStatemaskMask)|(uint32(value)<<RegisterPigeon10FieldStatemaskShift))
}

// RegisterPigeon11Type Panel Interface Signal Generator Register
type RegisterPigeon11Type uint32

func (r *RegisterPigeon11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon11FieldSet_cntEnumType uint16

const (
	// RegisterPigeon11FieldSetcntEnumStart_active Start as active
	RegisterPigeon11FieldSetcntEnumStart_active RegisterPigeon11FieldSet_cntEnumType = 0x0

	RegisterPigeon11FieldSetcntShift = 0
	RegisterPigeon11FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon11Type) GetSetcnt() RegisterPigeon11FieldSet_cntEnumType {
	return RegisterPigeon11FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon11FieldSetcntMask) >> RegisterPigeon11FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon11Type) SetSetcnt(value RegisterPigeon11FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon11FieldSetcntMask)|(uint32(value)<<RegisterPigeon11FieldSetcntShift))
}

type RegisterPigeon11FieldClr_cntEnumType uint16

const (
	// RegisterPigeon11FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon11FieldClrcntEnumClear_using_mask RegisterPigeon11FieldClr_cntEnumType = 0x0

	RegisterPigeon11FieldClrcntShift = 16
	RegisterPigeon11FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon11Type) GetClrcnt() RegisterPigeon11FieldClr_cntEnumType {
	return RegisterPigeon11FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon11FieldClrcntMask) >> RegisterPigeon11FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon11Type) SetClrcnt(value RegisterPigeon11FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon11FieldClrcntMask)|(uint32(value)<<RegisterPigeon11FieldClrcntShift))
}

// RegisterPigeon12Type Panel Interface Signal Generator Register
type RegisterPigeon12Type uint32

func (r *RegisterPigeon12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon12FieldSig_logicEnumType uint8

const (
	// RegisterPigeon12FieldSiglogicEnumDis No logic operation
	RegisterPigeon12FieldSiglogicEnumDis RegisterPigeon12FieldSig_logicEnumType = 0x0

	// RegisterPigeon12FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon12FieldSiglogicEnumAnd RegisterPigeon12FieldSig_logicEnumType = 0x1

	// RegisterPigeon12FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon12FieldSiglogicEnumOr RegisterPigeon12FieldSig_logicEnumType = 0x2

	// RegisterPigeon12FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon12FieldSiglogicEnumMask RegisterPigeon12FieldSig_logicEnumType = 0x3

	RegisterPigeon12FieldSiglogicShift = 0
	RegisterPigeon12FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon12Type) GetSiglogic() RegisterPigeon12FieldSig_logicEnumType {
	return RegisterPigeon12FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon12FieldSiglogicMask) >> RegisterPigeon12FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon12Type) SetSiglogic(value RegisterPigeon12FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon12FieldSiglogicMask)|(uint32(value)<<RegisterPigeon12FieldSiglogicShift))
}

type RegisterPigeon12FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon12FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon12FieldSiganotherEnumClear_using_mask RegisterPigeon12FieldSig_anotherEnumType = 0x0

	RegisterPigeon12FieldSiganotherShift = 4
	RegisterPigeon12FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon12Type) GetSiganother() RegisterPigeon12FieldSig_anotherEnumType {
	return RegisterPigeon12FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon12FieldSiganotherMask) >> RegisterPigeon12FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon12Type) SetSiganother(value RegisterPigeon12FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon12FieldSiganotherMask)|(uint32(value)<<RegisterPigeon12FieldSiganotherShift))
}

// RegisterPigeon20Type Panel Interface Signal Generator Register
type RegisterPigeon20Type uint32

func (r *RegisterPigeon20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon20FieldEnShift = 0
	RegisterPigeon20FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon20Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon20Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon20FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldEnMask)
	}
}

type RegisterPigeon20FieldPolEnumType bool

const (
	// RegisterPigeon20FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon20FieldPolEnumActive_high RegisterPigeon20FieldPolEnumType = false

	// RegisterPigeon20FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon20FieldPolEnumActive_low RegisterPigeon20FieldPolEnumType = true

	RegisterPigeon20FieldPolShift = 1
	RegisterPigeon20FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon20Type) GetPol() RegisterPigeon20FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon20Type) SetPol(value RegisterPigeon20FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon20FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldPolMask)
	}
}

type RegisterPigeon20FieldInc_selEnumType uint8

const (
	// RegisterPigeon20FieldIncselEnumPclk pclk
	RegisterPigeon20FieldIncselEnumPclk RegisterPigeon20FieldInc_selEnumType = 0x0

	// RegisterPigeon20FieldIncselEnumLine Line start pulse
	RegisterPigeon20FieldIncselEnumLine RegisterPigeon20FieldInc_selEnumType = 0x1

	// RegisterPigeon20FieldIncselEnumFrame Frame start pulse
	RegisterPigeon20FieldIncselEnumFrame RegisterPigeon20FieldInc_selEnumType = 0x2

	// RegisterPigeon20FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon20FieldIncselEnumSig_another RegisterPigeon20FieldInc_selEnumType = 0x3

	RegisterPigeon20FieldIncselShift = 2
	RegisterPigeon20FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon20Type) GetIncsel() RegisterPigeon20FieldInc_selEnumType {
	return RegisterPigeon20FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldIncselMask) >> RegisterPigeon20FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon20Type) SetIncsel(value RegisterPigeon20FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldIncselMask)|(uint32(value)<<RegisterPigeon20FieldIncselShift))
}

const (
	RegisterPigeon20FieldOffsetShift = 4
	RegisterPigeon20FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon20Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldOffsetMask) >> RegisterPigeon20FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon20Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldOffsetMask)|(uint32(value)<<RegisterPigeon20FieldOffsetShift))
}

type RegisterPigeon20FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon20FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon20FieldMaskcntselEnumHstate_cnt RegisterPigeon20FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon20FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon20FieldMaskcntselEnumHstate_cycle RegisterPigeon20FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon20FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon20FieldMaskcntselEnumVstate_cnt RegisterPigeon20FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon20FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon20FieldMaskcntselEnumVstate_cycle RegisterPigeon20FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon20FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon20FieldMaskcntselEnumFrame_cnt RegisterPigeon20FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon20FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon20FieldMaskcntselEnumFrame_cycle RegisterPigeon20FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon20FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon20FieldMaskcntselEnumHcnt RegisterPigeon20FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon20FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon20FieldMaskcntselEnumVcnt RegisterPigeon20FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon20FieldMaskcntselShift = 8
	RegisterPigeon20FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon20Type) GetMaskcntsel() RegisterPigeon20FieldMask_cnt_selEnumType {
	return RegisterPigeon20FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldMaskcntselMask) >> RegisterPigeon20FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon20Type) SetMaskcntsel(value RegisterPigeon20FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon20FieldMaskcntselShift))
}

const (
	RegisterPigeon20FieldMaskcntShift = 12
	RegisterPigeon20FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon20Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldMaskcntMask) >> RegisterPigeon20FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon20Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldMaskcntMask)|(uint32(value)<<RegisterPigeon20FieldMaskcntShift))
}

type RegisterPigeon20FieldState_maskEnumType uint8

const (
	// RegisterPigeon20FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon20FieldStatemaskEnumFs RegisterPigeon20FieldState_maskEnumType = 0x1

	// RegisterPigeon20FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon20FieldStatemaskEnumFb RegisterPigeon20FieldState_maskEnumType = 0x2

	// RegisterPigeon20FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon20FieldStatemaskEnumFd RegisterPigeon20FieldState_maskEnumType = 0x4

	// RegisterPigeon20FieldStatemaskEnumFe FRAME END
	RegisterPigeon20FieldStatemaskEnumFe RegisterPigeon20FieldState_maskEnumType = 0x8

	// RegisterPigeon20FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon20FieldStatemaskEnumLs RegisterPigeon20FieldState_maskEnumType = 0x10

	// RegisterPigeon20FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon20FieldStatemaskEnumLb RegisterPigeon20FieldState_maskEnumType = 0x20

	// RegisterPigeon20FieldStatemaskEnumLd LINE DATA
	RegisterPigeon20FieldStatemaskEnumLd RegisterPigeon20FieldState_maskEnumType = 0x40

	// RegisterPigeon20FieldStatemaskEnumLe LINE END
	RegisterPigeon20FieldStatemaskEnumLe RegisterPigeon20FieldState_maskEnumType = 0x80

	RegisterPigeon20FieldStatemaskShift = 24
	RegisterPigeon20FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon20Type) GetStatemask() RegisterPigeon20FieldState_maskEnumType {
	return RegisterPigeon20FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon20FieldStatemaskMask) >> RegisterPigeon20FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon20Type) SetStatemask(value RegisterPigeon20FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon20FieldStatemaskMask)|(uint32(value)<<RegisterPigeon20FieldStatemaskShift))
}

// RegisterPigeon21Type Panel Interface Signal Generator Register
type RegisterPigeon21Type uint32

func (r *RegisterPigeon21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon21FieldSet_cntEnumType uint16

const (
	// RegisterPigeon21FieldSetcntEnumStart_active Start as active
	RegisterPigeon21FieldSetcntEnumStart_active RegisterPigeon21FieldSet_cntEnumType = 0x0

	RegisterPigeon21FieldSetcntShift = 0
	RegisterPigeon21FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon21Type) GetSetcnt() RegisterPigeon21FieldSet_cntEnumType {
	return RegisterPigeon21FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon21FieldSetcntMask) >> RegisterPigeon21FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon21Type) SetSetcnt(value RegisterPigeon21FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon21FieldSetcntMask)|(uint32(value)<<RegisterPigeon21FieldSetcntShift))
}

type RegisterPigeon21FieldClr_cntEnumType uint16

const (
	// RegisterPigeon21FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon21FieldClrcntEnumClear_using_mask RegisterPigeon21FieldClr_cntEnumType = 0x0

	RegisterPigeon21FieldClrcntShift = 16
	RegisterPigeon21FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon21Type) GetClrcnt() RegisterPigeon21FieldClr_cntEnumType {
	return RegisterPigeon21FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon21FieldClrcntMask) >> RegisterPigeon21FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon21Type) SetClrcnt(value RegisterPigeon21FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon21FieldClrcntMask)|(uint32(value)<<RegisterPigeon21FieldClrcntShift))
}

// RegisterPigeon22Type Panel Interface Signal Generator Register
type RegisterPigeon22Type uint32

func (r *RegisterPigeon22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon22FieldSig_logicEnumType uint8

const (
	// RegisterPigeon22FieldSiglogicEnumDis No logic operation
	RegisterPigeon22FieldSiglogicEnumDis RegisterPigeon22FieldSig_logicEnumType = 0x0

	// RegisterPigeon22FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon22FieldSiglogicEnumAnd RegisterPigeon22FieldSig_logicEnumType = 0x1

	// RegisterPigeon22FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon22FieldSiglogicEnumOr RegisterPigeon22FieldSig_logicEnumType = 0x2

	// RegisterPigeon22FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon22FieldSiglogicEnumMask RegisterPigeon22FieldSig_logicEnumType = 0x3

	RegisterPigeon22FieldSiglogicShift = 0
	RegisterPigeon22FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon22Type) GetSiglogic() RegisterPigeon22FieldSig_logicEnumType {
	return RegisterPigeon22FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon22FieldSiglogicMask) >> RegisterPigeon22FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon22Type) SetSiglogic(value RegisterPigeon22FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon22FieldSiglogicMask)|(uint32(value)<<RegisterPigeon22FieldSiglogicShift))
}

type RegisterPigeon22FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon22FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon22FieldSiganotherEnumClear_using_mask RegisterPigeon22FieldSig_anotherEnumType = 0x0

	RegisterPigeon22FieldSiganotherShift = 4
	RegisterPigeon22FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon22Type) GetSiganother() RegisterPigeon22FieldSig_anotherEnumType {
	return RegisterPigeon22FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon22FieldSiganotherMask) >> RegisterPigeon22FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon22Type) SetSiganother(value RegisterPigeon22FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon22FieldSiganotherMask)|(uint32(value)<<RegisterPigeon22FieldSiganotherShift))
}

// RegisterPigeon30Type Panel Interface Signal Generator Register
type RegisterPigeon30Type uint32

func (r *RegisterPigeon30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon30FieldEnShift = 0
	RegisterPigeon30FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon30Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon30Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon30FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldEnMask)
	}
}

type RegisterPigeon30FieldPolEnumType bool

const (
	// RegisterPigeon30FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon30FieldPolEnumActive_high RegisterPigeon30FieldPolEnumType = false

	// RegisterPigeon30FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon30FieldPolEnumActive_low RegisterPigeon30FieldPolEnumType = true

	RegisterPigeon30FieldPolShift = 1
	RegisterPigeon30FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon30Type) GetPol() RegisterPigeon30FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon30Type) SetPol(value RegisterPigeon30FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon30FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldPolMask)
	}
}

type RegisterPigeon30FieldInc_selEnumType uint8

const (
	// RegisterPigeon30FieldIncselEnumPclk pclk
	RegisterPigeon30FieldIncselEnumPclk RegisterPigeon30FieldInc_selEnumType = 0x0

	// RegisterPigeon30FieldIncselEnumLine Line start pulse
	RegisterPigeon30FieldIncselEnumLine RegisterPigeon30FieldInc_selEnumType = 0x1

	// RegisterPigeon30FieldIncselEnumFrame Frame start pulse
	RegisterPigeon30FieldIncselEnumFrame RegisterPigeon30FieldInc_selEnumType = 0x2

	// RegisterPigeon30FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon30FieldIncselEnumSig_another RegisterPigeon30FieldInc_selEnumType = 0x3

	RegisterPigeon30FieldIncselShift = 2
	RegisterPigeon30FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon30Type) GetIncsel() RegisterPigeon30FieldInc_selEnumType {
	return RegisterPigeon30FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldIncselMask) >> RegisterPigeon30FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon30Type) SetIncsel(value RegisterPigeon30FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldIncselMask)|(uint32(value)<<RegisterPigeon30FieldIncselShift))
}

const (
	RegisterPigeon30FieldOffsetShift = 4
	RegisterPigeon30FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon30Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldOffsetMask) >> RegisterPigeon30FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon30Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldOffsetMask)|(uint32(value)<<RegisterPigeon30FieldOffsetShift))
}

type RegisterPigeon30FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon30FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon30FieldMaskcntselEnumHstate_cnt RegisterPigeon30FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon30FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon30FieldMaskcntselEnumHstate_cycle RegisterPigeon30FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon30FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon30FieldMaskcntselEnumVstate_cnt RegisterPigeon30FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon30FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon30FieldMaskcntselEnumVstate_cycle RegisterPigeon30FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon30FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon30FieldMaskcntselEnumFrame_cnt RegisterPigeon30FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon30FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon30FieldMaskcntselEnumFrame_cycle RegisterPigeon30FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon30FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon30FieldMaskcntselEnumHcnt RegisterPigeon30FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon30FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon30FieldMaskcntselEnumVcnt RegisterPigeon30FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon30FieldMaskcntselShift = 8
	RegisterPigeon30FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon30Type) GetMaskcntsel() RegisterPigeon30FieldMask_cnt_selEnumType {
	return RegisterPigeon30FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldMaskcntselMask) >> RegisterPigeon30FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon30Type) SetMaskcntsel(value RegisterPigeon30FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon30FieldMaskcntselShift))
}

const (
	RegisterPigeon30FieldMaskcntShift = 12
	RegisterPigeon30FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon30Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldMaskcntMask) >> RegisterPigeon30FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon30Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldMaskcntMask)|(uint32(value)<<RegisterPigeon30FieldMaskcntShift))
}

type RegisterPigeon30FieldState_maskEnumType uint8

const (
	// RegisterPigeon30FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon30FieldStatemaskEnumFs RegisterPigeon30FieldState_maskEnumType = 0x1

	// RegisterPigeon30FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon30FieldStatemaskEnumFb RegisterPigeon30FieldState_maskEnumType = 0x2

	// RegisterPigeon30FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon30FieldStatemaskEnumFd RegisterPigeon30FieldState_maskEnumType = 0x4

	// RegisterPigeon30FieldStatemaskEnumFe FRAME END
	RegisterPigeon30FieldStatemaskEnumFe RegisterPigeon30FieldState_maskEnumType = 0x8

	// RegisterPigeon30FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon30FieldStatemaskEnumLs RegisterPigeon30FieldState_maskEnumType = 0x10

	// RegisterPigeon30FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon30FieldStatemaskEnumLb RegisterPigeon30FieldState_maskEnumType = 0x20

	// RegisterPigeon30FieldStatemaskEnumLd LINE DATA
	RegisterPigeon30FieldStatemaskEnumLd RegisterPigeon30FieldState_maskEnumType = 0x40

	// RegisterPigeon30FieldStatemaskEnumLe LINE END
	RegisterPigeon30FieldStatemaskEnumLe RegisterPigeon30FieldState_maskEnumType = 0x80

	RegisterPigeon30FieldStatemaskShift = 24
	RegisterPigeon30FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon30Type) GetStatemask() RegisterPigeon30FieldState_maskEnumType {
	return RegisterPigeon30FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon30FieldStatemaskMask) >> RegisterPigeon30FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon30Type) SetStatemask(value RegisterPigeon30FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon30FieldStatemaskMask)|(uint32(value)<<RegisterPigeon30FieldStatemaskShift))
}

// RegisterPigeon31Type Panel Interface Signal Generator Register
type RegisterPigeon31Type uint32

func (r *RegisterPigeon31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon31FieldSet_cntEnumType uint16

const (
	// RegisterPigeon31FieldSetcntEnumStart_active Start as active
	RegisterPigeon31FieldSetcntEnumStart_active RegisterPigeon31FieldSet_cntEnumType = 0x0

	RegisterPigeon31FieldSetcntShift = 0
	RegisterPigeon31FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon31Type) GetSetcnt() RegisterPigeon31FieldSet_cntEnumType {
	return RegisterPigeon31FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon31FieldSetcntMask) >> RegisterPigeon31FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon31Type) SetSetcnt(value RegisterPigeon31FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon31FieldSetcntMask)|(uint32(value)<<RegisterPigeon31FieldSetcntShift))
}

type RegisterPigeon31FieldClr_cntEnumType uint16

const (
	// RegisterPigeon31FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon31FieldClrcntEnumClear_using_mask RegisterPigeon31FieldClr_cntEnumType = 0x0

	RegisterPigeon31FieldClrcntShift = 16
	RegisterPigeon31FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon31Type) GetClrcnt() RegisterPigeon31FieldClr_cntEnumType {
	return RegisterPigeon31FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon31FieldClrcntMask) >> RegisterPigeon31FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon31Type) SetClrcnt(value RegisterPigeon31FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon31FieldClrcntMask)|(uint32(value)<<RegisterPigeon31FieldClrcntShift))
}

// RegisterPigeon32Type Panel Interface Signal Generator Register
type RegisterPigeon32Type uint32

func (r *RegisterPigeon32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon32FieldSig_logicEnumType uint8

const (
	// RegisterPigeon32FieldSiglogicEnumDis No logic operation
	RegisterPigeon32FieldSiglogicEnumDis RegisterPigeon32FieldSig_logicEnumType = 0x0

	// RegisterPigeon32FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon32FieldSiglogicEnumAnd RegisterPigeon32FieldSig_logicEnumType = 0x1

	// RegisterPigeon32FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon32FieldSiglogicEnumOr RegisterPigeon32FieldSig_logicEnumType = 0x2

	// RegisterPigeon32FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon32FieldSiglogicEnumMask RegisterPigeon32FieldSig_logicEnumType = 0x3

	RegisterPigeon32FieldSiglogicShift = 0
	RegisterPigeon32FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon32Type) GetSiglogic() RegisterPigeon32FieldSig_logicEnumType {
	return RegisterPigeon32FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon32FieldSiglogicMask) >> RegisterPigeon32FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon32Type) SetSiglogic(value RegisterPigeon32FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon32FieldSiglogicMask)|(uint32(value)<<RegisterPigeon32FieldSiglogicShift))
}

type RegisterPigeon32FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon32FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon32FieldSiganotherEnumClear_using_mask RegisterPigeon32FieldSig_anotherEnumType = 0x0

	RegisterPigeon32FieldSiganotherShift = 4
	RegisterPigeon32FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon32Type) GetSiganother() RegisterPigeon32FieldSig_anotherEnumType {
	return RegisterPigeon32FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon32FieldSiganotherMask) >> RegisterPigeon32FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon32Type) SetSiganother(value RegisterPigeon32FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon32FieldSiganotherMask)|(uint32(value)<<RegisterPigeon32FieldSiganotherShift))
}

// RegisterPigeon40Type Panel Interface Signal Generator Register
type RegisterPigeon40Type uint32

func (r *RegisterPigeon40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon40FieldEnShift = 0
	RegisterPigeon40FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon40Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon40Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon40FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldEnMask)
	}
}

type RegisterPigeon40FieldPolEnumType bool

const (
	// RegisterPigeon40FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon40FieldPolEnumActive_high RegisterPigeon40FieldPolEnumType = false

	// RegisterPigeon40FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon40FieldPolEnumActive_low RegisterPigeon40FieldPolEnumType = true

	RegisterPigeon40FieldPolShift = 1
	RegisterPigeon40FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon40Type) GetPol() RegisterPigeon40FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon40Type) SetPol(value RegisterPigeon40FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon40FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldPolMask)
	}
}

type RegisterPigeon40FieldInc_selEnumType uint8

const (
	// RegisterPigeon40FieldIncselEnumPclk pclk
	RegisterPigeon40FieldIncselEnumPclk RegisterPigeon40FieldInc_selEnumType = 0x0

	// RegisterPigeon40FieldIncselEnumLine Line start pulse
	RegisterPigeon40FieldIncselEnumLine RegisterPigeon40FieldInc_selEnumType = 0x1

	// RegisterPigeon40FieldIncselEnumFrame Frame start pulse
	RegisterPigeon40FieldIncselEnumFrame RegisterPigeon40FieldInc_selEnumType = 0x2

	// RegisterPigeon40FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon40FieldIncselEnumSig_another RegisterPigeon40FieldInc_selEnumType = 0x3

	RegisterPigeon40FieldIncselShift = 2
	RegisterPigeon40FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon40Type) GetIncsel() RegisterPigeon40FieldInc_selEnumType {
	return RegisterPigeon40FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldIncselMask) >> RegisterPigeon40FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon40Type) SetIncsel(value RegisterPigeon40FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldIncselMask)|(uint32(value)<<RegisterPigeon40FieldIncselShift))
}

const (
	RegisterPigeon40FieldOffsetShift = 4
	RegisterPigeon40FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon40Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldOffsetMask) >> RegisterPigeon40FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon40Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldOffsetMask)|(uint32(value)<<RegisterPigeon40FieldOffsetShift))
}

type RegisterPigeon40FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon40FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon40FieldMaskcntselEnumHstate_cnt RegisterPigeon40FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon40FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon40FieldMaskcntselEnumHstate_cycle RegisterPigeon40FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon40FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon40FieldMaskcntselEnumVstate_cnt RegisterPigeon40FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon40FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon40FieldMaskcntselEnumVstate_cycle RegisterPigeon40FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon40FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon40FieldMaskcntselEnumFrame_cnt RegisterPigeon40FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon40FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon40FieldMaskcntselEnumFrame_cycle RegisterPigeon40FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon40FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon40FieldMaskcntselEnumHcnt RegisterPigeon40FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon40FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon40FieldMaskcntselEnumVcnt RegisterPigeon40FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon40FieldMaskcntselShift = 8
	RegisterPigeon40FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon40Type) GetMaskcntsel() RegisterPigeon40FieldMask_cnt_selEnumType {
	return RegisterPigeon40FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldMaskcntselMask) >> RegisterPigeon40FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon40Type) SetMaskcntsel(value RegisterPigeon40FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon40FieldMaskcntselShift))
}

const (
	RegisterPigeon40FieldMaskcntShift = 12
	RegisterPigeon40FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon40Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldMaskcntMask) >> RegisterPigeon40FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon40Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldMaskcntMask)|(uint32(value)<<RegisterPigeon40FieldMaskcntShift))
}

type RegisterPigeon40FieldState_maskEnumType uint8

const (
	// RegisterPigeon40FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon40FieldStatemaskEnumFs RegisterPigeon40FieldState_maskEnumType = 0x1

	// RegisterPigeon40FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon40FieldStatemaskEnumFb RegisterPigeon40FieldState_maskEnumType = 0x2

	// RegisterPigeon40FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon40FieldStatemaskEnumFd RegisterPigeon40FieldState_maskEnumType = 0x4

	// RegisterPigeon40FieldStatemaskEnumFe FRAME END
	RegisterPigeon40FieldStatemaskEnumFe RegisterPigeon40FieldState_maskEnumType = 0x8

	// RegisterPigeon40FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon40FieldStatemaskEnumLs RegisterPigeon40FieldState_maskEnumType = 0x10

	// RegisterPigeon40FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon40FieldStatemaskEnumLb RegisterPigeon40FieldState_maskEnumType = 0x20

	// RegisterPigeon40FieldStatemaskEnumLd LINE DATA
	RegisterPigeon40FieldStatemaskEnumLd RegisterPigeon40FieldState_maskEnumType = 0x40

	// RegisterPigeon40FieldStatemaskEnumLe LINE END
	RegisterPigeon40FieldStatemaskEnumLe RegisterPigeon40FieldState_maskEnumType = 0x80

	RegisterPigeon40FieldStatemaskShift = 24
	RegisterPigeon40FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon40Type) GetStatemask() RegisterPigeon40FieldState_maskEnumType {
	return RegisterPigeon40FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon40FieldStatemaskMask) >> RegisterPigeon40FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon40Type) SetStatemask(value RegisterPigeon40FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon40FieldStatemaskMask)|(uint32(value)<<RegisterPigeon40FieldStatemaskShift))
}

// RegisterPigeon41Type Panel Interface Signal Generator Register
type RegisterPigeon41Type uint32

func (r *RegisterPigeon41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon41FieldSet_cntEnumType uint16

const (
	// RegisterPigeon41FieldSetcntEnumStart_active Start as active
	RegisterPigeon41FieldSetcntEnumStart_active RegisterPigeon41FieldSet_cntEnumType = 0x0

	RegisterPigeon41FieldSetcntShift = 0
	RegisterPigeon41FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon41Type) GetSetcnt() RegisterPigeon41FieldSet_cntEnumType {
	return RegisterPigeon41FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon41FieldSetcntMask) >> RegisterPigeon41FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon41Type) SetSetcnt(value RegisterPigeon41FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon41FieldSetcntMask)|(uint32(value)<<RegisterPigeon41FieldSetcntShift))
}

type RegisterPigeon41FieldClr_cntEnumType uint16

const (
	// RegisterPigeon41FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon41FieldClrcntEnumClear_using_mask RegisterPigeon41FieldClr_cntEnumType = 0x0

	RegisterPigeon41FieldClrcntShift = 16
	RegisterPigeon41FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon41Type) GetClrcnt() RegisterPigeon41FieldClr_cntEnumType {
	return RegisterPigeon41FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon41FieldClrcntMask) >> RegisterPigeon41FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon41Type) SetClrcnt(value RegisterPigeon41FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon41FieldClrcntMask)|(uint32(value)<<RegisterPigeon41FieldClrcntShift))
}

// RegisterPigeon42Type Panel Interface Signal Generator Register
type RegisterPigeon42Type uint32

func (r *RegisterPigeon42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon42FieldSig_logicEnumType uint8

const (
	// RegisterPigeon42FieldSiglogicEnumDis No logic operation
	RegisterPigeon42FieldSiglogicEnumDis RegisterPigeon42FieldSig_logicEnumType = 0x0

	// RegisterPigeon42FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon42FieldSiglogicEnumAnd RegisterPigeon42FieldSig_logicEnumType = 0x1

	// RegisterPigeon42FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon42FieldSiglogicEnumOr RegisterPigeon42FieldSig_logicEnumType = 0x2

	// RegisterPigeon42FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon42FieldSiglogicEnumMask RegisterPigeon42FieldSig_logicEnumType = 0x3

	RegisterPigeon42FieldSiglogicShift = 0
	RegisterPigeon42FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon42Type) GetSiglogic() RegisterPigeon42FieldSig_logicEnumType {
	return RegisterPigeon42FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon42FieldSiglogicMask) >> RegisterPigeon42FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon42Type) SetSiglogic(value RegisterPigeon42FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon42FieldSiglogicMask)|(uint32(value)<<RegisterPigeon42FieldSiglogicShift))
}

type RegisterPigeon42FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon42FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon42FieldSiganotherEnumClear_using_mask RegisterPigeon42FieldSig_anotherEnumType = 0x0

	RegisterPigeon42FieldSiganotherShift = 4
	RegisterPigeon42FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon42Type) GetSiganother() RegisterPigeon42FieldSig_anotherEnumType {
	return RegisterPigeon42FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon42FieldSiganotherMask) >> RegisterPigeon42FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon42Type) SetSiganother(value RegisterPigeon42FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon42FieldSiganotherMask)|(uint32(value)<<RegisterPigeon42FieldSiganotherShift))
}

// RegisterPigeon50Type Panel Interface Signal Generator Register
type RegisterPigeon50Type uint32

func (r *RegisterPigeon50Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon50Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon50Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon50Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon50Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon50FieldEnShift = 0
	RegisterPigeon50FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon50Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon50Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon50FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldEnMask)
	}
}

type RegisterPigeon50FieldPolEnumType bool

const (
	// RegisterPigeon50FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon50FieldPolEnumActive_high RegisterPigeon50FieldPolEnumType = false

	// RegisterPigeon50FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon50FieldPolEnumActive_low RegisterPigeon50FieldPolEnumType = true

	RegisterPigeon50FieldPolShift = 1
	RegisterPigeon50FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon50Type) GetPol() RegisterPigeon50FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon50Type) SetPol(value RegisterPigeon50FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon50FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldPolMask)
	}
}

type RegisterPigeon50FieldInc_selEnumType uint8

const (
	// RegisterPigeon50FieldIncselEnumPclk pclk
	RegisterPigeon50FieldIncselEnumPclk RegisterPigeon50FieldInc_selEnumType = 0x0

	// RegisterPigeon50FieldIncselEnumLine Line start pulse
	RegisterPigeon50FieldIncselEnumLine RegisterPigeon50FieldInc_selEnumType = 0x1

	// RegisterPigeon50FieldIncselEnumFrame Frame start pulse
	RegisterPigeon50FieldIncselEnumFrame RegisterPigeon50FieldInc_selEnumType = 0x2

	// RegisterPigeon50FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon50FieldIncselEnumSig_another RegisterPigeon50FieldInc_selEnumType = 0x3

	RegisterPigeon50FieldIncselShift = 2
	RegisterPigeon50FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon50Type) GetIncsel() RegisterPigeon50FieldInc_selEnumType {
	return RegisterPigeon50FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldIncselMask) >> RegisterPigeon50FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon50Type) SetIncsel(value RegisterPigeon50FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldIncselMask)|(uint32(value)<<RegisterPigeon50FieldIncselShift))
}

const (
	RegisterPigeon50FieldOffsetShift = 4
	RegisterPigeon50FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon50Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldOffsetMask) >> RegisterPigeon50FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon50Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldOffsetMask)|(uint32(value)<<RegisterPigeon50FieldOffsetShift))
}

type RegisterPigeon50FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon50FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon50FieldMaskcntselEnumHstate_cnt RegisterPigeon50FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon50FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon50FieldMaskcntselEnumHstate_cycle RegisterPigeon50FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon50FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon50FieldMaskcntselEnumVstate_cnt RegisterPigeon50FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon50FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon50FieldMaskcntselEnumVstate_cycle RegisterPigeon50FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon50FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon50FieldMaskcntselEnumFrame_cnt RegisterPigeon50FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon50FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon50FieldMaskcntselEnumFrame_cycle RegisterPigeon50FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon50FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon50FieldMaskcntselEnumHcnt RegisterPigeon50FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon50FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon50FieldMaskcntselEnumVcnt RegisterPigeon50FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon50FieldMaskcntselShift = 8
	RegisterPigeon50FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon50Type) GetMaskcntsel() RegisterPigeon50FieldMask_cnt_selEnumType {
	return RegisterPigeon50FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldMaskcntselMask) >> RegisterPigeon50FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon50Type) SetMaskcntsel(value RegisterPigeon50FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon50FieldMaskcntselShift))
}

const (
	RegisterPigeon50FieldMaskcntShift = 12
	RegisterPigeon50FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon50Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldMaskcntMask) >> RegisterPigeon50FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon50Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldMaskcntMask)|(uint32(value)<<RegisterPigeon50FieldMaskcntShift))
}

type RegisterPigeon50FieldState_maskEnumType uint8

const (
	// RegisterPigeon50FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon50FieldStatemaskEnumFs RegisterPigeon50FieldState_maskEnumType = 0x1

	// RegisterPigeon50FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon50FieldStatemaskEnumFb RegisterPigeon50FieldState_maskEnumType = 0x2

	// RegisterPigeon50FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon50FieldStatemaskEnumFd RegisterPigeon50FieldState_maskEnumType = 0x4

	// RegisterPigeon50FieldStatemaskEnumFe FRAME END
	RegisterPigeon50FieldStatemaskEnumFe RegisterPigeon50FieldState_maskEnumType = 0x8

	// RegisterPigeon50FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon50FieldStatemaskEnumLs RegisterPigeon50FieldState_maskEnumType = 0x10

	// RegisterPigeon50FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon50FieldStatemaskEnumLb RegisterPigeon50FieldState_maskEnumType = 0x20

	// RegisterPigeon50FieldStatemaskEnumLd LINE DATA
	RegisterPigeon50FieldStatemaskEnumLd RegisterPigeon50FieldState_maskEnumType = 0x40

	// RegisterPigeon50FieldStatemaskEnumLe LINE END
	RegisterPigeon50FieldStatemaskEnumLe RegisterPigeon50FieldState_maskEnumType = 0x80

	RegisterPigeon50FieldStatemaskShift = 24
	RegisterPigeon50FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon50Type) GetStatemask() RegisterPigeon50FieldState_maskEnumType {
	return RegisterPigeon50FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon50FieldStatemaskMask) >> RegisterPigeon50FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon50Type) SetStatemask(value RegisterPigeon50FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon50FieldStatemaskMask)|(uint32(value)<<RegisterPigeon50FieldStatemaskShift))
}

// RegisterPigeon51Type Panel Interface Signal Generator Register
type RegisterPigeon51Type uint32

func (r *RegisterPigeon51Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon51Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon51Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon51Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon51Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon51FieldSet_cntEnumType uint16

const (
	// RegisterPigeon51FieldSetcntEnumStart_active Start as active
	RegisterPigeon51FieldSetcntEnumStart_active RegisterPigeon51FieldSet_cntEnumType = 0x0

	RegisterPigeon51FieldSetcntShift = 0
	RegisterPigeon51FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon51Type) GetSetcnt() RegisterPigeon51FieldSet_cntEnumType {
	return RegisterPigeon51FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon51FieldSetcntMask) >> RegisterPigeon51FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon51Type) SetSetcnt(value RegisterPigeon51FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon51FieldSetcntMask)|(uint32(value)<<RegisterPigeon51FieldSetcntShift))
}

type RegisterPigeon51FieldClr_cntEnumType uint16

const (
	// RegisterPigeon51FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon51FieldClrcntEnumClear_using_mask RegisterPigeon51FieldClr_cntEnumType = 0x0

	RegisterPigeon51FieldClrcntShift = 16
	RegisterPigeon51FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon51Type) GetClrcnt() RegisterPigeon51FieldClr_cntEnumType {
	return RegisterPigeon51FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon51FieldClrcntMask) >> RegisterPigeon51FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon51Type) SetClrcnt(value RegisterPigeon51FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon51FieldClrcntMask)|(uint32(value)<<RegisterPigeon51FieldClrcntShift))
}

// RegisterPigeon52Type Panel Interface Signal Generator Register
type RegisterPigeon52Type uint32

func (r *RegisterPigeon52Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon52Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon52Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon52Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon52Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon52FieldSig_logicEnumType uint8

const (
	// RegisterPigeon52FieldSiglogicEnumDis No logic operation
	RegisterPigeon52FieldSiglogicEnumDis RegisterPigeon52FieldSig_logicEnumType = 0x0

	// RegisterPigeon52FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon52FieldSiglogicEnumAnd RegisterPigeon52FieldSig_logicEnumType = 0x1

	// RegisterPigeon52FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon52FieldSiglogicEnumOr RegisterPigeon52FieldSig_logicEnumType = 0x2

	// RegisterPigeon52FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon52FieldSiglogicEnumMask RegisterPigeon52FieldSig_logicEnumType = 0x3

	RegisterPigeon52FieldSiglogicShift = 0
	RegisterPigeon52FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon52Type) GetSiglogic() RegisterPigeon52FieldSig_logicEnumType {
	return RegisterPigeon52FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon52FieldSiglogicMask) >> RegisterPigeon52FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon52Type) SetSiglogic(value RegisterPigeon52FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon52FieldSiglogicMask)|(uint32(value)<<RegisterPigeon52FieldSiglogicShift))
}

type RegisterPigeon52FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon52FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon52FieldSiganotherEnumClear_using_mask RegisterPigeon52FieldSig_anotherEnumType = 0x0

	RegisterPigeon52FieldSiganotherShift = 4
	RegisterPigeon52FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon52Type) GetSiganother() RegisterPigeon52FieldSig_anotherEnumType {
	return RegisterPigeon52FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon52FieldSiganotherMask) >> RegisterPigeon52FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon52Type) SetSiganother(value RegisterPigeon52FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon52FieldSiganotherMask)|(uint32(value)<<RegisterPigeon52FieldSiganotherShift))
}

// RegisterPigeon60Type Panel Interface Signal Generator Register
type RegisterPigeon60Type uint32

func (r *RegisterPigeon60Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon60Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon60Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon60Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon60Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon60FieldEnShift = 0
	RegisterPigeon60FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon60Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon60Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon60FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldEnMask)
	}
}

type RegisterPigeon60FieldPolEnumType bool

const (
	// RegisterPigeon60FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon60FieldPolEnumActive_high RegisterPigeon60FieldPolEnumType = false

	// RegisterPigeon60FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon60FieldPolEnumActive_low RegisterPigeon60FieldPolEnumType = true

	RegisterPigeon60FieldPolShift = 1
	RegisterPigeon60FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon60Type) GetPol() RegisterPigeon60FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon60Type) SetPol(value RegisterPigeon60FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon60FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldPolMask)
	}
}

type RegisterPigeon60FieldInc_selEnumType uint8

const (
	// RegisterPigeon60FieldIncselEnumPclk pclk
	RegisterPigeon60FieldIncselEnumPclk RegisterPigeon60FieldInc_selEnumType = 0x0

	// RegisterPigeon60FieldIncselEnumLine Line start pulse
	RegisterPigeon60FieldIncselEnumLine RegisterPigeon60FieldInc_selEnumType = 0x1

	// RegisterPigeon60FieldIncselEnumFrame Frame start pulse
	RegisterPigeon60FieldIncselEnumFrame RegisterPigeon60FieldInc_selEnumType = 0x2

	// RegisterPigeon60FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon60FieldIncselEnumSig_another RegisterPigeon60FieldInc_selEnumType = 0x3

	RegisterPigeon60FieldIncselShift = 2
	RegisterPigeon60FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon60Type) GetIncsel() RegisterPigeon60FieldInc_selEnumType {
	return RegisterPigeon60FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldIncselMask) >> RegisterPigeon60FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon60Type) SetIncsel(value RegisterPigeon60FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldIncselMask)|(uint32(value)<<RegisterPigeon60FieldIncselShift))
}

const (
	RegisterPigeon60FieldOffsetShift = 4
	RegisterPigeon60FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon60Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldOffsetMask) >> RegisterPigeon60FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon60Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldOffsetMask)|(uint32(value)<<RegisterPigeon60FieldOffsetShift))
}

type RegisterPigeon60FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon60FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon60FieldMaskcntselEnumHstate_cnt RegisterPigeon60FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon60FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon60FieldMaskcntselEnumHstate_cycle RegisterPigeon60FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon60FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon60FieldMaskcntselEnumVstate_cnt RegisterPigeon60FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon60FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon60FieldMaskcntselEnumVstate_cycle RegisterPigeon60FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon60FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon60FieldMaskcntselEnumFrame_cnt RegisterPigeon60FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon60FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon60FieldMaskcntselEnumFrame_cycle RegisterPigeon60FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon60FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon60FieldMaskcntselEnumHcnt RegisterPigeon60FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon60FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon60FieldMaskcntselEnumVcnt RegisterPigeon60FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon60FieldMaskcntselShift = 8
	RegisterPigeon60FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon60Type) GetMaskcntsel() RegisterPigeon60FieldMask_cnt_selEnumType {
	return RegisterPigeon60FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldMaskcntselMask) >> RegisterPigeon60FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon60Type) SetMaskcntsel(value RegisterPigeon60FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon60FieldMaskcntselShift))
}

const (
	RegisterPigeon60FieldMaskcntShift = 12
	RegisterPigeon60FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon60Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldMaskcntMask) >> RegisterPigeon60FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon60Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldMaskcntMask)|(uint32(value)<<RegisterPigeon60FieldMaskcntShift))
}

type RegisterPigeon60FieldState_maskEnumType uint8

const (
	// RegisterPigeon60FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon60FieldStatemaskEnumFs RegisterPigeon60FieldState_maskEnumType = 0x1

	// RegisterPigeon60FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon60FieldStatemaskEnumFb RegisterPigeon60FieldState_maskEnumType = 0x2

	// RegisterPigeon60FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon60FieldStatemaskEnumFd RegisterPigeon60FieldState_maskEnumType = 0x4

	// RegisterPigeon60FieldStatemaskEnumFe FRAME END
	RegisterPigeon60FieldStatemaskEnumFe RegisterPigeon60FieldState_maskEnumType = 0x8

	// RegisterPigeon60FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon60FieldStatemaskEnumLs RegisterPigeon60FieldState_maskEnumType = 0x10

	// RegisterPigeon60FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon60FieldStatemaskEnumLb RegisterPigeon60FieldState_maskEnumType = 0x20

	// RegisterPigeon60FieldStatemaskEnumLd LINE DATA
	RegisterPigeon60FieldStatemaskEnumLd RegisterPigeon60FieldState_maskEnumType = 0x40

	// RegisterPigeon60FieldStatemaskEnumLe LINE END
	RegisterPigeon60FieldStatemaskEnumLe RegisterPigeon60FieldState_maskEnumType = 0x80

	RegisterPigeon60FieldStatemaskShift = 24
	RegisterPigeon60FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon60Type) GetStatemask() RegisterPigeon60FieldState_maskEnumType {
	return RegisterPigeon60FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon60FieldStatemaskMask) >> RegisterPigeon60FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon60Type) SetStatemask(value RegisterPigeon60FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon60FieldStatemaskMask)|(uint32(value)<<RegisterPigeon60FieldStatemaskShift))
}

// RegisterPigeon61Type Panel Interface Signal Generator Register
type RegisterPigeon61Type uint32

func (r *RegisterPigeon61Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon61Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon61Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon61Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon61Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon61FieldSet_cntEnumType uint16

const (
	// RegisterPigeon61FieldSetcntEnumStart_active Start as active
	RegisterPigeon61FieldSetcntEnumStart_active RegisterPigeon61FieldSet_cntEnumType = 0x0

	RegisterPigeon61FieldSetcntShift = 0
	RegisterPigeon61FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon61Type) GetSetcnt() RegisterPigeon61FieldSet_cntEnumType {
	return RegisterPigeon61FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon61FieldSetcntMask) >> RegisterPigeon61FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon61Type) SetSetcnt(value RegisterPigeon61FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon61FieldSetcntMask)|(uint32(value)<<RegisterPigeon61FieldSetcntShift))
}

type RegisterPigeon61FieldClr_cntEnumType uint16

const (
	// RegisterPigeon61FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon61FieldClrcntEnumClear_using_mask RegisterPigeon61FieldClr_cntEnumType = 0x0

	RegisterPigeon61FieldClrcntShift = 16
	RegisterPigeon61FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon61Type) GetClrcnt() RegisterPigeon61FieldClr_cntEnumType {
	return RegisterPigeon61FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon61FieldClrcntMask) >> RegisterPigeon61FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon61Type) SetClrcnt(value RegisterPigeon61FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon61FieldClrcntMask)|(uint32(value)<<RegisterPigeon61FieldClrcntShift))
}

// RegisterPigeon62Type Panel Interface Signal Generator Register
type RegisterPigeon62Type uint32

func (r *RegisterPigeon62Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon62Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon62Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon62Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon62Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon62FieldSig_logicEnumType uint8

const (
	// RegisterPigeon62FieldSiglogicEnumDis No logic operation
	RegisterPigeon62FieldSiglogicEnumDis RegisterPigeon62FieldSig_logicEnumType = 0x0

	// RegisterPigeon62FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon62FieldSiglogicEnumAnd RegisterPigeon62FieldSig_logicEnumType = 0x1

	// RegisterPigeon62FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon62FieldSiglogicEnumOr RegisterPigeon62FieldSig_logicEnumType = 0x2

	// RegisterPigeon62FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon62FieldSiglogicEnumMask RegisterPigeon62FieldSig_logicEnumType = 0x3

	RegisterPigeon62FieldSiglogicShift = 0
	RegisterPigeon62FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon62Type) GetSiglogic() RegisterPigeon62FieldSig_logicEnumType {
	return RegisterPigeon62FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon62FieldSiglogicMask) >> RegisterPigeon62FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon62Type) SetSiglogic(value RegisterPigeon62FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon62FieldSiglogicMask)|(uint32(value)<<RegisterPigeon62FieldSiglogicShift))
}

type RegisterPigeon62FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon62FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon62FieldSiganotherEnumClear_using_mask RegisterPigeon62FieldSig_anotherEnumType = 0x0

	RegisterPigeon62FieldSiganotherShift = 4
	RegisterPigeon62FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon62Type) GetSiganother() RegisterPigeon62FieldSig_anotherEnumType {
	return RegisterPigeon62FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon62FieldSiganotherMask) >> RegisterPigeon62FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon62Type) SetSiganother(value RegisterPigeon62FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon62FieldSiganotherMask)|(uint32(value)<<RegisterPigeon62FieldSiganotherShift))
}

// RegisterPigeon70Type Panel Interface Signal Generator Register
type RegisterPigeon70Type uint32

func (r *RegisterPigeon70Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon70Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon70Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon70Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon70Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon70FieldEnShift = 0
	RegisterPigeon70FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon70Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon70Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon70FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldEnMask)
	}
}

type RegisterPigeon70FieldPolEnumType bool

const (
	// RegisterPigeon70FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon70FieldPolEnumActive_high RegisterPigeon70FieldPolEnumType = false

	// RegisterPigeon70FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon70FieldPolEnumActive_low RegisterPigeon70FieldPolEnumType = true

	RegisterPigeon70FieldPolShift = 1
	RegisterPigeon70FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon70Type) GetPol() RegisterPigeon70FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon70Type) SetPol(value RegisterPigeon70FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon70FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldPolMask)
	}
}

type RegisterPigeon70FieldInc_selEnumType uint8

const (
	// RegisterPigeon70FieldIncselEnumPclk pclk
	RegisterPigeon70FieldIncselEnumPclk RegisterPigeon70FieldInc_selEnumType = 0x0

	// RegisterPigeon70FieldIncselEnumLine Line start pulse
	RegisterPigeon70FieldIncselEnumLine RegisterPigeon70FieldInc_selEnumType = 0x1

	// RegisterPigeon70FieldIncselEnumFrame Frame start pulse
	RegisterPigeon70FieldIncselEnumFrame RegisterPigeon70FieldInc_selEnumType = 0x2

	// RegisterPigeon70FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon70FieldIncselEnumSig_another RegisterPigeon70FieldInc_selEnumType = 0x3

	RegisterPigeon70FieldIncselShift = 2
	RegisterPigeon70FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon70Type) GetIncsel() RegisterPigeon70FieldInc_selEnumType {
	return RegisterPigeon70FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldIncselMask) >> RegisterPigeon70FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon70Type) SetIncsel(value RegisterPigeon70FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldIncselMask)|(uint32(value)<<RegisterPigeon70FieldIncselShift))
}

const (
	RegisterPigeon70FieldOffsetShift = 4
	RegisterPigeon70FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon70Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldOffsetMask) >> RegisterPigeon70FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon70Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldOffsetMask)|(uint32(value)<<RegisterPigeon70FieldOffsetShift))
}

type RegisterPigeon70FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon70FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon70FieldMaskcntselEnumHstate_cnt RegisterPigeon70FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon70FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon70FieldMaskcntselEnumHstate_cycle RegisterPigeon70FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon70FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon70FieldMaskcntselEnumVstate_cnt RegisterPigeon70FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon70FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon70FieldMaskcntselEnumVstate_cycle RegisterPigeon70FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon70FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon70FieldMaskcntselEnumFrame_cnt RegisterPigeon70FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon70FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon70FieldMaskcntselEnumFrame_cycle RegisterPigeon70FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon70FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon70FieldMaskcntselEnumHcnt RegisterPigeon70FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon70FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon70FieldMaskcntselEnumVcnt RegisterPigeon70FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon70FieldMaskcntselShift = 8
	RegisterPigeon70FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon70Type) GetMaskcntsel() RegisterPigeon70FieldMask_cnt_selEnumType {
	return RegisterPigeon70FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldMaskcntselMask) >> RegisterPigeon70FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon70Type) SetMaskcntsel(value RegisterPigeon70FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon70FieldMaskcntselShift))
}

const (
	RegisterPigeon70FieldMaskcntShift = 12
	RegisterPigeon70FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon70Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldMaskcntMask) >> RegisterPigeon70FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon70Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldMaskcntMask)|(uint32(value)<<RegisterPigeon70FieldMaskcntShift))
}

type RegisterPigeon70FieldState_maskEnumType uint8

const (
	// RegisterPigeon70FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon70FieldStatemaskEnumFs RegisterPigeon70FieldState_maskEnumType = 0x1

	// RegisterPigeon70FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon70FieldStatemaskEnumFb RegisterPigeon70FieldState_maskEnumType = 0x2

	// RegisterPigeon70FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon70FieldStatemaskEnumFd RegisterPigeon70FieldState_maskEnumType = 0x4

	// RegisterPigeon70FieldStatemaskEnumFe FRAME END
	RegisterPigeon70FieldStatemaskEnumFe RegisterPigeon70FieldState_maskEnumType = 0x8

	// RegisterPigeon70FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon70FieldStatemaskEnumLs RegisterPigeon70FieldState_maskEnumType = 0x10

	// RegisterPigeon70FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon70FieldStatemaskEnumLb RegisterPigeon70FieldState_maskEnumType = 0x20

	// RegisterPigeon70FieldStatemaskEnumLd LINE DATA
	RegisterPigeon70FieldStatemaskEnumLd RegisterPigeon70FieldState_maskEnumType = 0x40

	// RegisterPigeon70FieldStatemaskEnumLe LINE END
	RegisterPigeon70FieldStatemaskEnumLe RegisterPigeon70FieldState_maskEnumType = 0x80

	RegisterPigeon70FieldStatemaskShift = 24
	RegisterPigeon70FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon70Type) GetStatemask() RegisterPigeon70FieldState_maskEnumType {
	return RegisterPigeon70FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon70FieldStatemaskMask) >> RegisterPigeon70FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon70Type) SetStatemask(value RegisterPigeon70FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon70FieldStatemaskMask)|(uint32(value)<<RegisterPigeon70FieldStatemaskShift))
}

// RegisterPigeon71Type Panel Interface Signal Generator Register
type RegisterPigeon71Type uint32

func (r *RegisterPigeon71Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon71Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon71Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon71Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon71Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon71FieldSet_cntEnumType uint16

const (
	// RegisterPigeon71FieldSetcntEnumStart_active Start as active
	RegisterPigeon71FieldSetcntEnumStart_active RegisterPigeon71FieldSet_cntEnumType = 0x0

	RegisterPigeon71FieldSetcntShift = 0
	RegisterPigeon71FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon71Type) GetSetcnt() RegisterPigeon71FieldSet_cntEnumType {
	return RegisterPigeon71FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon71FieldSetcntMask) >> RegisterPigeon71FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon71Type) SetSetcnt(value RegisterPigeon71FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon71FieldSetcntMask)|(uint32(value)<<RegisterPigeon71FieldSetcntShift))
}

type RegisterPigeon71FieldClr_cntEnumType uint16

const (
	// RegisterPigeon71FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon71FieldClrcntEnumClear_using_mask RegisterPigeon71FieldClr_cntEnumType = 0x0

	RegisterPigeon71FieldClrcntShift = 16
	RegisterPigeon71FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon71Type) GetClrcnt() RegisterPigeon71FieldClr_cntEnumType {
	return RegisterPigeon71FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon71FieldClrcntMask) >> RegisterPigeon71FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon71Type) SetClrcnt(value RegisterPigeon71FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon71FieldClrcntMask)|(uint32(value)<<RegisterPigeon71FieldClrcntShift))
}

// RegisterPigeon72Type Panel Interface Signal Generator Register
type RegisterPigeon72Type uint32

func (r *RegisterPigeon72Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon72Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon72Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon72Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon72Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon72FieldSig_logicEnumType uint8

const (
	// RegisterPigeon72FieldSiglogicEnumDis No logic operation
	RegisterPigeon72FieldSiglogicEnumDis RegisterPigeon72FieldSig_logicEnumType = 0x0

	// RegisterPigeon72FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon72FieldSiglogicEnumAnd RegisterPigeon72FieldSig_logicEnumType = 0x1

	// RegisterPigeon72FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon72FieldSiglogicEnumOr RegisterPigeon72FieldSig_logicEnumType = 0x2

	// RegisterPigeon72FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon72FieldSiglogicEnumMask RegisterPigeon72FieldSig_logicEnumType = 0x3

	RegisterPigeon72FieldSiglogicShift = 0
	RegisterPigeon72FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon72Type) GetSiglogic() RegisterPigeon72FieldSig_logicEnumType {
	return RegisterPigeon72FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon72FieldSiglogicMask) >> RegisterPigeon72FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon72Type) SetSiglogic(value RegisterPigeon72FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon72FieldSiglogicMask)|(uint32(value)<<RegisterPigeon72FieldSiglogicShift))
}

type RegisterPigeon72FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon72FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon72FieldSiganotherEnumClear_using_mask RegisterPigeon72FieldSig_anotherEnumType = 0x0

	RegisterPigeon72FieldSiganotherShift = 4
	RegisterPigeon72FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon72Type) GetSiganother() RegisterPigeon72FieldSig_anotherEnumType {
	return RegisterPigeon72FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon72FieldSiganotherMask) >> RegisterPigeon72FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon72Type) SetSiganother(value RegisterPigeon72FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon72FieldSiganotherMask)|(uint32(value)<<RegisterPigeon72FieldSiganotherShift))
}

// RegisterPigeon80Type Panel Interface Signal Generator Register
type RegisterPigeon80Type uint32

func (r *RegisterPigeon80Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon80Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon80Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon80Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon80Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon80FieldEnShift = 0
	RegisterPigeon80FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon80Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon80Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon80FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldEnMask)
	}
}

type RegisterPigeon80FieldPolEnumType bool

const (
	// RegisterPigeon80FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon80FieldPolEnumActive_high RegisterPigeon80FieldPolEnumType = false

	// RegisterPigeon80FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon80FieldPolEnumActive_low RegisterPigeon80FieldPolEnumType = true

	RegisterPigeon80FieldPolShift = 1
	RegisterPigeon80FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon80Type) GetPol() RegisterPigeon80FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon80Type) SetPol(value RegisterPigeon80FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon80FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldPolMask)
	}
}

type RegisterPigeon80FieldInc_selEnumType uint8

const (
	// RegisterPigeon80FieldIncselEnumPclk pclk
	RegisterPigeon80FieldIncselEnumPclk RegisterPigeon80FieldInc_selEnumType = 0x0

	// RegisterPigeon80FieldIncselEnumLine Line start pulse
	RegisterPigeon80FieldIncselEnumLine RegisterPigeon80FieldInc_selEnumType = 0x1

	// RegisterPigeon80FieldIncselEnumFrame Frame start pulse
	RegisterPigeon80FieldIncselEnumFrame RegisterPigeon80FieldInc_selEnumType = 0x2

	// RegisterPigeon80FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon80FieldIncselEnumSig_another RegisterPigeon80FieldInc_selEnumType = 0x3

	RegisterPigeon80FieldIncselShift = 2
	RegisterPigeon80FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon80Type) GetIncsel() RegisterPigeon80FieldInc_selEnumType {
	return RegisterPigeon80FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldIncselMask) >> RegisterPigeon80FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon80Type) SetIncsel(value RegisterPigeon80FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldIncselMask)|(uint32(value)<<RegisterPigeon80FieldIncselShift))
}

const (
	RegisterPigeon80FieldOffsetShift = 4
	RegisterPigeon80FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon80Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldOffsetMask) >> RegisterPigeon80FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon80Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldOffsetMask)|(uint32(value)<<RegisterPigeon80FieldOffsetShift))
}

type RegisterPigeon80FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon80FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon80FieldMaskcntselEnumHstate_cnt RegisterPigeon80FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon80FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon80FieldMaskcntselEnumHstate_cycle RegisterPigeon80FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon80FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon80FieldMaskcntselEnumVstate_cnt RegisterPigeon80FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon80FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon80FieldMaskcntselEnumVstate_cycle RegisterPigeon80FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon80FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon80FieldMaskcntselEnumFrame_cnt RegisterPigeon80FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon80FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon80FieldMaskcntselEnumFrame_cycle RegisterPigeon80FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon80FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon80FieldMaskcntselEnumHcnt RegisterPigeon80FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon80FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon80FieldMaskcntselEnumVcnt RegisterPigeon80FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon80FieldMaskcntselShift = 8
	RegisterPigeon80FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon80Type) GetMaskcntsel() RegisterPigeon80FieldMask_cnt_selEnumType {
	return RegisterPigeon80FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldMaskcntselMask) >> RegisterPigeon80FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon80Type) SetMaskcntsel(value RegisterPigeon80FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon80FieldMaskcntselShift))
}

const (
	RegisterPigeon80FieldMaskcntShift = 12
	RegisterPigeon80FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon80Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldMaskcntMask) >> RegisterPigeon80FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon80Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldMaskcntMask)|(uint32(value)<<RegisterPigeon80FieldMaskcntShift))
}

type RegisterPigeon80FieldState_maskEnumType uint8

const (
	// RegisterPigeon80FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon80FieldStatemaskEnumFs RegisterPigeon80FieldState_maskEnumType = 0x1

	// RegisterPigeon80FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon80FieldStatemaskEnumFb RegisterPigeon80FieldState_maskEnumType = 0x2

	// RegisterPigeon80FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon80FieldStatemaskEnumFd RegisterPigeon80FieldState_maskEnumType = 0x4

	// RegisterPigeon80FieldStatemaskEnumFe FRAME END
	RegisterPigeon80FieldStatemaskEnumFe RegisterPigeon80FieldState_maskEnumType = 0x8

	// RegisterPigeon80FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon80FieldStatemaskEnumLs RegisterPigeon80FieldState_maskEnumType = 0x10

	// RegisterPigeon80FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon80FieldStatemaskEnumLb RegisterPigeon80FieldState_maskEnumType = 0x20

	// RegisterPigeon80FieldStatemaskEnumLd LINE DATA
	RegisterPigeon80FieldStatemaskEnumLd RegisterPigeon80FieldState_maskEnumType = 0x40

	// RegisterPigeon80FieldStatemaskEnumLe LINE END
	RegisterPigeon80FieldStatemaskEnumLe RegisterPigeon80FieldState_maskEnumType = 0x80

	RegisterPigeon80FieldStatemaskShift = 24
	RegisterPigeon80FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon80Type) GetStatemask() RegisterPigeon80FieldState_maskEnumType {
	return RegisterPigeon80FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon80FieldStatemaskMask) >> RegisterPigeon80FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon80Type) SetStatemask(value RegisterPigeon80FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon80FieldStatemaskMask)|(uint32(value)<<RegisterPigeon80FieldStatemaskShift))
}

// RegisterPigeon81Type Panel Interface Signal Generator Register
type RegisterPigeon81Type uint32

func (r *RegisterPigeon81Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon81Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon81Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon81Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon81Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon81FieldSet_cntEnumType uint16

const (
	// RegisterPigeon81FieldSetcntEnumStart_active Start as active
	RegisterPigeon81FieldSetcntEnumStart_active RegisterPigeon81FieldSet_cntEnumType = 0x0

	RegisterPigeon81FieldSetcntShift = 0
	RegisterPigeon81FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon81Type) GetSetcnt() RegisterPigeon81FieldSet_cntEnumType {
	return RegisterPigeon81FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon81FieldSetcntMask) >> RegisterPigeon81FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon81Type) SetSetcnt(value RegisterPigeon81FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon81FieldSetcntMask)|(uint32(value)<<RegisterPigeon81FieldSetcntShift))
}

type RegisterPigeon81FieldClr_cntEnumType uint16

const (
	// RegisterPigeon81FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon81FieldClrcntEnumClear_using_mask RegisterPigeon81FieldClr_cntEnumType = 0x0

	RegisterPigeon81FieldClrcntShift = 16
	RegisterPigeon81FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon81Type) GetClrcnt() RegisterPigeon81FieldClr_cntEnumType {
	return RegisterPigeon81FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon81FieldClrcntMask) >> RegisterPigeon81FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon81Type) SetClrcnt(value RegisterPigeon81FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon81FieldClrcntMask)|(uint32(value)<<RegisterPigeon81FieldClrcntShift))
}

// RegisterPigeon82Type Panel Interface Signal Generator Register
type RegisterPigeon82Type uint32

func (r *RegisterPigeon82Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon82Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon82Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon82Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon82Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon82FieldSig_logicEnumType uint8

const (
	// RegisterPigeon82FieldSiglogicEnumDis No logic operation
	RegisterPigeon82FieldSiglogicEnumDis RegisterPigeon82FieldSig_logicEnumType = 0x0

	// RegisterPigeon82FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon82FieldSiglogicEnumAnd RegisterPigeon82FieldSig_logicEnumType = 0x1

	// RegisterPigeon82FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon82FieldSiglogicEnumOr RegisterPigeon82FieldSig_logicEnumType = 0x2

	// RegisterPigeon82FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon82FieldSiglogicEnumMask RegisterPigeon82FieldSig_logicEnumType = 0x3

	RegisterPigeon82FieldSiglogicShift = 0
	RegisterPigeon82FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon82Type) GetSiglogic() RegisterPigeon82FieldSig_logicEnumType {
	return RegisterPigeon82FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon82FieldSiglogicMask) >> RegisterPigeon82FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon82Type) SetSiglogic(value RegisterPigeon82FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon82FieldSiglogicMask)|(uint32(value)<<RegisterPigeon82FieldSiglogicShift))
}

type RegisterPigeon82FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon82FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon82FieldSiganotherEnumClear_using_mask RegisterPigeon82FieldSig_anotherEnumType = 0x0

	RegisterPigeon82FieldSiganotherShift = 4
	RegisterPigeon82FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon82Type) GetSiganother() RegisterPigeon82FieldSig_anotherEnumType {
	return RegisterPigeon82FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon82FieldSiganotherMask) >> RegisterPigeon82FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon82Type) SetSiganother(value RegisterPigeon82FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon82FieldSiganotherMask)|(uint32(value)<<RegisterPigeon82FieldSiganotherShift))
}

// RegisterPigeon90Type Panel Interface Signal Generator Register
type RegisterPigeon90Type uint32

func (r *RegisterPigeon90Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon90Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon90Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon90Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon90Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon90FieldEnShift = 0
	RegisterPigeon90FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon90Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon90Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon90FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldEnMask)
	}
}

type RegisterPigeon90FieldPolEnumType bool

const (
	// RegisterPigeon90FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon90FieldPolEnumActive_high RegisterPigeon90FieldPolEnumType = false

	// RegisterPigeon90FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon90FieldPolEnumActive_low RegisterPigeon90FieldPolEnumType = true

	RegisterPigeon90FieldPolShift = 1
	RegisterPigeon90FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon90Type) GetPol() RegisterPigeon90FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon90Type) SetPol(value RegisterPigeon90FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon90FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldPolMask)
	}
}

type RegisterPigeon90FieldInc_selEnumType uint8

const (
	// RegisterPigeon90FieldIncselEnumPclk pclk
	RegisterPigeon90FieldIncselEnumPclk RegisterPigeon90FieldInc_selEnumType = 0x0

	// RegisterPigeon90FieldIncselEnumLine Line start pulse
	RegisterPigeon90FieldIncselEnumLine RegisterPigeon90FieldInc_selEnumType = 0x1

	// RegisterPigeon90FieldIncselEnumFrame Frame start pulse
	RegisterPigeon90FieldIncselEnumFrame RegisterPigeon90FieldInc_selEnumType = 0x2

	// RegisterPigeon90FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon90FieldIncselEnumSig_another RegisterPigeon90FieldInc_selEnumType = 0x3

	RegisterPigeon90FieldIncselShift = 2
	RegisterPigeon90FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon90Type) GetIncsel() RegisterPigeon90FieldInc_selEnumType {
	return RegisterPigeon90FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldIncselMask) >> RegisterPigeon90FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon90Type) SetIncsel(value RegisterPigeon90FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldIncselMask)|(uint32(value)<<RegisterPigeon90FieldIncselShift))
}

const (
	RegisterPigeon90FieldOffsetShift = 4
	RegisterPigeon90FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon90Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldOffsetMask) >> RegisterPigeon90FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon90Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldOffsetMask)|(uint32(value)<<RegisterPigeon90FieldOffsetShift))
}

type RegisterPigeon90FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon90FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon90FieldMaskcntselEnumHstate_cnt RegisterPigeon90FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon90FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon90FieldMaskcntselEnumHstate_cycle RegisterPigeon90FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon90FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon90FieldMaskcntselEnumVstate_cnt RegisterPigeon90FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon90FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon90FieldMaskcntselEnumVstate_cycle RegisterPigeon90FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon90FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon90FieldMaskcntselEnumFrame_cnt RegisterPigeon90FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon90FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon90FieldMaskcntselEnumFrame_cycle RegisterPigeon90FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon90FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon90FieldMaskcntselEnumHcnt RegisterPigeon90FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon90FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon90FieldMaskcntselEnumVcnt RegisterPigeon90FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon90FieldMaskcntselShift = 8
	RegisterPigeon90FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon90Type) GetMaskcntsel() RegisterPigeon90FieldMask_cnt_selEnumType {
	return RegisterPigeon90FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldMaskcntselMask) >> RegisterPigeon90FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon90Type) SetMaskcntsel(value RegisterPigeon90FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon90FieldMaskcntselShift))
}

const (
	RegisterPigeon90FieldMaskcntShift = 12
	RegisterPigeon90FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon90Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldMaskcntMask) >> RegisterPigeon90FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon90Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldMaskcntMask)|(uint32(value)<<RegisterPigeon90FieldMaskcntShift))
}

type RegisterPigeon90FieldState_maskEnumType uint8

const (
	// RegisterPigeon90FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon90FieldStatemaskEnumFs RegisterPigeon90FieldState_maskEnumType = 0x1

	// RegisterPigeon90FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon90FieldStatemaskEnumFb RegisterPigeon90FieldState_maskEnumType = 0x2

	// RegisterPigeon90FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon90FieldStatemaskEnumFd RegisterPigeon90FieldState_maskEnumType = 0x4

	// RegisterPigeon90FieldStatemaskEnumFe FRAME END
	RegisterPigeon90FieldStatemaskEnumFe RegisterPigeon90FieldState_maskEnumType = 0x8

	// RegisterPigeon90FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon90FieldStatemaskEnumLs RegisterPigeon90FieldState_maskEnumType = 0x10

	// RegisterPigeon90FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon90FieldStatemaskEnumLb RegisterPigeon90FieldState_maskEnumType = 0x20

	// RegisterPigeon90FieldStatemaskEnumLd LINE DATA
	RegisterPigeon90FieldStatemaskEnumLd RegisterPigeon90FieldState_maskEnumType = 0x40

	// RegisterPigeon90FieldStatemaskEnumLe LINE END
	RegisterPigeon90FieldStatemaskEnumLe RegisterPigeon90FieldState_maskEnumType = 0x80

	RegisterPigeon90FieldStatemaskShift = 24
	RegisterPigeon90FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon90Type) GetStatemask() RegisterPigeon90FieldState_maskEnumType {
	return RegisterPigeon90FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon90FieldStatemaskMask) >> RegisterPigeon90FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon90Type) SetStatemask(value RegisterPigeon90FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon90FieldStatemaskMask)|(uint32(value)<<RegisterPigeon90FieldStatemaskShift))
}

// RegisterPigeon91Type Panel Interface Signal Generator Register
type RegisterPigeon91Type uint32

func (r *RegisterPigeon91Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon91Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon91Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon91Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon91Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon91FieldSet_cntEnumType uint16

const (
	// RegisterPigeon91FieldSetcntEnumStart_active Start as active
	RegisterPigeon91FieldSetcntEnumStart_active RegisterPigeon91FieldSet_cntEnumType = 0x0

	RegisterPigeon91FieldSetcntShift = 0
	RegisterPigeon91FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon91Type) GetSetcnt() RegisterPigeon91FieldSet_cntEnumType {
	return RegisterPigeon91FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon91FieldSetcntMask) >> RegisterPigeon91FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon91Type) SetSetcnt(value RegisterPigeon91FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon91FieldSetcntMask)|(uint32(value)<<RegisterPigeon91FieldSetcntShift))
}

type RegisterPigeon91FieldClr_cntEnumType uint16

const (
	// RegisterPigeon91FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon91FieldClrcntEnumClear_using_mask RegisterPigeon91FieldClr_cntEnumType = 0x0

	RegisterPigeon91FieldClrcntShift = 16
	RegisterPigeon91FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon91Type) GetClrcnt() RegisterPigeon91FieldClr_cntEnumType {
	return RegisterPigeon91FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon91FieldClrcntMask) >> RegisterPigeon91FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon91Type) SetClrcnt(value RegisterPigeon91FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon91FieldClrcntMask)|(uint32(value)<<RegisterPigeon91FieldClrcntShift))
}

// RegisterPigeon92Type Panel Interface Signal Generator Register
type RegisterPigeon92Type uint32

func (r *RegisterPigeon92Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon92Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon92Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon92Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon92Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon92FieldSig_logicEnumType uint8

const (
	// RegisterPigeon92FieldSiglogicEnumDis No logic operation
	RegisterPigeon92FieldSiglogicEnumDis RegisterPigeon92FieldSig_logicEnumType = 0x0

	// RegisterPigeon92FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon92FieldSiglogicEnumAnd RegisterPigeon92FieldSig_logicEnumType = 0x1

	// RegisterPigeon92FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon92FieldSiglogicEnumOr RegisterPigeon92FieldSig_logicEnumType = 0x2

	// RegisterPigeon92FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon92FieldSiglogicEnumMask RegisterPigeon92FieldSig_logicEnumType = 0x3

	RegisterPigeon92FieldSiglogicShift = 0
	RegisterPigeon92FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon92Type) GetSiglogic() RegisterPigeon92FieldSig_logicEnumType {
	return RegisterPigeon92FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon92FieldSiglogicMask) >> RegisterPigeon92FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon92Type) SetSiglogic(value RegisterPigeon92FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon92FieldSiglogicMask)|(uint32(value)<<RegisterPigeon92FieldSiglogicShift))
}

type RegisterPigeon92FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon92FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon92FieldSiganotherEnumClear_using_mask RegisterPigeon92FieldSig_anotherEnumType = 0x0

	RegisterPigeon92FieldSiganotherShift = 4
	RegisterPigeon92FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon92Type) GetSiganother() RegisterPigeon92FieldSig_anotherEnumType {
	return RegisterPigeon92FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon92FieldSiganotherMask) >> RegisterPigeon92FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon92Type) SetSiganother(value RegisterPigeon92FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon92FieldSiganotherMask)|(uint32(value)<<RegisterPigeon92FieldSiganotherShift))
}

// RegisterPigeon100Type Panel Interface Signal Generator Register
type RegisterPigeon100Type uint32

func (r *RegisterPigeon100Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon100Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon100Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon100Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon100Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon100FieldEnShift = 0
	RegisterPigeon100FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon100Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon100Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon100FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldEnMask)
	}
}

type RegisterPigeon100FieldPolEnumType bool

const (
	// RegisterPigeon100FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon100FieldPolEnumActive_high RegisterPigeon100FieldPolEnumType = false

	// RegisterPigeon100FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon100FieldPolEnumActive_low RegisterPigeon100FieldPolEnumType = true

	RegisterPigeon100FieldPolShift = 1
	RegisterPigeon100FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon100Type) GetPol() RegisterPigeon100FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon100Type) SetPol(value RegisterPigeon100FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon100FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldPolMask)
	}
}

type RegisterPigeon100FieldInc_selEnumType uint8

const (
	// RegisterPigeon100FieldIncselEnumPclk pclk
	RegisterPigeon100FieldIncselEnumPclk RegisterPigeon100FieldInc_selEnumType = 0x0

	// RegisterPigeon100FieldIncselEnumLine Line start pulse
	RegisterPigeon100FieldIncselEnumLine RegisterPigeon100FieldInc_selEnumType = 0x1

	// RegisterPigeon100FieldIncselEnumFrame Frame start pulse
	RegisterPigeon100FieldIncselEnumFrame RegisterPigeon100FieldInc_selEnumType = 0x2

	// RegisterPigeon100FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon100FieldIncselEnumSig_another RegisterPigeon100FieldInc_selEnumType = 0x3

	RegisterPigeon100FieldIncselShift = 2
	RegisterPigeon100FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon100Type) GetIncsel() RegisterPigeon100FieldInc_selEnumType {
	return RegisterPigeon100FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldIncselMask) >> RegisterPigeon100FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon100Type) SetIncsel(value RegisterPigeon100FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldIncselMask)|(uint32(value)<<RegisterPigeon100FieldIncselShift))
}

const (
	RegisterPigeon100FieldOffsetShift = 4
	RegisterPigeon100FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon100Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldOffsetMask) >> RegisterPigeon100FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon100Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldOffsetMask)|(uint32(value)<<RegisterPigeon100FieldOffsetShift))
}

type RegisterPigeon100FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon100FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon100FieldMaskcntselEnumHstate_cnt RegisterPigeon100FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon100FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon100FieldMaskcntselEnumHstate_cycle RegisterPigeon100FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon100FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon100FieldMaskcntselEnumVstate_cnt RegisterPigeon100FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon100FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon100FieldMaskcntselEnumVstate_cycle RegisterPigeon100FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon100FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon100FieldMaskcntselEnumFrame_cnt RegisterPigeon100FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon100FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon100FieldMaskcntselEnumFrame_cycle RegisterPigeon100FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon100FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon100FieldMaskcntselEnumHcnt RegisterPigeon100FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon100FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon100FieldMaskcntselEnumVcnt RegisterPigeon100FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon100FieldMaskcntselShift = 8
	RegisterPigeon100FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon100Type) GetMaskcntsel() RegisterPigeon100FieldMask_cnt_selEnumType {
	return RegisterPigeon100FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldMaskcntselMask) >> RegisterPigeon100FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon100Type) SetMaskcntsel(value RegisterPigeon100FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon100FieldMaskcntselShift))
}

const (
	RegisterPigeon100FieldMaskcntShift = 12
	RegisterPigeon100FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon100Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldMaskcntMask) >> RegisterPigeon100FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon100Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldMaskcntMask)|(uint32(value)<<RegisterPigeon100FieldMaskcntShift))
}

type RegisterPigeon100FieldState_maskEnumType uint8

const (
	// RegisterPigeon100FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon100FieldStatemaskEnumFs RegisterPigeon100FieldState_maskEnumType = 0x1

	// RegisterPigeon100FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon100FieldStatemaskEnumFb RegisterPigeon100FieldState_maskEnumType = 0x2

	// RegisterPigeon100FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon100FieldStatemaskEnumFd RegisterPigeon100FieldState_maskEnumType = 0x4

	// RegisterPigeon100FieldStatemaskEnumFe FRAME END
	RegisterPigeon100FieldStatemaskEnumFe RegisterPigeon100FieldState_maskEnumType = 0x8

	// RegisterPigeon100FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon100FieldStatemaskEnumLs RegisterPigeon100FieldState_maskEnumType = 0x10

	// RegisterPigeon100FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon100FieldStatemaskEnumLb RegisterPigeon100FieldState_maskEnumType = 0x20

	// RegisterPigeon100FieldStatemaskEnumLd LINE DATA
	RegisterPigeon100FieldStatemaskEnumLd RegisterPigeon100FieldState_maskEnumType = 0x40

	// RegisterPigeon100FieldStatemaskEnumLe LINE END
	RegisterPigeon100FieldStatemaskEnumLe RegisterPigeon100FieldState_maskEnumType = 0x80

	RegisterPigeon100FieldStatemaskShift = 24
	RegisterPigeon100FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon100Type) GetStatemask() RegisterPigeon100FieldState_maskEnumType {
	return RegisterPigeon100FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon100FieldStatemaskMask) >> RegisterPigeon100FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon100Type) SetStatemask(value RegisterPigeon100FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon100FieldStatemaskMask)|(uint32(value)<<RegisterPigeon100FieldStatemaskShift))
}

// RegisterPigeon101Type Panel Interface Signal Generator Register
type RegisterPigeon101Type uint32

func (r *RegisterPigeon101Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon101Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon101Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon101Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon101Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon101FieldSet_cntEnumType uint16

const (
	// RegisterPigeon101FieldSetcntEnumStart_active Start as active
	RegisterPigeon101FieldSetcntEnumStart_active RegisterPigeon101FieldSet_cntEnumType = 0x0

	RegisterPigeon101FieldSetcntShift = 0
	RegisterPigeon101FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon101Type) GetSetcnt() RegisterPigeon101FieldSet_cntEnumType {
	return RegisterPigeon101FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon101FieldSetcntMask) >> RegisterPigeon101FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon101Type) SetSetcnt(value RegisterPigeon101FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon101FieldSetcntMask)|(uint32(value)<<RegisterPigeon101FieldSetcntShift))
}

type RegisterPigeon101FieldClr_cntEnumType uint16

const (
	// RegisterPigeon101FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon101FieldClrcntEnumClear_using_mask RegisterPigeon101FieldClr_cntEnumType = 0x0

	RegisterPigeon101FieldClrcntShift = 16
	RegisterPigeon101FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon101Type) GetClrcnt() RegisterPigeon101FieldClr_cntEnumType {
	return RegisterPigeon101FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon101FieldClrcntMask) >> RegisterPigeon101FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon101Type) SetClrcnt(value RegisterPigeon101FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon101FieldClrcntMask)|(uint32(value)<<RegisterPigeon101FieldClrcntShift))
}

// RegisterPigeon102Type Panel Interface Signal Generator Register
type RegisterPigeon102Type uint32

func (r *RegisterPigeon102Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon102Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon102Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon102Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon102Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon102FieldSig_logicEnumType uint8

const (
	// RegisterPigeon102FieldSiglogicEnumDis No logic operation
	RegisterPigeon102FieldSiglogicEnumDis RegisterPigeon102FieldSig_logicEnumType = 0x0

	// RegisterPigeon102FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon102FieldSiglogicEnumAnd RegisterPigeon102FieldSig_logicEnumType = 0x1

	// RegisterPigeon102FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon102FieldSiglogicEnumOr RegisterPigeon102FieldSig_logicEnumType = 0x2

	// RegisterPigeon102FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon102FieldSiglogicEnumMask RegisterPigeon102FieldSig_logicEnumType = 0x3

	RegisterPigeon102FieldSiglogicShift = 0
	RegisterPigeon102FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon102Type) GetSiglogic() RegisterPigeon102FieldSig_logicEnumType {
	return RegisterPigeon102FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon102FieldSiglogicMask) >> RegisterPigeon102FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon102Type) SetSiglogic(value RegisterPigeon102FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon102FieldSiglogicMask)|(uint32(value)<<RegisterPigeon102FieldSiglogicShift))
}

type RegisterPigeon102FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon102FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon102FieldSiganotherEnumClear_using_mask RegisterPigeon102FieldSig_anotherEnumType = 0x0

	RegisterPigeon102FieldSiganotherShift = 4
	RegisterPigeon102FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon102Type) GetSiganother() RegisterPigeon102FieldSig_anotherEnumType {
	return RegisterPigeon102FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon102FieldSiganotherMask) >> RegisterPigeon102FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon102Type) SetSiganother(value RegisterPigeon102FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon102FieldSiganotherMask)|(uint32(value)<<RegisterPigeon102FieldSiganotherShift))
}

// RegisterPigeon110Type Panel Interface Signal Generator Register
type RegisterPigeon110Type uint32

func (r *RegisterPigeon110Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon110Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon110Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon110Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon110Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPigeon110FieldEnShift = 0
	RegisterPigeon110FieldEnMask  = 0x1
)

// GetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon110Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldEnMask) != 0
}

// SetEn Enable pigeon Mode on this signal
func (r *RegisterPigeon110Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon110FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldEnMask)
	}
}

type RegisterPigeon110FieldPolEnumType bool

const (
	// RegisterPigeon110FieldPolEnumActive_high Normal Signal (Active high)
	RegisterPigeon110FieldPolEnumActive_high RegisterPigeon110FieldPolEnumType = false

	// RegisterPigeon110FieldPolEnumActive_low Inverted signal (Active low)
	RegisterPigeon110FieldPolEnumActive_low RegisterPigeon110FieldPolEnumType = true

	RegisterPigeon110FieldPolShift = 1
	RegisterPigeon110FieldPolMask  = 0x2
)

// GetPol Polarity of signal output
func (r *RegisterPigeon110Type) GetPol() RegisterPigeon110FieldPolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldPolMask) != 0
}

// SetPol Polarity of signal output
func (r *RegisterPigeon110Type) SetPol(value RegisterPigeon110FieldPolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPigeon110FieldPolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldPolMask)
	}
}

type RegisterPigeon110FieldInc_selEnumType uint8

const (
	// RegisterPigeon110FieldIncselEnumPclk pclk
	RegisterPigeon110FieldIncselEnumPclk RegisterPigeon110FieldInc_selEnumType = 0x0

	// RegisterPigeon110FieldIncselEnumLine Line start pulse
	RegisterPigeon110FieldIncselEnumLine RegisterPigeon110FieldInc_selEnumType = 0x1

	// RegisterPigeon110FieldIncselEnumFrame Frame start pulse
	RegisterPigeon110FieldIncselEnumFrame RegisterPigeon110FieldInc_selEnumType = 0x2

	// RegisterPigeon110FieldIncselEnumSig_another Use another signal as tick event
	RegisterPigeon110FieldIncselEnumSig_another RegisterPigeon110FieldInc_selEnumType = 0x3

	RegisterPigeon110FieldIncselShift = 2
	RegisterPigeon110FieldIncselMask  = 0xc
)

// GetIncsel Event to incrment local counter
func (r *RegisterPigeon110Type) GetIncsel() RegisterPigeon110FieldInc_selEnumType {
	return RegisterPigeon110FieldInc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldIncselMask) >> RegisterPigeon110FieldIncselShift)
}

// SetIncsel Event to incrment local counter
func (r *RegisterPigeon110Type) SetIncsel(value RegisterPigeon110FieldInc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldIncselMask)|(uint32(value)<<RegisterPigeon110FieldIncselShift))
}

const (
	RegisterPigeon110FieldOffsetShift = 4
	RegisterPigeon110FieldOffsetMask  = 0xf0
)

// GetOffset offset on pclk unit
func (r *RegisterPigeon110Type) GetOffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldOffsetMask) >> RegisterPigeon110FieldOffsetShift)
}

// SetOffset offset on pclk unit
func (r *RegisterPigeon110Type) SetOffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldOffsetMask)|(uint32(value)<<RegisterPigeon110FieldOffsetShift))
}

type RegisterPigeon110FieldMask_cnt_selEnumType uint8

const (
	// RegisterPigeon110FieldMaskcntselEnumHstate_cnt pclk counter within one hscan state
	RegisterPigeon110FieldMaskcntselEnumHstate_cnt RegisterPigeon110FieldMask_cnt_selEnumType = 0x0

	// RegisterPigeon110FieldMaskcntselEnumHstate_cycle pclk cycle within one hscan state
	RegisterPigeon110FieldMaskcntselEnumHstate_cycle RegisterPigeon110FieldMask_cnt_selEnumType = 0x1

	// RegisterPigeon110FieldMaskcntselEnumVstate_cnt line counter within one vscan state
	RegisterPigeon110FieldMaskcntselEnumVstate_cnt RegisterPigeon110FieldMask_cnt_selEnumType = 0x2

	// RegisterPigeon110FieldMaskcntselEnumVstate_cycle line cycle within one vscan state
	RegisterPigeon110FieldMaskcntselEnumVstate_cycle RegisterPigeon110FieldMask_cnt_selEnumType = 0x3

	// RegisterPigeon110FieldMaskcntselEnumFrame_cnt frame counter
	RegisterPigeon110FieldMaskcntselEnumFrame_cnt RegisterPigeon110FieldMask_cnt_selEnumType = 0x4

	// RegisterPigeon110FieldMaskcntselEnumFrame_cycle frame cycle
	RegisterPigeon110FieldMaskcntselEnumFrame_cycle RegisterPigeon110FieldMask_cnt_selEnumType = 0x5

	// RegisterPigeon110FieldMaskcntselEnumHcnt horizontal counter (pclk counter within one line )
	RegisterPigeon110FieldMaskcntselEnumHcnt RegisterPigeon110FieldMask_cnt_selEnumType = 0x6

	// RegisterPigeon110FieldMaskcntselEnumVcnt vertical counter (line counter within one frame)
	RegisterPigeon110FieldMaskcntselEnumVcnt RegisterPigeon110FieldMask_cnt_selEnumType = 0x7

	RegisterPigeon110FieldMaskcntselShift = 8
	RegisterPigeon110FieldMaskcntselMask  = 0xf00
)

// GetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon110Type) GetMaskcntsel() RegisterPigeon110FieldMask_cnt_selEnumType {
	return RegisterPigeon110FieldMask_cnt_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldMaskcntselMask) >> RegisterPigeon110FieldMaskcntselShift)
}

// SetMaskcntsel select global counters as mask condition, use together with MASK_CNT
func (r *RegisterPigeon110Type) SetMaskcntsel(value RegisterPigeon110FieldMask_cnt_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldMaskcntselMask)|(uint32(value)<<RegisterPigeon110FieldMaskcntselShift))
}

const (
	RegisterPigeon110FieldMaskcntShift = 12
	RegisterPigeon110FieldMaskcntMask  = 0xfff000
)

// GetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon110Type) GetMaskcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldMaskcntMask) >> RegisterPigeon110FieldMaskcntShift)
}

// SetMaskcnt When the global counter selected through MASK_CNT_SEL matches value in this reg, pigeon local counter start ticking
func (r *RegisterPigeon110Type) SetMaskcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldMaskcntMask)|(uint32(value)<<RegisterPigeon110FieldMaskcntShift))
}

type RegisterPigeon110FieldState_maskEnumType uint8

const (
	// RegisterPigeon110FieldStatemaskEnumFs FRAME SYNC
	RegisterPigeon110FieldStatemaskEnumFs RegisterPigeon110FieldState_maskEnumType = 0x1

	// RegisterPigeon110FieldStatemaskEnumFb FRAME BEGIN
	RegisterPigeon110FieldStatemaskEnumFb RegisterPigeon110FieldState_maskEnumType = 0x2

	// RegisterPigeon110FieldStatemaskEnumFd FRAME DATA
	RegisterPigeon110FieldStatemaskEnumFd RegisterPigeon110FieldState_maskEnumType = 0x4

	// RegisterPigeon110FieldStatemaskEnumFe FRAME END
	RegisterPigeon110FieldStatemaskEnumFe RegisterPigeon110FieldState_maskEnumType = 0x8

	// RegisterPigeon110FieldStatemaskEnumLs LINE SYNC
	RegisterPigeon110FieldStatemaskEnumLs RegisterPigeon110FieldState_maskEnumType = 0x10

	// RegisterPigeon110FieldStatemaskEnumLb LINE BEGIN
	RegisterPigeon110FieldStatemaskEnumLb RegisterPigeon110FieldState_maskEnumType = 0x20

	// RegisterPigeon110FieldStatemaskEnumLd LINE DATA
	RegisterPigeon110FieldStatemaskEnumLd RegisterPigeon110FieldState_maskEnumType = 0x40

	// RegisterPigeon110FieldStatemaskEnumLe LINE END
	RegisterPigeon110FieldStatemaskEnumLe RegisterPigeon110FieldState_maskEnumType = 0x80

	RegisterPigeon110FieldStatemaskShift = 24
	RegisterPigeon110FieldStatemaskMask  = 0xff000000
)

// GetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon110Type) GetStatemask() RegisterPigeon110FieldState_maskEnumType {
	return RegisterPigeon110FieldState_maskEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon110FieldStatemaskMask) >> RegisterPigeon110FieldStatemaskShift)
}

// SetStatemask state_mask = (FS|FB|FD|FE) and (LS|LB|LD|LE) , select any combination of scan states as reference point for local counter to start ticking
func (r *RegisterPigeon110Type) SetStatemask(value RegisterPigeon110FieldState_maskEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon110FieldStatemaskMask)|(uint32(value)<<RegisterPigeon110FieldStatemaskShift))
}

// RegisterPigeon111Type Panel Interface Signal Generator Register
type RegisterPigeon111Type uint32

func (r *RegisterPigeon111Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon111Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon111Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon111Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon111Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon111FieldSet_cntEnumType uint16

const (
	// RegisterPigeon111FieldSetcntEnumStart_active Start as active
	RegisterPigeon111FieldSetcntEnumStart_active RegisterPigeon111FieldSet_cntEnumType = 0x0

	RegisterPigeon111FieldSetcntShift = 0
	RegisterPigeon111FieldSetcntMask  = 0xffff
)

// GetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon111Type) GetSetcnt() RegisterPigeon111FieldSet_cntEnumType {
	return RegisterPigeon111FieldSet_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon111FieldSetcntMask) >> RegisterPigeon111FieldSetcntShift)
}

// SetSetcnt Assert signal output when counter match this value
func (r *RegisterPigeon111Type) SetSetcnt(value RegisterPigeon111FieldSet_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon111FieldSetcntMask)|(uint32(value)<<RegisterPigeon111FieldSetcntShift))
}

type RegisterPigeon111FieldClr_cntEnumType uint16

const (
	// RegisterPigeon111FieldClrcntEnumClear_using_mask Keep active until mask off
	RegisterPigeon111FieldClrcntEnumClear_using_mask RegisterPigeon111FieldClr_cntEnumType = 0x0

	RegisterPigeon111FieldClrcntShift = 16
	RegisterPigeon111FieldClrcntMask  = 0xffff0000
)

// GetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon111Type) GetClrcnt() RegisterPigeon111FieldClr_cntEnumType {
	return RegisterPigeon111FieldClr_cntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon111FieldClrcntMask) >> RegisterPigeon111FieldClrcntShift)
}

// SetClrcnt Deassert signal output when counter match this value
func (r *RegisterPigeon111Type) SetClrcnt(value RegisterPigeon111FieldClr_cntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon111FieldClrcntMask)|(uint32(value)<<RegisterPigeon111FieldClrcntShift))
}

// RegisterPigeon112Type Panel Interface Signal Generator Register
type RegisterPigeon112Type uint32

func (r *RegisterPigeon112Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPigeon112Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPigeon112Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPigeon112Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPigeon112Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPigeon112FieldSig_logicEnumType uint8

const (
	// RegisterPigeon112FieldSiglogicEnumDis No logic operation
	RegisterPigeon112FieldSiglogicEnumDis RegisterPigeon112FieldSig_logicEnumType = 0x0

	// RegisterPigeon112FieldSiglogicEnumAnd sigout = sig_another AND this_sig
	RegisterPigeon112FieldSiglogicEnumAnd RegisterPigeon112FieldSig_logicEnumType = 0x1

	// RegisterPigeon112FieldSiglogicEnumOr sigout = sig_another OR this_sig
	RegisterPigeon112FieldSiglogicEnumOr RegisterPigeon112FieldSig_logicEnumType = 0x2

	// RegisterPigeon112FieldSiglogicEnumMask mask = sig_another AND other_masks
	RegisterPigeon112FieldSiglogicEnumMask RegisterPigeon112FieldSig_logicEnumType = 0x3

	RegisterPigeon112FieldSiglogicShift = 0
	RegisterPigeon112FieldSiglogicMask  = 0xf
)

// GetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon112Type) GetSiglogic() RegisterPigeon112FieldSig_logicEnumType {
	return RegisterPigeon112FieldSig_logicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon112FieldSiglogicMask) >> RegisterPigeon112FieldSiglogicShift)
}

// SetSiglogic Logic operation with another signal: DIS/AND/OR/COND
func (r *RegisterPigeon112Type) SetSiglogic(value RegisterPigeon112FieldSig_logicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon112FieldSiglogicMask)|(uint32(value)<<RegisterPigeon112FieldSiglogicShift))
}

type RegisterPigeon112FieldSig_anotherEnumType uint8

const (
	// RegisterPigeon112FieldSiganotherEnumClear_using_mask Keep active until mask off
	RegisterPigeon112FieldSiganotherEnumClear_using_mask RegisterPigeon112FieldSig_anotherEnumType = 0x0

	RegisterPigeon112FieldSiganotherShift = 4
	RegisterPigeon112FieldSiganotherMask  = 0x1f0
)

// GetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon112Type) GetSiganother() RegisterPigeon112FieldSig_anotherEnumType {
	return RegisterPigeon112FieldSig_anotherEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPigeon112FieldSiganotherMask) >> RegisterPigeon112FieldSiganotherShift)
}

// SetSiganother Select another signal for logic operation or as mask or counter tick event
func (r *RegisterPigeon112Type) SetSiganother(value RegisterPigeon112FieldSig_anotherEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPigeon112FieldSiganotherMask)|(uint32(value)<<RegisterPigeon112FieldSiganotherShift))
}

// RegisterLutctrlType Lookup Table Data Register.
type RegisterLutctrlType uint32

func (r *RegisterLutctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLutctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLutctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLutctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLutctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLutctrlFieldLutbypassShift = 0
	RegisterLutctrlFieldLutbypassMask  = 0x1
)

// GetLutbypass Setting this bit will bypass the LUT memory resource completely
func (r *RegisterLutctrlType) GetLutbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLutctrlFieldLutbypassMask) != 0
}

// SetLutbypass Setting this bit will bypass the LUT memory resource completely
func (r *RegisterLutctrlType) SetLutbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLutctrlFieldLutbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLutctrlFieldLutbypassMask)
	}
}

// RegisterLut0addrType Lookup Table Control Register.
type RegisterLut0addrType uint32

func (r *RegisterLut0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLut0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLut0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLut0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLut0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLut0addrFieldAddrShift = 0
	RegisterLut0addrFieldAddrMask  = 0xff
)

// GetAddr LUT indexed address pointer
func (r *RegisterLut0addrType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLut0addrFieldAddrMask) >> RegisterLut0addrFieldAddrShift)
}

// SetAddr LUT indexed address pointer
func (r *RegisterLut0addrType) SetAddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLut0addrFieldAddrMask)|(uint32(value)<<RegisterLut0addrFieldAddrShift))
}

// RegisterLut0dataType Lookup Table Data Register.
type RegisterLut0dataType uint32

func (r *RegisterLut0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLut0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLut0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLut0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLut0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLut0dataFieldDataShift = 0
	RegisterLut0dataFieldDataMask  = 0xffffffff
)

// GetData Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register
func (r *RegisterLut0dataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLut0dataFieldDataMask) >> RegisterLut0dataFieldDataShift)
}

// SetData Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register
func (r *RegisterLut0dataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLut0dataFieldDataMask)|(uint32(value)<<RegisterLut0dataFieldDataShift))
}

// RegisterLut1addrType Lookup Table Control Register.
type RegisterLut1addrType uint32

func (r *RegisterLut1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLut1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLut1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLut1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLut1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLut1addrFieldAddrShift = 0
	RegisterLut1addrFieldAddrMask  = 0xff
)

// GetAddr LUT indexed address pointer
func (r *RegisterLut1addrType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLut1addrFieldAddrMask) >> RegisterLut1addrFieldAddrShift)
}

// SetAddr LUT indexed address pointer
func (r *RegisterLut1addrType) SetAddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLut1addrFieldAddrMask)|(uint32(value)<<RegisterLut1addrFieldAddrShift))
}

// RegisterLut1dataType Lookup Table Data Register.
type RegisterLut1dataType uint32

func (r *RegisterLut1dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLut1dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLut1dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLut1dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLut1dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLut1dataFieldDataShift = 0
	RegisterLut1dataFieldDataMask  = 0xffffffff
)

// GetData Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register
func (r *RegisterLut1dataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLut1dataFieldDataMask) >> RegisterLut1dataFieldDataShift)
}

// SetData Writing this field will load 4 bytes, aligned to four byte boundaries, of data indexed by the ADDR field of the REG_LUT_CTRL register
func (r *RegisterLut1dataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLut1dataFieldDataMask)|(uint32(value)<<RegisterLut1dataFieldDataShift))
}
