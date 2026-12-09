//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package usb_wrap

import (
	"unsafe"
	"volatile"
)

var (
	UsbWrap = (*_usbWrap)(unsafe.Pointer(uintptr(0x60039000)))
)

type _usbWrap struct {
	Otgconf  RegisterOtgconfType
	Testconf RegisterTestconfType
	_        [1012]byte
	Date     RegisterDateType
}

// RegisterOtgconfType USB OTG Wrapper Configure Register
type RegisterOtgconfType uint32

func (r *RegisterOtgconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtgconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtgconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtgconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtgconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtgconfFieldSrpsessendoverrideShift = 0
	RegisterOtgconfFieldSrpsessendoverrideMask  = 0x1
)

// GetSrpsessendoverride This bit is used to enable the software over-ride of srp session end signal. 1'b0: the signal is controlled by the chip input. 1'b1: the signal is controlled by the software.
func (r *RegisterOtgconfType) GetSrpsessendoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldSrpsessendoverrideMask) != 0
}

// SetSrpsessendoverride This bit is used to enable the software over-ride of srp session end signal. 1'b0: the signal is controlled by the chip input. 1'b1: the signal is controlled by the software.
func (r *RegisterOtgconfType) SetSrpsessendoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldSrpsessendoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldSrpsessendoverrideMask)
	}
}

const (
	RegisterOtgconfFieldSrpsessendvalueShift = 1
	RegisterOtgconfFieldSrpsessendvalueMask  = 0x2
)

// GetSrpsessendvalue Software over-ride value of srp session end signal.
func (r *RegisterOtgconfType) GetSrpsessendvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldSrpsessendvalueMask) != 0
}

// SetSrpsessendvalue Software over-ride value of srp session end signal.
func (r *RegisterOtgconfType) SetSrpsessendvalue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldSrpsessendvalueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldSrpsessendvalueMask)
	}
}

const (
	RegisterOtgconfFieldPhyselShift = 2
	RegisterOtgconfFieldPhyselMask  = 0x4
)

// GetPhysel Select internal external PHY. 1'b0: Select internal PHY. 1'b1: Select external PHY.
func (r *RegisterOtgconfType) GetPhysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldPhyselMask) != 0
}

// SetPhysel Select internal external PHY. 1'b0: Select internal PHY. 1'b1: Select external PHY.
func (r *RegisterOtgconfType) SetPhysel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldPhyselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldPhyselMask)
	}
}

const (
	RegisterOtgconfFieldDfifoforcepdShift = 3
	RegisterOtgconfFieldDfifoforcepdMask  = 0x8
)

// GetDfifoforcepd Force the dfifo to go into low power mode. The data in dfifo will not lost.
func (r *RegisterOtgconfType) GetDfifoforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDfifoforcepdMask) != 0
}

// SetDfifoforcepd Force the dfifo to go into low power mode. The data in dfifo will not lost.
func (r *RegisterOtgconfType) SetDfifoforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDfifoforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDfifoforcepdMask)
	}
}

const (
	RegisterOtgconfFieldDbncefltrbypassShift = 4
	RegisterOtgconfFieldDbncefltrbypassMask  = 0x10
)

// GetDbncefltrbypass Bypass Debounce filters for avalid,bvalid,vbusvalid,session end, id signals
func (r *RegisterOtgconfType) GetDbncefltrbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDbncefltrbypassMask) != 0
}

// SetDbncefltrbypass Bypass Debounce filters for avalid,bvalid,vbusvalid,session end, id signals
func (r *RegisterOtgconfType) SetDbncefltrbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDbncefltrbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDbncefltrbypassMask)
	}
}

const (
	RegisterOtgconfFieldExchgpinsoverrideShift = 5
	RegisterOtgconfFieldExchgpinsoverrideMask  = 0x20
)

// GetExchgpinsoverride Enable software controlle USB D+ D- exchange
func (r *RegisterOtgconfType) GetExchgpinsoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldExchgpinsoverrideMask) != 0
}

