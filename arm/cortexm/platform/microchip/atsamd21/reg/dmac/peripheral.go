//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package dmac

import (
	"unsafe"
	"volatile"
)

var (
	Dmac = (*_dmac)(unsafe.Pointer(uintptr(0x41004800)))
)

type _dmac struct {
	Ctrl       RegisterCtrlType
	Crcctrl    RegisterCrcctrlType
	Crcdatain  RegisterCrcdatainType
	Crcchksum  RegisterCrcchksumType
	Crcstatus  RegisterCrcstatusType
	Dbgctrl    RegisterDbgctrlType
	Qosctrl    RegisterQosctrlType
	_          [1]byte
	Swtrigctrl RegisterSwtrigctrlType
	Prictrl0   RegisterPrictrl0Type
	_          [8]byte
	Intpend    RegisterIntpendType
	_          [2]byte
	Intstatus  RegisterIntstatusType
	Busych     RegisterBusychType
	Pendch     RegisterPendchType
	Active     RegisterActiveType
	Baseaddr   RegisterBaseaddrType
	Wrbaddr    RegisterWrbaddrType
	_          [3]byte
	Chid       RegisterChidType
	Chctrla    RegisterChctrlaType
	_          [3]byte
	Chctrlb    RegisterChctrlbType
	_          [4]byte
	Chintenclr RegisterChintenclrType
	Chintenset RegisterChintensetType
	Chintflag  RegisterChintflagType
	Chstatus   RegisterChstatusType
}

// RegisterCtrlType Control
type RegisterCtrlType uint16

func (r *RegisterCtrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf06)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf06)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSwrstShift = 0
	RegisterCtrlFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlType) GetSwrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSwrst() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf06)|RegisterCtrlFieldSwrstMask)
}

const (
	RegisterCtrlFieldDmaenableShift = 1
	RegisterCtrlFieldDmaenableMask  = 0x2
)

// GetDmaenable DMA Enable
func (r *RegisterCtrlType) GetDmaenable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldDmaenableMask) != 0
}

// SetDmaenable DMA Enable
func (r *RegisterCtrlType) SetDmaenable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf04)|RegisterCtrlFieldDmaenableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf04)&^RegisterCtrlFieldDmaenableMask)
	}
}

const (
	RegisterCtrlFieldCrcenableShift = 2
	RegisterCtrlFieldCrcenableMask  = 0x4
)

// GetCrcenable CRC Enable
func (r *RegisterCtrlType) GetCrcenable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldCrcenableMask) != 0
}

// SetCrcenable CRC Enable
func (r *RegisterCtrlType) SetCrcenable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf02)|RegisterCtrlFieldCrcenableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf02)&^RegisterCtrlFieldCrcenableMask)
	}
}

const (
	RegisterCtrlFieldLvlen0Shift = 8
	RegisterCtrlFieldLvlen0Mask  = 0x100
)

// GetLvlen0 Priority Level 0 Enable
func (r *RegisterCtrlType) GetLvlen0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldLvlen0Mask) != 0
}

// SetLvlen0 Priority Level 0 Enable
func (r *RegisterCtrlType) SetLvlen0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe06)|RegisterCtrlFieldLvlen0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xe06)&^RegisterCtrlFieldLvlen0Mask)
	}
}

const (
	RegisterCtrlFieldLvlen1Shift = 9
	RegisterCtrlFieldLvlen1Mask  = 0x200
)

// GetLvlen1 Priority Level 1 Enable
func (r *RegisterCtrlType) GetLvlen1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldLvlen1Mask) != 0
}

// SetLvlen1 Priority Level 1 Enable
func (r *RegisterCtrlType) SetLvlen1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd06)|RegisterCtrlFieldLvlen1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xd06)&^RegisterCtrlFieldLvlen1Mask)
	}
}

const (
	RegisterCtrlFieldLvlen2Shift = 10
	RegisterCtrlFieldLvlen2Mask  = 0x400
)

// GetLvlen2 Priority Level 2 Enable
func (r *RegisterCtrlType) GetLvlen2() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldLvlen2Mask) != 0
}

// SetLvlen2 Priority Level 2 Enable
func (r *RegisterCtrlType) SetLvlen2(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xb06)|RegisterCtrlFieldLvlen2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xb06)&^RegisterCtrlFieldLvlen2Mask)
	}
}

const (
	RegisterCtrlFieldLvlen3Shift = 11
	RegisterCtrlFieldLvlen3Mask  = 0x800
)

// GetLvlen3 Priority Level 3 Enable
func (r *RegisterCtrlType) GetLvlen3() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldLvlen3Mask) != 0
}

// SetLvlen3 Priority Level 3 Enable
func (r *RegisterCtrlType) SetLvlen3(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x706)|RegisterCtrlFieldLvlen3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x706)&^RegisterCtrlFieldLvlen3Mask)
	}
}

// RegisterCrcctrlType CRC Control
type RegisterCrcctrlType uint16

func (r *RegisterCrcctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCrcctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCrcctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCrcctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCrcctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCrcctrlFieldCrcbeatsizeEnumType uint8

const (
	// RegisterCrcctrlFieldCrcbeatsizeEnumByte 8-bit bus transfer
	RegisterCrcctrlFieldCrcbeatsizeEnumByte RegisterCrcctrlFieldCrcbeatsizeEnumType = 0x0

	// RegisterCrcctrlFieldCrcbeatsizeEnumHword 16-bit bus transfer
	RegisterCrcctrlFieldCrcbeatsizeEnumHword RegisterCrcctrlFieldCrcbeatsizeEnumType = 0x1

	// RegisterCrcctrlFieldCrcbeatsizeEnumWord 32-bit bus transfer
	RegisterCrcctrlFieldCrcbeatsizeEnumWord RegisterCrcctrlFieldCrcbeatsizeEnumType = 0x2

	RegisterCrcctrlFieldCrcbeatsizeShift = 0
	RegisterCrcctrlFieldCrcbeatsizeMask  = 0x3
)

// GetCrcbeatsize CRC Beat Size
func (r *RegisterCrcctrlType) GetCrcbeatsize() RegisterCrcctrlFieldCrcbeatsizeEnumType {
	return RegisterCrcctrlFieldCrcbeatsizeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrcctrlFieldCrcbeatsizeMask) >> RegisterCrcctrlFieldCrcbeatsizeShift)
}

// SetCrcbeatsize CRC Beat Size
func (r *RegisterCrcctrlType) SetCrcbeatsize(value RegisterCrcctrlFieldCrcbeatsizeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrcctrlFieldCrcbeatsizeMask)|(uint16(value)<<RegisterCrcctrlFieldCrcbeatsizeShift))
}

type RegisterCrcctrlFieldCrcpolyEnumType uint8

