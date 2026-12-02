//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package mode2

import (
	"unsafe"
	"volatile"
)

var (
	Mode2 = (*_mode2)(unsafe.Pointer(uintptr(0x40002400)))
)

type _mode2 struct {
	Ctrla     RegisterCtrlaType
	Ctrlb     RegisterCtrlbType
	Evctrl    RegisterEvctrlType
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	Dbgctrl   RegisterDbgctrlType
	_         [1]byte
	Syncbusy  RegisterSyncbusyType
	Freqcorr  RegisterFreqcorrType
	_         [3]byte
	Clock     RegisterClockType
	_         [4]byte
	Alarm0    RegisterAlarm0Type
	Mask0     RegisterMask0Type
	_         [3]byte
	Alarm1    RegisterAlarm1Type
	Mask1     RegisterMask1Type
	_         [19]byte
	Gp        [4]RegisterGpType
	_         [16]byte
	Tampctrl  RegisterTampctrlType
	Timestamp RegisterTimestampType
	Tampid    RegisterTampidType
	_         [20]byte
	Bkup      [8]RegisterBkupType
}

// RegisterCtrlaType MODE2 Control A
type RegisterCtrlaType uint16

func (r *RegisterCtrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrlaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrlaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
func (r *RegisterCtrlaType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldSwrstMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldSwrstMask)
	}
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldEnableMask)
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumCount32 Mode 0: 32-bit Counter
	RegisterCtrlaFieldModeEnumCount32 RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumCount16 Mode 1: 16-bit Counter
	RegisterCtrlaFieldModeEnumCount16 RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumClock Mode 2: Clock/Calendar
	RegisterCtrlaFieldModeEnumClock RegisterCtrlaFieldModeEnumType = 0x2

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0xc
)

// GetMode Operating Mode
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operating Mode
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldModeMask)|(uint16(value)<<RegisterCtrlaFieldModeShift))
}

const (
	RegisterCtrlaFieldClkrepShift = 6
	RegisterCtrlaFieldClkrepMask  = 0x40
)

// GetClkrep Clock Representation
func (r *RegisterCtrlaType) GetClkrep() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldClkrepMask) != 0
}

// SetClkrep Clock Representation
func (r *RegisterCtrlaType) SetClkrep(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldClkrepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldClkrepMask)
	}
}

const (
	RegisterCtrlaFieldMatchclrShift = 7
	RegisterCtrlaFieldMatchclrMask  = 0x80
)

// GetMatchclr Clear on Match
func (r *RegisterCtrlaType) GetMatchclr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldMatchclrMask) != 0
}

// SetMatchclr Clear on Match
func (r *RegisterCtrlaType) SetMatchclr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldMatchclrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldMatchclrMask)
	}
}

type RegisterCtrlaFieldPrescalerEnumType uint8

const (
	// RegisterCtrlaFieldPrescalerEnumOff CLK_RTC_CNT = GCLK_RTC/1
	RegisterCtrlaFieldPrescalerEnumOff RegisterCtrlaFieldPrescalerEnumType = 0x0

	// RegisterCtrlaFieldPrescalerEnumDiv1 CLK_RTC_CNT = GCLK_RTC/1
	RegisterCtrlaFieldPrescalerEnumDiv1 RegisterCtrlaFieldPrescalerEnumType = 0x1

	// RegisterCtrlaFieldPrescalerEnumDiv2 CLK_RTC_CNT = GCLK_RTC/2
	RegisterCtrlaFieldPrescalerEnumDiv2 RegisterCtrlaFieldPrescalerEnumType = 0x2

	// RegisterCtrlaFieldPrescalerEnumDiv4 CLK_RTC_CNT = GCLK_RTC/4
	RegisterCtrlaFieldPrescalerEnumDiv4 RegisterCtrlaFieldPrescalerEnumType = 0x3

	// RegisterCtrlaFieldPrescalerEnumDiv8 CLK_RTC_CNT = GCLK_RTC/8
	RegisterCtrlaFieldPrescalerEnumDiv8 RegisterCtrlaFieldPrescalerEnumType = 0x4

	// RegisterCtrlaFieldPrescalerEnumDiv16 CLK_RTC_CNT = GCLK_RTC/16
	RegisterCtrlaFieldPrescalerEnumDiv16 RegisterCtrlaFieldPrescalerEnumType = 0x5

	// RegisterCtrlaFieldPrescalerEnumDiv32 CLK_RTC_CNT = GCLK_RTC/32
	RegisterCtrlaFieldPrescalerEnumDiv32 RegisterCtrlaFieldPrescalerEnumType = 0x6

	// RegisterCtrlaFieldPrescalerEnumDiv64 CLK_RTC_CNT = GCLK_RTC/64
	RegisterCtrlaFieldPrescalerEnumDiv64 RegisterCtrlaFieldPrescalerEnumType = 0x7

	// RegisterCtrlaFieldPrescalerEnumDiv128 CLK_RTC_CNT = GCLK_RTC/128
	RegisterCtrlaFieldPrescalerEnumDiv128 RegisterCtrlaFieldPrescalerEnumType = 0x8

	// RegisterCtrlaFieldPrescalerEnumDiv256 CLK_RTC_CNT = GCLK_RTC/256
	RegisterCtrlaFieldPrescalerEnumDiv256 RegisterCtrlaFieldPrescalerEnumType = 0x9

	// RegisterCtrlaFieldPrescalerEnumDiv512 CLK_RTC_CNT = GCLK_RTC/512
	RegisterCtrlaFieldPrescalerEnumDiv512 RegisterCtrlaFieldPrescalerEnumType = 0xa

	// RegisterCtrlaFieldPrescalerEnumDiv1024 CLK_RTC_CNT = GCLK_RTC/1024
	RegisterCtrlaFieldPrescalerEnumDiv1024 RegisterCtrlaFieldPrescalerEnumType = 0xb

	RegisterCtrlaFieldPrescalerShift = 8
	RegisterCtrlaFieldPrescalerMask  = 0xf00
)

// GetPrescaler Prescaler
func (r *RegisterCtrlaType) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldPrescalerMask)|(uint16(value)<<RegisterCtrlaFieldPrescalerShift))
}

const (
	RegisterCtrlaFieldBktrstShift = 13
	RegisterCtrlaFieldBktrstMask  = 0x2000
)

// GetBktrst BKUP Registers Reset On Tamper Enable
func (r *RegisterCtrlaType) GetBktrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldBktrstMask) != 0
}

// SetBktrst BKUP Registers Reset On Tamper Enable
func (r *RegisterCtrlaType) SetBktrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldBktrstMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldBktrstMask)
	}
}

const (
	RegisterCtrlaFieldGptrstShift = 14
	RegisterCtrlaFieldGptrstMask  = 0x4000
)

// GetGptrst GP Registers Reset On Tamper Enable
func (r *RegisterCtrlaType) GetGptrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldGptrstMask) != 0
}

// SetGptrst GP Registers Reset On Tamper Enable
func (r *RegisterCtrlaType) SetGptrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldGptrstMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldGptrstMask)
	}
}

const (
	RegisterCtrlaFieldClocksyncShift = 15
	RegisterCtrlaFieldClocksyncMask  = 0x8000
)

// GetClocksync Clock Read Synchronization Enable
func (r *RegisterCtrlaType) GetClocksync() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldClocksyncMask) != 0
}

// SetClocksync Clock Read Synchronization Enable
func (r *RegisterCtrlaType) SetClocksync(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldClocksyncMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldClocksyncMask)
	}
}

// RegisterCtrlbType MODE2 Control B
type RegisterCtrlbType uint16

func (r *RegisterCtrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbFieldGp0enShift = 0
	RegisterCtrlbFieldGp0enMask  = 0x1
)

// GetGp0en General Purpose 0 Enable
func (r *RegisterCtrlbType) GetGp0en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldGp0enMask) != 0
}

// SetGp0en General Purpose 0 Enable
func (r *RegisterCtrlbType) SetGp0en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldGp0enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldGp0enMask)
	}
}

const (
	RegisterCtrlbFieldGp2enShift = 1
	RegisterCtrlbFieldGp2enMask  = 0x2
)

// GetGp2en General Purpose 2 Enable
func (r *RegisterCtrlbType) GetGp2en() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldGp2enMask) != 0
}

// SetGp2en General Purpose 2 Enable
func (r *RegisterCtrlbType) SetGp2en(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldGp2enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldGp2enMask)
	}
}

const (
	RegisterCtrlbFieldDebmajShift = 4
	RegisterCtrlbFieldDebmajMask  = 0x10
)

