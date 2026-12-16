//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package can1

import (
	"unsafe"
	"volatile"
)

var (
	Can1 = (*_can1)(unsafe.Pointer(uintptr(0x401d0000)))
	Can2 = (*_can1)(unsafe.Pointer(uintptr(0x401d4000)))
)

type _can1 struct {
	Mcr      RegisterMcrType
	Ctrl1    RegisterCtrl1Type
	Timer    RegisterTimerType
	_        [4]byte
	Rxmgmask RegisterRxmgmaskType
	Rx14mask RegisterRx14maskType
	Rx15mask RegisterRx15maskType
	Ecr      RegisterEcrType
	Esr1     RegisterEsr1Type
	Imask2   RegisterImask2Type
	Imask1   RegisterImask1Type
	Iflag2   RegisterIflag2Type
	Iflag1   RegisterIflag1Type
	Ctrl2    RegisterCtrl2Type
	Esr2     RegisterEsr2Type
	_        [8]byte
	Crcr     RegisterCrcrType
	Rxfgmask RegisterRxfgmaskType
	Rxfir    RegisterRxfirType
	_        [8]byte
	Dbg1     RegisterDbg1Type
	Dbg2     RegisterDbg2Type
	_        [2080]byte
	Rximr    [64]RegisterRximrType
	_        [96]byte
	Gfwr     RegisterGfwrType
}

// RegisterMcrType Module Configuration Register
type RegisterMcrType uint32

func (r *RegisterMcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMcrFieldMaxmbShift = 0
	RegisterMcrFieldMaxmbMask  = 0x7f
)

// GetMaxmb This 7-bit field defines the number of the last Message Buffers that will take part in the matching and arbitration processes
func (r *RegisterMcrType) GetMaxmb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldMaxmbMask) >> RegisterMcrFieldMaxmbShift)
}

// SetMaxmb This 7-bit field defines the number of the last Message Buffers that will take part in the matching and arbitration processes
func (r *RegisterMcrType) SetMaxmb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldMaxmbMask)|(uint32(value)<<RegisterMcrFieldMaxmbShift))
}

type RegisterMcrFieldIdamEnumType uint8

const (
	// RegisterMcrFieldIdamEnumIdam_0 Format A One full ID (standard or extended) per ID filter Table element.
	RegisterMcrFieldIdamEnumIdam_0 RegisterMcrFieldIdamEnumType = 0x0

	// RegisterMcrFieldIdamEnumIdam_1 Format B Two full standard IDs or two partial 14-bit extended IDs per ID filter Table element.
	RegisterMcrFieldIdamEnumIdam_1 RegisterMcrFieldIdamEnumType = 0x1

	// RegisterMcrFieldIdamEnumIdam_2 Format C Four partial 8-bit IDs (standard or extended) per ID filter Table element.
	RegisterMcrFieldIdamEnumIdam_2 RegisterMcrFieldIdamEnumType = 0x2

	// RegisterMcrFieldIdamEnumIdam_3 Format D All frames rejected.
	RegisterMcrFieldIdamEnumIdam_3 RegisterMcrFieldIdamEnumType = 0x3

	RegisterMcrFieldIdamShift = 8
	RegisterMcrFieldIdamMask  = 0x300
)

// GetIdam This 2-bit field identifies the format of the elements of the Rx FIFO filter table, as shown below
func (r *RegisterMcrType) GetIdam() RegisterMcrFieldIdamEnumType {
	return RegisterMcrFieldIdamEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldIdamMask) >> RegisterMcrFieldIdamShift)
}

// SetIdam This 2-bit field identifies the format of the elements of the Rx FIFO filter table, as shown below
func (r *RegisterMcrType) SetIdam(value RegisterMcrFieldIdamEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldIdamMask)|(uint32(value)<<RegisterMcrFieldIdamShift))
}

type RegisterMcrFieldAenEnumType bool

const (
	// RegisterMcrFieldAenEnumAen_0 Abort disabled
	RegisterMcrFieldAenEnumAen_0 RegisterMcrFieldAenEnumType = false

	// RegisterMcrFieldAenEnumAen_1 Abort enabled
	RegisterMcrFieldAenEnumAen_1 RegisterMcrFieldAenEnumType = true

	RegisterMcrFieldAenShift = 12
	RegisterMcrFieldAenMask  = 0x1000
)

// GetAen This bit is supplied for backwards compatibility reasons
func (r *RegisterMcrType) GetAen() RegisterMcrFieldAenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldAenMask) != 0
}

// SetAen This bit is supplied for backwards compatibility reasons
func (r *RegisterMcrType) SetAen(value RegisterMcrFieldAenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldAenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldAenMask)
	}
}

type RegisterMcrFieldLprioenEnumType bool

const (
	// RegisterMcrFieldLprioenEnumLprioen_0 Local Priority disabled
	RegisterMcrFieldLprioenEnumLprioen_0 RegisterMcrFieldLprioenEnumType = false

	// RegisterMcrFieldLprioenEnumLprioen_1 Local Priority enabled
	RegisterMcrFieldLprioenEnumLprioen_1 RegisterMcrFieldLprioenEnumType = true

	RegisterMcrFieldLprioenShift = 13
	RegisterMcrFieldLprioenMask  = 0x2000
)

// GetLprioen This bit is provided for backwards compatibility reasons
func (r *RegisterMcrType) GetLprioen() RegisterMcrFieldLprioenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldLprioenMask) != 0
}

// SetLprioen This bit is provided for backwards compatibility reasons
func (r *RegisterMcrType) SetLprioen(value RegisterMcrFieldLprioenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldLprioenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldLprioenMask)
	}
}

type RegisterMcrFieldIrmqEnumType bool

const (
	// RegisterMcrFieldIrmqEnumIrmq_0 Individual Rx masking and queue feature are disabled.For backward compatibility, the reading of C/S word locks the MB even if it is EMPTY.
	RegisterMcrFieldIrmqEnumIrmq_0 RegisterMcrFieldIrmqEnumType = false

	// RegisterMcrFieldIrmqEnumIrmq_1 Individual Rx masking and queue feature are enabled.
	RegisterMcrFieldIrmqEnumIrmq_1 RegisterMcrFieldIrmqEnumType = true

	RegisterMcrFieldIrmqShift = 16
	RegisterMcrFieldIrmqMask  = 0x10000
)

// GetIrmq This bit indicates whether Rx matching process will be based either on individual masking and queue or on masking scheme with RXMGMASK, RX14MASK and RX15MASK, RXFGMASK
func (r *RegisterMcrType) GetIrmq() RegisterMcrFieldIrmqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldIrmqMask) != 0
}

// SetIrmq This bit indicates whether Rx matching process will be based either on individual masking and queue or on masking scheme with RXMGMASK, RX14MASK and RX15MASK, RXFGMASK
func (r *RegisterMcrType) SetIrmq(value RegisterMcrFieldIrmqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldIrmqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldIrmqMask)
	}
}

type RegisterMcrFieldSrxdisEnumType bool

const (
	// RegisterMcrFieldSrxdisEnumSrxdis_0 Self reception enabled
	RegisterMcrFieldSrxdisEnumSrxdis_0 RegisterMcrFieldSrxdisEnumType = false

	// RegisterMcrFieldSrxdisEnumSrxdis_1 Self reception disabled
	RegisterMcrFieldSrxdisEnumSrxdis_1 RegisterMcrFieldSrxdisEnumType = true

	RegisterMcrFieldSrxdisShift = 17
	RegisterMcrFieldSrxdisMask  = 0x20000
)

// GetSrxdis This bit defines whether FlexCAN is allowed to receive frames transmitted by itself
func (r *RegisterMcrType) GetSrxdis() RegisterMcrFieldSrxdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldSrxdisMask) != 0
}

// SetSrxdis This bit defines whether FlexCAN is allowed to receive frames transmitted by itself
func (r *RegisterMcrType) SetSrxdis(value RegisterMcrFieldSrxdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldSrxdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldSrxdisMask)
	}
}

type RegisterMcrFieldWaksrcEnumType bool

const (
	// RegisterMcrFieldWaksrcEnumWaksrc_0 FLEXCAN uses the unfiltered FLEXCAN_RX input to detect recessive to dominant edges on the CAN bus.
	RegisterMcrFieldWaksrcEnumWaksrc_0 RegisterMcrFieldWaksrcEnumType = false

	// RegisterMcrFieldWaksrcEnumWaksrc_1 FLEXCAN uses the filtered FLEXCAN_RX input to detect recessive to dominant edges on the CAN bus
	RegisterMcrFieldWaksrcEnumWaksrc_1 RegisterMcrFieldWaksrcEnumType = true

	RegisterMcrFieldWaksrcShift = 19
	RegisterMcrFieldWaksrcMask  = 0x80000
)

// GetWaksrc This bit defines whether the integrated low-pass filter is applied to protect the FLEXCAN_RX input from spurious wake up
func (r *RegisterMcrType) GetWaksrc() RegisterMcrFieldWaksrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldWaksrcMask) != 0
}

// SetWaksrc This bit defines whether the integrated low-pass filter is applied to protect the FLEXCAN_RX input from spurious wake up
func (r *RegisterMcrType) SetWaksrc(value RegisterMcrFieldWaksrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldWaksrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldWaksrcMask)
	}
}

type RegisterMcrFieldLpmackEnumType bool

const (
	// RegisterMcrFieldLpmackEnumLpmack_0 FLEXCAN not in any of the low power modes
	RegisterMcrFieldLpmackEnumLpmack_0 RegisterMcrFieldLpmackEnumType = false

	// RegisterMcrFieldLpmackEnumLpmack_1 FLEXCAN is either in Disable Mode, or Stop mode
	RegisterMcrFieldLpmackEnumLpmack_1 RegisterMcrFieldLpmackEnumType = true

	RegisterMcrFieldLpmackShift = 20
	RegisterMcrFieldLpmackMask  = 0x100000
)

// GetLpmack This read-only bit indicates that FLEXCAN is either in Disable Mode or Stop Mode
func (r *RegisterMcrType) GetLpmack() RegisterMcrFieldLpmackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldLpmackMask) != 0
}

type RegisterMcrFieldWrnenEnumType bool

const (
	// RegisterMcrFieldWrnenEnumWrnen_0 TWRN_INT and RWRN_INT bits are zero, independent of the values in the error counters.
	RegisterMcrFieldWrnenEnumWrnen_0 RegisterMcrFieldWrnenEnumType = false

	// RegisterMcrFieldWrnenEnumWrnen_1 TWRN_INT and RWRN_INT bits are set when the respective error counter transition from <96 to >= 96.
	RegisterMcrFieldWrnenEnumWrnen_1 RegisterMcrFieldWrnenEnumType = true

	RegisterMcrFieldWrnenShift = 21
	RegisterMcrFieldWrnenMask  = 0x200000
)

