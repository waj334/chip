//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package resets

import (
	"unsafe"
	"volatile"
)

var (
	Resets = (*_resets)(unsafe.Pointer(uintptr(0x40020000)))
)

type _resets struct {
	Reset     RegisterResetType
	Wdsel     RegisterWdselType
	Resetdone RegisterResetdoneType
}

type RegisterResetType uint32

func (r *RegisterResetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResetFieldAdcShift = 0
	RegisterResetFieldAdcMask  = 0x1
)

func (r *RegisterResetType) GetAdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldAdcMask) != 0
}

func (r *RegisterResetType) SetAdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldAdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldAdcMask)
	}
}

const (
	RegisterResetFieldBusctrlShift = 1
	RegisterResetFieldBusctrlMask  = 0x2
)

func (r *RegisterResetType) GetBusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldBusctrlMask) != 0
}

func (r *RegisterResetType) SetBusctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldBusctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldBusctrlMask)
	}
}

const (
	RegisterResetFieldDmaShift = 2
	RegisterResetFieldDmaMask  = 0x4
)

func (r *RegisterResetType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldDmaMask) != 0
}

func (r *RegisterResetType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldDmaMask)
	}
}

const (
	RegisterResetFieldHstxShift = 3
	RegisterResetFieldHstxMask  = 0x8
)

func (r *RegisterResetType) GetHstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldHstxMask) != 0
}

func (r *RegisterResetType) SetHstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldHstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldHstxMask)
	}
}

const (
	RegisterResetFieldI2c0Shift = 4
	RegisterResetFieldI2c0Mask  = 0x10
)

func (r *RegisterResetType) GetI2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldI2c0Mask) != 0
}

func (r *RegisterResetType) SetI2c0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldI2c0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldI2c0Mask)
	}
}

const (
	RegisterResetFieldI2c1Shift = 5
	RegisterResetFieldI2c1Mask  = 0x20
)

func (r *RegisterResetType) GetI2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldI2c1Mask) != 0
}

func (r *RegisterResetType) SetI2c1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldI2c1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldI2c1Mask)
	}
}

const (
	RegisterResetFieldIobank0Shift = 6
	RegisterResetFieldIobank0Mask  = 0x40
)

func (r *RegisterResetType) GetIobank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldIobank0Mask) != 0
}

func (r *RegisterResetType) SetIobank0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldIobank0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldIobank0Mask)
	}
}

const (
	RegisterResetFieldIoqspiShift = 7
	RegisterResetFieldIoqspiMask  = 0x80
)

func (r *RegisterResetType) GetIoqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldIoqspiMask) != 0
}

func (r *RegisterResetType) SetIoqspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldIoqspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldIoqspiMask)
	}
}

const (
	RegisterResetFieldJtagShift = 8
	RegisterResetFieldJtagMask  = 0x100
)

func (r *RegisterResetType) GetJtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldJtagMask) != 0
}

func (r *RegisterResetType) SetJtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldJtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldJtagMask)
	}
}

const (
	RegisterResetFieldPadsbank0Shift = 9
	RegisterResetFieldPadsbank0Mask  = 0x200
)

func (r *RegisterResetType) GetPadsbank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPadsbank0Mask) != 0
}

func (r *RegisterResetType) SetPadsbank0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPadsbank0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPadsbank0Mask)
	}
}

const (
	RegisterResetFieldPadsqspiShift = 10
	RegisterResetFieldPadsqspiMask  = 0x400
)

func (r *RegisterResetType) GetPadsqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPadsqspiMask) != 0
}

func (r *RegisterResetType) SetPadsqspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPadsqspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPadsqspiMask)
	}
}

const (
	RegisterResetFieldPio0Shift = 11
	RegisterResetFieldPio0Mask  = 0x800
)

func (r *RegisterResetType) GetPio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPio0Mask) != 0
}

func (r *RegisterResetType) SetPio0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPio0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPio0Mask)
	}
}

const (
	RegisterResetFieldPio1Shift = 12
	RegisterResetFieldPio1Mask  = 0x1000
)

