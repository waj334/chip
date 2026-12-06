//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package resets

import (
	"unsafe"
	"volatile"
)

var (
	Resets = (*_resets)(unsafe.Pointer(uintptr(0x4000c000)))
)

type _resets struct {
	Reset     RegisterResetType
	Wdsel     RegisterWdselType
	Resetdone RegisterResetdoneType
}

// RegisterResetType Reset control. If a bit is set it means the peripheral is in reset. 0 means the peripheral's reset is deasserted.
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
	RegisterResetFieldI2c0Shift = 3
	RegisterResetFieldI2c0Mask  = 0x8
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
	RegisterResetFieldI2c1Shift = 4
	RegisterResetFieldI2c1Mask  = 0x10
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
	RegisterResetFieldIobank0Shift = 5
	RegisterResetFieldIobank0Mask  = 0x20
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
	RegisterResetFieldIoqspiShift = 6
	RegisterResetFieldIoqspiMask  = 0x40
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
	RegisterResetFieldJtagShift = 7
	RegisterResetFieldJtagMask  = 0x80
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
	RegisterResetFieldPadsbank0Shift = 8
	RegisterResetFieldPadsbank0Mask  = 0x100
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
	RegisterResetFieldPadsqspiShift = 9
	RegisterResetFieldPadsqspiMask  = 0x200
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
	RegisterResetFieldPio0Shift = 10
	RegisterResetFieldPio0Mask  = 0x400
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
	RegisterResetFieldPio1Shift = 11
	RegisterResetFieldPio1Mask  = 0x800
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
	RegisterResetFieldPllsysShift = 12
	RegisterResetFieldPllsysMask  = 0x1000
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
	RegisterResetFieldPllusbShift = 13
	RegisterResetFieldPllusbMask  = 0x2000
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
	RegisterResetFieldPwmShift = 14
	RegisterResetFieldPwmMask  = 0x4000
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
	RegisterResetFieldRtcShift = 15
	RegisterResetFieldRtcMask  = 0x8000
)

func (r *RegisterResetType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldRtcMask) != 0
}

func (r *RegisterResetType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldRtcMask)
	}
}

const (
	RegisterResetFieldSpi0Shift = 16
	RegisterResetFieldSpi0Mask  = 0x10000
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
	RegisterResetFieldSpi1Shift = 17
	RegisterResetFieldSpi1Mask  = 0x20000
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
	RegisterResetFieldSyscfgShift = 18
	RegisterResetFieldSyscfgMask  = 0x40000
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
	RegisterResetFieldSysinfoShift = 19
	RegisterResetFieldSysinfoMask  = 0x80000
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
	RegisterResetFieldTbmanShift = 20
	RegisterResetFieldTbmanMask  = 0x100000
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
	RegisterResetFieldTimerShift = 21
	RegisterResetFieldTimerMask  = 0x200000
)

func (r *RegisterResetType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetFieldTimerMask) != 0
}

func (r *RegisterResetType) SetTimer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetFieldTimerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetFieldTimerMask)
	}
}