// GetWrnen When asserted, this bit enables the generation of the TWRN_INT and RWRN_INT flags in the Error and Status Register
func (r *RegisterMcrType) GetWrnen() RegisterMcrFieldWrnenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldWrnenMask) != 0
}

// SetWrnen When asserted, this bit enables the generation of the TWRN_INT and RWRN_INT flags in the Error and Status Register
func (r *RegisterMcrType) SetWrnen(value RegisterMcrFieldWrnenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldWrnenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldWrnenMask)
	}
}

type RegisterMcrFieldSlfwakEnumType bool

const (
	// RegisterMcrFieldSlfwakEnumSlfwak_0 FLEXCAN Self Wake Up feature is disabled
	RegisterMcrFieldSlfwakEnumSlfwak_0 RegisterMcrFieldSlfwakEnumType = false

	// RegisterMcrFieldSlfwakEnumSlfwak_1 FLEXCAN Self Wake Up feature is enabled
	RegisterMcrFieldSlfwakEnumSlfwak_1 RegisterMcrFieldSlfwakEnumType = true

	RegisterMcrFieldSlfwakShift = 22
	RegisterMcrFieldSlfwakMask  = 0x400000
)

// GetSlfwak This bit enables the Self Wake Up feature when FLEXCAN is in Stop Mode
func (r *RegisterMcrType) GetSlfwak() RegisterMcrFieldSlfwakEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldSlfwakMask) != 0
}

// SetSlfwak This bit enables the Self Wake Up feature when FLEXCAN is in Stop Mode
func (r *RegisterMcrType) SetSlfwak(value RegisterMcrFieldSlfwakEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldSlfwakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldSlfwakMask)
	}
}

type RegisterMcrFieldSupvEnumType bool

const (
	// RegisterMcrFieldSupvEnumSupv_0 FlexCAN is in User Mode. Affected registers allow both Supervisor and Unrestricted accesses
	RegisterMcrFieldSupvEnumSupv_0 RegisterMcrFieldSupvEnumType = false

	// RegisterMcrFieldSupvEnumSupv_1 FlexCAN is in Supervisor Mode. Affected registers allow only Supervisor access. Unrestricted access behaves as though the access was done to an unimplemented register location
	RegisterMcrFieldSupvEnumSupv_1 RegisterMcrFieldSupvEnumType = true

	RegisterMcrFieldSupvShift = 23
	RegisterMcrFieldSupvMask  = 0x800000
)

// GetSupv This bit configures some of the FLEXCAN registers to be either in Supervisor or User Mode
func (r *RegisterMcrType) GetSupv() RegisterMcrFieldSupvEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldSupvMask) != 0
}

// SetSupv This bit configures some of the FLEXCAN registers to be either in Supervisor or User Mode
func (r *RegisterMcrType) SetSupv(value RegisterMcrFieldSupvEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldSupvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldSupvMask)
	}
}

type RegisterMcrFieldFrzackEnumType bool

const (
	// RegisterMcrFieldFrzackEnumFrzack_0 FLEXCAN not in Freeze Mode, prescaler running
	RegisterMcrFieldFrzackEnumFrzack_0 RegisterMcrFieldFrzackEnumType = false

	// RegisterMcrFieldFrzackEnumFrzack_1 FLEXCAN in Freeze Mode, prescaler stopped
	RegisterMcrFieldFrzackEnumFrzack_1 RegisterMcrFieldFrzackEnumType = true

	RegisterMcrFieldFrzackShift = 24
	RegisterMcrFieldFrzackMask  = 0x1000000
)

// GetFrzack This read-only bit indicates that FLEXCAN is in Freeze Mode and its prescaler is stopped
func (r *RegisterMcrType) GetFrzack() RegisterMcrFieldFrzackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldFrzackMask) != 0
}

type RegisterMcrFieldSoftrstEnumType bool

const (
	// RegisterMcrFieldSoftrstEnumSoftrst_0 No reset request
	RegisterMcrFieldSoftrstEnumSoftrst_0 RegisterMcrFieldSoftrstEnumType = false

	// RegisterMcrFieldSoftrstEnumSoftrst_1 Reset the registers
	RegisterMcrFieldSoftrstEnumSoftrst_1 RegisterMcrFieldSoftrstEnumType = true

	RegisterMcrFieldSoftrstShift = 25
	RegisterMcrFieldSoftrstMask  = 0x2000000
)

// GetSoftrst When this bit is asserted, FlexCAN resets its internal state machines and some of the memory mapped registers
func (r *RegisterMcrType) GetSoftrst() RegisterMcrFieldSoftrstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldSoftrstMask) != 0
}

// SetSoftrst When this bit is asserted, FlexCAN resets its internal state machines and some of the memory mapped registers
func (r *RegisterMcrType) SetSoftrst(value RegisterMcrFieldSoftrstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldSoftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldSoftrstMask)
	}
}

type RegisterMcrFieldWakmskEnumType bool

const (
	// RegisterMcrFieldWakmskEnumWakmsk_0 Wake Up Interrupt is disabled
	RegisterMcrFieldWakmskEnumWakmsk_0 RegisterMcrFieldWakmskEnumType = false

	// RegisterMcrFieldWakmskEnumWakmsk_1 Wake Up Interrupt is enabled
	RegisterMcrFieldWakmskEnumWakmsk_1 RegisterMcrFieldWakmskEnumType = true

	RegisterMcrFieldWakmskShift = 26
	RegisterMcrFieldWakmskMask  = 0x4000000
)

// GetWakmsk This bit enables the Wake Up Interrupt generation.
func (r *RegisterMcrType) GetWakmsk() RegisterMcrFieldWakmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldWakmskMask) != 0
}

// SetWakmsk This bit enables the Wake Up Interrupt generation.
func (r *RegisterMcrType) SetWakmsk(value RegisterMcrFieldWakmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldWakmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldWakmskMask)
	}
}

type RegisterMcrFieldNotrdyEnumType bool

const (
	// RegisterMcrFieldNotrdyEnumNotrdy_0 FLEXCAN module is either in Normal Mode, Listen-Only Mode or Loop-Back Mode
	RegisterMcrFieldNotrdyEnumNotrdy_0 RegisterMcrFieldNotrdyEnumType = false

	// RegisterMcrFieldNotrdyEnumNotrdy_1 FLEXCAN module is either in Disable Mode, Stop Mode or Freeze Mode
	RegisterMcrFieldNotrdyEnumNotrdy_1 RegisterMcrFieldNotrdyEnumType = true

	RegisterMcrFieldNotrdyShift = 27
	RegisterMcrFieldNotrdyMask  = 0x8000000
)

// GetNotrdy This read-only bit indicates that FLEXCAN is either in Disable Mode, Stop Mode or Freeze Mode
func (r *RegisterMcrType) GetNotrdy() RegisterMcrFieldNotrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldNotrdyMask) != 0
}

type RegisterMcrFieldHaltEnumType bool

const (
	// RegisterMcrFieldHaltEnumHalt_0 No Freeze Mode request.
	RegisterMcrFieldHaltEnumHalt_0 RegisterMcrFieldHaltEnumType = false

	// RegisterMcrFieldHaltEnumHalt_1 Enters Freeze Mode if the FRZ bit is asserted.
	RegisterMcrFieldHaltEnumHalt_1 RegisterMcrFieldHaltEnumType = true

	RegisterMcrFieldHaltShift = 28
	RegisterMcrFieldHaltMask  = 0x10000000
)

// GetHalt Assertion of this bit puts the FLEXCAN module into Freeze Mode
func (r *RegisterMcrType) GetHalt() RegisterMcrFieldHaltEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldHaltMask) != 0
}

// SetHalt Assertion of this bit puts the FLEXCAN module into Freeze Mode
func (r *RegisterMcrType) SetHalt(value RegisterMcrFieldHaltEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldHaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldHaltMask)
	}
}

type RegisterMcrFieldRfenEnumType bool

const (
	// RegisterMcrFieldRfenEnumRfen_0 FIFO not enabled
	RegisterMcrFieldRfenEnumRfen_0 RegisterMcrFieldRfenEnumType = false

	// RegisterMcrFieldRfenEnumRfen_1 FIFO enabled
	RegisterMcrFieldRfenEnumRfen_1 RegisterMcrFieldRfenEnumType = true

	RegisterMcrFieldRfenShift = 29
	RegisterMcrFieldRfenMask  = 0x20000000
)

// GetRfen This bit controls whether the Rx FIFO feature is enabled or not
func (r *RegisterMcrType) GetRfen() RegisterMcrFieldRfenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldRfenMask) != 0
}

// SetRfen This bit controls whether the Rx FIFO feature is enabled or not
func (r *RegisterMcrType) SetRfen(value RegisterMcrFieldRfenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldRfenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldRfenMask)
	}
}

type RegisterMcrFieldFrzEnumType bool

const (
	// RegisterMcrFieldFrzEnumFrz_0 Not enabled to enter Freeze Mode
	RegisterMcrFieldFrzEnumFrz_0 RegisterMcrFieldFrzEnumType = false

	// RegisterMcrFieldFrzEnumFrz_1 Enabled to enter Freeze Mode
	RegisterMcrFieldFrzEnumFrz_1 RegisterMcrFieldFrzEnumType = true

	RegisterMcrFieldFrzShift = 30
	RegisterMcrFieldFrzMask  = 0x40000000
)

// GetFrz The FRZ bit specifies the FLEXCAN behavior when the HALT bit in the MCR Register is set or when Debug Mode is requested at Arm level
func (r *RegisterMcrType) GetFrz() RegisterMcrFieldFrzEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldFrzMask) != 0
}

// SetFrz The FRZ bit specifies the FLEXCAN behavior when the HALT bit in the MCR Register is set or when Debug Mode is requested at Arm level
func (r *RegisterMcrType) SetFrz(value RegisterMcrFieldFrzEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldFrzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldFrzMask)
	}
}

type RegisterMcrFieldMdisEnumType bool

const (
	// RegisterMcrFieldMdisEnumMdis_0 Enable the FLEXCAN module
	RegisterMcrFieldMdisEnumMdis_0 RegisterMcrFieldMdisEnumType = false

	// RegisterMcrFieldMdisEnumMdis_1 Disable the FLEXCAN module
	RegisterMcrFieldMdisEnumMdis_1 RegisterMcrFieldMdisEnumType = true

	RegisterMcrFieldMdisShift = 31
	RegisterMcrFieldMdisMask  = 0x80000000
)

// GetMdis This bit controls whether FLEXCAN is enabled or not
func (r *RegisterMcrType) GetMdis() RegisterMcrFieldMdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldMdisMask) != 0
}

// SetMdis This bit controls whether FLEXCAN is enabled or not
func (r *RegisterMcrType) SetMdis(value RegisterMcrFieldMdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldMdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldMdisMask)
	}
}

// RegisterCtrl1Type Control 1 Register
type RegisterCtrl1Type uint32

