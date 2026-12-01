//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package dmac

import (
	"unsafe"
	"volatile"
)

var (
	Dmac = (*_dmac)(unsafe.Pointer(uintptr(0x4100a000)))
)

type _dmac struct {
	Ctrl       RegisterCtrlType
	Crcctrl    RegisterCrcctrlType
	Crcdatain  RegisterCrcdatainType
	Crcchksum  RegisterCrcchksumType
	Crcstatus  RegisterCrcstatusType
	Dbgctrl    RegisterDbgctrlType
	_          [2]byte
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
	_          [4]byte
	Channel    [32]_subChannel
}

type _subChannel struct {
	Chctrla    RegisterChctrlaType
	Chctrlb    RegisterChctrlbType
	Chprilvl   RegisterChprilvlType
	Chevctrl   RegisterChevctrlType
	_          [5]byte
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

func (r *RegisterCtrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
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
func (r *RegisterCtrlType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldSwrstMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldSwrstMask)
	}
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
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldDmaenableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldDmaenableMask)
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
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldLvlen0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldLvlen0Mask)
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
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldLvlen1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldLvlen1Mask)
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
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldLvlen2Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldLvlen2Mask)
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
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlFieldLvlen3Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlFieldLvlen3Mask)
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
	// RegisterCrcctrlFieldCrcsrcEnumDisable CRC Disabled
	RegisterCrcctrlFieldCrcsrcEnumDisable RegisterCrcctrlFieldCrcsrcEnumType = 0x0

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

type RegisterCrcctrlFieldCrcmodeEnumType uint8

const (
	// RegisterCrcctrlFieldCrcmodeEnumDefault Default operating mode
	RegisterCrcctrlFieldCrcmodeEnumDefault RegisterCrcctrlFieldCrcmodeEnumType = 0x0

	// RegisterCrcctrlFieldCrcmodeEnumCrcmon Memory CRC monitor operating mode
	RegisterCrcctrlFieldCrcmodeEnumCrcmon RegisterCrcctrlFieldCrcmodeEnumType = 0x2

	// RegisterCrcctrlFieldCrcmodeEnumCrcgen Memory CRC generation operating mode
	RegisterCrcctrlFieldCrcmodeEnumCrcgen RegisterCrcctrlFieldCrcmodeEnumType = 0x3

	RegisterCrcctrlFieldCrcmodeShift = 14
	RegisterCrcctrlFieldCrcmodeMask  = 0xc000
)

// GetCrcmode CRC Operating Mode
func (r *RegisterCrcctrlType) GetCrcmode() RegisterCrcctrlFieldCrcmodeEnumType {
	return RegisterCrcctrlFieldCrcmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrcctrlFieldCrcmodeMask) >> RegisterCrcctrlFieldCrcmodeShift)
}

// SetCrcmode CRC Operating Mode
func (r *RegisterCrcctrlType) SetCrcmode(value RegisterCrcctrlFieldCrcmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrcctrlFieldCrcmodeMask)|(uint16(value)<<RegisterCrcctrlFieldCrcmodeShift))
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

func (r *RegisterCrcstatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCrcstatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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

// SetCrcbusy CRC Module Busy
func (r *RegisterCrcstatusType) SetCrcbusy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCrcstatusFieldCrcbusyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCrcstatusFieldCrcbusyMask)
	}
}

const (
	RegisterCrcstatusFieldCrczeroShift = 1
	RegisterCrcstatusFieldCrczeroMask  = 0x2
)

// GetCrczero CRC Zero
func (r *RegisterCrcstatusType) GetCrczero() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCrcstatusFieldCrczeroMask) != 0
}

// SetCrczero CRC Zero
func (r *RegisterCrcstatusType) SetCrczero(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCrcstatusFieldCrczeroMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCrcstatusFieldCrczeroMask)
	}
}

const (
	RegisterCrcstatusFieldCrcerrShift = 2
	RegisterCrcstatusFieldCrcerrMask  = 0x4
)

// GetCrcerr CRC Error
func (r *RegisterCrcstatusType) GetCrcerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCrcstatusFieldCrcerrMask) != 0
}

// SetCrcerr CRC Error
func (r *RegisterCrcstatusType) SetCrcerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCrcstatusFieldCrcerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCrcstatusFieldCrcerrMask)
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

const (
	RegisterSwtrigctrlFieldSwtrig12Shift = 12
	RegisterSwtrigctrlFieldSwtrig12Mask  = 0x1000
)

// GetSwtrig12 Channel 12 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig12Mask) != 0
}

// SetSwtrig12 Channel 12 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig12Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig13Shift = 13
	RegisterSwtrigctrlFieldSwtrig13Mask  = 0x2000
)

// GetSwtrig13 Channel 13 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig13Mask) != 0
}

// SetSwtrig13 Channel 13 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig13Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig14Shift = 14
	RegisterSwtrigctrlFieldSwtrig14Mask  = 0x4000
)

// GetSwtrig14 Channel 14 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig14Mask) != 0
}

// SetSwtrig14 Channel 14 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig14(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig14Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig14Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig15Shift = 15
	RegisterSwtrigctrlFieldSwtrig15Mask  = 0x8000
)

// GetSwtrig15 Channel 15 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig15Mask) != 0
}

// SetSwtrig15 Channel 15 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig15(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig15Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig15Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig16Shift = 16
	RegisterSwtrigctrlFieldSwtrig16Mask  = 0x10000
)

// GetSwtrig16 Channel 16 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig16Mask) != 0
}

// SetSwtrig16 Channel 16 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig16(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig16Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig17Shift = 17
	RegisterSwtrigctrlFieldSwtrig17Mask  = 0x20000
)

// GetSwtrig17 Channel 17 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig17Mask) != 0
}

// SetSwtrig17 Channel 17 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig17(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig17Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig17Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig18Shift = 18
	RegisterSwtrigctrlFieldSwtrig18Mask  = 0x40000
)

// GetSwtrig18 Channel 18 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig18Mask) != 0
}

// SetSwtrig18 Channel 18 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig18(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig18Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig18Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig19Shift = 19
	RegisterSwtrigctrlFieldSwtrig19Mask  = 0x80000
)

// GetSwtrig19 Channel 19 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig19Mask) != 0
}

// SetSwtrig19 Channel 19 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig19(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig19Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig19Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig20Shift = 20
	RegisterSwtrigctrlFieldSwtrig20Mask  = 0x100000
)

// GetSwtrig20 Channel 20 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig20Mask) != 0
}

// SetSwtrig20 Channel 20 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig20(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig20Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig20Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig21Shift = 21
	RegisterSwtrigctrlFieldSwtrig21Mask  = 0x200000
)

// GetSwtrig21 Channel 21 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig21Mask) != 0
}

// SetSwtrig21 Channel 21 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig21(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig21Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig21Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig22Shift = 22
	RegisterSwtrigctrlFieldSwtrig22Mask  = 0x400000
)

// GetSwtrig22 Channel 22 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig22Mask) != 0
}

// SetSwtrig22 Channel 22 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig22(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig22Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig22Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig23Shift = 23
	RegisterSwtrigctrlFieldSwtrig23Mask  = 0x800000
)

