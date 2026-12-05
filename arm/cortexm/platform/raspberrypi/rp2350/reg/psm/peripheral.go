//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package psm

import (
	"unsafe"
	"volatile"
)

var (
	Psm = (*_psm)(unsafe.Pointer(uintptr(0x40018000)))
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
	RegisterFrceonFieldProccoldShift = 0
	RegisterFrceonFieldProccoldMask  = 0x1
)

func (r *RegisterFrceonType) GetProccold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldProccoldMask) != 0
}

func (r *RegisterFrceonType) SetProccold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldProccoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldProccoldMask)
	}
}

const (
	RegisterFrceonFieldOtpShift = 1
	RegisterFrceonFieldOtpMask  = 0x2
)

func (r *RegisterFrceonType) GetOtp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldOtpMask) != 0
}

func (r *RegisterFrceonType) SetOtp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldOtpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldOtpMask)
	}
}

const (
	RegisterFrceonFieldRoscShift = 2
	RegisterFrceonFieldRoscMask  = 0x4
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
	RegisterFrceonFieldXoscShift = 3
	RegisterFrceonFieldXoscMask  = 0x8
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
	RegisterFrceonFieldResetsShift = 4
	RegisterFrceonFieldResetsMask  = 0x10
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
	RegisterFrceonFieldClocksShift = 5
	RegisterFrceonFieldClocksMask  = 0x20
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
	RegisterFrceonFieldPsmreadyShift = 6
	RegisterFrceonFieldPsmreadyMask  = 0x40
)

func (r *RegisterFrceonType) GetPsmready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldPsmreadyMask) != 0
}

func (r *RegisterFrceonType) SetPsmready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldPsmreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldPsmreadyMask)
	}
}

const (
	RegisterFrceonFieldBusfabricShift = 7
	RegisterFrceonFieldBusfabricMask  = 0x80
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
	RegisterFrceonFieldRomShift = 8
	RegisterFrceonFieldRomMask  = 0x100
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
	RegisterFrceonFieldBootramShift = 9
	RegisterFrceonFieldBootramMask  = 0x200
)

func (r *RegisterFrceonType) GetBootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldBootramMask) != 0
}

func (r *RegisterFrceonType) SetBootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldBootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldBootramMask)
	}
}

const (
	RegisterFrceonFieldSram0Shift = 10
	RegisterFrceonFieldSram0Mask  = 0x400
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
	RegisterFrceonFieldSram1Shift = 11
	RegisterFrceonFieldSram1Mask  = 0x800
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
	RegisterFrceonFieldSram2Shift = 12
	RegisterFrceonFieldSram2Mask  = 0x1000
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
	RegisterFrceonFieldSram3Shift = 13
	RegisterFrceonFieldSram3Mask  = 0x2000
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
	RegisterFrceonFieldSram4Shift = 14
	RegisterFrceonFieldSram4Mask  = 0x4000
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
	RegisterFrceonFieldSram5Shift = 15
	RegisterFrceonFieldSram5Mask  = 0x8000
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
	RegisterFrceonFieldSram6Shift = 16
	RegisterFrceonFieldSram6Mask  = 0x10000
)

func (r *RegisterFrceonType) GetSram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram6Mask) != 0
}

func (r *RegisterFrceonType) SetSram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram6Mask)
	}
}

const (
	RegisterFrceonFieldSram7Shift = 17
	RegisterFrceonFieldSram7Mask  = 0x20000
)

func (r *RegisterFrceonType) GetSram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram7Mask) != 0
}

func (r *RegisterFrceonType) SetSram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram7Mask)
	}
}

const (
	RegisterFrceonFieldSram8Shift = 18
	RegisterFrceonFieldSram8Mask  = 0x40000
)

func (r *RegisterFrceonType) GetSram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram8Mask) != 0
}

func (r *RegisterFrceonType) SetSram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram8Mask)
	}
}