// GetDebmaj Debouncer Majority Enable
func (r *RegisterCtrlbType) GetDebmaj() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebmajMask) != 0
}

// SetDebmaj Debouncer Majority Enable
func (r *RegisterCtrlbType) SetDebmaj(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDebmajMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebmajMask)
	}
}

const (
	RegisterCtrlbFieldDebasyncShift = 5
	RegisterCtrlbFieldDebasyncMask  = 0x20
)

// GetDebasync Debouncer Asynchronous Enable
func (r *RegisterCtrlbType) GetDebasync() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebasyncMask) != 0
}

// SetDebasync Debouncer Asynchronous Enable
func (r *RegisterCtrlbType) SetDebasync(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDebasyncMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebasyncMask)
	}
}

const (
	RegisterCtrlbFieldRtcoutShift = 6
	RegisterCtrlbFieldRtcoutMask  = 0x40
)

// GetRtcout RTC Output Enable
func (r *RegisterCtrlbType) GetRtcout() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldRtcoutMask) != 0
}

// SetRtcout RTC Output Enable
func (r *RegisterCtrlbType) SetRtcout(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldRtcoutMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldRtcoutMask)
	}
}

const (
	RegisterCtrlbFieldDmaenShift = 7
	RegisterCtrlbFieldDmaenMask  = 0x80
)

// GetDmaen DMA Enable
func (r *RegisterCtrlbType) GetDmaen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDmaenMask) != 0
}

// SetDmaen DMA Enable
func (r *RegisterCtrlbType) SetDmaen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDmaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDmaenMask)
	}
}

type RegisterCtrlbFieldDebfEnumType uint8

const (
	// RegisterCtrlbFieldDebfEnumDiv2 CLK_RTC_DEB = CLK_RTC/2
	RegisterCtrlbFieldDebfEnumDiv2 RegisterCtrlbFieldDebfEnumType = 0x0

	// RegisterCtrlbFieldDebfEnumDiv4 CLK_RTC_DEB = CLK_RTC/4
	RegisterCtrlbFieldDebfEnumDiv4 RegisterCtrlbFieldDebfEnumType = 0x1

	// RegisterCtrlbFieldDebfEnumDiv8 CLK_RTC_DEB = CLK_RTC/8
	RegisterCtrlbFieldDebfEnumDiv8 RegisterCtrlbFieldDebfEnumType = 0x2

	// RegisterCtrlbFieldDebfEnumDiv16 CLK_RTC_DEB = CLK_RTC/16
	RegisterCtrlbFieldDebfEnumDiv16 RegisterCtrlbFieldDebfEnumType = 0x3

	// RegisterCtrlbFieldDebfEnumDiv32 CLK_RTC_DEB = CLK_RTC/32
	RegisterCtrlbFieldDebfEnumDiv32 RegisterCtrlbFieldDebfEnumType = 0x4

	// RegisterCtrlbFieldDebfEnumDiv64 CLK_RTC_DEB = CLK_RTC/64
	RegisterCtrlbFieldDebfEnumDiv64 RegisterCtrlbFieldDebfEnumType = 0x5

	// RegisterCtrlbFieldDebfEnumDiv128 CLK_RTC_DEB = CLK_RTC/128
	RegisterCtrlbFieldDebfEnumDiv128 RegisterCtrlbFieldDebfEnumType = 0x6

	// RegisterCtrlbFieldDebfEnumDiv256 CLK_RTC_DEB = CLK_RTC/256
	RegisterCtrlbFieldDebfEnumDiv256 RegisterCtrlbFieldDebfEnumType = 0x7

	RegisterCtrlbFieldDebfShift = 8
	RegisterCtrlbFieldDebfMask  = 0x700
)

// GetDebf Debounce Freqnuency
func (r *RegisterCtrlbType) GetDebf() RegisterCtrlbFieldDebfEnumType {
	return RegisterCtrlbFieldDebfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDebfMask) >> RegisterCtrlbFieldDebfShift)
}

// SetDebf Debounce Freqnuency
func (r *RegisterCtrlbType) SetDebf(value RegisterCtrlbFieldDebfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDebfMask)|(uint16(value)<<RegisterCtrlbFieldDebfShift))
}

type RegisterCtrlbFieldActfEnumType uint8

const (
	// RegisterCtrlbFieldActfEnumDiv2 CLK_RTC_OUT = CLK_RTC/2
	RegisterCtrlbFieldActfEnumDiv2 RegisterCtrlbFieldActfEnumType = 0x0

	// RegisterCtrlbFieldActfEnumDiv4 CLK_RTC_OUT = CLK_RTC/4
	RegisterCtrlbFieldActfEnumDiv4 RegisterCtrlbFieldActfEnumType = 0x1

	// RegisterCtrlbFieldActfEnumDiv8 CLK_RTC_OUT = CLK_RTC/8
	RegisterCtrlbFieldActfEnumDiv8 RegisterCtrlbFieldActfEnumType = 0x2

	// RegisterCtrlbFieldActfEnumDiv16 CLK_RTC_OUT = CLK_RTC/16
	RegisterCtrlbFieldActfEnumDiv16 RegisterCtrlbFieldActfEnumType = 0x3

	// RegisterCtrlbFieldActfEnumDiv32 CLK_RTC_OUT = CLK_RTC/32
	RegisterCtrlbFieldActfEnumDiv32 RegisterCtrlbFieldActfEnumType = 0x4

	// RegisterCtrlbFieldActfEnumDiv64 CLK_RTC_OUT = CLK_RTC/64
	RegisterCtrlbFieldActfEnumDiv64 RegisterCtrlbFieldActfEnumType = 0x5

	// RegisterCtrlbFieldActfEnumDiv128 CLK_RTC_OUT = CLK_RTC/128
	RegisterCtrlbFieldActfEnumDiv128 RegisterCtrlbFieldActfEnumType = 0x6

	// RegisterCtrlbFieldActfEnumDiv256 CLK_RTC_OUT = CLK_RTC/256
	RegisterCtrlbFieldActfEnumDiv256 RegisterCtrlbFieldActfEnumType = 0x7

	RegisterCtrlbFieldActfShift = 12
	RegisterCtrlbFieldActfMask  = 0x7000
)

// GetActf Active Layer Freqnuency
func (r *RegisterCtrlbType) GetActf() RegisterCtrlbFieldActfEnumType {
	return RegisterCtrlbFieldActfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldActfMask) >> RegisterCtrlbFieldActfShift)
}

// SetActf Active Layer Freqnuency
func (r *RegisterCtrlbType) SetActf(value RegisterCtrlbFieldActfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldActfMask)|(uint16(value)<<RegisterCtrlbFieldActfShift))
}

// RegisterEvctrlType MODE2 Event Control
type RegisterEvctrlType uint32

func (r *RegisterEvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldPereo0Shift = 0
	RegisterEvctrlFieldPereo0Mask  = 0x1
)

// GetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) GetPereo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo0Mask) != 0
}

// SetPereo0 Periodic Interval 0 Event Output Enable
func (r *RegisterEvctrlType) SetPereo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo0Mask)
	}
}

const (
	RegisterEvctrlFieldPereo1Shift = 1
	RegisterEvctrlFieldPereo1Mask  = 0x2
)

// GetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) GetPereo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo1Mask) != 0
}

// SetPereo1 Periodic Interval 1 Event Output Enable
func (r *RegisterEvctrlType) SetPereo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo1Mask)
	}
}

const (
	RegisterEvctrlFieldPereo2Shift = 2
	RegisterEvctrlFieldPereo2Mask  = 0x4
)

// GetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) GetPereo2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo2Mask) != 0
}

// SetPereo2 Periodic Interval 2 Event Output Enable
func (r *RegisterEvctrlType) SetPereo2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo2Mask)
	}
}

const (
	RegisterEvctrlFieldPereo3Shift = 3
	RegisterEvctrlFieldPereo3Mask  = 0x8
)

// GetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) GetPereo3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo3Mask) != 0
}

// SetPereo3 Periodic Interval 3 Event Output Enable
func (r *RegisterEvctrlType) SetPereo3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo3Mask)
	}
}

const (
	RegisterEvctrlFieldPereo4Shift = 4
	RegisterEvctrlFieldPereo4Mask  = 0x10
)

// GetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) GetPereo4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo4Mask) != 0
}

// SetPereo4 Periodic Interval 4 Event Output Enable
func (r *RegisterEvctrlType) SetPereo4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo4Mask)
	}
}

