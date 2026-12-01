//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package pdec

import (
	"unsafe"
	"volatile"
)

var (
	Pdec = (*_pdec)(unsafe.Pointer(uintptr(0x42001c00)))
)

type _pdec struct {
	Ctrla     RegisterCtrlaType
	Ctrlbclr  RegisterCtrlbclrType
	Ctrlbset  RegisterCtrlbsetType
	Evctrl    RegisterEvctrlType
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	_         [1]byte
	Status    RegisterStatusType
	_         [1]byte
	Dbgctrl   RegisterDbgctrlType
	Syncbusy  RegisterSyncbusyType
	Presc     RegisterPrescType
	Filter    RegisterFilterType
	_         [2]byte
	Prescbuf  RegisterPrescbufType
	Filterbuf RegisterFilterbufType
	_         [2]byte
	Count     RegisterCountType
	Cc        [2]RegisterCcType
	_         [8]byte
	Ccbuf     [2]RegisterCcbufType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint32

func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
func (r *RegisterCtrlaType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSwrstMask)
	}
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldEnableMask)
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumQdec QDEC operating mode
	RegisterCtrlaFieldModeEnumQdec RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumHall HALL operating mode
	RegisterCtrlaFieldModeEnumHall RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumCounter COUNTER operating mode
	RegisterCtrlaFieldModeEnumCounter RegisterCtrlaFieldModeEnumType = 0x2

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0xc
)

// GetMode Operation Mode
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Operation Mode
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldModeMask)|(uint32(value)<<RegisterCtrlaFieldModeShift))
}

const (
	RegisterCtrlaFieldRunstdbyShift = 6
	RegisterCtrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldRunstdbyMask)
	}
}

type RegisterCtrlaFieldConfEnumType uint8

const (
	// RegisterCtrlaFieldConfEnumX4 Quadrature decoder direction
	RegisterCtrlaFieldConfEnumX4 RegisterCtrlaFieldConfEnumType = 0x0

	// RegisterCtrlaFieldConfEnumX4s Secure Quadrature decoder direction
	RegisterCtrlaFieldConfEnumX4s RegisterCtrlaFieldConfEnumType = 0x1

	// RegisterCtrlaFieldConfEnumX2 Decoder direction
	RegisterCtrlaFieldConfEnumX2 RegisterCtrlaFieldConfEnumType = 0x2

	// RegisterCtrlaFieldConfEnumX2s Secure decoder direction
	RegisterCtrlaFieldConfEnumX2s RegisterCtrlaFieldConfEnumType = 0x3

	// RegisterCtrlaFieldConfEnumAutoc Auto correction mode
	RegisterCtrlaFieldConfEnumAutoc RegisterCtrlaFieldConfEnumType = 0x4

	RegisterCtrlaFieldConfShift = 8
	RegisterCtrlaFieldConfMask  = 0x700
)

// GetConf PDEC Configuration
func (r *RegisterCtrlaType) GetConf() RegisterCtrlaFieldConfEnumType {
	return RegisterCtrlaFieldConfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldConfMask) >> RegisterCtrlaFieldConfShift)
}

// SetConf PDEC Configuration
func (r *RegisterCtrlaType) SetConf(value RegisterCtrlaFieldConfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldConfMask)|(uint32(value)<<RegisterCtrlaFieldConfShift))
}

const (
	RegisterCtrlaFieldAlockShift = 11
	RegisterCtrlaFieldAlockMask  = 0x800
)

// GetAlock Auto Lock
func (r *RegisterCtrlaType) GetAlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAlockMask) != 0
}

// SetAlock Auto Lock
func (r *RegisterCtrlaType) SetAlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldAlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldAlockMask)
	}
}

const (
	RegisterCtrlaFieldSwapShift = 14
	RegisterCtrlaFieldSwapMask  = 0x4000
)

// GetSwap PDEC Phase A and B Swap
func (r *RegisterCtrlaType) GetSwap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwapMask) != 0
}

// SetSwap PDEC Phase A and B Swap
func (r *RegisterCtrlaType) SetSwap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldSwapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldSwapMask)
	}
}

const (
	RegisterCtrlaFieldPerenShift = 15
	RegisterCtrlaFieldPerenMask  = 0x8000
)

// GetPeren Period Enable
func (r *RegisterCtrlaType) GetPeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPerenMask) != 0
}

// SetPeren Period Enable
func (r *RegisterCtrlaType) SetPeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPerenMask)
	}
}

const (
	RegisterCtrlaFieldPinen0Shift = 16
	RegisterCtrlaFieldPinen0Mask  = 0x10000
)

// GetPinen0 PDEC Input From Pin 0 Enable
func (r *RegisterCtrlaType) GetPinen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen0Mask) != 0
}

// SetPinen0 PDEC Input From Pin 0 Enable
func (r *RegisterCtrlaType) SetPinen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinen0Mask)
	}
}