const (
	RegisterFrceonFieldSram9Shift = 19
	RegisterFrceonFieldSram9Mask  = 0x80000
)

func (r *RegisterFrceonType) GetSram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldSram9Mask) != 0
}

func (r *RegisterFrceonType) SetSram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldSram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldSram9Mask)
	}
}

const (
	RegisterFrceonFieldXipShift = 20
	RegisterFrceonFieldXipMask  = 0x100000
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
	RegisterFrceonFieldSioShift = 21
	RegisterFrceonFieldSioMask  = 0x200000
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
	RegisterFrceonFieldAccessctrlShift = 22
	RegisterFrceonFieldAccessctrlMask  = 0x400000
)

func (r *RegisterFrceonType) GetAccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceonFieldAccessctrlMask) != 0
}

func (r *RegisterFrceonType) SetAccessctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceonFieldAccessctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceonFieldAccessctrlMask)
	}
}

const (
	RegisterFrceonFieldProc0Shift = 23
	RegisterFrceonFieldProc0Mask  = 0x800000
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
	RegisterFrceonFieldProc1Shift = 24
	RegisterFrceonFieldProc1Mask  = 0x1000000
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
	RegisterFrceoffFieldProccoldShift = 0
	RegisterFrceoffFieldProccoldMask  = 0x1
)

func (r *RegisterFrceoffType) GetProccold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldProccoldMask) != 0
}

func (r *RegisterFrceoffType) SetProccold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldProccoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldProccoldMask)
	}
}

const (
	RegisterFrceoffFieldOtpShift = 1
	RegisterFrceoffFieldOtpMask  = 0x2
)

func (r *RegisterFrceoffType) GetOtp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldOtpMask) != 0
}

func (r *RegisterFrceoffType) SetOtp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldOtpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldOtpMask)
	}
}

const (
	RegisterFrceoffFieldRoscShift = 2
	RegisterFrceoffFieldRoscMask  = 0x4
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
	RegisterFrceoffFieldXoscShift = 3
	RegisterFrceoffFieldXoscMask  = 0x8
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
	RegisterFrceoffFieldResetsShift = 4
	RegisterFrceoffFieldResetsMask  = 0x10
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
	RegisterFrceoffFieldClocksShift = 5
	RegisterFrceoffFieldClocksMask  = 0x20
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
	RegisterFrceoffFieldPsmreadyShift = 6
	RegisterFrceoffFieldPsmreadyMask  = 0x40
)

func (r *RegisterFrceoffType) GetPsmready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldPsmreadyMask) != 0
}

func (r *RegisterFrceoffType) SetPsmready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldPsmreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldPsmreadyMask)
	}
}

const (
	RegisterFrceoffFieldBusfabricShift = 7
	RegisterFrceoffFieldBusfabricMask  = 0x80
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
	RegisterFrceoffFieldRomShift = 8
	RegisterFrceoffFieldRomMask  = 0x100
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
	RegisterFrceoffFieldBootramShift = 9
	RegisterFrceoffFieldBootramMask  = 0x200
)

func (r *RegisterFrceoffType) GetBootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldBootramMask) != 0
}

func (r *RegisterFrceoffType) SetBootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldBootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldBootramMask)
	}
}

const (
	RegisterFrceoffFieldSram0Shift = 10
	RegisterFrceoffFieldSram0Mask  = 0x400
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
	RegisterFrceoffFieldSram1Shift = 11
	RegisterFrceoffFieldSram1Mask  = 0x800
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
	RegisterFrceoffFieldSram2Shift = 12
	RegisterFrceoffFieldSram2Mask  = 0x1000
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
	RegisterFrceoffFieldSram3Shift = 13
	RegisterFrceoffFieldSram3Mask  = 0x2000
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
	RegisterFrceoffFieldSram4Shift = 14
	RegisterFrceoffFieldSram4Mask  = 0x4000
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
	RegisterFrceoffFieldSram5Shift = 15
	RegisterFrceoffFieldSram5Mask  = 0x8000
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
	RegisterFrceoffFieldSram6Shift = 16
	RegisterFrceoffFieldSram6Mask  = 0x10000
)

