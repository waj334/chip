//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package osc32kctrl

import (
	"unsafe"
	"volatile"
)

var (
	Osc32kctrl = (*_osc32kctrl)(unsafe.Pointer(uintptr(0x40001400)))
)

type _osc32kctrl struct {
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	Status    RegisterStatusType
	Rtcctrl   RegisterRtcctrlType
	_         [3]byte
	Xosc32k   RegisterXosc32kType
	Cfdctrl   RegisterCfdctrlType
	Evctrl    RegisterEvctrlType
	_         [4]byte
	Osculp32k RegisterOsculp32kType
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldXosc32krdyShift = 0
	RegisterIntenclrFieldXosc32krdyMask  = 0x1
)

// GetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntenclrType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXosc32krdyMask) != 0
}

// ClearXosc32krdy XOSC32K Ready Interrupt Enable
//
// ClearXosc32krdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXosc32krdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXosc32krdyMask)
}

const (
	RegisterIntenclrFieldXosc32kfailShift = 2
	RegisterIntenclrFieldXosc32kfailMask  = 0x4
)

// GetXosc32kfail XOSC32K Clock Failure Detector Interrupt Enable
func (r *RegisterIntenclrType) GetXosc32kfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXosc32kfailMask) != 0
}

// ClearXosc32kfail XOSC32K Clock Failure Detector Interrupt Enable
//
// ClearXosc32kfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXosc32kfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXosc32kfailMask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldXosc32krdyShift = 0
	RegisterIntensetFieldXosc32krdyMask  = 0x1
)

// GetXosc32krdy XOSC32K Ready Interrupt Enable
func (r *RegisterIntensetType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXosc32krdyMask) != 0
}

// SetXosc32krdy XOSC32K Ready Interrupt Enable
//
// SetXosc32krdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXosc32krdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXosc32krdyMask)
}

const (
	RegisterIntensetFieldXosc32kfailShift = 2
	RegisterIntensetFieldXosc32kfailMask  = 0x4
)

// GetXosc32kfail XOSC32K Clock Failure Detector Interrupt Enable
func (r *RegisterIntensetType) GetXosc32kfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXosc32kfailMask) != 0
}

// SetXosc32kfail XOSC32K Clock Failure Detector Interrupt Enable
//
// SetXosc32kfail sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXosc32kfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXosc32kfailMask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldXosc32krdyShift = 0
	RegisterIntflagFieldXosc32krdyMask  = 0x1
)

// GetXosc32krdy XOSC32K Ready
func (r *RegisterIntflagType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXosc32krdyMask) != 0
}

// ClearXosc32krdy XOSC32K Ready
//
// ClearXosc32krdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXosc32krdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXosc32krdyMask)
}

const (
	RegisterIntflagFieldXosc32kfailShift = 2
	RegisterIntflagFieldXosc32kfailMask  = 0x4
)

// GetXosc32kfail XOSC32K Clock Failure Detector
func (r *RegisterIntflagType) GetXosc32kfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXosc32kfailMask) != 0
}

// ClearXosc32kfail XOSC32K Clock Failure Detector
//
// ClearXosc32kfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXosc32kfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXosc32kfailMask)
}

// RegisterStatusType Power and Clocks Status
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldXosc32krdyShift = 0
	RegisterStatusFieldXosc32krdyMask  = 0x1
)

// GetXosc32krdy XOSC32K Ready
func (r *RegisterStatusType) GetXosc32krdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXosc32krdyMask) != 0
}

const (
	RegisterStatusFieldXosc32kfailShift = 2
	RegisterStatusFieldXosc32kfailMask  = 0x4
)

// GetXosc32kfail XOSC32K Clock Failure Detector
func (r *RegisterStatusType) GetXosc32kfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXosc32kfailMask) != 0
}

const (
	RegisterStatusFieldXosc32kswShift = 3
	RegisterStatusFieldXosc32kswMask  = 0x8
)

// GetXosc32ksw XOSC32K Clock switch
func (r *RegisterStatusType) GetXosc32ksw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXosc32kswMask) != 0
}

