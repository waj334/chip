//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package emac_ext

import (
	"unsafe"
	"volatile"
)

var (
	EmacExt = (*_emacExt)(unsafe.Pointer(uintptr(0x3ff69800)))
)

type _emacExt struct {
	Exclkoutconf RegisterExclkoutconfType
	Exoscclkconf RegisterExoscclkconfType
	Exclkctrl    RegisterExclkctrlType
	Exphyinfconf RegisterExphyinfconfType
	Pdsel        RegisterPdselType
	_            [232]byte
	Exdate       RegisterExdateType
}

// RegisterExclkoutconfType RMII clock divider setting
type RegisterExclkoutconfType uint32

func (r *RegisterExclkoutconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExclkoutconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExclkoutconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExclkoutconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExclkoutconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExclkoutconfFieldDivnumShift = 0
	RegisterExclkoutconfFieldDivnumMask  = 0xf
)

func (r *RegisterExclkoutconfType) GetDivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExclkoutconfFieldDivnumMask) >> RegisterExclkoutconfFieldDivnumShift)
}

func (r *RegisterExclkoutconfType) SetDivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExclkoutconfFieldDivnumMask)|(uint32(value)<<RegisterExclkoutconfFieldDivnumShift))
}

const (
	RegisterExclkoutconfFieldHdivnumShift = 4
	RegisterExclkoutconfFieldHdivnumMask  = 0xf0
)

func (r *RegisterExclkoutconfType) GetHdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExclkoutconfFieldHdivnumMask) >> RegisterExclkoutconfFieldHdivnumShift)
}

func (r *RegisterExclkoutconfType) SetHdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExclkoutconfFieldHdivnumMask)|(uint32(value)<<RegisterExclkoutconfFieldHdivnumShift))
}

const (
	RegisterExclkoutconfFieldDlynumShift = 8
	RegisterExclkoutconfFieldDlynumMask  = 0x300
)

func (r *RegisterExclkoutconfType) GetDlynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExclkoutconfFieldDlynumMask) >> RegisterExclkoutconfFieldDlynumShift)
}

func (r *RegisterExclkoutconfType) SetDlynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExclkoutconfFieldDlynumMask)|(uint32(value)<<RegisterExclkoutconfFieldDlynumShift))
}

// RegisterExoscclkconfType RMII clock half and whole divider settings
type RegisterExoscclkconfType uint32

func (r *RegisterExoscclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExoscclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExoscclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExoscclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExoscclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExoscclkconfFieldDivnum10mShift = 0
	RegisterExoscclkconfFieldDivnum10mMask  = 0x3f
)

func (r *RegisterExoscclkconfType) GetDivnum10m() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExoscclkconfFieldDivnum10mMask) >> RegisterExoscclkconfFieldDivnum10mShift)
}

func (r *RegisterExoscclkconfType) SetDivnum10m(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExoscclkconfFieldDivnum10mMask)|(uint32(value)<<RegisterExoscclkconfFieldDivnum10mShift))
}

const (
	RegisterExoscclkconfFieldHdivnum10mShift = 6
	RegisterExoscclkconfFieldHdivnum10mMask  = 0xfc0
)

func (r *RegisterExoscclkconfType) GetHdivnum10m() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExoscclkconfFieldHdivnum10mMask) >> RegisterExoscclkconfFieldHdivnum10mShift)
}

func (r *RegisterExoscclkconfType) SetHdivnum10m(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExoscclkconfFieldHdivnum10mMask)|(uint32(value)<<RegisterExoscclkconfFieldHdivnum10mShift))
}

const (
	RegisterExoscclkconfFieldDivnum100mShift = 12
	RegisterExoscclkconfFieldDivnum100mMask  = 0x3f000
)

func (r *RegisterExoscclkconfType) GetDivnum100m() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExoscclkconfFieldDivnum100mMask) >> RegisterExoscclkconfFieldDivnum100mShift)
}

func (r *RegisterExoscclkconfType) SetDivnum100m(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExoscclkconfFieldDivnum100mMask)|(uint32(value)<<RegisterExoscclkconfFieldDivnum100mShift))
}

const (
	RegisterExoscclkconfFieldHdivnum100mShift = 18
	RegisterExoscclkconfFieldHdivnum100mMask  = 0xfc0000
)

func (r *RegisterExoscclkconfType) GetHdivnum100m() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExoscclkconfFieldHdivnum100mMask) >> RegisterExoscclkconfFieldHdivnum100mShift)
}