func (r *RegisterFrceoffType) GetSram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram6Mask) != 0
}

func (r *RegisterFrceoffType) SetSram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram6Mask)
	}
}

const (
	RegisterFrceoffFieldSram7Shift = 17
	RegisterFrceoffFieldSram7Mask  = 0x20000
)

func (r *RegisterFrceoffType) GetSram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram7Mask) != 0
}

func (r *RegisterFrceoffType) SetSram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram7Mask)
	}
}

const (
	RegisterFrceoffFieldSram8Shift = 18
	RegisterFrceoffFieldSram8Mask  = 0x40000
)

func (r *RegisterFrceoffType) GetSram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram8Mask) != 0
}

func (r *RegisterFrceoffType) SetSram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram8Mask)
	}
}

const (
	RegisterFrceoffFieldSram9Shift = 19
	RegisterFrceoffFieldSram9Mask  = 0x80000
)

func (r *RegisterFrceoffType) GetSram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldSram9Mask) != 0
}

func (r *RegisterFrceoffType) SetSram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldSram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldSram9Mask)
	}
}

const (
	RegisterFrceoffFieldXipShift = 20
	RegisterFrceoffFieldXipMask  = 0x100000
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
	RegisterFrceoffFieldSioShift = 21
	RegisterFrceoffFieldSioMask  = 0x200000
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
	RegisterFrceoffFieldAccessctrlShift = 22
	RegisterFrceoffFieldAccessctrlMask  = 0x400000
)

func (r *RegisterFrceoffType) GetAccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrceoffFieldAccessctrlMask) != 0
}

func (r *RegisterFrceoffType) SetAccessctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrceoffFieldAccessctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrceoffFieldAccessctrlMask)
	}
}

const (
	RegisterFrceoffFieldProc0Shift = 23
	RegisterFrceoffFieldProc0Mask  = 0x800000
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
	RegisterFrceoffFieldProc1Shift = 24
	RegisterFrceoffFieldProc1Mask  = 0x1000000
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

// RegisterWdselType Set to 1 if the watchdog should reset this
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
	RegisterWdselFieldProccoldShift = 0
	RegisterWdselFieldProccoldMask  = 0x1
)

func (r *RegisterWdselType) GetProccold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldProccoldMask) != 0
}

func (r *RegisterWdselType) SetProccold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldProccoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldProccoldMask)
	}
}

const (
	RegisterWdselFieldOtpShift = 1
	RegisterWdselFieldOtpMask  = 0x2
)

func (r *RegisterWdselType) GetOtp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldOtpMask) != 0
}

func (r *RegisterWdselType) SetOtp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldOtpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldOtpMask)
	}
}

const (
	RegisterWdselFieldRoscShift = 2
	RegisterWdselFieldRoscMask  = 0x4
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
	RegisterWdselFieldXoscShift = 3
	RegisterWdselFieldXoscMask  = 0x8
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
	RegisterWdselFieldResetsShift = 4
	RegisterWdselFieldResetsMask  = 0x10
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
	RegisterWdselFieldClocksShift = 5
	RegisterWdselFieldClocksMask  = 0x20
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
	RegisterWdselFieldPsmreadyShift = 6
	RegisterWdselFieldPsmreadyMask  = 0x40
)

func (r *RegisterWdselType) GetPsmready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPsmreadyMask) != 0
}

func (r *RegisterWdselType) SetPsmready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPsmreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPsmreadyMask)
	}
}

const (
	RegisterWdselFieldBusfabricShift = 7
	RegisterWdselFieldBusfabricMask  = 0x80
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
	RegisterWdselFieldRomShift = 8
	RegisterWdselFieldRomMask  = 0x100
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
	RegisterWdselFieldBootramShift = 9
	RegisterWdselFieldBootramMask  = 0x200
)