const (
	// RegisterCrcctrlFieldCrcpolyEnumCrc16 CRC-16 (CRC-CCITT)
	RegisterCrcctrlFieldCrcpolyEnumCrc16 RegisterCrcctrlFieldCrcpolyEnumType = 0x0

	// RegisterCrcctrlFieldCrcpolyEnumCrc32 CRC32 (IEEE 802.3)
	RegisterCrcctrlFieldCrcpolyEnumCrc32 RegisterCrcctrlFieldCrcpolyEnumType = 0x1

	RegisterCrcctrlFieldCrcpolyShift = 2
	RegisterCrcctrlFieldCrcpolyMask  = 0xc
)

// GetCrcpoly CRC Polynomial Type
func (r *RegisterCrcctrlType) GetCrcpoly() RegisterCrcctrlFieldCrcpolyEnumType {
	return RegisterCrcctrlFieldCrcpolyEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrcctrlFieldCrcpolyMask) >> RegisterCrcctrlFieldCrcpolyShift)
}

// SetCrcpoly CRC Polynomial Type
func (r *RegisterCrcctrlType) SetCrcpoly(value RegisterCrcctrlFieldCrcpolyEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrcctrlFieldCrcpolyMask)|(uint16(value)<<RegisterCrcctrlFieldCrcpolyShift))
}

type RegisterCrcctrlFieldCrcsrcEnumType uint8

const (
	// RegisterCrcctrlFieldCrcsrcEnumNoact No action
	RegisterCrcctrlFieldCrcsrcEnumNoact RegisterCrcctrlFieldCrcsrcEnumType = 0x0

	// RegisterCrcctrlFieldCrcsrcEnumIo I/O interface
	RegisterCrcctrlFieldCrcsrcEnumIo RegisterCrcctrlFieldCrcsrcEnumType = 0x1

	RegisterCrcctrlFieldCrcsrcShift = 8
	RegisterCrcctrlFieldCrcsrcMask  = 0x3f00
)

// GetCrcsrc CRC Input Source
func (r *RegisterCrcctrlType) GetCrcsrc() RegisterCrcctrlFieldCrcsrcEnumType {
	return RegisterCrcctrlFieldCrcsrcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrcctrlFieldCrcsrcMask) >> RegisterCrcctrlFieldCrcsrcShift)
}

// SetCrcsrc CRC Input Source
func (r *RegisterCrcctrlType) SetCrcsrc(value RegisterCrcctrlFieldCrcsrcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrcctrlFieldCrcsrcMask)|(uint16(value)<<RegisterCrcctrlFieldCrcsrcShift))
}

// RegisterCrcdatainType CRC Data Input
type RegisterCrcdatainType uint32

func (r *RegisterCrcdatainType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcdatainType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcdatainType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcdatainType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcdatainType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcdatainFieldCrcdatainShift = 0
	RegisterCrcdatainFieldCrcdatainMask  = 0xffffffff
)

// GetCrcdatain CRC Data Input
func (r *RegisterCrcdatainType) GetCrcdatain() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcdatainFieldCrcdatainMask) >> RegisterCrcdatainFieldCrcdatainShift)
}

// SetCrcdatain CRC Data Input
func (r *RegisterCrcdatainType) SetCrcdatain(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcdatainFieldCrcdatainMask)|(uint32(value)<<RegisterCrcdatainFieldCrcdatainShift))
}

// RegisterCrcchksumType CRC Checksum
type RegisterCrcchksumType uint32

func (r *RegisterCrcchksumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcchksumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcchksumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcchksumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcchksumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcchksumFieldCrcchksumShift = 0
	RegisterCrcchksumFieldCrcchksumMask  = 0xffffffff
)

// GetCrcchksum CRC Checksum
func (r *RegisterCrcchksumType) GetCrcchksum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcchksumFieldCrcchksumMask) >> RegisterCrcchksumFieldCrcchksumShift)
}

// SetCrcchksum CRC Checksum
func (r *RegisterCrcchksumType) SetCrcchksum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcchksumFieldCrcchksumMask)|(uint32(value)<<RegisterCrcchksumFieldCrcchksumShift))
}

// RegisterCrcstatusType CRC Status
type RegisterCrcstatusType uint8

func (r *RegisterCrcstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCrcstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCrcstatusType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCrcstatusType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterCrcstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCrcstatusFieldCrcbusyShift = 0
	RegisterCrcstatusFieldCrcbusyMask  = 0x1
)

// GetCrcbusy CRC Module Busy
func (r *RegisterCrcstatusType) GetCrcbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCrcstatusFieldCrcbusyMask) != 0
}

// ClearCrcbusy CRC Module Busy
//
// ClearCrcbusy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCrcstatusType) ClearCrcbusy() {
	volatile.StoreUint8((*uint8)(r), RegisterCrcstatusFieldCrcbusyMask)
}

const (
	RegisterCrcstatusFieldCrczeroShift = 1
	RegisterCrcstatusFieldCrczeroMask  = 0x2
)

// GetCrczero CRC Zero
func (r *RegisterCrcstatusType) GetCrczero() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCrcstatusFieldCrczeroMask) != 0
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

// RegisterQosctrlType QOS Control
type RegisterQosctrlType uint8

func (r *RegisterQosctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterQosctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterQosctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterQosctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterQosctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterQosctrlFieldWrbqosEnumType uint8

const (
	// RegisterQosctrlFieldWrbqosEnumDisable Background (no sensitive operation)
	RegisterQosctrlFieldWrbqosEnumDisable RegisterQosctrlFieldWrbqosEnumType = 0x0

	// RegisterQosctrlFieldWrbqosEnumLow Sensitive Bandwidth
	RegisterQosctrlFieldWrbqosEnumLow RegisterQosctrlFieldWrbqosEnumType = 0x1

	// RegisterQosctrlFieldWrbqosEnumMedium Sensitive Latency
	RegisterQosctrlFieldWrbqosEnumMedium RegisterQosctrlFieldWrbqosEnumType = 0x2

	// RegisterQosctrlFieldWrbqosEnumHigh Critical Latency
	RegisterQosctrlFieldWrbqosEnumHigh RegisterQosctrlFieldWrbqosEnumType = 0x3

	RegisterQosctrlFieldWrbqosShift = 0
	RegisterQosctrlFieldWrbqosMask  = 0x3
)

// GetWrbqos Write-Back Quality of Service
func (r *RegisterQosctrlType) GetWrbqos() RegisterQosctrlFieldWrbqosEnumType {
	return RegisterQosctrlFieldWrbqosEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterQosctrlFieldWrbqosMask) >> RegisterQosctrlFieldWrbqosShift)
}

// SetWrbqos Write-Back Quality of Service
func (r *RegisterQosctrlType) SetWrbqos(value RegisterQosctrlFieldWrbqosEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterQosctrlFieldWrbqosMask)|(uint8(value)<<RegisterQosctrlFieldWrbqosShift))
}