const (
	RegisterEvctrlFieldPereo5Shift = 5
	RegisterEvctrlFieldPereo5Mask  = 0x20
)

// GetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) GetPereo5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo5Mask) != 0
}

// SetPereo5 Periodic Interval 5 Event Output Enable
func (r *RegisterEvctrlType) SetPereo5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo5Mask)
	}
}

const (
	RegisterEvctrlFieldPereo6Shift = 6
	RegisterEvctrlFieldPereo6Mask  = 0x40
)

// GetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) GetPereo6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo6Mask) != 0
}

// SetPereo6 Periodic Interval 6 Event Output Enable
func (r *RegisterEvctrlType) SetPereo6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo6Mask)
	}
}

const (
	RegisterEvctrlFieldPereo7Shift = 7
	RegisterEvctrlFieldPereo7Mask  = 0x80
)

// GetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) GetPereo7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPereo7Mask) != 0
}

// SetPereo7 Periodic Interval 7 Event Output Enable
func (r *RegisterEvctrlType) SetPereo7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPereo7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPereo7Mask)
	}
}

const (
	RegisterEvctrlFieldAlarmeo0Shift = 8
	RegisterEvctrlFieldAlarmeo0Mask  = 0x100
)

// GetAlarmeo0 Alarm 0 Event Output Enable
func (r *RegisterEvctrlType) GetAlarmeo0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldAlarmeo0Mask) != 0
}

// SetAlarmeo0 Alarm 0 Event Output Enable
func (r *RegisterEvctrlType) SetAlarmeo0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldAlarmeo0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldAlarmeo0Mask)
	}
}

const (
	RegisterEvctrlFieldAlarmeo1Shift = 9
	RegisterEvctrlFieldAlarmeo1Mask  = 0x200
)

// GetAlarmeo1 Alarm 1 Event Output Enable
func (r *RegisterEvctrlType) GetAlarmeo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldAlarmeo1Mask) != 0
}

// SetAlarmeo1 Alarm 1 Event Output Enable
func (r *RegisterEvctrlType) SetAlarmeo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldAlarmeo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldAlarmeo1Mask)
	}
}

const (
	RegisterEvctrlFieldTampereoShift = 14
	RegisterEvctrlFieldTampereoMask  = 0x4000
)

// GetTampereo Tamper Event Output Enable
func (r *RegisterEvctrlType) GetTampereo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTampereoMask) != 0
}

// SetTampereo Tamper Event Output Enable
func (r *RegisterEvctrlType) SetTampereo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTampereoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTampereoMask)
	}
}

const (
	RegisterEvctrlFieldOvfeoShift = 15
	RegisterEvctrlFieldOvfeoMask  = 0x8000
)

// GetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow Event Output Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldTampeveiShift = 16
	RegisterEvctrlFieldTampeveiMask  = 0x10000
)

// GetTampevei Tamper Event Input Enable
func (r *RegisterEvctrlType) GetTampevei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldTampeveiMask) != 0
}

// SetTampevei Tamper Event Input Enable
func (r *RegisterEvctrlType) SetTampevei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldTampeveiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldTampeveiMask)
	}
}

// RegisterIntenclrType MODE2 Interrupt Enable Clear
type RegisterIntenclrType uint16

func (r *RegisterIntenclrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntenclrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldPer0Shift = 0
	RegisterIntenclrFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0 Interrupt Enable
func (r *RegisterIntenclrType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer0Mask) != 0
}

// SetPer0 Periodic Interval 0 Interrupt Enable
func (r *RegisterIntenclrType) SetPer0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer0Mask)
	}
}

const (
	RegisterIntenclrFieldPer1Shift = 1
	RegisterIntenclrFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1 Interrupt Enable
func (r *RegisterIntenclrType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer1Mask) != 0
}

// SetPer1 Periodic Interval 1 Interrupt Enable
func (r *RegisterIntenclrType) SetPer1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer1Mask)
	}
}

const (
	RegisterIntenclrFieldPer2Shift = 2
	RegisterIntenclrFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2 Interrupt Enable
func (r *RegisterIntenclrType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer2Mask) != 0
}

// SetPer2 Periodic Interval 2 Interrupt Enable
func (r *RegisterIntenclrType) SetPer2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer2Mask)
	}
}

const (
	RegisterIntenclrFieldPer3Shift = 3
	RegisterIntenclrFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3 Interrupt Enable
func (r *RegisterIntenclrType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer3Mask) != 0
}

// SetPer3 Periodic Interval 3 Interrupt Enable
func (r *RegisterIntenclrType) SetPer3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer3Mask)
	}
}

const (
	RegisterIntenclrFieldPer4Shift = 4
	RegisterIntenclrFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4 Interrupt Enable
func (r *RegisterIntenclrType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer4Mask) != 0
}

// SetPer4 Periodic Interval 4 Interrupt Enable
func (r *RegisterIntenclrType) SetPer4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer4Mask)
	}
}

const (
	RegisterIntenclrFieldPer5Shift = 5
	RegisterIntenclrFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5 Interrupt Enable
func (r *RegisterIntenclrType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer5Mask) != 0
}

// SetPer5 Periodic Interval 5 Interrupt Enable
func (r *RegisterIntenclrType) SetPer5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer5Mask)
	}
}

const (
	RegisterIntenclrFieldPer6Shift = 6
	RegisterIntenclrFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6 Interrupt Enable
func (r *RegisterIntenclrType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer6Mask) != 0
}

// SetPer6 Periodic Interval 6 Interrupt Enable
func (r *RegisterIntenclrType) SetPer6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer6Mask)
	}
}

const (
	RegisterIntenclrFieldPer7Shift = 7
	RegisterIntenclrFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7 Interrupt Enable
func (r *RegisterIntenclrType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldPer7Mask) != 0
}

// SetPer7 Periodic Interval 7 Interrupt Enable
func (r *RegisterIntenclrType) SetPer7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldPer7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldPer7Mask)
	}
}

const (
	RegisterIntenclrFieldAlarm0Shift = 8
	RegisterIntenclrFieldAlarm0Mask  = 0x100
)

// GetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntenclrType) GetAlarm0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldAlarm0Mask) != 0
}

// SetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntenclrType) SetAlarm0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldAlarm0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldAlarm0Mask)
	}
}

const (
	RegisterIntenclrFieldAlarm1Shift = 9
	RegisterIntenclrFieldAlarm1Mask  = 0x200
)

// GetAlarm1 Alarm 1 Interrupt Enable
func (r *RegisterIntenclrType) GetAlarm1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldAlarm1Mask) != 0
}

// SetAlarm1 Alarm 1 Interrupt Enable
func (r *RegisterIntenclrType) SetAlarm1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldAlarm1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldAlarm1Mask)
	}
}

const (
	RegisterIntenclrFieldTamperShift = 14
	RegisterIntenclrFieldTamperMask  = 0x4000
)

// GetTamper Tamper Enable
func (r *RegisterIntenclrType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldTamperMask) != 0
}

// SetTamper Tamper Enable
func (r *RegisterIntenclrType) SetTamper(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldTamperMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldTamperMask)
	}
}

const (
	RegisterIntenclrFieldOvfShift = 15
	RegisterIntenclrFieldOvfMask  = 0x8000
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) SetOvf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldOvfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldOvfMask)
	}
}

// RegisterIntensetType MODE2 Interrupt Enable Set
type RegisterIntensetType uint16

func (r *RegisterIntensetType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntensetType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldPer0Shift = 0
	RegisterIntensetFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0 Enable
func (r *RegisterIntensetType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer0Mask) != 0
}

// SetPer0 Periodic Interval 0 Enable
func (r *RegisterIntensetType) SetPer0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer0Mask)
	}
}

const (
	RegisterIntensetFieldPer1Shift = 1
	RegisterIntensetFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1 Enable
func (r *RegisterIntensetType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer1Mask) != 0
}

// SetPer1 Periodic Interval 1 Enable
func (r *RegisterIntensetType) SetPer1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer1Mask)
	}
}

const (
	RegisterIntensetFieldPer2Shift = 2
	RegisterIntensetFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2 Enable
func (r *RegisterIntensetType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer2Mask) != 0
}

// SetPer2 Periodic Interval 2 Enable
func (r *RegisterIntensetType) SetPer2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer2Mask)
	}
}

const (
	RegisterIntensetFieldPer3Shift = 3
	RegisterIntensetFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3 Enable
func (r *RegisterIntensetType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer3Mask) != 0
}

// SetPer3 Periodic Interval 3 Enable
func (r *RegisterIntensetType) SetPer3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer3Mask)
	}
}