func (r *RegisterExoscclkconfType) SetHdivnum100m(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExoscclkconfFieldHdivnum100mMask)|(uint32(value)<<RegisterExoscclkconfFieldHdivnum100mShift))
}

const (
	RegisterExoscclkconfFieldClkselShift = 24
	RegisterExoscclkconfFieldClkselMask  = 0x1000000
)

func (r *RegisterExoscclkconfType) GetClksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExoscclkconfFieldClkselMask) != 0
}

func (r *RegisterExoscclkconfType) SetClksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExoscclkconfFieldClkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExoscclkconfFieldClkselMask)
	}
}

// RegisterExclkctrlType Clock enable and external/internal clock selection
type RegisterExclkctrlType uint32

func (r *RegisterExclkctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExclkctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExclkctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExclkctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExclkctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExclkctrlFieldExtenShift = 0
	RegisterExclkctrlFieldExtenMask  = 0x1
)

func (r *RegisterExclkctrlType) GetExten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldExtenMask) != 0
}

func (r *RegisterExclkctrlType) SetExten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldExtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldExtenMask)
	}
}

const (
	RegisterExclkctrlFieldIntenShift = 1
	RegisterExclkctrlFieldIntenMask  = 0x2
)

func (r *RegisterExclkctrlType) GetInten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldIntenMask) != 0
}

func (r *RegisterExclkctrlType) SetInten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldIntenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldIntenMask)
	}
}

const (
	RegisterExclkctrlFieldRx125clkenShift = 2
	RegisterExclkctrlFieldRx125clkenMask  = 0x4
)

func (r *RegisterExclkctrlType) GetRx125clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldRx125clkenMask) != 0
}

func (r *RegisterExclkctrlType) SetRx125clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldRx125clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldRx125clkenMask)
	}
}

const (
	RegisterExclkctrlFieldMiiclktxenShift = 3
	RegisterExclkctrlFieldMiiclktxenMask  = 0x8
)

func (r *RegisterExclkctrlType) GetMiiclktxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldMiiclktxenMask) != 0
}

func (r *RegisterExclkctrlType) SetMiiclktxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldMiiclktxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldMiiclktxenMask)
	}
}

const (
	RegisterExclkctrlFieldMiiclkrxenShift = 4
	RegisterExclkctrlFieldMiiclkrxenMask  = 0x10
)

func (r *RegisterExclkctrlType) GetMiiclkrxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldMiiclkrxenMask) != 0
}

func (r *RegisterExclkctrlType) SetMiiclkrxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldMiiclkrxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldMiiclkrxenMask)
	}
}

const (
	RegisterExclkctrlFieldClkenShift = 5
	RegisterExclkctrlFieldClkenMask  = 0x20
)

func (r *RegisterExclkctrlType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExclkctrlFieldClkenMask) != 0
}

func (r *RegisterExclkctrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExclkctrlFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExclkctrlFieldClkenMask)
	}
}

// RegisterExphyinfconfType Selection of MII/RMII phy
type RegisterExphyinfconfType uint32

func (r *RegisterExphyinfconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExphyinfconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExphyinfconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExphyinfconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExphyinfconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExphyinfconfFieldIntrevmiirxclkselShift = 0
	RegisterExphyinfconfFieldIntrevmiirxclkselMask  = 0x1
)

func (r *RegisterExphyinfconfType) GetIntrevmiirxclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldIntrevmiirxclkselMask) != 0
}

func (r *RegisterExphyinfconfType) SetIntrevmiirxclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldIntrevmiirxclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldIntrevmiirxclkselMask)
	}
}

const (
	RegisterExphyinfconfFieldExtrevmiirxclkselShift = 1
	RegisterExphyinfconfFieldExtrevmiirxclkselMask  = 0x2
)

func (r *RegisterExphyinfconfType) GetExtrevmiirxclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldExtrevmiirxclkselMask) != 0
}

func (r *RegisterExphyinfconfType) SetExtrevmiirxclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldExtrevmiirxclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldExtrevmiirxclkselMask)
	}
}

const (
	RegisterExphyinfconfFieldSbdflowctrlShift = 2
	RegisterExphyinfconfFieldSbdflowctrlMask  = 0x4
)

func (r *RegisterExphyinfconfType) GetSbdflowctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldSbdflowctrlMask) != 0
}

