//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package psm

import (
	"unsafe"
	"volatile"
)

var (
	Psm = (*_psm)(unsafe.Pointer(uintptr(0x40010000)))
)

type _psm struct {
	Frceon  RegisterFrceonType
	Frceoff RegisterFrceoffType
	Wdsel   RegisterWdselType
	Done    RegisterDoneType
}

// RegisterFrceonType Force block out of reset (i.e. power it on)
type RegisterFrceonType uint32

func (r *RegisterFrceonType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrceonType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrceonType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrceonType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrceonType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrceonFieldRoscShift = 0
	RegisterFrceonFieldRoscMask  = 0x1
)

func (r *RegisterFrceonType) GetRosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldRoscMask) != 0
}

func (r *RegisterFrceonType) SetRosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldRoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldRoscMask)
	}
}

const (
	RegisterFrceonFieldXoscShift = 1
	RegisterFrceonFieldXoscMask  = 0x2
)

func (r *RegisterFrceonType) GetXosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldXoscMask) != 0
}

func (r *RegisterFrceonType) SetXosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldXoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldXoscMask)
	}
}

const (
	RegisterFrceonFieldClocksShift = 2
	RegisterFrceonFieldClocksMask  = 0x4
)

func (r *RegisterFrceonType) GetClocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldClocksMask) != 0
}

func (r *RegisterFrceonType) SetClocks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldClocksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldClocksMask)
	}
}

const (
	RegisterFrceonFieldResetsShift = 3
	RegisterFrceonFieldResetsMask  = 0x8
)

func (r *RegisterFrceonType) GetResets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldResetsMask) != 0
}

func (r *RegisterFrceonType) SetResets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldResetsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldResetsMask)
	}
}

const (
	RegisterFrceonFieldBusfabricShift = 4
	RegisterFrceonFieldBusfabricMask  = 0x10
)

func (r *RegisterFrceonType) GetBusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldBusfabricMask) != 0
}

func (r *RegisterFrceonType) SetBusfabric(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldBusfabricMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldBusfabricMask)
	}
}

const (
	RegisterFrceonFieldRomShift = 5
	RegisterFrceonFieldRomMask  = 0x20
)

func (r *RegisterFrceonType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldRomMask) != 0
}

func (r *RegisterFrceonType) SetRom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldRomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldRomMask)
	}
}

const (
	RegisterFrceonFieldSram0Shift = 6
	RegisterFrceonFieldSram0Mask  = 0x40
)

func (r *RegisterFrceonType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram0Mask) != 0
}

func (r *RegisterFrceonType) SetSram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram0Mask)
	}
}

const (
	RegisterFrceonFieldSram1Shift = 7
	RegisterFrceonFieldSram1Mask  = 0x80
)

func (r *RegisterFrceonType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram1Mask) != 0
}

func (r *RegisterFrceonType) SetSram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram1Mask)
	}
}

const (
	RegisterFrceonFieldSram2Shift = 8
	RegisterFrceonFieldSram2Mask  = 0x100
)

func (r *RegisterFrceonType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram2Mask) != 0
}

func (r *RegisterFrceonType) SetSram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram2Mask)
	}
}

const (
	RegisterFrceonFieldSram3Shift = 9
	RegisterFrceonFieldSram3Mask  = 0x200
)

func (r *RegisterFrceonType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram3Mask) != 0
}

func (r *RegisterFrceonType) SetSram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram3Mask)
	}
}

const (
	RegisterFrceonFieldSram4Shift = 10
	RegisterFrceonFieldSram4Mask  = 0x400
)

func (r *RegisterFrceonType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram4Mask) != 0
}

func (r *RegisterFrceonType) SetSram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram4Mask)
	}
}

const (
	RegisterFrceonFieldSram5Shift = 11
	RegisterFrceonFieldSram5Mask  = 0x800
)

func (r *RegisterFrceonType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram5Mask) != 0
}

func (r *RegisterFrceonType) SetSram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram5Mask)
	}
}

const (
	RegisterFrceonFieldXipShift = 12
	RegisterFrceonFieldXipMask  = 0x1000
)

func (r *RegisterFrceonType) GetXip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldXipMask) != 0
}

func (r *RegisterFrceonType) SetXip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldXipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldXipMask)
	}
}

const (
	RegisterFrceonFieldVregandchipresetShift = 13
	RegisterFrceonFieldVregandchipresetMask  = 0x2000
)

func (r *RegisterFrceonType) GetVregandchipreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldVregandchipresetMask) != 0
}

func (r *RegisterFrceonType) SetVregandchipreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldVregandchipresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldVregandchipresetMask)
	}
}

const (
	RegisterFrceonFieldSioShift = 14
	RegisterFrceonFieldSioMask  = 0x4000
)