func (r *RegisterCtrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl1FieldPropsegShift = 0
	RegisterCtrl1FieldPropsegMask  = 0x7
)

// GetPropseg This 3-bit field defines the length of the Propagation Segment in the bit time
func (r *RegisterCtrl1Type) GetPropseg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldPropsegMask) >> RegisterCtrl1FieldPropsegShift)
}

// SetPropseg This 3-bit field defines the length of the Propagation Segment in the bit time
func (r *RegisterCtrl1Type) SetPropseg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldPropsegMask)|(uint32(value)<<RegisterCtrl1FieldPropsegShift))
}

type RegisterCtrl1FieldLomEnumType bool

const (
	// RegisterCtrl1FieldLomEnumLom_0 Listen Only Mode is deactivated
	RegisterCtrl1FieldLomEnumLom_0 RegisterCtrl1FieldLomEnumType = false

	// RegisterCtrl1FieldLomEnumLom_1 FLEXCAN module operates in Listen Only Mode
	RegisterCtrl1FieldLomEnumLom_1 RegisterCtrl1FieldLomEnumType = true

	RegisterCtrl1FieldLomShift = 3
	RegisterCtrl1FieldLomMask  = 0x8
)

// GetLom This bit configures FLEXCAN to operate in Listen Only Mode
func (r *RegisterCtrl1Type) GetLom() RegisterCtrl1FieldLomEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldLomMask) != 0
}

// SetLom This bit configures FLEXCAN to operate in Listen Only Mode
func (r *RegisterCtrl1Type) SetLom(value RegisterCtrl1FieldLomEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldLomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldLomMask)
	}
}

type RegisterCtrl1FieldLbufEnumType bool

const (
	// RegisterCtrl1FieldLbufEnumLbuf_0 Buffer with highest priority is transmitted first
	RegisterCtrl1FieldLbufEnumLbuf_0 RegisterCtrl1FieldLbufEnumType = false

	// RegisterCtrl1FieldLbufEnumLbuf_1 Lowest number buffer is transmitted first
	RegisterCtrl1FieldLbufEnumLbuf_1 RegisterCtrl1FieldLbufEnumType = true

	RegisterCtrl1FieldLbufShift = 4
	RegisterCtrl1FieldLbufMask  = 0x10
)

// GetLbuf This bit defines the ordering mechanism for Message Buffer transmission
func (r *RegisterCtrl1Type) GetLbuf() RegisterCtrl1FieldLbufEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldLbufMask) != 0
}

// SetLbuf This bit defines the ordering mechanism for Message Buffer transmission
func (r *RegisterCtrl1Type) SetLbuf(value RegisterCtrl1FieldLbufEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldLbufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldLbufMask)
	}
}

type RegisterCtrl1FieldTsynEnumType bool

const (
	// RegisterCtrl1FieldTsynEnumTsyn_0 Timer Sync feature disabled
	RegisterCtrl1FieldTsynEnumTsyn_0 RegisterCtrl1FieldTsynEnumType = false

	// RegisterCtrl1FieldTsynEnumTsyn_1 Timer Sync feature enabled
	RegisterCtrl1FieldTsynEnumTsyn_1 RegisterCtrl1FieldTsynEnumType = true

	RegisterCtrl1FieldTsynShift = 5
	RegisterCtrl1FieldTsynMask  = 0x20
)

// GetTsyn This bit enables a mechanism that resets the free-running timer each time a message is received in Message Buffer 0
func (r *RegisterCtrl1Type) GetTsyn() RegisterCtrl1FieldTsynEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldTsynMask) != 0
}

// SetTsyn This bit enables a mechanism that resets the free-running timer each time a message is received in Message Buffer 0
func (r *RegisterCtrl1Type) SetTsyn(value RegisterCtrl1FieldTsynEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldTsynMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldTsynMask)
	}
}

type RegisterCtrl1FieldBoffrecEnumType bool

const (
	// RegisterCtrl1FieldBoffrecEnumBoffrec_0 Automatic recovering from Bus Off state enabled, according to CAN Spec 2.0 part B
	RegisterCtrl1FieldBoffrecEnumBoffrec_0 RegisterCtrl1FieldBoffrecEnumType = false

	// RegisterCtrl1FieldBoffrecEnumBoffrec_1 Automatic recovering from Bus Off state disabled
	RegisterCtrl1FieldBoffrecEnumBoffrec_1 RegisterCtrl1FieldBoffrecEnumType = true

	RegisterCtrl1FieldBoffrecShift = 6
	RegisterCtrl1FieldBoffrecMask  = 0x40
)

// GetBoffrec This bit defines how FLEXCAN recovers from Bus Off state
func (r *RegisterCtrl1Type) GetBoffrec() RegisterCtrl1FieldBoffrecEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldBoffrecMask) != 0
}

// SetBoffrec This bit defines how FLEXCAN recovers from Bus Off state
func (r *RegisterCtrl1Type) SetBoffrec(value RegisterCtrl1FieldBoffrecEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldBoffrecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldBoffrecMask)
	}
}

type RegisterCtrl1FieldSmpEnumType bool

const (
	// RegisterCtrl1FieldSmpEnumSmp_0 Just one sample is used to determine the bit value
	RegisterCtrl1FieldSmpEnumSmp_0 RegisterCtrl1FieldSmpEnumType = false

	// RegisterCtrl1FieldSmpEnumSmp_1 Three samples are used to determine the value of the received bit: the regular one (sample point) and 2 preceding samples, a majority rule is used
	RegisterCtrl1FieldSmpEnumSmp_1 RegisterCtrl1FieldSmpEnumType = true

	RegisterCtrl1FieldSmpShift = 7
	RegisterCtrl1FieldSmpMask  = 0x80
)

// GetSmp This bit defines the sampling mode of CAN bits at the FLEXCAN_RX
func (r *RegisterCtrl1Type) GetSmp() RegisterCtrl1FieldSmpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldSmpMask) != 0
}

// SetSmp This bit defines the sampling mode of CAN bits at the FLEXCAN_RX
func (r *RegisterCtrl1Type) SetSmp(value RegisterCtrl1FieldSmpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldSmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldSmpMask)
	}
}

type RegisterCtrl1FieldRwrnmskEnumType bool

const (
	// RegisterCtrl1FieldRwrnmskEnumRwrnmsk_0 Rx Warning Interrupt disabled
	RegisterCtrl1FieldRwrnmskEnumRwrnmsk_0 RegisterCtrl1FieldRwrnmskEnumType = false

	// RegisterCtrl1FieldRwrnmskEnumRwrnmsk_1 Rx Warning Interrupt enabled
	RegisterCtrl1FieldRwrnmskEnumRwrnmsk_1 RegisterCtrl1FieldRwrnmskEnumType = true

	RegisterCtrl1FieldRwrnmskShift = 10
	RegisterCtrl1FieldRwrnmskMask  = 0x400
)

// GetRwrnmsk This bit provides a mask for the Rx Warning Interrupt associated with the RWRN_INT flag in the Error and Status Register
func (r *RegisterCtrl1Type) GetRwrnmsk() RegisterCtrl1FieldRwrnmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldRwrnmskMask) != 0
}

// SetRwrnmsk This bit provides a mask for the Rx Warning Interrupt associated with the RWRN_INT flag in the Error and Status Register
func (r *RegisterCtrl1Type) SetRwrnmsk(value RegisterCtrl1FieldRwrnmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldRwrnmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldRwrnmskMask)
	}
}

type RegisterCtrl1FieldTwrnmskEnumType bool

const (
	// RegisterCtrl1FieldTwrnmskEnumTwrnmsk_0 Tx Warning Interrupt disabled
	RegisterCtrl1FieldTwrnmskEnumTwrnmsk_0 RegisterCtrl1FieldTwrnmskEnumType = false

	// RegisterCtrl1FieldTwrnmskEnumTwrnmsk_1 Tx Warning Interrupt enabled
	RegisterCtrl1FieldTwrnmskEnumTwrnmsk_1 RegisterCtrl1FieldTwrnmskEnumType = true

	RegisterCtrl1FieldTwrnmskShift = 11
	RegisterCtrl1FieldTwrnmskMask  = 0x800
)

// GetTwrnmsk This bit provides a mask for the Tx Warning Interrupt associated with the TWRN_INT flag in the Error and Status Register
func (r *RegisterCtrl1Type) GetTwrnmsk() RegisterCtrl1FieldTwrnmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldTwrnmskMask) != 0
}

// SetTwrnmsk This bit provides a mask for the Tx Warning Interrupt associated with the TWRN_INT flag in the Error and Status Register
func (r *RegisterCtrl1Type) SetTwrnmsk(value RegisterCtrl1FieldTwrnmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldTwrnmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldTwrnmskMask)
	}
}

type RegisterCtrl1FieldLpbEnumType bool

const (
	// RegisterCtrl1FieldLpbEnumLpb_0 Loop Back disabled
	RegisterCtrl1FieldLpbEnumLpb_0 RegisterCtrl1FieldLpbEnumType = false

	// RegisterCtrl1FieldLpbEnumLpb_1 Loop Back enabled
	RegisterCtrl1FieldLpbEnumLpb_1 RegisterCtrl1FieldLpbEnumType = true

	RegisterCtrl1FieldLpbShift = 12
	RegisterCtrl1FieldLpbMask  = 0x1000
)

// GetLpb This bit configures FlexCAN to operate in Loop-Back Mode
func (r *RegisterCtrl1Type) GetLpb() RegisterCtrl1FieldLpbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldLpbMask) != 0
}

// SetLpb This bit configures FlexCAN to operate in Loop-Back Mode
func (r *RegisterCtrl1Type) SetLpb(value RegisterCtrl1FieldLpbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldLpbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldLpbMask)
	}
}

type RegisterCtrl1FieldErrmskEnumType bool

const (
	// RegisterCtrl1FieldErrmskEnumErrmsk_0 Error interrupt disabled
	RegisterCtrl1FieldErrmskEnumErrmsk_0 RegisterCtrl1FieldErrmskEnumType = false

	// RegisterCtrl1FieldErrmskEnumErrmsk_1 Error interrupt enabled
	RegisterCtrl1FieldErrmskEnumErrmsk_1 RegisterCtrl1FieldErrmskEnumType = true

	RegisterCtrl1FieldErrmskShift = 14
	RegisterCtrl1FieldErrmskMask  = 0x4000
)

// GetErrmsk This bit provides a mask for the Error Interrupt.
func (r *RegisterCtrl1Type) GetErrmsk() RegisterCtrl1FieldErrmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldErrmskMask) != 0
}

// SetErrmsk This bit provides a mask for the Error Interrupt.
func (r *RegisterCtrl1Type) SetErrmsk(value RegisterCtrl1FieldErrmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldErrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldErrmskMask)
	}
}

type RegisterCtrl1FieldBoffmskEnumType bool

