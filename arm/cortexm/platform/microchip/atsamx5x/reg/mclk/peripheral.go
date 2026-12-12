//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package mclk

import (
	"unsafe"
	"volatile"
)

var (
	Mclk = (*_mclk)(unsafe.Pointer(uintptr(0x40000800)))
)

type _mclk struct {
	_        [1]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Hsdiv    RegisterHsdivType
	Cpudiv   RegisterCpudivType
	_        [10]byte
	Ahbmask  RegisterAhbmaskType
	Apbamask RegisterApbamaskType
	Apbbmask RegisterApbbmaskType
	Apbcmask RegisterApbcmaskType
	Apbdmask RegisterApbdmaskType
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldCkrdyShift = 0
	RegisterIntenclrFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready Interrupt Enable
func (r *RegisterIntenclrType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldCkrdyMask) != 0
}

// ClearCkrdy Clock Ready Interrupt Enable
//
// ClearCkrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldCkrdyMask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldCkrdyShift = 0
	RegisterIntensetFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready Interrupt Enable
func (r *RegisterIntensetType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldCkrdyMask) != 0
}

// SetCkrdy Clock Ready Interrupt Enable
//
// SetCkrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldCkrdyMask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldCkrdyShift = 0
	RegisterIntflagFieldCkrdyMask  = 0x1
)

// GetCkrdy Clock Ready
func (r *RegisterIntflagType) GetCkrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldCkrdyMask) != 0
}

// ClearCkrdy Clock Ready
//
// ClearCkrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearCkrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldCkrdyMask)
}

// RegisterHsdivType HS Clock Division
type RegisterHsdivType uint8

func (r *RegisterHsdivType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterHsdivType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterHsdivType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterHsdivType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterHsdivType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterHsdivFieldDivEnumType uint8

const (
	// RegisterHsdivFieldDivEnumDiv1 Divide by 1
	RegisterHsdivFieldDivEnumDiv1 RegisterHsdivFieldDivEnumType = 0x1

	RegisterHsdivFieldDivShift = 0
	RegisterHsdivFieldDivMask  = 0xff
)

// GetDiv CPU Clock Division Factor
func (r *RegisterHsdivType) GetDiv() RegisterHsdivFieldDivEnumType {
	return RegisterHsdivFieldDivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterHsdivFieldDivMask) >> RegisterHsdivFieldDivShift)
}

// RegisterCpudivType CPU Clock Division
type RegisterCpudivType uint8

func (r *RegisterCpudivType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCpudivType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCpudivType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCpudivType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCpudivType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterCpudivFieldDivEnumType uint8

const (
	// RegisterCpudivFieldDivEnumDiv1 Divide by 1
	RegisterCpudivFieldDivEnumDiv1 RegisterCpudivFieldDivEnumType = 0x1

	// RegisterCpudivFieldDivEnumDiv2 Divide by 2
	RegisterCpudivFieldDivEnumDiv2 RegisterCpudivFieldDivEnumType = 0x2

	// RegisterCpudivFieldDivEnumDiv4 Divide by 4
	RegisterCpudivFieldDivEnumDiv4 RegisterCpudivFieldDivEnumType = 0x4

	// RegisterCpudivFieldDivEnumDiv8 Divide by 8
	RegisterCpudivFieldDivEnumDiv8 RegisterCpudivFieldDivEnumType = 0x8

	// RegisterCpudivFieldDivEnumDiv16 Divide by 16
	RegisterCpudivFieldDivEnumDiv16 RegisterCpudivFieldDivEnumType = 0x10

	// RegisterCpudivFieldDivEnumDiv32 Divide by 32
	RegisterCpudivFieldDivEnumDiv32 RegisterCpudivFieldDivEnumType = 0x20

	// RegisterCpudivFieldDivEnumDiv64 Divide by 64
	RegisterCpudivFieldDivEnumDiv64 RegisterCpudivFieldDivEnumType = 0x40

	// RegisterCpudivFieldDivEnumDiv128 Divide by 128
	RegisterCpudivFieldDivEnumDiv128 RegisterCpudivFieldDivEnumType = 0x80

	RegisterCpudivFieldDivShift = 0
	RegisterCpudivFieldDivMask  = 0xff
)

// GetDiv Low-Power Clock Division Factor
func (r *RegisterCpudivType) GetDiv() RegisterCpudivFieldDivEnumType {
	return RegisterCpudivFieldDivEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCpudivFieldDivMask) >> RegisterCpudivFieldDivShift)
}

// SetDiv Low-Power Clock Division Factor
func (r *RegisterCpudivType) SetDiv(value RegisterCpudivFieldDivEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCpudivFieldDivMask)|(uint8(value)<<RegisterCpudivFieldDivShift))
}

// RegisterAhbmaskType AHB Mask
type RegisterAhbmaskType uint32

