//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package adc

import (
	"unsafe"
	"volatile"
)

var (
	Adc = (*_adc)(unsafe.Pointer(uintptr(0x42004000)))
)

type _adc struct {
	Ctrla      RegisterCtrlaType
	Refctrl    RegisterRefctrlType
	Avgctrl    RegisterAvgctrlType
	Sampctrl   RegisterSampctrlType
	Ctrlb      RegisterCtrlbType
	_          [2]byte
	Winctrl    RegisterWinctrlType
	_          [3]byte
	Swtrig     RegisterSwtrigType
	_          [3]byte
	Inputctrl  RegisterInputctrlType
	Evctrl     RegisterEvctrlType
	_          [1]byte
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Status     RegisterStatusType
	Result     RegisterResultType
	Winlt      RegisterWinltType
	_          [2]byte
	Winut      RegisterWinutType
	_          [2]byte
	Gaincorr   RegisterGaincorrType
	Offsetcorr RegisterOffsetcorrType
	Calib      RegisterCalibType
	Dbgctrl    RegisterDbgctrlType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint8

func (r *RegisterCtrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x6)|RegisterCtrlaFieldSwrstMask)
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x4)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x4)&^RegisterCtrlaFieldEnableMask)
	}
}

const (
	RegisterCtrlaFieldRunstdbyShift = 2
	RegisterCtrlaFieldRunstdbyMask  = 0x4
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^RegisterCtrlaFieldRunstdbyMask)
	}
}

// RegisterRefctrlType Reference Control
type RegisterRefctrlType uint8

func (r *RegisterRefctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterRefctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterRefctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterRefctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterRefctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterRefctrlFieldRefselEnumType uint8

const (
	// RegisterRefctrlFieldRefselEnumInt1v 1.0V voltage reference
	RegisterRefctrlFieldRefselEnumInt1v RegisterRefctrlFieldRefselEnumType = 0x0

	// RegisterRefctrlFieldRefselEnumIntvcc0 1/1.48 VDDANA
	RegisterRefctrlFieldRefselEnumIntvcc0 RegisterRefctrlFieldRefselEnumType = 0x1

	// RegisterRefctrlFieldRefselEnumIntvcc1 1/2 VDDANA (only for VDDANA > 2.0V)
	RegisterRefctrlFieldRefselEnumIntvcc1 RegisterRefctrlFieldRefselEnumType = 0x2

	// RegisterRefctrlFieldRefselEnumArefa External reference A
	RegisterRefctrlFieldRefselEnumArefa RegisterRefctrlFieldRefselEnumType = 0x3

	// RegisterRefctrlFieldRefselEnumArefb External reference B
	RegisterRefctrlFieldRefselEnumArefb RegisterRefctrlFieldRefselEnumType = 0x4

	RegisterRefctrlFieldRefselShift = 0
	RegisterRefctrlFieldRefselMask  = 0xf
)

// GetRefsel Reference Selection
func (r *RegisterRefctrlType) GetRefsel() RegisterRefctrlFieldRefselEnumType {
	return RegisterRefctrlFieldRefselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterRefctrlFieldRefselMask) >> RegisterRefctrlFieldRefselShift)
}

// SetRefsel Reference Selection
func (r *RegisterRefctrlType) SetRefsel(value RegisterRefctrlFieldRefselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterRefctrlFieldRefselMask)|(uint8(value)<<RegisterRefctrlFieldRefselShift))
}

const (
	RegisterRefctrlFieldRefcompShift = 7
	RegisterRefctrlFieldRefcompMask  = 0x80
)

// GetRefcomp Reference Buffer Offset Compensation Enable
func (r *RegisterRefctrlType) GetRefcomp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterRefctrlFieldRefcompMask) != 0
}

// SetRefcomp Reference Buffer Offset Compensation Enable
func (r *RegisterRefctrlType) SetRefcomp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterRefctrlFieldRefcompMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterRefctrlFieldRefcompMask)
	}
}

// RegisterAvgctrlType Average Control
type RegisterAvgctrlType uint8