const (
	// RegisterCtrl1FieldBoffmskEnumBoffmsk_0 Bus Off interrupt disabled
	RegisterCtrl1FieldBoffmskEnumBoffmsk_0 RegisterCtrl1FieldBoffmskEnumType = false

	// RegisterCtrl1FieldBoffmskEnumBoffmsk_1 Bus Off interrupt enabled
	RegisterCtrl1FieldBoffmskEnumBoffmsk_1 RegisterCtrl1FieldBoffmskEnumType = true

	RegisterCtrl1FieldBoffmskShift = 15
	RegisterCtrl1FieldBoffmskMask  = 0x8000
)

// GetBoffmsk This bit provides a mask for the Bus Off Interrupt.
func (r *RegisterCtrl1Type) GetBoffmsk() RegisterCtrl1FieldBoffmskEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldBoffmskMask) != 0
}

// SetBoffmsk This bit provides a mask for the Bus Off Interrupt.
func (r *RegisterCtrl1Type) SetBoffmsk(value RegisterCtrl1FieldBoffmskEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl1FieldBoffmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldBoffmskMask)
	}
}

const (
	RegisterCtrl1FieldPseg2Shift = 16
	RegisterCtrl1FieldPseg2Mask  = 0x70000
)

// GetPseg2 This 3-bit field defines the length of Phase Buffer Segment 2 in the bit time
func (r *RegisterCtrl1Type) GetPseg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldPseg2Mask) >> RegisterCtrl1FieldPseg2Shift)
}

// SetPseg2 This 3-bit field defines the length of Phase Buffer Segment 2 in the bit time
func (r *RegisterCtrl1Type) SetPseg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldPseg2Mask)|(uint32(value)<<RegisterCtrl1FieldPseg2Shift))
}

const (
	RegisterCtrl1FieldPseg1Shift = 19
	RegisterCtrl1FieldPseg1Mask  = 0x380000
)

// GetPseg1 This 3-bit field defines the length of Phase Buffer Segment 1 in the bit time
func (r *RegisterCtrl1Type) GetPseg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldPseg1Mask) >> RegisterCtrl1FieldPseg1Shift)
}

// SetPseg1 This 3-bit field defines the length of Phase Buffer Segment 1 in the bit time
func (r *RegisterCtrl1Type) SetPseg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldPseg1Mask)|(uint32(value)<<RegisterCtrl1FieldPseg1Shift))
}

const (
	RegisterCtrl1FieldRjwShift = 22
	RegisterCtrl1FieldRjwMask  = 0xc00000
)

// GetRjw This 2-bit field defines the maximum number of time quanta One time quantum is equal to the Sclock period
func (r *RegisterCtrl1Type) GetRjw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldRjwMask) >> RegisterCtrl1FieldRjwShift)
}

// SetRjw This 2-bit field defines the maximum number of time quanta One time quantum is equal to the Sclock period
func (r *RegisterCtrl1Type) SetRjw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldRjwMask)|(uint32(value)<<RegisterCtrl1FieldRjwShift))
}

const (
	RegisterCtrl1FieldPresdivShift = 24
	RegisterCtrl1FieldPresdivMask  = 0xff000000
)

// GetPresdiv This 8-bit field defines the ratio between the PE clock frequency and the Serial Clock (Sclock) frequency
func (r *RegisterCtrl1Type) GetPresdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl1FieldPresdivMask) >> RegisterCtrl1FieldPresdivShift)
}

// SetPresdiv This 8-bit field defines the ratio between the PE clock frequency and the Serial Clock (Sclock) frequency
func (r *RegisterCtrl1Type) SetPresdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl1FieldPresdivMask)|(uint32(value)<<RegisterCtrl1FieldPresdivShift))
}

// RegisterTimerType Free Running Timer Register
type RegisterTimerType uint32

func (r *RegisterTimerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerFieldTimerShift = 0
	RegisterTimerFieldTimerMask  = 0xffff
)

// GetTimer TIMER
func (r *RegisterTimerType) GetTimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldTimerMask) >> RegisterTimerFieldTimerShift)
}

// SetTimer TIMER
func (r *RegisterTimerType) SetTimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerFieldTimerMask)|(uint32(value)<<RegisterTimerFieldTimerShift))
}

// RegisterRxmgmaskType Rx Mailboxes Global Mask Register
type RegisterRxmgmaskType uint32

func (r *RegisterRxmgmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxmgmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxmgmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxmgmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxmgmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxmgmaskFieldMgEnumType uint32

const (
	// RegisterRxmgmaskFieldMgEnumMg_0 the corresponding bit in the filter is "don't care"
	RegisterRxmgmaskFieldMgEnumMg_0 RegisterRxmgmaskFieldMgEnumType = 0x0

	// RegisterRxmgmaskFieldMgEnumMg_1 The corresponding bit in the filter is checked against the one received
	RegisterRxmgmaskFieldMgEnumMg_1 RegisterRxmgmaskFieldMgEnumType = 0x1

	RegisterRxmgmaskFieldMgShift = 0
	RegisterRxmgmaskFieldMgMask  = 0xffffffff
)

// GetMg These bits mask the Mailbox filter bits as shown in the figure above
func (r *RegisterRxmgmaskType) GetMg() RegisterRxmgmaskFieldMgEnumType {
	return RegisterRxmgmaskFieldMgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxmgmaskFieldMgMask) >> RegisterRxmgmaskFieldMgShift)
}

// SetMg These bits mask the Mailbox filter bits as shown in the figure above
func (r *RegisterRxmgmaskType) SetMg(value RegisterRxmgmaskFieldMgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxmgmaskFieldMgMask)|(uint32(value)<<RegisterRxmgmaskFieldMgShift))
}

// RegisterRx14maskType Rx Buffer 14 Mask Register
type RegisterRx14maskType uint32

func (r *RegisterRx14maskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRx14maskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRx14maskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRx14maskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRx14maskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRx14maskFieldRx14mEnumType uint32

const (
	// RegisterRx14maskFieldRx14mEnumRx14m_0 the corresponding bit in the filter is "don't care"
	RegisterRx14maskFieldRx14mEnumRx14m_0 RegisterRx14maskFieldRx14mEnumType = 0x0

	// RegisterRx14maskFieldRx14mEnumRx14m_1 The corresponding bit in the filter is checked
	RegisterRx14maskFieldRx14mEnumRx14m_1 RegisterRx14maskFieldRx14mEnumType = 0x1

	RegisterRx14maskFieldRx14mShift = 0
	RegisterRx14maskFieldRx14mMask  = 0xffffffff
)

// GetRx14m These bits mask Mailbox 14 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )
func (r *RegisterRx14maskType) GetRx14m() RegisterRx14maskFieldRx14mEnumType {
	return RegisterRx14maskFieldRx14mEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRx14maskFieldRx14mMask) >> RegisterRx14maskFieldRx14mShift)
}

// SetRx14m These bits mask Mailbox 14 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )
func (r *RegisterRx14maskType) SetRx14m(value RegisterRx14maskFieldRx14mEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRx14maskFieldRx14mMask)|(uint32(value)<<RegisterRx14maskFieldRx14mShift))
}

// RegisterRx15maskType Rx Buffer 15 Mask Register
type RegisterRx15maskType uint32

func (r *RegisterRx15maskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRx15maskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRx15maskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRx15maskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRx15maskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRx15maskFieldRx15mEnumType uint32

const (
	// RegisterRx15maskFieldRx15mEnumRx15m_0 the corresponding bit in the filter is "don't care"
	RegisterRx15maskFieldRx15mEnumRx15m_0 RegisterRx15maskFieldRx15mEnumType = 0x0

	// RegisterRx15maskFieldRx15mEnumRx15m_1 The corresponding bit in the filter is checked
	RegisterRx15maskFieldRx15mEnumRx15m_1 RegisterRx15maskFieldRx15mEnumType = 0x1

	RegisterRx15maskFieldRx15mShift = 0
	RegisterRx15maskFieldRx15mMask  = 0xffffffff
)

// GetRx15m These bits mask Mailbox 15 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )
func (r *RegisterRx15maskType) GetRx15m() RegisterRx15maskFieldRx15mEnumType {
	return RegisterRx15maskFieldRx15mEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRx15maskFieldRx15mMask) >> RegisterRx15maskFieldRx15mShift)
}

// SetRx15m These bits mask Mailbox 15 filter bits in the same fashion as RXMGMASK masks other Mailboxes filters (see RXMGMASKRx Mailboxes Global Mask Register )
func (r *RegisterRx15maskType) SetRx15m(value RegisterRx15maskFieldRx15mEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRx15maskFieldRx15mMask)|(uint32(value)<<RegisterRx15maskFieldRx15mShift))
}

// RegisterEcrType Error Counter Register
type RegisterEcrType uint32

func (r *RegisterEcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEcrFieldTxerrcounterShift = 0
	RegisterEcrFieldTxerrcounterMask  = 0xff
)

// GetTxerrcounter Tx_Err_Counter
func (r *RegisterEcrType) GetTxerrcounter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldTxerrcounterMask) >> RegisterEcrFieldTxerrcounterShift)
}

// SetTxerrcounter Tx_Err_Counter
func (r *RegisterEcrType) SetTxerrcounter(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldTxerrcounterMask)|(uint32(value)<<RegisterEcrFieldTxerrcounterShift))
}

const (
	RegisterEcrFieldRxerrcounterShift = 8
	RegisterEcrFieldRxerrcounterMask  = 0xff00
)

// GetRxerrcounter Rx_Err_Counter
func (r *RegisterEcrType) GetRxerrcounter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldRxerrcounterMask) >> RegisterEcrFieldRxerrcounterShift)
}

// SetRxerrcounter Rx_Err_Counter
func (r *RegisterEcrType) SetRxerrcounter(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldRxerrcounterMask)|(uint32(value)<<RegisterEcrFieldRxerrcounterShift))
}

// RegisterEsr1Type Error and Status 1 Register
type RegisterEsr1Type uint32

func (r *RegisterEsr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEsr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEsr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEsr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEsr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEsr1FieldWakintEnumType bool

const (
	// RegisterEsr1FieldWakintEnumWakint_0 No such occurrence
	RegisterEsr1FieldWakintEnumWakint_0 RegisterEsr1FieldWakintEnumType = false

	// RegisterEsr1FieldWakintEnumWakint_1 Indicates a recessive to dominant transition received on the CAN bus when the FLEXCAN module is in Stop Mode
	RegisterEsr1FieldWakintEnumWakint_1 RegisterEsr1FieldWakintEnumType = true

	RegisterEsr1FieldWakintShift = 0
	RegisterEsr1FieldWakintMask  = 0x1
)

// GetWakint When FLEXCAN is Stop Mode and a recessive to dominant transition is detected on the CAN bus and if the WAK_MSK bit in the MCR Register is set, an interrupt is generated to the Arm
func (r *RegisterEsr1Type) GetWakint() RegisterEsr1FieldWakintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldWakintMask) != 0
}