// GetSwtrig23 Channel 23 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig23Mask) != 0
}

// SetSwtrig23 Channel 23 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig23(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig23Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig23Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig24Shift = 24
	RegisterSwtrigctrlFieldSwtrig24Mask  = 0x1000000
)

// GetSwtrig24 Channel 24 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig24Mask) != 0
}

// SetSwtrig24 Channel 24 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig24(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig24Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig24Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig25Shift = 25
	RegisterSwtrigctrlFieldSwtrig25Mask  = 0x2000000
)

// GetSwtrig25 Channel 25 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig25Mask) != 0
}

// SetSwtrig25 Channel 25 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig25(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig25Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig25Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig26Shift = 26
	RegisterSwtrigctrlFieldSwtrig26Mask  = 0x4000000
)

// GetSwtrig26 Channel 26 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig26Mask) != 0
}

// SetSwtrig26 Channel 26 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig26(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig26Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig26Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig27Shift = 27
	RegisterSwtrigctrlFieldSwtrig27Mask  = 0x8000000
)

// GetSwtrig27 Channel 27 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig27Mask) != 0
}

// SetSwtrig27 Channel 27 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig27(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig27Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig27Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig28Shift = 28
	RegisterSwtrigctrlFieldSwtrig28Mask  = 0x10000000
)

// GetSwtrig28 Channel 28 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig28Mask) != 0
}

// SetSwtrig28 Channel 28 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig28(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig28Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig28Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig29Shift = 29
	RegisterSwtrigctrlFieldSwtrig29Mask  = 0x20000000
)

// GetSwtrig29 Channel 29 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig29Mask) != 0
}

// SetSwtrig29 Channel 29 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig29(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig29Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig29Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig30Shift = 30
	RegisterSwtrigctrlFieldSwtrig30Mask  = 0x40000000
)

// GetSwtrig30 Channel 30 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig30Mask) != 0
}

// SetSwtrig30 Channel 30 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig30(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig30Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig30Mask)
	}
}

const (
	RegisterSwtrigctrlFieldSwtrig31Shift = 31
	RegisterSwtrigctrlFieldSwtrig31Mask  = 0x80000000
)

// GetSwtrig31 Channel 31 Software Trigger
func (r *RegisterSwtrigctrlType) GetSwtrig31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwtrigctrlFieldSwtrig31Mask) != 0
}

// SetSwtrig31 Channel 31 Software Trigger
func (r *RegisterSwtrigctrlType) SetSwtrig31(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwtrigctrlFieldSwtrig31Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwtrigctrlFieldSwtrig31Mask)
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
	RegisterPrictrl0FieldLvlpri0Mask  = 0x1f
)

// GetLvlpri0 Level 0 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri0Mask) >> RegisterPrictrl0FieldLvlpri0Shift)
}

// SetLvlpri0 Level 0 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri0Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri0Shift))
}

type RegisterPrictrl0FieldQos0EnumType uint8

const (
	// RegisterPrictrl0FieldQos0EnumRegular Regular delivery
	RegisterPrictrl0FieldQos0EnumRegular RegisterPrictrl0FieldQos0EnumType = 0x0

	// RegisterPrictrl0FieldQos0EnumShortage Bandwidth shortage
	RegisterPrictrl0FieldQos0EnumShortage RegisterPrictrl0FieldQos0EnumType = 0x1

	// RegisterPrictrl0FieldQos0EnumSensitive Latency sensitive
	RegisterPrictrl0FieldQos0EnumSensitive RegisterPrictrl0FieldQos0EnumType = 0x2

	// RegisterPrictrl0FieldQos0EnumCritical Latency critical
	RegisterPrictrl0FieldQos0EnumCritical RegisterPrictrl0FieldQos0EnumType = 0x3

	RegisterPrictrl0FieldQos0Shift = 5
	RegisterPrictrl0FieldQos0Mask  = 0x60
)

// GetQos0 Level 0 Quality of Service
func (r *RegisterPrictrl0Type) GetQos0() RegisterPrictrl0FieldQos0EnumType {
	return RegisterPrictrl0FieldQos0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldQos0Mask) >> RegisterPrictrl0FieldQos0Shift)
}

// SetQos0 Level 0 Quality of Service
func (r *RegisterPrictrl0Type) SetQos0(value RegisterPrictrl0FieldQos0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldQos0Mask)|(uint32(value)<<RegisterPrictrl0FieldQos0Shift))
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
	RegisterPrictrl0FieldLvlpri1Mask  = 0x1f00
)

// GetLvlpri1 Level 1 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri1Mask) >> RegisterPrictrl0FieldLvlpri1Shift)
}

// SetLvlpri1 Level 1 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri1Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri1Shift))
}

type RegisterPrictrl0FieldQos1EnumType uint8

const (
	// RegisterPrictrl0FieldQos1EnumRegular Regular delivery
	RegisterPrictrl0FieldQos1EnumRegular RegisterPrictrl0FieldQos1EnumType = 0x0

	// RegisterPrictrl0FieldQos1EnumShortage Bandwidth shortage
	RegisterPrictrl0FieldQos1EnumShortage RegisterPrictrl0FieldQos1EnumType = 0x1

	// RegisterPrictrl0FieldQos1EnumSensitive Latency sensitive
	RegisterPrictrl0FieldQos1EnumSensitive RegisterPrictrl0FieldQos1EnumType = 0x2

	// RegisterPrictrl0FieldQos1EnumCritical Latency critical
	RegisterPrictrl0FieldQos1EnumCritical RegisterPrictrl0FieldQos1EnumType = 0x3

	RegisterPrictrl0FieldQos1Shift = 13
	RegisterPrictrl0FieldQos1Mask  = 0x6000
)

// GetQos1 Level 1 Quality of Service
func (r *RegisterPrictrl0Type) GetQos1() RegisterPrictrl0FieldQos1EnumType {
	return RegisterPrictrl0FieldQos1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldQos1Mask) >> RegisterPrictrl0FieldQos1Shift)
}

// SetQos1 Level 1 Quality of Service
func (r *RegisterPrictrl0Type) SetQos1(value RegisterPrictrl0FieldQos1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldQos1Mask)|(uint32(value)<<RegisterPrictrl0FieldQos1Shift))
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
	RegisterPrictrl0FieldLvlpri2Mask  = 0x1f0000
)

// GetLvlpri2 Level 2 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri2Mask) >> RegisterPrictrl0FieldLvlpri2Shift)
}

// SetLvlpri2 Level 2 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri2Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri2Shift))
}

type RegisterPrictrl0FieldQos2EnumType uint8

const (
	// RegisterPrictrl0FieldQos2EnumRegular Regular delivery
	RegisterPrictrl0FieldQos2EnumRegular RegisterPrictrl0FieldQos2EnumType = 0x0

	// RegisterPrictrl0FieldQos2EnumShortage Bandwidth shortage
	RegisterPrictrl0FieldQos2EnumShortage RegisterPrictrl0FieldQos2EnumType = 0x1

	// RegisterPrictrl0FieldQos2EnumSensitive Latency sensitive
	RegisterPrictrl0FieldQos2EnumSensitive RegisterPrictrl0FieldQos2EnumType = 0x2

	// RegisterPrictrl0FieldQos2EnumCritical Latency critical
	RegisterPrictrl0FieldQos2EnumCritical RegisterPrictrl0FieldQos2EnumType = 0x3

	RegisterPrictrl0FieldQos2Shift = 21
	RegisterPrictrl0FieldQos2Mask  = 0x600000
)