const (
	RegisterCtrlaFieldPinen1Shift = 17
	RegisterCtrlaFieldPinen1Mask  = 0x20000
)

// GetPinen1 PDEC Input From Pin 1 Enable
func (r *RegisterCtrlaType) GetPinen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen1Mask) != 0
}

// SetPinen1 PDEC Input From Pin 1 Enable
func (r *RegisterCtrlaType) SetPinen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinen1Mask)
	}
}

const (
	RegisterCtrlaFieldPinen2Shift = 18
	RegisterCtrlaFieldPinen2Mask  = 0x40000
)

// GetPinen2 PDEC Input From Pin 2 Enable
func (r *RegisterCtrlaType) GetPinen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinen2Mask) != 0
}

// SetPinen2 PDEC Input From Pin 2 Enable
func (r *RegisterCtrlaType) SetPinen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinen2Mask)
	}
}

const (
	RegisterCtrlaFieldPinven0Shift = 20
	RegisterCtrlaFieldPinven0Mask  = 0x100000
)

// GetPinven0 IO Pin 0 Invert Enable
func (r *RegisterCtrlaType) GetPinven0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven0Mask) != 0
}

// SetPinven0 IO Pin 0 Invert Enable
func (r *RegisterCtrlaType) SetPinven0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinven0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinven0Mask)
	}
}

const (
	RegisterCtrlaFieldPinven1Shift = 21
	RegisterCtrlaFieldPinven1Mask  = 0x200000
)

// GetPinven1 IO Pin 1 Invert Enable
func (r *RegisterCtrlaType) GetPinven1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven1Mask) != 0
}

// SetPinven1 IO Pin 1 Invert Enable
func (r *RegisterCtrlaType) SetPinven1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinven1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinven1Mask)
	}
}

const (
	RegisterCtrlaFieldPinven2Shift = 22
	RegisterCtrlaFieldPinven2Mask  = 0x400000
)

// GetPinven2 IO Pin 2 Invert Enable
func (r *RegisterCtrlaType) GetPinven2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPinven2Mask) != 0
}

// SetPinven2 IO Pin 2 Invert Enable
func (r *RegisterCtrlaType) SetPinven2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlaFieldPinven2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldPinven2Mask)
	}
}

const (
	RegisterCtrlaFieldAngularShift = 24
	RegisterCtrlaFieldAngularMask  = 0x7000000
)

// GetAngular Angular Counter Length
func (r *RegisterCtrlaType) GetAngular() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAngularMask) >> RegisterCtrlaFieldAngularShift)
}

// SetAngular Angular Counter Length
func (r *RegisterCtrlaType) SetAngular(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldAngularMask)|(uint32(value)<<RegisterCtrlaFieldAngularShift))
}

const (
	RegisterCtrlaFieldMaxcmpShift = 28
	RegisterCtrlaFieldMaxcmpMask  = 0xf0000000
)

// GetMaxcmp Maximum Consecutive Missing Pulses
func (r *RegisterCtrlaType) GetMaxcmp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldMaxcmpMask) >> RegisterCtrlaFieldMaxcmpShift)
}

// SetMaxcmp Maximum Consecutive Missing Pulses
func (r *RegisterCtrlaType) SetMaxcmp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlaFieldMaxcmpMask)|(uint32(value)<<RegisterCtrlaFieldMaxcmpShift))
}

// RegisterCtrlbclrType Control B Clear
type RegisterCtrlbclrType uint8

func (r *RegisterCtrlbclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlbclrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlbclrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlbclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbclrFieldLupdShift = 1
	RegisterCtrlbclrFieldLupdMask  = 0x2
)

// GetLupd Lock Update
func (r *RegisterCtrlbclrType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldLupdMask) != 0
}

// SetLupd Lock Update
func (r *RegisterCtrlbclrType) SetLupd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbclrFieldLupdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbclrFieldLupdMask)
	}
}

type RegisterCtrlbclrFieldCmdEnumType uint8

const (
	// RegisterCtrlbclrFieldCmdEnumNone No action
	RegisterCtrlbclrFieldCmdEnumNone RegisterCtrlbclrFieldCmdEnumType = 0x0

	// RegisterCtrlbclrFieldCmdEnumRetrigger Force a counter restart or retrigger
	RegisterCtrlbclrFieldCmdEnumRetrigger RegisterCtrlbclrFieldCmdEnumType = 0x1

	// RegisterCtrlbclrFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbclrFieldCmdEnumUpdate RegisterCtrlbclrFieldCmdEnumType = 0x2

	// RegisterCtrlbclrFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbclrFieldCmdEnumReadsync RegisterCtrlbclrFieldCmdEnumType = 0x3

	// RegisterCtrlbclrFieldCmdEnumStart Start QDEC/HALL
	RegisterCtrlbclrFieldCmdEnumStart RegisterCtrlbclrFieldCmdEnumType = 0x4

	// RegisterCtrlbclrFieldCmdEnumStop Stop QDEC/HALL
	RegisterCtrlbclrFieldCmdEnumStop RegisterCtrlbclrFieldCmdEnumType = 0x5

	RegisterCtrlbclrFieldCmdShift = 5
	RegisterCtrlbclrFieldCmdMask  = 0xe0
)