func (r *RegisterResetType) GetPio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPio1Mask) != 0
}

func (r *RegisterResetType) SetPio1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPio1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPio1Mask)
	}
}

const (
	RegisterResetFieldPio2Shift = 13
	RegisterResetFieldPio2Mask  = 0x2000
)

func (r *RegisterResetType) GetPio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPio2Mask) != 0
}

func (r *RegisterResetType) SetPio2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPio2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPio2Mask)
	}
}

const (
	RegisterResetFieldPllsysShift = 14
	RegisterResetFieldPllsysMask  = 0x4000
)

func (r *RegisterResetType) GetPllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPllsysMask) != 0
}

func (r *RegisterResetType) SetPllsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPllsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPllsysMask)
	}
}

const (
	RegisterResetFieldPllusbShift = 15
	RegisterResetFieldPllusbMask  = 0x8000
)

func (r *RegisterResetType) GetPllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPllusbMask) != 0
}

func (r *RegisterResetType) SetPllusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPllusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPllusbMask)
	}
}

const (
	RegisterResetFieldPwmShift = 16
	RegisterResetFieldPwmMask  = 0x10000
)

func (r *RegisterResetType) GetPwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldPwmMask) != 0
}

func (r *RegisterResetType) SetPwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldPwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldPwmMask)
	}
}

const (
	RegisterResetFieldSha256Shift = 17
	RegisterResetFieldSha256Mask  = 0x20000
)

func (r *RegisterResetType) GetSha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldSha256Mask) != 0
}

func (r *RegisterResetType) SetSha256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldSha256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldSha256Mask)
	}
}

const (
	RegisterResetFieldSpi0Shift = 18
	RegisterResetFieldSpi0Mask  = 0x40000
)

func (r *RegisterResetType) GetSpi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldSpi0Mask) != 0
}

func (r *RegisterResetType) SetSpi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldSpi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldSpi0Mask)
	}
}

const (
	RegisterResetFieldSpi1Shift = 19
	RegisterResetFieldSpi1Mask  = 0x80000
)

func (r *RegisterResetType) GetSpi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldSpi1Mask) != 0
}

func (r *RegisterResetType) SetSpi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldSpi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldSpi1Mask)
	}
}

const (
	RegisterResetFieldSyscfgShift = 20
	RegisterResetFieldSyscfgMask  = 0x100000
)

func (r *RegisterResetType) GetSyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldSyscfgMask) != 0
}

func (r *RegisterResetType) SetSyscfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldSyscfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldSyscfgMask)
	}
}

const (
	RegisterResetFieldSysinfoShift = 21
	RegisterResetFieldSysinfoMask  = 0x200000
)

func (r *RegisterResetType) GetSysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldSysinfoMask) != 0
}

func (r *RegisterResetType) SetSysinfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldSysinfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldSysinfoMask)
	}
}

const (
	RegisterResetFieldTbmanShift = 22
	RegisterResetFieldTbmanMask  = 0x400000
)

func (r *RegisterResetType) GetTbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldTbmanMask) != 0
}

func (r *RegisterResetType) SetTbman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldTbmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldTbmanMask)
	}
}

const (
	RegisterResetFieldTimer0Shift = 23
	RegisterResetFieldTimer0Mask  = 0x800000
)

func (r *RegisterResetType) GetTimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldTimer0Mask) != 0
}

func (r *RegisterResetType) SetTimer0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldTimer0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldTimer0Mask)
	}
}

const (
	RegisterResetFieldTimer1Shift = 24
	RegisterResetFieldTimer1Mask  = 0x1000000
)

func (r *RegisterResetType) GetTimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldTimer1Mask) != 0
}

func (r *RegisterResetType) SetTimer1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldTimer1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldTimer1Mask)
	}
}

const (
	RegisterResetFieldTrngShift = 25
	RegisterResetFieldTrngMask  = 0x2000000
)

func (r *RegisterResetType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldTrngMask) != 0
}

func (r *RegisterResetType) SetTrng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldTrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldTrngMask)
	}
}