func (r *RegisterAvgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterAvgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterAvgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterAvgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterAvgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterAvgctrlFieldSamplenumEnumType uint8

const (
	// RegisterAvgctrlFieldSamplenumEnumV_1 1 sample
	RegisterAvgctrlFieldSamplenumEnumV_1 RegisterAvgctrlFieldSamplenumEnumType = 0x0

	// RegisterAvgctrlFieldSamplenumEnumV_2 2 samples
	RegisterAvgctrlFieldSamplenumEnumV_2 RegisterAvgctrlFieldSamplenumEnumType = 0x1

	// RegisterAvgctrlFieldSamplenumEnumV_4 4 samples
	RegisterAvgctrlFieldSamplenumEnumV_4 RegisterAvgctrlFieldSamplenumEnumType = 0x2

	// RegisterAvgctrlFieldSamplenumEnumV_8 8 samples
	RegisterAvgctrlFieldSamplenumEnumV_8 RegisterAvgctrlFieldSamplenumEnumType = 0x3

	// RegisterAvgctrlFieldSamplenumEnumV_16 16 samples
	RegisterAvgctrlFieldSamplenumEnumV_16 RegisterAvgctrlFieldSamplenumEnumType = 0x4

	// RegisterAvgctrlFieldSamplenumEnumV_32 32 samples
	RegisterAvgctrlFieldSamplenumEnumV_32 RegisterAvgctrlFieldSamplenumEnumType = 0x5

	// RegisterAvgctrlFieldSamplenumEnumV_64 64 samples
	RegisterAvgctrlFieldSamplenumEnumV_64 RegisterAvgctrlFieldSamplenumEnumType = 0x6

	// RegisterAvgctrlFieldSamplenumEnumV_128 128 samples
	RegisterAvgctrlFieldSamplenumEnumV_128 RegisterAvgctrlFieldSamplenumEnumType = 0x7

	// RegisterAvgctrlFieldSamplenumEnumV_256 256 samples
	RegisterAvgctrlFieldSamplenumEnumV_256 RegisterAvgctrlFieldSamplenumEnumType = 0x8

	// RegisterAvgctrlFieldSamplenumEnumV_512 512 samples
	RegisterAvgctrlFieldSamplenumEnumV_512 RegisterAvgctrlFieldSamplenumEnumType = 0x9

	// RegisterAvgctrlFieldSamplenumEnumV_1024 1024 samples
	RegisterAvgctrlFieldSamplenumEnumV_1024 RegisterAvgctrlFieldSamplenumEnumType = 0xa

	RegisterAvgctrlFieldSamplenumShift = 0
	RegisterAvgctrlFieldSamplenumMask  = 0xf
)

// GetSamplenum Number of Samples to be Collected
func (r *RegisterAvgctrlType) GetSamplenum() RegisterAvgctrlFieldSamplenumEnumType {
	return RegisterAvgctrlFieldSamplenumEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterAvgctrlFieldSamplenumMask) >> RegisterAvgctrlFieldSamplenumShift)
}

// SetSamplenum Number of Samples to be Collected
func (r *RegisterAvgctrlType) SetSamplenum(value RegisterAvgctrlFieldSamplenumEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterAvgctrlFieldSamplenumMask)|(uint8(value)<<RegisterAvgctrlFieldSamplenumShift))
}

const (
	RegisterAvgctrlFieldAdjresShift = 4
	RegisterAvgctrlFieldAdjresMask  = 0x70
)

// GetAdjres Adjusting Result / Division Coefficient
func (r *RegisterAvgctrlType) GetAdjres() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterAvgctrlFieldAdjresMask) >> RegisterAvgctrlFieldAdjresShift)
}

// SetAdjres Adjusting Result / Division Coefficient
func (r *RegisterAvgctrlType) SetAdjres(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterAvgctrlFieldAdjresMask)|(uint8(value)<<RegisterAvgctrlFieldAdjresShift))
}

// RegisterSampctrlType Sampling Time Control
type RegisterSampctrlType uint8

func (r *RegisterSampctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSampctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSampctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSampctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSampctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterSampctrlFieldSamplenShift = 0
	RegisterSampctrlFieldSamplenMask  = 0x3f
)

// GetSamplen Sampling Time Length
func (r *RegisterSampctrlType) GetSamplen() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterSampctrlFieldSamplenMask) >> RegisterSampctrlFieldSamplenShift)
}

// SetSamplen Sampling Time Length
func (r *RegisterSampctrlType) SetSamplen(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterSampctrlFieldSamplenMask)|(uint8(value)<<RegisterSampctrlFieldSamplenShift))
}

// RegisterCtrlbType Control B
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
	RegisterCtrlbFieldDiffmodeShift = 0
	RegisterCtrlbFieldDiffmodeMask  = 0x1
)

// GetDiffmode Differential Mode
func (r *RegisterCtrlbType) GetDiffmode() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldDiffmodeMask) != 0
}

// SetDiffmode Differential Mode
func (r *RegisterCtrlbType) SetDiffmode(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldDiffmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldDiffmodeMask)
	}
}

const (
	RegisterCtrlbFieldLeftadjShift = 1
	RegisterCtrlbFieldLeftadjMask  = 0x2
)

// GetLeftadj Left-Adjusted Result
func (r *RegisterCtrlbType) GetLeftadj() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldLeftadjMask) != 0
}

// SetLeftadj Left-Adjusted Result
func (r *RegisterCtrlbType) SetLeftadj(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldLeftadjMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldLeftadjMask)
	}
}

const (
	RegisterCtrlbFieldFreerunShift = 2
	RegisterCtrlbFieldFreerunMask  = 0x4
)

// GetFreerun Free Running Mode
func (r *RegisterCtrlbType) GetFreerun() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldFreerunMask) != 0
}

// SetFreerun Free Running Mode
func (r *RegisterCtrlbType) SetFreerun(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldFreerunMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldFreerunMask)
	}
}

const (
	RegisterCtrlbFieldCorrenShift = 3
	RegisterCtrlbFieldCorrenMask  = 0x8
)