func (r *RegisterAhbmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbmaskFieldHpb0Shift = 0
	RegisterAhbmaskFieldHpb0Mask  = 0x1
)

// GetHpb0 HPB0 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb0Mask) != 0
}

// SetHpb0 HPB0 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb0Mask)
	}
}

const (
	RegisterAhbmaskFieldHpb1Shift = 1
	RegisterAhbmaskFieldHpb1Mask  = 0x2
)

// GetHpb1 HPB1 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb1Mask) != 0
}

// SetHpb1 HPB1 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb1Mask)
	}
}

const (
	RegisterAhbmaskFieldHpb2Shift = 2
	RegisterAhbmaskFieldHpb2Mask  = 0x4
)

// GetHpb2 HPB2 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb2Mask) != 0
}

// SetHpb2 HPB2 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb2Mask)
	}
}

const (
	RegisterAhbmaskFieldHpb3Shift = 3
	RegisterAhbmaskFieldHpb3Mask  = 0x8
)

// GetHpb3 HPB3 AHB Clock Mask
func (r *RegisterAhbmaskType) GetHpb3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHpb3Mask) != 0
}

// SetHpb3 HPB3 AHB Clock Mask
func (r *RegisterAhbmaskType) SetHpb3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHpb3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHpb3Mask)
	}
}

const (
	RegisterAhbmaskFieldDsuShift = 4
	RegisterAhbmaskFieldDsuMask  = 0x10
)

// GetDsu DSU AHB Clock Mask
func (r *RegisterAhbmaskType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldDsuMask) != 0
}

// SetDsu DSU AHB Clock Mask
func (r *RegisterAhbmaskType) SetDsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldDsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldDsuMask)
	}
}

const (
	RegisterAhbmaskFieldHmatrixShift = 5
	RegisterAhbmaskFieldHmatrixMask  = 0x20
)

// GetHmatrix HMATRIX AHB Clock Mask
func (r *RegisterAhbmaskType) GetHmatrix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHmatrixMask) != 0
}

// SetHmatrix HMATRIX AHB Clock Mask
func (r *RegisterAhbmaskType) SetHmatrix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHmatrixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHmatrixMask)
	}
}

const (
	RegisterAhbmaskFieldNvmctrlShift = 6
	RegisterAhbmaskFieldNvmctrlMask  = 0x40
)

// GetNvmctrl NVMCTRL AHB Clock Mask
func (r *RegisterAhbmaskType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldNvmctrlMask) != 0
}

// SetNvmctrl NVMCTRL AHB Clock Mask
func (r *RegisterAhbmaskType) SetNvmctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldNvmctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldNvmctrlMask)
	}
}

const (
	RegisterAhbmaskFieldHsramShift = 7
	RegisterAhbmaskFieldHsramMask  = 0x80
)

// GetHsram HSRAM AHB Clock Mask
func (r *RegisterAhbmaskType) GetHsram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldHsramMask) != 0
}

// SetHsram HSRAM AHB Clock Mask
func (r *RegisterAhbmaskType) SetHsram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldHsramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldHsramMask)
	}
}

const (
	RegisterAhbmaskFieldCmccShift = 8
	RegisterAhbmaskFieldCmccMask  = 0x100
)

// GetCmcc CMCC AHB Clock Mask
func (r *RegisterAhbmaskType) GetCmcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldCmccMask) != 0
}

// SetCmcc CMCC AHB Clock Mask
func (r *RegisterAhbmaskType) SetCmcc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldCmccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldCmccMask)
	}
}

const (
	RegisterAhbmaskFieldDmacShift = 9
	RegisterAhbmaskFieldDmacMask  = 0x200
)

// GetDmac DMAC AHB Clock Mask
func (r *RegisterAhbmaskType) GetDmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldDmacMask) != 0
}

// SetDmac DMAC AHB Clock Mask
func (r *RegisterAhbmaskType) SetDmac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldDmacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldDmacMask)
	}
}

const (
	RegisterAhbmaskFieldUsbShift = 10
	RegisterAhbmaskFieldUsbMask  = 0x400
)

// GetUsb USB AHB Clock Mask
func (r *RegisterAhbmaskType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldUsbMask) != 0
}

// SetUsb USB AHB Clock Mask
func (r *RegisterAhbmaskType) SetUsb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldUsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldUsbMask)
	}
}

const (
	RegisterAhbmaskFieldBkupramShift = 11
	RegisterAhbmaskFieldBkupramMask  = 0x800
)

// GetBkupram BKUPRAM AHB Clock Mask
func (r *RegisterAhbmaskType) GetBkupram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldBkupramMask) != 0
}

// SetBkupram BKUPRAM AHB Clock Mask
func (r *RegisterAhbmaskType) SetBkupram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldBkupramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldBkupramMask)
	}
}

const (
	RegisterAhbmaskFieldPacShift = 12
	RegisterAhbmaskFieldPacMask  = 0x1000
)