type RegisterQosctrlFieldFqosEnumType uint8

const (
	// RegisterQosctrlFieldFqosEnumDisable Background (no sensitive operation)
	RegisterQosctrlFieldFqosEnumDisable RegisterQosctrlFieldFqosEnumType = 0x0

	// RegisterQosctrlFieldFqosEnumLow Sensitive Bandwidth
	RegisterQosctrlFieldFqosEnumLow RegisterQosctrlFieldFqosEnumType = 0x1

	// RegisterQosctrlFieldFqosEnumMedium Sensitive Latency
	RegisterQosctrlFieldFqosEnumMedium RegisterQosctrlFieldFqosEnumType = 0x2

	// RegisterQosctrlFieldFqosEnumHigh Critical Latency
	RegisterQosctrlFieldFqosEnumHigh RegisterQosctrlFieldFqosEnumType = 0x3

	RegisterQosctrlFieldFqosShift = 2
	RegisterQosctrlFieldFqosMask  = 0xc
)

// GetFqos Fetch Quality of Service
func (r *RegisterQosctrlType) GetFqos() RegisterQosctrlFieldFqosEnumType {
	return RegisterQosctrlFieldFqosEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterQosctrlFieldFqosMask) >> RegisterQosctrlFieldFqosShift)
}

// SetFqos Fetch Quality of Service
func (r *RegisterQosctrlType) SetFqos(value RegisterQosctrlFieldFqosEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterQosctrlFieldFqosMask)|(uint8(value)<<RegisterQosctrlFieldFqosShift))
}

type RegisterQosctrlFieldDqosEnumType uint8

const (
	// RegisterQosctrlFieldDqosEnumDisable Background (no sensitive operation)
	RegisterQosctrlFieldDqosEnumDisable RegisterQosctrlFieldDqosEnumType = 0x0

	// RegisterQosctrlFieldDqosEnumLow Sensitive Bandwidth
	RegisterQosctrlFieldDqosEnumLow RegisterQosctrlFieldDqosEnumType = 0x1

	// RegisterQosctrlFieldDqosEnumMedium Sensitive Latency
	RegisterQosctrlFieldDqosEnumMedium RegisterQosctrlFieldDqosEnumType = 0x2

	// RegisterQosctrlFieldDqosEnumHigh Critical Latency
	RegisterQosctrlFieldDqosEnumHigh RegisterQosctrlFieldDqosEnumType = 0x3

	RegisterQosctrlFieldDqosShift = 4
	RegisterQosctrlFieldDqosMask  = 0x30
)

// GetDqos Data Transfer Quality of Service
func (r *RegisterQosctrlType) GetDqos() RegisterQosctrlFieldDqosEnumType {
	return RegisterQosctrlFieldDqosEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterQosctrlFieldDqosMask) >> RegisterQosctrlFieldDqosShift)
}

// SetDqos Data Transfer Quality of Service
func (r *RegisterQosctrlType) SetDqos(value RegisterQosctrlFieldDqosEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterQosctrlFieldDqosMask)|(uint8(value)<<RegisterQosctrlFieldDqosShift))
}

// RegisterSwtrigctrlType Software Trigger Control
type RegisterSwtrigctrlType uint32

func (r *RegisterSwtrigctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwtrigctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwtrigctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwtrigctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwtrigctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwtrigctrlFieldSwtrig0Shift = 0
	RegisterSwtrigctrlFieldSwtrig0Mask  = 0x1
)

// GetSwtrig0 Channel 0 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig0Mask) != 0
}

// SetSwtrig0 Channel 0 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig0Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig1Shift = 1
	RegisterSwtrigctrlFieldSwtrig1Mask  = 0x2
)

// GetSwtrig1 Channel 1 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig1Mask) != 0
}

// SetSwtrig1 Channel 1 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig1Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig2Shift = 2
	RegisterSwtrigctrlFieldSwtrig2Mask  = 0x4
)

// GetSwtrig2 Channel 2 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig2Mask) != 0
}

// SetSwtrig2 Channel 2 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig2Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig3Shift = 3
	RegisterSwtrigctrlFieldSwtrig3Mask  = 0x8
)

// GetSwtrig3 Channel 3 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig3Mask) != 0
}

// SetSwtrig3 Channel 3 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig3Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig4Shift = 4
	RegisterSwtrigctrlFieldSwtrig4Mask  = 0x10
)

// GetSwtrig4 Channel 4 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig4Mask) != 0
}

// SetSwtrig4 Channel 4 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig4Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig5Shift = 5
	RegisterSwtrigctrlFieldSwtrig5Mask  = 0x20
)

// GetSwtrig5 Channel 5 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig5Mask) != 0
}

// SetSwtrig5 Channel 5 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig5Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig6Shift = 6
	RegisterSwtrigctrlFieldSwtrig6Mask  = 0x40
)

// GetSwtrig6 Channel 6 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig6Mask) != 0
}

// SetSwtrig6 Channel 6 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig6Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig7Shift = 7
	RegisterSwtrigctrlFieldSwtrig7Mask  = 0x80
)

// GetSwtrig7 Channel 7 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig7Mask) != 0
}

// SetSwtrig7 Channel 7 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig7Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig8Shift = 8
	RegisterSwtrigctrlFieldSwtrig8Mask  = 0x100
)

// GetSwtrig8 Channel 8 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig8Mask) != 0
}

// SetSwtrig8 Channel 8 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig8Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig9Shift = 9
	RegisterSwtrigctrlFieldSwtrig9Mask  = 0x200
)

// GetSwtrig9 Channel 9 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig9Mask) != 0
}

// SetSwtrig9 Channel 9 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig9Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig10Shift = 10
	RegisterSwtrigctrlFieldSwtrig10Mask  = 0x400
)

// GetSwtrig10 Channel 10 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig10Mask) != 0
}

// SetSwtrig10 Channel 10 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig10Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig11Shift = 11
	RegisterSwtrigctrlFieldSwtrig11Mask  = 0x800
)

// GetSwtrig11 Channel 11 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig11Mask) != 0
}

// SetSwtrig11 Channel 11 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig11Mask)
	}
}

// RegisterPrictrl0Type Priority Control 0
type RegisterPrictrl0Type uint32

func (r *RegisterPrictrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrictrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrictrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrictrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrictrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrictrl0FieldLvlpri0Shift = 0
	RegisterPrictrl0FieldLvlpri0Mask  = 0xf
)

// GetLvlpri0 Level 0 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri0Mask) >> RegisterPrictrl0FieldLvlpri0Shift)
}

// SetLvlpri0 Level 0 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri0Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri0Shift))
}

const (
	RegisterPrictrl0FieldRrlvlen0Shift = 7
	RegisterPrictrl0FieldRrlvlen0Mask  = 0x80
)