func (r *RegisterWdselType) GetBootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldBootramMask) != 0
}

func (r *RegisterWdselType) SetBootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldBootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldBootramMask)
	}
}

const (
	RegisterWdselFieldSram0Shift = 10
	RegisterWdselFieldSram0Mask  = 0x400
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
	RegisterWdselFieldSram1Shift = 11
	RegisterWdselFieldSram1Mask  = 0x800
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
	RegisterWdselFieldSram2Shift = 12
	RegisterWdselFieldSram2Mask  = 0x1000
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
	RegisterWdselFieldSram3Shift = 13
	RegisterWdselFieldSram3Mask  = 0x2000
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
	RegisterWdselFieldSram4Shift = 14
	RegisterWdselFieldSram4Mask  = 0x4000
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
	RegisterWdselFieldSram5Shift = 15
	RegisterWdselFieldSram5Mask  = 0x8000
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
	RegisterWdselFieldSram6Shift = 16
	RegisterWdselFieldSram6Mask  = 0x10000
)

func (r *RegisterWdselType) GetSram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram6Mask) != 0
}

func (r *RegisterWdselType) SetSram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram6Mask)
	}
}

const (
	RegisterWdselFieldSram7Shift = 17
	RegisterWdselFieldSram7Mask  = 0x20000
)

func (r *RegisterWdselType) GetSram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram7Mask) != 0
}

func (r *RegisterWdselType) SetSram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram7Mask)
	}
}

const (
	RegisterWdselFieldSram8Shift = 18
	RegisterWdselFieldSram8Mask  = 0x40000
)

func (r *RegisterWdselType) GetSram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram8Mask) != 0
}

func (r *RegisterWdselType) SetSram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram8Mask)
	}
}

const (
	RegisterWdselFieldSram9Shift = 19
	RegisterWdselFieldSram9Mask  = 0x80000
)

func (r *RegisterWdselType) GetSram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSram9Mask) != 0
}

func (r *RegisterWdselType) SetSram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSram9Mask)
	}
}

const (
	RegisterWdselFieldXipShift = 20
	RegisterWdselFieldXipMask  = 0x100000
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
	RegisterWdselFieldSioShift = 21
	RegisterWdselFieldSioMask  = 0x200000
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
	RegisterWdselFieldAccessctrlShift = 22
	RegisterWdselFieldAccessctrlMask  = 0x400000
)

func (r *RegisterWdselType) GetAccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldAccessctrlMask) != 0
}

func (r *RegisterWdselType) SetAccessctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldAccessctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldAccessctrlMask)
	}
}

const (
	RegisterWdselFieldProc0Shift = 23
	RegisterWdselFieldProc0Mask  = 0x800000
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
	RegisterWdselFieldProc1Shift = 24
	RegisterWdselFieldProc1Mask  = 0x1000000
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

// RegisterDoneType Is the subsystem ready?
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
	RegisterDoneFieldProccoldShift = 0
	RegisterDoneFieldProccoldMask  = 0x1
)

func (r *RegisterDoneType) GetProccold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldProccoldMask) != 0
}

const (
	RegisterDoneFieldOtpShift = 1
	RegisterDoneFieldOtpMask  = 0x2
)

func (r *RegisterDoneType) GetOtp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldOtpMask) != 0
}

const (
	RegisterDoneFieldRoscShift = 2
	RegisterDoneFieldRoscMask  = 0x4
)

func (r *RegisterDoneType) GetRosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldRoscMask) != 0
}

const (
	RegisterDoneFieldXoscShift = 3
	RegisterDoneFieldXoscMask  = 0x8
)

func (r *RegisterDoneType) GetXosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldXoscMask) != 0
}

const (
	RegisterDoneFieldResetsShift = 4
	RegisterDoneFieldResetsMask  = 0x10
)

func (r *RegisterDoneType) GetResets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldResetsMask) != 0
}

const (
	RegisterDoneFieldClocksShift = 5
	RegisterDoneFieldClocksMask  = 0x20
)