const (
	RegisterIntensetFieldPer4Shift = 4
	RegisterIntensetFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4 Enable
func (r *RegisterIntensetType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer4Mask) != 0
}

// SetPer4 Periodic Interval 4 Enable
func (r *RegisterIntensetType) SetPer4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer4Mask)
	}
}

const (
	RegisterIntensetFieldPer5Shift = 5
	RegisterIntensetFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5 Enable
func (r *RegisterIntensetType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer5Mask) != 0
}

// SetPer5 Periodic Interval 5 Enable
func (r *RegisterIntensetType) SetPer5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer5Mask)
	}
}

const (
	RegisterIntensetFieldPer6Shift = 6
	RegisterIntensetFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6 Enable
func (r *RegisterIntensetType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer6Mask) != 0
}

// SetPer6 Periodic Interval 6 Enable
func (r *RegisterIntensetType) SetPer6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer6Mask)
	}
}

const (
	RegisterIntensetFieldPer7Shift = 7
	RegisterIntensetFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7 Enable
func (r *RegisterIntensetType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldPer7Mask) != 0
}

// SetPer7 Periodic Interval 7 Enable
func (r *RegisterIntensetType) SetPer7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldPer7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldPer7Mask)
	}
}

const (
	RegisterIntensetFieldAlarm0Shift = 8
	RegisterIntensetFieldAlarm0Mask  = 0x100
)

// GetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntensetType) GetAlarm0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldAlarm0Mask) != 0
}

// SetAlarm0 Alarm 0 Interrupt Enable
func (r *RegisterIntensetType) SetAlarm0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldAlarm0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldAlarm0Mask)
	}
}

const (
	RegisterIntensetFieldAlarm1Shift = 9
	RegisterIntensetFieldAlarm1Mask  = 0x200
)

// GetAlarm1 Alarm 1 Interrupt Enable
func (r *RegisterIntensetType) GetAlarm1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldAlarm1Mask) != 0
}

// SetAlarm1 Alarm 1 Interrupt Enable
func (r *RegisterIntensetType) SetAlarm1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldAlarm1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldAlarm1Mask)
	}
}

const (
	RegisterIntensetFieldTamperShift = 14
	RegisterIntensetFieldTamperMask  = 0x4000
)

// GetTamper Tamper Enable
func (r *RegisterIntensetType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldTamperMask) != 0
}

// SetTamper Tamper Enable
func (r *RegisterIntensetType) SetTamper(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldTamperMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldTamperMask)
	}
}

const (
	RegisterIntensetFieldOvfShift = 15
	RegisterIntensetFieldOvfMask  = 0x8000
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) SetOvf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldOvfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldOvfMask)
	}
}

// RegisterIntflagType MODE2 Interrupt Flag Status and Clear
type RegisterIntflagType uint16

func (r *RegisterIntflagType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntflagType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldPer0Shift = 0
	RegisterIntflagFieldPer0Mask  = 0x1
)

// GetPer0 Periodic Interval 0
func (r *RegisterIntflagType) GetPer0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer0Mask) != 0
}

// SetPer0 Periodic Interval 0
func (r *RegisterIntflagType) SetPer0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer0Mask)
	}
}

const (
	RegisterIntflagFieldPer1Shift = 1
	RegisterIntflagFieldPer1Mask  = 0x2
)

// GetPer1 Periodic Interval 1
func (r *RegisterIntflagType) GetPer1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer1Mask) != 0
}

// SetPer1 Periodic Interval 1
func (r *RegisterIntflagType) SetPer1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer1Mask)
	}
}

const (
	RegisterIntflagFieldPer2Shift = 2
	RegisterIntflagFieldPer2Mask  = 0x4
)

// GetPer2 Periodic Interval 2
func (r *RegisterIntflagType) GetPer2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer2Mask) != 0
}

// SetPer2 Periodic Interval 2
func (r *RegisterIntflagType) SetPer2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer2Mask)
	}
}

const (
	RegisterIntflagFieldPer3Shift = 3
	RegisterIntflagFieldPer3Mask  = 0x8
)

// GetPer3 Periodic Interval 3
func (r *RegisterIntflagType) GetPer3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer3Mask) != 0
}

// SetPer3 Periodic Interval 3
func (r *RegisterIntflagType) SetPer3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer3Mask)
	}
}

const (
	RegisterIntflagFieldPer4Shift = 4
	RegisterIntflagFieldPer4Mask  = 0x10
)

// GetPer4 Periodic Interval 4
func (r *RegisterIntflagType) GetPer4() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer4Mask) != 0
}

// SetPer4 Periodic Interval 4
func (r *RegisterIntflagType) SetPer4(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer4Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer4Mask)
	}
}

const (
	RegisterIntflagFieldPer5Shift = 5
	RegisterIntflagFieldPer5Mask  = 0x20
)

// GetPer5 Periodic Interval 5
func (r *RegisterIntflagType) GetPer5() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer5Mask) != 0
}

// SetPer5 Periodic Interval 5
func (r *RegisterIntflagType) SetPer5(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer5Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer5Mask)
	}
}

const (
	RegisterIntflagFieldPer6Shift = 6
	RegisterIntflagFieldPer6Mask  = 0x40
)

// GetPer6 Periodic Interval 6
func (r *RegisterIntflagType) GetPer6() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer6Mask) != 0
}

// SetPer6 Periodic Interval 6
func (r *RegisterIntflagType) SetPer6(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer6Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer6Mask)
	}
}

const (
	RegisterIntflagFieldPer7Shift = 7
	RegisterIntflagFieldPer7Mask  = 0x80
)

// GetPer7 Periodic Interval 7
func (r *RegisterIntflagType) GetPer7() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldPer7Mask) != 0
}

// SetPer7 Periodic Interval 7
func (r *RegisterIntflagType) SetPer7(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldPer7Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldPer7Mask)
	}
}

const (
	RegisterIntflagFieldAlarm0Shift = 8
	RegisterIntflagFieldAlarm0Mask  = 0x100
)

// GetAlarm0 Alarm 0
func (r *RegisterIntflagType) GetAlarm0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldAlarm0Mask) != 0
}

// SetAlarm0 Alarm 0
func (r *RegisterIntflagType) SetAlarm0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldAlarm0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldAlarm0Mask)
	}
}

const (
	RegisterIntflagFieldAlarm1Shift = 9
	RegisterIntflagFieldAlarm1Mask  = 0x200
)

// GetAlarm1 Alarm 1
func (r *RegisterIntflagType) GetAlarm1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldAlarm1Mask) != 0
}

// SetAlarm1 Alarm 1
func (r *RegisterIntflagType) SetAlarm1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldAlarm1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldAlarm1Mask)
	}
}

const (
	RegisterIntflagFieldTamperShift = 14
	RegisterIntflagFieldTamperMask  = 0x4000
)

// GetTamper Tamper
func (r *RegisterIntflagType) GetTamper() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldTamperMask) != 0
}

// SetTamper Tamper
func (r *RegisterIntflagType) SetTamper(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldTamperMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldTamperMask)
	}
}

const (
	RegisterIntflagFieldOvfShift = 15
	RegisterIntflagFieldOvfMask  = 0x8000
)

// GetOvf Overflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// SetOvf Overflow
func (r *RegisterIntflagType) SetOvf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldOvfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldOvfMask)
	}
}

// RegisterDbgctrlType Debug Control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Run During Debug
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Run During Debug
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterSyncbusyType MODE2 Synchronization Busy Status
type RegisterSyncbusyType uint32

func (r *RegisterSyncbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSyncbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset Bit Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Bit Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldFreqcorrShift = 2
	RegisterSyncbusyFieldFreqcorrMask  = 0x4
)

// GetFreqcorr FREQCORR Register Busy
func (r *RegisterSyncbusyType) GetFreqcorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldFreqcorrMask) != 0
}

const (
	RegisterSyncbusyFieldClockShift = 3
	RegisterSyncbusyFieldClockMask  = 0x8
)

// GetClock CLOCK Register Busy
func (r *RegisterSyncbusyType) GetClock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldClockMask) != 0
}

const (
	RegisterSyncbusyFieldAlarm0Shift = 5
	RegisterSyncbusyFieldAlarm0Mask  = 0x20
)

// GetAlarm0 ALARM 0 Register Busy
func (r *RegisterSyncbusyType) GetAlarm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldAlarm0Mask) != 0
}

const (
	RegisterSyncbusyFieldAlarm1Shift = 6
	RegisterSyncbusyFieldAlarm1Mask  = 0x40
)