func (r *RegisterFrceonType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSioMask) != 0
}

func (r *RegisterFrceonType) SetSio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSioMask)
	}
}

const (
	RegisterFrceonFieldProc0Shift = 15
	RegisterFrceonFieldProc0Mask  = 0x8000
)

func (r *RegisterFrceonType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldProc0Mask) != 0
}

func (r *RegisterFrceonType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldProc0Mask)
	}
}

const (
	RegisterFrceonFieldProc1Shift = 16
	RegisterFrceonFieldProc1Mask  = 0x10000
)

func (r *RegisterFrceonType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldProc1Mask) != 0
}

func (r *RegisterFrceonType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldProc1Mask)
	}
}

// RegisterFrceoffType Force into reset (i.e. power it off)
type RegisterFrceoffType uint32

func (r *RegisterFrceoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrceoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrceoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrceoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrceoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrceoffFieldRoscShift = 0
	RegisterFrceoffFieldRoscMask  = 0x1
)

func (r *RegisterFrceoffType) GetRosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldRoscMask) != 0
}

func (r *RegisterFrceoffType) SetRosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldRoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldRoscMask)
	}
}

const (
	RegisterFrceoffFieldXoscShift = 1
	RegisterFrceoffFieldXoscMask  = 0x2
)

func (r *RegisterFrceoffType) GetXosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldXoscMask) != 0
}

func (r *RegisterFrceoffType) SetXosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldXoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldXoscMask)
	}
}

const (
	RegisterFrceoffFieldClocksShift = 2
	RegisterFrceoffFieldClocksMask  = 0x4
)

func (r *RegisterFrceoffType) GetClocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldClocksMask) != 0
}

func (r *RegisterFrceoffType) SetClocks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldClocksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldClocksMask)
	}
}

const (
	RegisterFrceoffFieldResetsShift = 3
	RegisterFrceoffFieldResetsMask  = 0x8
)

func (r *RegisterFrceoffType) GetResets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldResetsMask) != 0
}

func (r *RegisterFrceoffType) SetResets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldResetsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldResetsMask)
	}
}

const (
	RegisterFrceoffFieldBusfabricShift = 4
	RegisterFrceoffFieldBusfabricMask  = 0x10
)

func (r *RegisterFrceoffType) GetBusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldBusfabricMask) != 0
}

func (r *RegisterFrceoffType) SetBusfabric(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldBusfabricMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldBusfabricMask)
	}
}

const (
	RegisterFrceoffFieldRomShift = 5
	RegisterFrceoffFieldRomMask  = 0x20
)

func (r *RegisterFrceoffType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldRomMask) != 0
}

func (r *RegisterFrceoffType) SetRom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldRomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldRomMask)
	}
}

const (
	RegisterFrceoffFieldSram0Shift = 6
	RegisterFrceoffFieldSram0Mask  = 0x40
)

func (r *RegisterFrceoffType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram0Mask) != 0
}

func (r *RegisterFrceoffType) SetSram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram0Mask)
	}
}

const (
	RegisterFrceoffFieldSram1Shift = 7
	RegisterFrceoffFieldSram1Mask  = 0x80
)

func (r *RegisterFrceoffType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram1Mask) != 0
}

func (r *RegisterFrceoffType) SetSram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram1Mask)
	}
}

const (
	RegisterFrceoffFieldSram2Shift = 8
	RegisterFrceoffFieldSram2Mask  = 0x100
)

func (r *RegisterFrceoffType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram2Mask) != 0
}

func (r *RegisterFrceoffType) SetSram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram2Mask)
	}
}

const (
	RegisterFrceoffFieldSram3Shift = 9
	RegisterFrceoffFieldSram3Mask  = 0x200
)

func (r *RegisterFrceoffType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram3Mask) != 0
}

func (r *RegisterFrceoffType) SetSram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram3Mask)
	}
}

const (
	RegisterFrceoffFieldSram4Shift = 10
	RegisterFrceoffFieldSram4Mask  = 0x400
)

func (r *RegisterFrceoffType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram4Mask) != 0
}

func (r *RegisterFrceoffType) SetSram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram4Mask)
	}
}

const (
	RegisterFrceoffFieldSram5Shift = 11
	RegisterFrceoffFieldSram5Mask  = 0x800
)

func (r *RegisterFrceoffType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram5Mask) != 0
}

func (r *RegisterFrceoffType) SetSram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram5Mask)
	}
}

const (
	RegisterFrceoffFieldXipShift = 12
	RegisterFrceoffFieldXipMask  = 0x1000
)

func (r *RegisterFrceoffType) GetXip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldXipMask) != 0
}

func (r *RegisterFrceoffType) SetXip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldXipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldXipMask)
	}
}