const (
	RegisterResetFieldUart0Shift = 22
	RegisterResetFieldUart0Mask  = 0x400000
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
	RegisterResetFieldUart1Shift = 23
	RegisterResetFieldUart1Mask  = 0x800000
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
	RegisterResetFieldUsbctrlShift = 24
	RegisterResetFieldUsbctrlMask  = 0x1000000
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

// RegisterWdselType Watchdog select. If a bit is set then the watchdog will reset this peripheral when the watchdog fires.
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
	RegisterWdselFieldI2c0Shift = 3
	RegisterWdselFieldI2c0Mask  = 0x8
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
	RegisterWdselFieldI2c1Shift = 4
	RegisterWdselFieldI2c1Mask  = 0x10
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
	RegisterWdselFieldIobank0Shift = 5
	RegisterWdselFieldIobank0Mask  = 0x20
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
	RegisterWdselFieldIoqspiShift = 6
	RegisterWdselFieldIoqspiMask  = 0x40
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
	RegisterWdselFieldJtagShift = 7
	RegisterWdselFieldJtagMask  = 0x80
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
	RegisterWdselFieldPadsbank0Shift = 8
	RegisterWdselFieldPadsbank0Mask  = 0x100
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
	RegisterWdselFieldPadsqspiShift = 9
	RegisterWdselFieldPadsqspiMask  = 0x200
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
	RegisterWdselFieldPio0Shift = 10
	RegisterWdselFieldPio0Mask  = 0x400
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
	RegisterWdselFieldPio1Shift = 11
	RegisterWdselFieldPio1Mask  = 0x800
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
	RegisterWdselFieldPllsysShift = 12
	RegisterWdselFieldPllsysMask  = 0x1000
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
	RegisterWdselFieldPllusbShift = 13
	RegisterWdselFieldPllusbMask  = 0x2000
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
	RegisterWdselFieldPwmShift = 14
	RegisterWdselFieldPwmMask  = 0x4000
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
	RegisterWdselFieldRtcShift = 15
	RegisterWdselFieldRtcMask  = 0x8000
)

func (r *RegisterWdselType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldRtcMask) != 0
}

func (r *RegisterWdselType) SetRtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldRtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldRtcMask)
	}
}

const (
	RegisterWdselFieldSpi0Shift = 16
	RegisterWdselFieldSpi0Mask  = 0x10000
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
	RegisterWdselFieldSpi1Shift = 17
	RegisterWdselFieldSpi1Mask  = 0x20000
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
	RegisterWdselFieldSyscfgShift = 18
	RegisterWdselFieldSyscfgMask  = 0x40000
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
	RegisterWdselFieldSysinfoShift = 19
	RegisterWdselFieldSysinfoMask  = 0x80000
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
	RegisterWdselFieldTbmanShift = 20
	RegisterWdselFieldTbmanMask  = 0x100000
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
	RegisterWdselFieldTimerShift = 21
	RegisterWdselFieldTimerMask  = 0x200000
)

func (r *RegisterWdselType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldTimerMask) != 0
}

func (r *RegisterWdselType) SetTimer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldTimerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldTimerMask)
	}
}

const (
	RegisterWdselFieldUart0Shift = 22
	RegisterWdselFieldUart0Mask  = 0x400000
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
	RegisterWdselFieldUart1Shift = 23
	RegisterWdselFieldUart1Mask  = 0x800000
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
	RegisterWdselFieldUsbctrlShift = 24
	RegisterWdselFieldUsbctrlMask  = 0x1000000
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

// RegisterResetdoneType Reset done. If a bit is set then a reset done signal has been returned by the peripheral. This indicates that the peripheral's registers are ready to be accessed.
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
	RegisterResetdoneFieldI2c0Shift = 3
	RegisterResetdoneFieldI2c0Mask  = 0x8
)

func (r *RegisterResetdoneType) GetI2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldI2c0Mask) != 0
}

const (
	RegisterResetdoneFieldI2c1Shift = 4
	RegisterResetdoneFieldI2c1Mask  = 0x10
)

func (r *RegisterResetdoneType) GetI2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldI2c1Mask) != 0
}

const (
	RegisterResetdoneFieldIobank0Shift = 5
	RegisterResetdoneFieldIobank0Mask  = 0x20
)

func (r *RegisterResetdoneType) GetIobank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldIobank0Mask) != 0
}

const (
	RegisterResetdoneFieldIoqspiShift = 6
	RegisterResetdoneFieldIoqspiMask  = 0x40
)

func (r *RegisterResetdoneType) GetIoqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldIoqspiMask) != 0
}

const (
	RegisterResetdoneFieldJtagShift = 7
	RegisterResetdoneFieldJtagMask  = 0x80
)

func (r *RegisterResetdoneType) GetJtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldJtagMask) != 0
}