// GetAlarm1 ALARM 1 Register Busy
func (r *RegisterSyncbusyType) GetAlarm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldAlarm1Mask) != 0
}

const (
	RegisterSyncbusyFieldMask0Shift = 11
	RegisterSyncbusyFieldMask0Mask  = 0x800
)

// GetMask0 MASK 0 Register Busy
func (r *RegisterSyncbusyType) GetMask0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldMask0Mask) != 0
}

const (
	RegisterSyncbusyFieldMask1Shift = 12
	RegisterSyncbusyFieldMask1Mask  = 0x1000
)

// GetMask1 MASK 1 Register Busy
func (r *RegisterSyncbusyType) GetMask1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldMask1Mask) != 0
}

const (
	RegisterSyncbusyFieldClocksyncShift = 15
	RegisterSyncbusyFieldClocksyncMask  = 0x8000
)

// GetClocksync Clock Synchronization Enable Bit Busy
func (r *RegisterSyncbusyType) GetClocksync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldClocksyncMask) != 0
}

const (
	RegisterSyncbusyFieldGp0Shift = 16
	RegisterSyncbusyFieldGp0Mask  = 0x10000
)

// GetGp0 General Purpose 0 Register Busy
func (r *RegisterSyncbusyType) GetGp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp0Mask) != 0
}

const (
	RegisterSyncbusyFieldGp1Shift = 17
	RegisterSyncbusyFieldGp1Mask  = 0x20000
)

// GetGp1 General Purpose 1 Register Busy
func (r *RegisterSyncbusyType) GetGp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp1Mask) != 0
}

const (
	RegisterSyncbusyFieldGp2Shift = 18
	RegisterSyncbusyFieldGp2Mask  = 0x40000
)

// GetGp2 General Purpose 2 Register Busy
func (r *RegisterSyncbusyType) GetGp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp2Mask) != 0
}

const (
	RegisterSyncbusyFieldGp3Shift = 19
	RegisterSyncbusyFieldGp3Mask  = 0x80000
)

// GetGp3 General Purpose 3 Register Busy
func (r *RegisterSyncbusyType) GetGp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGp3Mask) != 0
}

// RegisterFreqcorrType Frequency Correction
type RegisterFreqcorrType uint8

func (r *RegisterFreqcorrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFreqcorrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFreqcorrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFreqcorrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFreqcorrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFreqcorrFieldValueShift = 0
	RegisterFreqcorrFieldValueMask  = 0x7f
)

// GetValue Correction Value
func (r *RegisterFreqcorrType) GetValue() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldValueMask) >> RegisterFreqcorrFieldValueShift)
}

// SetValue Correction Value
func (r *RegisterFreqcorrType) SetValue(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldValueMask)|(uint8(value)<<RegisterFreqcorrFieldValueShift))
}

const (
	RegisterFreqcorrFieldSignShift = 7
	RegisterFreqcorrFieldSignMask  = 0x80
)

// GetSign Correction Sign
func (r *RegisterFreqcorrType) GetSign() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterFreqcorrFieldSignMask) != 0
}

// SetSign Correction Sign
func (r *RegisterFreqcorrType) SetSign(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterFreqcorrFieldSignMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterFreqcorrFieldSignMask)
	}
}

// RegisterClockType MODE2 Clock Value
type RegisterClockType uint32

func (r *RegisterClockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockFieldSecondShift = 0
	RegisterClockFieldSecondMask  = 0x3f
)

// GetSecond Second
func (r *RegisterClockType) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldSecondMask) >> RegisterClockFieldSecondShift)
}

// SetSecond Second
func (r *RegisterClockType) SetSecond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldSecondMask)|(uint32(value)<<RegisterClockFieldSecondShift))
}

const (
	RegisterClockFieldMinuteShift = 6
	RegisterClockFieldMinuteMask  = 0xfc0
)

// GetMinute Minute
func (r *RegisterClockType) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldMinuteMask) >> RegisterClockFieldMinuteShift)
}

// SetMinute Minute
func (r *RegisterClockType) SetMinute(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldMinuteMask)|(uint32(value)<<RegisterClockFieldMinuteShift))
}

type RegisterClockFieldHourEnumType uint8

const (
	// RegisterClockFieldHourEnumAm AM when CLKREP in 12-hour
	RegisterClockFieldHourEnumAm RegisterClockFieldHourEnumType = 0x0

	// RegisterClockFieldHourEnumPm PM when CLKREP in 12-hour
	RegisterClockFieldHourEnumPm RegisterClockFieldHourEnumType = 0x10

	RegisterClockFieldHourShift = 12
	RegisterClockFieldHourMask  = 0x1f000
)

// GetHour Hour
func (r *RegisterClockType) GetHour() RegisterClockFieldHourEnumType {
	return RegisterClockFieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldHourMask) >> RegisterClockFieldHourShift)
}

// SetHour Hour
func (r *RegisterClockType) SetHour(value RegisterClockFieldHourEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldHourMask)|(uint32(value)<<RegisterClockFieldHourShift))
}

const (
	RegisterClockFieldDayShift = 17
	RegisterClockFieldDayMask  = 0x3e0000
)

// GetDay Day
func (r *RegisterClockType) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldDayMask) >> RegisterClockFieldDayShift)
}

// SetDay Day
func (r *RegisterClockType) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldDayMask)|(uint32(value)<<RegisterClockFieldDayShift))
}

const (
	RegisterClockFieldMonthShift = 22
	RegisterClockFieldMonthMask  = 0x3c00000
)

// GetMonth Month
func (r *RegisterClockType) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldMonthMask) >> RegisterClockFieldMonthShift)
}

// SetMonth Month
func (r *RegisterClockType) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldMonthMask)|(uint32(value)<<RegisterClockFieldMonthShift))
}

const (
	RegisterClockFieldYearShift = 26
	RegisterClockFieldYearMask  = 0xfc000000
)

// GetYear Year
func (r *RegisterClockType) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockFieldYearMask) >> RegisterClockFieldYearShift)
}

// SetYear Year
func (r *RegisterClockType) SetYear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockFieldYearMask)|(uint32(value)<<RegisterClockFieldYearShift))
}

// RegisterAlarm0Type MODE2_ALARM Alarm n Value
type RegisterAlarm0Type uint32

func (r *RegisterAlarm0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm0FieldSecondShift = 0
	RegisterAlarm0FieldSecondMask  = 0x3f
)

// GetSecond Second
func (r *RegisterAlarm0Type) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldSecondMask) >> RegisterAlarm0FieldSecondShift)
}

// SetSecond Second
func (r *RegisterAlarm0Type) SetSecond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldSecondMask)|(uint32(value)<<RegisterAlarm0FieldSecondShift))
}

const (
	RegisterAlarm0FieldMinuteShift = 6
	RegisterAlarm0FieldMinuteMask  = 0xfc0
)

// GetMinute Minute
func (r *RegisterAlarm0Type) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldMinuteMask) >> RegisterAlarm0FieldMinuteShift)
}

// SetMinute Minute
func (r *RegisterAlarm0Type) SetMinute(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldMinuteMask)|(uint32(value)<<RegisterAlarm0FieldMinuteShift))
}

type RegisterAlarm0FieldHourEnumType uint8

const (
	// RegisterAlarm0FieldHourEnumAm Morning hour
	RegisterAlarm0FieldHourEnumAm RegisterAlarm0FieldHourEnumType = 0x0

	// RegisterAlarm0FieldHourEnumPm Afternoon hour
	RegisterAlarm0FieldHourEnumPm RegisterAlarm0FieldHourEnumType = 0x10

	RegisterAlarm0FieldHourShift = 12
	RegisterAlarm0FieldHourMask  = 0x1f000
)

// GetHour Hour
func (r *RegisterAlarm0Type) GetHour() RegisterAlarm0FieldHourEnumType {
	return RegisterAlarm0FieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldHourMask) >> RegisterAlarm0FieldHourShift)
}

// SetHour Hour
func (r *RegisterAlarm0Type) SetHour(value RegisterAlarm0FieldHourEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldHourMask)|(uint32(value)<<RegisterAlarm0FieldHourShift))
}

const (
	RegisterAlarm0FieldDayShift = 17
	RegisterAlarm0FieldDayMask  = 0x3e0000
)

// GetDay Day
func (r *RegisterAlarm0Type) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldDayMask) >> RegisterAlarm0FieldDayShift)
}