// GetCmd Command
func (r *RegisterCtrlbclrType) GetCmd() RegisterCtrlbclrFieldCmdEnumType {
	return RegisterCtrlbclrFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldCmdMask) >> RegisterCtrlbclrFieldCmdShift)
}

// SetCmd Command
func (r *RegisterCtrlbclrType) SetCmd(value RegisterCtrlbclrFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbclrFieldCmdMask)|(uint8(value)<<RegisterCtrlbclrFieldCmdShift))
}

// RegisterCtrlbsetType Control B Set
type RegisterCtrlbsetType uint8

func (r *RegisterCtrlbsetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbsetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlbsetType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlbsetType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlbsetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbsetFieldLupdShift = 1
	RegisterCtrlbsetFieldLupdMask  = 0x2
)

// GetLupd Lock Update
func (r *RegisterCtrlbsetType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldLupdMask) != 0
}

// SetLupd Lock Update
func (r *RegisterCtrlbsetType) SetLupd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlbsetFieldLupdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbsetFieldLupdMask)
	}
}

type RegisterCtrlbsetFieldCmdEnumType uint8

const (
	// RegisterCtrlbsetFieldCmdEnumNone No action
	RegisterCtrlbsetFieldCmdEnumNone RegisterCtrlbsetFieldCmdEnumType = 0x0

	// RegisterCtrlbsetFieldCmdEnumRetrigger Force a counter restart or retrigger
	RegisterCtrlbsetFieldCmdEnumRetrigger RegisterCtrlbsetFieldCmdEnumType = 0x1

	// RegisterCtrlbsetFieldCmdEnumUpdate Force update of double buffered registers
	RegisterCtrlbsetFieldCmdEnumUpdate RegisterCtrlbsetFieldCmdEnumType = 0x2

	// RegisterCtrlbsetFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbsetFieldCmdEnumReadsync RegisterCtrlbsetFieldCmdEnumType = 0x3

	// RegisterCtrlbsetFieldCmdEnumStart Start QDEC/HALL
	RegisterCtrlbsetFieldCmdEnumStart RegisterCtrlbsetFieldCmdEnumType = 0x4

	// RegisterCtrlbsetFieldCmdEnumStop Stop QDEC/HALL
	RegisterCtrlbsetFieldCmdEnumStop RegisterCtrlbsetFieldCmdEnumType = 0x5

	RegisterCtrlbsetFieldCmdShift = 5
	RegisterCtrlbsetFieldCmdMask  = 0xe0
)

// GetCmd Command
func (r *RegisterCtrlbsetType) GetCmd() RegisterCtrlbsetFieldCmdEnumType {
	return RegisterCtrlbsetFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldCmdMask) >> RegisterCtrlbsetFieldCmdShift)
}

// SetCmd Command
func (r *RegisterCtrlbsetType) SetCmd(value RegisterCtrlbsetFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCtrlbsetFieldCmdMask)|(uint8(value)<<RegisterCtrlbsetFieldCmdShift))
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint16

func (r *RegisterEvctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEvctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEvctrlFieldEvactEnumType uint8

const (
	// RegisterEvctrlFieldEvactEnumOff Event action disabled
	RegisterEvctrlFieldEvactEnumOff RegisterEvctrlFieldEvactEnumType = 0x0

	// RegisterEvctrlFieldEvactEnumRetrigger Start, restart or retrigger on event
	RegisterEvctrlFieldEvactEnumRetrigger RegisterEvctrlFieldEvactEnumType = 0x1

	// RegisterEvctrlFieldEvactEnumCount Count on event
	RegisterEvctrlFieldEvactEnumCount RegisterEvctrlFieldEvactEnumType = 0x2

	RegisterEvctrlFieldEvactShift = 0
	RegisterEvctrlFieldEvactMask  = 0x3
)

// GetEvact Event Action
func (r *RegisterEvctrlType) GetEvact() RegisterEvctrlFieldEvactEnumType {
	return RegisterEvctrlFieldEvactEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEvactMask) >> RegisterEvctrlFieldEvactShift)
}

// SetEvact Event Action
func (r *RegisterEvctrlType) SetEvact(value RegisterEvctrlFieldEvactEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEvactMask)|(uint16(value)<<RegisterEvctrlFieldEvactShift))
}

const (
	RegisterEvctrlFieldEvinvShift = 2
	RegisterEvctrlFieldEvinvMask  = 0x1c
)

// GetEvinv Inverted Event Input Enable
func (r *RegisterEvctrlType) GetEvinv() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEvinvMask) >> RegisterEvctrlFieldEvinvShift)
}