// GetPac PAC AHB Clock Mask
func (r *RegisterAhbmaskType) GetPac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldPacMask) != 0
}

// SetPac PAC AHB Clock Mask
func (r *RegisterAhbmaskType) SetPac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldPacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldPacMask)
	}
}

const (
	RegisterAhbmaskFieldQspiShift = 13
	RegisterAhbmaskFieldQspiMask  = 0x2000
)

// GetQspi QSPI AHB Clock Mask
func (r *RegisterAhbmaskType) GetQspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldQspiMask) != 0
}

// SetQspi QSPI AHB Clock Mask
func (r *RegisterAhbmaskType) SetQspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldQspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldQspiMask)
	}
}

const (
	RegisterAhbmaskFieldGmacShift = 14
	RegisterAhbmaskFieldGmacMask  = 0x4000
)

// GetGmac GMAC AHB Clock Mask
func (r *RegisterAhbmaskType) GetGmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldGmacMask) != 0
}

// SetGmac GMAC AHB Clock Mask
func (r *RegisterAhbmaskType) SetGmac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldGmacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldGmacMask)
	}
}

const (
	RegisterAhbmaskFieldSdhc0Shift = 15
	RegisterAhbmaskFieldSdhc0Mask  = 0x8000
)

// GetSdhc0 SDHC0 AHB Clock Mask
func (r *RegisterAhbmaskType) GetSdhc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldSdhc0Mask) != 0
}

// SetSdhc0 SDHC0 AHB Clock Mask
func (r *RegisterAhbmaskType) SetSdhc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldSdhc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldSdhc0Mask)
	}
}

const (
	RegisterAhbmaskFieldSdhc1Shift = 16
	RegisterAhbmaskFieldSdhc1Mask  = 0x10000
)

// GetSdhc1 SDHC1 AHB Clock Mask
func (r *RegisterAhbmaskType) GetSdhc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldSdhc1Mask) != 0
}

// SetSdhc1 SDHC1 AHB Clock Mask
func (r *RegisterAhbmaskType) SetSdhc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldSdhc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldSdhc1Mask)
	}
}

const (
	RegisterAhbmaskFieldCan0Shift = 17
	RegisterAhbmaskFieldCan0Mask  = 0x20000
)

// GetCan0 CAN0 AHB Clock Mask
func (r *RegisterAhbmaskType) GetCan0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldCan0Mask) != 0
}

// SetCan0 CAN0 AHB Clock Mask
func (r *RegisterAhbmaskType) SetCan0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldCan0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldCan0Mask)
	}
}

const (
	RegisterAhbmaskFieldCan1Shift = 18
	RegisterAhbmaskFieldCan1Mask  = 0x40000
)

// GetCan1 CAN1 AHB Clock Mask
func (r *RegisterAhbmaskType) GetCan1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldCan1Mask) != 0
}

// SetCan1 CAN1 AHB Clock Mask
func (r *RegisterAhbmaskType) SetCan1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldCan1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldCan1Mask)
	}
}

const (
	RegisterAhbmaskFieldIcmShift = 19
	RegisterAhbmaskFieldIcmMask  = 0x80000
)

// GetIcm ICM AHB Clock Mask
func (r *RegisterAhbmaskType) GetIcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldIcmMask) != 0
}

// SetIcm ICM AHB Clock Mask
func (r *RegisterAhbmaskType) SetIcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldIcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldIcmMask)
	}
}

const (
	RegisterAhbmaskFieldPukccShift = 20
	RegisterAhbmaskFieldPukccMask  = 0x100000
)

// GetPukcc PUKCC AHB Clock Mask
func (r *RegisterAhbmaskType) GetPukcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldPukccMask) != 0
}

// SetPukcc PUKCC AHB Clock Mask
func (r *RegisterAhbmaskType) SetPukcc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldPukccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldPukccMask)
	}
}

const (
	RegisterAhbmaskFieldQspi2xShift = 21
	RegisterAhbmaskFieldQspi2xMask  = 0x200000
)

// GetQspi2x QSPI_2X AHB Clock Mask
func (r *RegisterAhbmaskType) GetQspi2x() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldQspi2xMask) != 0
}

// SetQspi2x QSPI_2X AHB Clock Mask
func (r *RegisterAhbmaskType) SetQspi2x(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldQspi2xMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldQspi2xMask)
	}
}

const (
	RegisterAhbmaskFieldNvmctrlsmeepromShift = 22
	RegisterAhbmaskFieldNvmctrlsmeepromMask  = 0x400000
)

// GetNvmctrlsmeeprom NVMCTRL_SMEEPROM AHB Clock Mask
func (r *RegisterAhbmaskType) GetNvmctrlsmeeprom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldNvmctrlsmeepromMask) != 0
}

