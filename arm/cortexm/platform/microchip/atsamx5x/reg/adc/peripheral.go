//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package adc

import (
	"unsafe"
	"volatile"
)

var (
	Adc0 = (*_adc)(unsafe.Pointer(uintptr(0x43001c00)))
	Adc1 = (*_adc)(unsafe.Pointer(uintptr(0x43002000)))

	Instances = [2]*_adc{
		Adc0,
		Adc1,
	}
)

type _adc struct {
	Ctrla      RegisterCtrlaType
	Evctrl     RegisterEvctrlType
	Dbgctrl    RegisterDbgctrlType
	Inputctrl  RegisterInputctrlType
	Ctrlb      RegisterCtrlbType
	Refctrl    RegisterRefctrlType
	_          [1]byte
	Avgctrl    RegisterAvgctrlType
	Sampctrl   RegisterSampctrlType
	Winlt      RegisterWinltType
	Winut      RegisterWinutType
	Gaincorr   RegisterGaincorrType
	Offsetcorr RegisterOffsetcorrType
	Swtrig     RegisterSwtrigType
	_          [23]byte
	Intenclr   RegisterIntenclrType
	Intenset   RegisterIntensetType
	Intflag    RegisterIntflagType
	Status     RegisterStatusType
	Syncbusy   RegisterSyncbusyType
	Dseqdata   RegisterDseqdataType
	Dseqctrl   RegisterDseqctrlType
	Dseqstat   RegisterDseqstatType
	Result     RegisterResultType
	_          [2]byte
	Ress       RegisterRessType
	_          [2]byte
	Calib      RegisterCalibType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint16

func (r *RegisterCtrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87fa)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87fa)&^mask)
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
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87fa)|RegisterCtrlaFieldSwrstMask)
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
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87f8)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87f8)&^RegisterCtrlaFieldEnableMask)
	}
}

type RegisterCtrlaFieldDualselEnumType uint8

const (
	// RegisterCtrlaFieldDualselEnumBoth Start event or software trigger will start a conversion on both ADCs
	RegisterCtrlaFieldDualselEnumBoth RegisterCtrlaFieldDualselEnumType = 0x0

	// RegisterCtrlaFieldDualselEnumInterleave START event or software trigger will alternatingly start a conversion on ADC0 and ADC1
	RegisterCtrlaFieldDualselEnumInterleave RegisterCtrlaFieldDualselEnumType = 0x1

	RegisterCtrlaFieldDualselShift = 3
	RegisterCtrlaFieldDualselMask  = 0x18
)

// GetDualsel Dual Mode Trigger Selection
func (r *RegisterCtrlaType) GetDualsel() RegisterCtrlaFieldDualselEnumType {
	return RegisterCtrlaFieldDualselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldDualselMask) >> RegisterCtrlaFieldDualselShift)
}

// SetDualsel Dual Mode Trigger Selection
func (r *RegisterCtrlaType) SetDualsel(value RegisterCtrlaFieldDualselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87e2)|(uint16(value)<<RegisterCtrlaFieldDualselShift))
}

const (
	RegisterCtrlaFieldSlaveenShift = 5
	RegisterCtrlaFieldSlaveenMask  = 0x20
)

// GetSlaveen Slave Enable
func (r *RegisterCtrlaType) GetSlaveen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldSlaveenMask) != 0
}

// SetSlaveen Slave Enable
func (r *RegisterCtrlaType) SetSlaveen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87da)|RegisterCtrlaFieldSlaveenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87da)&^RegisterCtrlaFieldSlaveenMask)
	}
}

const (
	RegisterCtrlaFieldRunstdbyShift = 6
	RegisterCtrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87ba)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x87ba)&^RegisterCtrlaFieldRunstdbyMask)
	}
}

const (
	RegisterCtrlaFieldOndemandShift = 7
	RegisterCtrlaFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterCtrlaType) GetOndemand() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterCtrlaType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x877a)|RegisterCtrlaFieldOndemandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x877a)&^RegisterCtrlaFieldOndemandMask)
	}
}

type RegisterCtrlaFieldPrescalerEnumType uint8

const (
	// RegisterCtrlaFieldPrescalerEnumDiv2 Peripheral clock divided by 2
	RegisterCtrlaFieldPrescalerEnumDiv2 RegisterCtrlaFieldPrescalerEnumType = 0x0

	// RegisterCtrlaFieldPrescalerEnumDiv4 Peripheral clock divided by 4
	RegisterCtrlaFieldPrescalerEnumDiv4 RegisterCtrlaFieldPrescalerEnumType = 0x1

	// RegisterCtrlaFieldPrescalerEnumDiv8 Peripheral clock divided by 8
	RegisterCtrlaFieldPrescalerEnumDiv8 RegisterCtrlaFieldPrescalerEnumType = 0x2

	// RegisterCtrlaFieldPrescalerEnumDiv16 Peripheral clock divided by 16
	RegisterCtrlaFieldPrescalerEnumDiv16 RegisterCtrlaFieldPrescalerEnumType = 0x3

	// RegisterCtrlaFieldPrescalerEnumDiv32 Peripheral clock divided by 32
	RegisterCtrlaFieldPrescalerEnumDiv32 RegisterCtrlaFieldPrescalerEnumType = 0x4

	// RegisterCtrlaFieldPrescalerEnumDiv64 Peripheral clock divided by 64
	RegisterCtrlaFieldPrescalerEnumDiv64 RegisterCtrlaFieldPrescalerEnumType = 0x5

	// RegisterCtrlaFieldPrescalerEnumDiv128 Peripheral clock divided by 128
	RegisterCtrlaFieldPrescalerEnumDiv128 RegisterCtrlaFieldPrescalerEnumType = 0x6

	// RegisterCtrlaFieldPrescalerEnumDiv256 Peripheral clock divided by 256
	RegisterCtrlaFieldPrescalerEnumDiv256 RegisterCtrlaFieldPrescalerEnumType = 0x7

	RegisterCtrlaFieldPrescalerShift = 8
	RegisterCtrlaFieldPrescalerMask  = 0x700
)

