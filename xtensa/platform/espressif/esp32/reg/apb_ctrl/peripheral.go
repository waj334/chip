//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package apb_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	ApbCtrl = (*_apbCtrl)(unsafe.Pointer(uintptr(0x3ff66000)))
)

type _apbCtrl struct {
	Sysclkconf           RegisterSysclkconfType
	Xtaltickconf         RegisterXtaltickconfType
	Plltickconf          RegisterPlltickconfType
	Ck8mtickconf         RegisterCk8mtickconfType
	Apbsaradcctrl        RegisterApbsaradcctrlType
	Apbsaradcctrl2       RegisterApbsaradcctrl2Type
	Apbsaradcfsm         RegisterApbsaradcfsmType
	Apbsaradcsar1patttab [4]RegisterApbsaradcsar1patttabType
	Apbsaradcsar2patttab [4]RegisterApbsaradcsar2patttabType
	Aplltickconf         RegisterAplltickconfType
	_                    [60]byte
	Date                 RegisterDateType
}

type RegisterSysclkconfType uint32

func (r *RegisterSysclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysclkconfFieldPredivcntShift = 0
	RegisterSysclkconfFieldPredivcntMask  = 0x3ff
)

func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldClk320menShift = 10
	RegisterSysclkconfFieldClk320menMask  = 0x400
)

func (r *RegisterSysclkconfType) GetClk320men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClk320menMask) != 0
}

func (r *RegisterSysclkconfType) SetClk320men(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldClk320menMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldClk320menMask)
	}
}

const (
	RegisterSysclkconfFieldClkenShift = 11
	RegisterSysclkconfFieldClkenMask  = 0x800
)

func (r *RegisterSysclkconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkenMask) != 0
}

func (r *RegisterSysclkconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldClkenMask)
	}
}

const (
	RegisterSysclkconfFieldRsttickcntShift = 12
	RegisterSysclkconfFieldRsttickcntMask  = 0x1000
)

func (r *RegisterSysclkconfType) GetRsttickcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldRsttickcntMask) != 0
}

func (r *RegisterSysclkconfType) SetRsttickcnt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldRsttickcntMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldRsttickcntMask)
	}
}

const (
	RegisterSysclkconfFieldQuickclkchngShift = 13
	RegisterSysclkconfFieldQuickclkchngMask  = 0x2000
)

func (r *RegisterSysclkconfType) GetQuickclkchng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldQuickclkchngMask) != 0
}

func (r *RegisterSysclkconfType) SetQuickclkchng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldQuickclkchngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldQuickclkchngMask)
	}
}

type RegisterXtaltickconfType uint32

func (r *RegisterXtaltickconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtaltickconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtaltickconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtaltickconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtaltickconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtaltickconfFieldXtalticknumShift = 0
	RegisterXtaltickconfFieldXtalticknumMask  = 0xff
)

func (r *RegisterXtaltickconfType) GetXtalticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtaltickconfFieldXtalticknumMask) >> RegisterXtaltickconfFieldXtalticknumShift)
}

func (r *RegisterXtaltickconfType) SetXtalticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtaltickconfFieldXtalticknumMask)|(uint32(value)<<RegisterXtaltickconfFieldXtalticknumShift))
}

type RegisterPlltickconfType uint32

func (r *RegisterPlltickconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlltickconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlltickconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlltickconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlltickconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlltickconfFieldPllticknumShift = 0
	RegisterPlltickconfFieldPllticknumMask  = 0xff
)

func (r *RegisterPlltickconfType) GetPllticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlltickconfFieldPllticknumMask) >> RegisterPlltickconfFieldPllticknumShift)
}

func (r *RegisterPlltickconfType) SetPllticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlltickconfFieldPllticknumMask)|(uint32(value)<<RegisterPlltickconfFieldPllticknumShift))
}

type RegisterCk8mtickconfType uint32