// SetEvinv Inverted Event Input Enable
func (r *RegisterEvctrlType) SetEvinv(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEvinvMask)|(uint16(value)<<RegisterEvctrlFieldEvinvShift))
}

const (
	RegisterEvctrlFieldEveiShift = 5
	RegisterEvctrlFieldEveiMask  = 0xe0
)

// GetEvei Event Input Enable
func (r *RegisterEvctrlType) GetEvei() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEveiMask) >> RegisterEvctrlFieldEveiShift)
}

// SetEvei Event Input Enable
func (r *RegisterEvctrlType) SetEvei(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEveiMask)|(uint16(value)<<RegisterEvctrlFieldEveiShift))
}

const (
	RegisterEvctrlFieldOvfeoShift = 8
	RegisterEvctrlFieldOvfeoMask  = 0x100
)

// GetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow/Underflow Output Event Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldErreoShift = 9
	RegisterEvctrlFieldErreoMask  = 0x200
)

// GetErreo Error Output Event Enable
func (r *RegisterEvctrlType) GetErreo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldErreoMask) != 0
}

// SetErreo Error Output Event Enable
func (r *RegisterEvctrlType) SetErreo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldErreoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldErreoMask)
	}
}

const (
	RegisterEvctrlFieldDireoShift = 10
	RegisterEvctrlFieldDireoMask  = 0x400
)

// GetDireo Direction Output Event Enable
func (r *RegisterEvctrlType) GetDireo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldDireoMask) != 0
}

// SetDireo Direction Output Event Enable
func (r *RegisterEvctrlType) SetDireo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldDireoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldDireoMask)
	}
}

const (
	RegisterEvctrlFieldVlceoShift = 11
	RegisterEvctrlFieldVlceoMask  = 0x800
)

// GetVlceo Velocity Output Event Enable
func (r *RegisterEvctrlType) GetVlceo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldVlceoMask) != 0
}

// SetVlceo Velocity Output Event Enable
func (r *RegisterEvctrlType) SetVlceo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldVlceoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldVlceoMask)
	}
}

const (
	RegisterEvctrlFieldMceo0Shift = 12
	RegisterEvctrlFieldMceo0Mask  = 0x1000
)

// GetMceo0 Match Channel 0 Event Output Enable
func (r *RegisterEvctrlType) GetMceo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo0Mask) != 0
}

// SetMceo0 Match Channel 0 Event Output Enable
func (r *RegisterEvctrlType) SetMceo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo0Mask)
	}
}

const (
	RegisterEvctrlFieldMceo1Shift = 13
	RegisterEvctrlFieldMceo1Mask  = 0x2000
)

// GetMceo1 Match Channel 1 Event Output Enable
func (r *RegisterEvctrlType) GetMceo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo1Mask) != 0
}

// SetMceo1 Match Channel 1 Event Output Enable
func (r *RegisterEvctrlType) SetMceo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo1Mask)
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

func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldOvfShift = 0
	RegisterIntenclrFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow Interrupt Disable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// SetOvf Overflow/Underflow Interrupt Disable
func (r *RegisterIntenclrType) SetOvf(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldOvfMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldOvfMask)
	}
}

const (
	RegisterIntenclrFieldErrShift = 1
	RegisterIntenclrFieldErrMask  = 0x2
)

// GetErr Error Interrupt Disable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// SetErr Error Interrupt Disable
func (r *RegisterIntenclrType) SetErr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldErrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldErrMask)
	}
}

const (
	RegisterIntenclrFieldDirShift = 2
	RegisterIntenclrFieldDirMask  = 0x4
)

// GetDir Direction Interrupt Disable
func (r *RegisterIntenclrType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDirMask) != 0
}

// SetDir Direction Interrupt Disable
func (r *RegisterIntenclrType) SetDir(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldDirMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldDirMask)
	}
}

const (
	RegisterIntenclrFieldVlcShift = 3
	RegisterIntenclrFieldVlcMask  = 0x8
)

// GetVlc Velocity Interrupt Disable
func (r *RegisterIntenclrType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldVlcMask) != 0
}

// SetVlc Velocity Interrupt Disable
func (r *RegisterIntenclrType) SetVlc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldVlcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldVlcMask)
	}
}

const (
	RegisterIntenclrFieldMc0Shift = 4
	RegisterIntenclrFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match Disable
func (r *RegisterIntenclrType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc0Mask) != 0
}

// SetMc0 Channel 0 Compare Match Disable
func (r *RegisterIntenclrType) SetMc0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldMc0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldMc0Mask)
	}
}

const (
	RegisterIntenclrFieldMc1Shift = 5
	RegisterIntenclrFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match Disable
func (r *RegisterIntenclrType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc1Mask) != 0
}