// GetCorren Digital Correction Logic Enabled
func (r *RegisterCtrlbType) GetCorren() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldCorrenMask) != 0
}

// SetCorren Digital Correction Logic Enabled
func (r *RegisterCtrlbType) SetCorren(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldCorrenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldCorrenMask)
	}
}

type RegisterCtrlbFieldResselEnumType uint8

const (
	// RegisterCtrlbFieldResselEnumV_12bit 12-bit result
	RegisterCtrlbFieldResselEnumV_12bit RegisterCtrlbFieldResselEnumType = 0x0

	// RegisterCtrlbFieldResselEnumV_16bit 16-bit averaging mode
	RegisterCtrlbFieldResselEnumV_16bit RegisterCtrlbFieldResselEnumType = 0x1

	// RegisterCtrlbFieldResselEnumV_10bit 10-bit result
	RegisterCtrlbFieldResselEnumV_10bit RegisterCtrlbFieldResselEnumType = 0x2

	// RegisterCtrlbFieldResselEnumV_8bit 8-bit result
	RegisterCtrlbFieldResselEnumV_8bit RegisterCtrlbFieldResselEnumType = 0x3

	RegisterCtrlbFieldResselShift = 4
	RegisterCtrlbFieldResselMask  = 0x30
)

// GetRessel Conversion Result Resolution
func (r *RegisterCtrlbType) GetRessel() RegisterCtrlbFieldResselEnumType {
	return RegisterCtrlbFieldResselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldResselMask) >> RegisterCtrlbFieldResselShift)
}

// SetRessel Conversion Result Resolution
func (r *RegisterCtrlbType) SetRessel(value RegisterCtrlbFieldResselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldResselMask)|(uint16(value)<<RegisterCtrlbFieldResselShift))
}

type RegisterCtrlbFieldPrescalerEnumType uint8

const (
	// RegisterCtrlbFieldPrescalerEnumDiv4 Peripheral clock divided by 4
	RegisterCtrlbFieldPrescalerEnumDiv4 RegisterCtrlbFieldPrescalerEnumType = 0x0

	// RegisterCtrlbFieldPrescalerEnumDiv8 Peripheral clock divided by 8
	RegisterCtrlbFieldPrescalerEnumDiv8 RegisterCtrlbFieldPrescalerEnumType = 0x1

	// RegisterCtrlbFieldPrescalerEnumDiv16 Peripheral clock divided by 16
	RegisterCtrlbFieldPrescalerEnumDiv16 RegisterCtrlbFieldPrescalerEnumType = 0x2

	// RegisterCtrlbFieldPrescalerEnumDiv32 Peripheral clock divided by 32
	RegisterCtrlbFieldPrescalerEnumDiv32 RegisterCtrlbFieldPrescalerEnumType = 0x3

	// RegisterCtrlbFieldPrescalerEnumDiv64 Peripheral clock divided by 64
	RegisterCtrlbFieldPrescalerEnumDiv64 RegisterCtrlbFieldPrescalerEnumType = 0x4

	// RegisterCtrlbFieldPrescalerEnumDiv128 Peripheral clock divided by 128
	RegisterCtrlbFieldPrescalerEnumDiv128 RegisterCtrlbFieldPrescalerEnumType = 0x5

	// RegisterCtrlbFieldPrescalerEnumDiv256 Peripheral clock divided by 256
	RegisterCtrlbFieldPrescalerEnumDiv256 RegisterCtrlbFieldPrescalerEnumType = 0x6

	// RegisterCtrlbFieldPrescalerEnumDiv512 Peripheral clock divided by 512
	RegisterCtrlbFieldPrescalerEnumDiv512 RegisterCtrlbFieldPrescalerEnumType = 0x7

	RegisterCtrlbFieldPrescalerShift = 8
	RegisterCtrlbFieldPrescalerMask  = 0x700
)

// GetPrescaler Prescaler Configuration
func (r *RegisterCtrlbType) GetPrescaler() RegisterCtrlbFieldPrescalerEnumType {
	return RegisterCtrlbFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldPrescalerMask) >> RegisterCtrlbFieldPrescalerShift)
}

// SetPrescaler Prescaler Configuration
func (r *RegisterCtrlbType) SetPrescaler(value RegisterCtrlbFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldPrescalerMask)|(uint16(value)<<RegisterCtrlbFieldPrescalerShift))
}

// RegisterWinctrlType Window Monitor Control
type RegisterWinctrlType uint8