// GetQos2 Level 2 Quality of Service
func (r *RegisterPrictrl0Type) GetQos2() RegisterPrictrl0FieldQos2EnumType {
	return RegisterPrictrl0FieldQos2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldQos2Mask) >> RegisterPrictrl0FieldQos2Shift)
}

// SetQos2 Level 2 Quality of Service
func (r *RegisterPrictrl0Type) SetQos2(value RegisterPrictrl0FieldQos2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldQos2Mask)|(uint32(value)<<RegisterPrictrl0FieldQos2Shift))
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
	RegisterPrictrl0FieldLvlpri3Mask  = 0x1f000000
)

// GetLvlpri3 Level 3 Channel Priority Number
func (r *RegisterPrictrl0Type) GetLvlpri3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldLvlpri3Mask) >> RegisterPrictrl0FieldLvlpri3Shift)
}

// SetLvlpri3 Level 3 Channel Priority Number
func (r *RegisterPrictrl0Type) SetLvlpri3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldLvlpri3Mask)|(uint32(value)<<RegisterPrictrl0FieldLvlpri3Shift))
}

type RegisterPrictrl0FieldQos3EnumType uint8

const (
	// RegisterPrictrl0FieldQos3EnumRegular Regular delivery
	RegisterPrictrl0FieldQos3EnumRegular RegisterPrictrl0FieldQos3EnumType = 0x0

	// RegisterPrictrl0FieldQos3EnumShortage Bandwidth shortage
	RegisterPrictrl0FieldQos3EnumShortage RegisterPrictrl0FieldQos3EnumType = 0x1

	// RegisterPrictrl0FieldQos3EnumSensitive Latency sensitive
	RegisterPrictrl0FieldQos3EnumSensitive RegisterPrictrl0FieldQos3EnumType = 0x2

	// RegisterPrictrl0FieldQos3EnumCritical Latency critical
	RegisterPrictrl0FieldQos3EnumCritical RegisterPrictrl0FieldQos3EnumType = 0x3

	RegisterPrictrl0FieldQos3Shift = 29
	RegisterPrictrl0FieldQos3Mask  = 0x60000000
)

// GetQos3 Level 3 Quality of Service
func (r *RegisterPrictrl0Type) GetQos3() RegisterPrictrl0FieldQos3EnumType {
	return RegisterPrictrl0FieldQos3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPrictrl0FieldQos3Mask) >> RegisterPrictrl0FieldQos3Shift)
}

// SetQos3 Level 3 Quality of Service
func (r *RegisterPrictrl0Type) SetQos3(value RegisterPrictrl0FieldQos3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrictrl0FieldQos3Mask)|(uint32(value)<<RegisterPrictrl0FieldQos3Shift))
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

func (r *RegisterIntpendType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterIntpendType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterIntpendType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterIntpendFieldIdShift = 0
	RegisterIntpendFieldIdMask  = 0x1f
)

// GetId Channel ID
func (r *RegisterIntpendType) GetId() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldIdMask) >> RegisterIntpendFieldIdShift)
}

// SetId Channel ID
func (r *RegisterIntpendType) SetId(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldIdMask)|(uint16(value)<<RegisterIntpendFieldIdShift))
}

const (
	RegisterIntpendFieldTerrShift = 8
	RegisterIntpendFieldTerrMask  = 0x100
)

// GetTerr Transfer Error
func (r *RegisterIntpendType) GetTerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldTerrMask) != 0
}

// SetTerr Transfer Error
func (r *RegisterIntpendType) SetTerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldTerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldTerrMask)
	}
}

const (
	RegisterIntpendFieldTcmplShift = 9
	RegisterIntpendFieldTcmplMask  = 0x200
)

// GetTcmpl Transfer Complete
func (r *RegisterIntpendType) GetTcmpl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldTcmplMask) != 0
}

// SetTcmpl Transfer Complete
func (r *RegisterIntpendType) SetTcmpl(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldTcmplMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldTcmplMask)
	}
}

const (
	RegisterIntpendFieldSuspShift = 10
	RegisterIntpendFieldSuspMask  = 0x400
)

// GetSusp Channel Suspend
func (r *RegisterIntpendType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldSuspMask) != 0
}

// SetSusp Channel Suspend
func (r *RegisterIntpendType) SetSusp(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldSuspMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldSuspMask)
	}
}

const (
	RegisterIntpendFieldCrcerrShift = 12
	RegisterIntpendFieldCrcerrMask  = 0x1000
)

// GetCrcerr CRC Error
func (r *RegisterIntpendType) GetCrcerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldCrcerrMask) != 0
}

// SetCrcerr CRC Error
func (r *RegisterIntpendType) SetCrcerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldCrcerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldCrcerrMask)
	}
}

const (
	RegisterIntpendFieldFerrShift = 13
	RegisterIntpendFieldFerrMask  = 0x2000
)

// GetFerr Fetch Error
func (r *RegisterIntpendType) GetFerr() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldFerrMask) != 0
}

// SetFerr Fetch Error
func (r *RegisterIntpendType) SetFerr(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldFerrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldFerrMask)
	}
}

const (
	RegisterIntpendFieldBusyShift = 14
	RegisterIntpendFieldBusyMask  = 0x4000
)

// GetBusy Busy
func (r *RegisterIntpendType) GetBusy() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldBusyMask) != 0
}

// SetBusy Busy
func (r *RegisterIntpendType) SetBusy(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldBusyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldBusyMask)
	}
}

const (
	RegisterIntpendFieldPendShift = 15
	RegisterIntpendFieldPendMask  = 0x8000
)

// GetPend Pending
func (r *RegisterIntpendType) GetPend() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntpendFieldPendMask) != 0
}

// SetPend Pending
func (r *RegisterIntpendType) SetPend(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntpendFieldPendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntpendFieldPendMask)
	}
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

const (
	RegisterIntstatusFieldChint12Shift = 12
	RegisterIntstatusFieldChint12Mask  = 0x1000
)

// GetChint12 Channel 12 Pending Interrupt
func (r *RegisterIntstatusType) GetChint12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint12Mask) != 0
}

const (
	RegisterIntstatusFieldChint13Shift = 13
	RegisterIntstatusFieldChint13Mask  = 0x2000
)

// GetChint13 Channel 13 Pending Interrupt
func (r *RegisterIntstatusType) GetChint13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint13Mask) != 0
}

const (
	RegisterIntstatusFieldChint14Shift = 14
	RegisterIntstatusFieldChint14Mask  = 0x4000
)

// GetChint14 Channel 14 Pending Interrupt
func (r *RegisterIntstatusType) GetChint14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint14Mask) != 0
}

const (
	RegisterIntstatusFieldChint15Shift = 15
	RegisterIntstatusFieldChint15Mask  = 0x8000
)