// SetMc1 Channel 1 Compare Match Disable
func (r *RegisterIntenclrType) SetMc1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldMc1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldMc1Mask)
	}
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterIntensetType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldOvfShift = 0
	RegisterIntensetFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow/Underflow Interrupt Enable
func (r *RegisterIntensetType) SetOvf(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldOvfMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldOvfMask)
	}
}

const (
	RegisterIntensetFieldErrShift = 1
	RegisterIntensetFieldErrMask  = 0x2
)

// GetErr Error Interrupt Enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr Error Interrupt Enable
func (r *RegisterIntensetType) SetErr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldErrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldErrMask)
	}
}

const (
	RegisterIntensetFieldDirShift = 2
	RegisterIntensetFieldDirMask  = 0x4
)

// GetDir Direction Interrupt Enable
func (r *RegisterIntensetType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDirMask) != 0
}

// SetDir Direction Interrupt Enable
func (r *RegisterIntensetType) SetDir(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldDirMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldDirMask)
	}
}

const (
	RegisterIntensetFieldVlcShift = 3
	RegisterIntensetFieldVlcMask  = 0x8
)

// GetVlc Velocity Interrupt Enable
func (r *RegisterIntensetType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldVlcMask) != 0
}

// SetVlc Velocity Interrupt Enable
func (r *RegisterIntensetType) SetVlc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldVlcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldVlcMask)
	}
}

const (
	RegisterIntensetFieldMc0Shift = 4
	RegisterIntensetFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match Enable
func (r *RegisterIntensetType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc0Mask) != 0
}

// SetMc0 Channel 0 Compare Match Enable
func (r *RegisterIntensetType) SetMc0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldMc0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldMc0Mask)
	}
}

const (
	RegisterIntensetFieldMc1Shift = 5
	RegisterIntensetFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match Enable
func (r *RegisterIntensetType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc1Mask) != 0
}

// SetMc1 Channel 1 Compare Match Enable
func (r *RegisterIntensetType) SetMc1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldMc1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldMc1Mask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldOvfShift = 0
	RegisterIntflagFieldOvfMask  = 0x1
)

// GetOvf Overflow/Underflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// SetOvf Overflow/Underflow
func (r *RegisterIntflagType) SetOvf(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldOvfMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldOvfMask)
	}
}

const (
	RegisterIntflagFieldErrShift = 1
	RegisterIntflagFieldErrMask  = 0x2
)

// GetErr Error
func (r *RegisterIntflagType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrMask) != 0
}

// SetErr Error
func (r *RegisterIntflagType) SetErr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldErrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldErrMask)
	}
}

const (
	RegisterIntflagFieldDirShift = 2
	RegisterIntflagFieldDirMask  = 0x4
)

// GetDir Direction Change
func (r *RegisterIntflagType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDirMask) != 0
}

// SetDir Direction Change
func (r *RegisterIntflagType) SetDir(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldDirMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldDirMask)
	}
}

const (
	RegisterIntflagFieldVlcShift = 3
	RegisterIntflagFieldVlcMask  = 0x8
)

// GetVlc Velocity
func (r *RegisterIntflagType) GetVlc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldVlcMask) != 0
}

// SetVlc Velocity
func (r *RegisterIntflagType) SetVlc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldVlcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldVlcMask)
	}
}

const (
	RegisterIntflagFieldMc0Shift = 4
	RegisterIntflagFieldMc0Mask  = 0x10
)

// GetMc0 Channel 0 Compare Match
func (r *RegisterIntflagType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc0Mask) != 0
}

// SetMc0 Channel 0 Compare Match
func (r *RegisterIntflagType) SetMc0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldMc0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldMc0Mask)
	}
}

const (
	RegisterIntflagFieldMc1Shift = 5
	RegisterIntflagFieldMc1Mask  = 0x20
)

// GetMc1 Channel 1 Compare Match
func (r *RegisterIntflagType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc1Mask) != 0
}

// SetMc1 Channel 1 Compare Match
func (r *RegisterIntflagType) SetMc1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldMc1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldMc1Mask)
	}
}

// RegisterStatusType Status
type RegisterStatusType uint16

func (r *RegisterStatusType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterStatusType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldQerrShift = 0
	RegisterStatusFieldQerrMask  = 0x1
)

// GetQerr Quadrature Error Flag
func (r *RegisterStatusType) GetQerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldQerrMask) != 0
}

// SetQerr Quadrature Error Flag
func (r *RegisterStatusType) SetQerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldQerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldQerrMask)
	}
}

const (
	RegisterStatusFieldIdxerrShift = 1
	RegisterStatusFieldIdxerrMask  = 0x2
)

// GetIdxerr Index Error Flag
func (r *RegisterStatusType) GetIdxerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldIdxerrMask) != 0
}

// SetIdxerr Index Error Flag
func (r *RegisterStatusType) SetIdxerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldIdxerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldIdxerrMask)
	}
}