// SetNvmctrlsmeeprom NVMCTRL_SMEEPROM AHB Clock Mask
func (r *RegisterAhbmaskType) SetNvmctrlsmeeprom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldNvmctrlsmeepromMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldNvmctrlsmeepromMask)
	}
}

const (
	RegisterAhbmaskFieldNvmctrlcacheShift = 23
	RegisterAhbmaskFieldNvmctrlcacheMask  = 0x800000
)

// GetNvmctrlcache NVMCTRL_CACHE AHB Clock Mask
func (r *RegisterAhbmaskType) GetNvmctrlcache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhbmaskFieldNvmctrlcacheMask) != 0
}

// SetNvmctrlcache NVMCTRL_CACHE AHB Clock Mask
func (r *RegisterAhbmaskType) SetNvmctrlcache(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhbmaskFieldNvmctrlcacheMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhbmaskFieldNvmctrlcacheMask)
	}
}

// RegisterApbamaskType APBA Mask
type RegisterApbamaskType uint32

func (r *RegisterApbamaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbamaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbamaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbamaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbamaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbamaskFieldPacShift = 0
	RegisterApbamaskFieldPacMask  = 0x1
)

// GetPac PAC APB Clock Enable
func (r *RegisterApbamaskType) GetPac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldPacMask) != 0
}

// SetPac PAC APB Clock Enable
func (r *RegisterApbamaskType) SetPac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldPacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldPacMask)
	}
}

const (
	RegisterApbamaskFieldPmShift = 1
	RegisterApbamaskFieldPmMask  = 0x2
)

// GetPm PM APB Clock Enable
func (r *RegisterApbamaskType) GetPm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldPmMask) != 0
}

// SetPm PM APB Clock Enable
func (r *RegisterApbamaskType) SetPm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldPmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldPmMask)
	}
}

const (
	RegisterApbamaskFieldMclkShift = 2
	RegisterApbamaskFieldMclkMask  = 0x4
)

// GetMclk MCLK APB Clock Enable
func (r *RegisterApbamaskType) GetMclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldMclkMask) != 0
}

// SetMclk MCLK APB Clock Enable
func (r *RegisterApbamaskType) SetMclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldMclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldMclkMask)
	}
}

const (
	RegisterApbamaskFieldRstcShift = 3
	RegisterApbamaskFieldRstcMask  = 0x8
)

// GetRstc RSTC APB Clock Enable
func (r *RegisterApbamaskType) GetRstc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldRstcMask) != 0
}

// SetRstc RSTC APB Clock Enable
func (r *RegisterApbamaskType) SetRstc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldRstcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldRstcMask)
	}
}

const (
	RegisterApbamaskFieldOscctrlShift = 4
	RegisterApbamaskFieldOscctrlMask  = 0x10
)

// GetOscctrl OSCCTRL APB Clock Enable
func (r *RegisterApbamaskType) GetOscctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldOscctrlMask) != 0
}

// SetOscctrl OSCCTRL APB Clock Enable
func (r *RegisterApbamaskType) SetOscctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldOscctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldOscctrlMask)
	}
}

const (
	RegisterApbamaskFieldOsc32kctrlShift = 5
	RegisterApbamaskFieldOsc32kctrlMask  = 0x20
)

// GetOsc32kctrl OSC32KCTRL APB Clock Enable
func (r *RegisterApbamaskType) GetOsc32kctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldOsc32kctrlMask) != 0
}

// SetOsc32kctrl OSC32KCTRL APB Clock Enable
func (r *RegisterApbamaskType) SetOsc32kctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldOsc32kctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldOsc32kctrlMask)
	}
}

const (
	RegisterApbamaskFieldSupcShift = 6
	RegisterApbamaskFieldSupcMask  = 0x40
)

// GetSupc SUPC APB Clock Enable
func (r *RegisterApbamaskType) GetSupc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldSupcMask) != 0
}

// SetSupc SUPC APB Clock Enable
func (r *RegisterApbamaskType) SetSupc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldSupcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldSupcMask)
	}
}

const (
	RegisterApbamaskFieldGclkShift = 7
	RegisterApbamaskFieldGclkMask  = 0x80
)

// GetGclk GCLK APB Clock Enable
func (r *RegisterApbamaskType) GetGclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldGclkMask) != 0
}

// SetGclk GCLK APB Clock Enable
func (r *RegisterApbamaskType) SetGclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldGclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldGclkMask)
	}
}

const (
	RegisterApbamaskFieldWdtShift = 8
	RegisterApbamaskFieldWdtMask  = 0x100
)

// GetWdt WDT APB Clock Enable
func (r *RegisterApbamaskType) GetWdt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldWdtMask) != 0
}

// SetWdt WDT APB Clock Enable
func (r *RegisterApbamaskType) SetWdt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldWdtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldWdtMask)
	}
}

const (
	RegisterApbamaskFieldRtcShift = 9
	RegisterApbamaskFieldRtcMask  = 0x200
)