// SetDay Day
func (r *RegisterAlarm0Type) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldDayMask)|(uint32(value)<<RegisterAlarm0FieldDayShift))
}

const (
	RegisterAlarm0FieldMonthShift = 22
	RegisterAlarm0FieldMonthMask  = 0x3c00000
)

// GetMonth Month
func (r *RegisterAlarm0Type) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldMonthMask) >> RegisterAlarm0FieldMonthShift)
}

// SetMonth Month
func (r *RegisterAlarm0Type) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldMonthMask)|(uint32(value)<<RegisterAlarm0FieldMonthShift))
}

const (
	RegisterAlarm0FieldYearShift = 26
	RegisterAlarm0FieldYearMask  = 0xfc000000
)

// GetYear Year
func (r *RegisterAlarm0Type) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm0FieldYearMask) >> RegisterAlarm0FieldYearShift)
}

// SetYear Year
func (r *RegisterAlarm0Type) SetYear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm0FieldYearMask)|(uint32(value)<<RegisterAlarm0FieldYearShift))
}

// RegisterMask0Type MODE2_ALARM Alarm n Mask
type RegisterMask0Type uint8

func (r *RegisterMask0Type) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMask0Type) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMask0Type) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMask0Type) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMask0Type) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterMask0FieldSelEnumType uint8

const (
	// RegisterMask0FieldSelEnumOff Alarm Disabled
	RegisterMask0FieldSelEnumOff RegisterMask0FieldSelEnumType = 0x0

	// RegisterMask0FieldSelEnumSs Match seconds only
	RegisterMask0FieldSelEnumSs RegisterMask0FieldSelEnumType = 0x1

	// RegisterMask0FieldSelEnumMmss Match seconds and minutes only
	RegisterMask0FieldSelEnumMmss RegisterMask0FieldSelEnumType = 0x2

	// RegisterMask0FieldSelEnumHhmmss Match seconds, minutes, and hours only
	RegisterMask0FieldSelEnumHhmmss RegisterMask0FieldSelEnumType = 0x3

	// RegisterMask0FieldSelEnumDdhhmmss Match seconds, minutes, hours, and days only
	RegisterMask0FieldSelEnumDdhhmmss RegisterMask0FieldSelEnumType = 0x4

	// RegisterMask0FieldSelEnumMmddhhmmss Match seconds, minutes, hours, days, and months only
	RegisterMask0FieldSelEnumMmddhhmmss RegisterMask0FieldSelEnumType = 0x5

	// RegisterMask0FieldSelEnumYymmddhhmmss Match seconds, minutes, hours, days, months, and years
	RegisterMask0FieldSelEnumYymmddhhmmss RegisterMask0FieldSelEnumType = 0x6

	RegisterMask0FieldSelShift = 0
	RegisterMask0FieldSelMask  = 0x7
)

// GetSel Alarm Mask Selection
func (r *RegisterMask0Type) GetSel() RegisterMask0FieldSelEnumType {
	return RegisterMask0FieldSelEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMask0FieldSelMask) >> RegisterMask0FieldSelShift)
}

// SetSel Alarm Mask Selection
func (r *RegisterMask0Type) SetSel(value RegisterMask0FieldSelEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMask0FieldSelMask)|(uint8(value)<<RegisterMask0FieldSelShift))
}

// RegisterAlarm1Type MODE2_ALARM Alarm n Value
type RegisterAlarm1Type uint32

func (r *RegisterAlarm1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarm1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarm1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarm1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarm1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarm1FieldSecondShift = 0
	RegisterAlarm1FieldSecondMask  = 0x3f
)

// GetSecond Second
func (r *RegisterAlarm1Type) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldSecondMask) >> RegisterAlarm1FieldSecondShift)
}

// SetSecond Second
func (r *RegisterAlarm1Type) SetSecond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldSecondMask)|(uint32(value)<<RegisterAlarm1FieldSecondShift))
}

const (
	RegisterAlarm1FieldMinuteShift = 6
	RegisterAlarm1FieldMinuteMask  = 0xfc0
)

// GetMinute Minute
func (r *RegisterAlarm1Type) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldMinuteMask) >> RegisterAlarm1FieldMinuteShift)
}

// SetMinute Minute
func (r *RegisterAlarm1Type) SetMinute(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldMinuteMask)|(uint32(value)<<RegisterAlarm1FieldMinuteShift))
}

type RegisterAlarm1FieldHourEnumType uint8

const (
	// RegisterAlarm1FieldHourEnumAm Morning hour
	RegisterAlarm1FieldHourEnumAm RegisterAlarm1FieldHourEnumType = 0x0

	// RegisterAlarm1FieldHourEnumPm Afternoon hour
	RegisterAlarm1FieldHourEnumPm RegisterAlarm1FieldHourEnumType = 0x10

	RegisterAlarm1FieldHourShift = 12
	RegisterAlarm1FieldHourMask  = 0x1f000
)

// GetHour Hour
func (r *RegisterAlarm1Type) GetHour() RegisterAlarm1FieldHourEnumType {
	return RegisterAlarm1FieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldHourMask) >> RegisterAlarm1FieldHourShift)
}

// SetHour Hour
func (r *RegisterAlarm1Type) SetHour(value RegisterAlarm1FieldHourEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldHourMask)|(uint32(value)<<RegisterAlarm1FieldHourShift))
}

const (
	RegisterAlarm1FieldDayShift = 17
	RegisterAlarm1FieldDayMask  = 0x3e0000
)

// GetDay Day
func (r *RegisterAlarm1Type) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldDayMask) >> RegisterAlarm1FieldDayShift)
}

// SetDay Day
func (r *RegisterAlarm1Type) SetDay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldDayMask)|(uint32(value)<<RegisterAlarm1FieldDayShift))
}

const (
	RegisterAlarm1FieldMonthShift = 22
	RegisterAlarm1FieldMonthMask  = 0x3c00000
)

// GetMonth Month
func (r *RegisterAlarm1Type) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldMonthMask) >> RegisterAlarm1FieldMonthShift)
}

// SetMonth Month
func (r *RegisterAlarm1Type) SetMonth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldMonthMask)|(uint32(value)<<RegisterAlarm1FieldMonthShift))
}

const (
	RegisterAlarm1FieldYearShift = 26
	RegisterAlarm1FieldYearMask  = 0xfc000000
)

// GetYear Year
func (r *RegisterAlarm1Type) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAlarm1FieldYearMask) >> RegisterAlarm1FieldYearShift)
}

// SetYear Year
func (r *RegisterAlarm1Type) SetYear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarm1FieldYearMask)|(uint32(value)<<RegisterAlarm1FieldYearShift))
}

// RegisterMask1Type MODE2_ALARM Alarm n Mask
type RegisterMask1Type uint8

func (r *RegisterMask1Type) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMask1Type) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMask1Type) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMask1Type) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMask1Type) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterMask1FieldSelEnumType uint8

const (
	// RegisterMask1FieldSelEnumOff Alarm Disabled
	RegisterMask1FieldSelEnumOff RegisterMask1FieldSelEnumType = 0x0

	// RegisterMask1FieldSelEnumSs Match seconds only
	RegisterMask1FieldSelEnumSs RegisterMask1FieldSelEnumType = 0x1

	// RegisterMask1FieldSelEnumMmss Match seconds and minutes only
	RegisterMask1FieldSelEnumMmss RegisterMask1FieldSelEnumType = 0x2

	// RegisterMask1FieldSelEnumHhmmss Match seconds, minutes, and hours only
	RegisterMask1FieldSelEnumHhmmss RegisterMask1FieldSelEnumType = 0x3

	// RegisterMask1FieldSelEnumDdhhmmss Match seconds, minutes, hours, and days only
	RegisterMask1FieldSelEnumDdhhmmss RegisterMask1FieldSelEnumType = 0x4

	// RegisterMask1FieldSelEnumMmddhhmmss Match seconds, minutes, hours, days, and months only
	RegisterMask1FieldSelEnumMmddhhmmss RegisterMask1FieldSelEnumType = 0x5

	// RegisterMask1FieldSelEnumYymmddhhmmss Match seconds, minutes, hours, days, months, and years
	RegisterMask1FieldSelEnumYymmddhhmmss RegisterMask1FieldSelEnumType = 0x6

	RegisterMask1FieldSelShift = 0
	RegisterMask1FieldSelMask  = 0x7
)

// GetSel Alarm Mask Selection
func (r *RegisterMask1Type) GetSel() RegisterMask1FieldSelEnumType {
	return RegisterMask1FieldSelEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMask1FieldSelMask) >> RegisterMask1FieldSelShift)
}