// SetWakint When FLEXCAN is Stop Mode and a recessive to dominant transition is detected on the CAN bus and if the WAK_MSK bit in the MCR Register is set, an interrupt is generated to the Arm
func (r *RegisterEsr1Type) SetWakint(value RegisterEsr1FieldWakintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEsr1FieldWakintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEsr1FieldWakintMask)
	}
}

type RegisterEsr1FieldErrintEnumType bool

const (
	// RegisterEsr1FieldErrintEnumErrint_0 No such occurrence
	RegisterEsr1FieldErrintEnumErrint_0 RegisterEsr1FieldErrintEnumType = false

	// RegisterEsr1FieldErrintEnumErrint_1 Indicates setting of any Error Bit in the Error and Status Register
	RegisterEsr1FieldErrintEnumErrint_1 RegisterEsr1FieldErrintEnumType = true

	RegisterEsr1FieldErrintShift = 1
	RegisterEsr1FieldErrintMask  = 0x2
)

// GetErrint This bit indicates that at least one of the Error Bits (bits 15-10) is set
func (r *RegisterEsr1Type) GetErrint() RegisterEsr1FieldErrintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldErrintMask) != 0
}

// SetErrint This bit indicates that at least one of the Error Bits (bits 15-10) is set
func (r *RegisterEsr1Type) SetErrint(value RegisterEsr1FieldErrintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEsr1FieldErrintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEsr1FieldErrintMask)
	}
}

type RegisterEsr1FieldBoffintEnumType bool

const (
	// RegisterEsr1FieldBoffintEnumBoffint_0 No such occurrence
	RegisterEsr1FieldBoffintEnumBoffint_0 RegisterEsr1FieldBoffintEnumType = false

	// RegisterEsr1FieldBoffintEnumBoffint_1 FLEXCAN module entered 'Bus Off' state
	RegisterEsr1FieldBoffintEnumBoffint_1 RegisterEsr1FieldBoffintEnumType = true

	RegisterEsr1FieldBoffintShift = 2
	RegisterEsr1FieldBoffintMask  = 0x4
)

// GetBoffint This bit is set when FLEXCAN enters 'Bus Off' state
func (r *RegisterEsr1Type) GetBoffint() RegisterEsr1FieldBoffintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldBoffintMask) != 0
}

// SetBoffint This bit is set when FLEXCAN enters 'Bus Off' state
func (r *RegisterEsr1Type) SetBoffint(value RegisterEsr1FieldBoffintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEsr1FieldBoffintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEsr1FieldBoffintMask)
	}
}

type RegisterEsr1FieldRxEnumType bool

const (
	// RegisterEsr1FieldRxEnumRx_0 FLEXCAN is receiving a message
	RegisterEsr1FieldRxEnumRx_0 RegisterEsr1FieldRxEnumType = false

	// RegisterEsr1FieldRxEnumRx_1 FLEXCAN is transmitting a message
	RegisterEsr1FieldRxEnumRx_1 RegisterEsr1FieldRxEnumType = true

	RegisterEsr1FieldRxShift = 3
	RegisterEsr1FieldRxMask  = 0x8
)

// GetRx This bit indicates if FlexCAN is receiving a message. Refer to .
func (r *RegisterEsr1Type) GetRx() RegisterEsr1FieldRxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldRxMask) != 0
}

type RegisterEsr1FieldFltconfEnumType uint8

const (
	// RegisterEsr1FieldFltconfEnumFltconf_0 Error Active
	RegisterEsr1FieldFltconfEnumFltconf_0 RegisterEsr1FieldFltconfEnumType = 0x0

	// RegisterEsr1FieldFltconfEnumFltconf_1 Error Passive
	RegisterEsr1FieldFltconfEnumFltconf_1 RegisterEsr1FieldFltconfEnumType = 0x1

	RegisterEsr1FieldFltconfShift = 4
	RegisterEsr1FieldFltconfMask  = 0x30
)

// GetFltconf If the LOM bit in the Control Register is asserted, after some delay that depends on the CAN bit timing the FLT_CONF field will indicate "Error Passive"
func (r *RegisterEsr1Type) GetFltconf() RegisterEsr1FieldFltconfEnumType {
	return RegisterEsr1FieldFltconfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldFltconfMask) >> RegisterEsr1FieldFltconfShift)
}

type RegisterEsr1FieldTxEnumType bool

const (
	// RegisterEsr1FieldTxEnumTx_0 FLEXCAN is receiving a message
	RegisterEsr1FieldTxEnumTx_0 RegisterEsr1FieldTxEnumType = false

	// RegisterEsr1FieldTxEnumTx_1 FLEXCAN is transmitting a message
	RegisterEsr1FieldTxEnumTx_1 RegisterEsr1FieldTxEnumType = true

	RegisterEsr1FieldTxShift = 6
	RegisterEsr1FieldTxMask  = 0x40
)

// GetTx This bit indicates if FLEXCAN is transmitting a message.Refer to .
func (r *RegisterEsr1Type) GetTx() RegisterEsr1FieldTxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldTxMask) != 0
}

type RegisterEsr1FieldIdleEnumType bool

const (
	// RegisterEsr1FieldIdleEnumIdle_0 No such occurrence
	RegisterEsr1FieldIdleEnumIdle_0 RegisterEsr1FieldIdleEnumType = false

	// RegisterEsr1FieldIdleEnumIdle_1 CAN bus is now IDLE
	RegisterEsr1FieldIdleEnumIdle_1 RegisterEsr1FieldIdleEnumType = true

	RegisterEsr1FieldIdleShift = 7
	RegisterEsr1FieldIdleMask  = 0x80
)

// GetIdle This bit indicates when CAN bus is in IDLE state.Refer to .
func (r *RegisterEsr1Type) GetIdle() RegisterEsr1FieldIdleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldIdleMask) != 0
}

type RegisterEsr1FieldRxwrnEnumType bool

const (
	// RegisterEsr1FieldRxwrnEnumRxwrn_0 No such occurrence
	RegisterEsr1FieldRxwrnEnumRxwrn_0 RegisterEsr1FieldRxwrnEnumType = false

	// RegisterEsr1FieldRxwrnEnumRxwrn_1 Rx_Err_Counter >= 96
	RegisterEsr1FieldRxwrnEnumRxwrn_1 RegisterEsr1FieldRxwrnEnumType = true

	RegisterEsr1FieldRxwrnShift = 8
	RegisterEsr1FieldRxwrnMask  = 0x100
)

// GetRxwrn This bit indicates when repetitive errors are occurring during message reception.
func (r *RegisterEsr1Type) GetRxwrn() RegisterEsr1FieldRxwrnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldRxwrnMask) != 0
}

type RegisterEsr1FieldTxwrnEnumType bool

const (
	// RegisterEsr1FieldTxwrnEnumTxwrn_0 No such occurrence
	RegisterEsr1FieldTxwrnEnumTxwrn_0 RegisterEsr1FieldTxwrnEnumType = false

	// RegisterEsr1FieldTxwrnEnumTxwrn_1 TX_Err_Counter >= 96
	RegisterEsr1FieldTxwrnEnumTxwrn_1 RegisterEsr1FieldTxwrnEnumType = true

	RegisterEsr1FieldTxwrnShift = 9
	RegisterEsr1FieldTxwrnMask  = 0x200
)

// GetTxwrn This bit indicates when repetitive errors are occurring during message transmission.
func (r *RegisterEsr1Type) GetTxwrn() RegisterEsr1FieldTxwrnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldTxwrnMask) != 0
}

type RegisterEsr1FieldStferrEnumType bool

const (
	// RegisterEsr1FieldStferrEnumStferr_0 No such occurrence.
	RegisterEsr1FieldStferrEnumStferr_0 RegisterEsr1FieldStferrEnumType = false

	// RegisterEsr1FieldStferrEnumStferr_1 A Stuffing Error occurred since last read of this register.
	RegisterEsr1FieldStferrEnumStferr_1 RegisterEsr1FieldStferrEnumType = true

	RegisterEsr1FieldStferrShift = 10
	RegisterEsr1FieldStferrMask  = 0x400
)

// GetStferr This bit indicates that a Stuffing Error has been detected.
func (r *RegisterEsr1Type) GetStferr() RegisterEsr1FieldStferrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldStferrMask) != 0
}

type RegisterEsr1FieldFrmerrEnumType bool

const (
	// RegisterEsr1FieldFrmerrEnumFrmerr_0 No such occurrence
	RegisterEsr1FieldFrmerrEnumFrmerr_0 RegisterEsr1FieldFrmerrEnumType = false

	// RegisterEsr1FieldFrmerrEnumFrmerr_1 A Form Error occurred since last read of this register
	RegisterEsr1FieldFrmerrEnumFrmerr_1 RegisterEsr1FieldFrmerrEnumType = true

	RegisterEsr1FieldFrmerrShift = 11
	RegisterEsr1FieldFrmerrMask  = 0x800
)

// GetFrmerr This bit indicates that a Form Error has been detected by the receiver node, i
func (r *RegisterEsr1Type) GetFrmerr() RegisterEsr1FieldFrmerrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldFrmerrMask) != 0
}

type RegisterEsr1FieldCrcerrEnumType bool

const (
	// RegisterEsr1FieldCrcerrEnumCrcerr_0 No such occurrence
	RegisterEsr1FieldCrcerrEnumCrcerr_0 RegisterEsr1FieldCrcerrEnumType = false

	// RegisterEsr1FieldCrcerrEnumCrcerr_1 A CRC error occurred since last read of this register.
	RegisterEsr1FieldCrcerrEnumCrcerr_1 RegisterEsr1FieldCrcerrEnumType = true

	RegisterEsr1FieldCrcerrShift = 12
	RegisterEsr1FieldCrcerrMask  = 0x1000
)

// GetCrcerr This bit indicates that a CRC Error has been detected by the receiver node, i
func (r *RegisterEsr1Type) GetCrcerr() RegisterEsr1FieldCrcerrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldCrcerrMask) != 0
}

type RegisterEsr1FieldAckerrEnumType bool

const (
	// RegisterEsr1FieldAckerrEnumAckerr_0 No such occurrence
	RegisterEsr1FieldAckerrEnumAckerr_0 RegisterEsr1FieldAckerrEnumType = false

	// RegisterEsr1FieldAckerrEnumAckerr_1 An ACK error occurred since last read of this register
	RegisterEsr1FieldAckerrEnumAckerr_1 RegisterEsr1FieldAckerrEnumType = true

	RegisterEsr1FieldAckerrShift = 13
	RegisterEsr1FieldAckerrMask  = 0x2000
)

// GetAckerr This bit indicates that an Acknowledge Error has been detected by the transmitter node, i
func (r *RegisterEsr1Type) GetAckerr() RegisterEsr1FieldAckerrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldAckerrMask) != 0
}

type RegisterEsr1FieldBit0errEnumType bool