// GetPrescaler Prescaler Configuration
func (r *RegisterCtrlaType) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler Configuration
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x80fa)|(uint16(value)<<RegisterCtrlaFieldPrescalerShift))
}

const (
	RegisterCtrlaFieldR2rShift = 15
	RegisterCtrlaFieldR2rMask  = 0x8000
)

// GetR2r Rail to Rail Operation Enable
func (r *RegisterCtrlaType) GetR2r() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldR2rMask) != 0
}

// SetR2r Rail to Rail Operation Enable
func (r *RegisterCtrlaType) SetR2r(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7fa)|RegisterCtrlaFieldR2rMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7fa)&^RegisterCtrlaFieldR2rMask)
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
	RegisterEvctrlFieldFlusheiShift = 0
	RegisterEvctrlFieldFlusheiMask  = 0x1
)

// GetFlushei Flush Event Input Enable
func (r *RegisterEvctrlType) GetFlushei() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldFlusheiMask) != 0
}

// SetFlushei Flush Event Input Enable
func (r *RegisterEvctrlType) SetFlushei(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldFlusheiMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldFlusheiMask)
	}
}

const (
	RegisterEvctrlFieldStarteiShift = 1
	RegisterEvctrlFieldStarteiMask  = 0x2
)

// GetStartei Start Conversion Event Input Enable
func (r *RegisterEvctrlType) GetStartei() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStarteiMask) != 0
}

// SetStartei Start Conversion Event Input Enable
func (r *RegisterEvctrlType) SetStartei(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStarteiMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStarteiMask)
	}
}

const (
	RegisterEvctrlFieldFlushinvShift = 2
	RegisterEvctrlFieldFlushinvMask  = 0x4
)

// GetFlushinv Flush Event Invert Enable
func (r *RegisterEvctrlType) GetFlushinv() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldFlushinvMask) != 0
}

// SetFlushinv Flush Event Invert Enable
func (r *RegisterEvctrlType) SetFlushinv(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldFlushinvMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldFlushinvMask)
	}
}

const (
	RegisterEvctrlFieldStartinvShift = 3
	RegisterEvctrlFieldStartinvMask  = 0x8
)

// GetStartinv Start Conversion Event Invert Enable
func (r *RegisterEvctrlType) GetStartinv() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldStartinvMask) != 0
}

// SetStartinv Start Conversion Event Invert Enable
func (r *RegisterEvctrlType) SetStartinv(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldStartinvMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldStartinvMask)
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

// RegisterInputctrlType Input Control
type RegisterInputctrlType uint16