// GetChint15 Channel 15 Pending Interrupt
func (r *RegisterIntstatusType) GetChint15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint15Mask) != 0
}

const (
	RegisterIntstatusFieldChint16Shift = 16
	RegisterIntstatusFieldChint16Mask  = 0x10000
)

// GetChint16 Channel 16 Pending Interrupt
func (r *RegisterIntstatusType) GetChint16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint16Mask) != 0
}

const (
	RegisterIntstatusFieldChint17Shift = 17
	RegisterIntstatusFieldChint17Mask  = 0x20000
)

// GetChint17 Channel 17 Pending Interrupt
func (r *RegisterIntstatusType) GetChint17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint17Mask) != 0
}

const (
	RegisterIntstatusFieldChint18Shift = 18
	RegisterIntstatusFieldChint18Mask  = 0x40000
)

// GetChint18 Channel 18 Pending Interrupt
func (r *RegisterIntstatusType) GetChint18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint18Mask) != 0
}

const (
	RegisterIntstatusFieldChint19Shift = 19
	RegisterIntstatusFieldChint19Mask  = 0x80000
)

// GetChint19 Channel 19 Pending Interrupt
func (r *RegisterIntstatusType) GetChint19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint19Mask) != 0
}

const (
	RegisterIntstatusFieldChint20Shift = 20
	RegisterIntstatusFieldChint20Mask  = 0x100000
)

// GetChint20 Channel 20 Pending Interrupt
func (r *RegisterIntstatusType) GetChint20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint20Mask) != 0
}

const (
	RegisterIntstatusFieldChint21Shift = 21
	RegisterIntstatusFieldChint21Mask  = 0x200000
)

// GetChint21 Channel 21 Pending Interrupt
func (r *RegisterIntstatusType) GetChint21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint21Mask) != 0
}

const (
	RegisterIntstatusFieldChint22Shift = 22
	RegisterIntstatusFieldChint22Mask  = 0x400000
)

// GetChint22 Channel 22 Pending Interrupt
func (r *RegisterIntstatusType) GetChint22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint22Mask) != 0
}

const (
	RegisterIntstatusFieldChint23Shift = 23
	RegisterIntstatusFieldChint23Mask  = 0x800000
)

// GetChint23 Channel 23 Pending Interrupt
func (r *RegisterIntstatusType) GetChint23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint23Mask) != 0
}

const (
	RegisterIntstatusFieldChint24Shift = 24
	RegisterIntstatusFieldChint24Mask  = 0x1000000
)

// GetChint24 Channel 24 Pending Interrupt
func (r *RegisterIntstatusType) GetChint24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint24Mask) != 0
}

const (
	RegisterIntstatusFieldChint25Shift = 25
	RegisterIntstatusFieldChint25Mask  = 0x2000000
)

// GetChint25 Channel 25 Pending Interrupt
func (r *RegisterIntstatusType) GetChint25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint25Mask) != 0
}

const (
	RegisterIntstatusFieldChint26Shift = 26
	RegisterIntstatusFieldChint26Mask  = 0x4000000
)

// GetChint26 Channel 26 Pending Interrupt
func (r *RegisterIntstatusType) GetChint26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint26Mask) != 0
}

const (
	RegisterIntstatusFieldChint27Shift = 27
	RegisterIntstatusFieldChint27Mask  = 0x8000000
)

// GetChint27 Channel 27 Pending Interrupt
func (r *RegisterIntstatusType) GetChint27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint27Mask) != 0
}

const (
	RegisterIntstatusFieldChint28Shift = 28
	RegisterIntstatusFieldChint28Mask  = 0x10000000
)

// GetChint28 Channel 28 Pending Interrupt
func (r *RegisterIntstatusType) GetChint28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint28Mask) != 0
}

const (
	RegisterIntstatusFieldChint29Shift = 29
	RegisterIntstatusFieldChint29Mask  = 0x20000000
)

// GetChint29 Channel 29 Pending Interrupt
func (r *RegisterIntstatusType) GetChint29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint29Mask) != 0
}

const (
	RegisterIntstatusFieldChint30Shift = 30
	RegisterIntstatusFieldChint30Mask  = 0x40000000
)

// GetChint30 Channel 30 Pending Interrupt
func (r *RegisterIntstatusType) GetChint30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint30Mask) != 0
}

const (
	RegisterIntstatusFieldChint31Shift = 31
	RegisterIntstatusFieldChint31Mask  = 0x80000000
)

// GetChint31 Channel 31 Pending Interrupt
func (r *RegisterIntstatusType) GetChint31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldChint31Mask) != 0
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

const (
	RegisterBusychFieldBusych12Shift = 12
	RegisterBusychFieldBusych12Mask  = 0x1000
)

// GetBusych12 Busy Channel 12
func (r *RegisterBusychType) GetBusych12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych12Mask) != 0
}

const (
	RegisterBusychFieldBusych13Shift = 13
	RegisterBusychFieldBusych13Mask  = 0x2000
)

// GetBusych13 Busy Channel 13
func (r *RegisterBusychType) GetBusych13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych13Mask) != 0
}

const (
	RegisterBusychFieldBusych14Shift = 14
	RegisterBusychFieldBusych14Mask  = 0x4000
)

// GetBusych14 Busy Channel 14
func (r *RegisterBusychType) GetBusych14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych14Mask) != 0
}

const (
	RegisterBusychFieldBusych15Shift = 15
	RegisterBusychFieldBusych15Mask  = 0x8000
)

// GetBusych15 Busy Channel 15
func (r *RegisterBusychType) GetBusych15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych15Mask) != 0
}

const (
	RegisterBusychFieldBusych16Shift = 16
	RegisterBusychFieldBusych16Mask  = 0x10000
)

// GetBusych16 Busy Channel 16
func (r *RegisterBusychType) GetBusych16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych16Mask) != 0
}

const (
	RegisterBusychFieldBusych17Shift = 17
	RegisterBusychFieldBusych17Mask  = 0x20000
)

// GetBusych17 Busy Channel 17
func (r *RegisterBusychType) GetBusych17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych17Mask) != 0
}

const (
	RegisterBusychFieldBusych18Shift = 18
	RegisterBusychFieldBusych18Mask  = 0x40000
)

// GetBusych18 Busy Channel 18
func (r *RegisterBusychType) GetBusych18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych18Mask) != 0
}

const (
	RegisterBusychFieldBusych19Shift = 19
	RegisterBusychFieldBusych19Mask  = 0x80000
)

// GetBusych19 Busy Channel 19
func (r *RegisterBusychType) GetBusych19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych19Mask) != 0
}

const (
	RegisterBusychFieldBusych20Shift = 20
	RegisterBusychFieldBusych20Mask  = 0x100000
)

// GetBusych20 Busy Channel 20
func (r *RegisterBusychType) GetBusych20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych20Mask) != 0
}

const (
	RegisterBusychFieldBusych21Shift = 21
	RegisterBusychFieldBusych21Mask  = 0x200000
)

// GetBusych21 Busy Channel 21
func (r *RegisterBusychType) GetBusych21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych21Mask) != 0
}

const (
	RegisterBusychFieldBusych22Shift = 22
	RegisterBusychFieldBusych22Mask  = 0x400000
)