// RegisterRtcctrlType RTC Clock Selection
type RegisterRtcctrlType uint8

func (r *RegisterRtcctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterRtcctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterRtcctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterRtcctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterRtcctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterRtcctrlFieldRtcselEnumType uint8

const (
	// RegisterRtcctrlFieldRtcselEnumUlp1k 1.024kHz from 32kHz internal ULP oscillator
	RegisterRtcctrlFieldRtcselEnumUlp1k RegisterRtcctrlFieldRtcselEnumType = 0x0

	// RegisterRtcctrlFieldRtcselEnumUlp32k 32.768kHz from 32kHz internal ULP oscillator
	RegisterRtcctrlFieldRtcselEnumUlp32k RegisterRtcctrlFieldRtcselEnumType = 0x1

	// RegisterRtcctrlFieldRtcselEnumXosc1k 1.024kHz from 32.768kHz internal oscillator
	RegisterRtcctrlFieldRtcselEnumXosc1k RegisterRtcctrlFieldRtcselEnumType = 0x4

	// RegisterRtcctrlFieldRtcselEnumXosc32k 32.768kHz from 32.768kHz external crystal oscillator
	RegisterRtcctrlFieldRtcselEnumXosc32k RegisterRtcctrlFieldRtcselEnumType = 0x5

	RegisterRtcctrlFieldRtcselShift = 0
	RegisterRtcctrlFieldRtcselMask  = 0x7
)

// GetRtcsel RTC Clock Selection
func (r *RegisterRtcctrlType) GetRtcsel() RegisterRtcctrlFieldRtcselEnumType {
	return RegisterRtcctrlFieldRtcselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterRtcctrlFieldRtcselMask) >> RegisterRtcctrlFieldRtcselShift)
}

// SetRtcsel RTC Clock Selection
func (r *RegisterRtcctrlType) SetRtcsel(value RegisterRtcctrlFieldRtcselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterRtcctrlFieldRtcselMask)|(uint8(value)<<RegisterRtcctrlFieldRtcselShift))
}

// RegisterXosc32kType 32kHz External Crystal Oscillator (XOSC32K) Control
type RegisterXosc32kType uint16

func (r *RegisterXosc32kType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterXosc32kType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterXosc32kType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterXosc32kType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterXosc32kType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterXosc32kFieldEnableShift = 1
	RegisterXosc32kFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterXosc32kType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterXosc32kType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEnableMask)
	}
}

const (
	RegisterXosc32kFieldXtalenShift = 2
	RegisterXosc32kFieldXtalenMask  = 0x4
)

// GetXtalen Crystal Oscillator Enable
func (r *RegisterXosc32kType) GetXtalen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldXtalenMask) != 0
}

// SetXtalen Crystal Oscillator Enable
func (r *RegisterXosc32kType) SetXtalen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldXtalenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldXtalenMask)
	}
}

const (
	RegisterXosc32kFieldEn32kShift = 3
	RegisterXosc32kFieldEn32kMask  = 0x8
)

// GetEn32k 32kHz Output Enable
func (r *RegisterXosc32kType) GetEn32k() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEn32kMask) != 0
}

// SetEn32k 32kHz Output Enable
func (r *RegisterXosc32kType) SetEn32k(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEn32kMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEn32kMask)
	}
}

const (
	RegisterXosc32kFieldEn1kShift = 4
	RegisterXosc32kFieldEn1kMask  = 0x10
)

// GetEn1k 1kHz Output Enable
func (r *RegisterXosc32kType) GetEn1k() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldEn1kMask) != 0
}

// SetEn1k 1kHz Output Enable
func (r *RegisterXosc32kType) SetEn1k(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldEn1kMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldEn1kMask)
	}
}

const (
	RegisterXosc32kFieldRunstdbyShift = 6
	RegisterXosc32kFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterXosc32kType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterXosc32kType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldRunstdbyMask)
	}
}

const (
	RegisterXosc32kFieldOndemandShift = 7
	RegisterXosc32kFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterXosc32kType) GetOndemand() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterXosc32kType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldOndemandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldOndemandMask)
	}
}