func (r *RegisterInputctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterInputctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterInputctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterInputctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterInputctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterInputctrlFieldMuxposEnumType uint8

const (
	// RegisterInputctrlFieldMuxposEnumAin0 ADC AIN0 Pin
	RegisterInputctrlFieldMuxposEnumAin0 RegisterInputctrlFieldMuxposEnumType = 0x0

	// RegisterInputctrlFieldMuxposEnumAin1 ADC AIN1 Pin
	RegisterInputctrlFieldMuxposEnumAin1 RegisterInputctrlFieldMuxposEnumType = 0x1

	// RegisterInputctrlFieldMuxposEnumAin2 ADC AIN2 Pin
	RegisterInputctrlFieldMuxposEnumAin2 RegisterInputctrlFieldMuxposEnumType = 0x2

	// RegisterInputctrlFieldMuxposEnumAin3 ADC AIN3 Pin
	RegisterInputctrlFieldMuxposEnumAin3 RegisterInputctrlFieldMuxposEnumType = 0x3

	// RegisterInputctrlFieldMuxposEnumAin4 ADC AIN4 Pin
	RegisterInputctrlFieldMuxposEnumAin4 RegisterInputctrlFieldMuxposEnumType = 0x4

	// RegisterInputctrlFieldMuxposEnumAin5 ADC AIN5 Pin
	RegisterInputctrlFieldMuxposEnumAin5 RegisterInputctrlFieldMuxposEnumType = 0x5

	// RegisterInputctrlFieldMuxposEnumAin6 ADC AIN6 Pin
	RegisterInputctrlFieldMuxposEnumAin6 RegisterInputctrlFieldMuxposEnumType = 0x6

	// RegisterInputctrlFieldMuxposEnumAin7 ADC AIN7 Pin
	RegisterInputctrlFieldMuxposEnumAin7 RegisterInputctrlFieldMuxposEnumType = 0x7

	// RegisterInputctrlFieldMuxposEnumAin8 ADC AIN8 Pin
	RegisterInputctrlFieldMuxposEnumAin8 RegisterInputctrlFieldMuxposEnumType = 0x8

	// RegisterInputctrlFieldMuxposEnumAin9 ADC AIN9 Pin
	RegisterInputctrlFieldMuxposEnumAin9 RegisterInputctrlFieldMuxposEnumType = 0x9

	// RegisterInputctrlFieldMuxposEnumAin10 ADC AIN10 Pin
	RegisterInputctrlFieldMuxposEnumAin10 RegisterInputctrlFieldMuxposEnumType = 0xa

	// RegisterInputctrlFieldMuxposEnumAin11 ADC AIN11 Pin
	RegisterInputctrlFieldMuxposEnumAin11 RegisterInputctrlFieldMuxposEnumType = 0xb

	// RegisterInputctrlFieldMuxposEnumAin12 ADC AIN12 Pin
	RegisterInputctrlFieldMuxposEnumAin12 RegisterInputctrlFieldMuxposEnumType = 0xc

	// RegisterInputctrlFieldMuxposEnumAin13 ADC AIN13 Pin
	RegisterInputctrlFieldMuxposEnumAin13 RegisterInputctrlFieldMuxposEnumType = 0xd

	// RegisterInputctrlFieldMuxposEnumAin14 ADC AIN14 Pin
	RegisterInputctrlFieldMuxposEnumAin14 RegisterInputctrlFieldMuxposEnumType = 0xe

	// RegisterInputctrlFieldMuxposEnumAin15 ADC AIN15 Pin
	RegisterInputctrlFieldMuxposEnumAin15 RegisterInputctrlFieldMuxposEnumType = 0xf

	// RegisterInputctrlFieldMuxposEnumAin16 ADC AIN16 Pin
	RegisterInputctrlFieldMuxposEnumAin16 RegisterInputctrlFieldMuxposEnumType = 0x10

	// RegisterInputctrlFieldMuxposEnumAin17 ADC AIN17 Pin
	RegisterInputctrlFieldMuxposEnumAin17 RegisterInputctrlFieldMuxposEnumType = 0x11

	// RegisterInputctrlFieldMuxposEnumAin18 ADC AIN18 Pin
	RegisterInputctrlFieldMuxposEnumAin18 RegisterInputctrlFieldMuxposEnumType = 0x12

	// RegisterInputctrlFieldMuxposEnumAin19 ADC AIN19 Pin
	RegisterInputctrlFieldMuxposEnumAin19 RegisterInputctrlFieldMuxposEnumType = 0x13

	// RegisterInputctrlFieldMuxposEnumAin20 ADC AIN20 Pin
	RegisterInputctrlFieldMuxposEnumAin20 RegisterInputctrlFieldMuxposEnumType = 0x14

	// RegisterInputctrlFieldMuxposEnumAin21 ADC AIN21 Pin
	RegisterInputctrlFieldMuxposEnumAin21 RegisterInputctrlFieldMuxposEnumType = 0x15

	// RegisterInputctrlFieldMuxposEnumAin22 ADC AIN22 Pin
	RegisterInputctrlFieldMuxposEnumAin22 RegisterInputctrlFieldMuxposEnumType = 0x16

	// RegisterInputctrlFieldMuxposEnumAin23 ADC AIN23 Pin
	RegisterInputctrlFieldMuxposEnumAin23 RegisterInputctrlFieldMuxposEnumType = 0x17

	// RegisterInputctrlFieldMuxposEnumScaledcorevcc 1/4 Scaled Core Supply
	RegisterInputctrlFieldMuxposEnumScaledcorevcc RegisterInputctrlFieldMuxposEnumType = 0x18

	// RegisterInputctrlFieldMuxposEnumScaledvbat 1/4 Scaled VBAT Supply
	RegisterInputctrlFieldMuxposEnumScaledvbat RegisterInputctrlFieldMuxposEnumType = 0x19

	// RegisterInputctrlFieldMuxposEnumScalediovcc 1/4 Scaled I/O Supply
	RegisterInputctrlFieldMuxposEnumScalediovcc RegisterInputctrlFieldMuxposEnumType = 0x1a

	// RegisterInputctrlFieldMuxposEnumBandgap Bandgap Voltage
	RegisterInputctrlFieldMuxposEnumBandgap RegisterInputctrlFieldMuxposEnumType = 0x1b

	// RegisterInputctrlFieldMuxposEnumPtat Temperature Sensor
	RegisterInputctrlFieldMuxposEnumPtat RegisterInputctrlFieldMuxposEnumType = 0x1c

	// RegisterInputctrlFieldMuxposEnumCtat Temperature Sensor
	RegisterInputctrlFieldMuxposEnumCtat RegisterInputctrlFieldMuxposEnumType = 0x1d

	// RegisterInputctrlFieldMuxposEnumDac DAC Output
	RegisterInputctrlFieldMuxposEnumDac RegisterInputctrlFieldMuxposEnumType = 0x1e

	// RegisterInputctrlFieldMuxposEnumPtc PTC output (only on ADC0)
	RegisterInputctrlFieldMuxposEnumPtc RegisterInputctrlFieldMuxposEnumType = 0x1f

	RegisterInputctrlFieldMuxposShift = 0
	RegisterInputctrlFieldMuxposMask  = 0x1f
)

// GetMuxpos Positive Mux Input Selection
func (r *RegisterInputctrlType) GetMuxpos() RegisterInputctrlFieldMuxposEnumType {
	return RegisterInputctrlFieldMuxposEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterInputctrlFieldMuxposMask) >> RegisterInputctrlFieldMuxposShift)
}