const (
	RegisterResetFieldUart0Shift = 26
	RegisterResetFieldUart0Mask  = 0x4000000
)

func (r *RegisterResetType) GetUart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldUart0Mask) != 0
}

func (r *RegisterResetType) SetUart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldUart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldUart0Mask)
	}
}

const (
	RegisterResetFieldUart1Shift = 27
	RegisterResetFieldUart1Mask  = 0x8000000
)

func (r *RegisterResetType) GetUart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldUart1Mask) != 0
}

func (r *RegisterResetType) SetUart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldUart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldUart1Mask)
	}
}

const (
	RegisterResetFieldUsbctrlShift = 28
	RegisterResetFieldUsbctrlMask  = 0x10000000
)

func (r *RegisterResetType) GetUsbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldUsbctrlMask) != 0
}

func (r *RegisterResetType) SetUsbctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldUsbctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldUsbctrlMask)
	}
}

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
	RegisterWdselFieldAdcShift = 0
	RegisterWdselFieldAdcMask  = 0x1
)

func (r *RegisterWdselType) GetAdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldAdcMask) != 0
}

func (r *RegisterWdselType) SetAdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldAdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldAdcMask)
	}
}

const (
	RegisterWdselFieldBusctrlShift = 1
	RegisterWdselFieldBusctrlMask  = 0x2
)

func (r *RegisterWdselType) GetBusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldBusctrlMask) != 0
}

func (r *RegisterWdselType) SetBusctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldBusctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldBusctrlMask)
	}
}

const (
	RegisterWdselFieldDmaShift = 2
	RegisterWdselFieldDmaMask  = 0x4
)

func (r *RegisterWdselType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldDmaMask) != 0
}

func (r *RegisterWdselType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldDmaMask)
	}
}

const (
	RegisterWdselFieldHstxShift = 3
	RegisterWdselFieldHstxMask  = 0x8
)

func (r *RegisterWdselType) GetHstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldHstxMask) != 0
}

func (r *RegisterWdselType) SetHstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldHstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldHstxMask)
	}
}

const (
	RegisterWdselFieldI2c0Shift = 4
	RegisterWdselFieldI2c0Mask  = 0x10
)

func (r *RegisterWdselType) GetI2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldI2c0Mask) != 0
}

func (r *RegisterWdselType) SetI2c0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldI2c0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldI2c0Mask)
	}
}

const (
	RegisterWdselFieldI2c1Shift = 5
	RegisterWdselFieldI2c1Mask  = 0x20
)

func (r *RegisterWdselType) GetI2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldI2c1Mask) != 0
}

func (r *RegisterWdselType) SetI2c1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldI2c1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldI2c1Mask)
	}
}

const (
	RegisterWdselFieldIobank0Shift = 6
	RegisterWdselFieldIobank0Mask  = 0x40
)

func (r *RegisterWdselType) GetIobank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldIobank0Mask) != 0
}

func (r *RegisterWdselType) SetIobank0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldIobank0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldIobank0Mask)
	}
}

const (
	RegisterWdselFieldIoqspiShift = 7
	RegisterWdselFieldIoqspiMask  = 0x80
)

func (r *RegisterWdselType) GetIoqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldIoqspiMask) != 0
}

func (r *RegisterWdselType) SetIoqspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldIoqspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldIoqspiMask)
	}
}

const (
	RegisterWdselFieldJtagShift = 8
	RegisterWdselFieldJtagMask  = 0x100
)

func (r *RegisterWdselType) GetJtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldJtagMask) != 0
}

func (r *RegisterWdselType) SetJtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldJtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldJtagMask)
	}
}

const (
	RegisterWdselFieldPadsbank0Shift = 9
	RegisterWdselFieldPadsbank0Mask  = 0x200
)

func (r *RegisterWdselType) GetPadsbank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPadsbank0Mask) != 0
}

func (r *RegisterWdselType) SetPadsbank0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPadsbank0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPadsbank0Mask)
	}
}

const (
	RegisterWdselFieldPadsqspiShift = 10
	RegisterWdselFieldPadsqspiMask  = 0x400
)