func (r *RegisterCk8mtickconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCk8mtickconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCk8mtickconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCk8mtickconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCk8mtickconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCk8mtickconfFieldCk8mticknumShift = 0
	RegisterCk8mtickconfFieldCk8mticknumMask  = 0xff
)

func (r *RegisterCk8mtickconfType) GetCk8mticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCk8mtickconfFieldCk8mticknumMask) >> RegisterCk8mtickconfFieldCk8mticknumShift)
}

func (r *RegisterCk8mtickconfType) SetCk8mticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCk8mtickconfFieldCk8mticknumMask)|(uint32(value)<<RegisterCk8mtickconfFieldCk8mticknumShift))
}

type RegisterApbsaradcctrlType uint32

func (r *RegisterApbsaradcctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradcctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradcctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradcctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradcctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradcctrlFieldSaradcstartforceShift = 0
	RegisterApbsaradcctrlFieldSaradcstartforceMask  = 0x1
)

func (r *RegisterApbsaradcctrlType) GetSaradcstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcstartforceMask) != 0
}

func (r *RegisterApbsaradcctrlType) SetSaradcstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcstartforceMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcstartShift = 1
	RegisterApbsaradcctrlFieldSaradcstartMask  = 0x2
)

func (r *RegisterApbsaradcctrlType) GetSaradcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcstartMask) != 0
}

func (r *RegisterApbsaradcctrlType) SetSaradcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcstartMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcsar2muxShift = 2
	RegisterApbsaradcctrlFieldSaradcsar2muxMask  = 0x4
)

// GetSaradcsar2mux 1: SAR ADC2 is controlled by DIG ADC2 CTRL 0: SAR ADC2 is controlled by PWDET CTRL
func (r *RegisterApbsaradcctrlType) GetSaradcsar2mux() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsar2muxMask) != 0
}

// SetSaradcsar2mux 1: SAR ADC2 is controlled by DIG ADC2 CTRL 0: SAR ADC2 is controlled by PWDET CTRL
func (r *RegisterApbsaradcctrlType) SetSaradcsar2mux(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcsar2muxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsar2muxMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcworkmodeShift = 3
	RegisterApbsaradcctrlFieldSaradcworkmodeMask  = 0x18
)

// GetSaradcworkmode 0: single mode 1: double mode 2: alternate mode
func (r *RegisterApbsaradcctrlType) GetSaradcworkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcworkmodeMask) >> RegisterApbsaradcctrlFieldSaradcworkmodeShift)
}

// SetSaradcworkmode 0: single mode 1: double mode 2: alternate mode
func (r *RegisterApbsaradcctrlType) SetSaradcworkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcworkmodeMask)|(uint32(value)<<RegisterApbsaradcctrlFieldSaradcworkmodeShift))
}

const (
	RegisterApbsaradcctrlFieldSaradcsarselShift = 5
	RegisterApbsaradcctrlFieldSaradcsarselMask  = 0x20
)

// GetSaradcsarsel 0: SAR1 1: SAR2 only work for single SAR mode
func (r *RegisterApbsaradcctrlType) GetSaradcsarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsarselMask) != 0
}

// SetSaradcsarsel 0: SAR1 1: SAR2 only work for single SAR mode
func (r *RegisterApbsaradcctrlType) SetSaradcsarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcsarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsarselMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcsarclkgatedShift = 6
	RegisterApbsaradcctrlFieldSaradcsarclkgatedMask  = 0x40
)

func (r *RegisterApbsaradcctrlType) GetSaradcsarclkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsarclkgatedMask) != 0
}

func (r *RegisterApbsaradcctrlType) SetSaradcsarclkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcsarclkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsarclkgatedMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcsarclkdivShift = 7
	RegisterApbsaradcctrlFieldSaradcsarclkdivMask  = 0x7f80
)

// GetSaradcsarclkdiv SAR clock divider
func (r *RegisterApbsaradcctrlType) GetSaradcsarclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsarclkdivMask) >> RegisterApbsaradcctrlFieldSaradcsarclkdivShift)
}