// GetBusych22 Busy Channel 22
func (r *RegisterBusychType) GetBusych22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych22Mask) != 0
}

const (
	RegisterBusychFieldBusych23Shift = 23
	RegisterBusychFieldBusych23Mask  = 0x800000
)

// GetBusych23 Busy Channel 23
func (r *RegisterBusychType) GetBusych23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych23Mask) != 0
}

const (
	RegisterBusychFieldBusych24Shift = 24
	RegisterBusychFieldBusych24Mask  = 0x1000000
)

// GetBusych24 Busy Channel 24
func (r *RegisterBusychType) GetBusych24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych24Mask) != 0
}

const (
	RegisterBusychFieldBusych25Shift = 25
	RegisterBusychFieldBusych25Mask  = 0x2000000
)

// GetBusych25 Busy Channel 25
func (r *RegisterBusychType) GetBusych25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych25Mask) != 0
}

const (
	RegisterBusychFieldBusych26Shift = 26
	RegisterBusychFieldBusych26Mask  = 0x4000000
)

// GetBusych26 Busy Channel 26
func (r *RegisterBusychType) GetBusych26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych26Mask) != 0
}

const (
	RegisterBusychFieldBusych27Shift = 27
	RegisterBusychFieldBusych27Mask  = 0x8000000
)

// GetBusych27 Busy Channel 27
func (r *RegisterBusychType) GetBusych27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych27Mask) != 0
}

const (
	RegisterBusychFieldBusych28Shift = 28
	RegisterBusychFieldBusych28Mask  = 0x10000000
)

// GetBusych28 Busy Channel 28
func (r *RegisterBusychType) GetBusych28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych28Mask) != 0
}

const (
	RegisterBusychFieldBusych29Shift = 29
	RegisterBusychFieldBusych29Mask  = 0x20000000
)

// GetBusych29 Busy Channel 29
func (r *RegisterBusychType) GetBusych29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych29Mask) != 0
}

const (
	RegisterBusychFieldBusych30Shift = 30
	RegisterBusychFieldBusych30Mask  = 0x40000000
)

// GetBusych30 Busy Channel 30
func (r *RegisterBusychType) GetBusych30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych30Mask) != 0
}

const (
	RegisterBusychFieldBusych31Shift = 31
	RegisterBusychFieldBusych31Mask  = 0x80000000
)

// GetBusych31 Busy Channel 31
func (r *RegisterBusychType) GetBusych31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusychFieldBusych31Mask) != 0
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

const (
	RegisterPendchFieldPendch12Shift = 12
	RegisterPendchFieldPendch12Mask  = 0x1000
)

// GetPendch12 Pending Channel 12
func (r *RegisterPendchType) GetPendch12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch12Mask) != 0
}

const (
	RegisterPendchFieldPendch13Shift = 13
	RegisterPendchFieldPendch13Mask  = 0x2000
)

// GetPendch13 Pending Channel 13
func (r *RegisterPendchType) GetPendch13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch13Mask) != 0
}

const (
	RegisterPendchFieldPendch14Shift = 14
	RegisterPendchFieldPendch14Mask  = 0x4000
)

// GetPendch14 Pending Channel 14
func (r *RegisterPendchType) GetPendch14() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch14Mask) != 0
}

const (
	RegisterPendchFieldPendch15Shift = 15
	RegisterPendchFieldPendch15Mask  = 0x8000
)

// GetPendch15 Pending Channel 15
func (r *RegisterPendchType) GetPendch15() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch15Mask) != 0
}

const (
	RegisterPendchFieldPendch16Shift = 16
	RegisterPendchFieldPendch16Mask  = 0x10000
)

// GetPendch16 Pending Channel 16
func (r *RegisterPendchType) GetPendch16() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch16Mask) != 0
}

const (
	RegisterPendchFieldPendch17Shift = 17
	RegisterPendchFieldPendch17Mask  = 0x20000
)

// GetPendch17 Pending Channel 17
func (r *RegisterPendchType) GetPendch17() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch17Mask) != 0
}

const (
	RegisterPendchFieldPendch18Shift = 18
	RegisterPendchFieldPendch18Mask  = 0x40000
)

// GetPendch18 Pending Channel 18
func (r *RegisterPendchType) GetPendch18() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch18Mask) != 0
}

const (
	RegisterPendchFieldPendch19Shift = 19
	RegisterPendchFieldPendch19Mask  = 0x80000
)

// GetPendch19 Pending Channel 19
func (r *RegisterPendchType) GetPendch19() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch19Mask) != 0
}

const (
	RegisterPendchFieldPendch20Shift = 20
	RegisterPendchFieldPendch20Mask  = 0x100000
)

// GetPendch20 Pending Channel 20
func (r *RegisterPendchType) GetPendch20() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch20Mask) != 0
}

const (
	RegisterPendchFieldPendch21Shift = 21
	RegisterPendchFieldPendch21Mask  = 0x200000
)

// GetPendch21 Pending Channel 21
func (r *RegisterPendchType) GetPendch21() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch21Mask) != 0
}

const (
	RegisterPendchFieldPendch22Shift = 22
	RegisterPendchFieldPendch22Mask  = 0x400000
)

// GetPendch22 Pending Channel 22
func (r *RegisterPendchType) GetPendch22() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch22Mask) != 0
}

const (
	RegisterPendchFieldPendch23Shift = 23
	RegisterPendchFieldPendch23Mask  = 0x800000
)

// GetPendch23 Pending Channel 23
func (r *RegisterPendchType) GetPendch23() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch23Mask) != 0
}

const (
	RegisterPendchFieldPendch24Shift = 24
	RegisterPendchFieldPendch24Mask  = 0x1000000
)

// GetPendch24 Pending Channel 24
func (r *RegisterPendchType) GetPendch24() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch24Mask) != 0
}

const (
	RegisterPendchFieldPendch25Shift = 25
	RegisterPendchFieldPendch25Mask  = 0x2000000
)

// GetPendch25 Pending Channel 25
func (r *RegisterPendchType) GetPendch25() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch25Mask) != 0
}

const (
	RegisterPendchFieldPendch26Shift = 26
	RegisterPendchFieldPendch26Mask  = 0x4000000
)

// GetPendch26 Pending Channel 26
func (r *RegisterPendchType) GetPendch26() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch26Mask) != 0
}

const (
	RegisterPendchFieldPendch27Shift = 27
	RegisterPendchFieldPendch27Mask  = 0x8000000
)

// GetPendch27 Pending Channel 27
func (r *RegisterPendchType) GetPendch27() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch27Mask) != 0
}

const (
	RegisterPendchFieldPendch28Shift = 28
	RegisterPendchFieldPendch28Mask  = 0x10000000
)

// GetPendch28 Pending Channel 28
func (r *RegisterPendchType) GetPendch28() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch28Mask) != 0
}

const (
	RegisterPendchFieldPendch29Shift = 29
	RegisterPendchFieldPendch29Mask  = 0x20000000
)

// GetPendch29 Pending Channel 29
func (r *RegisterPendchType) GetPendch29() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch29Mask) != 0
}