func (r *RegisterWdselType) GetPadsqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPadsqspiMask) != 0
}

func (r *RegisterWdselType) SetPadsqspi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPadsqspiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPadsqspiMask)
	}
}

const (
	RegisterWdselFieldPio0Shift = 11
	RegisterWdselFieldPio0Mask  = 0x800
)

func (r *RegisterWdselType) GetPio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPio0Mask) != 0
}

func (r *RegisterWdselType) SetPio0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPio0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPio0Mask)
	}
}

const (
	RegisterWdselFieldPio1Shift = 12
	RegisterWdselFieldPio1Mask  = 0x1000
)

func (r *RegisterWdselType) GetPio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPio1Mask) != 0
}

func (r *RegisterWdselType) SetPio1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPio1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPio1Mask)
	}
}

const (
	RegisterWdselFieldPio2Shift = 13
	RegisterWdselFieldPio2Mask  = 0x2000
)

func (r *RegisterWdselType) GetPio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPio2Mask) != 0
}

func (r *RegisterWdselType) SetPio2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPio2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPio2Mask)
	}
}

const (
	RegisterWdselFieldPllsysShift = 14
	RegisterWdselFieldPllsysMask  = 0x4000
)

func (r *RegisterWdselType) GetPllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPllsysMask) != 0
}

func (r *RegisterWdselType) SetPllsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPllsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPllsysMask)
	}
}

const (
	RegisterWdselFieldPllusbShift = 15
	RegisterWdselFieldPllusbMask  = 0x8000
)

func (r *RegisterWdselType) GetPllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPllusbMask) != 0
}

func (r *RegisterWdselType) SetPllusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPllusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPllusbMask)
	}
}

const (
	RegisterWdselFieldPwmShift = 16
	RegisterWdselFieldPwmMask  = 0x10000
)

func (r *RegisterWdselType) GetPwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldPwmMask) != 0
}

func (r *RegisterWdselType) SetPwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldPwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldPwmMask)
	}
}

const (
	RegisterWdselFieldSha256Shift = 17
	RegisterWdselFieldSha256Mask  = 0x20000
)

func (r *RegisterWdselType) GetSha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSha256Mask) != 0
}

func (r *RegisterWdselType) SetSha256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSha256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSha256Mask)
	}
}

const (
	RegisterWdselFieldSpi0Shift = 18
	RegisterWdselFieldSpi0Mask  = 0x40000
)

func (r *RegisterWdselType) GetSpi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSpi0Mask) != 0
}

func (r *RegisterWdselType) SetSpi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSpi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSpi0Mask)
	}
}

const (
	RegisterWdselFieldSpi1Shift = 19
	RegisterWdselFieldSpi1Mask  = 0x80000
)

func (r *RegisterWdselType) GetSpi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSpi1Mask) != 0
}

func (r *RegisterWdselType) SetSpi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSpi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSpi1Mask)
	}
}

const (
	RegisterWdselFieldSyscfgShift = 20
	RegisterWdselFieldSyscfgMask  = 0x100000
)

func (r *RegisterWdselType) GetSyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSyscfgMask) != 0
}

func (r *RegisterWdselType) SetSyscfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSyscfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSyscfgMask)
	}
}

const (
	RegisterWdselFieldSysinfoShift = 21
	RegisterWdselFieldSysinfoMask  = 0x200000
)

func (r *RegisterWdselType) GetSysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldSysinfoMask) != 0
}

func (r *RegisterWdselType) SetSysinfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldSysinfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldSysinfoMask)
	}
}

const (
	RegisterWdselFieldTbmanShift = 22
	RegisterWdselFieldTbmanMask  = 0x400000
)

func (r *RegisterWdselType) GetTbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldTbmanMask) != 0
}

func (r *RegisterWdselType) SetTbman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldTbmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldTbmanMask)
	}
}

const (
	RegisterWdselFieldTimer0Shift = 23
	RegisterWdselFieldTimer0Mask  = 0x800000
)

func (r *RegisterWdselType) GetTimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldTimer0Mask) != 0
}

func (r *RegisterWdselType) SetTimer0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldTimer0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldTimer0Mask)
	}
}