func (r *RegisterExphyinfconfType) SetSbdflowctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldSbdflowctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldSbdflowctrlMask)
	}
}

const (
	RegisterExphyinfconfFieldCorephyaddrShift = 3
	RegisterExphyinfconfFieldCorephyaddrMask  = 0xf8
)

func (r *RegisterExphyinfconfType) GetCorephyaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldCorephyaddrMask) >> RegisterExphyinfconfFieldCorephyaddrShift)
}

func (r *RegisterExphyinfconfType) SetCorephyaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldCorephyaddrMask)|(uint32(value)<<RegisterExphyinfconfFieldCorephyaddrShift))
}

const (
	RegisterExphyinfconfFieldRevmiiphyaddrShift = 8
	RegisterExphyinfconfFieldRevmiiphyaddrMask  = 0x1f00
)

func (r *RegisterExphyinfconfType) GetRevmiiphyaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldRevmiiphyaddrMask) >> RegisterExphyinfconfFieldRevmiiphyaddrShift)
}

func (r *RegisterExphyinfconfType) SetRevmiiphyaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldRevmiiphyaddrMask)|(uint32(value)<<RegisterExphyinfconfFieldRevmiiphyaddrShift))
}

const (
	RegisterExphyinfconfFieldPhyintfselShift = 13
	RegisterExphyinfconfFieldPhyintfselMask  = 0xe000
)

func (r *RegisterExphyinfconfType) GetPhyintfsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldPhyintfselMask) >> RegisterExphyinfconfFieldPhyintfselShift)
}

func (r *RegisterExphyinfconfType) SetPhyintfsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldPhyintfselMask)|(uint32(value)<<RegisterExphyinfconfFieldPhyintfselShift))
}

const (
	RegisterExphyinfconfFieldSsmodeShift = 16
	RegisterExphyinfconfFieldSsmodeMask  = 0x10000
)

func (r *RegisterExphyinfconfType) GetSsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldSsmodeMask) != 0
}

func (r *RegisterExphyinfconfType) SetSsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldSsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldSsmodeMask)
	}
}

const (
	RegisterExphyinfconfFieldSbdclkgatingenShift = 17
	RegisterExphyinfconfFieldSbdclkgatingenMask  = 0x20000
)

func (r *RegisterExphyinfconfType) GetSbdclkgatingen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldSbdclkgatingenMask) != 0
}

func (r *RegisterExphyinfconfType) SetSbdclkgatingen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldSbdclkgatingenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldSbdclkgatingenMask)
	}
}

const (
	RegisterExphyinfconfFieldPmtctrlenShift = 18
	RegisterExphyinfconfFieldPmtctrlenMask  = 0x40000
)

func (r *RegisterExphyinfconfType) GetPmtctrlen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldPmtctrlenMask) != 0
}

func (r *RegisterExphyinfconfType) SetPmtctrlen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldPmtctrlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldPmtctrlenMask)
	}
}

const (
	RegisterExphyinfconfFieldScrsmidlyrxsyncShift = 19
	RegisterExphyinfconfFieldScrsmidlyrxsyncMask  = 0x80000
)

func (r *RegisterExphyinfconfType) GetScrsmidlyrxsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldScrsmidlyrxsyncMask) != 0
}

func (r *RegisterExphyinfconfType) SetScrsmidlyrxsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldScrsmidlyrxsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldScrsmidlyrxsyncMask)
	}
}

const (
	RegisterExphyinfconfFieldTxerroutenShift = 20
	RegisterExphyinfconfFieldTxerroutenMask  = 0x100000
)

func (r *RegisterExphyinfconfType) GetTxerrouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExphyinfconfFieldTxerroutenMask) != 0
}

func (r *RegisterExphyinfconfType) SetTxerrouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExphyinfconfFieldTxerroutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExphyinfconfFieldTxerroutenMask)
	}
}

// RegisterPdselType Ethernet RAM power-down enable
type RegisterPdselType uint32

func (r *RegisterPdselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdselFieldRampdenShift = 0
	RegisterPdselFieldRampdenMask  = 0x3
)

func (r *RegisterPdselType) GetRampden() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdselFieldRampdenMask) >> RegisterPdselFieldRampdenShift)
}

func (r *RegisterPdselType) SetRampden(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdselFieldRampdenMask)|(uint32(value)<<RegisterPdselFieldRampdenShift))
}

type RegisterExdateType uint32

func (r *RegisterExdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