// SetExchgpinsoverride Enable software controlle USB D+ D- exchange
func (r *RegisterOtgconfType) SetExchgpinsoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldExchgpinsoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldExchgpinsoverrideMask)
	}
}

const (
	RegisterOtgconfFieldExchgpinsShift = 6
	RegisterOtgconfFieldExchgpinsMask  = 0x40
)

// GetExchgpins USB D+ D- exchange. 1'b0: don't change. 1'b1: exchange D+ D-
func (r *RegisterOtgconfType) GetExchgpins() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldExchgpinsMask) != 0
}

// SetExchgpins USB D+ D- exchange. 1'b0: don't change. 1'b1: exchange D+ D-
func (r *RegisterOtgconfType) SetExchgpins(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldExchgpinsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldExchgpinsMask)
	}
}

const (
	RegisterOtgconfFieldVrefhShift = 7
	RegisterOtgconfFieldVrefhMask  = 0x180
)

// GetVrefh Control single-end input high threshold,1.76V to 2V, step 80mV
func (r *RegisterOtgconfType) GetVrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldVrefhMask) >> RegisterOtgconfFieldVrefhShift)
}

// SetVrefh Control single-end input high threshold,1.76V to 2V, step 80mV
func (r *RegisterOtgconfType) SetVrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldVrefhMask)|(uint32(value)<<RegisterOtgconfFieldVrefhShift))
}

const (
	RegisterOtgconfFieldVreflShift = 9
	RegisterOtgconfFieldVreflMask  = 0x600
)

// GetVrefl Control single-end input low threshold,0.8V to 1.04V, step 80mV
func (r *RegisterOtgconfType) GetVrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldVreflMask) >> RegisterOtgconfFieldVreflShift)
}

// SetVrefl Control single-end input low threshold,0.8V to 1.04V, step 80mV
func (r *RegisterOtgconfType) SetVrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldVreflMask)|(uint32(value)<<RegisterOtgconfFieldVreflShift))
}

const (
	RegisterOtgconfFieldVrefoverrideShift = 11
	RegisterOtgconfFieldVrefoverrideMask  = 0x800
)

// GetVrefoverride Enable software controlle input threshold
func (r *RegisterOtgconfType) GetVrefoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldVrefoverrideMask) != 0
}

// SetVrefoverride Enable software controlle input threshold
func (r *RegisterOtgconfType) SetVrefoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldVrefoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldVrefoverrideMask)
	}
}

const (
	RegisterOtgconfFieldPadpulloverrideShift = 12
	RegisterOtgconfFieldPadpulloverrideMask  = 0x1000
)

// GetPadpulloverride Enable software controlle USB D+ D- pullup pulldown
func (r *RegisterOtgconfType) GetPadpulloverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldPadpulloverrideMask) != 0
}

// SetPadpulloverride Enable software controlle USB D+ D- pullup pulldown
func (r *RegisterOtgconfType) SetPadpulloverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldPadpulloverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldPadpulloverrideMask)
	}
}

const (
	RegisterOtgconfFieldDppullupShift = 13
	RegisterOtgconfFieldDppullupMask  = 0x2000
)

// GetDppullup Controlle USB D+ pullup
func (r *RegisterOtgconfType) GetDppullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDppullupMask) != 0
}

// SetDppullup Controlle USB D+ pullup
func (r *RegisterOtgconfType) SetDppullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDppullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDppullupMask)
	}
}

const (
	RegisterOtgconfFieldDppulldownShift = 14
	RegisterOtgconfFieldDppulldownMask  = 0x4000
)

// GetDppulldown Controlle USB D+ pulldown
func (r *RegisterOtgconfType) GetDppulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDppulldownMask) != 0
}

// SetDppulldown Controlle USB D+ pulldown
func (r *RegisterOtgconfType) SetDppulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDppulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDppulldownMask)
	}
}

const (
	RegisterOtgconfFieldDmpullupShift = 15
	RegisterOtgconfFieldDmpullupMask  = 0x8000
)