// GetRtc RTC APB Clock Enable
func (r *RegisterApbamaskType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldRtcMask) != 0
}

// SetRtc RTC APB Clock Enable
func (r *RegisterApbamaskType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldRtcMask)
	}
}

const (
	RegisterApbamaskFieldEicShift = 10
	RegisterApbamaskFieldEicMask  = 0x400
)

// GetEic EIC APB Clock Enable
func (r *RegisterApbamaskType) GetEic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldEicMask) != 0
}

// SetEic EIC APB Clock Enable
func (r *RegisterApbamaskType) SetEic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldEicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldEicMask)
	}
}

const (
	RegisterApbamaskFieldFreqmShift = 11
	RegisterApbamaskFieldFreqmMask  = 0x800
)

// GetFreqm FREQM APB Clock Enable
func (r *RegisterApbamaskType) GetFreqm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldFreqmMask) != 0
}

// SetFreqm FREQM APB Clock Enable
func (r *RegisterApbamaskType) SetFreqm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldFreqmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldFreqmMask)
	}
}

const (
	RegisterApbamaskFieldSercom0Shift = 12
	RegisterApbamaskFieldSercom0Mask  = 0x1000
)

// GetSercom0 SERCOM0 APB Clock Enable
func (r *RegisterApbamaskType) GetSercom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldSercom0Mask) != 0
}

// SetSercom0 SERCOM0 APB Clock Enable
func (r *RegisterApbamaskType) SetSercom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldSercom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldSercom0Mask)
	}
}

const (
	RegisterApbamaskFieldSercom1Shift = 13
	RegisterApbamaskFieldSercom1Mask  = 0x2000
)

// GetSercom1 SERCOM1 APB Clock Enable
func (r *RegisterApbamaskType) GetSercom1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldSercom1Mask) != 0
}

// SetSercom1 SERCOM1 APB Clock Enable
func (r *RegisterApbamaskType) SetSercom1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldSercom1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldSercom1Mask)
	}
}

const (
	RegisterApbamaskFieldTc0Shift = 14
	RegisterApbamaskFieldTc0Mask  = 0x4000
)

// GetTc0 TC0 APB Clock Enable
func (r *RegisterApbamaskType) GetTc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldTc0Mask) != 0
}

// SetTc0 TC0 APB Clock Enable
func (r *RegisterApbamaskType) SetTc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldTc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldTc0Mask)
	}
}

const (
	RegisterApbamaskFieldTc1Shift = 15
	RegisterApbamaskFieldTc1Mask  = 0x8000
)

// GetTc1 TC1 APB Clock Enable
func (r *RegisterApbamaskType) GetTc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbamaskFieldTc1Mask) != 0
}

// SetTc1 TC1 APB Clock Enable
func (r *RegisterApbamaskType) SetTc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbamaskFieldTc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbamaskFieldTc1Mask)
	}
}

// RegisterApbbmaskType APBB Mask
type RegisterApbbmaskType uint32

func (r *RegisterApbbmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbbmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbbmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbbmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbbmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbbmaskFieldUsbShift = 0
	RegisterApbbmaskFieldUsbMask  = 0x1
)

// GetUsb USB APB Clock Enable
func (r *RegisterApbbmaskType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldUsbMask) != 0
}

// SetUsb USB APB Clock Enable
func (r *RegisterApbbmaskType) SetUsb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldUsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldUsbMask)
	}
}

const (
	RegisterApbbmaskFieldDsuShift = 1
	RegisterApbbmaskFieldDsuMask  = 0x2
)

// GetDsu DSU APB Clock Enable
func (r *RegisterApbbmaskType) GetDsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldDsuMask) != 0
}

// SetDsu DSU APB Clock Enable
func (r *RegisterApbbmaskType) SetDsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldDsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldDsuMask)
	}
}

const (
	RegisterApbbmaskFieldNvmctrlShift = 2
	RegisterApbbmaskFieldNvmctrlMask  = 0x4
)

// GetNvmctrl NVMCTRL APB Clock Enable
func (r *RegisterApbbmaskType) GetNvmctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldNvmctrlMask) != 0
}

// SetNvmctrl NVMCTRL APB Clock Enable
func (r *RegisterApbbmaskType) SetNvmctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldNvmctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldNvmctrlMask)
	}
}

const (
	RegisterApbbmaskFieldPortShift = 4
	RegisterApbbmaskFieldPortMask  = 0x10
)

// GetPort PORT APB Clock Enable
func (r *RegisterApbbmaskType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldPortMask) != 0
}

// SetPort PORT APB Clock Enable
func (r *RegisterApbbmaskType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldPortMask)
	}
}

const (
	RegisterApbbmaskFieldHmatrixShift = 6
	RegisterApbbmaskFieldHmatrixMask  = 0x40
)