// GetRrlvlen0 Level 0 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) GetRrlvlen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldRrlvlen0Mask) != 0
}

// SetRrlvlen0 Level 0 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) SetRrlvlen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrictrl0FieldRrlvlen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldRrlvlen0Mask)
	}
}

const (
	RegisterPrictrl0FieldLvlpri1Shift = 8
	RegisterPrictrl0FieldLvlpri1Mask  = 0xf00
)

// GetLvlpri1 Level 1 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri1Mask) >> RegisterPrictrl0FieldLvlpri1Shift)
}

// SetLvlpri1 Level 1 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri1Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri1Shift))
}

const (
	RegisterPrictrl0FieldRrlvlen1Shift = 15
	RegisterPrictrl0FieldRrlvlen1Mask  = 0x8000
)

// GetRrlvlen1 Level 1 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) GetRrlvlen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldRrlvlen1Mask) != 0
}

// SetRrlvlen1 Level 1 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) SetRrlvlen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrictrl0FieldRrlvlen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldRrlvlen1Mask)
	}
}

const (
	RegisterPrictrl0FieldLvlpri2Shift = 16
	RegisterPrictrl0FieldLvlpri2Mask  = 0xf0000
)

// GetLvlpri2 Level 2 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri2Mask) >> RegisterPrictrl0FieldLvlpri2Shift)
}

// SetLvlpri2 Level 2 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri2Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri2Shift))
}

const (
	RegisterPrictrl0FieldRrlvlen2Shift = 23
	RegisterPrictrl0FieldRrlvlen2Mask  = 0x800000
)

// GetRrlvlen2 Level 2 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) GetRrlvlen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldRrlvlen2Mask) != 0
}

// SetRrlvlen2 Level 2 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) SetRrlvlen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrictrl0FieldRrlvlen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldRrlvlen2Mask)
	}
}

const (
	RegisterPrictrl0FieldLvlpri3Shift = 24
	RegisterPrictrl0FieldLvlpri3Mask  = 0xf000000
)

// GetLvlpri3 Level 3 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri3Mask) >> RegisterPrictrl0FieldLvlpri3Shift)
}

// SetLvlpri3 Level 3 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri3Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri3Shift))
}

const (
	RegisterPrictrl0FieldRrlvlen3Shift = 31
	RegisterPrictrl0FieldRrlvlen3Mask  = 0x80000000
)

// GetRrlvlen3 Level 3 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) GetRrlvlen3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldRrlvlen3Mask) != 0
}

// SetRrlvlen3 Level 3 Round-Robin Scheduling Enable
func (r *RegisterPrictrl0Type) SetRrlvlen3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrictrl0FieldRrlvlen3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldRrlvlen3Mask)
	}
}

// RegisterIntpendType Interrupt Pending
type RegisterIntpendType uint16

func (r *RegisterIntpendType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterIntpendType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntpendType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntpendType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)&^mask)
}

func (r *RegisterIntpendType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntpendFieldIdShift = 0
	RegisterIntpendFieldIdMask  = 0xf
)

// GetId Channel ID
func (r *RegisterIntpendType) GetId() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldIdMask) >> RegisterIntpendFieldIdShift)
}

// SetId Channel ID
func (r *RegisterIntpendType) SetId(value uint8) {
	volatile.StoreUint16((*uint16)(r), (uint16(value) << RegisterIntpendFieldIdShift))
}

const (
	RegisterIntpendFieldTerrShift = 8
	RegisterIntpendFieldTerrMask  = 0x100
)

// GetTerr Transfer Error
func (r *RegisterIntpendType) GetTerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldTerrMask) != 0
}

// ClearTerr Transfer Error
//
// ClearTerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntpendType) ClearTerr() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|RegisterIntpendFieldTerrMask)
}

const (
	RegisterIntpendFieldTcmplShift = 9
	RegisterIntpendFieldTcmplMask  = 0x200
)

// GetTcmpl Transfer Complete
func (r *RegisterIntpendType) GetTcmpl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldTcmplMask) != 0
}

// ClearTcmpl Transfer Complete
//
// ClearTcmpl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntpendType) ClearTcmpl() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|RegisterIntpendFieldTcmplMask)
}

const (
	RegisterIntpendFieldSuspShift = 10
	RegisterIntpendFieldSuspMask  = 0x400
)

// GetSusp Channel Suspend
func (r *RegisterIntpendType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldSuspMask) != 0
}

// ClearSusp Channel Suspend
//
// ClearSusp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntpendType) ClearSusp() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf)|RegisterIntpendFieldSuspMask)
}

const (
	RegisterIntpendFieldFerrShift = 13
	RegisterIntpendFieldFerrMask  = 0x2000
)

// GetFerr Fetch Error
func (r *RegisterIntpendType) GetFerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldFerrMask) != 0
}

const (
	RegisterIntpendFieldBusyShift = 14
	RegisterIntpendFieldBusyMask  = 0x4000
)

// GetBusy Busy
func (r *RegisterIntpendType) GetBusy() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldBusyMask) != 0
}

const (
	RegisterIntpendFieldPendShift = 15
	RegisterIntpendFieldPendMask  = 0x8000
)

// GetPend Pending
func (r *RegisterIntpendType) GetPend() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldPendMask) != 0
}

// RegisterIntstatusType Interrupt Status
type RegisterIntstatusType uint32

func (r *RegisterIntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstatusFieldChint0Shift = 0
	RegisterIntstatusFieldChint0Mask  = 0x1
)

// GetChint0 Channel 0 Pending Interrupt
func (r *RegisterIntstatusType) GetChint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint0Mask) != 0
}

const (
	RegisterIntstatusFieldChint1Shift = 1
	RegisterIntstatusFieldChint1Mask  = 0x2
)

// GetChint1 Channel 1 Pending Interrupt
func (r *RegisterIntstatusType) GetChint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint1Mask) != 0
}

const (
	RegisterIntstatusFieldChint2Shift = 2
	RegisterIntstatusFieldChint2Mask  = 0x4
)

// GetChint2 Channel 2 Pending Interrupt
func (r *RegisterIntstatusType) GetChint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint2Mask) != 0
}

const (
	RegisterIntstatusFieldChint3Shift = 3
	RegisterIntstatusFieldChint3Mask  = 0x8
)

// GetChint3 Channel 3 Pending Interrupt
func (r *RegisterIntstatusType) GetChint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint3Mask) != 0
}

const (
	RegisterIntstatusFieldChint4Shift = 4
	RegisterIntstatusFieldChint4Mask  = 0x10
)

// GetChint4 Channel 4 Pending Interrupt
func (r *RegisterIntstatusType) GetChint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint4Mask) != 0
}