// GetDmpullup Controlle USB D+ pullup
func (r *RegisterOtgconfType) GetDmpullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDmpullupMask) != 0
}

// SetDmpullup Controlle USB D+ pullup
func (r *RegisterOtgconfType) SetDmpullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDmpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDmpullupMask)
	}
}

const (
	RegisterOtgconfFieldDmpulldownShift = 16
	RegisterOtgconfFieldDmpulldownMask  = 0x10000
)

// GetDmpulldown Controlle USB D+ pulldown
func (r *RegisterOtgconfType) GetDmpulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDmpulldownMask) != 0
}

// SetDmpulldown Controlle USB D+ pulldown
func (r *RegisterOtgconfType) SetDmpulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDmpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDmpulldownMask)
	}
}

const (
	RegisterOtgconfFieldPullupvalueShift = 17
	RegisterOtgconfFieldPullupvalueMask  = 0x20000
)

// GetPullupvalue Controlle pullup value. 1'b0: typical value is 2.4K. 1'b1: typical value is 1.2K.
func (r *RegisterOtgconfType) GetPullupvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldPullupvalueMask) != 0
}

// SetPullupvalue Controlle pullup value. 1'b0: typical value is 2.4K. 1'b1: typical value is 1.2K.
func (r *RegisterOtgconfType) SetPullupvalue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldPullupvalueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldPullupvalueMask)
	}
}

const (
	RegisterOtgconfFieldUsbpadenableShift = 18
	RegisterOtgconfFieldUsbpadenableMask  = 0x40000
)

// GetUsbpadenable Enable USB pad function
func (r *RegisterOtgconfType) GetUsbpadenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldUsbpadenableMask) != 0
}

// SetUsbpadenable Enable USB pad function
func (r *RegisterOtgconfType) SetUsbpadenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldUsbpadenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldUsbpadenableMask)
	}
}

const (
	RegisterOtgconfFieldAhbclkforceonShift = 19
	RegisterOtgconfFieldAhbclkforceonMask  = 0x80000
)

// GetAhbclkforceon Force ahb clock always on
func (r *RegisterOtgconfType) GetAhbclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldAhbclkforceonMask) != 0
}

// SetAhbclkforceon Force ahb clock always on
func (r *RegisterOtgconfType) SetAhbclkforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldAhbclkforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldAhbclkforceonMask)
	}
}

const (
	RegisterOtgconfFieldPhyclkforceonShift = 20
	RegisterOtgconfFieldPhyclkforceonMask  = 0x100000
)

// GetPhyclkforceon Force phy clock always on
func (r *RegisterOtgconfType) GetPhyclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldPhyclkforceonMask) != 0
}

// SetPhyclkforceon Force phy clock always on
func (r *RegisterOtgconfType) SetPhyclkforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldPhyclkforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldPhyclkforceonMask)
	}
}

const (
	RegisterOtgconfFieldPhytxedgeselShift = 21
	RegisterOtgconfFieldPhytxedgeselMask  = 0x200000
)

// GetPhytxedgesel Select phy tx signal output clock edge. 1'b0: negedge. 1'b1: posedge.
func (r *RegisterOtgconfType) GetPhytxedgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldPhytxedgeselMask) != 0
}

// SetPhytxedgesel Select phy tx signal output clock edge. 1'b0: negedge. 1'b1: posedge.
func (r *RegisterOtgconfType) SetPhytxedgesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldPhytxedgeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldPhytxedgeselMask)
	}
}

const (
	RegisterOtgconfFieldDfifoforcepuShift = 22
	RegisterOtgconfFieldDfifoforcepuMask  = 0x400000
)

// GetDfifoforcepu Disable the dfifo to go into low power mode. The data in dfifo will not lost.
func (r *RegisterOtgconfType) GetDfifoforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldDfifoforcepuMask) != 0
}