// SetSaradcsarclkdiv SAR clock divider
func (r *RegisterApbsaradcctrlType) SetSaradcsarclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsarclkdivMask)|(uint32(value)<<RegisterApbsaradcctrlFieldSaradcsarclkdivShift))
}

const (
	RegisterApbsaradcctrlFieldSaradcsar1pattlenShift = 15
	RegisterApbsaradcctrlFieldSaradcsar1pattlenMask  = 0x78000
)

// GetSaradcsar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterApbsaradcctrlType) GetSaradcsar1pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsar1pattlenMask) >> RegisterApbsaradcctrlFieldSaradcsar1pattlenShift)
}

// SetSaradcsar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterApbsaradcctrlType) SetSaradcsar1pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsar1pattlenMask)|(uint32(value)<<RegisterApbsaradcctrlFieldSaradcsar1pattlenShift))
}

const (
	RegisterApbsaradcctrlFieldSaradcsar2pattlenShift = 19
	RegisterApbsaradcctrlFieldSaradcsar2pattlenMask  = 0x780000
)

// GetSaradcsar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterApbsaradcctrlType) GetSaradcsar2pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsar2pattlenMask) >> RegisterApbsaradcctrlFieldSaradcsar2pattlenShift)
}

// SetSaradcsar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterApbsaradcctrlType) SetSaradcsar2pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsar2pattlenMask)|(uint32(value)<<RegisterApbsaradcctrlFieldSaradcsar2pattlenShift))
}

const (
	RegisterApbsaradcctrlFieldSaradcsar1pattpclearShift = 23
	RegisterApbsaradcctrlFieldSaradcsar1pattpclearMask  = 0x800000
)

// GetSaradcsar1pattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterApbsaradcctrlType) GetSaradcsar1pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsar1pattpclearMask) != 0
}

// SetSaradcsar1pattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterApbsaradcctrlType) SetSaradcsar1pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcsar1pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsar1pattpclearMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcsar2pattpclearShift = 24
	RegisterApbsaradcctrlFieldSaradcsar2pattpclearMask  = 0x1000000
)

// GetSaradcsar2pattpclear clear the pointer of pattern table for DIG ADC2 CTRL
func (r *RegisterApbsaradcctrlType) GetSaradcsar2pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcsar2pattpclearMask) != 0
}

// SetSaradcsar2pattpclear clear the pointer of pattern table for DIG ADC2 CTRL
func (r *RegisterApbsaradcctrlType) SetSaradcsar2pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcsar2pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcsar2pattpclearMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcdatasarselShift = 25
	RegisterApbsaradcctrlFieldSaradcdatasarselMask  = 0x2000000
)

// GetSaradcdatasarsel 1: sar_sel will be coded by the MSB of the 16-bit output data in this case the resolution should not be larger than 11 bits.
func (r *RegisterApbsaradcctrlType) GetSaradcdatasarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcdatasarselMask) != 0
}

// SetSaradcdatasarsel 1: sar_sel will be coded by the MSB of the 16-bit output data in this case the resolution should not be larger than 11 bits.
func (r *RegisterApbsaradcctrlType) SetSaradcdatasarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcdatasarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcdatasarselMask)
	}
}

const (
	RegisterApbsaradcctrlFieldSaradcdatatoi2sShift = 26
	RegisterApbsaradcctrlFieldSaradcdatatoi2sMask  = 0x4000000
)

// GetSaradcdatatoi2s 1: I2S input data is from SAR ADC (for DMA) 0: I2S input data is from GPIO matrix
func (r *RegisterApbsaradcctrlType) GetSaradcdatatoi2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrlFieldSaradcdatatoi2sMask) != 0
}