const (
	RegisterIntstatusFieldChint5Shift = 5
	RegisterIntstatusFieldChint5Mask  = 0x20
)

// GetChint5 Channel 5 Pending Interrupt
func (r *RegisterIntstatusType) GetChint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint5Mask) != 0
}

const (
	RegisterIntstatusFieldChint6Shift = 6
	RegisterIntstatusFieldChint6Mask  = 0x40
)

// GetChint6 Channel 6 Pending Interrupt
func (r *RegisterIntstatusType) GetChint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint6Mask) != 0
}

const (
	RegisterIntstatusFieldChint7Shift = 7
	RegisterIntstatusFieldChint7Mask  = 0x80
)

// GetChint7 Channel 7 Pending Interrupt
func (r *RegisterIntstatusType) GetChint7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint7Mask) != 0
}

const (
	RegisterIntstatusFieldChint8Shift = 8
	RegisterIntstatusFieldChint8Mask  = 0x100
)

// GetChint8 Channel 8 Pending Interrupt
func (r *RegisterIntstatusType) GetChint8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint8Mask) != 0
}

const (
	RegisterIntstatusFieldChint9Shift = 9
	RegisterIntstatusFieldChint9Mask  = 0x200
)

// GetChint9 Channel 9 Pending Interrupt
func (r *RegisterIntstatusType) GetChint9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint9Mask) != 0
}

const (
	RegisterIntstatusFieldChint10Shift = 10
	RegisterIntstatusFieldChint10Mask  = 0x400
)

// GetChint10 Channel 10 Pending Interrupt
func (r *RegisterIntstatusType) GetChint10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint10Mask) != 0
}

const (
	RegisterIntstatusFieldChint11Shift = 11
	RegisterIntstatusFieldChint11Mask  = 0x800
)

// GetChint11 Channel 11 Pending Interrupt
func (r *RegisterIntstatusType) GetChint11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint11Mask) != 0
}

// RegisterBusychType Busy Channels
type RegisterBusychType uint32

func (r *RegisterBusychType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBusychType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBusychType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBusychType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBusychType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBusychFieldBusych0Shift = 0
	RegisterBusychFieldBusych0Mask  = 0x1
)

// GetBusych0 Busy Channel 0
func (r *RegisterBusychType) GetBusych0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych0Mask) != 0
}

const (
	RegisterBusychFieldBusych1Shift = 1
	RegisterBusychFieldBusych1Mask  = 0x2
)

// GetBusych1 Busy Channel 1
func (r *RegisterBusychType) GetBusych1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych1Mask) != 0
}

const (
	RegisterBusychFieldBusych2Shift = 2
	RegisterBusychFieldBusych2Mask  = 0x4
)

// GetBusych2 Busy Channel 2
func (r *RegisterBusychType) GetBusych2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych2Mask) != 0
}

const (
	RegisterBusychFieldBusych3Shift = 3
	RegisterBusychFieldBusych3Mask  = 0x8
)

// GetBusych3 Busy Channel 3
func (r *RegisterBusychType) GetBusych3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych3Mask) != 0
}

const (
	RegisterBusychFieldBusych4Shift = 4
	RegisterBusychFieldBusych4Mask  = 0x10
)

// GetBusych4 Busy Channel 4
func (r *RegisterBusychType) GetBusych4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych4Mask) != 0
}

const (
	RegisterBusychFieldBusych5Shift = 5
	RegisterBusychFieldBusych5Mask  = 0x20
)

// GetBusych5 Busy Channel 5
func (r *RegisterBusychType) GetBusych5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych5Mask) != 0
}

const (
	RegisterBusychFieldBusych6Shift = 6
	RegisterBusychFieldBusych6Mask  = 0x40
)

// GetBusych6 Busy Channel 6
func (r *RegisterBusychType) GetBusych6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych6Mask) != 0
}

const (
	RegisterBusychFieldBusych7Shift = 7
	RegisterBusychFieldBusych7Mask  = 0x80
)

// GetBusych7 Busy Channel 7
func (r *RegisterBusychType) GetBusych7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych7Mask) != 0
}

const (
	RegisterBusychFieldBusych8Shift = 8
	RegisterBusychFieldBusych8Mask  = 0x100
)

// GetBusych8 Busy Channel 8
func (r *RegisterBusychType) GetBusych8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych8Mask) != 0
}

const (
	RegisterBusychFieldBusych9Shift = 9
	RegisterBusychFieldBusych9Mask  = 0x200
)

// GetBusych9 Busy Channel 9
func (r *RegisterBusychType) GetBusych9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych9Mask) != 0
}

const (
	RegisterBusychFieldBusych10Shift = 10
	RegisterBusychFieldBusych10Mask  = 0x400
)

// GetBusych10 Busy Channel 10
func (r *RegisterBusychType) GetBusych10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych10Mask) != 0
}

const (
	RegisterBusychFieldBusych11Shift = 11
	RegisterBusychFieldBusych11Mask  = 0x800
)

// GetBusych11 Busy Channel 11
func (r *RegisterBusychType) GetBusych11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych11Mask) != 0
}

// RegisterPendchType Pending Channels
type RegisterPendchType uint32

func (r *RegisterPendchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPendchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPendchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPendchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPendchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPendchFieldPendch0Shift = 0
	RegisterPendchFieldPendch0Mask  = 0x1
)

// GetPendch0 Pending Channel 0
func (r *RegisterPendchType) GetPendch0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch0Mask) != 0
}

const (
	RegisterPendchFieldPendch1Shift = 1
	RegisterPendchFieldPendch1Mask  = 0x2
)

// GetPendch1 Pending Channel 1
func (r *RegisterPendchType) GetPendch1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch1Mask) != 0
}

const (
	RegisterPendchFieldPendch2Shift = 2
	RegisterPendchFieldPendch2Mask  = 0x4
)

// GetPendch2 Pending Channel 2
func (r *RegisterPendchType) GetPendch2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch2Mask) != 0
}

const (
	RegisterPendchFieldPendch3Shift = 3
	RegisterPendchFieldPendch3Mask  = 0x8
)

// GetPendch3 Pending Channel 3
func (r *RegisterPendchType) GetPendch3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch3Mask) != 0
}

const (
	RegisterPendchFieldPendch4Shift = 4
	RegisterPendchFieldPendch4Mask  = 0x10
)

// GetPendch4 Pending Channel 4
func (r *RegisterPendchType) GetPendch4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch4Mask) != 0
}

const (
	RegisterPendchFieldPendch5Shift = 5
	RegisterPendchFieldPendch5Mask  = 0x20
)

// GetPendch5 Pending Channel 5
func (r *RegisterPendchType) GetPendch5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch5Mask) != 0
}