func (r *RegisterWinctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterWinctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterWinctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterWinctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterWinctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterWinctrlFieldWinmodeEnumType uint8

const (
	// RegisterWinctrlFieldWinmodeEnumDisable No window mode (default)
	RegisterWinctrlFieldWinmodeEnumDisable RegisterWinctrlFieldWinmodeEnumType = 0x0

	// RegisterWinctrlFieldWinmodeEnumMode1 Mode 1: RESULT > WINLT
	RegisterWinctrlFieldWinmodeEnumMode1 RegisterWinctrlFieldWinmodeEnumType = 0x1

	// RegisterWinctrlFieldWinmodeEnumMode2 Mode 2: RESULT < WINUT
	RegisterWinctrlFieldWinmodeEnumMode2 RegisterWinctrlFieldWinmodeEnumType = 0x2

	// RegisterWinctrlFieldWinmodeEnumMode3 Mode 3: WINLT < RESULT < WINUT
	RegisterWinctrlFieldWinmodeEnumMode3 RegisterWinctrlFieldWinmodeEnumType = 0x3

	// RegisterWinctrlFieldWinmodeEnumMode4 Mode 4: !(WINLT < RESULT < WINUT)
	RegisterWinctrlFieldWinmodeEnumMode4 RegisterWinctrlFieldWinmodeEnumType = 0x4

	RegisterWinctrlFieldWinmodeShift = 0
	RegisterWinctrlFieldWinmodeMask  = 0x7
)

// GetWinmode Window Monitor Mode
func (r *RegisterWinctrlType) GetWinmode() RegisterWinctrlFieldWinmodeEnumType {
	return RegisterWinctrlFieldWinmodeEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterWinctrlFieldWinmodeMask) >> RegisterWinctrlFieldWinmodeShift)
}

// SetWinmode Window Monitor Mode
func (r *RegisterWinctrlType) SetWinmode(value RegisterWinctrlFieldWinmodeEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterWinctrlFieldWinmodeMask)|(uint8(value)<<RegisterWinctrlFieldWinmodeShift))
}

// RegisterSwtrigType Software Trigger
type RegisterSwtrigType uint8

func (r *RegisterSwtrigType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSwtrigType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSwtrigType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSwtrigType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSwtrigType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterSwtrigFieldFlushShift = 0
	RegisterSwtrigFieldFlushMask  = 0x1
)

// GetFlush ADC Conversion Flush
func (r *RegisterSwtrigType) GetFlush() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSwtrigFieldFlushMask) != 0
}

// SetFlush ADC Conversion Flush
func (r *RegisterSwtrigType) SetFlush(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSwtrigFieldFlushMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSwtrigFieldFlushMask)
	}
}

const (
	RegisterSwtrigFieldStartShift = 1
	RegisterSwtrigFieldStartMask  = 0x2
)

// GetStart ADC Start Conversion
func (r *RegisterSwtrigType) GetStart() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSwtrigFieldStartMask) != 0
}

// SetStart ADC Start Conversion
func (r *RegisterSwtrigType) SetStart(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSwtrigFieldStartMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSwtrigFieldStartMask)
	}
}

// RegisterInputctrlType Input Control
type RegisterInputctrlType uint32