const (
	RegisterStatusFieldMperrShift = 2
	RegisterStatusFieldMperrMask  = 0x4
)

// GetMperr Missing Pulse Error flag
func (r *RegisterStatusType) GetMperr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldMperrMask) != 0
}

// SetMperr Missing Pulse Error flag
func (r *RegisterStatusType) SetMperr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldMperrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldMperrMask)
	}
}

const (
	RegisterStatusFieldWinerrShift = 4
	RegisterStatusFieldWinerrMask  = 0x10
)

// GetWinerr Window Error Flag
func (r *RegisterStatusType) GetWinerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldWinerrMask) != 0
}

// SetWinerr Window Error Flag
func (r *RegisterStatusType) SetWinerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldWinerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldWinerrMask)
	}
}

const (
	RegisterStatusFieldHerrShift = 5
	RegisterStatusFieldHerrMask  = 0x20
)

// GetHerr Hall Error Flag
func (r *RegisterStatusType) GetHerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldHerrMask) != 0
}

// SetHerr Hall Error Flag
func (r *RegisterStatusType) SetHerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldHerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldHerrMask)
	}
}

const (
	RegisterStatusFieldStopShift = 6
	RegisterStatusFieldStopMask  = 0x40
)

// GetStop Stop
func (r *RegisterStatusType) GetStop() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldStopMask) != 0
}

// SetStop Stop
func (r *RegisterStatusType) SetStop(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldStopMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldStopMask)
	}
}

const (
	RegisterStatusFieldDirShift = 7
	RegisterStatusFieldDirMask  = 0x80
)

// GetDir Direction Status Flag
func (r *RegisterStatusType) GetDir() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldDirMask) != 0
}

// SetDir Direction Status Flag
func (r *RegisterStatusType) SetDir(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldDirMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldDirMask)
	}
}

const (
	RegisterStatusFieldPrescbufvShift = 8
	RegisterStatusFieldPrescbufvMask  = 0x100
)

// GetPrescbufv Prescaler Buffer Valid
func (r *RegisterStatusType) GetPrescbufv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPrescbufvMask) != 0
}

// SetPrescbufv Prescaler Buffer Valid
func (r *RegisterStatusType) SetPrescbufv(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldPrescbufvMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldPrescbufvMask)
	}
}

const (
	RegisterStatusFieldFilterbufvShift = 9
	RegisterStatusFieldFilterbufvMask  = 0x200
)

// GetFilterbufv Filter Buffer Valid
func (r *RegisterStatusType) GetFilterbufv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldFilterbufvMask) != 0
}

// SetFilterbufv Filter Buffer Valid
func (r *RegisterStatusType) SetFilterbufv(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldFilterbufvMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldFilterbufvMask)
	}
}

const (
	RegisterStatusFieldCcbufv0Shift = 12
	RegisterStatusFieldCcbufv0Mask  = 0x1000
)

// GetCcbufv0 Compare Channel 0 Buffer Valid
func (r *RegisterStatusType) GetCcbufv0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCcbufv0Mask) != 0
}

// SetCcbufv0 Compare Channel 0 Buffer Valid
func (r *RegisterStatusType) SetCcbufv0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldCcbufv0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldCcbufv0Mask)
	}
}

const (
	RegisterStatusFieldCcbufv1Shift = 13
	RegisterStatusFieldCcbufv1Mask  = 0x2000
)

// GetCcbufv1 Compare Channel 1 Buffer Valid
func (r *RegisterStatusType) GetCcbufv1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldCcbufv1Mask) != 0
}

// SetCcbufv1 Compare Channel 1 Buffer Valid
func (r *RegisterStatusType) SetCcbufv1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldCcbufv1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldCcbufv1Mask)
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

// GetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterSyncbusyType Synchronization Status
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

// GetSwrst Software Reset Synchronization Busy
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable Enable Synchronization Busy
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 2
	RegisterSyncbusyFieldCtrlbMask  = 0x4
)

// GetCtrlb Control B Synchronization Busy
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldStatusShift = 3
	RegisterSyncbusyFieldStatusMask  = 0x8
)

// GetStatus Status Synchronization Busy
func (r *RegisterSyncbusyType) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldStatusMask) != 0
}

const (
	RegisterSyncbusyFieldPrescShift = 4
	RegisterSyncbusyFieldPrescMask  = 0x10
)

// GetPresc Prescaler Synchronization Busy
func (r *RegisterSyncbusyType) GetPresc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPrescMask) != 0
}

const (
	RegisterSyncbusyFieldFilterShift = 5
	RegisterSyncbusyFieldFilterMask  = 0x20
)

// GetFilter Filter Synchronization Busy
func (r *RegisterSyncbusyType) GetFilter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldFilterMask) != 0
}

const (
	RegisterSyncbusyFieldCountShift = 6
	RegisterSyncbusyFieldCountMask  = 0x40
)