const (
	// RegisterEsr1FieldBit0errEnumBit0err_0 No such occurrence
	RegisterEsr1FieldBit0errEnumBit0err_0 RegisterEsr1FieldBit0errEnumType = false

	// RegisterEsr1FieldBit0errEnumBit0err_1 At least one bit sent as dominant is received as recessive
	RegisterEsr1FieldBit0errEnumBit0err_1 RegisterEsr1FieldBit0errEnumType = true

	RegisterEsr1FieldBit0errShift = 14
	RegisterEsr1FieldBit0errMask  = 0x4000
)

// GetBit0err This bit indicates when an inconsistency occurs between the transmitted and the received bit in a message
func (r *RegisterEsr1Type) GetBit0err() RegisterEsr1FieldBit0errEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldBit0errMask) != 0
}

type RegisterEsr1FieldBit1errEnumType bool

const (
	// RegisterEsr1FieldBit1errEnumBit1err_0 No such occurrence
	RegisterEsr1FieldBit1errEnumBit1err_0 RegisterEsr1FieldBit1errEnumType = false

	// RegisterEsr1FieldBit1errEnumBit1err_1 At least one bit sent as recessive is received as dominant
	RegisterEsr1FieldBit1errEnumBit1err_1 RegisterEsr1FieldBit1errEnumType = true

	RegisterEsr1FieldBit1errShift = 15
	RegisterEsr1FieldBit1errMask  = 0x8000
)

// GetBit1err This bit indicates when an inconsistency occurs between the transmitted and the received bit in a message
func (r *RegisterEsr1Type) GetBit1err() RegisterEsr1FieldBit1errEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldBit1errMask) != 0
}

type RegisterEsr1FieldRwrnintEnumType bool

const (
	// RegisterEsr1FieldRwrnintEnumRwrnint_0 No such occurrence
	RegisterEsr1FieldRwrnintEnumRwrnint_0 RegisterEsr1FieldRwrnintEnumType = false

	// RegisterEsr1FieldRwrnintEnumRwrnint_1 The Rx error counter transition from < 96 to >= 96
	RegisterEsr1FieldRwrnintEnumRwrnint_1 RegisterEsr1FieldRwrnintEnumType = true

	RegisterEsr1FieldRwrnintShift = 16
	RegisterEsr1FieldRwrnintMask  = 0x10000
)

// GetRwrnint If the WRN_EN bit in MCR is asserted, the RWRN_INT bit is set when the RX_WRN flag transition from '0' to '1', meaning that the Rx error counters reached 96
func (r *RegisterEsr1Type) GetRwrnint() RegisterEsr1FieldRwrnintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldRwrnintMask) != 0
}

// SetRwrnint If the WRN_EN bit in MCR is asserted, the RWRN_INT bit is set when the RX_WRN flag transition from '0' to '1', meaning that the Rx error counters reached 96
func (r *RegisterEsr1Type) SetRwrnint(value RegisterEsr1FieldRwrnintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEsr1FieldRwrnintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEsr1FieldRwrnintMask)
	}
}

type RegisterEsr1FieldTwrnintEnumType bool

const (
	// RegisterEsr1FieldTwrnintEnumTwrnint_0 No such occurrence
	RegisterEsr1FieldTwrnintEnumTwrnint_0 RegisterEsr1FieldTwrnintEnumType = false

	// RegisterEsr1FieldTwrnintEnumTwrnint_1 The Tx error counter transition from < 96 to >= 96
	RegisterEsr1FieldTwrnintEnumTwrnint_1 RegisterEsr1FieldTwrnintEnumType = true

	RegisterEsr1FieldTwrnintShift = 17
	RegisterEsr1FieldTwrnintMask  = 0x20000
)

// GetTwrnint If the WRN_EN bit in MCR is asserted, the TWRN_INT bit is set when the TX_WRN flag transition from '0' to '1', meaning that the Tx error counter reached 96
func (r *RegisterEsr1Type) GetTwrnint() RegisterEsr1FieldTwrnintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldTwrnintMask) != 0
}

// SetTwrnint If the WRN_EN bit in MCR is asserted, the TWRN_INT bit is set when the TX_WRN flag transition from '0' to '1', meaning that the Tx error counter reached 96
func (r *RegisterEsr1Type) SetTwrnint(value RegisterEsr1FieldTwrnintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEsr1FieldTwrnintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEsr1FieldTwrnintMask)
	}
}

type RegisterEsr1FieldSynchEnumType bool

const (
	// RegisterEsr1FieldSynchEnumSynch_0 FlexCAN is not synchronized to the CAN bus
	RegisterEsr1FieldSynchEnumSynch_0 RegisterEsr1FieldSynchEnumType = false

	// RegisterEsr1FieldSynchEnumSynch_1 FlexCAN is synchronized to the CAN bus
	RegisterEsr1FieldSynchEnumSynch_1 RegisterEsr1FieldSynchEnumType = true

	RegisterEsr1FieldSynchShift = 18
	RegisterEsr1FieldSynchMask  = 0x40000
)

// GetSynch This read-only flag indicates whether the FlexCAN is synchronized to the CAN bus and able to participate in the communication process
func (r *RegisterEsr1Type) GetSynch() RegisterEsr1FieldSynchEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr1FieldSynchMask) != 0
}

// RegisterImask2Type Interrupt Masks 2 Register
type RegisterImask2Type uint32

func (r *RegisterImask2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImask2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImask2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImask2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImask2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterImask2FieldBufhmEnumType uint32

const (
	// RegisterImask2FieldBufhmEnumBufhm_0 The corresponding buffer Interrupt is disabled
	RegisterImask2FieldBufhmEnumBufhm_0 RegisterImask2FieldBufhmEnumType = 0x0

	// RegisterImask2FieldBufhmEnumBufhm_1 The corresponding buffer Interrupt is enabled
	RegisterImask2FieldBufhmEnumBufhm_1 RegisterImask2FieldBufhmEnumType = 0x1

	RegisterImask2FieldBufhmShift = 0
	RegisterImask2FieldBufhmMask  = 0xffffffff
)

// GetBufhm Each bit enables or disables the respective FLEXCAN Message Buffer (MB32 to MB63) Interrupt
func (r *RegisterImask2Type) GetBufhm() RegisterImask2FieldBufhmEnumType {
	return RegisterImask2FieldBufhmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterImask2FieldBufhmMask) >> RegisterImask2FieldBufhmShift)
}

// SetBufhm Each bit enables or disables the respective FLEXCAN Message Buffer (MB32 to MB63) Interrupt
func (r *RegisterImask2Type) SetBufhm(value RegisterImask2FieldBufhmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImask2FieldBufhmMask)|(uint32(value)<<RegisterImask2FieldBufhmShift))
}

// RegisterImask1Type Interrupt Masks 1 Register
type RegisterImask1Type uint32

func (r *RegisterImask1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImask1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImask1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImask1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImask1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterImask1FieldBuflmEnumType uint32

const (
	// RegisterImask1FieldBuflmEnumBuflm_0 The corresponding buffer Interrupt is disabled
	RegisterImask1FieldBuflmEnumBuflm_0 RegisterImask1FieldBuflmEnumType = 0x0

	// RegisterImask1FieldBuflmEnumBuflm_1 The corresponding buffer Interrupt is enabled
	RegisterImask1FieldBuflmEnumBuflm_1 RegisterImask1FieldBuflmEnumType = 0x1

	RegisterImask1FieldBuflmShift = 0
	RegisterImask1FieldBuflmMask  = 0xffffffff
)

// GetBuflm Each bit enables or disables the respective FLEXCAN Message Buffer (MB0 to MB31) Interrupt
func (r *RegisterImask1Type) GetBuflm() RegisterImask1FieldBuflmEnumType {
	return RegisterImask1FieldBuflmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterImask1FieldBuflmMask) >> RegisterImask1FieldBuflmShift)
}

// SetBuflm Each bit enables or disables the respective FLEXCAN Message Buffer (MB0 to MB31) Interrupt
func (r *RegisterImask1Type) SetBuflm(value RegisterImask1FieldBuflmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImask1FieldBuflmMask)|(uint32(value)<<RegisterImask1FieldBuflmShift))
}

// RegisterIflag2Type Interrupt Flags 2 Register
type RegisterIflag2Type uint32

func (r *RegisterIflag2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIflag2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIflag2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIflag2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIflag2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIflag2FieldBufhiEnumType uint32

const (
	// RegisterIflag2FieldBufhiEnumBufhi_0 No such occurrence
	RegisterIflag2FieldBufhiEnumBufhi_0 RegisterIflag2FieldBufhiEnumType = 0x0

	// RegisterIflag2FieldBufhiEnumBufhi_1 The corresponding buffer has successfully completed transmission or reception
	RegisterIflag2FieldBufhiEnumBufhi_1 RegisterIflag2FieldBufhiEnumType = 0x1

	RegisterIflag2FieldBufhiShift = 0
	RegisterIflag2FieldBufhiMask  = 0xffffffff
)

// GetBufhi Each bit flags the respective FLEXCAN Message Buffer (MB32 to MB63) interrupt.
func (r *RegisterIflag2Type) GetBufhi() RegisterIflag2FieldBufhiEnumType {
	return RegisterIflag2FieldBufhiEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIflag2FieldBufhiMask) >> RegisterIflag2FieldBufhiShift)
}

// SetBufhi Each bit flags the respective FLEXCAN Message Buffer (MB32 to MB63) interrupt.
func (r *RegisterIflag2Type) SetBufhi(value RegisterIflag2FieldBufhiEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIflag2FieldBufhiMask)|(uint32(value)<<RegisterIflag2FieldBufhiShift))
}

// RegisterIflag1Type Interrupt Flags 1 Register
type RegisterIflag1Type uint32

func (r *RegisterIflag1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIflag1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIflag1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIflag1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIflag1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIflag1FieldBuf4to0iEnumType uint8

const (
	// RegisterIflag1FieldBuf4to0iEnumBuf4to0i_0 No such occurrence
	RegisterIflag1FieldBuf4to0iEnumBuf4to0i_0 RegisterIflag1FieldBuf4to0iEnumType = 0x0

	// RegisterIflag1FieldBuf4to0iEnumBuf4to0i_1 Corresponding MB completed transmission/reception
	RegisterIflag1FieldBuf4to0iEnumBuf4to0i_1 RegisterIflag1FieldBuf4to0iEnumType = 0x1

	RegisterIflag1FieldBuf4to0iShift = 0
	RegisterIflag1FieldBuf4to0iMask  = 0x1f
)

// GetBuf4to0i If the Rx FIFO is not enabled, these bits flag the interrupts for MB0 to MB4
func (r *RegisterIflag1Type) GetBuf4to0i() RegisterIflag1FieldBuf4to0iEnumType {
	return RegisterIflag1FieldBuf4to0iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIflag1FieldBuf4to0iMask) >> RegisterIflag1FieldBuf4to0iShift)
}