// SetDfifoforcepu Disable the dfifo to go into low power mode. The data in dfifo will not lost.
func (r *RegisterOtgconfType) SetDfifoforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldDfifoforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldDfifoforcepuMask)
	}
}

const (
	RegisterOtgconfFieldClkenShift = 31
	RegisterOtgconfFieldClkenMask  = 0x80000000
)

// GetClken Disable auto clock gating of CSR registers
func (r *RegisterOtgconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgconfFieldClkenMask) != 0
}

// SetClken Disable auto clock gating of CSR registers
func (r *RegisterOtgconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgconfFieldClkenMask)
	}
}

// RegisterTestconfType USB Internal PHY Testing Register
type RegisterTestconfType uint32

func (r *RegisterTestconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTestconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTestconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTestconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTestconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTestconfFieldTestenableShift = 0
	RegisterTestconfFieldTestenableMask  = 0x1
)

// GetTestenable Enable test of the USB pad
func (r *RegisterTestconfType) GetTestenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTestenableMask) != 0
}

// SetTestenable Enable test of the USB pad
func (r *RegisterTestconfType) SetTestenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestconfFieldTestenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestconfFieldTestenableMask)
	}
}

const (
	RegisterTestconfFieldTestusboeShift = 1
	RegisterTestconfFieldTestusboeMask  = 0x2
)

// GetTestusboe USB pad oen in test
func (r *RegisterTestconfType) GetTestusboe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTestusboeMask) != 0
}

// SetTestusboe USB pad oen in test
func (r *RegisterTestconfType) SetTestusboe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestconfFieldTestusboeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestconfFieldTestusboeMask)
	}
}

const (
	RegisterTestconfFieldTesttxdpShift = 2
	RegisterTestconfFieldTesttxdpMask  = 0x4
)

// GetTesttxdp USB D+ tx value in test
func (r *RegisterTestconfType) GetTesttxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTesttxdpMask) != 0
}

// SetTesttxdp USB D+ tx value in test
func (r *RegisterTestconfType) SetTesttxdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestconfFieldTesttxdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestconfFieldTesttxdpMask)
	}
}

const (
	RegisterTestconfFieldTesttxdmShift = 3
	RegisterTestconfFieldTesttxdmMask  = 0x8
)

// GetTesttxdm USB D- tx value in test
func (r *RegisterTestconfType) GetTesttxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTesttxdmMask) != 0
}

// SetTesttxdm USB D- tx value in test
func (r *RegisterTestconfType) SetTesttxdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestconfFieldTesttxdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestconfFieldTesttxdmMask)
	}
}

const (
	RegisterTestconfFieldTestrxrcvShift = 4
	RegisterTestconfFieldTestrxrcvMask  = 0x10
)

// GetTestrxrcv USB differential rx value in test
func (r *RegisterTestconfType) GetTestrxrcv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTestrxrcvMask) != 0
}

const (
	RegisterTestconfFieldTestrxdpShift = 5
	RegisterTestconfFieldTestrxdpMask  = 0x20
)

// GetTestrxdp USB D+ rx value in test
func (r *RegisterTestconfType) GetTestrxdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTestrxdpMask) != 0
}

const (
	RegisterTestconfFieldTestrxdmShift = 6
	RegisterTestconfFieldTestrxdmMask  = 0x40
)

// GetTestrxdm USB D- rx value in test
func (r *RegisterTestconfType) GetTestrxdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestconfFieldTestrxdmMask) != 0
}

// RegisterDateType Version Control Register
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldUsbwrapdateShift = 0
	RegisterDateFieldUsbwrapdateMask  = 0xffffffff
)

// GetUsbwrapdate Date register
func (r *RegisterDateType) GetUsbwrapdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldUsbwrapdateMask) >> RegisterDateFieldUsbwrapdateShift)
}

// SetUsbwrapdate Date register
func (r *RegisterDateType) SetUsbwrapdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldUsbwrapdateMask)|(uint32(value)<<RegisterDateFieldUsbwrapdateShift))
}