// GetCount Count Synchronization Busy
func (r *RegisterSyncbusyType) GetCount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountMask) != 0
}

const (
	RegisterSyncbusyFieldCc0Shift = 7
	RegisterSyncbusyFieldCc0Mask  = 0x80
)

// GetCc0 Compare Channel 0 Synchronization Busy
func (r *RegisterSyncbusyType) GetCc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc0Mask) != 0
}

const (
	RegisterSyncbusyFieldCc1Shift = 8
	RegisterSyncbusyFieldCc1Mask  = 0x100
)

// GetCc1 Compare Channel 1 Synchronization Busy
func (r *RegisterSyncbusyType) GetCc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc1Mask) != 0
}

// RegisterPrescType Prescaler Value
type RegisterPrescType uint8

func (r *RegisterPrescType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPrescType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPrescType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPrescType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPrescType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPrescFieldPrescEnumType uint8

const (
	// RegisterPrescFieldPrescEnumDiv1 No division
	RegisterPrescFieldPrescEnumDiv1 RegisterPrescFieldPrescEnumType = 0x0

	// RegisterPrescFieldPrescEnumDiv2 Divide by 2
	RegisterPrescFieldPrescEnumDiv2 RegisterPrescFieldPrescEnumType = 0x1

	// RegisterPrescFieldPrescEnumDiv4 Divide by 4
	RegisterPrescFieldPrescEnumDiv4 RegisterPrescFieldPrescEnumType = 0x2

	// RegisterPrescFieldPrescEnumDiv8 Divide by 8
	RegisterPrescFieldPrescEnumDiv8 RegisterPrescFieldPrescEnumType = 0x3

	// RegisterPrescFieldPrescEnumDiv16 Divide by 16
	RegisterPrescFieldPrescEnumDiv16 RegisterPrescFieldPrescEnumType = 0x4

	// RegisterPrescFieldPrescEnumDiv32 Divide by 32
	RegisterPrescFieldPrescEnumDiv32 RegisterPrescFieldPrescEnumType = 0x5

	// RegisterPrescFieldPrescEnumDiv64 Divide by 64
	RegisterPrescFieldPrescEnumDiv64 RegisterPrescFieldPrescEnumType = 0x6

	// RegisterPrescFieldPrescEnumDiv128 Divide by 128
	RegisterPrescFieldPrescEnumDiv128 RegisterPrescFieldPrescEnumType = 0x7

	// RegisterPrescFieldPrescEnumDiv256 Divide by 256
	RegisterPrescFieldPrescEnumDiv256 RegisterPrescFieldPrescEnumType = 0x8

	// RegisterPrescFieldPrescEnumDiv512 Divide by 512
	RegisterPrescFieldPrescEnumDiv512 RegisterPrescFieldPrescEnumType = 0x9

	// RegisterPrescFieldPrescEnumDiv1024 Divide by 1024
	RegisterPrescFieldPrescEnumDiv1024 RegisterPrescFieldPrescEnumType = 0xa

	RegisterPrescFieldPrescShift = 0
	RegisterPrescFieldPrescMask  = 0xf
)

// GetPresc Prescaler Value
func (r *RegisterPrescType) GetPresc() RegisterPrescFieldPrescEnumType {
	return RegisterPrescFieldPrescEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPrescFieldPrescMask) >> RegisterPrescFieldPrescShift)
}

// SetPresc Prescaler Value
func (r *RegisterPrescType) SetPresc(value RegisterPrescFieldPrescEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPrescFieldPrescMask)|(uint8(value)<<RegisterPrescFieldPrescShift))
}

// RegisterFilterType Filter Value
type RegisterFilterType uint8

func (r *RegisterFilterType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFilterType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFilterType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFilterType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFilterType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFilterFieldFilterShift = 0
	RegisterFilterFieldFilterMask  = 0xff
)

// GetFilter Filter Value
func (r *RegisterFilterType) GetFilter() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFilterFieldFilterMask) >> RegisterFilterFieldFilterShift)
}

// SetFilter Filter Value
func (r *RegisterFilterType) SetFilter(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFilterFieldFilterMask)|(uint8(value)<<RegisterFilterFieldFilterShift))
}

// RegisterPrescbufType Prescaler Buffer Value
type RegisterPrescbufType uint8