const (
	RegisterFrceoffFieldVregandchipresetShift = 13
	RegisterFrceoffFieldVregandchipresetMask  = 0x2000
)

func (r *RegisterFrceoffType) GetVregandchipreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldVregandchipresetMask) != 0
}

func (r *RegisterFrceoffType) SetVregandchipreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldVregandchipresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldVregandchipresetMask)
	}
}

const (
	RegisterFrceoffFieldSioShift = 14
	RegisterFrceoffFieldSioMask  = 0x4000
)

func (r *RegisterFrceoffType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSioMask) != 0
}

func (r *RegisterFrceoffType) SetSio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSioMask)
	}
}

const (
	RegisterFrceoffFieldProc0Shift = 15
	RegisterFrceoffFieldProc0Mask  = 0x8000
)

func (r *RegisterFrceoffType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldProc0Mask) != 0
}

func (r *RegisterFrceoffType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldProc0Mask)
	}
}

const (
	RegisterFrceoffFieldProc1Shift = 16
	RegisterFrceoffFieldProc1Mask  = 0x10000
)

func (r *RegisterFrceoffType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldProc1Mask) != 0
}

func (r *RegisterFrceoffType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldProc1Mask)
	}
}

// RegisterWdselType Set to 1 if this peripheral should be reset when the watchdog fires.
type RegisterWdselType uint32

func (r *RegisterWdselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdselFieldRoscShift = 0
	RegisterWdselFieldRoscMask  = 0x1
)

func (r *RegisterWdselType) GetRosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldRoscMask) != 0
}

func (r *RegisterWdselType) SetRosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldRoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldRoscMask)
	}
}

const (
	RegisterWdselFieldXoscShift = 1
	RegisterWdselFieldXoscMask  = 0x2
)

func (r *RegisterWdselType) GetXosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldXoscMask) != 0
}

func (r *RegisterWdselType) SetXosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldXoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldXoscMask)
	}
}

const (
	RegisterWdselFieldClocksShift = 2
	RegisterWdselFieldClocksMask  = 0x4
)

func (r *RegisterWdselType) GetClocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldClocksMask) != 0
}

func (r *RegisterWdselType) SetClocks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldClocksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldClocksMask)
	}
}

const (
	RegisterWdselFieldResetsShift = 3
	RegisterWdselFieldResetsMask  = 0x8
)

func (r *RegisterWdselType) GetResets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldResetsMask) != 0
}

func (r *RegisterWdselType) SetResets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldResetsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldResetsMask)
	}
}

const (
	RegisterWdselFieldBusfabricShift = 4
	RegisterWdselFieldBusfabricMask  = 0x10
)

func (r *RegisterWdselType) GetBusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldBusfabricMask) != 0
}

func (r *RegisterWdselType) SetBusfabric(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldBusfabricMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldBusfabricMask)
	}
}

const (
	RegisterWdselFieldRomShift = 5
	RegisterWdselFieldRomMask  = 0x20
)

func (r *RegisterWdselType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldRomMask) != 0
}

func (r *RegisterWdselType) SetRom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldRomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldRomMask)
	}
}

const (
	RegisterWdselFieldSram0Shift = 6
	RegisterWdselFieldSram0Mask  = 0x40
)

func (r *RegisterWdselType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram0Mask) != 0
}

func (r *RegisterWdselType) SetSram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram0Mask)
	}
}

const (
	RegisterWdselFieldSram1Shift = 7
	RegisterWdselFieldSram1Mask  = 0x80
)

func (r *RegisterWdselType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram1Mask) != 0
}

func (r *RegisterWdselType) SetSram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram1Mask)
	}
}

const (
	RegisterWdselFieldSram2Shift = 8
	RegisterWdselFieldSram2Mask  = 0x100
)

func (r *RegisterWdselType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram2Mask) != 0
}

func (r *RegisterWdselType) SetSram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram2Mask)
	}
}

const (
	RegisterWdselFieldSram3Shift = 9
	RegisterWdselFieldSram3Mask  = 0x200
)

func (r *RegisterWdselType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram3Mask) != 0
}

func (r *RegisterWdselType) SetSram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram3Mask)
	}
}

const (
	RegisterWdselFieldSram4Shift = 10
	RegisterWdselFieldSram4Mask  = 0x400
)

func (r *RegisterWdselType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram4Mask) != 0
}

func (r *RegisterWdselType) SetSram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram4Mask)
	}
}

const (
	RegisterWdselFieldSram5Shift = 11
	RegisterWdselFieldSram5Mask  = 0x800
)

func (r *RegisterWdselType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram5Mask) != 0
}

func (r *RegisterWdselType) SetSram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram5Mask)
	}
}

const (
	RegisterWdselFieldXipShift = 12
	RegisterWdselFieldXipMask  = 0x1000
)