func (r *RegisterInputctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInputctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInputctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInputctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInputctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterInputctrlFieldMuxposEnumType uint8

const (
	// RegisterInputctrlFieldMuxposEnumPin0 ADC AIN0 Pin
	RegisterInputctrlFieldMuxposEnumPin0 RegisterInputctrlFieldMuxposEnumType = 0x0

	// RegisterInputctrlFieldMuxposEnumPin1 ADC AIN1 Pin
	RegisterInputctrlFieldMuxposEnumPin1 RegisterInputctrlFieldMuxposEnumType = 0x1

	// RegisterInputctrlFieldMuxposEnumPin2 ADC AIN2 Pin
	RegisterInputctrlFieldMuxposEnumPin2 RegisterInputctrlFieldMuxposEnumType = 0x2

	// RegisterInputctrlFieldMuxposEnumPin3 ADC AIN3 Pin
	RegisterInputctrlFieldMuxposEnumPin3 RegisterInputctrlFieldMuxposEnumType = 0x3

	// RegisterInputctrlFieldMuxposEnumPin4 ADC AIN4 Pin
	RegisterInputctrlFieldMuxposEnumPin4 RegisterInputctrlFieldMuxposEnumType = 0x4

	// RegisterInputctrlFieldMuxposEnumPin5 ADC AIN5 Pin
	RegisterInputctrlFieldMuxposEnumPin5 RegisterInputctrlFieldMuxposEnumType = 0x5

	// RegisterInputctrlFieldMuxposEnumPin6 ADC AIN6 Pin
	RegisterInputctrlFieldMuxposEnumPin6 RegisterInputctrlFieldMuxposEnumType = 0x6

	// RegisterInputctrlFieldMuxposEnumPin7 ADC AIN7 Pin
	RegisterInputctrlFieldMuxposEnumPin7 RegisterInputctrlFieldMuxposEnumType = 0x7

	// RegisterInputctrlFieldMuxposEnumPin8 ADC AIN8 Pin
	RegisterInputctrlFieldMuxposEnumPin8 RegisterInputctrlFieldMuxposEnumType = 0x8

	// RegisterInputctrlFieldMuxposEnumPin9 ADC AIN9 Pin
	RegisterInputctrlFieldMuxposEnumPin9 RegisterInputctrlFieldMuxposEnumType = 0x9

	// RegisterInputctrlFieldMuxposEnumPin10 ADC AIN10 Pin
	RegisterInputctrlFieldMuxposEnumPin10 RegisterInputctrlFieldMuxposEnumType = 0xa

	// RegisterInputctrlFieldMuxposEnumPin11 ADC AIN11 Pin
	RegisterInputctrlFieldMuxposEnumPin11 RegisterInputctrlFieldMuxposEnumType = 0xb

	// RegisterInputctrlFieldMuxposEnumPin12 ADC AIN12 Pin
	RegisterInputctrlFieldMuxposEnumPin12 RegisterInputctrlFieldMuxposEnumType = 0xc

	// RegisterInputctrlFieldMuxposEnumPin13 ADC AIN13 Pin
	RegisterInputctrlFieldMuxposEnumPin13 RegisterInputctrlFieldMuxposEnumType = 0xd

	// RegisterInputctrlFieldMuxposEnumPin14 ADC AIN14 Pin
	RegisterInputctrlFieldMuxposEnumPin14 RegisterInputctrlFieldMuxposEnumType = 0xe

	// RegisterInputctrlFieldMuxposEnumPin15 ADC AIN15 Pin
	RegisterInputctrlFieldMuxposEnumPin15 RegisterInputctrlFieldMuxposEnumType = 0xf

	// RegisterInputctrlFieldMuxposEnumPin16 ADC AIN16 Pin
	RegisterInputctrlFieldMuxposEnumPin16 RegisterInputctrlFieldMuxposEnumType = 0x10

	// RegisterInputctrlFieldMuxposEnumPin17 ADC AIN17 Pin
	RegisterInputctrlFieldMuxposEnumPin17 RegisterInputctrlFieldMuxposEnumType = 0x11

	// RegisterInputctrlFieldMuxposEnumPin18 ADC AIN18 Pin
	RegisterInputctrlFieldMuxposEnumPin18 RegisterInputctrlFieldMuxposEnumType = 0x12

	// RegisterInputctrlFieldMuxposEnumPin19 ADC AIN19 Pin
	RegisterInputctrlFieldMuxposEnumPin19 RegisterInputctrlFieldMuxposEnumType = 0x13

	// RegisterInputctrlFieldMuxposEnumTemp Temperature Reference
	RegisterInputctrlFieldMuxposEnumTemp RegisterInputctrlFieldMuxposEnumType = 0x18

	// RegisterInputctrlFieldMuxposEnumBandgap Bandgap Voltage
	RegisterInputctrlFieldMuxposEnumBandgap RegisterInputctrlFieldMuxposEnumType = 0x19

	// RegisterInputctrlFieldMuxposEnumScaledcorevcc 1/4 Scaled Core Supply
	RegisterInputctrlFieldMuxposEnumScaledcorevcc RegisterInputctrlFieldMuxposEnumType = 0x1a

	// RegisterInputctrlFieldMuxposEnumScalediovcc 1/4 Scaled I/O Supply
	RegisterInputctrlFieldMuxposEnumScalediovcc RegisterInputctrlFieldMuxposEnumType = 0x1b

	// RegisterInputctrlFieldMuxposEnumDac DAC Output
	RegisterInputctrlFieldMuxposEnumDac RegisterInputctrlFieldMuxposEnumType = 0x1c

	RegisterInputctrlFieldMuxposShift = 0
	RegisterInputctrlFieldMuxposMask  = 0x1f
)

// GetMuxpos Positive Mux Input Selection
func (r *RegisterInputctrlType) GetMuxpos() RegisterInputctrlFieldMuxposEnumType {
	return RegisterInputctrlFieldMuxposEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInputctrlFieldMuxposMask) >> RegisterInputctrlFieldMuxposShift)
}

// SetMuxpos Positive Mux Input Selection
func (r *RegisterInputctrlType) SetMuxpos(value RegisterInputctrlFieldMuxposEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputctrlFieldMuxposMask)|(uint32(value)<<RegisterInputctrlFieldMuxposShift))
}

type RegisterInputctrlFieldMuxnegEnumType uint8

const (
	// RegisterInputctrlFieldMuxnegEnumPin0 ADC AIN0 Pin
	RegisterInputctrlFieldMuxnegEnumPin0 RegisterInputctrlFieldMuxnegEnumType = 0x0

	// RegisterInputctrlFieldMuxnegEnumPin1 ADC AIN1 Pin
	RegisterInputctrlFieldMuxnegEnumPin1 RegisterInputctrlFieldMuxnegEnumType = 0x1

	// RegisterInputctrlFieldMuxnegEnumPin2 ADC AIN2 Pin
	RegisterInputctrlFieldMuxnegEnumPin2 RegisterInputctrlFieldMuxnegEnumType = 0x2

	// RegisterInputctrlFieldMuxnegEnumPin3 ADC AIN3 Pin
	RegisterInputctrlFieldMuxnegEnumPin3 RegisterInputctrlFieldMuxnegEnumType = 0x3

	// RegisterInputctrlFieldMuxnegEnumPin4 ADC AIN4 Pin
	RegisterInputctrlFieldMuxnegEnumPin4 RegisterInputctrlFieldMuxnegEnumType = 0x4

	// RegisterInputctrlFieldMuxnegEnumPin5 ADC AIN5 Pin
	RegisterInputctrlFieldMuxnegEnumPin5 RegisterInputctrlFieldMuxnegEnumType = 0x5

	// RegisterInputctrlFieldMuxnegEnumPin6 ADC AIN6 Pin
	RegisterInputctrlFieldMuxnegEnumPin6 RegisterInputctrlFieldMuxnegEnumType = 0x6

	// RegisterInputctrlFieldMuxnegEnumPin7 ADC AIN7 Pin
	RegisterInputctrlFieldMuxnegEnumPin7 RegisterInputctrlFieldMuxnegEnumType = 0x7

	// RegisterInputctrlFieldMuxnegEnumGnd Internal Ground
	RegisterInputctrlFieldMuxnegEnumGnd RegisterInputctrlFieldMuxnegEnumType = 0x18

	// RegisterInputctrlFieldMuxnegEnumIognd I/O Ground
	RegisterInputctrlFieldMuxnegEnumIognd RegisterInputctrlFieldMuxnegEnumType = 0x19

	RegisterInputctrlFieldMuxnegShift = 8
	RegisterInputctrlFieldMuxnegMask  = 0x1f00
)