const (
	RegisterPendchFieldPendch6Shift = 6
	RegisterPendchFieldPendch6Mask  = 0x40
)

// GetPendch6 Pending Channel 6
func (r *RegisterPendchType) GetPendch6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch6Mask) != 0
}

const (
	RegisterPendchFieldPendch7Shift = 7
	RegisterPendchFieldPendch7Mask  = 0x80
)

// GetPendch7 Pending Channel 7
func (r *RegisterPendchType) GetPendch7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch7Mask) != 0
}

const (
	RegisterPendchFieldPendch8Shift = 8
	RegisterPendchFieldPendch8Mask  = 0x100
)

// GetPendch8 Pending Channel 8
func (r *RegisterPendchType) GetPendch8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch8Mask) != 0
}

const (
	RegisterPendchFieldPendch9Shift = 9
	RegisterPendchFieldPendch9Mask  = 0x200
)

// GetPendch9 Pending Channel 9
func (r *RegisterPendchType) GetPendch9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch9Mask) != 0
}

const (
	RegisterPendchFieldPendch10Shift = 10
	RegisterPendchFieldPendch10Mask  = 0x400
)

// GetPendch10 Pending Channel 10
func (r *RegisterPendchType) GetPendch10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch10Mask) != 0
}

const (
	RegisterPendchFieldPendch11Shift = 11
	RegisterPendchFieldPendch11Mask  = 0x800
)

// GetPendch11 Pending Channel 11
func (r *RegisterPendchType) GetPendch11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch11Mask) != 0
}

// RegisterActiveType Active Channel and Levels
type RegisterActiveType uint32

func (r *RegisterActiveType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterActiveType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterActiveType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterActiveType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterActiveType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterActiveFieldLvlex0Shift = 0
	RegisterActiveFieldLvlex0Mask  = 0x1
)

// GetLvlex0 Level 0 Channel Trigger Request Executing
func (r *RegisterActiveType) GetLvlex0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldLvlex0Mask) != 0
}

const (
	RegisterActiveFieldLvlex1Shift = 1
	RegisterActiveFieldLvlex1Mask  = 0x2
)

// GetLvlex1 Level 1 Channel Trigger Request Executing
func (r *RegisterActiveType) GetLvlex1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldLvlex1Mask) != 0
}

const (
	RegisterActiveFieldLvlex2Shift = 2
	RegisterActiveFieldLvlex2Mask  = 0x4
)

// GetLvlex2 Level 2 Channel Trigger Request Executing
func (r *RegisterActiveType) GetLvlex2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldLvlex2Mask) != 0
}

const (
	RegisterActiveFieldLvlex3Shift = 3
	RegisterActiveFieldLvlex3Mask  = 0x8
)

// GetLvlex3 Level 3 Channel Trigger Request Executing
func (r *RegisterActiveType) GetLvlex3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldLvlex3Mask) != 0
}

const (
	RegisterActiveFieldIdShift = 8
	RegisterActiveFieldIdMask  = 0x1f00
)

// GetId Active Channel ID
func (r *RegisterActiveType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldIdMask) >> RegisterActiveFieldIdShift)
}

const (
	RegisterActiveFieldAbusyShift = 15
	RegisterActiveFieldAbusyMask  = 0x8000
)

// GetAbusy Active Channel Busy
func (r *RegisterActiveType) GetAbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldAbusyMask) != 0
}

const (
	RegisterActiveFieldBtcntShift = 16
	RegisterActiveFieldBtcntMask  = 0xffff0000
)

// GetBtcnt Active Channel Block Transfer Count
func (r *RegisterActiveType) GetBtcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterActiveFieldBtcntMask) >> RegisterActiveFieldBtcntShift)
}

// RegisterBaseaddrType Descriptor Memory Section Base Address
type RegisterBaseaddrType uint32

func (r *RegisterBaseaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaseaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaseaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaseaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaseaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBaseaddrFieldBaseaddrShift = 0
	RegisterBaseaddrFieldBaseaddrMask  = 0xffffffff
)

// GetBaseaddr Descriptor Memory Base Address
func (r *RegisterBaseaddrType) GetBaseaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBaseaddrFieldBaseaddrMask) >> RegisterBaseaddrFieldBaseaddrShift)
}

// SetBaseaddr Descriptor Memory Base Address
func (r *RegisterBaseaddrType) SetBaseaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaseaddrFieldBaseaddrMask)|(uint32(value)<<RegisterBaseaddrFieldBaseaddrShift))
}

// RegisterWrbaddrType Write-Back Memory Section Base Address
type RegisterWrbaddrType uint32

func (r *RegisterWrbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrbaddrFieldWrbaddrShift = 0
	RegisterWrbaddrFieldWrbaddrMask  = 0xffffffff
)

// GetWrbaddr Write-Back Memory Base Address
func (r *RegisterWrbaddrType) GetWrbaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWrbaddrFieldWrbaddrMask) >> RegisterWrbaddrFieldWrbaddrShift)
}

// SetWrbaddr Write-Back Memory Base Address
func (r *RegisterWrbaddrType) SetWrbaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrbaddrFieldWrbaddrMask)|(uint32(value)<<RegisterWrbaddrFieldWrbaddrShift))
}

// RegisterChidType Channel ID
type RegisterChidType uint8

func (r *RegisterChidType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChidType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChidType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChidType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChidType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChidFieldIdShift = 0
	RegisterChidFieldIdMask  = 0xf
)

// GetId Channel ID
func (r *RegisterChidType) GetId() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterChidFieldIdMask) >> RegisterChidFieldIdShift)
}

// SetId Channel ID
func (r *RegisterChidType) SetId(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterChidFieldIdMask)|(uint8(value)<<RegisterChidFieldIdShift))
}

// RegisterChctrlaType Channel Control A
type RegisterChctrlaType uint8

func (r *RegisterChctrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChctrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChctrlaType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChctrlaType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)&^mask)
}

func (r *RegisterChctrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChctrlaFieldSwrstShift = 0
	RegisterChctrlaFieldSwrstMask  = 0x1
)

// GetSwrst Channel Software Reset
func (r *RegisterChctrlaType) GetSwrst() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChctrlaFieldSwrstMask) != 0
}

// SetSwrst Channel Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChctrlaType) SetSwrst() {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&0x2)|RegisterChctrlaFieldSwrstMask)
}

const (
	RegisterChctrlaFieldEnableShift = 1
	RegisterChctrlaFieldEnableMask  = 0x2
)

// GetEnable Channel Enable
func (r *RegisterChctrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChctrlaFieldEnableMask) != 0
}

// SetEnable Channel Enable
func (r *RegisterChctrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), RegisterChctrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), 0)
	}
}

// RegisterChctrlbType Channel Control B
type RegisterChctrlbType uint32