// SetMuxpos Positive Mux Input Selection
func (r *RegisterInputctrlType) SetMuxpos(value RegisterInputctrlFieldMuxposEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterInputctrlFieldMuxposMask)|(uint16(value)<<RegisterInputctrlFieldMuxposShift))
}

const (
	RegisterInputctrlFieldDiffmodeShift = 7
	RegisterInputctrlFieldDiffmodeMask  = 0x80
)

// GetDiffmode Differential Mode
func (r *RegisterInputctrlType) GetDiffmode() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterInputctrlFieldDiffmodeMask) != 0
}

// SetDiffmode Differential Mode
func (r *RegisterInputctrlType) SetDiffmode(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterInputctrlFieldDiffmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterInputctrlFieldDiffmodeMask)
	}
}

type RegisterInputctrlFieldMuxnegEnumType uint8

const (
	// RegisterInputctrlFieldMuxnegEnumAin0 ADC AIN0 Pin
	RegisterInputctrlFieldMuxnegEnumAin0 RegisterInputctrlFieldMuxnegEnumType = 0x0

	// RegisterInputctrlFieldMuxnegEnumAin1 ADC AIN1 Pin
	RegisterInputctrlFieldMuxnegEnumAin1 RegisterInputctrlFieldMuxnegEnumType = 0x1

	// RegisterInputctrlFieldMuxnegEnumAin2 ADC AIN2 Pin
	RegisterInputctrlFieldMuxnegEnumAin2 RegisterInputctrlFieldMuxnegEnumType = 0x2

	// RegisterInputctrlFieldMuxnegEnumAin3 ADC AIN3 Pin
	RegisterInputctrlFieldMuxnegEnumAin3 RegisterInputctrlFieldMuxnegEnumType = 0x3

	// RegisterInputctrlFieldMuxnegEnumAin4 ADC AIN4 Pin
	RegisterInputctrlFieldMuxnegEnumAin4 RegisterInputctrlFieldMuxnegEnumType = 0x4

	// RegisterInputctrlFieldMuxnegEnumAin5 ADC AIN5 Pin
	RegisterInputctrlFieldMuxnegEnumAin5 RegisterInputctrlFieldMuxnegEnumType = 0x5

	// RegisterInputctrlFieldMuxnegEnumAin6 ADC AIN6 Pin
	RegisterInputctrlFieldMuxnegEnumAin6 RegisterInputctrlFieldMuxnegEnumType = 0x6

	// RegisterInputctrlFieldMuxnegEnumAin7 ADC AIN7 Pin
	RegisterInputctrlFieldMuxnegEnumAin7 RegisterInputctrlFieldMuxnegEnumType = 0x7

	// RegisterInputctrlFieldMuxnegEnumGnd Internal Ground
	RegisterInputctrlFieldMuxnegEnumGnd RegisterInputctrlFieldMuxnegEnumType = 0x18

	RegisterInputctrlFieldMuxnegShift = 8
	RegisterInputctrlFieldMuxnegMask  = 0x1f00
)

// GetMuxneg Negative Mux Input Selection
func (r *RegisterInputctrlType) GetMuxneg() RegisterInputctrlFieldMuxnegEnumType {
	return RegisterInputctrlFieldMuxnegEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterInputctrlFieldMuxnegMask) >> RegisterInputctrlFieldMuxnegShift)
}

// SetMuxneg Negative Mux Input Selection
func (r *RegisterInputctrlType) SetMuxneg(value RegisterInputctrlFieldMuxnegEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterInputctrlFieldMuxnegMask)|(uint16(value)<<RegisterInputctrlFieldMuxnegShift))
}

const (
	RegisterInputctrlFieldDseqstopShift = 15
	RegisterInputctrlFieldDseqstopMask  = 0x8000
)

// GetDseqstop Stop DMA Sequencing
func (r *RegisterInputctrlType) GetDseqstop() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterInputctrlFieldDseqstopMask) != 0
}

// SetDseqstop Stop DMA Sequencing
func (r *RegisterInputctrlType) SetDseqstop(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterInputctrlFieldDseqstopMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterInputctrlFieldDseqstopMask)
	}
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
	RegisterCtrlbFieldLeftadjShift = 0
	RegisterCtrlbFieldLeftadjMask  = 0x1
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
	RegisterCtrlbFieldFreerunShift = 1
	RegisterCtrlbFieldFreerunMask  = 0x2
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
	RegisterCtrlbFieldCorrenShift = 2
	RegisterCtrlbFieldCorrenMask  = 0x4
)

// GetCorren Digital Correction Logic Enable
func (r *RegisterCtrlbType) GetCorren() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldCorrenMask) != 0
}