// GetMuxneg Negative Mux Input Selection
func (r *RegisterInputctrlType) GetMuxneg() RegisterInputctrlFieldMuxnegEnumType {
	return RegisterInputctrlFieldMuxnegEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInputctrlFieldMuxnegMask) >> RegisterInputctrlFieldMuxnegShift)
}

// SetMuxneg Negative Mux Input Selection
func (r *RegisterInputctrlType) SetMuxneg(value RegisterInputctrlFieldMuxnegEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputctrlFieldMuxnegMask)|(uint32(value)<<RegisterInputctrlFieldMuxnegShift))
}

const (
	RegisterInputctrlFieldInputscanShift = 16
	RegisterInputctrlFieldInputscanMask  = 0xf0000
)

// GetInputscan Number of Input Channels Included in Scan
func (r *RegisterInputctrlType) GetInputscan() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInputctrlFieldInputscanMask) >> RegisterInputctrlFieldInputscanShift)
}

// SetInputscan Number of Input Channels Included in Scan
func (r *RegisterInputctrlType) SetInputscan(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputctrlFieldInputscanMask)|(uint32(value)<<RegisterInputctrlFieldInputscanShift))
}

const (
	RegisterInputctrlFieldInputoffsetShift = 20
	RegisterInputctrlFieldInputoffsetMask  = 0xf00000
)

// GetInputoffset Positive Mux Setting Offset
func (r *RegisterInputctrlType) GetInputoffset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInputctrlFieldInputoffsetMask) >> RegisterInputctrlFieldInputoffsetShift)
}

// SetInputoffset Positive Mux Setting Offset
func (r *RegisterInputctrlType) SetInputoffset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputctrlFieldInputoffsetMask)|(uint32(value)<<RegisterInputctrlFieldInputoffsetShift))
}

type RegisterInputctrlFieldGainEnumType uint8

const (
	// RegisterInputctrlFieldGainEnumV_1x 1x
	RegisterInputctrlFieldGainEnumV_1x RegisterInputctrlFieldGainEnumType = 0x0

	// RegisterInputctrlFieldGainEnumV_2x 2x
	RegisterInputctrlFieldGainEnumV_2x RegisterInputctrlFieldGainEnumType = 0x1

	// RegisterInputctrlFieldGainEnumV_4x 4x
	RegisterInputctrlFieldGainEnumV_4x RegisterInputctrlFieldGainEnumType = 0x2

	// RegisterInputctrlFieldGainEnumV_8x 8x
	RegisterInputctrlFieldGainEnumV_8x RegisterInputctrlFieldGainEnumType = 0x3

	// RegisterInputctrlFieldGainEnumV_16x 16x
	RegisterInputctrlFieldGainEnumV_16x RegisterInputctrlFieldGainEnumType = 0x4

	// RegisterInputctrlFieldGainEnumDiv2 1/2x
	RegisterInputctrlFieldGainEnumDiv2 RegisterInputctrlFieldGainEnumType = 0xf

	RegisterInputctrlFieldGainShift = 24
	RegisterInputctrlFieldGainMask  = 0xf000000
)

// GetGain Gain Factor Selection
func (r *RegisterInputctrlType) GetGain() RegisterInputctrlFieldGainEnumType {
	return RegisterInputctrlFieldGainEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterInputctrlFieldGainMask) >> RegisterInputctrlFieldGainShift)
}

// SetGain Gain Factor Selection
func (r *RegisterInputctrlType) SetGain(value RegisterInputctrlFieldGainEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputctrlFieldGainMask)|(uint32(value)<<RegisterInputctrlFieldGainShift))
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
	RegisterEvctrlFieldStarteiShift = 0
	RegisterEvctrlFieldStarteiMask  = 0x1
)

// GetStartei Start Conversion Event In
func (r *RegisterEvctrlType) GetStartei() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStarteiMask) != 0
}

// SetStartei Start Conversion Event In
func (r *RegisterEvctrlType) SetStartei(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStarteiMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStarteiMask)
	}
}