// SetSel Alarm Mask Selection
func (r *RegisterMask1Type) SetSel(value RegisterMask1FieldSelEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMask1FieldSelMask)|(uint8(value)<<RegisterMask1FieldSelShift))
}

// RegisterGpType General Purpose
type RegisterGpType uint32

func (r *RegisterGpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpFieldGpShift = 0
	RegisterGpFieldGpMask  = 0xffffffff
)

// GetGp General Purpose
func (r *RegisterGpType) GetGp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpFieldGpMask) >> RegisterGpFieldGpShift)
}

// SetGp General Purpose
func (r *RegisterGpType) SetGp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpFieldGpMask)|(uint32(value)<<RegisterGpFieldGpShift))
}

// RegisterTampctrlType Tamper Control
type RegisterTampctrlType uint32

func (r *RegisterTampctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTampctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTampctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTampctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTampctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTampctrlFieldIn0actEnumType uint8

const (
	// RegisterTampctrlFieldIn0actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn0actEnumOff RegisterTampctrlFieldIn0actEnumType = 0x0

	// RegisterTampctrlFieldIn0actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn0actEnumWake RegisterTampctrlFieldIn0actEnumType = 0x1

	// RegisterTampctrlFieldIn0actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn0actEnumCapture RegisterTampctrlFieldIn0actEnumType = 0x2

	// RegisterTampctrlFieldIn0actEnumActl Compare IN0 to OUT
	RegisterTampctrlFieldIn0actEnumActl RegisterTampctrlFieldIn0actEnumType = 0x3

	RegisterTampctrlFieldIn0actShift = 0
	RegisterTampctrlFieldIn0actMask  = 0x3
)

// GetIn0act Tamper Input 0 Action
func (r *RegisterTampctrlType) GetIn0act() RegisterTampctrlFieldIn0actEnumType {
	return RegisterTampctrlFieldIn0actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn0actMask) >> RegisterTampctrlFieldIn0actShift)
}

// SetIn0act Tamper Input 0 Action
func (r *RegisterTampctrlType) SetIn0act(value RegisterTampctrlFieldIn0actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn0actMask)|(uint32(value)<<RegisterTampctrlFieldIn0actShift))
}

type RegisterTampctrlFieldIn1actEnumType uint8

const (
	// RegisterTampctrlFieldIn1actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn1actEnumOff RegisterTampctrlFieldIn1actEnumType = 0x0

	// RegisterTampctrlFieldIn1actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn1actEnumWake RegisterTampctrlFieldIn1actEnumType = 0x1

	// RegisterTampctrlFieldIn1actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn1actEnumCapture RegisterTampctrlFieldIn1actEnumType = 0x2

	// RegisterTampctrlFieldIn1actEnumActl Compare IN1 to OUT
	RegisterTampctrlFieldIn1actEnumActl RegisterTampctrlFieldIn1actEnumType = 0x3

	RegisterTampctrlFieldIn1actShift = 2
	RegisterTampctrlFieldIn1actMask  = 0xc
)

// GetIn1act Tamper Input 1 Action
func (r *RegisterTampctrlType) GetIn1act() RegisterTampctrlFieldIn1actEnumType {
	return RegisterTampctrlFieldIn1actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn1actMask) >> RegisterTampctrlFieldIn1actShift)
}

// SetIn1act Tamper Input 1 Action
func (r *RegisterTampctrlType) SetIn1act(value RegisterTampctrlFieldIn1actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn1actMask)|(uint32(value)<<RegisterTampctrlFieldIn1actShift))
}

type RegisterTampctrlFieldIn2actEnumType uint8

const (
	// RegisterTampctrlFieldIn2actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn2actEnumOff RegisterTampctrlFieldIn2actEnumType = 0x0

	// RegisterTampctrlFieldIn2actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn2actEnumWake RegisterTampctrlFieldIn2actEnumType = 0x1

	// RegisterTampctrlFieldIn2actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn2actEnumCapture RegisterTampctrlFieldIn2actEnumType = 0x2

	// RegisterTampctrlFieldIn2actEnumActl Compare IN2 to OUT
	RegisterTampctrlFieldIn2actEnumActl RegisterTampctrlFieldIn2actEnumType = 0x3

	RegisterTampctrlFieldIn2actShift = 4
	RegisterTampctrlFieldIn2actMask  = 0x30
)

// GetIn2act Tamper Input 2 Action
func (r *RegisterTampctrlType) GetIn2act() RegisterTampctrlFieldIn2actEnumType {
	return RegisterTampctrlFieldIn2actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn2actMask) >> RegisterTampctrlFieldIn2actShift)
}

// SetIn2act Tamper Input 2 Action
func (r *RegisterTampctrlType) SetIn2act(value RegisterTampctrlFieldIn2actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn2actMask)|(uint32(value)<<RegisterTampctrlFieldIn2actShift))
}

type RegisterTampctrlFieldIn3actEnumType uint8

const (
	// RegisterTampctrlFieldIn3actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn3actEnumOff RegisterTampctrlFieldIn3actEnumType = 0x0

	// RegisterTampctrlFieldIn3actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn3actEnumWake RegisterTampctrlFieldIn3actEnumType = 0x1

	// RegisterTampctrlFieldIn3actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn3actEnumCapture RegisterTampctrlFieldIn3actEnumType = 0x2

	// RegisterTampctrlFieldIn3actEnumActl Compare IN3 to OUT
	RegisterTampctrlFieldIn3actEnumActl RegisterTampctrlFieldIn3actEnumType = 0x3

	RegisterTampctrlFieldIn3actShift = 6
	RegisterTampctrlFieldIn3actMask  = 0xc0
)

// GetIn3act Tamper Input 3 Action
func (r *RegisterTampctrlType) GetIn3act() RegisterTampctrlFieldIn3actEnumType {
	return RegisterTampctrlFieldIn3actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn3actMask) >> RegisterTampctrlFieldIn3actShift)
}

// SetIn3act Tamper Input 3 Action
func (r *RegisterTampctrlType) SetIn3act(value RegisterTampctrlFieldIn3actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn3actMask)|(uint32(value)<<RegisterTampctrlFieldIn3actShift))
}

type RegisterTampctrlFieldIn4actEnumType uint8

const (
	// RegisterTampctrlFieldIn4actEnumOff Off (Disabled)
	RegisterTampctrlFieldIn4actEnumOff RegisterTampctrlFieldIn4actEnumType = 0x0

	// RegisterTampctrlFieldIn4actEnumWake Wake without timestamp
	RegisterTampctrlFieldIn4actEnumWake RegisterTampctrlFieldIn4actEnumType = 0x1

	// RegisterTampctrlFieldIn4actEnumCapture Capture timestamp
	RegisterTampctrlFieldIn4actEnumCapture RegisterTampctrlFieldIn4actEnumType = 0x2

	// RegisterTampctrlFieldIn4actEnumActl Compare IN4 to OUT
	RegisterTampctrlFieldIn4actEnumActl RegisterTampctrlFieldIn4actEnumType = 0x3

	RegisterTampctrlFieldIn4actShift = 8
	RegisterTampctrlFieldIn4actMask  = 0x300
)

// GetIn4act Tamper Input 4 Action
func (r *RegisterTampctrlType) GetIn4act() RegisterTampctrlFieldIn4actEnumType {
	return RegisterTampctrlFieldIn4actEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldIn4actMask) >> RegisterTampctrlFieldIn4actShift)
}

// SetIn4act Tamper Input 4 Action
func (r *RegisterTampctrlType) SetIn4act(value RegisterTampctrlFieldIn4actEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldIn4actMask)|(uint32(value)<<RegisterTampctrlFieldIn4actShift))
}

const (
	RegisterTampctrlFieldTamlvl0Shift = 16
	RegisterTampctrlFieldTamlvl0Mask  = 0x10000
)

// GetTamlvl0 Tamper Level Select 0
func (r *RegisterTampctrlType) GetTamlvl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl0Mask) != 0
}

// SetTamlvl0 Tamper Level Select 0
func (r *RegisterTampctrlType) SetTamlvl0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl0Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl1Shift = 17
	RegisterTampctrlFieldTamlvl1Mask  = 0x20000
)

// GetTamlvl1 Tamper Level Select 1
func (r *RegisterTampctrlType) GetTamlvl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl1Mask) != 0
}

// SetTamlvl1 Tamper Level Select 1
func (r *RegisterTampctrlType) SetTamlvl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl1Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl2Shift = 18
	RegisterTampctrlFieldTamlvl2Mask  = 0x40000
)