// SetBuf4to0i If the Rx FIFO is not enabled, these bits flag the interrupts for MB0 to MB4
func (r *RegisterIflag1Type) SetBuf4to0i(value RegisterIflag1FieldBuf4to0iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIflag1FieldBuf4to0iMask)|(uint32(value)<<RegisterIflag1FieldBuf4to0iShift))
}

type RegisterIflag1FieldBuf5iEnumType bool

const (
	// RegisterIflag1FieldBuf5iEnumBuf5i_0 No such occurrence
	RegisterIflag1FieldBuf5iEnumBuf5i_0 RegisterIflag1FieldBuf5iEnumType = false

	// RegisterIflag1FieldBuf5iEnumBuf5i_1 MB5 completed transmission/reception or frames available in the FIFO
	RegisterIflag1FieldBuf5iEnumBuf5i_1 RegisterIflag1FieldBuf5iEnumType = true

	RegisterIflag1FieldBuf5iShift = 5
	RegisterIflag1FieldBuf5iMask  = 0x20
)

// GetBuf5i If the Rx FIFO is not enabled, this bit flags the interrupt for MB5
func (r *RegisterIflag1Type) GetBuf5i() RegisterIflag1FieldBuf5iEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIflag1FieldBuf5iMask) != 0
}

// SetBuf5i If the Rx FIFO is not enabled, this bit flags the interrupt for MB5
func (r *RegisterIflag1Type) SetBuf5i(value RegisterIflag1FieldBuf5iEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIflag1FieldBuf5iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIflag1FieldBuf5iMask)
	}
}

type RegisterIflag1FieldBuf6iEnumType bool

const (
	// RegisterIflag1FieldBuf6iEnumBuf6i_0 No such occurrence
	RegisterIflag1FieldBuf6iEnumBuf6i_0 RegisterIflag1FieldBuf6iEnumType = false

	// RegisterIflag1FieldBuf6iEnumBuf6i_1 MB6 completed transmission/reception or FIFO almost full
	RegisterIflag1FieldBuf6iEnumBuf6i_1 RegisterIflag1FieldBuf6iEnumType = true

	RegisterIflag1FieldBuf6iShift = 6
	RegisterIflag1FieldBuf6iMask  = 0x40
)

// GetBuf6i If the Rx FIFO is not enabled, this bit flags the interrupt for MB6
func (r *RegisterIflag1Type) GetBuf6i() RegisterIflag1FieldBuf6iEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIflag1FieldBuf6iMask) != 0
}

// SetBuf6i If the Rx FIFO is not enabled, this bit flags the interrupt for MB6
func (r *RegisterIflag1Type) SetBuf6i(value RegisterIflag1FieldBuf6iEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIflag1FieldBuf6iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIflag1FieldBuf6iMask)
	}
}

type RegisterIflag1FieldBuf7iEnumType bool

const (
	// RegisterIflag1FieldBuf7iEnumBuf7i_0 No such occurrence
	RegisterIflag1FieldBuf7iEnumBuf7i_0 RegisterIflag1FieldBuf7iEnumType = false

	// RegisterIflag1FieldBuf7iEnumBuf7i_1 MB7 completed transmission/reception or FIFO overflow
	RegisterIflag1FieldBuf7iEnumBuf7i_1 RegisterIflag1FieldBuf7iEnumType = true

	RegisterIflag1FieldBuf7iShift = 7
	RegisterIflag1FieldBuf7iMask  = 0x80
)

// GetBuf7i If the Rx FIFO is not enabled, this bit flags the interrupt for MB7
func (r *RegisterIflag1Type) GetBuf7i() RegisterIflag1FieldBuf7iEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIflag1FieldBuf7iMask) != 0
}

// SetBuf7i If the Rx FIFO is not enabled, this bit flags the interrupt for MB7
func (r *RegisterIflag1Type) SetBuf7i(value RegisterIflag1FieldBuf7iEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIflag1FieldBuf7iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIflag1FieldBuf7iMask)
	}
}

type RegisterIflag1FieldBuf31to8iEnumType uint32

const (
	// RegisterIflag1FieldBuf31to8iEnumBuf31to8i_0 No such occurrence
	RegisterIflag1FieldBuf31to8iEnumBuf31to8i_0 RegisterIflag1FieldBuf31to8iEnumType = 0x0

	// RegisterIflag1FieldBuf31to8iEnumBuf31to8i_1 The corresponding MB has successfully completed transmission or reception
	RegisterIflag1FieldBuf31to8iEnumBuf31to8i_1 RegisterIflag1FieldBuf31to8iEnumType = 0x1

	RegisterIflag1FieldBuf31to8iShift = 8
	RegisterIflag1FieldBuf31to8iMask  = 0xffffff00
)

// GetBuf31to8i Each bit flags the respective FLEXCAN Message Buffer (MB8 to MB31) interrupt.
func (r *RegisterIflag1Type) GetBuf31to8i() RegisterIflag1FieldBuf31to8iEnumType {
	return RegisterIflag1FieldBuf31to8iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIflag1FieldBuf31to8iMask) >> RegisterIflag1FieldBuf31to8iShift)
}

// SetBuf31to8i Each bit flags the respective FLEXCAN Message Buffer (MB8 to MB31) interrupt.
func (r *RegisterIflag1Type) SetBuf31to8i(value RegisterIflag1FieldBuf31to8iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIflag1FieldBuf31to8iMask)|(uint32(value)<<RegisterIflag1FieldBuf31to8iShift))
}

// RegisterCtrl2Type Control 2 Register
type RegisterCtrl2Type uint32

func (r *RegisterCtrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrl2FieldEacenEnumType bool

const (
	// RegisterCtrl2FieldEacenEnumEacen_0 Rx Mailbox filter's IDE bit is always compared and RTR is never compared despite mask bits.
	RegisterCtrl2FieldEacenEnumEacen_0 RegisterCtrl2FieldEacenEnumType = false

	// RegisterCtrl2FieldEacenEnumEacen_1 Enables the comparison of both Rx Mailbox filter's IDE and RTR bit with their corresponding bits within the incoming frame. Mask bits do apply.
	RegisterCtrl2FieldEacenEnumEacen_1 RegisterCtrl2FieldEacenEnumType = true

	RegisterCtrl2FieldEacenShift = 16
	RegisterCtrl2FieldEacenMask  = 0x10000
)

// GetEacen This bit controls the comparison of IDE and RTR bits within Rx Mailboxes filters with their corresponding bits in the incoming frame by the matching process
func (r *RegisterCtrl2Type) GetEacen() RegisterCtrl2FieldEacenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldEacenMask) != 0
}

// SetEacen This bit controls the comparison of IDE and RTR bits within Rx Mailboxes filters with their corresponding bits in the incoming frame by the matching process
func (r *RegisterCtrl2Type) SetEacen(value RegisterCtrl2FieldEacenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldEacenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldEacenMask)
	}
}

type RegisterCtrl2FieldRrsEnumType bool

const (
	// RegisterCtrl2FieldRrsEnumRrs_0 Remote Response Frame is generated
	RegisterCtrl2FieldRrsEnumRrs_0 RegisterCtrl2FieldRrsEnumType = false

	// RegisterCtrl2FieldRrsEnumRrs_1 Remote Request Frame is stored
	RegisterCtrl2FieldRrsEnumRrs_1 RegisterCtrl2FieldRrsEnumType = true

	RegisterCtrl2FieldRrsShift = 17
	RegisterCtrl2FieldRrsMask  = 0x20000
)

// GetRrs If this bit is asserted Remote Request Frame is submitted to a matching process and stored in the corresponding Message Buffer in the same fashion of a Data Frame
func (r *RegisterCtrl2Type) GetRrs() RegisterCtrl2FieldRrsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldRrsMask) != 0
}

// SetRrs If this bit is asserted Remote Request Frame is submitted to a matching process and stored in the corresponding Message Buffer in the same fashion of a Data Frame
func (r *RegisterCtrl2Type) SetRrs(value RegisterCtrl2FieldRrsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldRrsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldRrsMask)
	}
}

type RegisterCtrl2FieldMrpEnumType bool

const (
	// RegisterCtrl2FieldMrpEnumMrp_0 Matching starts from Rx FIFO and continues on Mailboxes
	RegisterCtrl2FieldMrpEnumMrp_0 RegisterCtrl2FieldMrpEnumType = false

	// RegisterCtrl2FieldMrpEnumMrp_1 Matching starts from Mailboxes and continues on Rx FIFO
	RegisterCtrl2FieldMrpEnumMrp_1 RegisterCtrl2FieldMrpEnumType = true

	RegisterCtrl2FieldMrpShift = 18
	RegisterCtrl2FieldMrpMask  = 0x40000
)

// GetMrp If this bit is set the matching process starts from the Mailboxes and if no match occurs the matching continues on the Rx FIFO
func (r *RegisterCtrl2Type) GetMrp() RegisterCtrl2FieldMrpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMrpMask) != 0
}

// SetMrp If this bit is set the matching process starts from the Mailboxes and if no match occurs the matching continues on the Rx FIFO
func (r *RegisterCtrl2Type) SetMrp(value RegisterCtrl2FieldMrpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldMrpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMrpMask)
	}
}

const (
	RegisterCtrl2FieldTasdShift = 19
	RegisterCtrl2FieldTasdMask  = 0xf80000
)

// GetTasd This 5-bit field indicates how many CAN bits the Tx arbitration process start point can be delayed from the first bit of CRC field on CAN bus
func (r *RegisterCtrl2Type) GetTasd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldTasdMask) >> RegisterCtrl2FieldTasdShift)
}

// SetTasd This 5-bit field indicates how many CAN bits the Tx arbitration process start point can be delayed from the first bit of CRC field on CAN bus
func (r *RegisterCtrl2Type) SetTasd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldTasdMask)|(uint32(value)<<RegisterCtrl2FieldTasdShift))
}

const (
	RegisterCtrl2FieldRffnShift = 24
	RegisterCtrl2FieldRffnMask  = 0xf000000
)

// GetRffn This 4-bit field defines the number of Rx FIFO filters according to
func (r *RegisterCtrl2Type) GetRffn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldRffnMask) >> RegisterCtrl2FieldRffnShift)
}

// SetRffn This 4-bit field defines the number of Rx FIFO filters according to
func (r *RegisterCtrl2Type) SetRffn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldRffnMask)|(uint32(value)<<RegisterCtrl2FieldRffnShift))
}

type RegisterCtrl2FieldWrmfrzEnumType bool