func (r *RegisterPrescbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPrescbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPrescbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPrescbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPrescbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPrescbufFieldPrescbufEnumType uint8

const (
	// RegisterPrescbufFieldPrescbufEnumDiv1 No division
	RegisterPrescbufFieldPrescbufEnumDiv1 RegisterPrescbufFieldPrescbufEnumType = 0x0

	// RegisterPrescbufFieldPrescbufEnumDiv2 Divide by 2
	RegisterPrescbufFieldPrescbufEnumDiv2 RegisterPrescbufFieldPrescbufEnumType = 0x1

	// RegisterPrescbufFieldPrescbufEnumDiv4 Divide by 4
	RegisterPrescbufFieldPrescbufEnumDiv4 RegisterPrescbufFieldPrescbufEnumType = 0x2

	// RegisterPrescbufFieldPrescbufEnumDiv8 Divide by 8
	RegisterPrescbufFieldPrescbufEnumDiv8 RegisterPrescbufFieldPrescbufEnumType = 0x3

	// RegisterPrescbufFieldPrescbufEnumDiv16 Divide by 16
	RegisterPrescbufFieldPrescbufEnumDiv16 RegisterPrescbufFieldPrescbufEnumType = 0x4

	// RegisterPrescbufFieldPrescbufEnumDiv32 Divide by 32
	RegisterPrescbufFieldPrescbufEnumDiv32 RegisterPrescbufFieldPrescbufEnumType = 0x5

	// RegisterPrescbufFieldPrescbufEnumDiv64 Divide by 64
	RegisterPrescbufFieldPrescbufEnumDiv64 RegisterPrescbufFieldPrescbufEnumType = 0x6

	// RegisterPrescbufFieldPrescbufEnumDiv128 Divide by 128
	RegisterPrescbufFieldPrescbufEnumDiv128 RegisterPrescbufFieldPrescbufEnumType = 0x7

	// RegisterPrescbufFieldPrescbufEnumDiv256 Divide by 256
	RegisterPrescbufFieldPrescbufEnumDiv256 RegisterPrescbufFieldPrescbufEnumType = 0x8

	// RegisterPrescbufFieldPrescbufEnumDiv512 Divide by 512
	RegisterPrescbufFieldPrescbufEnumDiv512 RegisterPrescbufFieldPrescbufEnumType = 0x9

	// RegisterPrescbufFieldPrescbufEnumDiv1024 Divide by 1024
	RegisterPrescbufFieldPrescbufEnumDiv1024 RegisterPrescbufFieldPrescbufEnumType = 0xa

	RegisterPrescbufFieldPrescbufShift = 0
	RegisterPrescbufFieldPrescbufMask  = 0xf
)

// GetPrescbuf Prescaler Buffer Value
func (r *RegisterPrescbufType) GetPrescbuf() RegisterPrescbufFieldPrescbufEnumType {
	return RegisterPrescbufFieldPrescbufEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPrescbufFieldPrescbufMask) >> RegisterPrescbufFieldPrescbufShift)
}

// SetPrescbuf Prescaler Buffer Value
func (r *RegisterPrescbufType) SetPrescbuf(value RegisterPrescbufFieldPrescbufEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPrescbufFieldPrescbufMask)|(uint8(value)<<RegisterPrescbufFieldPrescbufShift))
}

// RegisterFilterbufType Filter Buffer Value
type RegisterFilterbufType uint8

func (r *RegisterFilterbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterFilterbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterFilterbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterFilterbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterFilterbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterFilterbufFieldFilterbufShift = 0
	RegisterFilterbufFieldFilterbufMask  = 0xff
)

// GetFilterbuf Filter Buffer Value
func (r *RegisterFilterbufType) GetFilterbuf() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterFilterbufFieldFilterbufMask) >> RegisterFilterbufFieldFilterbufShift)
}

// SetFilterbuf Filter Buffer Value
func (r *RegisterFilterbufType) SetFilterbuf(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterFilterbufFieldFilterbufMask)|(uint8(value)<<RegisterFilterbufFieldFilterbufShift))
}

// RegisterCountType Counter Value
type RegisterCountType uint32

func (r *RegisterCountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xffff
)

// GetCount Counter Value
func (r *RegisterCountType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// SetCount Counter Value
func (r *RegisterCountType) SetCount(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCountFieldCountMask)|(uint32(value)<<RegisterCountFieldCountShift))
}

// RegisterCcType Channel n Compare Value
type RegisterCcType uint32

func (r *RegisterCcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcFieldCcShift = 0
	RegisterCcFieldCcMask  = 0xffff
)

// GetCc Channel Compare Value
func (r *RegisterCcType) GetCc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCcFieldCcMask) >> RegisterCcFieldCcShift)
}

// SetCc Channel Compare Value
func (r *RegisterCcType) SetCc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcFieldCcMask)|(uint32(value)<<RegisterCcFieldCcShift))
}

// RegisterCcbufType Channel Compare Buffer Value
type RegisterCcbufType uint32

func (r *RegisterCcbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcbufFieldCcbufShift = 0
	RegisterCcbufFieldCcbufMask  = 0xffff
)

// GetCcbuf Channel Compare Buffer Value
func (r *RegisterCcbufType) GetCcbuf() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCcbufFieldCcbufMask) >> RegisterCcbufFieldCcbufShift)
}

// SetCcbuf Channel Compare Buffer Value
func (r *RegisterCcbufType) SetCcbuf(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCcbufFieldCcbufMask)|(uint32(value)<<RegisterCcbufFieldCcbufShift))
}