func (r *RegisterChctrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChctrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChctrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChctrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChctrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChctrlbFieldEvactEnumType uint8

const (
	// RegisterChctrlbFieldEvactEnumNoact No action
	RegisterChctrlbFieldEvactEnumNoact RegisterChctrlbFieldEvactEnumType = 0x0

	// RegisterChctrlbFieldEvactEnumTrig Transfer and periodic transfer trigger
	RegisterChctrlbFieldEvactEnumTrig RegisterChctrlbFieldEvactEnumType = 0x1

	// RegisterChctrlbFieldEvactEnumCtrig Conditional transfer trigger
	RegisterChctrlbFieldEvactEnumCtrig RegisterChctrlbFieldEvactEnumType = 0x2

	// RegisterChctrlbFieldEvactEnumCblock Conditional block transfer
	RegisterChctrlbFieldEvactEnumCblock RegisterChctrlbFieldEvactEnumType = 0x3

	// RegisterChctrlbFieldEvactEnumSuspend Channel suspend operation
	RegisterChctrlbFieldEvactEnumSuspend RegisterChctrlbFieldEvactEnumType = 0x4

	// RegisterChctrlbFieldEvactEnumResume Channel resume operation
	RegisterChctrlbFieldEvactEnumResume RegisterChctrlbFieldEvactEnumType = 0x5

	// RegisterChctrlbFieldEvactEnumSskip Skip next block suspend action
	RegisterChctrlbFieldEvactEnumSskip RegisterChctrlbFieldEvactEnumType = 0x6

	RegisterChctrlbFieldEvactShift = 0
	RegisterChctrlbFieldEvactMask  = 0x7
)

// GetEvact Event Input Action
func (r *RegisterChctrlbType) GetEvact() RegisterChctrlbFieldEvactEnumType {
	return RegisterChctrlbFieldEvactEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldEvactMask) >> RegisterChctrlbFieldEvactShift)
}

// SetEvact Event Input Action
func (r *RegisterChctrlbType) SetEvact(value RegisterChctrlbFieldEvactEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldEvactMask)|(uint32(value)<<RegisterChctrlbFieldEvactShift))
}

const (
	RegisterChctrlbFieldEvieShift = 3
	RegisterChctrlbFieldEvieMask  = 0x8
)

// GetEvie Channel Event Input Enable
func (r *RegisterChctrlbType) GetEvie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldEvieMask) != 0
}

// SetEvie Channel Event Input Enable
func (r *RegisterChctrlbType) SetEvie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChctrlbFieldEvieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldEvieMask)
	}
}

const (
	RegisterChctrlbFieldEvoeShift = 4
	RegisterChctrlbFieldEvoeMask  = 0x10
)

// GetEvoe Channel Event Output Enable
func (r *RegisterChctrlbType) GetEvoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldEvoeMask) != 0
}

// SetEvoe Channel Event Output Enable
func (r *RegisterChctrlbType) SetEvoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChctrlbFieldEvoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldEvoeMask)
	}
}

type RegisterChctrlbFieldLvlEnumType uint8

const (
	// RegisterChctrlbFieldLvlEnumLvl0 Channel Priority Level 0
	RegisterChctrlbFieldLvlEnumLvl0 RegisterChctrlbFieldLvlEnumType = 0x0

	// RegisterChctrlbFieldLvlEnumLvl1 Channel Priority Level 1
	RegisterChctrlbFieldLvlEnumLvl1 RegisterChctrlbFieldLvlEnumType = 0x1

	// RegisterChctrlbFieldLvlEnumLvl2 Channel Priority Level 2
	RegisterChctrlbFieldLvlEnumLvl2 RegisterChctrlbFieldLvlEnumType = 0x2

	// RegisterChctrlbFieldLvlEnumLvl3 Channel Priority Level 3
	RegisterChctrlbFieldLvlEnumLvl3 RegisterChctrlbFieldLvlEnumType = 0x3

	RegisterChctrlbFieldLvlShift = 5
	RegisterChctrlbFieldLvlMask  = 0x60
)

// GetLvl Channel Arbitration Level
func (r *RegisterChctrlbType) GetLvl() RegisterChctrlbFieldLvlEnumType {
	return RegisterChctrlbFieldLvlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldLvlMask) >> RegisterChctrlbFieldLvlShift)
}

// SetLvl Channel Arbitration Level
func (r *RegisterChctrlbType) SetLvl(value RegisterChctrlbFieldLvlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldLvlMask)|(uint32(value)<<RegisterChctrlbFieldLvlShift))
}

type RegisterChctrlbFieldTrigsrcEnumType uint8

const (
	// RegisterChctrlbFieldTrigsrcEnumDisable Only software/event triggers
	RegisterChctrlbFieldTrigsrcEnumDisable RegisterChctrlbFieldTrigsrcEnumType = 0x0

	RegisterChctrlbFieldTrigsrcShift = 8
	RegisterChctrlbFieldTrigsrcMask  = 0x3f00
)

// GetTrigsrc Trigger Source
func (r *RegisterChctrlbType) GetTrigsrc() RegisterChctrlbFieldTrigsrcEnumType {
	return RegisterChctrlbFieldTrigsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldTrigsrcMask) >> RegisterChctrlbFieldTrigsrcShift)
}

// SetTrigsrc Trigger Source
func (r *RegisterChctrlbType) SetTrigsrc(value RegisterChctrlbFieldTrigsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldTrigsrcMask)|(uint32(value)<<RegisterChctrlbFieldTrigsrcShift))
}

type RegisterChctrlbFieldTrigactEnumType uint8

const (
	// RegisterChctrlbFieldTrigactEnumBlock One trigger required for each block transfer
	RegisterChctrlbFieldTrigactEnumBlock RegisterChctrlbFieldTrigactEnumType = 0x0

	// RegisterChctrlbFieldTrigactEnumBeat One trigger required for each beat transfer
	RegisterChctrlbFieldTrigactEnumBeat RegisterChctrlbFieldTrigactEnumType = 0x2

	// RegisterChctrlbFieldTrigactEnumTransaction One trigger required for each transaction
	RegisterChctrlbFieldTrigactEnumTransaction RegisterChctrlbFieldTrigactEnumType = 0x3

	RegisterChctrlbFieldTrigactShift = 22
	RegisterChctrlbFieldTrigactMask  = 0xc00000
)

// GetTrigact Trigger Action
func (r *RegisterChctrlbType) GetTrigact() RegisterChctrlbFieldTrigactEnumType {
	return RegisterChctrlbFieldTrigactEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldTrigactMask) >> RegisterChctrlbFieldTrigactShift)
}

// SetTrigact Trigger Action
func (r *RegisterChctrlbType) SetTrigact(value RegisterChctrlbFieldTrigactEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldTrigactMask)|(uint32(value)<<RegisterChctrlbFieldTrigactShift))
}