const (
	RegisterPendchFieldPendch30Shift = 30
	RegisterPendchFieldPendch30Mask  = 0x40000000
)

// GetPendch30 Pending Channel 30
func (r *RegisterPendchType) GetPendch30() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch30Mask) != 0
}

const (
	RegisterPendchFieldPendch31Shift = 31
	RegisterPendchFieldPendch31Mask  = 0x80000000
)

// GetPendch31 Pending Channel 31
func (r *RegisterPendchType) GetPendch31() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPendchFieldPendch31Mask) != 0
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

// RegisterChctrlaType Channel n Control A
type RegisterChctrlaType uint32

func (r *RegisterChctrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChctrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChctrlaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChctrlaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChctrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChctrlaFieldSwrstShift = 0
	RegisterChctrlaFieldSwrstMask  = 0x1
)

// GetSwrst Channel Software Reset
func (r *RegisterChctrlaType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldSwrstMask) != 0
}

// SetSwrst Channel Software Reset
func (r *RegisterChctrlaType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChctrlaFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldSwrstMask)
	}
}

const (
	RegisterChctrlaFieldEnableShift = 1
	RegisterChctrlaFieldEnableMask  = 0x2
)

// GetEnable Channel Enable
func (r *RegisterChctrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldEnableMask) != 0
}

// SetEnable Channel Enable
func (r *RegisterChctrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChctrlaFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldEnableMask)
	}
}

const (
	RegisterChctrlaFieldRunstdbyShift = 6
	RegisterChctrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Channel Run in Standby
func (r *RegisterChctrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Channel Run in Standby
func (r *RegisterChctrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChctrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldRunstdbyMask)
	}
}

type RegisterChctrlaFieldTrigsrcEnumType uint8

const (
	// RegisterChctrlaFieldTrigsrcEnumDisable Only software/event triggers
	RegisterChctrlaFieldTrigsrcEnumDisable RegisterChctrlaFieldTrigsrcEnumType = 0x0

	RegisterChctrlaFieldTrigsrcShift = 8
	RegisterChctrlaFieldTrigsrcMask  = 0x7f00
)

// GetTrigsrc Trigger Source
func (r *RegisterChctrlaType) GetTrigsrc() RegisterChctrlaFieldTrigsrcEnumType {
	return RegisterChctrlaFieldTrigsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldTrigsrcMask) >> RegisterChctrlaFieldTrigsrcShift)
}

// SetTrigsrc Trigger Source
func (r *RegisterChctrlaType) SetTrigsrc(value RegisterChctrlaFieldTrigsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldTrigsrcMask)|(uint32(value)<<RegisterChctrlaFieldTrigsrcShift))
}

type RegisterChctrlaFieldTrigactEnumType uint8

const (
	// RegisterChctrlaFieldTrigactEnumBlock One trigger required for each block transfer
	RegisterChctrlaFieldTrigactEnumBlock RegisterChctrlaFieldTrigactEnumType = 0x0

	// RegisterChctrlaFieldTrigactEnumBurst One trigger required for each burst transfer
	RegisterChctrlaFieldTrigactEnumBurst RegisterChctrlaFieldTrigactEnumType = 0x2

	// RegisterChctrlaFieldTrigactEnumTransaction One trigger required for each transaction
	RegisterChctrlaFieldTrigactEnumTransaction RegisterChctrlaFieldTrigactEnumType = 0x3

	RegisterChctrlaFieldTrigactShift = 20
	RegisterChctrlaFieldTrigactMask  = 0x300000
)

// GetTrigact Trigger Action
func (r *RegisterChctrlaType) GetTrigact() RegisterChctrlaFieldTrigactEnumType {
	return RegisterChctrlaFieldTrigactEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldTrigactMask) >> RegisterChctrlaFieldTrigactShift)
}

// SetTrigact Trigger Action
func (r *RegisterChctrlaType) SetTrigact(value RegisterChctrlaFieldTrigactEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldTrigactMask)|(uint32(value)<<RegisterChctrlaFieldTrigactShift))
}

type RegisterChctrlaFieldBurstlenEnumType uint8

const (
	// RegisterChctrlaFieldBurstlenEnumSingle Single-beat burst length
	RegisterChctrlaFieldBurstlenEnumSingle RegisterChctrlaFieldBurstlenEnumType = 0x0

	// RegisterChctrlaFieldBurstlenEnumV_2beat 2-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_2beat RegisterChctrlaFieldBurstlenEnumType = 0x1

	// RegisterChctrlaFieldBurstlenEnumV_3beat 3-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_3beat RegisterChctrlaFieldBurstlenEnumType = 0x2

	// RegisterChctrlaFieldBurstlenEnumV_4beat 4-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_4beat RegisterChctrlaFieldBurstlenEnumType = 0x3

	// RegisterChctrlaFieldBurstlenEnumV_5beat 5-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_5beat RegisterChctrlaFieldBurstlenEnumType = 0x4

	// RegisterChctrlaFieldBurstlenEnumV_6beat 6-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_6beat RegisterChctrlaFieldBurstlenEnumType = 0x5

	// RegisterChctrlaFieldBurstlenEnumV_7beat 7-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_7beat RegisterChctrlaFieldBurstlenEnumType = 0x6

	// RegisterChctrlaFieldBurstlenEnumV_8beat 8-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_8beat RegisterChctrlaFieldBurstlenEnumType = 0x7

	// RegisterChctrlaFieldBurstlenEnumV_9beat 9-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_9beat RegisterChctrlaFieldBurstlenEnumType = 0x8

	// RegisterChctrlaFieldBurstlenEnumV_10beat 10-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_10beat RegisterChctrlaFieldBurstlenEnumType = 0x9

	// RegisterChctrlaFieldBurstlenEnumV_11beat 11-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_11beat RegisterChctrlaFieldBurstlenEnumType = 0xa

	// RegisterChctrlaFieldBurstlenEnumV_12beat 12-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_12beat RegisterChctrlaFieldBurstlenEnumType = 0xb

	// RegisterChctrlaFieldBurstlenEnumV_13beat 13-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_13beat RegisterChctrlaFieldBurstlenEnumType = 0xc

	// RegisterChctrlaFieldBurstlenEnumV_14beat 14-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_14beat RegisterChctrlaFieldBurstlenEnumType = 0xd

	// RegisterChctrlaFieldBurstlenEnumV_15beat 15-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_15beat RegisterChctrlaFieldBurstlenEnumType = 0xe

	// RegisterChctrlaFieldBurstlenEnumV_16beat 16-beats burst length
	RegisterChctrlaFieldBurstlenEnumV_16beat RegisterChctrlaFieldBurstlenEnumType = 0xf

	RegisterChctrlaFieldBurstlenShift = 24
	RegisterChctrlaFieldBurstlenMask  = 0xf000000
)

// GetBurstlen Burst Length
func (r *RegisterChctrlaType) GetBurstlen() RegisterChctrlaFieldBurstlenEnumType {
	return RegisterChctrlaFieldBurstlenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldBurstlenMask) >> RegisterChctrlaFieldBurstlenShift)
}

// SetBurstlen Burst Length
func (r *RegisterChctrlaType) SetBurstlen(value RegisterChctrlaFieldBurstlenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldBurstlenMask)|(uint32(value)<<RegisterChctrlaFieldBurstlenShift))
}