// SetSaradcdatatoi2s 1: I2S input data is from SAR ADC (for DMA) 0: I2S input data is from GPIO matrix
func (r *RegisterApbsaradcctrlType) SetSaradcdatatoi2s(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrlFieldSaradcdatatoi2sMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrlFieldSaradcdatatoi2sMask)
	}
}

type RegisterApbsaradcctrl2Type uint32

func (r *RegisterApbsaradcctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradcctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradcctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradcctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradcctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradcctrl2FieldSaradcmeasnumlimitShift = 0
	RegisterApbsaradcctrl2FieldSaradcmeasnumlimitMask  = 0x1
)

func (r *RegisterApbsaradcctrl2Type) GetSaradcmeasnumlimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrl2FieldSaradcmeasnumlimitMask) != 0
}

func (r *RegisterApbsaradcctrl2Type) SetSaradcmeasnumlimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrl2FieldSaradcmeasnumlimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrl2FieldSaradcmeasnumlimitMask)
	}
}

const (
	RegisterApbsaradcctrl2FieldSaradcmaxmeasnumShift = 1
	RegisterApbsaradcctrl2FieldSaradcmaxmeasnumMask  = 0x1fe
)

// GetSaradcmaxmeasnum max conversion number
func (r *RegisterApbsaradcctrl2Type) GetSaradcmaxmeasnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrl2FieldSaradcmaxmeasnumMask) >> RegisterApbsaradcctrl2FieldSaradcmaxmeasnumShift)
}

// SetSaradcmaxmeasnum max conversion number
func (r *RegisterApbsaradcctrl2Type) SetSaradcmaxmeasnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrl2FieldSaradcmaxmeasnumMask)|(uint32(value)<<RegisterApbsaradcctrl2FieldSaradcmaxmeasnumShift))
}

const (
	RegisterApbsaradcctrl2FieldSaradcsar1invShift = 9
	RegisterApbsaradcctrl2FieldSaradcsar1invMask  = 0x200
)

// GetSaradcsar1inv 1: data to DIG ADC1 CTRL is inverted otherwise not
func (r *RegisterApbsaradcctrl2Type) GetSaradcsar1inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrl2FieldSaradcsar1invMask) != 0
}

// SetSaradcsar1inv 1: data to DIG ADC1 CTRL is inverted otherwise not
func (r *RegisterApbsaradcctrl2Type) SetSaradcsar1inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrl2FieldSaradcsar1invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrl2FieldSaradcsar1invMask)
	}
}

const (
	RegisterApbsaradcctrl2FieldSaradcsar2invShift = 10
	RegisterApbsaradcctrl2FieldSaradcsar2invMask  = 0x400
)

// GetSaradcsar2inv 1: data to DIG ADC2 CTRL is inverted otherwise not
func (r *RegisterApbsaradcctrl2Type) GetSaradcsar2inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcctrl2FieldSaradcsar2invMask) != 0
}

// SetSaradcsar2inv 1: data to DIG ADC2 CTRL is inverted otherwise not
func (r *RegisterApbsaradcctrl2Type) SetSaradcsar2inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbsaradcctrl2FieldSaradcsar2invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcctrl2FieldSaradcsar2invMask)
	}
}

type RegisterApbsaradcfsmType uint32

func (r *RegisterApbsaradcfsmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradcfsmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradcfsmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradcfsmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradcfsmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradcfsmFieldSaradcrstbwaitShift = 0
	RegisterApbsaradcfsmFieldSaradcrstbwaitMask  = 0xff
)

func (r *RegisterApbsaradcfsmType) GetSaradcrstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcfsmFieldSaradcrstbwaitMask) >> RegisterApbsaradcfsmFieldSaradcrstbwaitShift)
}

func (r *RegisterApbsaradcfsmType) SetSaradcrstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcfsmFieldSaradcrstbwaitMask)|(uint32(value)<<RegisterApbsaradcfsmFieldSaradcrstbwaitShift))
}

const (
	RegisterApbsaradcfsmFieldSaradcstandbywaitShift = 8
	RegisterApbsaradcfsmFieldSaradcstandbywaitMask  = 0xff00
)