const (
	// RegisterCtrl2FieldWrmfrzEnumWrmfrz_0 Keep the write access restricted in some regions of FlexCAN memory
	RegisterCtrl2FieldWrmfrzEnumWrmfrz_0 RegisterCtrl2FieldWrmfrzEnumType = false

	// RegisterCtrl2FieldWrmfrzEnumWrmfrz_1 Enable unrestricted write access to FlexCAN memory
	RegisterCtrl2FieldWrmfrzEnumWrmfrz_1 RegisterCtrl2FieldWrmfrzEnumType = true

	RegisterCtrl2FieldWrmfrzShift = 28
	RegisterCtrl2FieldWrmfrzMask  = 0x10000000
)

// GetWrmfrz Enable unrestricted write access to FlexCAN memory in Freeze mode
func (r *RegisterCtrl2Type) GetWrmfrz() RegisterCtrl2FieldWrmfrzEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldWrmfrzMask) != 0
}

// SetWrmfrz Enable unrestricted write access to FlexCAN memory in Freeze mode
func (r *RegisterCtrl2Type) SetWrmfrz(value RegisterCtrl2FieldWrmfrzEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldWrmfrzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldWrmfrzMask)
	}
}

// RegisterEsr2Type Error and Status 2 Register
type RegisterEsr2Type uint32

func (r *RegisterEsr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEsr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEsr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEsr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEsr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEsr2FieldImbEnumType bool

const (
	// RegisterEsr2FieldImbEnumImb_0 If ESR2[VPS] is asserted, the ESR2[LPTM] is not an inactive Mailbox.
	RegisterEsr2FieldImbEnumImb_0 RegisterEsr2FieldImbEnumType = false

	// RegisterEsr2FieldImbEnumImb_1 If ESR2[VPS] is asserted, there is at least one inactive Mailbox. LPTM content is the number of the first one.
	RegisterEsr2FieldImbEnumImb_1 RegisterEsr2FieldImbEnumType = true

	RegisterEsr2FieldImbShift = 13
	RegisterEsr2FieldImbMask  = 0x2000
)

// GetImb If ESR2[VPS] is asserted, this bit indicates whether there is any inactive Mailbox (CODE field is either 0b1000 or 0b0000)
func (r *RegisterEsr2Type) GetImb() RegisterEsr2FieldImbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr2FieldImbMask) != 0
}

type RegisterEsr2FieldVpsEnumType bool

const (
	// RegisterEsr2FieldVpsEnumVps_0 Contents of IMB and LPTM are invalid
	RegisterEsr2FieldVpsEnumVps_0 RegisterEsr2FieldVpsEnumType = false

	// RegisterEsr2FieldVpsEnumVps_1 Contents of IMB and LPTM are valid
	RegisterEsr2FieldVpsEnumVps_1 RegisterEsr2FieldVpsEnumType = true

	RegisterEsr2FieldVpsShift = 14
	RegisterEsr2FieldVpsMask  = 0x4000
)

// GetVps This bit indicates whether IMB and LPTM contents are currently valid or not
func (r *RegisterEsr2Type) GetVps() RegisterEsr2FieldVpsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEsr2FieldVpsMask) != 0
}

const (
	RegisterEsr2FieldLptmShift = 16
	RegisterEsr2FieldLptmMask  = 0x7f0000
)

// GetLptm If ESR2[VPS] is asserted, his 7-bit field indicates the lowest number inactive Mailbox (refer to IMB bit description)
func (r *RegisterEsr2Type) GetLptm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEsr2FieldLptmMask) >> RegisterEsr2FieldLptmShift)
}

// RegisterCrcrType CRC Register
type RegisterCrcrType uint32

func (r *RegisterCrcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcrFieldTxcrcShift = 0
	RegisterCrcrFieldTxcrcMask  = 0x7fff
)

// GetTxcrc This field indicates the CRC value of the last message transmitted
func (r *RegisterCrcrType) GetTxcrc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCrcrFieldTxcrcMask) >> RegisterCrcrFieldTxcrcShift)
}

const (
	RegisterCrcrFieldMbcrcShift = 16
	RegisterCrcrFieldMbcrcMask  = 0x7f0000
)

// GetMbcrc This field indicates the number of the Mailbox corresponding to the value in TXCRC field.
func (r *RegisterCrcrType) GetMbcrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrcrFieldMbcrcMask) >> RegisterCrcrFieldMbcrcShift)
}

// RegisterRxfgmaskType Rx FIFO Global Mask Register
type RegisterRxfgmaskType uint32

func (r *RegisterRxfgmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxfgmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxfgmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxfgmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxfgmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxfgmaskFieldFgmEnumType uint32

const (
	// RegisterRxfgmaskFieldFgmEnumFgm_0 The corresponding bit in the filter is "don't care"
	RegisterRxfgmaskFieldFgmEnumFgm_0 RegisterRxfgmaskFieldFgmEnumType = 0x0

	// RegisterRxfgmaskFieldFgmEnumFgm_1 The corresponding bit in the filter is checked
	RegisterRxfgmaskFieldFgmEnumFgm_1 RegisterRxfgmaskFieldFgmEnumType = 0x1

	RegisterRxfgmaskFieldFgmShift = 0
	RegisterRxfgmaskFieldFgmMask  = 0xffffffff
)

// GetFgm These bits mask the ID Filter Table elements bits in a perfect alignment
func (r *RegisterRxfgmaskType) GetFgm() RegisterRxfgmaskFieldFgmEnumType {
	return RegisterRxfgmaskFieldFgmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRxfgmaskFieldFgmMask) >> RegisterRxfgmaskFieldFgmShift)
}

// SetFgm These bits mask the ID Filter Table elements bits in a perfect alignment
func (r *RegisterRxfgmaskType) SetFgm(value RegisterRxfgmaskFieldFgmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxfgmaskFieldFgmMask)|(uint32(value)<<RegisterRxfgmaskFieldFgmShift))
}

// RegisterRxfirType Rx FIFO Information Register
type RegisterRxfirType uint32

func (r *RegisterRxfirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxfirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxfirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxfirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxfirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxfirFieldIdhitShift = 0
	RegisterRxfirFieldIdhitMask  = 0x1ff
)

// GetIdhit This 9-bit field indicates which Identifier Acceptance Filter (see Rx FIFO Structure) was hit by the received message that is in the output of the Rx FIFO
func (r *RegisterRxfirType) GetIdhit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxfirFieldIdhitMask) >> RegisterRxfirFieldIdhitShift)
}

// RegisterDbg1Type Debug 1 register
type RegisterDbg1Type uint32

func (r *RegisterDbg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbg1FieldCfsmShift = 0
	RegisterDbg1FieldCfsmMask  = 0x3f
)

// GetCfsm CAN Finite State Machine
func (r *RegisterDbg1Type) GetCfsm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbg1FieldCfsmMask) >> RegisterDbg1FieldCfsmShift)
}

const (
	RegisterDbg1FieldCbnShift = 24
	RegisterDbg1FieldCbnMask  = 0x1f000000
)

// GetCbn CAN Bit Number
func (r *RegisterDbg1Type) GetCbn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbg1FieldCbnMask) >> RegisterDbg1FieldCbnShift)
}

// RegisterDbg2Type Debug 2 register
type RegisterDbg2Type uint32

func (r *RegisterDbg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbg2FieldRmpShift = 0
	RegisterDbg2FieldRmpMask  = 0x7f
)

// GetRmp Rx Matching Pointer
func (r *RegisterDbg2Type) GetRmp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbg2FieldRmpMask) >> RegisterDbg2FieldRmpShift)
}

type RegisterDbg2FieldMppEnumType bool

const (
	// RegisterDbg2FieldMppEnumMpp_0 No matching process ongoing.
	RegisterDbg2FieldMppEnumMpp_0 RegisterDbg2FieldMppEnumType = false

	// RegisterDbg2FieldMppEnumMpp_1 Matching process is in progress.
	RegisterDbg2FieldMppEnumMpp_1 RegisterDbg2FieldMppEnumType = true

	RegisterDbg2FieldMppShift = 7
	RegisterDbg2FieldMppMask  = 0x80
)

// GetMpp Matching Process in Progress
func (r *RegisterDbg2Type) GetMpp() RegisterDbg2FieldMppEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbg2FieldMppMask) != 0
}

const (
	RegisterDbg2FieldTapShift = 8
	RegisterDbg2FieldTapMask  = 0x7f00
)

// GetTap Tx Arbitration Pointer
func (r *RegisterDbg2Type) GetTap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbg2FieldTapMask) >> RegisterDbg2FieldTapShift)
}

type RegisterDbg2FieldAppEnumType bool

const (
	// RegisterDbg2FieldAppEnumApp_0 No matching process ongoing.
	RegisterDbg2FieldAppEnumApp_0 RegisterDbg2FieldAppEnumType = false

	// RegisterDbg2FieldAppEnumApp_1 Matching process is in progress.
	RegisterDbg2FieldAppEnumApp_1 RegisterDbg2FieldAppEnumType = true

	RegisterDbg2FieldAppShift = 15
	RegisterDbg2FieldAppMask  = 0x8000
)

// GetApp Arbitration Process in Progress
func (r *RegisterDbg2Type) GetApp() RegisterDbg2FieldAppEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbg2FieldAppMask) != 0
}

// RegisterRximrType Rx Individual Mask Registers
type RegisterRximrType uint32

func (r *RegisterRximrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRximrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRximrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRximrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRximrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRximrFieldMiEnumType uint32

const (
	// RegisterRximrFieldMiEnumMi_0 the corresponding bit in the filter is "don't care"
	RegisterRximrFieldMiEnumMi_0 RegisterRximrFieldMiEnumType = 0x0

	// RegisterRximrFieldMiEnumMi_1 The corresponding bit in the filter is checked
	RegisterRximrFieldMiEnumMi_1 RegisterRximrFieldMiEnumType = 0x1

	RegisterRximrFieldMiShift = 0
	RegisterRximrFieldMiMask  = 0xffffffff
)

// GetMi These bits mask both Mailbox filter and Rx FIFO ID Filter Table element in distinct ways
func (r *RegisterRximrType) GetMi() RegisterRximrFieldMiEnumType {
	return RegisterRximrFieldMiEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRximrFieldMiMask) >> RegisterRximrFieldMiShift)
}

// SetMi These bits mask both Mailbox filter and Rx FIFO ID Filter Table element in distinct ways
func (r *RegisterRximrType) SetMi(value RegisterRximrFieldMiEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRximrFieldMiMask)|(uint32(value)<<RegisterRximrFieldMiShift))
}

// RegisterGfwrType Glitch Filter Width Registers
type RegisterGfwrType uint32

func (r *RegisterGfwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGfwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGfwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGfwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGfwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGfwrFieldGfwrShift = 0
	RegisterGfwrFieldGfwrMask  = 0xff
)

// GetGfwr It determines the Glitch Filter Width
func (r *RegisterGfwrType) GetGfwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGfwrFieldGfwrMask) >> RegisterGfwrFieldGfwrShift)
}

// SetGfwr It determines the Glitch Filter Width
func (r *RegisterGfwrType) SetGfwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGfwrFieldGfwrMask)|(uint32(value)<<RegisterGfwrFieldGfwrShift))
}