// GetHmatrix HMATRIX APB Clock Enable
func (r *RegisterApbbmaskType) GetHmatrix() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldHmatrixMask) != 0
}

// SetHmatrix HMATRIX APB Clock Enable
func (r *RegisterApbbmaskType) SetHmatrix(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldHmatrixMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldHmatrixMask)
	}
}

const (
	RegisterApbbmaskFieldEvsysShift = 7
	RegisterApbbmaskFieldEvsysMask  = 0x80
)

// GetEvsys EVSYS APB Clock Enable
func (r *RegisterApbbmaskType) GetEvsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldEvsysMask) != 0
}

// SetEvsys EVSYS APB Clock Enable
func (r *RegisterApbbmaskType) SetEvsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldEvsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldEvsysMask)
	}
}

const (
	RegisterApbbmaskFieldSercom2Shift = 9
	RegisterApbbmaskFieldSercom2Mask  = 0x200
)

// GetSercom2 SERCOM2 APB Clock Enable
func (r *RegisterApbbmaskType) GetSercom2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldSercom2Mask) != 0
}

// SetSercom2 SERCOM2 APB Clock Enable
func (r *RegisterApbbmaskType) SetSercom2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldSercom2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldSercom2Mask)
	}
}

const (
	RegisterApbbmaskFieldSercom3Shift = 10
	RegisterApbbmaskFieldSercom3Mask  = 0x400
)

// GetSercom3 SERCOM3 APB Clock Enable
func (r *RegisterApbbmaskType) GetSercom3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldSercom3Mask) != 0
}

// SetSercom3 SERCOM3 APB Clock Enable
func (r *RegisterApbbmaskType) SetSercom3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldSercom3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldSercom3Mask)
	}
}

const (
	RegisterApbbmaskFieldTcc0Shift = 11
	RegisterApbbmaskFieldTcc0Mask  = 0x800
)

// GetTcc0 TCC0 APB Clock Enable
func (r *RegisterApbbmaskType) GetTcc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldTcc0Mask) != 0
}

// SetTcc0 TCC0 APB Clock Enable
func (r *RegisterApbbmaskType) SetTcc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldTcc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldTcc0Mask)
	}
}

const (
	RegisterApbbmaskFieldTcc1Shift = 12
	RegisterApbbmaskFieldTcc1Mask  = 0x1000
)

// GetTcc1 TCC1 APB Clock Enable
func (r *RegisterApbbmaskType) GetTcc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldTcc1Mask) != 0
}

// SetTcc1 TCC1 APB Clock Enable
func (r *RegisterApbbmaskType) SetTcc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldTcc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldTcc1Mask)
	}
}

const (
	RegisterApbbmaskFieldTc2Shift = 13
	RegisterApbbmaskFieldTc2Mask  = 0x2000
)

// GetTc2 TC2 APB Clock Enable
func (r *RegisterApbbmaskType) GetTc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldTc2Mask) != 0
}

// SetTc2 TC2 APB Clock Enable
func (r *RegisterApbbmaskType) SetTc2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldTc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldTc2Mask)
	}
}

const (
	RegisterApbbmaskFieldTc3Shift = 14
	RegisterApbbmaskFieldTc3Mask  = 0x4000
)

// GetTc3 TC3 APB Clock Enable
func (r *RegisterApbbmaskType) GetTc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldTc3Mask) != 0
}

// SetTc3 TC3 APB Clock Enable
func (r *RegisterApbbmaskType) SetTc3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldTc3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldTc3Mask)
	}
}

const (
	RegisterApbbmaskFieldRameccShift = 16
	RegisterApbbmaskFieldRameccMask  = 0x10000
)

// GetRamecc RAMECC APB Clock Enable
func (r *RegisterApbbmaskType) GetRamecc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbbmaskFieldRameccMask) != 0
}

// SetRamecc RAMECC APB Clock Enable
func (r *RegisterApbbmaskType) SetRamecc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbbmaskFieldRameccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbbmaskFieldRameccMask)
	}
}

// RegisterApbcmaskType APBC Mask
type RegisterApbcmaskType uint32

func (r *RegisterApbcmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbcmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbcmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbcmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbcmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbcmaskFieldGmacShift = 2
	RegisterApbcmaskFieldGmacMask  = 0x4
)

// GetGmac GMAC APB Clock Enable
func (r *RegisterApbcmaskType) GetGmac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldGmacMask) != 0
}

// SetGmac GMAC APB Clock Enable
func (r *RegisterApbcmaskType) SetGmac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldGmacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldGmacMask)
	}
}

const (
	RegisterApbcmaskFieldTcc2Shift = 3
	RegisterApbcmaskFieldTcc2Mask  = 0x8
)

// GetTcc2 TCC2 APB Clock Enable
func (r *RegisterApbcmaskType) GetTcc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTcc2Mask) != 0
}