type RegisterXosc32kFieldStartupEnumType uint8

const (
	// RegisterXosc32kFieldStartupEnumCycle2048 62.6 ms
	RegisterXosc32kFieldStartupEnumCycle2048 RegisterXosc32kFieldStartupEnumType = 0x0

	// RegisterXosc32kFieldStartupEnumCycle4096 125 ms
	RegisterXosc32kFieldStartupEnumCycle4096 RegisterXosc32kFieldStartupEnumType = 0x1

	// RegisterXosc32kFieldStartupEnumCycle16384 500 ms
	RegisterXosc32kFieldStartupEnumCycle16384 RegisterXosc32kFieldStartupEnumType = 0x2

	// RegisterXosc32kFieldStartupEnumCycle32768 1000 ms
	RegisterXosc32kFieldStartupEnumCycle32768 RegisterXosc32kFieldStartupEnumType = 0x3

	// RegisterXosc32kFieldStartupEnumCycle65536 2000 ms
	RegisterXosc32kFieldStartupEnumCycle65536 RegisterXosc32kFieldStartupEnumType = 0x4

	// RegisterXosc32kFieldStartupEnumCycle131072 4000 ms
	RegisterXosc32kFieldStartupEnumCycle131072 RegisterXosc32kFieldStartupEnumType = 0x5

	// RegisterXosc32kFieldStartupEnumCycle262144 8000 ms
	RegisterXosc32kFieldStartupEnumCycle262144 RegisterXosc32kFieldStartupEnumType = 0x6

	RegisterXosc32kFieldStartupShift = 8
	RegisterXosc32kFieldStartupMask  = 0x700
)

// GetStartup Oscillator Start-Up Time
func (r *RegisterXosc32kType) GetStartup() RegisterXosc32kFieldStartupEnumType {
	return RegisterXosc32kFieldStartupEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldStartupMask) >> RegisterXosc32kFieldStartupShift)
}

// SetStartup Oscillator Start-Up Time
func (r *RegisterXosc32kType) SetStartup(value RegisterXosc32kFieldStartupEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldStartupMask)|(uint16(value)<<RegisterXosc32kFieldStartupShift))
}

const (
	RegisterXosc32kFieldWrtlockShift = 12
	RegisterXosc32kFieldWrtlockMask  = 0x1000
)

// GetWrtlock Write Lock
func (r *RegisterXosc32kType) GetWrtlock() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterXosc32kType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterXosc32kFieldWrtlockMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldWrtlockMask)
	}
}

type RegisterXosc32kFieldCgmEnumType uint8

const (
	// RegisterXosc32kFieldCgmEnumXt Standard mode
	RegisterXosc32kFieldCgmEnumXt RegisterXosc32kFieldCgmEnumType = 0x1

	// RegisterXosc32kFieldCgmEnumHs High Speed mode
	RegisterXosc32kFieldCgmEnumHs RegisterXosc32kFieldCgmEnumType = 0x2

	RegisterXosc32kFieldCgmShift = 13
	RegisterXosc32kFieldCgmMask  = 0x6000
)

// GetCgm Control Gain Mode
func (r *RegisterXosc32kType) GetCgm() RegisterXosc32kFieldCgmEnumType {
	return RegisterXosc32kFieldCgmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterXosc32kFieldCgmMask) >> RegisterXosc32kFieldCgmShift)
}

// SetCgm Control Gain Mode
func (r *RegisterXosc32kType) SetCgm(value RegisterXosc32kFieldCgmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterXosc32kFieldCgmMask)|(uint16(value)<<RegisterXosc32kFieldCgmShift))
}

// RegisterCfdctrlType Clock Failure Detector Control
type RegisterCfdctrlType uint8

func (r *RegisterCfdctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCfdctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCfdctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCfdctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCfdctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCfdctrlFieldCfdenShift = 0
	RegisterCfdctrlFieldCfdenMask  = 0x1
)