func (r *RegisterDoneType) GetClocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldClocksMask) != 0
}

const (
	RegisterDoneFieldPsmreadyShift = 6
	RegisterDoneFieldPsmreadyMask  = 0x40
)

func (r *RegisterDoneType) GetPsmready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldPsmreadyMask) != 0
}

const (
	RegisterDoneFieldBusfabricShift = 7
	RegisterDoneFieldBusfabricMask  = 0x80
)

func (r *RegisterDoneType) GetBusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldBusfabricMask) != 0
}

const (
	RegisterDoneFieldRomShift = 8
	RegisterDoneFieldRomMask  = 0x100
)

func (r *RegisterDoneType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldRomMask) != 0
}

const (
	RegisterDoneFieldBootramShift = 9
	RegisterDoneFieldBootramMask  = 0x200
)

func (r *RegisterDoneType) GetBootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldBootramMask) != 0
}

const (
	RegisterDoneFieldSram0Shift = 10
	RegisterDoneFieldSram0Mask  = 0x400
)

func (r *RegisterDoneType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram0Mask) != 0
}

const (
	RegisterDoneFieldSram1Shift = 11
	RegisterDoneFieldSram1Mask  = 0x800
)

func (r *RegisterDoneType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram1Mask) != 0
}

const (
	RegisterDoneFieldSram2Shift = 12
	RegisterDoneFieldSram2Mask  = 0x1000
)

func (r *RegisterDoneType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram2Mask) != 0
}

const (
	RegisterDoneFieldSram3Shift = 13
	RegisterDoneFieldSram3Mask  = 0x2000
)

func (r *RegisterDoneType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram3Mask) != 0
}

const (
	RegisterDoneFieldSram4Shift = 14
	RegisterDoneFieldSram4Mask  = 0x4000
)

func (r *RegisterDoneType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram4Mask) != 0
}

const (
	RegisterDoneFieldSram5Shift = 15
	RegisterDoneFieldSram5Mask  = 0x8000
)

func (r *RegisterDoneType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram5Mask) != 0
}

const (
	RegisterDoneFieldSram6Shift = 16
	RegisterDoneFieldSram6Mask  = 0x10000
)

func (r *RegisterDoneType) GetSram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram6Mask) != 0
}

const (
	RegisterDoneFieldSram7Shift = 17
	RegisterDoneFieldSram7Mask  = 0x20000
)

func (r *RegisterDoneType) GetSram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram7Mask) != 0
}

const (
	RegisterDoneFieldSram8Shift = 18
	RegisterDoneFieldSram8Mask  = 0x40000
)

func (r *RegisterDoneType) GetSram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram8Mask) != 0
}

const (
	RegisterDoneFieldSram9Shift = 19
	RegisterDoneFieldSram9Mask  = 0x80000
)

func (r *RegisterDoneType) GetSram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSram9Mask) != 0
}

const (
	RegisterDoneFieldXipShift = 20
	RegisterDoneFieldXipMask  = 0x100000
)

func (r *RegisterDoneType) GetXip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldXipMask) != 0
}

const (
	RegisterDoneFieldSioShift = 21
	RegisterDoneFieldSioMask  = 0x200000
)

func (r *RegisterDoneType) GetSio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldSioMask) != 0
}

const (
	RegisterDoneFieldAccessctrlShift = 22
	RegisterDoneFieldAccessctrlMask  = 0x400000
)

func (r *RegisterDoneType) GetAccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldAccessctrlMask) != 0
}

const (
	RegisterDoneFieldProc0Shift = 23
	RegisterDoneFieldProc0Mask  = 0x800000
)

func (r *RegisterDoneType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldProc0Mask) != 0
}

const (
	RegisterDoneFieldProc1Shift = 24
	RegisterDoneFieldProc1Mask  = 0x1000000
)

func (r *RegisterDoneType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoneFieldProc1Mask) != 0
}