// SetTcc2 TCC2 APB Clock Enable
func (r *RegisterApbcmaskType) SetTcc2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTcc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTcc2Mask)
	}
}

const (
	RegisterApbcmaskFieldTcc3Shift = 4
	RegisterApbcmaskFieldTcc3Mask  = 0x10
)

// GetTcc3 TCC3 APB Clock Enable
func (r *RegisterApbcmaskType) GetTcc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTcc3Mask) != 0
}

// SetTcc3 TCC3 APB Clock Enable
func (r *RegisterApbcmaskType) SetTcc3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTcc3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTcc3Mask)
	}
}

const (
	RegisterApbcmaskFieldTc4Shift = 5
	RegisterApbcmaskFieldTc4Mask  = 0x20
)

// GetTc4 TC4 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc4Mask) != 0
}

// SetTc4 TC4 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc4Mask)
	}
}

const (
	RegisterApbcmaskFieldTc5Shift = 6
	RegisterApbcmaskFieldTc5Mask  = 0x40
)

// GetTc5 TC5 APB Clock Enable
func (r *RegisterApbcmaskType) GetTc5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTc5Mask) != 0
}

// SetTc5 TC5 APB Clock Enable
func (r *RegisterApbcmaskType) SetTc5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTc5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTc5Mask)
	}
}

const (
	RegisterApbcmaskFieldPdecShift = 7
	RegisterApbcmaskFieldPdecMask  = 0x80
)

// GetPdec PDEC APB Clock Enable
func (r *RegisterApbcmaskType) GetPdec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldPdecMask) != 0
}

// SetPdec PDEC APB Clock Enable
func (r *RegisterApbcmaskType) SetPdec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldPdecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldPdecMask)
	}
}

const (
	RegisterApbcmaskFieldAcShift = 8
	RegisterApbcmaskFieldAcMask  = 0x100
)

// GetAc AC APB Clock Enable
func (r *RegisterApbcmaskType) GetAc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldAcMask) != 0
}

// SetAc AC APB Clock Enable
func (r *RegisterApbcmaskType) SetAc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldAcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldAcMask)
	}
}

const (
	RegisterApbcmaskFieldAesShift = 9
	RegisterApbcmaskFieldAesMask  = 0x200
)

// GetAes AES APB Clock Enable
func (r *RegisterApbcmaskType) GetAes() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldAesMask) != 0
}

// SetAes AES APB Clock Enable
func (r *RegisterApbcmaskType) SetAes(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldAesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldAesMask)
	}
}

const (
	RegisterApbcmaskFieldTrngShift = 10
	RegisterApbcmaskFieldTrngMask  = 0x400
)

// GetTrng TRNG APB Clock Enable
func (r *RegisterApbcmaskType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldTrngMask) != 0
}

// SetTrng TRNG APB Clock Enable
func (r *RegisterApbcmaskType) SetTrng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldTrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldTrngMask)
	}
}

const (
	RegisterApbcmaskFieldIcmShift = 11
	RegisterApbcmaskFieldIcmMask  = 0x800
)

// GetIcm ICM APB Clock Enable
func (r *RegisterApbcmaskType) GetIcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldIcmMask) != 0
}

// SetIcm ICM APB Clock Enable
func (r *RegisterApbcmaskType) SetIcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldIcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldIcmMask)
	}
}

const (
	RegisterApbcmaskFieldQspiShift = 13
	RegisterApbcmaskFieldQspiMask  = 0x2000
)

// GetQspi QSPI APB Clock Enable
func (r *RegisterApbcmaskType) GetQspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldQspiMask) != 0
}

// SetQspi QSPI APB Clock Enable
func (r *RegisterApbcmaskType) SetQspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldQspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldQspiMask)
	}
}

const (
	RegisterApbcmaskFieldCclShift = 14
	RegisterApbcmaskFieldCclMask  = 0x4000
)

// GetCcl CCL APB Clock Enable
func (r *RegisterApbcmaskType) GetCcl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbcmaskFieldCclMask) != 0
}

// SetCcl CCL APB Clock Enable
func (r *RegisterApbcmaskType) SetCcl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbcmaskFieldCclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbcmaskFieldCclMask)
	}
}

// RegisterApbdmaskType APBD Mask
type RegisterApbdmaskType uint32

func (r *RegisterApbdmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbdmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbdmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbdmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbdmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbdmaskFieldSercom4Shift = 0
	RegisterApbdmaskFieldSercom4Mask  = 0x1
)

// GetSercom4 SERCOM4 APB Clock Enable
func (r *RegisterApbdmaskType) GetSercom4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldSercom4Mask) != 0
}

// SetSercom4 SERCOM4 APB Clock Enable
func (r *RegisterApbdmaskType) SetSercom4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldSercom4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldSercom4Mask)
	}
}

const (
	RegisterApbdmaskFieldSercom5Shift = 1
	RegisterApbdmaskFieldSercom5Mask  = 0x2
)