const (
	RegisterEvctrlFieldSynceiShift = 1
	RegisterEvctrlFieldSynceiMask  = 0x2
)

// GetSyncei Synchronization Event In
func (r *RegisterEvctrlType) GetSyncei() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldSynceiMask) != 0
}

// SetSyncei Synchronization Event In
func (r *RegisterEvctrlType) SetSyncei(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldSynceiMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldSynceiMask)
	}
}

const (
	RegisterEvctrlFieldResrdyeoShift = 4
	RegisterEvctrlFieldResrdyeoMask  = 0x10
)

// GetResrdyeo Result Ready Event Out
func (r *RegisterEvctrlType) GetResrdyeo() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldResrdyeoMask) != 0
}

// SetResrdyeo Result Ready Event Out
func (r *RegisterEvctrlType) SetResrdyeo(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldResrdyeoMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldResrdyeoMask)
	}
}

const (
	RegisterEvctrlFieldWinmoneoShift = 5
	RegisterEvctrlFieldWinmoneoMask  = 0x20
)

// GetWinmoneo Window Monitor Event Out
func (r *RegisterEvctrlType) GetWinmoneo() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldWinmoneoMask) != 0
}

// SetWinmoneo Window Monitor Event Out
func (r *RegisterEvctrlType) SetWinmoneo(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldWinmoneoMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldWinmoneoMask)
	}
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
	RegisterIntenclrFieldResrdyShift = 0
	RegisterIntenclrFieldResrdyMask  = 0x1
)

// GetResrdy Result Ready Interrupt Enable
func (r *RegisterIntenclrType) GetResrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldResrdyMask) != 0
}

// ClearResrdy Result Ready Interrupt Enable
//
// ClearResrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearResrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldResrdyMask)
}

const (
	RegisterIntenclrFieldOverrunShift = 1
	RegisterIntenclrFieldOverrunMask  = 0x2
)

// GetOverrun Overrun Interrupt Enable
func (r *RegisterIntenclrType) GetOverrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOverrunMask) != 0
}

// ClearOverrun Overrun Interrupt Enable
//
// ClearOverrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOverrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOverrunMask)
}

const (
	RegisterIntenclrFieldWinmonShift = 2
	RegisterIntenclrFieldWinmonMask  = 0x4
)

// GetWinmon Window Monitor Interrupt Enable
func (r *RegisterIntenclrType) GetWinmon() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldWinmonMask) != 0
}

// ClearWinmon Window Monitor Interrupt Enable
//
// ClearWinmon clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearWinmon() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldWinmonMask)
}

const (
	RegisterIntenclrFieldSyncrdyShift = 3
	RegisterIntenclrFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready Interrupt Enable
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSyncrdyMask)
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
	RegisterIntensetFieldResrdyShift = 0
	RegisterIntensetFieldResrdyMask  = 0x1
)

// GetResrdy Result Ready Interrupt Enable
func (r *RegisterIntensetType) GetResrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldResrdyMask) != 0
}

// SetResrdy Result Ready Interrupt Enable
//
// SetResrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetResrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldResrdyMask)
}

const (
	RegisterIntensetFieldOverrunShift = 1
	RegisterIntensetFieldOverrunMask  = 0x2
)

// GetOverrun Overrun Interrupt Enable
func (r *RegisterIntensetType) GetOverrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOverrunMask) != 0
}

// SetOverrun Overrun Interrupt Enable
//
// SetOverrun sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOverrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOverrunMask)
}

const (
	RegisterIntensetFieldWinmonShift = 2
	RegisterIntensetFieldWinmonMask  = 0x4
)

// GetWinmon Window Monitor Interrupt Enable
func (r *RegisterIntensetType) GetWinmon() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldWinmonMask) != 0
}

// SetWinmon Window Monitor Interrupt Enable
//
// SetWinmon sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetWinmon() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldWinmonMask)
}

const (
	RegisterIntensetFieldSyncrdyShift = 3
	RegisterIntensetFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSyncrdyMask) != 0
}

// SetSyncrdy Synchronization Ready Interrupt Enable
//
// SetSyncrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSyncrdyMask)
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
	RegisterIntflagFieldResrdyShift = 0
	RegisterIntflagFieldResrdyMask  = 0x1
)

// GetResrdy Result Ready
func (r *RegisterIntflagType) GetResrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldResrdyMask) != 0
}

// ClearResrdy Result Ready
//
// ClearResrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearResrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldResrdyMask)
}

const (
	RegisterIntflagFieldOverrunShift = 1
	RegisterIntflagFieldOverrunMask  = 0x2
)

// GetOverrun Overrun
func (r *RegisterIntflagType) GetOverrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOverrunMask) != 0
}

// ClearOverrun Overrun
//
// ClearOverrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOverrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOverrunMask)
}

const (
	RegisterIntflagFieldWinmonShift = 2
	RegisterIntflagFieldWinmonMask  = 0x4
)

// GetWinmon Window Monitor
func (r *RegisterIntflagType) GetWinmon() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldWinmonMask) != 0
}