// GetTamlvl2 Tamper Level Select 2
func (r *RegisterTampctrlType) GetTamlvl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl2Mask) != 0
}

// SetTamlvl2 Tamper Level Select 2
func (r *RegisterTampctrlType) SetTamlvl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl2Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl3Shift = 19
	RegisterTampctrlFieldTamlvl3Mask  = 0x80000
)

// GetTamlvl3 Tamper Level Select 3
func (r *RegisterTampctrlType) GetTamlvl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl3Mask) != 0
}

// SetTamlvl3 Tamper Level Select 3
func (r *RegisterTampctrlType) SetTamlvl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl3Mask)
	}
}

const (
	RegisterTampctrlFieldTamlvl4Shift = 20
	RegisterTampctrlFieldTamlvl4Mask  = 0x100000
)

// GetTamlvl4 Tamper Level Select 4
func (r *RegisterTampctrlType) GetTamlvl4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldTamlvl4Mask) != 0
}

// SetTamlvl4 Tamper Level Select 4
func (r *RegisterTampctrlType) SetTamlvl4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldTamlvl4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldTamlvl4Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc0Shift = 24
	RegisterTampctrlFieldDebnc0Mask  = 0x1000000
)

// GetDebnc0 Debouncer Enable 0
func (r *RegisterTampctrlType) GetDebnc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc0Mask) != 0
}

// SetDebnc0 Debouncer Enable 0
func (r *RegisterTampctrlType) SetDebnc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc0Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc1Shift = 25
	RegisterTampctrlFieldDebnc1Mask  = 0x2000000
)

// GetDebnc1 Debouncer Enable 1
func (r *RegisterTampctrlType) GetDebnc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc1Mask) != 0
}

// SetDebnc1 Debouncer Enable 1
func (r *RegisterTampctrlType) SetDebnc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc1Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc2Shift = 26
	RegisterTampctrlFieldDebnc2Mask  = 0x4000000
)

// GetDebnc2 Debouncer Enable 2
func (r *RegisterTampctrlType) GetDebnc2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc2Mask) != 0
}

// SetDebnc2 Debouncer Enable 2
func (r *RegisterTampctrlType) SetDebnc2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc2Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc3Shift = 27
	RegisterTampctrlFieldDebnc3Mask  = 0x8000000
)

// GetDebnc3 Debouncer Enable 3
func (r *RegisterTampctrlType) GetDebnc3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc3Mask) != 0
}

// SetDebnc3 Debouncer Enable 3
func (r *RegisterTampctrlType) SetDebnc3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc3Mask)
	}
}

const (
	RegisterTampctrlFieldDebnc4Shift = 28
	RegisterTampctrlFieldDebnc4Mask  = 0x10000000
)

// GetDebnc4 Debouncer Enable 4
func (r *RegisterTampctrlType) GetDebnc4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampctrlFieldDebnc4Mask) != 0
}

// SetDebnc4 Debouncer Enable 4
func (r *RegisterTampctrlType) SetDebnc4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampctrlFieldDebnc4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampctrlFieldDebnc4Mask)
	}
}

// RegisterTimestampType MODE2 Timestamp
type RegisterTimestampType uint32

func (r *RegisterTimestampType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimestampType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimestampType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimestampType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimestampType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimestampFieldSecondShift = 0
	RegisterTimestampFieldSecondMask  = 0x3f
)

// GetSecond Second Timestamp Value
func (r *RegisterTimestampType) GetSecond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldSecondMask) >> RegisterTimestampFieldSecondShift)
}

const (
	RegisterTimestampFieldMinuteShift = 6
	RegisterTimestampFieldMinuteMask  = 0xfc0
)

// GetMinute Minute Timestamp Value
func (r *RegisterTimestampType) GetMinute() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldMinuteMask) >> RegisterTimestampFieldMinuteShift)
}

type RegisterTimestampFieldHourEnumType uint8

const (
	// RegisterTimestampFieldHourEnumAm AM when CLKREP in 12-hour
	RegisterTimestampFieldHourEnumAm RegisterTimestampFieldHourEnumType = 0x0

	// RegisterTimestampFieldHourEnumPm PM when CLKREP in 12-hour
	RegisterTimestampFieldHourEnumPm RegisterTimestampFieldHourEnumType = 0x10

	RegisterTimestampFieldHourShift = 12
	RegisterTimestampFieldHourMask  = 0x1f000
)

// GetHour Hour Timestamp Value
func (r *RegisterTimestampType) GetHour() RegisterTimestampFieldHourEnumType {
	return RegisterTimestampFieldHourEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldHourMask) >> RegisterTimestampFieldHourShift)
}

const (
	RegisterTimestampFieldDayShift = 17
	RegisterTimestampFieldDayMask  = 0x3e0000
)

// GetDay Day Timestamp Value
func (r *RegisterTimestampType) GetDay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldDayMask) >> RegisterTimestampFieldDayShift)
}

const (
	RegisterTimestampFieldMonthShift = 22
	RegisterTimestampFieldMonthMask  = 0x3c00000
)

// GetMonth Month Timestamp Value
func (r *RegisterTimestampType) GetMonth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldMonthMask) >> RegisterTimestampFieldMonthShift)
}

const (
	RegisterTimestampFieldYearShift = 26
	RegisterTimestampFieldYearMask  = 0xfc000000
)

// GetYear Year Timestamp Value
func (r *RegisterTimestampType) GetYear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimestampFieldYearMask) >> RegisterTimestampFieldYearShift)
}

// RegisterTampidType Tamper ID
type RegisterTampidType uint32

func (r *RegisterTampidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTampidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTampidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTampidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTampidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTampidFieldTampid0Shift = 0
	RegisterTampidFieldTampid0Mask  = 0x1
)

// GetTampid0 Tamper Input 0 Detected
func (r *RegisterTampidType) GetTampid0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid0Mask) != 0
}

// SetTampid0 Tamper Input 0 Detected
func (r *RegisterTampidType) SetTampid0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid0Mask)
	}
}

const (
	RegisterTampidFieldTampid1Shift = 1
	RegisterTampidFieldTampid1Mask  = 0x2
)

// GetTampid1 Tamper Input 1 Detected
func (r *RegisterTampidType) GetTampid1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid1Mask) != 0
}

// SetTampid1 Tamper Input 1 Detected
func (r *RegisterTampidType) SetTampid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid1Mask)
	}
}

const (
	RegisterTampidFieldTampid2Shift = 2
	RegisterTampidFieldTampid2Mask  = 0x4
)

// GetTampid2 Tamper Input 2 Detected
func (r *RegisterTampidType) GetTampid2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid2Mask) != 0
}

// SetTampid2 Tamper Input 2 Detected
func (r *RegisterTampidType) SetTampid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid2Mask)
	}
}

const (
	RegisterTampidFieldTampid3Shift = 3
	RegisterTampidFieldTampid3Mask  = 0x8
)

// GetTampid3 Tamper Input 3 Detected
func (r *RegisterTampidType) GetTampid3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid3Mask) != 0
}

// SetTampid3 Tamper Input 3 Detected
func (r *RegisterTampidType) SetTampid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid3Mask)
	}
}

const (
	RegisterTampidFieldTampid4Shift = 4
	RegisterTampidFieldTampid4Mask  = 0x10
)

// GetTampid4 Tamper Input 4 Detected
func (r *RegisterTampidType) GetTampid4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampid4Mask) != 0
}

// SetTampid4 Tamper Input 4 Detected
func (r *RegisterTampidType) SetTampid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampid4Mask)
	}
}

const (
	RegisterTampidFieldTampevtShift = 31
	RegisterTampidFieldTampevtMask  = 0x80000000
)

// GetTampevt Tamper Event Detected
func (r *RegisterTampidType) GetTampevt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTampidFieldTampevtMask) != 0
}

// SetTampevt Tamper Event Detected
func (r *RegisterTampidType) SetTampevt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTampidFieldTampevtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTampidFieldTampevtMask)
	}
}

// RegisterBkupType Backup
type RegisterBkupType uint32

func (r *RegisterBkupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBkupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBkupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBkupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBkupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBkupFieldBkupShift = 0
	RegisterBkupFieldBkupMask  = 0xffffffff
)

// GetBkup Backup
func (r *RegisterBkupType) GetBkup() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBkupFieldBkupMask) >> RegisterBkupFieldBkupShift)
}

// SetBkup Backup
func (r *RegisterBkupType) SetBkup(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBkupFieldBkupMask)|(uint32(value)<<RegisterBkupFieldBkupShift))
}