// GetSercom5 SERCOM5 APB Clock Enable
func (r *RegisterApbdmaskType) GetSercom5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldSercom5Mask) != 0
}

// SetSercom5 SERCOM5 APB Clock Enable
func (r *RegisterApbdmaskType) SetSercom5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldSercom5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldSercom5Mask)
	}
}

const (
	RegisterApbdmaskFieldSercom6Shift = 2
	RegisterApbdmaskFieldSercom6Mask  = 0x4
)

// GetSercom6 SERCOM6 APB Clock Enable
func (r *RegisterApbdmaskType) GetSercom6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldSercom6Mask) != 0
}

// SetSercom6 SERCOM6 APB Clock Enable
func (r *RegisterApbdmaskType) SetSercom6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldSercom6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldSercom6Mask)
	}
}

const (
	RegisterApbdmaskFieldSercom7Shift = 3
	RegisterApbdmaskFieldSercom7Mask  = 0x8
)

// GetSercom7 SERCOM7 APB Clock Enable
func (r *RegisterApbdmaskType) GetSercom7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldSercom7Mask) != 0
}

// SetSercom7 SERCOM7 APB Clock Enable
func (r *RegisterApbdmaskType) SetSercom7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldSercom7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldSercom7Mask)
	}
}

const (
	RegisterApbdmaskFieldTcc4Shift = 4
	RegisterApbdmaskFieldTcc4Mask  = 0x10
)

// GetTcc4 TCC4 APB Clock Enable
func (r *RegisterApbdmaskType) GetTcc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldTcc4Mask) != 0
}

// SetTcc4 TCC4 APB Clock Enable
func (r *RegisterApbdmaskType) SetTcc4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldTcc4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldTcc4Mask)
	}
}

const (
	RegisterApbdmaskFieldTc6Shift = 5
	RegisterApbdmaskFieldTc6Mask  = 0x20
)

// GetTc6 TC6 APB Clock Enable
func (r *RegisterApbdmaskType) GetTc6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldTc6Mask) != 0
}

// SetTc6 TC6 APB Clock Enable
func (r *RegisterApbdmaskType) SetTc6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldTc6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldTc6Mask)
	}
}

const (
	RegisterApbdmaskFieldTc7Shift = 6
	RegisterApbdmaskFieldTc7Mask  = 0x40
)

// GetTc7 TC7 APB Clock Enable
func (r *RegisterApbdmaskType) GetTc7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldTc7Mask) != 0
}

// SetTc7 TC7 APB Clock Enable
func (r *RegisterApbdmaskType) SetTc7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldTc7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldTc7Mask)
	}
}

const (
	RegisterApbdmaskFieldAdc0Shift = 7
	RegisterApbdmaskFieldAdc0Mask  = 0x80
)

// GetAdc0 ADC0 APB Clock Enable
func (r *RegisterApbdmaskType) GetAdc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldAdc0Mask) != 0
}

// SetAdc0 ADC0 APB Clock Enable
func (r *RegisterApbdmaskType) SetAdc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldAdc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldAdc0Mask)
	}
}

const (
	RegisterApbdmaskFieldAdc1Shift = 8
	RegisterApbdmaskFieldAdc1Mask  = 0x100
)

// GetAdc1 ADC1 APB Clock Enable
func (r *RegisterApbdmaskType) GetAdc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldAdc1Mask) != 0
}

// SetAdc1 ADC1 APB Clock Enable
func (r *RegisterApbdmaskType) SetAdc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldAdc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldAdc1Mask)
	}
}

const (
	RegisterApbdmaskFieldDacShift = 9
	RegisterApbdmaskFieldDacMask  = 0x200
)

// GetDac DAC APB Clock Enable
func (r *RegisterApbdmaskType) GetDac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldDacMask) != 0
}

// SetDac DAC APB Clock Enable
func (r *RegisterApbdmaskType) SetDac(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldDacMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldDacMask)
	}
}

const (
	RegisterApbdmaskFieldI2sShift = 10
	RegisterApbdmaskFieldI2sMask  = 0x400
)

// GetI2s I2S APB Clock Enable
func (r *RegisterApbdmaskType) GetI2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldI2sMask) != 0
}

// SetI2s I2S APB Clock Enable
func (r *RegisterApbdmaskType) SetI2s(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldI2sMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldI2sMask)
	}
}

const (
	RegisterApbdmaskFieldPccShift = 11
	RegisterApbdmaskFieldPccMask  = 0x800
)

// GetPcc PCC APB Clock Enable
func (r *RegisterApbdmaskType) GetPcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdmaskFieldPccMask) != 0
}

// SetPcc PCC APB Clock Enable
func (r *RegisterApbdmaskType) SetPcc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdmaskFieldPccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdmaskFieldPccMask)
	}
}