const (
	RegisterWdselFieldTimer1Shift = 24
	RegisterWdselFieldTimer1Mask  = 0x1000000
)

func (r *RegisterWdselType) GetTimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldTimer1Mask) != 0
}

func (r *RegisterWdselType) SetTimer1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldTimer1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldTimer1Mask)
	}
}

const (
	RegisterWdselFieldTrngShift = 25
	RegisterWdselFieldTrngMask  = 0x2000000
)

func (r *RegisterWdselType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldTrngMask) != 0
}

func (r *RegisterWdselType) SetTrng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldTrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldTrngMask)
	}
}

const (
	RegisterWdselFieldUart0Shift = 26
	RegisterWdselFieldUart0Mask  = 0x4000000
)

func (r *RegisterWdselType) GetUart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldUart0Mask) != 0
}

func (r *RegisterWdselType) SetUart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldUart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldUart0Mask)
	}
}

const (
	RegisterWdselFieldUart1Shift = 27
	RegisterWdselFieldUart1Mask  = 0x8000000
)

func (r *RegisterWdselType) GetUart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldUart1Mask) != 0
}

func (r *RegisterWdselType) SetUart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldUart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldUart1Mask)
	}
}

const (
	RegisterWdselFieldUsbctrlShift = 28
	RegisterWdselFieldUsbctrlMask  = 0x10000000
)

func (r *RegisterWdselType) GetUsbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldUsbctrlMask) != 0
}

func (r *RegisterWdselType) SetUsbctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldUsbctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldUsbctrlMask)
	}
}

type RegisterResetdoneType uint32

func (r *RegisterResetdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResetdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResetdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResetdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResetdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResetdoneFieldAdcShift = 0
	RegisterResetdoneFieldAdcMask  = 0x1
)

func (r *RegisterResetdoneType) GetAdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldAdcMask) != 0
}

const (
	RegisterResetdoneFieldBusctrlShift = 1
	RegisterResetdoneFieldBusctrlMask  = 0x2
)

func (r *RegisterResetdoneType) GetBusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldBusctrlMask) != 0
}

const (
	RegisterResetdoneFieldDmaShift = 2
	RegisterResetdoneFieldDmaMask  = 0x4
)

func (r *RegisterResetdoneType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldDmaMask) != 0
}

const (
	RegisterResetdoneFieldHstxShift = 3
	RegisterResetdoneFieldHstxMask  = 0x8
)

func (r *RegisterResetdoneType) GetHstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldHstxMask) != 0
}

const (
	RegisterResetdoneFieldI2c0Shift = 4
	RegisterResetdoneFieldI2c0Mask  = 0x10
)

func (r *RegisterResetdoneType) GetI2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldI2c0Mask) != 0
}

const (
	RegisterResetdoneFieldI2c1Shift = 5
	RegisterResetdoneFieldI2c1Mask  = 0x20
)

func (r *RegisterResetdoneType) GetI2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldI2c1Mask) != 0
}

const (
	RegisterResetdoneFieldIobank0Shift = 6
	RegisterResetdoneFieldIobank0Mask  = 0x40
)

func (r *RegisterResetdoneType) GetIobank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldIobank0Mask) != 0
}

const (
	RegisterResetdoneFieldIoqspiShift = 7
	RegisterResetdoneFieldIoqspiMask  = 0x80
)

func (r *RegisterResetdoneType) GetIoqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldIoqspiMask) != 0
}

const (
	RegisterResetdoneFieldJtagShift = 8
	RegisterResetdoneFieldJtagMask  = 0x100
)

func (r *RegisterResetdoneType) GetJtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldJtagMask) != 0
}

const (
	RegisterResetdoneFieldPadsbank0Shift = 9
	RegisterResetdoneFieldPadsbank0Mask  = 0x200
)

func (r *RegisterResetdoneType) GetPadsbank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPadsbank0Mask) != 0
}

const (
	RegisterResetdoneFieldPadsqspiShift = 10
	RegisterResetdoneFieldPadsqspiMask  = 0x400
)