func (r *RegisterApbsaradcfsmType) GetSaradcstandbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcfsmFieldSaradcstandbywaitMask) >> RegisterApbsaradcfsmFieldSaradcstandbywaitShift)
}

func (r *RegisterApbsaradcfsmType) SetSaradcstandbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcfsmFieldSaradcstandbywaitMask)|(uint32(value)<<RegisterApbsaradcfsmFieldSaradcstandbywaitShift))
}

const (
	RegisterApbsaradcfsmFieldSaradcstartwaitShift = 16
	RegisterApbsaradcfsmFieldSaradcstartwaitMask  = 0xff0000
)

func (r *RegisterApbsaradcfsmType) GetSaradcstartwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcfsmFieldSaradcstartwaitMask) >> RegisterApbsaradcfsmFieldSaradcstartwaitShift)
}

func (r *RegisterApbsaradcfsmType) SetSaradcstartwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcfsmFieldSaradcstartwaitMask)|(uint32(value)<<RegisterApbsaradcfsmFieldSaradcstartwaitShift))
}

const (
	RegisterApbsaradcfsmFieldSaradcsamplecycleShift = 24
	RegisterApbsaradcfsmFieldSaradcsamplecycleMask  = 0xff000000
)

// GetSaradcsamplecycle sample cycles
func (r *RegisterApbsaradcfsmType) GetSaradcsamplecycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcfsmFieldSaradcsamplecycleMask) >> RegisterApbsaradcfsmFieldSaradcsamplecycleShift)
}

// SetSaradcsamplecycle sample cycles
func (r *RegisterApbsaradcfsmType) SetSaradcsamplecycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcfsmFieldSaradcsamplecycleMask)|(uint32(value)<<RegisterApbsaradcfsmFieldSaradcsamplecycleShift))
}

type RegisterApbsaradcsar1patttabType uint32

func (r *RegisterApbsaradcsar1patttabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradcsar1patttabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradcsar1patttabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradcsar1patttabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradcsar1patttabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Shift = 0
	RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Mask  = 0xffffffff
)

// GetSaradcsar1patttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterApbsaradcsar1patttabType) GetSaradcsar1patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Mask) >> RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Shift)
}

// SetSaradcsar1patttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterApbsaradcsar1patttabType) SetSaradcsar1patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Mask)|(uint32(value)<<RegisterApbsaradcsar1patttabFieldSaradcsar1patttab1Shift))
}

type RegisterApbsaradcsar2patttabType uint32

func (r *RegisterApbsaradcsar2patttabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradcsar2patttabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradcsar2patttabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradcsar2patttabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradcsar2patttabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Shift = 0
	RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Mask  = 0xffffffff
)

// GetSaradcsar2patttab1 item 0 ~ 3 for pattern table 2 (each item one byte)
func (r *RegisterApbsaradcsar2patttabType) GetSaradcsar2patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Mask) >> RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Shift)
}

// SetSaradcsar2patttab1 item 0 ~ 3 for pattern table 2 (each item one byte)
func (r *RegisterApbsaradcsar2patttabType) SetSaradcsar2patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Mask)|(uint32(value)<<RegisterApbsaradcsar2patttabFieldSaradcsar2patttab1Shift))
}

type RegisterAplltickconfType uint32

func (r *RegisterAplltickconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAplltickconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAplltickconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAplltickconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAplltickconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAplltickconfFieldApllticknumShift = 0
	RegisterAplltickconfFieldApllticknumMask  = 0xff
)

func (r *RegisterAplltickconfType) GetApllticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAplltickconfFieldApllticknumMask) >> RegisterAplltickconfFieldApllticknumShift)
}

func (r *RegisterAplltickconfType) SetApllticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAplltickconfFieldApllticknumMask)|(uint32(value)<<RegisterAplltickconfFieldApllticknumShift))
}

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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