// SetCorren Digital Correction Logic Enable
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

	// RegisterCtrlbFieldResselEnumV_16bit For averaging mode output
	RegisterCtrlbFieldResselEnumV_16bit RegisterCtrlbFieldResselEnumType = 0x1

	// RegisterCtrlbFieldResselEnumV_10bit 10-bit result
	RegisterCtrlbFieldResselEnumV_10bit RegisterCtrlbFieldResselEnumType = 0x2

	// RegisterCtrlbFieldResselEnumV_8bit 8-bit result
	RegisterCtrlbFieldResselEnumV_8bit RegisterCtrlbFieldResselEnumType = 0x3

	RegisterCtrlbFieldResselShift = 3
	RegisterCtrlbFieldResselMask  = 0x18
)

// GetRessel Conversion Result Resolution
func (r *RegisterCtrlbType) GetRessel() RegisterCtrlbFieldResselEnumType {
	return RegisterCtrlbFieldResselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldResselMask) >> RegisterCtrlbFieldResselShift)
}

// SetRessel Conversion Result Resolution
func (r *RegisterCtrlbType) SetRessel(value RegisterCtrlbFieldResselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldResselMask)|(uint16(value)<<RegisterCtrlbFieldResselShift))
}

type RegisterCtrlbFieldWinmodeEnumType uint8

const (
	// RegisterCtrlbFieldWinmodeEnumDisable No window mode (default)
	RegisterCtrlbFieldWinmodeEnumDisable RegisterCtrlbFieldWinmodeEnumType = 0x0

	// RegisterCtrlbFieldWinmodeEnumMode1 RESULT > WINLT
	RegisterCtrlbFieldWinmodeEnumMode1 RegisterCtrlbFieldWinmodeEnumType = 0x1

	// RegisterCtrlbFieldWinmodeEnumMode2 RESULT < WINUT
	RegisterCtrlbFieldWinmodeEnumMode2 RegisterCtrlbFieldWinmodeEnumType = 0x2

	// RegisterCtrlbFieldWinmodeEnumMode3 WINLT < RESULT < WINUT
	RegisterCtrlbFieldWinmodeEnumMode3 RegisterCtrlbFieldWinmodeEnumType = 0x3

	// RegisterCtrlbFieldWinmodeEnumMode4 !(WINLT < RESULT < WINUT)
	RegisterCtrlbFieldWinmodeEnumMode4 RegisterCtrlbFieldWinmodeEnumType = 0x4

	RegisterCtrlbFieldWinmodeShift = 8
	RegisterCtrlbFieldWinmodeMask  = 0x700
)

// GetWinmode Window Monitor Mode
func (r *RegisterCtrlbType) GetWinmode() RegisterCtrlbFieldWinmodeEnumType {
	return RegisterCtrlbFieldWinmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldWinmodeMask) >> RegisterCtrlbFieldWinmodeShift)
}

// SetWinmode Window Monitor Mode
func (r *RegisterCtrlbType) SetWinmode(value RegisterCtrlbFieldWinmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldWinmodeMask)|(uint16(value)<<RegisterCtrlbFieldWinmodeShift))
}

const (
	RegisterCtrlbFieldWinssShift = 11
	RegisterCtrlbFieldWinssMask  = 0x800
)

// GetWinss Window Single Sample
func (r *RegisterCtrlbType) GetWinss() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlbFieldWinssMask) != 0
}

// SetWinss Window Single Sample
func (r *RegisterCtrlbType) SetWinss(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlbFieldWinssMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldWinssMask)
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
	// RegisterRefctrlFieldRefselEnumIntref Internal Bandgap Reference
	RegisterRefctrlFieldRefselEnumIntref RegisterRefctrlFieldRefselEnumType = 0x0

	// RegisterRefctrlFieldRefselEnumIntvcc0 1/2 VDDANA
	RegisterRefctrlFieldRefselEnumIntvcc0 RegisterRefctrlFieldRefselEnumType = 0x2

	// RegisterRefctrlFieldRefselEnumIntvcc1 VDDANA
	RegisterRefctrlFieldRefselEnumIntvcc1 RegisterRefctrlFieldRefselEnumType = 0x3

	// RegisterRefctrlFieldRefselEnumArefa External Reference
	RegisterRefctrlFieldRefselEnumArefa RegisterRefctrlFieldRefselEnumType = 0x4

	// RegisterRefctrlFieldRefselEnumArefb External Reference
	RegisterRefctrlFieldRefselEnumArefb RegisterRefctrlFieldRefselEnumType = 0x5

	// RegisterRefctrlFieldRefselEnumArefc External Reference (only on ADC1)
	RegisterRefctrlFieldRefselEnumArefc RegisterRefctrlFieldRefselEnumType = 0x6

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

// RegisterSampctrlType Sample Time Control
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

const (
	RegisterSampctrlFieldOffcompShift = 7
	RegisterSampctrlFieldOffcompMask  = 0x80
)

// GetOffcomp Comparator Offset Compensation Enable
func (r *RegisterSampctrlType) GetOffcomp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSampctrlFieldOffcompMask) != 0
}

// SetOffcomp Comparator Offset Compensation Enable
func (r *RegisterSampctrlType) SetOffcomp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSampctrlFieldOffcompMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSampctrlFieldOffcompMask)
	}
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

// GetStart Start ADC Conversion
func (r *RegisterSwtrigType) GetStart() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSwtrigFieldStartMask) != 0
}