// ClearWinmon Window Monitor
//
// ClearWinmon clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearWinmon() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldWinmonMask)
}

const (
	RegisterIntflagFieldSyncrdyShift = 3
	RegisterIntflagFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready
func (r *RegisterIntflagType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSyncrdyMask)
}

// RegisterStatusType Status
type RegisterStatusType uint8

func (r *RegisterStatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldSyncbusyShift = 7
	RegisterStatusFieldSyncbusyMask  = 0x80
)

// GetSyncbusy Synchronization Busy
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// RegisterResultType Result
type RegisterResultType uint16

func (r *RegisterResultType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterResultType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterResultType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterResultType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterResultType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterResultFieldResultShift = 0
	RegisterResultFieldResultMask  = 0xffff
)

// GetResult Result Conversion Value
func (r *RegisterResultType) GetResult() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterResultFieldResultMask) >> RegisterResultFieldResultShift)
}

// RegisterWinltType Window Monitor Lower Threshold
type RegisterWinltType uint16

func (r *RegisterWinltType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWinltType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWinltType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWinltType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWinltType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterWinltFieldWinltShift = 0
	RegisterWinltFieldWinltMask  = 0xffff
)

// GetWinlt Window Lower Threshold
func (r *RegisterWinltType) GetWinlt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterWinltFieldWinltMask) >> RegisterWinltFieldWinltShift)
}

// SetWinlt Window Lower Threshold
func (r *RegisterWinltType) SetWinlt(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterWinltFieldWinltMask)|(uint16(value)<<RegisterWinltFieldWinltShift))
}

// RegisterWinutType Window Monitor Upper Threshold
type RegisterWinutType uint16

func (r *RegisterWinutType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWinutType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWinutType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWinutType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWinutType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterWinutFieldWinutShift = 0
	RegisterWinutFieldWinutMask  = 0xffff
)

// GetWinut Window Upper Threshold
func (r *RegisterWinutType) GetWinut() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterWinutFieldWinutMask) >> RegisterWinutFieldWinutShift)
}

// SetWinut Window Upper Threshold
func (r *RegisterWinutType) SetWinut(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterWinutFieldWinutMask)|(uint16(value)<<RegisterWinutFieldWinutShift))
}

// RegisterGaincorrType Gain Correction
type RegisterGaincorrType uint16

func (r *RegisterGaincorrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterGaincorrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterGaincorrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterGaincorrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterGaincorrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterGaincorrFieldGaincorrShift = 0
	RegisterGaincorrFieldGaincorrMask  = 0xfff
)

// GetGaincorr Gain Correction Value
func (r *RegisterGaincorrType) GetGaincorr() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterGaincorrFieldGaincorrMask) >> RegisterGaincorrFieldGaincorrShift)
}

// SetGaincorr Gain Correction Value
func (r *RegisterGaincorrType) SetGaincorr(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterGaincorrFieldGaincorrMask)|(uint16(value)<<RegisterGaincorrFieldGaincorrShift))
}

// RegisterOffsetcorrType Offset Correction
type RegisterOffsetcorrType uint16

func (r *RegisterOffsetcorrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOffsetcorrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOffsetcorrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOffsetcorrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOffsetcorrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterOffsetcorrFieldOffsetcorrShift = 0
	RegisterOffsetcorrFieldOffsetcorrMask  = 0xfff
)

// GetOffsetcorr Offset Correction Value
func (r *RegisterOffsetcorrType) GetOffsetcorr() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterOffsetcorrFieldOffsetcorrMask) >> RegisterOffsetcorrFieldOffsetcorrShift)
}

// SetOffsetcorr Offset Correction Value
func (r *RegisterOffsetcorrType) SetOffsetcorr(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterOffsetcorrFieldOffsetcorrMask)|(uint16(value)<<RegisterOffsetcorrFieldOffsetcorrShift))
}

// RegisterCalibType Calibration
type RegisterCalibType uint16

func (r *RegisterCalibType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCalibType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCalibType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCalibType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCalibType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCalibFieldLinearitycalShift = 0
	RegisterCalibFieldLinearitycalMask  = 0xff
)

// GetLinearitycal Linearity Calibration Value
func (r *RegisterCalibType) GetLinearitycal() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldLinearitycalMask) >> RegisterCalibFieldLinearitycalShift)
}

// SetLinearitycal Linearity Calibration Value
func (r *RegisterCalibType) SetLinearitycal(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldLinearitycalMask)|(uint16(value)<<RegisterCalibFieldLinearitycalShift))
}

const (
	RegisterCalibFieldBiascalShift = 8
	RegisterCalibFieldBiascalMask  = 0x700
)

// GetBiascal Bias Calibration Value
func (r *RegisterCalibType) GetBiascal() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldBiascalMask) >> RegisterCalibFieldBiascalShift)
}

// SetBiascal Bias Calibration Value
func (r *RegisterCalibType) SetBiascal(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldBiascalMask)|(uint16(value)<<RegisterCalibFieldBiascalShift))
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

// GetDbgrun Debug Run
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}