const (
	RegisterResetdoneFieldPadsbank0Shift = 8
	RegisterResetdoneFieldPadsbank0Mask  = 0x100
)

func (r *RegisterResetdoneType) GetPadsbank0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPadsbank0Mask) != 0
}

const (
	RegisterResetdoneFieldPadsqspiShift = 9
	RegisterResetdoneFieldPadsqspiMask  = 0x200
)

func (r *RegisterResetdoneType) GetPadsqspi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPadsqspiMask) != 0
}

const (
	RegisterResetdoneFieldPio0Shift = 10
	RegisterResetdoneFieldPio0Mask  = 0x400
)

func (r *RegisterResetdoneType) GetPio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPio0Mask) != 0
}

const (
	RegisterResetdoneFieldPio1Shift = 11
	RegisterResetdoneFieldPio1Mask  = 0x800
)

func (r *RegisterResetdoneType) GetPio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPio1Mask) != 0
}

const (
	RegisterResetdoneFieldPllsysShift = 12
	RegisterResetdoneFieldPllsysMask  = 0x1000
)

func (r *RegisterResetdoneType) GetPllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPllsysMask) != 0
}

const (
	RegisterResetdoneFieldPllusbShift = 13
	RegisterResetdoneFieldPllusbMask  = 0x2000
)

func (r *RegisterResetdoneType) GetPllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPllusbMask) != 0
}

const (
	RegisterResetdoneFieldPwmShift = 14
	RegisterResetdoneFieldPwmMask  = 0x4000
)

func (r *RegisterResetdoneType) GetPwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldPwmMask) != 0
}

const (
	RegisterResetdoneFieldRtcShift = 15
	RegisterResetdoneFieldRtcMask  = 0x8000
)

func (r *RegisterResetdoneType) GetRtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldRtcMask) != 0
}

const (
	RegisterResetdoneFieldSpi0Shift = 16
	RegisterResetdoneFieldSpi0Mask  = 0x10000
)

func (r *RegisterResetdoneType) GetSpi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSpi0Mask) != 0
}

const (
	RegisterResetdoneFieldSpi1Shift = 17
	RegisterResetdoneFieldSpi1Mask  = 0x20000
)

func (r *RegisterResetdoneType) GetSpi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSpi1Mask) != 0
}

const (
	RegisterResetdoneFieldSyscfgShift = 18
	RegisterResetdoneFieldSyscfgMask  = 0x40000
)

func (r *RegisterResetdoneType) GetSyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSyscfgMask) != 0
}

const (
	RegisterResetdoneFieldSysinfoShift = 19
	RegisterResetdoneFieldSysinfoMask  = 0x80000
)

func (r *RegisterResetdoneType) GetSysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldSysinfoMask) != 0
}

const (
	RegisterResetdoneFieldTbmanShift = 20
	RegisterResetdoneFieldTbmanMask  = 0x100000
)

func (r *RegisterResetdoneType) GetTbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTbmanMask) != 0
}

const (
	RegisterResetdoneFieldTimerShift = 21
	RegisterResetdoneFieldTimerMask  = 0x200000
)

func (r *RegisterResetdoneType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldTimerMask) != 0
}

const (
	RegisterResetdoneFieldUart0Shift = 22
	RegisterResetdoneFieldUart0Mask  = 0x400000
)

func (r *RegisterResetdoneType) GetUart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUart0Mask) != 0
}

const (
	RegisterResetdoneFieldUart1Shift = 23
	RegisterResetdoneFieldUart1Mask  = 0x800000
)

func (r *RegisterResetdoneType) GetUart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUart1Mask) != 0
}

const (
	RegisterResetdoneFieldUsbctrlShift = 24
	RegisterResetdoneFieldUsbctrlMask  = 0x1000000
)

func (r *RegisterResetdoneType) GetUsbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetdoneFieldUsbctrlMask) != 0
}