// SetStart Start ADC Conversion
func (r *RegisterSwtrigType) SetStart(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSwtrigFieldStartMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSwtrigFieldStartMask)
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

// GetResrdy Result Ready Interrupt Disable
func (r *RegisterIntenclrType) GetResrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldResrdyMask) != 0
}

// ClearResrdy Result Ready Interrupt Disable
//
// ClearResrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearResrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldResrdyMask)
}

const (
	RegisterIntenclrFieldOverrunShift = 1
	RegisterIntenclrFieldOverrunMask  = 0x2
)

// GetOverrun Overrun Interrupt Disable
func (r *RegisterIntenclrType) GetOverrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOverrunMask) != 0
}

// ClearOverrun Overrun Interrupt Disable
//
// ClearOverrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOverrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOverrunMask)
}

const (
	RegisterIntenclrFieldWinmonShift = 2
	RegisterIntenclrFieldWinmonMask  = 0x4
)

// GetWinmon Window Monitor Interrupt Disable
func (r *RegisterIntenclrType) GetWinmon() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldWinmonMask) != 0
}

// ClearWinmon Window Monitor Interrupt Disable
//
// ClearWinmon clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearWinmon() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldWinmonMask)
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

// GetResrdy Result Ready Interrupt Flag
func (r *RegisterIntflagType) GetResrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldResrdyMask) != 0
}

// ClearResrdy Result Ready Interrupt Flag
//
// ClearResrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearResrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldResrdyMask)
}

const (
	RegisterIntflagFieldOverrunShift = 1
	RegisterIntflagFieldOverrunMask  = 0x2
)

// GetOverrun Overrun Interrupt Flag
func (r *RegisterIntflagType) GetOverrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOverrunMask) != 0
}

// ClearOverrun Overrun Interrupt Flag
//
// ClearOverrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOverrun() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOverrunMask)
}

const (
	RegisterIntflagFieldWinmonShift = 2
	RegisterIntflagFieldWinmonMask  = 0x4
)

// GetWinmon Window Monitor Interrupt Flag
func (r *RegisterIntflagType) GetWinmon() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldWinmonMask) != 0
}

// ClearWinmon Window Monitor Interrupt Flag
//
// ClearWinmon clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearWinmon() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldWinmonMask)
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
	RegisterStatusFieldAdcbusyShift = 0
	RegisterStatusFieldAdcbusyMask  = 0x1
)

// GetAdcbusy ADC Busy Status
func (r *RegisterStatusType) GetAdcbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldAdcbusyMask) != 0
}

const (
	RegisterStatusFieldWccShift = 2
	RegisterStatusFieldWccMask  = 0xfc
)

// GetWcc Window Comparator Counter
func (r *RegisterStatusType) GetWcc() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldWccMask) >> RegisterStatusFieldWccShift)
}

// RegisterSyncbusyType Synchronization Busy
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

// GetSwrst SWRST Synchronization Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable ENABLE Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldInputctrlShift = 2
	RegisterSyncbusyFieldInputctrlMask  = 0x4
)

// GetInputctrl Input Control Synchronization Busy
func (r *RegisterSyncbusyType) GetInputctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldInputctrlMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 3
	RegisterSyncbusyFieldCtrlbMask  = 0x8
)

// GetCtrlb Control B Synchronization Busy
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldRefctrlShift = 4
	RegisterSyncbusyFieldRefctrlMask  = 0x10
)

// GetRefctrl Reference Control Synchronization Busy
func (r *RegisterSyncbusyType) GetRefctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldRefctrlMask) != 0
}

const (
	RegisterSyncbusyFieldAvgctrlShift = 5
	RegisterSyncbusyFieldAvgctrlMask  = 0x20
)

// GetAvgctrl Average Control Synchronization Busy
func (r *RegisterSyncbusyType) GetAvgctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldAvgctrlMask) != 0
}

const (
	RegisterSyncbusyFieldSampctrlShift = 6
	RegisterSyncbusyFieldSampctrlMask  = 0x40
)

// GetSampctrl Sampling Time Control Synchronization Busy
func (r *RegisterSyncbusyType) GetSampctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSampctrlMask) != 0
}

const (
	RegisterSyncbusyFieldWinltShift = 7
	RegisterSyncbusyFieldWinltMask  = 0x80
)

// GetWinlt Window Monitor Lower Threshold Synchronization Busy
func (r *RegisterSyncbusyType) GetWinlt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWinltMask) != 0
}

const (
	RegisterSyncbusyFieldWinutShift = 8
	RegisterSyncbusyFieldWinutMask  = 0x100
)

// GetWinut Window Monitor Upper Threshold Synchronization Busy
func (r *RegisterSyncbusyType) GetWinut() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldWinutMask) != 0
}

const (
	RegisterSyncbusyFieldGaincorrShift = 9
	RegisterSyncbusyFieldGaincorrMask  = 0x200
)

// GetGaincorr Gain Correction Synchronization Busy
func (r *RegisterSyncbusyType) GetGaincorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldGaincorrMask) != 0
}

const (
	RegisterSyncbusyFieldOffsetcorrShift = 10
	RegisterSyncbusyFieldOffsetcorrMask  = 0x400
)