// GetCfden Clock Failure Detector Enable
func (r *RegisterCfdctrlType) GetCfden() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCfdctrlFieldCfdenMask) != 0
}

// SetCfden Clock Failure Detector Enable
func (r *RegisterCfdctrlType) SetCfden(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCfdctrlFieldCfdenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCfdctrlFieldCfdenMask)
	}
}

const (
	RegisterCfdctrlFieldSwbackShift = 1
	RegisterCfdctrlFieldSwbackMask  = 0x2
)

// GetSwback Clock Switch Back
func (r *RegisterCfdctrlType) GetSwback() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCfdctrlFieldSwbackMask) != 0
}

// SetSwback Clock Switch Back
func (r *RegisterCfdctrlType) SetSwback(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCfdctrlFieldSwbackMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCfdctrlFieldSwbackMask)
	}
}

const (
	RegisterCfdctrlFieldCfdprescShift = 2
	RegisterCfdctrlFieldCfdprescMask  = 0x4
)

// GetCfdpresc Clock Failure Detector Prescaler
func (r *RegisterCfdctrlType) GetCfdpresc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCfdctrlFieldCfdprescMask) != 0
}

// SetCfdpresc Clock Failure Detector Prescaler
func (r *RegisterCfdctrlType) SetCfdpresc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCfdctrlFieldCfdprescMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCfdctrlFieldCfdprescMask)
	}
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint8

func (r *RegisterEvctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEvctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldCfdeoShift = 0
	RegisterEvctrlFieldCfdeoMask  = 0x1
)

// GetCfdeo Clock Failure Detector Event Output Enable
func (r *RegisterEvctrlType) GetCfdeo() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldCfdeoMask) != 0
}

// SetCfdeo Clock Failure Detector Event Output Enable
func (r *RegisterEvctrlType) SetCfdeo(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldCfdeoMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldCfdeoMask)
	}
}

// RegisterOsculp32kType 32kHz Ultra Low Power Internal Oscillator (OSCULP32K) Control
type RegisterOsculp32kType uint32

func (r *RegisterOsculp32kType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOsculp32kType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOsculp32kType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOsculp32kType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOsculp32kType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOsculp32kFieldEn32kShift = 1
	RegisterOsculp32kFieldEn32kMask  = 0x2
)

// GetEn32k Enable Out 32k
func (r *RegisterOsculp32kType) GetEn32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsculp32kFieldEn32kMask) != 0
}

// SetEn32k Enable Out 32k
func (r *RegisterOsculp32kType) SetEn32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsculp32kFieldEn32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsculp32kFieldEn32kMask)
	}
}

const (
	RegisterOsculp32kFieldEn1kShift = 2
	RegisterOsculp32kFieldEn1kMask  = 0x4
)

// GetEn1k Enable Out 1k
func (r *RegisterOsculp32kType) GetEn1k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsculp32kFieldEn1kMask) != 0
}

// SetEn1k Enable Out 1k
func (r *RegisterOsculp32kType) SetEn1k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsculp32kFieldEn1kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsculp32kFieldEn1kMask)
	}
}

const (
	RegisterOsculp32kFieldCalibShift = 8
	RegisterOsculp32kFieldCalibMask  = 0x3f00
)

// GetCalib Oscillator Calibration
func (r *RegisterOsculp32kType) GetCalib() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOsculp32kFieldCalibMask) >> RegisterOsculp32kFieldCalibShift)
}

// SetCalib Oscillator Calibration
func (r *RegisterOsculp32kType) SetCalib(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOsculp32kFieldCalibMask)|(uint32(value)<<RegisterOsculp32kFieldCalibShift))
}

const (
	RegisterOsculp32kFieldWrtlockShift = 15
	RegisterOsculp32kFieldWrtlockMask  = 0x8000
)

// GetWrtlock Write Lock
func (r *RegisterOsculp32kType) GetWrtlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOsculp32kFieldWrtlockMask) != 0
}

// SetWrtlock Write Lock
func (r *RegisterOsculp32kType) SetWrtlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOsculp32kFieldWrtlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOsculp32kFieldWrtlockMask)
	}
}