type RegisterChctrlaFieldThresholdEnumType uint8

const (
	// RegisterChctrlaFieldThresholdEnumV_1beat Destination write starts after each beat source address read
	RegisterChctrlaFieldThresholdEnumV_1beat RegisterChctrlaFieldThresholdEnumType = 0x0

	// RegisterChctrlaFieldThresholdEnumV_2beats Destination write starts after 2-beats source address read
	RegisterChctrlaFieldThresholdEnumV_2beats RegisterChctrlaFieldThresholdEnumType = 0x1

	// RegisterChctrlaFieldThresholdEnumV_4beats Destination write starts after 4-beats source address read
	RegisterChctrlaFieldThresholdEnumV_4beats RegisterChctrlaFieldThresholdEnumType = 0x2

	// RegisterChctrlaFieldThresholdEnumV_8beats Destination write starts after 8-beats source address read
	RegisterChctrlaFieldThresholdEnumV_8beats RegisterChctrlaFieldThresholdEnumType = 0x3

	RegisterChctrlaFieldThresholdShift = 28
	RegisterChctrlaFieldThresholdMask  = 0x30000000
)

// GetThreshold FIFO Threshold
func (r *RegisterChctrlaType) GetThreshold() RegisterChctrlaFieldThresholdEnumType {
	return RegisterChctrlaFieldThresholdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChctrlaFieldThresholdMask) >> RegisterChctrlaFieldThresholdShift)
}

// SetThreshold FIFO Threshold
func (r *RegisterChctrlaType) SetThreshold(value RegisterChctrlaFieldThresholdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChctrlaFieldThresholdMask)|(uint32(value)<<RegisterChctrlaFieldThresholdShift))
}

// RegisterChctrlbType Channel n Control B
type RegisterChctrlbType uint8

func (r *RegisterChctrlbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChctrlbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChctrlbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChctrlbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChctrlbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterChctrlbFieldCmdEnumType uint8

const (
	// RegisterChctrlbFieldCmdEnumNoact No action
	RegisterChctrlbFieldCmdEnumNoact RegisterChctrlbFieldCmdEnumType = 0x0

	// RegisterChctrlbFieldCmdEnumSuspend Channel suspend operation
	RegisterChctrlbFieldCmdEnumSuspend RegisterChctrlbFieldCmdEnumType = 0x1

	// RegisterChctrlbFieldCmdEnumResume Channel resume operation
	RegisterChctrlbFieldCmdEnumResume RegisterChctrlbFieldCmdEnumType = 0x2

	RegisterChctrlbFieldCmdShift = 0
	RegisterChctrlbFieldCmdMask  = 0x3
)

// GetCmd Software Command
func (r *RegisterChctrlbType) GetCmd() RegisterChctrlbFieldCmdEnumType {
	return RegisterChctrlbFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterChctrlbFieldCmdMask) >> RegisterChctrlbFieldCmdShift)
}

// SetCmd Software Command
func (r *RegisterChctrlbType) SetCmd(value RegisterChctrlbFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterChctrlbFieldCmdMask)|(uint8(value)<<RegisterChctrlbFieldCmdShift))
}

// RegisterChprilvlType Channel n Priority Level
type RegisterChprilvlType uint8

func (r *RegisterChprilvlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChprilvlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChprilvlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChprilvlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChprilvlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterChprilvlFieldPrilvlEnumType uint8

const (
	// RegisterChprilvlFieldPrilvlEnumLvl0 Channel Priority Level 0 (Lowest Level)
	RegisterChprilvlFieldPrilvlEnumLvl0 RegisterChprilvlFieldPrilvlEnumType = 0x0

	// RegisterChprilvlFieldPrilvlEnumLvl1 Channel Priority Level 1
	RegisterChprilvlFieldPrilvlEnumLvl1 RegisterChprilvlFieldPrilvlEnumType = 0x1

	// RegisterChprilvlFieldPrilvlEnumLvl2 Channel Priority Level 2
	RegisterChprilvlFieldPrilvlEnumLvl2 RegisterChprilvlFieldPrilvlEnumType = 0x2

	// RegisterChprilvlFieldPrilvlEnumLvl3 Channel Priority Level 3 (Highest Level)
	RegisterChprilvlFieldPrilvlEnumLvl3 RegisterChprilvlFieldPrilvlEnumType = 0x3

	RegisterChprilvlFieldPrilvlShift = 0
	RegisterChprilvlFieldPrilvlMask  = 0x3
)

// GetPrilvl Channel Priority Level
func (r *RegisterChprilvlType) GetPrilvl() RegisterChprilvlFieldPrilvlEnumType {
	return RegisterChprilvlFieldPrilvlEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterChprilvlFieldPrilvlMask) >> RegisterChprilvlFieldPrilvlShift)
}

// SetPrilvl Channel Priority Level
func (r *RegisterChprilvlType) SetPrilvl(value RegisterChprilvlFieldPrilvlEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterChprilvlFieldPrilvlMask)|(uint8(value)<<RegisterChprilvlFieldPrilvlShift))
}

// RegisterChevctrlType Channel n Event Control
type RegisterChevctrlType uint8

func (r *RegisterChevctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChevctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChevctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChevctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterChevctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterChevctrlFieldEvactEnumType uint8

const (
	// RegisterChevctrlFieldEvactEnumNoact No action
	RegisterChevctrlFieldEvactEnumNoact RegisterChevctrlFieldEvactEnumType = 0x0

	// RegisterChevctrlFieldEvactEnumTrig Transfer and periodic transfer trigger
	RegisterChevctrlFieldEvactEnumTrig RegisterChevctrlFieldEvactEnumType = 0x1

	// RegisterChevctrlFieldEvactEnumCtrig Conditional transfer trigger
	RegisterChevctrlFieldEvactEnumCtrig RegisterChevctrlFieldEvactEnumType = 0x2

	// RegisterChevctrlFieldEvactEnumCblock Conditional block transfer
	RegisterChevctrlFieldEvactEnumCblock RegisterChevctrlFieldEvactEnumType = 0x3

	// RegisterChevctrlFieldEvactEnumSuspend Channel suspend operation
	RegisterChevctrlFieldEvactEnumSuspend RegisterChevctrlFieldEvactEnumType = 0x4

	// RegisterChevctrlFieldEvactEnumResume Channel resume operation
	RegisterChevctrlFieldEvactEnumResume RegisterChevctrlFieldEvactEnumType = 0x5

	// RegisterChevctrlFieldEvactEnumSskip Skip next block suspend action
	RegisterChevctrlFieldEvactEnumSskip RegisterChevctrlFieldEvactEnumType = 0x6

	// RegisterChevctrlFieldEvactEnumIncpri Increase priority
	RegisterChevctrlFieldEvactEnumIncpri RegisterChevctrlFieldEvactEnumType = 0x7

	RegisterChevctrlFieldEvactShift = 0
	RegisterChevctrlFieldEvactMask  = 0x7
)

// GetEvact Channel Event Input Action
func (r *RegisterChevctrlType) GetEvact() RegisterChevctrlFieldEvactEnumType {
	return RegisterChevctrlFieldEvactEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterChevctrlFieldEvactMask) >> RegisterChevctrlFieldEvactShift)
}