// GetOffsetcorr Offset Correction Synchronization Busy
func (r *RegisterSyncbusyType) GetOffsetcorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldOffsetcorrMask) != 0
}

const (
	RegisterSyncbusyFieldSwtrigShift = 11
	RegisterSyncbusyFieldSwtrigMask  = 0x800
)

// GetSwtrig Software Trigger Synchronization Busy
func (r *RegisterSyncbusyType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwtrigMask) != 0
}

// RegisterDseqdataType DMA Sequencial Data
type RegisterDseqdataType uint32

func (r *RegisterDseqdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDseqdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDseqdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDseqdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDseqdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDseqdataFieldDataShift = 0
	RegisterDseqdataFieldDataMask  = 0xffffffff
)

// SetData DMA Sequential Data
func (r *RegisterDseqdataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDseqdataFieldDataMask)|(uint32(value)<<RegisterDseqdataFieldDataShift))
}

// RegisterDseqctrlType DMA Sequential Control
type RegisterDseqctrlType uint32

func (r *RegisterDseqctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDseqctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDseqctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDseqctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDseqctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDseqctrlFieldInputctrlShift = 0
	RegisterDseqctrlFieldInputctrlMask  = 0x1
)

// GetInputctrl Input Control
func (r *RegisterDseqctrlType) GetInputctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldInputctrlMask) != 0
}

// SetInputctrl Input Control
func (r *RegisterDseqctrlType) SetInputctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldInputctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldInputctrlMask)
	}
}

const (
	RegisterDseqctrlFieldCtrlbShift = 1
	RegisterDseqctrlFieldCtrlbMask  = 0x2
)

// GetCtrlb Control B
func (r *RegisterDseqctrlType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldCtrlbMask) != 0
}

// SetCtrlb Control B
func (r *RegisterDseqctrlType) SetCtrlb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldCtrlbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldCtrlbMask)
	}
}

const (
	RegisterDseqctrlFieldRefctrlShift = 2
	RegisterDseqctrlFieldRefctrlMask  = 0x4
)

// GetRefctrl Reference Control
func (r *RegisterDseqctrlType) GetRefctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldRefctrlMask) != 0
}

// SetRefctrl Reference Control
func (r *RegisterDseqctrlType) SetRefctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldRefctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldRefctrlMask)
	}
}

const (
	RegisterDseqctrlFieldAvgctrlShift = 3
	RegisterDseqctrlFieldAvgctrlMask  = 0x8
)

// GetAvgctrl Average Control
func (r *RegisterDseqctrlType) GetAvgctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldAvgctrlMask) != 0
}

// SetAvgctrl Average Control
func (r *RegisterDseqctrlType) SetAvgctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldAvgctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldAvgctrlMask)
	}
}

const (
	RegisterDseqctrlFieldSampctrlShift = 4
	RegisterDseqctrlFieldSampctrlMask  = 0x10
)

// GetSampctrl Sampling Time Control
func (r *RegisterDseqctrlType) GetSampctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldSampctrlMask) != 0
}

// SetSampctrl Sampling Time Control
func (r *RegisterDseqctrlType) SetSampctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldSampctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldSampctrlMask)
	}
}

const (
	RegisterDseqctrlFieldWinltShift = 5
	RegisterDseqctrlFieldWinltMask  = 0x20
)

// GetWinlt Window Monitor Lower Threshold
func (r *RegisterDseqctrlType) GetWinlt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldWinltMask) != 0
}

// SetWinlt Window Monitor Lower Threshold
func (r *RegisterDseqctrlType) SetWinlt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldWinltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldWinltMask)
	}
}

const (
	RegisterDseqctrlFieldWinutShift = 6
	RegisterDseqctrlFieldWinutMask  = 0x40
)

// GetWinut Window Monitor Upper Threshold
func (r *RegisterDseqctrlType) GetWinut() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldWinutMask) != 0
}

// SetWinut Window Monitor Upper Threshold
func (r *RegisterDseqctrlType) SetWinut(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldWinutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldWinutMask)
	}
}

const (
	RegisterDseqctrlFieldGaincorrShift = 7
	RegisterDseqctrlFieldGaincorrMask  = 0x80
)

// GetGaincorr Gain Correction
func (r *RegisterDseqctrlType) GetGaincorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldGaincorrMask) != 0
}

// SetGaincorr Gain Correction
func (r *RegisterDseqctrlType) SetGaincorr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldGaincorrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldGaincorrMask)
	}
}

const (
	RegisterDseqctrlFieldOffsetcorrShift = 8
	RegisterDseqctrlFieldOffsetcorrMask  = 0x100
)

// GetOffsetcorr Offset Correction
func (r *RegisterDseqctrlType) GetOffsetcorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldOffsetcorrMask) != 0
}

// SetOffsetcorr Offset Correction
func (r *RegisterDseqctrlType) SetOffsetcorr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldOffsetcorrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldOffsetcorrMask)
	}
}

const (
	RegisterDseqctrlFieldAutostartShift = 31
	RegisterDseqctrlFieldAutostartMask  = 0x80000000
)

// GetAutostart ADC Auto-Start Conversion
func (r *RegisterDseqctrlType) GetAutostart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqctrlFieldAutostartMask) != 0
}