func (r *RegisterWdselType) GetXip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldXipMask) != 0
}

func (r *RegisterWdselType) SetXip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldXipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldXipMask)
	}
}

const (
	RegisterWdselFieldVregandchipresetShift = 13
	RegisterWdselFieldVregandchipresetMask  = 0x2000
)

func (r *RegisterWdselType) GetVregandchipreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldVregandchipresetMask) != 0
}

func (r *RegisterWdselType) SetVregandchipreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldVregandchipresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldVregandchipresetMask)
	}
}

const (
	RegisterWdselFieldSioShift = 14
	RegisterWdselFieldSioMask  = 0x4000
)

func (r *RegisterWdselType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSioMask) != 0
}

func (r *RegisterWdselType) SetSio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSioMask)
	}
}

const (
	RegisterWdselFieldProc0Shift = 15
	RegisterWdselFieldProc0Mask  = 0x8000
)

func (r *RegisterWdselType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldProc0Mask) != 0
}

func (r *RegisterWdselType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldProc0Mask)
	}
}

const (
	RegisterWdselFieldProc1Shift = 16
	RegisterWdselFieldProc1Mask  = 0x10000
)

func (r *RegisterWdselType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldProc1Mask) != 0
}

func (r *RegisterWdselType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldProc1Mask)
	}
}

// RegisterDoneType Indicates the peripheral's registers are ready to access.
type RegisterDoneType uint32

func (r *RegisterDoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoneFieldRoscShift = 0
	RegisterDoneFieldRoscMask  = 0x1
)

func (r *RegisterDoneType) GetRosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldRoscMask) != 0
}

const (
	RegisterDoneFieldXoscShift = 1
	RegisterDoneFieldXoscMask  = 0x2
)

func (r *RegisterDoneType) GetXosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldXoscMask) != 0
}

const (
	RegisterDoneFieldClocksShift = 2
	RegisterDoneFieldClocksMask  = 0x4
)

func (r *RegisterDoneType) GetClocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldClocksMask) != 0
}

const (
	RegisterDoneFieldResetsShift = 3
	RegisterDoneFieldResetsMask  = 0x8
)

func (r *RegisterDoneType) GetResets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldResetsMask) != 0
}

const (
	RegisterDoneFieldBusfabricShift = 4
	RegisterDoneFieldBusfabricMask  = 0x10
)

func (r *RegisterDoneType) GetBusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldBusfabricMask) != 0
}

const (
	RegisterDoneFieldRomShift = 5
	RegisterDoneFieldRomMask  = 0x20
)

func (r *RegisterDoneType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldRomMask) != 0
}

const (
	RegisterDoneFieldSram0Shift = 6
	RegisterDoneFieldSram0Mask  = 0x40
)

func (r *RegisterDoneType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram0Mask) != 0
}

const (
	RegisterDoneFieldSram1Shift = 7
	RegisterDoneFieldSram1Mask  = 0x80
)

func (r *RegisterDoneType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram1Mask) != 0
}

const (
	RegisterDoneFieldSram2Shift = 8
	RegisterDoneFieldSram2Mask  = 0x100
)

func (r *RegisterDoneType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram2Mask) != 0
}

const (
	RegisterDoneFieldSram3Shift = 9
	RegisterDoneFieldSram3Mask  = 0x200
)

func (r *RegisterDoneType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram3Mask) != 0
}

const (
	RegisterDoneFieldSram4Shift = 10
	RegisterDoneFieldSram4Mask  = 0x400
)

func (r *RegisterDoneType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram4Mask) != 0
}

const (
	RegisterDoneFieldSram5Shift = 11
	RegisterDoneFieldSram5Mask  = 0x800
)

func (r *RegisterDoneType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram5Mask) != 0
}

const (
	RegisterDoneFieldXipShift = 12
	RegisterDoneFieldXipMask  = 0x1000
)

func (r *RegisterDoneType) GetXip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldXipMask) != 0
}

const (
	RegisterDoneFieldVregandchipresetShift = 13
	RegisterDoneFieldVregandchipresetMask  = 0x2000
)

func (r *RegisterDoneType) GetVregandchipreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldVregandchipresetMask) != 0
}

const (
	RegisterDoneFieldSioShift = 14
	RegisterDoneFieldSioMask  = 0x4000
)

func (r *RegisterDoneType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSioMask) != 0
}

const (
	RegisterDoneFieldProc0Shift = 15
	RegisterDoneFieldProc0Mask  = 0x8000
)

func (r *RegisterDoneType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldProc0Mask) != 0
}

const (
	RegisterDoneFieldProc1Shift = 16
	RegisterDoneFieldProc1Mask  = 0x10000
)

func (r *RegisterDoneType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldProc1Mask) != 0
}