type RegisterChctrlbFieldCmdEnumType uint8

const (
	// RegisterChctrlbFieldCmdEnumNoact No action
	RegisterChctrlbFieldCmdEnumNoact RegisterChctrlbFieldCmdEnumType = 0x0

	// RegisterChctrlbFieldCmdEnumSuspend Channel suspend operation
	RegisterChctrlbFieldCmdEnumSuspend RegisterChctrlbFieldCmdEnumType = 0x1

	// RegisterChctrlbFieldCmdEnumResume Channel resume operation
	RegisterChctrlbFieldCmdEnumResume RegisterChctrlbFieldCmdEnumType = 0x2

	RegisterChctrlbFieldCmdShift = 24
	RegisterChctrlbFieldCmdMask  = 0x3000000
)

// GetCmd Software Command
func (r *RegisterChctrlbType) GetCmd() RegisterChctrlbFieldCmdEnumType {
	return RegisterChctrlbFieldCmdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlbFieldCmdMask) >> RegisterChctrlbFieldCmdShift)
}

// SetCmd Software Command
func (r *RegisterChctrlbType) SetCmd(value RegisterChctrlbFieldCmdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlbFieldCmdMask)|(uint32(value)<<RegisterChctrlbFieldCmdShift))
}

// RegisterChintenclrType Channel Interrupt Enable Clear
type RegisterChintenclrType uint8

func (r *RegisterChintenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintenclrFieldTerrShift = 0
	RegisterChintenclrFieldTerrMask  = 0x1
)

// GetTerr Channel Transfer Error Interrupt Enable
func (r *RegisterChintenclrType) GetTerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldTerrMask) != 0
}

// ClearTerr Channel Transfer Error Interrupt Enable
//
// ClearTerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintenclrType) ClearTerr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintenclrFieldTerrMask)
}

const (
	RegisterChintenclrFieldTcmplShift = 1
	RegisterChintenclrFieldTcmplMask  = 0x2
)

// GetTcmpl Channel Transfer Complete Interrupt Enable
func (r *RegisterChintenclrType) GetTcmpl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldTcmplMask) != 0
}

// ClearTcmpl Channel Transfer Complete Interrupt Enable
//
// ClearTcmpl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintenclrType) ClearTcmpl() {
	volatile.StoreUint8((*uint8)(r), RegisterChintenclrFieldTcmplMask)
}

const (
	RegisterChintenclrFieldSuspShift = 2
	RegisterChintenclrFieldSuspMask  = 0x4
)

// GetSusp Channel Suspend Interrupt Enable
func (r *RegisterChintenclrType) GetSusp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldSuspMask) != 0
}

// ClearSusp Channel Suspend Interrupt Enable
//
// ClearSusp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintenclrType) ClearSusp() {
	volatile.StoreUint8((*uint8)(r), RegisterChintenclrFieldSuspMask)
}

// RegisterChintensetType Channel Interrupt Enable Set
type RegisterChintensetType uint8

func (r *RegisterChintensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintensetFieldTerrShift = 0
	RegisterChintensetFieldTerrMask  = 0x1
)

// GetTerr Channel Transfer Error Interrupt Enable
func (r *RegisterChintensetType) GetTerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintensetFieldTerrMask) != 0
}

// SetTerr Channel Transfer Error Interrupt Enable
//
// SetTerr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChintensetType) SetTerr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintensetFieldTerrMask)
}

const (
	RegisterChintensetFieldTcmplShift = 1
	RegisterChintensetFieldTcmplMask  = 0x2
)

// GetTcmpl Channel Transfer Complete Interrupt Enable
func (r *RegisterChintensetType) GetTcmpl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintensetFieldTcmplMask) != 0
}

// SetTcmpl Channel Transfer Complete Interrupt Enable
//
// SetTcmpl sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChintensetType) SetTcmpl() {
	volatile.StoreUint8((*uint8)(r), RegisterChintensetFieldTcmplMask)
}

const (
	RegisterChintensetFieldSuspShift = 2
	RegisterChintensetFieldSuspMask  = 0x4
)

// GetSusp Channel Suspend Interrupt Enable
func (r *RegisterChintensetType) GetSusp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintensetFieldSuspMask) != 0
}

// SetSusp Channel Suspend Interrupt Enable
//
// SetSusp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChintensetType) SetSusp() {
	volatile.StoreUint8((*uint8)(r), RegisterChintensetFieldSuspMask)
}

// RegisterChintflagType Channel Interrupt Flag Status and Clear
type RegisterChintflagType uint8

func (r *RegisterChintflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChintflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChintflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterChintflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChintflagFieldTerrShift = 0
	RegisterChintflagFieldTerrMask  = 0x1
)

// GetTerr Channel Transfer Error
func (r *RegisterChintflagType) GetTerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldTerrMask) != 0
}

// ClearTerr Channel Transfer Error
//
// ClearTerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintflagType) ClearTerr() {
	volatile.StoreUint8((*uint8)(r), RegisterChintflagFieldTerrMask)
}

const (
	RegisterChintflagFieldTcmplShift = 1
	RegisterChintflagFieldTcmplMask  = 0x2
)

// GetTcmpl Channel Transfer Complete
func (r *RegisterChintflagType) GetTcmpl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldTcmplMask) != 0
}

// ClearTcmpl Channel Transfer Complete
//
// ClearTcmpl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintflagType) ClearTcmpl() {
	volatile.StoreUint8((*uint8)(r), RegisterChintflagFieldTcmplMask)
}

const (
	RegisterChintflagFieldSuspShift = 2
	RegisterChintflagFieldSuspMask  = 0x4
)

// GetSusp Channel Suspend
func (r *RegisterChintflagType) GetSusp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldSuspMask) != 0
}

// ClearSusp Channel Suspend
//
// ClearSusp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChintflagType) ClearSusp() {
	volatile.StoreUint8((*uint8)(r), RegisterChintflagFieldSuspMask)
}

// RegisterChstatusType Channel Status
type RegisterChstatusType uint8

func (r *RegisterChstatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChstatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChstatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterChstatusFieldPendShift = 0
	RegisterChstatusFieldPendMask  = 0x1
)

// GetPend Channel Pending
func (r *RegisterChstatusType) GetPend() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldPendMask) != 0
}

const (
	RegisterChstatusFieldBusyShift = 1
	RegisterChstatusFieldBusyMask  = 0x2
)

// GetBusy Channel Busy
func (r *RegisterChstatusType) GetBusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldBusyMask) != 0
}

const (
	RegisterChstatusFieldFerrShift = 2
	RegisterChstatusFieldFerrMask  = 0x4
)

// GetFerr Channel Fetch Error
func (r *RegisterChstatusType) GetFerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldFerrMask) != 0
}