// SetEvact Channel Event Input Action
func (r *RegisterChevctrlType) SetEvact(value RegisterChevctrlFieldEvactEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterChevctrlFieldEvactMask)|(uint8(value)<<RegisterChevctrlFieldEvactShift))
}

type RegisterChevctrlFieldEvomodeEnumType uint8

const (
	// RegisterChevctrlFieldEvomodeEnumDefault Block event output selection. Refer to BTCTRL.EVOSEL for available selections.
	RegisterChevctrlFieldEvomodeEnumDefault RegisterChevctrlFieldEvomodeEnumType = 0x0

	// RegisterChevctrlFieldEvomodeEnumTrigact Ongoing trigger action
	RegisterChevctrlFieldEvomodeEnumTrigact RegisterChevctrlFieldEvomodeEnumType = 0x1

	RegisterChevctrlFieldEvomodeShift = 4
	RegisterChevctrlFieldEvomodeMask  = 0x30
)

// GetEvomode Channel Event Output Mode
func (r *RegisterChevctrlType) GetEvomode() RegisterChevctrlFieldEvomodeEnumType {
	return RegisterChevctrlFieldEvomodeEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterChevctrlFieldEvomodeMask) >> RegisterChevctrlFieldEvomodeShift)
}

// SetEvomode Channel Event Output Mode
func (r *RegisterChevctrlType) SetEvomode(value RegisterChevctrlFieldEvomodeEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterChevctrlFieldEvomodeMask)|(uint8(value)<<RegisterChevctrlFieldEvomodeShift))
}

const (
	RegisterChevctrlFieldEvieShift = 6
	RegisterChevctrlFieldEvieMask  = 0x40
)

// GetEvie Channel Event Input Enable
func (r *RegisterChevctrlType) GetEvie() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChevctrlFieldEvieMask) != 0
}

// SetEvie Channel Event Input Enable
func (r *RegisterChevctrlType) SetEvie(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChevctrlFieldEvieMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChevctrlFieldEvieMask)
	}
}

const (
	RegisterChevctrlFieldEvoeShift = 7
	RegisterChevctrlFieldEvoeMask  = 0x80
)

// GetEvoe Channel Event Output Enable
func (r *RegisterChevctrlType) GetEvoe() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChevctrlFieldEvoeMask) != 0
}

// SetEvoe Channel Event Output Enable
func (r *RegisterChevctrlType) SetEvoe(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChevctrlFieldEvoeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChevctrlFieldEvoeMask)
	}
}

// RegisterChintenclrType Channel n Interrupt Enable Clear
type RegisterChintenclrType uint8

func (r *RegisterChintenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChintenclrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChintenclrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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

// SetTerr Channel Transfer Error Interrupt Enable
func (r *RegisterChintenclrType) SetTerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintenclrFieldTerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintenclrFieldTerrMask)
	}
}

const (
	RegisterChintenclrFieldTcmplShift = 1
	RegisterChintenclrFieldTcmplMask  = 0x2
)

// GetTcmpl Channel Transfer Complete Interrupt Enable
func (r *RegisterChintenclrType) GetTcmpl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldTcmplMask) != 0
}

// SetTcmpl Channel Transfer Complete Interrupt Enable
func (r *RegisterChintenclrType) SetTcmpl(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintenclrFieldTcmplMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintenclrFieldTcmplMask)
	}
}

const (
	RegisterChintenclrFieldSuspShift = 2
	RegisterChintenclrFieldSuspMask  = 0x4
)

// GetSusp Channel Suspend Interrupt Enable
func (r *RegisterChintenclrType) GetSusp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintenclrFieldSuspMask) != 0
}

// SetSusp Channel Suspend Interrupt Enable
func (r *RegisterChintenclrType) SetSusp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintenclrFieldSuspMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintenclrFieldSuspMask)
	}
}

// RegisterChintensetType Channel n Interrupt Enable Set
type RegisterChintensetType uint8

func (r *RegisterChintensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChintensetType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChintensetType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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
func (r *RegisterChintensetType) SetTerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintensetFieldTerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintensetFieldTerrMask)
	}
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
func (r *RegisterChintensetType) SetTcmpl(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintensetFieldTcmplMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintensetFieldTcmplMask)
	}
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
func (r *RegisterChintensetType) SetSusp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintensetFieldSuspMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintensetFieldSuspMask)
	}
}

// RegisterChintflagType Channel n Interrupt Flag Status and Clear
type RegisterChintflagType uint8

func (r *RegisterChintflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterChintflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterChintflagType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterChintflagType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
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

// SetTerr Channel Transfer Error
func (r *RegisterChintflagType) SetTerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintflagFieldTerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintflagFieldTerrMask)
	}
}

const (
	RegisterChintflagFieldTcmplShift = 1
	RegisterChintflagFieldTcmplMask  = 0x2
)

// GetTcmpl Channel Transfer Complete
func (r *RegisterChintflagType) GetTcmpl() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldTcmplMask) != 0
}

// SetTcmpl Channel Transfer Complete
func (r *RegisterChintflagType) SetTcmpl(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintflagFieldTcmplMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintflagFieldTcmplMask)
	}
}

const (
	RegisterChintflagFieldSuspShift = 2
	RegisterChintflagFieldSuspMask  = 0x4
)

// GetSusp Channel Suspend
func (r *RegisterChintflagType) GetSusp() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChintflagFieldSuspMask) != 0
}

// SetSusp Channel Suspend
func (r *RegisterChintflagType) SetSusp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChintflagFieldSuspMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChintflagFieldSuspMask)
	}
}

// RegisterChstatusType Channel n Status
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

// SetPend Channel Pending
func (r *RegisterChstatusType) SetPend(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChstatusFieldPendMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChstatusFieldPendMask)
	}
}

const (
	RegisterChstatusFieldBusyShift = 1
	RegisterChstatusFieldBusyMask  = 0x2
)

// GetBusy Channel Busy
func (r *RegisterChstatusType) GetBusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldBusyMask) != 0
}

// SetBusy Channel Busy
func (r *RegisterChstatusType) SetBusy(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChstatusFieldBusyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChstatusFieldBusyMask)
	}
}

const (
	RegisterChstatusFieldFerrShift = 2
	RegisterChstatusFieldFerrMask  = 0x4
)

// GetFerr Channel Fetch Error
func (r *RegisterChstatusType) GetFerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldFerrMask) != 0
}

// SetFerr Channel Fetch Error
func (r *RegisterChstatusType) SetFerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChstatusFieldFerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChstatusFieldFerrMask)
	}
}

const (
	RegisterChstatusFieldCrcerrShift = 3
	RegisterChstatusFieldCrcerrMask  = 0x8
)

// GetCrcerr Channel CRC Error
func (r *RegisterChstatusType) GetCrcerr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterChstatusFieldCrcerrMask) != 0
}

// SetCrcerr Channel CRC Error
func (r *RegisterChstatusType) SetCrcerr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterChstatusFieldCrcerrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterChstatusFieldCrcerrMask)
	}
}