// SetAutostart ADC Auto-Start Conversion
func (r *RegisterDseqctrlType) SetAutostart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDseqctrlFieldAutostartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDseqctrlFieldAutostartMask)
	}
}

// RegisterDseqstatType DMA Sequencial Status
type RegisterDseqstatType uint32

func (r *RegisterDseqstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDseqstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDseqstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDseqstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDseqstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDseqstatFieldInputctrlShift = 0
	RegisterDseqstatFieldInputctrlMask  = 0x1
)

// GetInputctrl Input Control
func (r *RegisterDseqstatType) GetInputctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldInputctrlMask) != 0
}

const (
	RegisterDseqstatFieldCtrlbShift = 1
	RegisterDseqstatFieldCtrlbMask  = 0x2
)

// GetCtrlb Control B
func (r *RegisterDseqstatType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldCtrlbMask) != 0
}

const (
	RegisterDseqstatFieldRefctrlShift = 2
	RegisterDseqstatFieldRefctrlMask  = 0x4
)

// GetRefctrl Reference Control
func (r *RegisterDseqstatType) GetRefctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldRefctrlMask) != 0
}

const (
	RegisterDseqstatFieldAvgctrlShift = 3
	RegisterDseqstatFieldAvgctrlMask  = 0x8
)

// GetAvgctrl Average Control
func (r *RegisterDseqstatType) GetAvgctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldAvgctrlMask) != 0
}

const (
	RegisterDseqstatFieldSampctrlShift = 4
	RegisterDseqstatFieldSampctrlMask  = 0x10
)

// GetSampctrl Sampling Time Control
func (r *RegisterDseqstatType) GetSampctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldSampctrlMask) != 0
}

const (
	RegisterDseqstatFieldWinltShift = 5
	RegisterDseqstatFieldWinltMask  = 0x20
)

// GetWinlt Window Monitor Lower Threshold
func (r *RegisterDseqstatType) GetWinlt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldWinltMask) != 0
}

const (
	RegisterDseqstatFieldWinutShift = 6
	RegisterDseqstatFieldWinutMask  = 0x40
)

// GetWinut Window Monitor Upper Threshold
func (r *RegisterDseqstatType) GetWinut() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldWinutMask) != 0
}

const (
	RegisterDseqstatFieldGaincorrShift = 7
	RegisterDseqstatFieldGaincorrMask  = 0x80
)

// GetGaincorr Gain Correction
func (r *RegisterDseqstatType) GetGaincorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldGaincorrMask) != 0
}

const (
	RegisterDseqstatFieldOffsetcorrShift = 8
	RegisterDseqstatFieldOffsetcorrMask  = 0x100
)

// GetOffsetcorr Offset Correction
func (r *RegisterDseqstatType) GetOffsetcorr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldOffsetcorrMask) != 0
}

const (
	RegisterDseqstatFieldBusyShift = 31
	RegisterDseqstatFieldBusyMask  = 0x80000000
)

// GetBusy DMA Sequencing Busy
func (r *RegisterDseqstatType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDseqstatFieldBusyMask) != 0
}

// RegisterResultType Result Conversion Value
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

// RegisterRessType Last Sample Result
type RegisterRessType uint16

func (r *RegisterRessType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRessType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRessType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRessType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRessType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRessFieldRessShift = 0
	RegisterRessFieldRessMask  = 0xffff
)

// GetRess Last ADC conversion result
func (r *RegisterRessType) GetRess() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRessFieldRessMask) >> RegisterRessFieldRessShift)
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
	RegisterCalibFieldBiascompShift = 0
	RegisterCalibFieldBiascompMask  = 0x7
)

// GetBiascomp Bias Comparator Scaling
func (r *RegisterCalibType) GetBiascomp() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldBiascompMask) >> RegisterCalibFieldBiascompShift)
}

// SetBiascomp Bias Comparator Scaling
func (r *RegisterCalibType) SetBiascomp(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldBiascompMask)|(uint16(value)<<RegisterCalibFieldBiascompShift))
}

const (
	RegisterCalibFieldBiasr2rShift = 4
	RegisterCalibFieldBiasr2rMask  = 0x70
)

// GetBiasr2r Bias R2R Ampli scaling
func (r *RegisterCalibType) GetBiasr2r() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldBiasr2rMask) >> RegisterCalibFieldBiasr2rShift)
}

// SetBiasr2r Bias R2R Ampli scaling
func (r *RegisterCalibType) SetBiasr2r(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldBiasr2rMask)|(uint16(value)<<RegisterCalibFieldBiasr2rShift))
}

const (
	RegisterCalibFieldBiasrefbufShift = 8
	RegisterCalibFieldBiasrefbufMask  = 0x700
)

// GetBiasrefbuf Bias Reference Buffer Scaling
func (r *RegisterCalibType) GetBiasrefbuf() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCalibFieldBiasrefbufMask) >> RegisterCalibFieldBiasrefbufShift)
}

// SetBiasrefbuf Bias Reference Buffer Scaling
func (r *RegisterCalibType) SetBiasrefbuf(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCalibFieldBiasrefbufMask)|(uint16(value)<<RegisterCalibFieldBiasrefbufShift))
}