func (r *RegisterResetdoneType) GetPadsqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPadsqspiMask) != 0
}

const (
	RegisterResetdoneFieldPio0Shift = 11
	RegisterResetdoneFieldPio0Mask  = 0x800
)

func (r *RegisterResetdoneType) GetPio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPio0Mask) != 0
}

const (
	RegisterResetdoneFieldPio1Shift = 12
	RegisterResetdoneFieldPio1Mask  = 0x1000
)

func (r *RegisterResetdoneType) GetPio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPio1Mask) != 0
}

const (
	RegisterResetdoneFieldPio2Shift = 13
	RegisterResetdoneFieldPio2Mask  = 0x2000
)

func (r *RegisterResetdoneType) GetPio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPio2Mask) != 0
}

const (
	RegisterResetdoneFieldPllsysShift = 14
	RegisterResetdoneFieldPllsysMask  = 0x4000
)

func (r *RegisterResetdoneType) GetPllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPllsysMask) != 0
}

const (
	RegisterResetdoneFieldPllusbShift = 15
	RegisterResetdoneFieldPllusbMask  = 0x8000
)

func (r *RegisterResetdoneType) GetPllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPllusbMask) != 0
}

const (
	RegisterResetdoneFieldPwmShift = 16
	RegisterResetdoneFieldPwmMask  = 0x10000
)

func (r *RegisterResetdoneType) GetPwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPwmMask) != 0
}

const (
	RegisterResetdoneFieldSha256Shift = 17
	RegisterResetdoneFieldSha256Mask  = 0x20000
)

func (r *RegisterResetdoneType) GetSha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSha256Mask) != 0
}

const (
	RegisterResetdoneFieldSpi0Shift = 18
	RegisterResetdoneFieldSpi0Mask  = 0x40000
)

func (r *RegisterResetdoneType) GetSpi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSpi0Mask) != 0
}

const (
	RegisterResetdoneFieldSpi1Shift = 19
	RegisterResetdoneFieldSpi1Mask  = 0x80000
)

func (r *RegisterResetdoneType) GetSpi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSpi1Mask) != 0
}

const (
	RegisterResetdoneFieldSyscfgShift = 20
	RegisterResetdoneFieldSyscfgMask  = 0x100000
)

func (r *RegisterResetdoneType) GetSyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSyscfgMask) != 0
}

const (
	RegisterResetdoneFieldSysinfoShift = 21
	RegisterResetdoneFieldSysinfoMask  = 0x200000
)

func (r *RegisterResetdoneType) GetSysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSysinfoMask) != 0
}

const (
	RegisterResetdoneFieldTbmanShift = 22
	RegisterResetdoneFieldTbmanMask  = 0x400000
)

func (r *RegisterResetdoneType) GetTbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTbmanMask) != 0
}

const (
	RegisterResetdoneFieldTimer0Shift = 23
	RegisterResetdoneFieldTimer0Mask  = 0x800000
)

func (r *RegisterResetdoneType) GetTimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTimer0Mask) != 0
}

const (
	RegisterResetdoneFieldTimer1Shift = 24
	RegisterResetdoneFieldTimer1Mask  = 0x1000000
)

func (r *RegisterResetdoneType) GetTimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTimer1Mask) != 0
}

const (
	RegisterResetdoneFieldTrngShift = 25
	RegisterResetdoneFieldTrngMask  = 0x2000000
)

func (r *RegisterResetdoneType) GetTrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTrngMask) != 0
}

const (
	RegisterResetdoneFieldUart0Shift = 26
	RegisterResetdoneFieldUart0Mask  = 0x4000000
)

func (r *RegisterResetdoneType) GetUart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUart0Mask) != 0
}

const (
	RegisterResetdoneFieldUart1Shift = 27
	RegisterResetdoneFieldUart1Mask  = 0x8000000
)

func (r *RegisterResetdoneType) GetUart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUart1Mask) != 0
}

const (
	RegisterResetdoneFieldUsbctrlShift = 28
	RegisterResetdoneFieldUsbctrlMask  = 0x10000000
)

func (r *RegisterResetdoneType) GetUsbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUsbctrlMask) != 0
}
