//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package sdhc

import (
	"unsafe"
	"volatile"
)

var (
	Sdhc0 = (*_sdhc)(unsafe.Pointer(uintptr(0x45000000)))
	Sdhc1 = (*_sdhc)(unsafe.Pointer(uintptr(0x46000000)))

	Instances = [2]*_sdhc{
		Sdhc0,
		Sdhc1,
	}
)

type _sdhc struct {
	Ssar    RegisterSsarType
	Bsr     RegisterBsrType
	Bcr     RegisterBcrType
	Arg1r   RegisterArg1rType
	Tmr     RegisterTmrType
	Cr      RegisterCrType
	Rr      [4]RegisterRrType
	Bdpr    RegisterBdprType
	Psr     RegisterPsrType
	Hc1r    RegisterHc1rType
	Pcr     RegisterPcrType
	Bgcr    RegisterBgcrType
	Wcr     RegisterWcrType
	Ccr     RegisterCcrType
	Tcr     RegisterTcrType
	Srr     RegisterSrrType
	Nistr   RegisterNistrType
	Eistr   RegisterEistrType
	Nister  RegisterNisterType
	Eister  RegisterEisterType
	Nisier  RegisterNisierType
	Eisier  RegisterEisierType
	Acesr   RegisterAcesrType
	Hc2r    RegisterHc2rType
	Ca0r    RegisterCa0rType
	Ca1r    RegisterCa1rType
	Mccar   RegisterMccarType
	_       [4]byte
	Feraces RegisterFeracesType
	Fereis  RegisterFereisType
	Aesr    RegisterAesrType
	_       [3]byte
	Asar    RegisterAsarType
	_       [4]byte
	Pvr     [8]RegisterPvrType
	_       [140]byte
	Sisr    RegisterSisrType
	Hcvr    RegisterHcvrType
	_       [260]byte
	Mc1r    RegisterMc1rType
	Mc2r    RegisterMc2rType
	_       [2]byte
	Acr     RegisterAcrType
	Cc2r    RegisterCc2rType
	_       [32]byte
	Cacr    RegisterCacrType
	Dbgr    RegisterDbgrType
}

// RegisterSsarType SDMA System Address / Argument 2
type RegisterSsarType uint32

func (r *RegisterSsarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsarFieldDefaultaddrShift = 0
	RegisterSsarFieldDefaultaddrMask  = 0xffffffff
)

// GetDefaultaddr SDMA System Address
func (r *RegisterSsarType) GetDefaultaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSsarFieldDefaultaddrMask) >> RegisterSsarFieldDefaultaddrShift)
}

// SetDefaultaddr SDMA System Address
func (r *RegisterSsarType) SetDefaultaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSsarFieldDefaultaddrMask)|(uint32(value)<<RegisterSsarFieldDefaultaddrShift))
}

const (
	RegisterSsarFieldCmd23arg2Shift = 0
	RegisterSsarFieldCmd23arg2Mask  = 0xffffffff
)

// GetCmd23arg2 Argument 2
func (r *RegisterSsarType) GetCmd23arg2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSsarFieldCmd23arg2Mask) >> RegisterSsarFieldCmd23arg2Shift)
}

// SetCmd23arg2 Argument 2
func (r *RegisterSsarType) SetCmd23arg2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSsarFieldCmd23arg2Mask)|(uint32(value)<<RegisterSsarFieldCmd23arg2Shift))
}

// RegisterBsrType Block Size
type RegisterBsrType uint16

func (r *RegisterBsrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBsrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBsrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBsrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBsrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBsrFieldBlocksizeShift = 0
	RegisterBsrFieldBlocksizeMask  = 0x3ff
)

// GetBlocksize Transfer Block Size
func (r *RegisterBsrType) GetBlocksize() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBsrFieldBlocksizeMask) >> RegisterBsrFieldBlocksizeShift)
}

// SetBlocksize Transfer Block Size
func (r *RegisterBsrType) SetBlocksize(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBsrFieldBlocksizeMask)|(uint16(value)<<RegisterBsrFieldBlocksizeShift))
}

type RegisterBsrFieldBoundaryEnumType uint8

const (
	// RegisterBsrFieldBoundaryEnumV_4k 4k bytes
	RegisterBsrFieldBoundaryEnumV_4k RegisterBsrFieldBoundaryEnumType = 0x0

	// RegisterBsrFieldBoundaryEnumV_8k 8k bytes
	RegisterBsrFieldBoundaryEnumV_8k RegisterBsrFieldBoundaryEnumType = 0x1

	// RegisterBsrFieldBoundaryEnumV_16k 16k bytes
	RegisterBsrFieldBoundaryEnumV_16k RegisterBsrFieldBoundaryEnumType = 0x2

	// RegisterBsrFieldBoundaryEnumV_32k 32k bytes
	RegisterBsrFieldBoundaryEnumV_32k RegisterBsrFieldBoundaryEnumType = 0x3

	// RegisterBsrFieldBoundaryEnumV_64k 64k bytes
	RegisterBsrFieldBoundaryEnumV_64k RegisterBsrFieldBoundaryEnumType = 0x4

	// RegisterBsrFieldBoundaryEnumV_128k 128k bytes
	RegisterBsrFieldBoundaryEnumV_128k RegisterBsrFieldBoundaryEnumType = 0x5

	// RegisterBsrFieldBoundaryEnumV_256k 256k bytes
	RegisterBsrFieldBoundaryEnumV_256k RegisterBsrFieldBoundaryEnumType = 0x6

	// RegisterBsrFieldBoundaryEnumV_512k 512k bytes
	RegisterBsrFieldBoundaryEnumV_512k RegisterBsrFieldBoundaryEnumType = 0x7

	RegisterBsrFieldBoundaryShift = 12
	RegisterBsrFieldBoundaryMask  = 0x7000
)

// GetBoundary SDMA Buffer Boundary
func (r *RegisterBsrType) GetBoundary() RegisterBsrFieldBoundaryEnumType {
	return RegisterBsrFieldBoundaryEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBsrFieldBoundaryMask) >> RegisterBsrFieldBoundaryShift)
}

// SetBoundary SDMA Buffer Boundary
func (r *RegisterBsrType) SetBoundary(value RegisterBsrFieldBoundaryEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBsrFieldBoundaryMask)|(uint16(value)<<RegisterBsrFieldBoundaryShift))
}

// RegisterBcrType Block Count
type RegisterBcrType uint16

func (r *RegisterBcrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBcrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBcrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBcrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBcrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBcrFieldBcntShift = 0
	RegisterBcrFieldBcntMask  = 0xffff
)

// GetBcnt Blocks Count for Current Transfer
func (r *RegisterBcrType) GetBcnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBcrFieldBcntMask) >> RegisterBcrFieldBcntShift)
}

// SetBcnt Blocks Count for Current Transfer
func (r *RegisterBcrType) SetBcnt(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBcrFieldBcntMask)|(uint16(value)<<RegisterBcrFieldBcntShift))
}

// RegisterArg1rType Argument 1
type RegisterArg1rType uint32

func (r *RegisterArg1rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArg1rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArg1rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArg1rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArg1rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterArg1rFieldArgShift = 0
	RegisterArg1rFieldArgMask  = 0xffffffff
)

// GetArg Argument 1
func (r *RegisterArg1rType) GetArg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterArg1rFieldArgMask) >> RegisterArg1rFieldArgShift)
}

// SetArg Argument 1
func (r *RegisterArg1rType) SetArg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArg1rFieldArgMask)|(uint32(value)<<RegisterArg1rFieldArgShift))
}

// RegisterTmrType Transfer Mode
type RegisterTmrType uint16

func (r *RegisterTmrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterTmrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterTmrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterTmrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterTmrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterTmrFieldDmaenEnumType bool

const (
	// RegisterTmrFieldDmaenEnumDisable No data transfer or Non DMA data transfer
	RegisterTmrFieldDmaenEnumDisable RegisterTmrFieldDmaenEnumType = false

	// RegisterTmrFieldDmaenEnumEnable DMA data transfer
	RegisterTmrFieldDmaenEnumEnable RegisterTmrFieldDmaenEnumType = true

	RegisterTmrFieldDmaenShift = 0
	RegisterTmrFieldDmaenMask  = 0x1
)

// GetDmaen DMA Enable
func (r *RegisterTmrType) GetDmaen() RegisterTmrFieldDmaenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTmrFieldDmaenMask) != 0
}

// SetDmaen DMA Enable
func (r *RegisterTmrType) SetDmaen(value RegisterTmrFieldDmaenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTmrFieldDmaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTmrFieldDmaenMask)
	}
}

type RegisterTmrFieldBcenEnumType bool

const (
	// RegisterTmrFieldBcenEnumDisable Disable
	RegisterTmrFieldBcenEnumDisable RegisterTmrFieldBcenEnumType = false

	// RegisterTmrFieldBcenEnumEnable Enable
	RegisterTmrFieldBcenEnumEnable RegisterTmrFieldBcenEnumType = true

	RegisterTmrFieldBcenShift = 1
	RegisterTmrFieldBcenMask  = 0x2
)

// GetBcen Block Count Enable
func (r *RegisterTmrType) GetBcen() RegisterTmrFieldBcenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTmrFieldBcenMask) != 0
}

// SetBcen Block Count Enable
func (r *RegisterTmrType) SetBcen(value RegisterTmrFieldBcenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTmrFieldBcenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTmrFieldBcenMask)
	}
}

type RegisterTmrFieldAcmdenEnumType uint8

const (
	// RegisterTmrFieldAcmdenEnumDisabled Auto Command Disabled
	RegisterTmrFieldAcmdenEnumDisabled RegisterTmrFieldAcmdenEnumType = 0x0

	// RegisterTmrFieldAcmdenEnumCmd12 Auto CMD12 Enable
	RegisterTmrFieldAcmdenEnumCmd12 RegisterTmrFieldAcmdenEnumType = 0x1

	// RegisterTmrFieldAcmdenEnumCmd23 Auto CMD23 Enable
	RegisterTmrFieldAcmdenEnumCmd23 RegisterTmrFieldAcmdenEnumType = 0x2

	RegisterTmrFieldAcmdenShift = 2
	RegisterTmrFieldAcmdenMask  = 0xc
)

// GetAcmden Auto Command Enable
func (r *RegisterTmrType) GetAcmden() RegisterTmrFieldAcmdenEnumType {
	return RegisterTmrFieldAcmdenEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterTmrFieldAcmdenMask) >> RegisterTmrFieldAcmdenShift)
}

// SetAcmden Auto Command Enable
func (r *RegisterTmrType) SetAcmden(value RegisterTmrFieldAcmdenEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterTmrFieldAcmdenMask)|(uint16(value)<<RegisterTmrFieldAcmdenShift))
}

type RegisterTmrFieldDtdselEnumType bool

const (
	// RegisterTmrFieldDtdselEnumWrite Write (Host to Card)
	RegisterTmrFieldDtdselEnumWrite RegisterTmrFieldDtdselEnumType = false

	// RegisterTmrFieldDtdselEnumRead Read (Card to Host)
	RegisterTmrFieldDtdselEnumRead RegisterTmrFieldDtdselEnumType = true

	RegisterTmrFieldDtdselShift = 4
	RegisterTmrFieldDtdselMask  = 0x10
)

// GetDtdsel Data Transfer Direction Selection
func (r *RegisterTmrType) GetDtdsel() RegisterTmrFieldDtdselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTmrFieldDtdselMask) != 0
}

// SetDtdsel Data Transfer Direction Selection
func (r *RegisterTmrType) SetDtdsel(value RegisterTmrFieldDtdselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTmrFieldDtdselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTmrFieldDtdselMask)
	}
}

type RegisterTmrFieldMsbselEnumType bool

const (
	// RegisterTmrFieldMsbselEnumSingle Single Block
	RegisterTmrFieldMsbselEnumSingle RegisterTmrFieldMsbselEnumType = false

	// RegisterTmrFieldMsbselEnumMultiple Multiple Block
	RegisterTmrFieldMsbselEnumMultiple RegisterTmrFieldMsbselEnumType = true

	RegisterTmrFieldMsbselShift = 5
	RegisterTmrFieldMsbselMask  = 0x20
)

// GetMsbsel Multi/Single Block Selection
func (r *RegisterTmrType) GetMsbsel() RegisterTmrFieldMsbselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTmrFieldMsbselMask) != 0
}

// SetMsbsel Multi/Single Block Selection
func (r *RegisterTmrType) SetMsbsel(value RegisterTmrFieldMsbselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTmrFieldMsbselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTmrFieldMsbselMask)
	}
}

// RegisterCrType Command
type RegisterCrType uint16

func (r *RegisterCrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCrFieldResptypEnumType uint8

const (
	// RegisterCrFieldResptypEnumNone No response
	RegisterCrFieldResptypEnumNone RegisterCrFieldResptypEnumType = 0x0

	// RegisterCrFieldResptypEnumV_136_bit 136-bit response
	RegisterCrFieldResptypEnumV_136_bit RegisterCrFieldResptypEnumType = 0x1

	// RegisterCrFieldResptypEnumV_48_bit 48-bit response
	RegisterCrFieldResptypEnumV_48_bit RegisterCrFieldResptypEnumType = 0x2

	// RegisterCrFieldResptypEnumV_48_bit_busy 48-bit response check busy after response
	RegisterCrFieldResptypEnumV_48_bit_busy RegisterCrFieldResptypEnumType = 0x3

	RegisterCrFieldResptypShift = 0
	RegisterCrFieldResptypMask  = 0x3
)

// GetResptyp Response Type
func (r *RegisterCrType) GetResptyp() RegisterCrFieldResptypEnumType {
	return RegisterCrFieldResptypEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldResptypMask) >> RegisterCrFieldResptypShift)
}

// SetResptyp Response Type
func (r *RegisterCrType) SetResptyp(value RegisterCrFieldResptypEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldResptypMask)|(uint16(value)<<RegisterCrFieldResptypShift))
}

type RegisterCrFieldCmdccenEnumType bool

const (
	// RegisterCrFieldCmdccenEnumDisable Disable
	RegisterCrFieldCmdccenEnumDisable RegisterCrFieldCmdccenEnumType = false

	// RegisterCrFieldCmdccenEnumEnable Enable
	RegisterCrFieldCmdccenEnumEnable RegisterCrFieldCmdccenEnumType = true

	RegisterCrFieldCmdccenShift = 3
	RegisterCrFieldCmdccenMask  = 0x8
)

// GetCmdccen Command CRC Check Enable
func (r *RegisterCrType) GetCmdccen() RegisterCrFieldCmdccenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldCmdccenMask) != 0
}

// SetCmdccen Command CRC Check Enable
func (r *RegisterCrType) SetCmdccen(value RegisterCrFieldCmdccenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCrFieldCmdccenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldCmdccenMask)
	}
}

type RegisterCrFieldCmdicenEnumType bool

const (
	// RegisterCrFieldCmdicenEnumDisable Disable
	RegisterCrFieldCmdicenEnumDisable RegisterCrFieldCmdicenEnumType = false

	// RegisterCrFieldCmdicenEnumEnable Enable
	RegisterCrFieldCmdicenEnumEnable RegisterCrFieldCmdicenEnumType = true

	RegisterCrFieldCmdicenShift = 4
	RegisterCrFieldCmdicenMask  = 0x10
)

// GetCmdicen Command Index Check Enable
func (r *RegisterCrType) GetCmdicen() RegisterCrFieldCmdicenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldCmdicenMask) != 0
}

// SetCmdicen Command Index Check Enable
func (r *RegisterCrType) SetCmdicen(value RegisterCrFieldCmdicenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCrFieldCmdicenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldCmdicenMask)
	}
}

type RegisterCrFieldDpselEnumType bool

const (
	// RegisterCrFieldDpselEnumNo_data No Data Present
	RegisterCrFieldDpselEnumNo_data RegisterCrFieldDpselEnumType = false

	// RegisterCrFieldDpselEnumData Data Present
	RegisterCrFieldDpselEnumData RegisterCrFieldDpselEnumType = true

	RegisterCrFieldDpselShift = 5
	RegisterCrFieldDpselMask  = 0x20
)

// GetDpsel Data Present Select
func (r *RegisterCrType) GetDpsel() RegisterCrFieldDpselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldDpselMask) != 0
}

// SetDpsel Data Present Select
func (r *RegisterCrType) SetDpsel(value RegisterCrFieldDpselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCrFieldDpselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldDpselMask)
	}
}

type RegisterCrFieldCmdtypEnumType uint8

const (
	// RegisterCrFieldCmdtypEnumNormal Other commands
	RegisterCrFieldCmdtypEnumNormal RegisterCrFieldCmdtypEnumType = 0x0

	// RegisterCrFieldCmdtypEnumSuspend CMD52 for writing Bus Suspend in CCCR
	RegisterCrFieldCmdtypEnumSuspend RegisterCrFieldCmdtypEnumType = 0x1

	// RegisterCrFieldCmdtypEnumResume CMD52 for writing Function Select in CCCR
	RegisterCrFieldCmdtypEnumResume RegisterCrFieldCmdtypEnumType = 0x2

	// RegisterCrFieldCmdtypEnumAbort CMD12, CMD52 for writing I/O Abort in CCCR
	RegisterCrFieldCmdtypEnumAbort RegisterCrFieldCmdtypEnumType = 0x3

	RegisterCrFieldCmdtypShift = 6
	RegisterCrFieldCmdtypMask  = 0xc0
)

// GetCmdtyp Command Type
func (r *RegisterCrType) GetCmdtyp() RegisterCrFieldCmdtypEnumType {
	return RegisterCrFieldCmdtypEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldCmdtypMask) >> RegisterCrFieldCmdtypShift)
}

// SetCmdtyp Command Type
func (r *RegisterCrType) SetCmdtyp(value RegisterCrFieldCmdtypEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldCmdtypMask)|(uint16(value)<<RegisterCrFieldCmdtypShift))
}

const (
	RegisterCrFieldCmdidxShift = 8
	RegisterCrFieldCmdidxMask  = 0x3f00
)

// GetCmdidx Command Index
func (r *RegisterCrType) GetCmdidx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCrFieldCmdidxMask) >> RegisterCrFieldCmdidxShift)
}

// SetCmdidx Command Index
func (r *RegisterCrType) SetCmdidx(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCrFieldCmdidxMask)|(uint16(value)<<RegisterCrFieldCmdidxShift))
}

// RegisterRrType Response
type RegisterRrType uint32

func (r *RegisterRrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRrFieldCmdrespShift = 0
	RegisterRrFieldCmdrespMask  = 0xffffffff
)

// GetCmdresp Command Response
func (r *RegisterRrType) GetCmdresp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRrFieldCmdrespMask) >> RegisterRrFieldCmdrespShift)
}

// RegisterBdprType Buffer Data Port
type RegisterBdprType uint32

func (r *RegisterBdprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBdprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBdprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBdprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBdprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBdprFieldBufdataShift = 0
	RegisterBdprFieldBufdataMask  = 0xffffffff
)

// GetBufdata Buffer Data
func (r *RegisterBdprType) GetBufdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBdprFieldBufdataMask) >> RegisterBdprFieldBufdataShift)
}

// SetBufdata Buffer Data
func (r *RegisterBdprType) SetBufdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBdprFieldBufdataMask)|(uint32(value)<<RegisterBdprFieldBufdataShift))
}

// RegisterPsrType Present State
type RegisterPsrType uint32

func (r *RegisterPsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsrFieldCmdinhcEnumType bool

const (
	// RegisterPsrFieldCmdinhcEnumCan Can issue command using only CMD line
	RegisterPsrFieldCmdinhcEnumCan RegisterPsrFieldCmdinhcEnumType = false

	// RegisterPsrFieldCmdinhcEnumCannot Cannot issue command
	RegisterPsrFieldCmdinhcEnumCannot RegisterPsrFieldCmdinhcEnumType = true

	RegisterPsrFieldCmdinhcShift = 0
	RegisterPsrFieldCmdinhcMask  = 0x1
)

// GetCmdinhc Command Inhibit (CMD)
func (r *RegisterPsrType) GetCmdinhc() RegisterPsrFieldCmdinhcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCmdinhcMask) != 0
}

type RegisterPsrFieldCmdinhdEnumType bool

const (
	// RegisterPsrFieldCmdinhdEnumCan Can issue command which uses the DAT line
	RegisterPsrFieldCmdinhdEnumCan RegisterPsrFieldCmdinhdEnumType = false

	// RegisterPsrFieldCmdinhdEnumCannot Cannot issue command which uses the DAT line
	RegisterPsrFieldCmdinhdEnumCannot RegisterPsrFieldCmdinhdEnumType = true

	RegisterPsrFieldCmdinhdShift = 1
	RegisterPsrFieldCmdinhdMask  = 0x2
)

// GetCmdinhd Command Inhibit (DAT)
func (r *RegisterPsrType) GetCmdinhd() RegisterPsrFieldCmdinhdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCmdinhdMask) != 0
}

type RegisterPsrFieldDlactEnumType bool

const (
	// RegisterPsrFieldDlactEnumInactive DAT Line Inactive
	RegisterPsrFieldDlactEnumInactive RegisterPsrFieldDlactEnumType = false

	// RegisterPsrFieldDlactEnumActive DAT Line Active
	RegisterPsrFieldDlactEnumActive RegisterPsrFieldDlactEnumType = true

	RegisterPsrFieldDlactShift = 2
	RegisterPsrFieldDlactMask  = 0x4
)

// GetDlact DAT Line Active
func (r *RegisterPsrType) GetDlact() RegisterPsrFieldDlactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldDlactMask) != 0
}

type RegisterPsrFieldRtreqEnumType bool

const (
	// RegisterPsrFieldRtreqEnumOk Fixed or well-tuned sampling clock
	RegisterPsrFieldRtreqEnumOk RegisterPsrFieldRtreqEnumType = false

	// RegisterPsrFieldRtreqEnumRequired Sampling clock needs re-tuning
	RegisterPsrFieldRtreqEnumRequired RegisterPsrFieldRtreqEnumType = true

	RegisterPsrFieldRtreqShift = 3
	RegisterPsrFieldRtreqMask  = 0x8
)

// GetRtreq Re-Tuning Request
func (r *RegisterPsrType) GetRtreq() RegisterPsrFieldRtreqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldRtreqMask) != 0
}

type RegisterPsrFieldWtactEnumType bool

const (
	// RegisterPsrFieldWtactEnumNo No valid data
	RegisterPsrFieldWtactEnumNo RegisterPsrFieldWtactEnumType = false

	// RegisterPsrFieldWtactEnumYes Transferring data
	RegisterPsrFieldWtactEnumYes RegisterPsrFieldWtactEnumType = true

	RegisterPsrFieldWtactShift = 8
	RegisterPsrFieldWtactMask  = 0x100
)

// GetWtact Write Transfer Active
func (r *RegisterPsrType) GetWtact() RegisterPsrFieldWtactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldWtactMask) != 0
}

type RegisterPsrFieldRtactEnumType bool

const (
	// RegisterPsrFieldRtactEnumNo No valid data
	RegisterPsrFieldRtactEnumNo RegisterPsrFieldRtactEnumType = false

	// RegisterPsrFieldRtactEnumYes Transferring data
	RegisterPsrFieldRtactEnumYes RegisterPsrFieldRtactEnumType = true

	RegisterPsrFieldRtactShift = 9
	RegisterPsrFieldRtactMask  = 0x200
)

// GetRtact Read Transfer Active
func (r *RegisterPsrType) GetRtact() RegisterPsrFieldRtactEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldRtactMask) != 0
}

type RegisterPsrFieldBufwrenEnumType bool

const (
	// RegisterPsrFieldBufwrenEnumDisable Write disable
	RegisterPsrFieldBufwrenEnumDisable RegisterPsrFieldBufwrenEnumType = false

	// RegisterPsrFieldBufwrenEnumEnable Write enable
	RegisterPsrFieldBufwrenEnumEnable RegisterPsrFieldBufwrenEnumType = true

	RegisterPsrFieldBufwrenShift = 10
	RegisterPsrFieldBufwrenMask  = 0x400
)

// GetBufwren Buffer Write Enable
func (r *RegisterPsrType) GetBufwren() RegisterPsrFieldBufwrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldBufwrenMask) != 0
}

type RegisterPsrFieldBufrdenEnumType bool

const (
	// RegisterPsrFieldBufrdenEnumDisable Read disable
	RegisterPsrFieldBufrdenEnumDisable RegisterPsrFieldBufrdenEnumType = false

	// RegisterPsrFieldBufrdenEnumEnable Read enable
	RegisterPsrFieldBufrdenEnumEnable RegisterPsrFieldBufrdenEnumType = true

	RegisterPsrFieldBufrdenShift = 11
	RegisterPsrFieldBufrdenMask  = 0x800
)

// GetBufrden Buffer Read Enable
func (r *RegisterPsrType) GetBufrden() RegisterPsrFieldBufrdenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldBufrdenMask) != 0
}

type RegisterPsrFieldCardinsEnumType bool

const (
	// RegisterPsrFieldCardinsEnumNo Reset or Debouncing or No Card
	RegisterPsrFieldCardinsEnumNo RegisterPsrFieldCardinsEnumType = false

	// RegisterPsrFieldCardinsEnumYes Card inserted
	RegisterPsrFieldCardinsEnumYes RegisterPsrFieldCardinsEnumType = true

	RegisterPsrFieldCardinsShift = 16
	RegisterPsrFieldCardinsMask  = 0x10000
)

// GetCardins Card Inserted
func (r *RegisterPsrType) GetCardins() RegisterPsrFieldCardinsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCardinsMask) != 0
}

type RegisterPsrFieldCardssEnumType bool

const (
	// RegisterPsrFieldCardssEnumNo Reset or Debouncing
	RegisterPsrFieldCardssEnumNo RegisterPsrFieldCardssEnumType = false

	// RegisterPsrFieldCardssEnumYes No Card or Insered
	RegisterPsrFieldCardssEnumYes RegisterPsrFieldCardssEnumType = true

	RegisterPsrFieldCardssShift = 17
	RegisterPsrFieldCardssMask  = 0x20000
)

// GetCardss Card State Stable
func (r *RegisterPsrType) GetCardss() RegisterPsrFieldCardssEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCardssMask) != 0
}

type RegisterPsrFieldCarddplEnumType bool

const (
	// RegisterPsrFieldCarddplEnumNo No card present (SDCD#=1)
	RegisterPsrFieldCarddplEnumNo RegisterPsrFieldCarddplEnumType = false

	// RegisterPsrFieldCarddplEnumYes Card present (SDCD#=0)
	RegisterPsrFieldCarddplEnumYes RegisterPsrFieldCarddplEnumType = true

	RegisterPsrFieldCarddplShift = 18
	RegisterPsrFieldCarddplMask  = 0x40000
)

// GetCarddpl Card Detect Pin Level
func (r *RegisterPsrType) GetCarddpl() RegisterPsrFieldCarddplEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCarddplMask) != 0
}

type RegisterPsrFieldWrpplEnumType bool

const (
	// RegisterPsrFieldWrpplEnumProtected Write protected (SDWP#=0)
	RegisterPsrFieldWrpplEnumProtected RegisterPsrFieldWrpplEnumType = false

	// RegisterPsrFieldWrpplEnumEnabled Write enabled (SDWP#=1)
	RegisterPsrFieldWrpplEnumEnabled RegisterPsrFieldWrpplEnumType = true

	RegisterPsrFieldWrpplShift = 19
	RegisterPsrFieldWrpplMask  = 0x80000
)

// GetWrppl Write Protect Pin Level
func (r *RegisterPsrType) GetWrppl() RegisterPsrFieldWrpplEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldWrpplMask) != 0
}

const (
	RegisterPsrFieldDatllShift = 20
	RegisterPsrFieldDatllMask  = 0xf00000
)

// GetDatll DAT[3:0] Line Level
func (r *RegisterPsrType) GetDatll() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldDatllMask) >> RegisterPsrFieldDatllShift)
}

const (
	RegisterPsrFieldCmdllShift = 24
	RegisterPsrFieldCmdllMask  = 0x1000000
)

// GetCmdll CMD Line Level
func (r *RegisterPsrType) GetCmdll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsrFieldCmdllMask) != 0
}

// RegisterHc1rType Host Control 1
type RegisterHc1rType uint8

func (r *RegisterHc1rType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterHc1rType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterHc1rType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterHc1rType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterHc1rType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterHc1rFieldDefault_ledctrlEnumType bool

const (
	// RegisterHc1rFieldDefaultledctrlEnumOff LED off
	RegisterHc1rFieldDefaultledctrlEnumOff RegisterHc1rFieldDefault_ledctrlEnumType = false

	// RegisterHc1rFieldDefaultledctrlEnumOn LED on
	RegisterHc1rFieldDefaultledctrlEnumOn RegisterHc1rFieldDefault_ledctrlEnumType = true

	RegisterHc1rFieldDefaultledctrlShift = 0
	RegisterHc1rFieldDefaultledctrlMask  = 0x1
)

// GetDefaultledctrl LED Control
func (r *RegisterHc1rType) GetDefaultledctrl() RegisterHc1rFieldDefault_ledctrlEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldDefaultledctrlMask) != 0
}

// SetDefaultledctrl LED Control
func (r *RegisterHc1rType) SetDefaultledctrl(value RegisterHc1rFieldDefault_ledctrlEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterHc1rFieldDefaultledctrlMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldDefaultledctrlMask)
	}
}

type RegisterHc1rFieldDwEnumType bool

const (
	// RegisterHc1rFieldDwEnumV_1bit 1-bit mode
	RegisterHc1rFieldDwEnumV_1bit RegisterHc1rFieldDwEnumType = false

	// RegisterHc1rFieldDwEnumV_4bit 4-bit mode
	RegisterHc1rFieldDwEnumV_4bit RegisterHc1rFieldDwEnumType = true

	RegisterHc1rFieldDwShift = 1
	RegisterHc1rFieldDwMask  = 0x2
)

// GetDw Data Width
func (r *RegisterHc1rType) GetDw() RegisterHc1rFieldDwEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldDwMask) != 0
}

// SetDw Data Width
func (r *RegisterHc1rType) SetDw(value RegisterHc1rFieldDwEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterHc1rFieldDwMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldDwMask)
	}
}

type RegisterHc1rFieldHsenEnumType bool

const (
	// RegisterHc1rFieldHsenEnumNormal Normal Speed mode
	RegisterHc1rFieldHsenEnumNormal RegisterHc1rFieldHsenEnumType = false

	// RegisterHc1rFieldHsenEnumHigh High Speed mode
	RegisterHc1rFieldHsenEnumHigh RegisterHc1rFieldHsenEnumType = true

	RegisterHc1rFieldHsenShift = 2
	RegisterHc1rFieldHsenMask  = 0x4
)

// GetHsen High Speed Enable
func (r *RegisterHc1rType) GetHsen() RegisterHc1rFieldHsenEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldHsenMask) != 0
}

// SetHsen High Speed Enable
func (r *RegisterHc1rType) SetHsen(value RegisterHc1rFieldHsenEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterHc1rFieldHsenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldHsenMask)
	}
}

type RegisterHc1rFieldDmaselEnumType uint8

const (
	// RegisterHc1rFieldDmaselEnumSdma SDMA is selected
	RegisterHc1rFieldDmaselEnumSdma RegisterHc1rFieldDmaselEnumType = 0x0

	// RegisterHc1rFieldDmaselEnumV_32bit 32-bit Address ADMA2 is selected
	RegisterHc1rFieldDmaselEnumV_32bit RegisterHc1rFieldDmaselEnumType = 0x2

	RegisterHc1rFieldDmaselShift = 3
	RegisterHc1rFieldDmaselMask  = 0x18
)

// GetDmasel DMA Select
func (r *RegisterHc1rType) GetDmasel() RegisterHc1rFieldDmaselEnumType {
	return RegisterHc1rFieldDmaselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldDmaselMask) >> RegisterHc1rFieldDmaselShift)
}

// SetDmasel DMA Select
func (r *RegisterHc1rType) SetDmasel(value RegisterHc1rFieldDmaselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldDmaselMask)|(uint8(value)<<RegisterHc1rFieldDmaselShift))
}

type RegisterHc1rFieldDefault_carddtlEnumType bool

const (
	// RegisterHc1rFieldDefaultcarddtlEnumNo No Card
	RegisterHc1rFieldDefaultcarddtlEnumNo RegisterHc1rFieldDefault_carddtlEnumType = false

	// RegisterHc1rFieldDefaultcarddtlEnumYes Card Inserted
	RegisterHc1rFieldDefaultcarddtlEnumYes RegisterHc1rFieldDefault_carddtlEnumType = true

	RegisterHc1rFieldDefaultcarddtlShift = 6
	RegisterHc1rFieldDefaultcarddtlMask  = 0x40
)

// GetDefaultcarddtl Card Detect Test Level
func (r *RegisterHc1rType) GetDefaultcarddtl() RegisterHc1rFieldDefault_carddtlEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldDefaultcarddtlMask) != 0
}

// SetDefaultcarddtl Card Detect Test Level
func (r *RegisterHc1rType) SetDefaultcarddtl(value RegisterHc1rFieldDefault_carddtlEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterHc1rFieldDefaultcarddtlMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldDefaultcarddtlMask)
	}
}

type RegisterHc1rFieldDefault_carddselEnumType bool

const (
	// RegisterHc1rFieldDefaultcarddselEnumNormal SDCD# is selected (for normal use)
	RegisterHc1rFieldDefaultcarddselEnumNormal RegisterHc1rFieldDefault_carddselEnumType = false

	// RegisterHc1rFieldDefaultcarddselEnumTest The Card Select Test Level is selected (for test purpose)
	RegisterHc1rFieldDefaultcarddselEnumTest RegisterHc1rFieldDefault_carddselEnumType = true

	RegisterHc1rFieldDefaultcarddselShift = 7
	RegisterHc1rFieldDefaultcarddselMask  = 0x80
)

// GetDefaultcarddsel Card Detect Signal Selection
func (r *RegisterHc1rType) GetDefaultcarddsel() RegisterHc1rFieldDefault_carddselEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterHc1rFieldDefaultcarddselMask) != 0
}

// SetDefaultcarddsel Card Detect Signal Selection
func (r *RegisterHc1rType) SetDefaultcarddsel(value RegisterHc1rFieldDefault_carddselEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterHc1rFieldDefaultcarddselMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterHc1rFieldDefaultcarddselMask)
	}
}

// RegisterPcrType Power Control
type RegisterPcrType uint8

func (r *RegisterPcrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPcrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPcrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPcrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPcrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterPcrFieldSdbpwrEnumType bool

const (
	// RegisterPcrFieldSdbpwrEnumOff Power off
	RegisterPcrFieldSdbpwrEnumOff RegisterPcrFieldSdbpwrEnumType = false

	// RegisterPcrFieldSdbpwrEnumOn Power on
	RegisterPcrFieldSdbpwrEnumOn RegisterPcrFieldSdbpwrEnumType = true

	RegisterPcrFieldSdbpwrShift = 0
	RegisterPcrFieldSdbpwrMask  = 0x1
)

// GetSdbpwr SD Bus Power
func (r *RegisterPcrType) GetSdbpwr() RegisterPcrFieldSdbpwrEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPcrFieldSdbpwrMask) != 0
}

// SetSdbpwr SD Bus Power
func (r *RegisterPcrType) SetSdbpwr(value RegisterPcrFieldSdbpwrEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPcrFieldSdbpwrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPcrFieldSdbpwrMask)
	}
}

type RegisterPcrFieldSdbvselEnumType uint8

const (
	// RegisterPcrFieldSdbvselEnumV_1v8 1.8V (Typ.)
	RegisterPcrFieldSdbvselEnumV_1v8 RegisterPcrFieldSdbvselEnumType = 0x5

	// RegisterPcrFieldSdbvselEnumV_3v0 3.0V (Typ.)
	RegisterPcrFieldSdbvselEnumV_3v0 RegisterPcrFieldSdbvselEnumType = 0x6

	// RegisterPcrFieldSdbvselEnumV_3v3 3.3V (Typ.)
	RegisterPcrFieldSdbvselEnumV_3v3 RegisterPcrFieldSdbvselEnumType = 0x7

	RegisterPcrFieldSdbvselShift = 1
	RegisterPcrFieldSdbvselMask  = 0xe
)

// GetSdbvsel SD Bus Voltage Select
func (r *RegisterPcrType) GetSdbvsel() RegisterPcrFieldSdbvselEnumType {
	return RegisterPcrFieldSdbvselEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterPcrFieldSdbvselMask) >> RegisterPcrFieldSdbvselShift)
}

// SetSdbvsel SD Bus Voltage Select
func (r *RegisterPcrType) SetSdbvsel(value RegisterPcrFieldSdbvselEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPcrFieldSdbvselMask)|(uint8(value)<<RegisterPcrFieldSdbvselShift))
}

// RegisterBgcrType Block Gap Control
type RegisterBgcrType uint8

func (r *RegisterBgcrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterBgcrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterBgcrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterBgcrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterBgcrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterBgcrFieldStpbgrEnumType bool

const (
	// RegisterBgcrFieldStpbgrEnumTransfer Transfer
	RegisterBgcrFieldStpbgrEnumTransfer RegisterBgcrFieldStpbgrEnumType = false

	// RegisterBgcrFieldStpbgrEnumStop Stop
	RegisterBgcrFieldStpbgrEnumStop RegisterBgcrFieldStpbgrEnumType = true

	RegisterBgcrFieldStpbgrShift = 0
	RegisterBgcrFieldStpbgrMask  = 0x1
)

// GetStpbgr Stop at Block Gap Request
func (r *RegisterBgcrType) GetStpbgr() RegisterBgcrFieldStpbgrEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBgcrFieldStpbgrMask) != 0
}

// SetStpbgr Stop at Block Gap Request
func (r *RegisterBgcrType) SetStpbgr(value RegisterBgcrFieldStpbgrEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterBgcrFieldStpbgrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterBgcrFieldStpbgrMask)
	}
}

type RegisterBgcrFieldContrEnumType bool

const (
	// RegisterBgcrFieldContrEnumGo_on Not affected
	RegisterBgcrFieldContrEnumGo_on RegisterBgcrFieldContrEnumType = false

	// RegisterBgcrFieldContrEnumRestart Restart
	RegisterBgcrFieldContrEnumRestart RegisterBgcrFieldContrEnumType = true

	RegisterBgcrFieldContrShift = 1
	RegisterBgcrFieldContrMask  = 0x2
)

// GetContr Continue Request
func (r *RegisterBgcrType) GetContr() RegisterBgcrFieldContrEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBgcrFieldContrMask) != 0
}

// SetContr Continue Request
func (r *RegisterBgcrType) SetContr(value RegisterBgcrFieldContrEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterBgcrFieldContrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterBgcrFieldContrMask)
	}
}

type RegisterBgcrFieldDefault_rwctrlEnumType bool

const (
	// RegisterBgcrFieldDefaultrwctrlEnumDisable Disable Read Wait Control
	RegisterBgcrFieldDefaultrwctrlEnumDisable RegisterBgcrFieldDefault_rwctrlEnumType = false

	// RegisterBgcrFieldDefaultrwctrlEnumEnable Enable Read Wait Control
	RegisterBgcrFieldDefaultrwctrlEnumEnable RegisterBgcrFieldDefault_rwctrlEnumType = true

	RegisterBgcrFieldDefaultrwctrlShift = 2
	RegisterBgcrFieldDefaultrwctrlMask  = 0x4
)

// GetDefaultrwctrl Read Wait Control
func (r *RegisterBgcrType) GetDefaultrwctrl() RegisterBgcrFieldDefault_rwctrlEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBgcrFieldDefaultrwctrlMask) != 0
}

// SetDefaultrwctrl Read Wait Control
func (r *RegisterBgcrType) SetDefaultrwctrl(value RegisterBgcrFieldDefault_rwctrlEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterBgcrFieldDefaultrwctrlMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterBgcrFieldDefaultrwctrlMask)
	}
}

type RegisterBgcrFieldDefault_intbgEnumType bool

const (
	// RegisterBgcrFieldDefaultintbgEnumDisabled Disabled
	RegisterBgcrFieldDefaultintbgEnumDisabled RegisterBgcrFieldDefault_intbgEnumType = false

	// RegisterBgcrFieldDefaultintbgEnumEnabled Enabled
	RegisterBgcrFieldDefaultintbgEnumEnabled RegisterBgcrFieldDefault_intbgEnumType = true

	RegisterBgcrFieldDefaultintbgShift = 3
	RegisterBgcrFieldDefaultintbgMask  = 0x8
)

// GetDefaultintbg Interrupt at Block Gap
func (r *RegisterBgcrType) GetDefaultintbg() RegisterBgcrFieldDefault_intbgEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterBgcrFieldDefaultintbgMask) != 0
}

// SetDefaultintbg Interrupt at Block Gap
func (r *RegisterBgcrType) SetDefaultintbg(value RegisterBgcrFieldDefault_intbgEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterBgcrFieldDefaultintbgMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterBgcrFieldDefaultintbgMask)
	}
}

// RegisterWcrType Wakeup Control
type RegisterWcrType uint8

func (r *RegisterWcrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterWcrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterWcrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterWcrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterWcrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterWcrFieldWkencintEnumType bool

const (
	// RegisterWcrFieldWkencintEnumDisable Disable
	RegisterWcrFieldWkencintEnumDisable RegisterWcrFieldWkencintEnumType = false

	// RegisterWcrFieldWkencintEnumEnable Enable
	RegisterWcrFieldWkencintEnumEnable RegisterWcrFieldWkencintEnumType = true

	RegisterWcrFieldWkencintShift = 0
	RegisterWcrFieldWkencintMask  = 0x1
)

// GetWkencint Wakeup Event Enable on Card Interrupt
func (r *RegisterWcrType) GetWkencint() RegisterWcrFieldWkencintEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterWcrFieldWkencintMask) != 0
}

// SetWkencint Wakeup Event Enable on Card Interrupt
func (r *RegisterWcrType) SetWkencint(value RegisterWcrFieldWkencintEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterWcrFieldWkencintMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterWcrFieldWkencintMask)
	}
}

type RegisterWcrFieldWkencinsEnumType bool

const (
	// RegisterWcrFieldWkencinsEnumDisable Disable
	RegisterWcrFieldWkencinsEnumDisable RegisterWcrFieldWkencinsEnumType = false

	// RegisterWcrFieldWkencinsEnumEnable Enable
	RegisterWcrFieldWkencinsEnumEnable RegisterWcrFieldWkencinsEnumType = true

	RegisterWcrFieldWkencinsShift = 1
	RegisterWcrFieldWkencinsMask  = 0x2
)

// GetWkencins Wakeup Event Enable on Card Insertion
func (r *RegisterWcrType) GetWkencins() RegisterWcrFieldWkencinsEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterWcrFieldWkencinsMask) != 0
}

// SetWkencins Wakeup Event Enable on Card Insertion
func (r *RegisterWcrType) SetWkencins(value RegisterWcrFieldWkencinsEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterWcrFieldWkencinsMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterWcrFieldWkencinsMask)
	}
}

type RegisterWcrFieldWkencremEnumType bool

const (
	// RegisterWcrFieldWkencremEnumDisable Disable
	RegisterWcrFieldWkencremEnumDisable RegisterWcrFieldWkencremEnumType = false

	// RegisterWcrFieldWkencremEnumEnable Enable
	RegisterWcrFieldWkencremEnumEnable RegisterWcrFieldWkencremEnumType = true

	RegisterWcrFieldWkencremShift = 2
	RegisterWcrFieldWkencremMask  = 0x4
)

// GetWkencrem Wakeup Event Enable on Card Removal
func (r *RegisterWcrType) GetWkencrem() RegisterWcrFieldWkencremEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterWcrFieldWkencremMask) != 0
}

// SetWkencrem Wakeup Event Enable on Card Removal
func (r *RegisterWcrType) SetWkencrem(value RegisterWcrFieldWkencremEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterWcrFieldWkencremMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterWcrFieldWkencremMask)
	}
}

// RegisterCcrType Clock Control
type RegisterCcrType uint16

func (r *RegisterCcrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCcrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterCcrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterCcrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterCcrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCcrFieldIntclkenEnumType bool

const (
	// RegisterCcrFieldIntclkenEnumOff Stop
	RegisterCcrFieldIntclkenEnumOff RegisterCcrFieldIntclkenEnumType = false

	// RegisterCcrFieldIntclkenEnumOn Oscillate
	RegisterCcrFieldIntclkenEnumOn RegisterCcrFieldIntclkenEnumType = true

	RegisterCcrFieldIntclkenShift = 0
	RegisterCcrFieldIntclkenMask  = 0x1
)

// GetIntclken Internal Clock Enable
func (r *RegisterCcrType) GetIntclken() RegisterCcrFieldIntclkenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldIntclkenMask) != 0
}

// SetIntclken Internal Clock Enable
func (r *RegisterCcrType) SetIntclken(value RegisterCcrFieldIntclkenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCcrFieldIntclkenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldIntclkenMask)
	}
}

type RegisterCcrFieldIntclksEnumType bool

const (
	// RegisterCcrFieldIntclksEnumNot_ready Not Ready
	RegisterCcrFieldIntclksEnumNot_ready RegisterCcrFieldIntclksEnumType = false

	// RegisterCcrFieldIntclksEnumReady Ready
	RegisterCcrFieldIntclksEnumReady RegisterCcrFieldIntclksEnumType = true

	RegisterCcrFieldIntclksShift = 1
	RegisterCcrFieldIntclksMask  = 0x2
)

// GetIntclks Internal Clock Stable
func (r *RegisterCcrType) GetIntclks() RegisterCcrFieldIntclksEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldIntclksMask) != 0
}

// SetIntclks Internal Clock Stable
func (r *RegisterCcrType) SetIntclks(value RegisterCcrFieldIntclksEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCcrFieldIntclksMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldIntclksMask)
	}
}

type RegisterCcrFieldSdclkenEnumType bool

const (
	// RegisterCcrFieldSdclkenEnumDisable Disable
	RegisterCcrFieldSdclkenEnumDisable RegisterCcrFieldSdclkenEnumType = false

	// RegisterCcrFieldSdclkenEnumEnable Enable
	RegisterCcrFieldSdclkenEnumEnable RegisterCcrFieldSdclkenEnumType = true

	RegisterCcrFieldSdclkenShift = 2
	RegisterCcrFieldSdclkenMask  = 0x4
)

// GetSdclken SD Clock Enable
func (r *RegisterCcrType) GetSdclken() RegisterCcrFieldSdclkenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldSdclkenMask) != 0
}

// SetSdclken SD Clock Enable
func (r *RegisterCcrType) SetSdclken(value RegisterCcrFieldSdclkenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCcrFieldSdclkenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldSdclkenMask)
	}
}

type RegisterCcrFieldClkgselEnumType bool

const (
	// RegisterCcrFieldClkgselEnumDiv Divided Clock Mode
	RegisterCcrFieldClkgselEnumDiv RegisterCcrFieldClkgselEnumType = false

	// RegisterCcrFieldClkgselEnumProg Programmable Clock Mode
	RegisterCcrFieldClkgselEnumProg RegisterCcrFieldClkgselEnumType = true

	RegisterCcrFieldClkgselShift = 5
	RegisterCcrFieldClkgselMask  = 0x20
)

// GetClkgsel Clock Generator Select
func (r *RegisterCcrType) GetClkgsel() RegisterCcrFieldClkgselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldClkgselMask) != 0
}

// SetClkgsel Clock Generator Select
func (r *RegisterCcrType) SetClkgsel(value RegisterCcrFieldClkgselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCcrFieldClkgselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldClkgselMask)
	}
}

const (
	RegisterCcrFieldUsdclkfselShift = 6
	RegisterCcrFieldUsdclkfselMask  = 0xc0
)

// GetUsdclkfsel Upper Bits of SDCLK Frequency Select
func (r *RegisterCcrType) GetUsdclkfsel() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldUsdclkfselMask) >> RegisterCcrFieldUsdclkfselShift)
}

// SetUsdclkfsel Upper Bits of SDCLK Frequency Select
func (r *RegisterCcrType) SetUsdclkfsel(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldUsdclkfselMask)|(uint16(value)<<RegisterCcrFieldUsdclkfselShift))
}

const (
	RegisterCcrFieldSdclkfselShift = 8
	RegisterCcrFieldSdclkfselMask  = 0xff00
)

// GetSdclkfsel SDCLK Frequency Select
func (r *RegisterCcrType) GetSdclkfsel() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCcrFieldSdclkfselMask) >> RegisterCcrFieldSdclkfselShift)
}

// SetSdclkfsel SDCLK Frequency Select
func (r *RegisterCcrType) SetSdclkfsel(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCcrFieldSdclkfselMask)|(uint16(value)<<RegisterCcrFieldSdclkfselShift))
}

// RegisterTcrType Timeout Control
type RegisterTcrType uint8

func (r *RegisterTcrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterTcrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterTcrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterTcrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterTcrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterTcrFieldDtcvalShift = 0
	RegisterTcrFieldDtcvalMask  = 0xf
)

// GetDtcval Data Timeout Counter Value
func (r *RegisterTcrType) GetDtcval() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterTcrFieldDtcvalMask) >> RegisterTcrFieldDtcvalShift)
}

// SetDtcval Data Timeout Counter Value
func (r *RegisterTcrType) SetDtcval(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterTcrFieldDtcvalMask)|(uint8(value)<<RegisterTcrFieldDtcvalShift))
}

// RegisterSrrType Software Reset
type RegisterSrrType uint8

func (r *RegisterSrrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSrrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSrrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSrrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSrrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterSrrFieldSwrstallEnumType bool

const (
	// RegisterSrrFieldSwrstallEnumWork Work
	RegisterSrrFieldSwrstallEnumWork RegisterSrrFieldSwrstallEnumType = false

	// RegisterSrrFieldSwrstallEnumReset Reset
	RegisterSrrFieldSwrstallEnumReset RegisterSrrFieldSwrstallEnumType = true

	RegisterSrrFieldSwrstallShift = 0
	RegisterSrrFieldSwrstallMask  = 0x1
)

// GetSwrstall Software Reset For All
func (r *RegisterSrrType) GetSwrstall() RegisterSrrFieldSwrstallEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSrrFieldSwrstallMask) != 0
}

// SetSwrstall Software Reset For All
func (r *RegisterSrrType) SetSwrstall(value RegisterSrrFieldSwrstallEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSrrFieldSwrstallMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSrrFieldSwrstallMask)
	}
}

type RegisterSrrFieldSwrstcmdEnumType bool

const (
	// RegisterSrrFieldSwrstcmdEnumWork Work
	RegisterSrrFieldSwrstcmdEnumWork RegisterSrrFieldSwrstcmdEnumType = false

	// RegisterSrrFieldSwrstcmdEnumReset Reset
	RegisterSrrFieldSwrstcmdEnumReset RegisterSrrFieldSwrstcmdEnumType = true

	RegisterSrrFieldSwrstcmdShift = 1
	RegisterSrrFieldSwrstcmdMask  = 0x2
)

// GetSwrstcmd Software Reset For CMD Line
func (r *RegisterSrrType) GetSwrstcmd() RegisterSrrFieldSwrstcmdEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSrrFieldSwrstcmdMask) != 0
}

// SetSwrstcmd Software Reset For CMD Line
func (r *RegisterSrrType) SetSwrstcmd(value RegisterSrrFieldSwrstcmdEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSrrFieldSwrstcmdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSrrFieldSwrstcmdMask)
	}
}

type RegisterSrrFieldSwrstdatEnumType bool

const (
	// RegisterSrrFieldSwrstdatEnumWork Work
	RegisterSrrFieldSwrstdatEnumWork RegisterSrrFieldSwrstdatEnumType = false

	// RegisterSrrFieldSwrstdatEnumReset Reset
	RegisterSrrFieldSwrstdatEnumReset RegisterSrrFieldSwrstdatEnumType = true

	RegisterSrrFieldSwrstdatShift = 2
	RegisterSrrFieldSwrstdatMask  = 0x4
)

// GetSwrstdat Software Reset For DAT Line
func (r *RegisterSrrType) GetSwrstdat() RegisterSrrFieldSwrstdatEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSrrFieldSwrstdatMask) != 0
}

// SetSwrstdat Software Reset For DAT Line
func (r *RegisterSrrType) SetSwrstdat(value RegisterSrrFieldSwrstdatEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSrrFieldSwrstdatMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSrrFieldSwrstdatMask)
	}
}

// RegisterNistrType Normal Interrupt Status
type RegisterNistrType uint16

func (r *RegisterNistrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterNistrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterNistrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterNistrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterNistrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterNistrFieldCmdcEnumType bool

const (
	// RegisterNistrFieldCmdcEnumNo No command complete
	RegisterNistrFieldCmdcEnumNo RegisterNistrFieldCmdcEnumType = false

	// RegisterNistrFieldCmdcEnumYes Command complete
	RegisterNistrFieldCmdcEnumYes RegisterNistrFieldCmdcEnumType = true

	RegisterNistrFieldCmdcShift = 0
	RegisterNistrFieldCmdcMask  = 0x1
)

// GetCmdc Command Complete
func (r *RegisterNistrType) GetCmdc() RegisterNistrFieldCmdcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldCmdcMask) != 0
}

// SetCmdc Command Complete
func (r *RegisterNistrType) SetCmdc(value RegisterNistrFieldCmdcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldCmdcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldCmdcMask)
	}
}

type RegisterNistrFieldTrfcEnumType bool

const (
	// RegisterNistrFieldTrfcEnumNo Not complete
	RegisterNistrFieldTrfcEnumNo RegisterNistrFieldTrfcEnumType = false

	// RegisterNistrFieldTrfcEnumYes Command execution is completed
	RegisterNistrFieldTrfcEnumYes RegisterNistrFieldTrfcEnumType = true

	RegisterNistrFieldTrfcShift = 1
	RegisterNistrFieldTrfcMask  = 0x2
)

// GetTrfc Transfer Complete
func (r *RegisterNistrType) GetTrfc() RegisterNistrFieldTrfcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldTrfcMask) != 0
}

// SetTrfc Transfer Complete
func (r *RegisterNistrType) SetTrfc(value RegisterNistrFieldTrfcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldTrfcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldTrfcMask)
	}
}

type RegisterNistrFieldBlkgeEnumType bool

const (
	// RegisterNistrFieldBlkgeEnumNo No Block Gap Event
	RegisterNistrFieldBlkgeEnumNo RegisterNistrFieldBlkgeEnumType = false

	// RegisterNistrFieldBlkgeEnumStop Transaction stopped at block gap
	RegisterNistrFieldBlkgeEnumStop RegisterNistrFieldBlkgeEnumType = true

	RegisterNistrFieldBlkgeShift = 2
	RegisterNistrFieldBlkgeMask  = 0x4
)

// GetBlkge Block Gap Event
func (r *RegisterNistrType) GetBlkge() RegisterNistrFieldBlkgeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldBlkgeMask) != 0
}

// SetBlkge Block Gap Event
func (r *RegisterNistrType) SetBlkge(value RegisterNistrFieldBlkgeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldBlkgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldBlkgeMask)
	}
}

type RegisterNistrFieldDmaintEnumType bool

const (
	// RegisterNistrFieldDmaintEnumNo No DMA Interrupt
	RegisterNistrFieldDmaintEnumNo RegisterNistrFieldDmaintEnumType = false

	// RegisterNistrFieldDmaintEnumYes DMA Interrupt is generated
	RegisterNistrFieldDmaintEnumYes RegisterNistrFieldDmaintEnumType = true

	RegisterNistrFieldDmaintShift = 3
	RegisterNistrFieldDmaintMask  = 0x8
)

// GetDmaint DMA Interrupt
func (r *RegisterNistrType) GetDmaint() RegisterNistrFieldDmaintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldDmaintMask) != 0
}

// SetDmaint DMA Interrupt
func (r *RegisterNistrType) SetDmaint(value RegisterNistrFieldDmaintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldDmaintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldDmaintMask)
	}
}

type RegisterNistrFieldBwrrdyEnumType bool

const (
	// RegisterNistrFieldBwrrdyEnumNo Not ready to write buffer
	RegisterNistrFieldBwrrdyEnumNo RegisterNistrFieldBwrrdyEnumType = false

	// RegisterNistrFieldBwrrdyEnumYes Ready to write buffer
	RegisterNistrFieldBwrrdyEnumYes RegisterNistrFieldBwrrdyEnumType = true

	RegisterNistrFieldBwrrdyShift = 4
	RegisterNistrFieldBwrrdyMask  = 0x10
)

// GetBwrrdy Buffer Write Ready
func (r *RegisterNistrType) GetBwrrdy() RegisterNistrFieldBwrrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldBwrrdyMask) != 0
}

// SetBwrrdy Buffer Write Ready
func (r *RegisterNistrType) SetBwrrdy(value RegisterNistrFieldBwrrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldBwrrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldBwrrdyMask)
	}
}

type RegisterNistrFieldBrdrdyEnumType bool

const (
	// RegisterNistrFieldBrdrdyEnumNo Not ready to read buffer
	RegisterNistrFieldBrdrdyEnumNo RegisterNistrFieldBrdrdyEnumType = false

	// RegisterNistrFieldBrdrdyEnumYes Ready to read buffer
	RegisterNistrFieldBrdrdyEnumYes RegisterNistrFieldBrdrdyEnumType = true

	RegisterNistrFieldBrdrdyShift = 5
	RegisterNistrFieldBrdrdyMask  = 0x20
)

// GetBrdrdy Buffer Read Ready
func (r *RegisterNistrType) GetBrdrdy() RegisterNistrFieldBrdrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldBrdrdyMask) != 0
}

// SetBrdrdy Buffer Read Ready
func (r *RegisterNistrType) SetBrdrdy(value RegisterNistrFieldBrdrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldBrdrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldBrdrdyMask)
	}
}

type RegisterNistrFieldDefault_cinsEnumType bool

const (
	// RegisterNistrFieldDefaultcinsEnumNo Card state stable or Debouncing
	RegisterNistrFieldDefaultcinsEnumNo RegisterNistrFieldDefault_cinsEnumType = false

	// RegisterNistrFieldDefaultcinsEnumYes Card inserted
	RegisterNistrFieldDefaultcinsEnumYes RegisterNistrFieldDefault_cinsEnumType = true

	RegisterNistrFieldDefaultcinsShift = 6
	RegisterNistrFieldDefaultcinsMask  = 0x40
)

// GetDefaultcins Card Insertion
func (r *RegisterNistrType) GetDefaultcins() RegisterNistrFieldDefault_cinsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldDefaultcinsMask) != 0
}

// SetDefaultcins Card Insertion
func (r *RegisterNistrType) SetDefaultcins(value RegisterNistrFieldDefault_cinsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldDefaultcinsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldDefaultcinsMask)
	}
}

type RegisterNistrFieldDefault_cremEnumType bool

const (
	// RegisterNistrFieldDefaultcremEnumNo Card state stable or Debouncing
	RegisterNistrFieldDefaultcremEnumNo RegisterNistrFieldDefault_cremEnumType = false

	// RegisterNistrFieldDefaultcremEnumYes Card Removed
	RegisterNistrFieldDefaultcremEnumYes RegisterNistrFieldDefault_cremEnumType = true

	RegisterNistrFieldDefaultcremShift = 7
	RegisterNistrFieldDefaultcremMask  = 0x80
)

// GetDefaultcrem Card Removal
func (r *RegisterNistrType) GetDefaultcrem() RegisterNistrFieldDefault_cremEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldDefaultcremMask) != 0
}

// SetDefaultcrem Card Removal
func (r *RegisterNistrType) SetDefaultcrem(value RegisterNistrFieldDefault_cremEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldDefaultcremMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldDefaultcremMask)
	}
}

type RegisterNistrFieldDefault_cintEnumType bool

const (
	// RegisterNistrFieldDefaultcintEnumNo No Card Interrupt
	RegisterNistrFieldDefaultcintEnumNo RegisterNistrFieldDefault_cintEnumType = false

	// RegisterNistrFieldDefaultcintEnumYes Generate Card Interrupt
	RegisterNistrFieldDefaultcintEnumYes RegisterNistrFieldDefault_cintEnumType = true

	RegisterNistrFieldDefaultcintShift = 8
	RegisterNistrFieldDefaultcintMask  = 0x100
)

// GetDefaultcint Card Interrupt
func (r *RegisterNistrType) GetDefaultcint() RegisterNistrFieldDefault_cintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldDefaultcintMask) != 0
}

// SetDefaultcint Card Interrupt
func (r *RegisterNistrType) SetDefaultcint(value RegisterNistrFieldDefault_cintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldDefaultcintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldDefaultcintMask)
	}
}

const (
	RegisterNistrFieldEmmcbootarShift = 14
	RegisterNistrFieldEmmcbootarMask  = 0x4000
)

// GetEmmcbootar Boot Acknowledge Received
func (r *RegisterNistrType) GetEmmcbootar() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldEmmcbootarMask) != 0
}

// SetEmmcbootar Boot Acknowledge Received
func (r *RegisterNistrType) SetEmmcbootar(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldEmmcbootarMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldEmmcbootarMask)
	}
}

type RegisterNistrFieldErrintEnumType bool

const (
	// RegisterNistrFieldErrintEnumNo No Error
	RegisterNistrFieldErrintEnumNo RegisterNistrFieldErrintEnumType = false

	// RegisterNistrFieldErrintEnumYes Error
	RegisterNistrFieldErrintEnumYes RegisterNistrFieldErrintEnumType = true

	RegisterNistrFieldErrintShift = 15
	RegisterNistrFieldErrintMask  = 0x8000
)

// GetErrint Error Interrupt
func (r *RegisterNistrType) GetErrint() RegisterNistrFieldErrintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNistrFieldErrintMask) != 0
}

// SetErrint Error Interrupt
func (r *RegisterNistrType) SetErrint(value RegisterNistrFieldErrintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNistrFieldErrintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNistrFieldErrintMask)
	}
}

// RegisterEistrType Error Interrupt Status
type RegisterEistrType uint16

func (r *RegisterEistrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEistrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEistrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEistrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEistrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEistrFieldCmdteoEnumType bool

const (
	// RegisterEistrFieldCmdteoEnumNo No Error
	RegisterEistrFieldCmdteoEnumNo RegisterEistrFieldCmdteoEnumType = false

	// RegisterEistrFieldCmdteoEnumYes Timeout
	RegisterEistrFieldCmdteoEnumYes RegisterEistrFieldCmdteoEnumType = true

	RegisterEistrFieldCmdteoShift = 0
	RegisterEistrFieldCmdteoMask  = 0x1
)

// GetCmdteo Command Timeout Error
func (r *RegisterEistrType) GetCmdteo() RegisterEistrFieldCmdteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldCmdteoMask) != 0
}

// SetCmdteo Command Timeout Error
func (r *RegisterEistrType) SetCmdteo(value RegisterEistrFieldCmdteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldCmdteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldCmdteoMask)
	}
}

type RegisterEistrFieldCmdcrcEnumType bool

const (
	// RegisterEistrFieldCmdcrcEnumNo No Error
	RegisterEistrFieldCmdcrcEnumNo RegisterEistrFieldCmdcrcEnumType = false

	// RegisterEistrFieldCmdcrcEnumYes CRC Error Generated
	RegisterEistrFieldCmdcrcEnumYes RegisterEistrFieldCmdcrcEnumType = true

	RegisterEistrFieldCmdcrcShift = 1
	RegisterEistrFieldCmdcrcMask  = 0x2
)

// GetCmdcrc Command CRC Error
func (r *RegisterEistrType) GetCmdcrc() RegisterEistrFieldCmdcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldCmdcrcMask) != 0
}

// SetCmdcrc Command CRC Error
func (r *RegisterEistrType) SetCmdcrc(value RegisterEistrFieldCmdcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldCmdcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldCmdcrcMask)
	}
}

type RegisterEistrFieldCmdendEnumType bool

const (
	// RegisterEistrFieldCmdendEnumNo No error
	RegisterEistrFieldCmdendEnumNo RegisterEistrFieldCmdendEnumType = false

	// RegisterEistrFieldCmdendEnumYes End Bit Error Generated
	RegisterEistrFieldCmdendEnumYes RegisterEistrFieldCmdendEnumType = true

	RegisterEistrFieldCmdendShift = 2
	RegisterEistrFieldCmdendMask  = 0x4
)

// GetCmdend Command End Bit Error
func (r *RegisterEistrType) GetCmdend() RegisterEistrFieldCmdendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldCmdendMask) != 0
}

// SetCmdend Command End Bit Error
func (r *RegisterEistrType) SetCmdend(value RegisterEistrFieldCmdendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldCmdendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldCmdendMask)
	}
}

type RegisterEistrFieldCmdidxEnumType bool

const (
	// RegisterEistrFieldCmdidxEnumNo No Error
	RegisterEistrFieldCmdidxEnumNo RegisterEistrFieldCmdidxEnumType = false

	// RegisterEistrFieldCmdidxEnumYes Error
	RegisterEistrFieldCmdidxEnumYes RegisterEistrFieldCmdidxEnumType = true

	RegisterEistrFieldCmdidxShift = 3
	RegisterEistrFieldCmdidxMask  = 0x8
)

// GetCmdidx Command Index Error
func (r *RegisterEistrType) GetCmdidx() RegisterEistrFieldCmdidxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldCmdidxMask) != 0
}

// SetCmdidx Command Index Error
func (r *RegisterEistrType) SetCmdidx(value RegisterEistrFieldCmdidxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldCmdidxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldCmdidxMask)
	}
}

type RegisterEistrFieldDatteoEnumType bool

const (
	// RegisterEistrFieldDatteoEnumNo No Error
	RegisterEistrFieldDatteoEnumNo RegisterEistrFieldDatteoEnumType = false

	// RegisterEistrFieldDatteoEnumYes Timeout
	RegisterEistrFieldDatteoEnumYes RegisterEistrFieldDatteoEnumType = true

	RegisterEistrFieldDatteoShift = 4
	RegisterEistrFieldDatteoMask  = 0x10
)

// GetDatteo Data Timeout Error
func (r *RegisterEistrType) GetDatteo() RegisterEistrFieldDatteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldDatteoMask) != 0
}

// SetDatteo Data Timeout Error
func (r *RegisterEistrType) SetDatteo(value RegisterEistrFieldDatteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldDatteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldDatteoMask)
	}
}

type RegisterEistrFieldDatcrcEnumType bool

const (
	// RegisterEistrFieldDatcrcEnumNo No Error
	RegisterEistrFieldDatcrcEnumNo RegisterEistrFieldDatcrcEnumType = false

	// RegisterEistrFieldDatcrcEnumYes Error
	RegisterEistrFieldDatcrcEnumYes RegisterEistrFieldDatcrcEnumType = true

	RegisterEistrFieldDatcrcShift = 5
	RegisterEistrFieldDatcrcMask  = 0x20
)

// GetDatcrc Data CRC Error
func (r *RegisterEistrType) GetDatcrc() RegisterEistrFieldDatcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldDatcrcMask) != 0
}

// SetDatcrc Data CRC Error
func (r *RegisterEistrType) SetDatcrc(value RegisterEistrFieldDatcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldDatcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldDatcrcMask)
	}
}

type RegisterEistrFieldDatendEnumType bool

const (
	// RegisterEistrFieldDatendEnumNo No Error
	RegisterEistrFieldDatendEnumNo RegisterEistrFieldDatendEnumType = false

	// RegisterEistrFieldDatendEnumYes Error
	RegisterEistrFieldDatendEnumYes RegisterEistrFieldDatendEnumType = true

	RegisterEistrFieldDatendShift = 6
	RegisterEistrFieldDatendMask  = 0x40
)

// GetDatend Data End Bit Error
func (r *RegisterEistrType) GetDatend() RegisterEistrFieldDatendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldDatendMask) != 0
}

// SetDatend Data End Bit Error
func (r *RegisterEistrType) SetDatend(value RegisterEistrFieldDatendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldDatendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldDatendMask)
	}
}

type RegisterEistrFieldCurlimEnumType bool

const (
	// RegisterEistrFieldCurlimEnumNo No Error
	RegisterEistrFieldCurlimEnumNo RegisterEistrFieldCurlimEnumType = false

	// RegisterEistrFieldCurlimEnumYes Power Fail
	RegisterEistrFieldCurlimEnumYes RegisterEistrFieldCurlimEnumType = true

	RegisterEistrFieldCurlimShift = 7
	RegisterEistrFieldCurlimMask  = 0x80
)

// GetCurlim Current Limit Error
func (r *RegisterEistrType) GetCurlim() RegisterEistrFieldCurlimEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldCurlimMask) != 0
}

// SetCurlim Current Limit Error
func (r *RegisterEistrType) SetCurlim(value RegisterEistrFieldCurlimEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldCurlimMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldCurlimMask)
	}
}

type RegisterEistrFieldAcmdEnumType bool

const (
	// RegisterEistrFieldAcmdEnumNo No Error
	RegisterEistrFieldAcmdEnumNo RegisterEistrFieldAcmdEnumType = false

	// RegisterEistrFieldAcmdEnumYes Error
	RegisterEistrFieldAcmdEnumYes RegisterEistrFieldAcmdEnumType = true

	RegisterEistrFieldAcmdShift = 8
	RegisterEistrFieldAcmdMask  = 0x100
)

// GetAcmd Auto CMD Error
func (r *RegisterEistrType) GetAcmd() RegisterEistrFieldAcmdEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldAcmdMask) != 0
}

// SetAcmd Auto CMD Error
func (r *RegisterEistrType) SetAcmd(value RegisterEistrFieldAcmdEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldAcmdMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldAcmdMask)
	}
}

type RegisterEistrFieldAdmaEnumType bool

const (
	// RegisterEistrFieldAdmaEnumNo No Error
	RegisterEistrFieldAdmaEnumNo RegisterEistrFieldAdmaEnumType = false

	// RegisterEistrFieldAdmaEnumYes Error
	RegisterEistrFieldAdmaEnumYes RegisterEistrFieldAdmaEnumType = true

	RegisterEistrFieldAdmaShift = 9
	RegisterEistrFieldAdmaMask  = 0x200
)

// GetAdma ADMA Error
func (r *RegisterEistrType) GetAdma() RegisterEistrFieldAdmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldAdmaMask) != 0
}

// SetAdma ADMA Error
func (r *RegisterEistrType) SetAdma(value RegisterEistrFieldAdmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldAdmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldAdmaMask)
	}
}

type RegisterEistrFieldEmmc_bootaeEnumType bool

const (
	// RegisterEistrFieldEmmcbootaeEnumV_0 FIFO contains at least one byte
	RegisterEistrFieldEmmcbootaeEnumV_0 RegisterEistrFieldEmmc_bootaeEnumType = false

	// RegisterEistrFieldEmmcbootaeEnumV_1 FIFO is empty
	RegisterEistrFieldEmmcbootaeEnumV_1 RegisterEistrFieldEmmc_bootaeEnumType = true

	RegisterEistrFieldEmmcbootaeShift = 12
	RegisterEistrFieldEmmcbootaeMask  = 0x1000
)

// GetEmmcbootae Boot Acknowledge Error
func (r *RegisterEistrType) GetEmmcbootae() RegisterEistrFieldEmmc_bootaeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEistrFieldEmmcbootaeMask) != 0
}

// SetEmmcbootae Boot Acknowledge Error
func (r *RegisterEistrType) SetEmmcbootae(value RegisterEistrFieldEmmc_bootaeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEistrFieldEmmcbootaeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEistrFieldEmmcbootaeMask)
	}
}

// RegisterNisterType Normal Interrupt Status Enable
type RegisterNisterType uint16

func (r *RegisterNisterType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterNisterType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterNisterType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterNisterType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterNisterType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterNisterFieldCmdcEnumType bool

const (
	// RegisterNisterFieldCmdcEnumMasked Masked
	RegisterNisterFieldCmdcEnumMasked RegisterNisterFieldCmdcEnumType = false

	// RegisterNisterFieldCmdcEnumEnabled Enabled
	RegisterNisterFieldCmdcEnumEnabled RegisterNisterFieldCmdcEnumType = true

	RegisterNisterFieldCmdcShift = 0
	RegisterNisterFieldCmdcMask  = 0x1
)

// GetCmdc Command Complete Status Enable
func (r *RegisterNisterType) GetCmdc() RegisterNisterFieldCmdcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldCmdcMask) != 0
}

// SetCmdc Command Complete Status Enable
func (r *RegisterNisterType) SetCmdc(value RegisterNisterFieldCmdcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldCmdcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldCmdcMask)
	}
}

type RegisterNisterFieldTrfcEnumType bool

const (
	// RegisterNisterFieldTrfcEnumMasked Masked
	RegisterNisterFieldTrfcEnumMasked RegisterNisterFieldTrfcEnumType = false

	// RegisterNisterFieldTrfcEnumEnabled Enabled
	RegisterNisterFieldTrfcEnumEnabled RegisterNisterFieldTrfcEnumType = true

	RegisterNisterFieldTrfcShift = 1
	RegisterNisterFieldTrfcMask  = 0x2
)

// GetTrfc Transfer Complete Status Enable
func (r *RegisterNisterType) GetTrfc() RegisterNisterFieldTrfcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldTrfcMask) != 0
}

// SetTrfc Transfer Complete Status Enable
func (r *RegisterNisterType) SetTrfc(value RegisterNisterFieldTrfcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldTrfcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldTrfcMask)
	}
}

type RegisterNisterFieldBlkgeEnumType bool

const (
	// RegisterNisterFieldBlkgeEnumMasked Masked
	RegisterNisterFieldBlkgeEnumMasked RegisterNisterFieldBlkgeEnumType = false

	// RegisterNisterFieldBlkgeEnumEnabled Enabled
	RegisterNisterFieldBlkgeEnumEnabled RegisterNisterFieldBlkgeEnumType = true

	RegisterNisterFieldBlkgeShift = 2
	RegisterNisterFieldBlkgeMask  = 0x4
)

// GetBlkge Block Gap Event Status Enable
func (r *RegisterNisterType) GetBlkge() RegisterNisterFieldBlkgeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldBlkgeMask) != 0
}

// SetBlkge Block Gap Event Status Enable
func (r *RegisterNisterType) SetBlkge(value RegisterNisterFieldBlkgeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldBlkgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldBlkgeMask)
	}
}

type RegisterNisterFieldDmaintEnumType bool

const (
	// RegisterNisterFieldDmaintEnumMasked Masked
	RegisterNisterFieldDmaintEnumMasked RegisterNisterFieldDmaintEnumType = false

	// RegisterNisterFieldDmaintEnumEnabled Enabled
	RegisterNisterFieldDmaintEnumEnabled RegisterNisterFieldDmaintEnumType = true

	RegisterNisterFieldDmaintShift = 3
	RegisterNisterFieldDmaintMask  = 0x8
)

// GetDmaint DMA Interrupt Status Enable
func (r *RegisterNisterType) GetDmaint() RegisterNisterFieldDmaintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldDmaintMask) != 0
}

// SetDmaint DMA Interrupt Status Enable
func (r *RegisterNisterType) SetDmaint(value RegisterNisterFieldDmaintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldDmaintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldDmaintMask)
	}
}

type RegisterNisterFieldBwrrdyEnumType bool

const (
	// RegisterNisterFieldBwrrdyEnumMasked Masked
	RegisterNisterFieldBwrrdyEnumMasked RegisterNisterFieldBwrrdyEnumType = false

	// RegisterNisterFieldBwrrdyEnumEnabled Enabled
	RegisterNisterFieldBwrrdyEnumEnabled RegisterNisterFieldBwrrdyEnumType = true

	RegisterNisterFieldBwrrdyShift = 4
	RegisterNisterFieldBwrrdyMask  = 0x10
)

// GetBwrrdy Buffer Write Ready Status Enable
func (r *RegisterNisterType) GetBwrrdy() RegisterNisterFieldBwrrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldBwrrdyMask) != 0
}

// SetBwrrdy Buffer Write Ready Status Enable
func (r *RegisterNisterType) SetBwrrdy(value RegisterNisterFieldBwrrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldBwrrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldBwrrdyMask)
	}
}

type RegisterNisterFieldBrdrdyEnumType bool

const (
	// RegisterNisterFieldBrdrdyEnumMasked Masked
	RegisterNisterFieldBrdrdyEnumMasked RegisterNisterFieldBrdrdyEnumType = false

	// RegisterNisterFieldBrdrdyEnumEnabled Enabled
	RegisterNisterFieldBrdrdyEnumEnabled RegisterNisterFieldBrdrdyEnumType = true

	RegisterNisterFieldBrdrdyShift = 5
	RegisterNisterFieldBrdrdyMask  = 0x20
)

// GetBrdrdy Buffer Read Ready Status Enable
func (r *RegisterNisterType) GetBrdrdy() RegisterNisterFieldBrdrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldBrdrdyMask) != 0
}

// SetBrdrdy Buffer Read Ready Status Enable
func (r *RegisterNisterType) SetBrdrdy(value RegisterNisterFieldBrdrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldBrdrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldBrdrdyMask)
	}
}

type RegisterNisterFieldDefault_cinsEnumType bool

const (
	// RegisterNisterFieldDefaultcinsEnumMasked Masked
	RegisterNisterFieldDefaultcinsEnumMasked RegisterNisterFieldDefault_cinsEnumType = false

	// RegisterNisterFieldDefaultcinsEnumEnabled Enabled
	RegisterNisterFieldDefaultcinsEnumEnabled RegisterNisterFieldDefault_cinsEnumType = true

	RegisterNisterFieldDefaultcinsShift = 6
	RegisterNisterFieldDefaultcinsMask  = 0x40
)

// GetDefaultcins Card Insertion Status Enable
func (r *RegisterNisterType) GetDefaultcins() RegisterNisterFieldDefault_cinsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldDefaultcinsMask) != 0
}

// SetDefaultcins Card Insertion Status Enable
func (r *RegisterNisterType) SetDefaultcins(value RegisterNisterFieldDefault_cinsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldDefaultcinsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldDefaultcinsMask)
	}
}

type RegisterNisterFieldDefault_cremEnumType bool

const (
	// RegisterNisterFieldDefaultcremEnumMasked Masked
	RegisterNisterFieldDefaultcremEnumMasked RegisterNisterFieldDefault_cremEnumType = false

	// RegisterNisterFieldDefaultcremEnumEnabled Enabled
	RegisterNisterFieldDefaultcremEnumEnabled RegisterNisterFieldDefault_cremEnumType = true

	RegisterNisterFieldDefaultcremShift = 7
	RegisterNisterFieldDefaultcremMask  = 0x80
)

// GetDefaultcrem Card Removal Status Enable
func (r *RegisterNisterType) GetDefaultcrem() RegisterNisterFieldDefault_cremEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldDefaultcremMask) != 0
}

// SetDefaultcrem Card Removal Status Enable
func (r *RegisterNisterType) SetDefaultcrem(value RegisterNisterFieldDefault_cremEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldDefaultcremMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldDefaultcremMask)
	}
}

type RegisterNisterFieldDefault_cintEnumType bool

const (
	// RegisterNisterFieldDefaultcintEnumMasked Masked
	RegisterNisterFieldDefaultcintEnumMasked RegisterNisterFieldDefault_cintEnumType = false

	// RegisterNisterFieldDefaultcintEnumEnabled Enabled
	RegisterNisterFieldDefaultcintEnumEnabled RegisterNisterFieldDefault_cintEnumType = true

	RegisterNisterFieldDefaultcintShift = 8
	RegisterNisterFieldDefaultcintMask  = 0x100
)

// GetDefaultcint Card Interrupt Status Enable
func (r *RegisterNisterType) GetDefaultcint() RegisterNisterFieldDefault_cintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldDefaultcintMask) != 0
}

// SetDefaultcint Card Interrupt Status Enable
func (r *RegisterNisterType) SetDefaultcint(value RegisterNisterFieldDefault_cintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldDefaultcintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldDefaultcintMask)
	}
}

const (
	RegisterNisterFieldEmmcbootarShift = 14
	RegisterNisterFieldEmmcbootarMask  = 0x4000
)

// GetEmmcbootar Boot Acknowledge Received Status Enable
func (r *RegisterNisterType) GetEmmcbootar() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisterFieldEmmcbootarMask) != 0
}

// SetEmmcbootar Boot Acknowledge Received Status Enable
func (r *RegisterNisterType) SetEmmcbootar(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisterFieldEmmcbootarMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisterFieldEmmcbootarMask)
	}
}

// RegisterEisterType Error Interrupt Status Enable
type RegisterEisterType uint16

func (r *RegisterEisterType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEisterType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEisterType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEisterType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEisterType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEisterFieldCmdteoEnumType bool

const (
	// RegisterEisterFieldCmdteoEnumMasked Masked
	RegisterEisterFieldCmdteoEnumMasked RegisterEisterFieldCmdteoEnumType = false

	// RegisterEisterFieldCmdteoEnumEnabled Enabled
	RegisterEisterFieldCmdteoEnumEnabled RegisterEisterFieldCmdteoEnumType = true

	RegisterEisterFieldCmdteoShift = 0
	RegisterEisterFieldCmdteoMask  = 0x1
)

// GetCmdteo Command Timeout Error Status Enable
func (r *RegisterEisterType) GetCmdteo() RegisterEisterFieldCmdteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldCmdteoMask) != 0
}

// SetCmdteo Command Timeout Error Status Enable
func (r *RegisterEisterType) SetCmdteo(value RegisterEisterFieldCmdteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldCmdteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldCmdteoMask)
	}
}

type RegisterEisterFieldCmdcrcEnumType bool

const (
	// RegisterEisterFieldCmdcrcEnumMasked Masked
	RegisterEisterFieldCmdcrcEnumMasked RegisterEisterFieldCmdcrcEnumType = false

	// RegisterEisterFieldCmdcrcEnumEnabled Enabled
	RegisterEisterFieldCmdcrcEnumEnabled RegisterEisterFieldCmdcrcEnumType = true

	RegisterEisterFieldCmdcrcShift = 1
	RegisterEisterFieldCmdcrcMask  = 0x2
)

// GetCmdcrc Command CRC Error Status Enable
func (r *RegisterEisterType) GetCmdcrc() RegisterEisterFieldCmdcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldCmdcrcMask) != 0
}

// SetCmdcrc Command CRC Error Status Enable
func (r *RegisterEisterType) SetCmdcrc(value RegisterEisterFieldCmdcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldCmdcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldCmdcrcMask)
	}
}

type RegisterEisterFieldCmdendEnumType bool

const (
	// RegisterEisterFieldCmdendEnumMasked Masked
	RegisterEisterFieldCmdendEnumMasked RegisterEisterFieldCmdendEnumType = false

	// RegisterEisterFieldCmdendEnumEnabled Enabled
	RegisterEisterFieldCmdendEnumEnabled RegisterEisterFieldCmdendEnumType = true

	RegisterEisterFieldCmdendShift = 2
	RegisterEisterFieldCmdendMask  = 0x4
)

// GetCmdend Command End Bit Error Status Enable
func (r *RegisterEisterType) GetCmdend() RegisterEisterFieldCmdendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldCmdendMask) != 0
}

// SetCmdend Command End Bit Error Status Enable
func (r *RegisterEisterType) SetCmdend(value RegisterEisterFieldCmdendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldCmdendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldCmdendMask)
	}
}

type RegisterEisterFieldCmdidxEnumType bool

const (
	// RegisterEisterFieldCmdidxEnumMasked Masked
	RegisterEisterFieldCmdidxEnumMasked RegisterEisterFieldCmdidxEnumType = false

	// RegisterEisterFieldCmdidxEnumEnabled Enabled
	RegisterEisterFieldCmdidxEnumEnabled RegisterEisterFieldCmdidxEnumType = true

	RegisterEisterFieldCmdidxShift = 3
	RegisterEisterFieldCmdidxMask  = 0x8
)

// GetCmdidx Command Index Error Status Enable
func (r *RegisterEisterType) GetCmdidx() RegisterEisterFieldCmdidxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldCmdidxMask) != 0
}

// SetCmdidx Command Index Error Status Enable
func (r *RegisterEisterType) SetCmdidx(value RegisterEisterFieldCmdidxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldCmdidxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldCmdidxMask)
	}
}

type RegisterEisterFieldDatteoEnumType bool

const (
	// RegisterEisterFieldDatteoEnumMasked Masked
	RegisterEisterFieldDatteoEnumMasked RegisterEisterFieldDatteoEnumType = false

	// RegisterEisterFieldDatteoEnumEnabled Enabled
	RegisterEisterFieldDatteoEnumEnabled RegisterEisterFieldDatteoEnumType = true

	RegisterEisterFieldDatteoShift = 4
	RegisterEisterFieldDatteoMask  = 0x10
)

// GetDatteo Data Timeout Error Status Enable
func (r *RegisterEisterType) GetDatteo() RegisterEisterFieldDatteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldDatteoMask) != 0
}

// SetDatteo Data Timeout Error Status Enable
func (r *RegisterEisterType) SetDatteo(value RegisterEisterFieldDatteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldDatteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldDatteoMask)
	}
}

type RegisterEisterFieldDatcrcEnumType bool

const (
	// RegisterEisterFieldDatcrcEnumMasked Masked
	RegisterEisterFieldDatcrcEnumMasked RegisterEisterFieldDatcrcEnumType = false

	// RegisterEisterFieldDatcrcEnumEnabled Enabled
	RegisterEisterFieldDatcrcEnumEnabled RegisterEisterFieldDatcrcEnumType = true

	RegisterEisterFieldDatcrcShift = 5
	RegisterEisterFieldDatcrcMask  = 0x20
)

// GetDatcrc Data CRC Error Status Enable
func (r *RegisterEisterType) GetDatcrc() RegisterEisterFieldDatcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldDatcrcMask) != 0
}

// SetDatcrc Data CRC Error Status Enable
func (r *RegisterEisterType) SetDatcrc(value RegisterEisterFieldDatcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldDatcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldDatcrcMask)
	}
}

type RegisterEisterFieldDatendEnumType bool

const (
	// RegisterEisterFieldDatendEnumMasked Masked
	RegisterEisterFieldDatendEnumMasked RegisterEisterFieldDatendEnumType = false

	// RegisterEisterFieldDatendEnumEnabled Enabled
	RegisterEisterFieldDatendEnumEnabled RegisterEisterFieldDatendEnumType = true

	RegisterEisterFieldDatendShift = 6
	RegisterEisterFieldDatendMask  = 0x40
)

// GetDatend Data End Bit Error Status Enable
func (r *RegisterEisterType) GetDatend() RegisterEisterFieldDatendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldDatendMask) != 0
}

// SetDatend Data End Bit Error Status Enable
func (r *RegisterEisterType) SetDatend(value RegisterEisterFieldDatendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldDatendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldDatendMask)
	}
}

type RegisterEisterFieldCurlimEnumType bool

const (
	// RegisterEisterFieldCurlimEnumMasked Masked
	RegisterEisterFieldCurlimEnumMasked RegisterEisterFieldCurlimEnumType = false

	// RegisterEisterFieldCurlimEnumEnabled Enabled
	RegisterEisterFieldCurlimEnumEnabled RegisterEisterFieldCurlimEnumType = true

	RegisterEisterFieldCurlimShift = 7
	RegisterEisterFieldCurlimMask  = 0x80
)

// GetCurlim Current Limit Error Status Enable
func (r *RegisterEisterType) GetCurlim() RegisterEisterFieldCurlimEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldCurlimMask) != 0
}

// SetCurlim Current Limit Error Status Enable
func (r *RegisterEisterType) SetCurlim(value RegisterEisterFieldCurlimEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldCurlimMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldCurlimMask)
	}
}

type RegisterEisterFieldAcmdEnumType bool

const (
	// RegisterEisterFieldAcmdEnumMasked Masked
	RegisterEisterFieldAcmdEnumMasked RegisterEisterFieldAcmdEnumType = false

	// RegisterEisterFieldAcmdEnumEnabled Enabled
	RegisterEisterFieldAcmdEnumEnabled RegisterEisterFieldAcmdEnumType = true

	RegisterEisterFieldAcmdShift = 8
	RegisterEisterFieldAcmdMask  = 0x100
)

// GetAcmd Auto CMD Error Status Enable
func (r *RegisterEisterType) GetAcmd() RegisterEisterFieldAcmdEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldAcmdMask) != 0
}

// SetAcmd Auto CMD Error Status Enable
func (r *RegisterEisterType) SetAcmd(value RegisterEisterFieldAcmdEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldAcmdMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldAcmdMask)
	}
}

type RegisterEisterFieldAdmaEnumType bool

const (
	// RegisterEisterFieldAdmaEnumMasked Masked
	RegisterEisterFieldAdmaEnumMasked RegisterEisterFieldAdmaEnumType = false

	// RegisterEisterFieldAdmaEnumEnabled Enabled
	RegisterEisterFieldAdmaEnumEnabled RegisterEisterFieldAdmaEnumType = true

	RegisterEisterFieldAdmaShift = 9
	RegisterEisterFieldAdmaMask  = 0x200
)

// GetAdma ADMA Error Status Enable
func (r *RegisterEisterType) GetAdma() RegisterEisterFieldAdmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldAdmaMask) != 0
}

// SetAdma ADMA Error Status Enable
func (r *RegisterEisterType) SetAdma(value RegisterEisterFieldAdmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldAdmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldAdmaMask)
	}
}

const (
	RegisterEisterFieldEmmcbootaeShift = 12
	RegisterEisterFieldEmmcbootaeMask  = 0x1000
)

// GetEmmcbootae Boot Acknowledge Error Status Enable
func (r *RegisterEisterType) GetEmmcbootae() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisterFieldEmmcbootaeMask) != 0
}

// SetEmmcbootae Boot Acknowledge Error Status Enable
func (r *RegisterEisterType) SetEmmcbootae(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisterFieldEmmcbootaeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisterFieldEmmcbootaeMask)
	}
}

// RegisterNisierType Normal Interrupt Signal Enable
type RegisterNisierType uint16

func (r *RegisterNisierType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterNisierType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterNisierType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterNisierType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterNisierType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterNisierFieldCmdcEnumType bool

const (
	// RegisterNisierFieldCmdcEnumMasked Masked
	RegisterNisierFieldCmdcEnumMasked RegisterNisierFieldCmdcEnumType = false

	// RegisterNisierFieldCmdcEnumEnabled Enabled
	RegisterNisierFieldCmdcEnumEnabled RegisterNisierFieldCmdcEnumType = true

	RegisterNisierFieldCmdcShift = 0
	RegisterNisierFieldCmdcMask  = 0x1
)

// GetCmdc Command Complete Signal Enable
func (r *RegisterNisierType) GetCmdc() RegisterNisierFieldCmdcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldCmdcMask) != 0
}

// SetCmdc Command Complete Signal Enable
func (r *RegisterNisierType) SetCmdc(value RegisterNisierFieldCmdcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldCmdcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldCmdcMask)
	}
}

type RegisterNisierFieldTrfcEnumType bool

const (
	// RegisterNisierFieldTrfcEnumMasked Masked
	RegisterNisierFieldTrfcEnumMasked RegisterNisierFieldTrfcEnumType = false

	// RegisterNisierFieldTrfcEnumEnabled Enabled
	RegisterNisierFieldTrfcEnumEnabled RegisterNisierFieldTrfcEnumType = true

	RegisterNisierFieldTrfcShift = 1
	RegisterNisierFieldTrfcMask  = 0x2
)

// GetTrfc Transfer Complete Signal Enable
func (r *RegisterNisierType) GetTrfc() RegisterNisierFieldTrfcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldTrfcMask) != 0
}

// SetTrfc Transfer Complete Signal Enable
func (r *RegisterNisierType) SetTrfc(value RegisterNisierFieldTrfcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldTrfcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldTrfcMask)
	}
}

type RegisterNisierFieldBlkgeEnumType bool

const (
	// RegisterNisierFieldBlkgeEnumMasked Masked
	RegisterNisierFieldBlkgeEnumMasked RegisterNisierFieldBlkgeEnumType = false

	// RegisterNisierFieldBlkgeEnumEnabled Enabled
	RegisterNisierFieldBlkgeEnumEnabled RegisterNisierFieldBlkgeEnumType = true

	RegisterNisierFieldBlkgeShift = 2
	RegisterNisierFieldBlkgeMask  = 0x4
)

// GetBlkge Block Gap Event Signal Enable
func (r *RegisterNisierType) GetBlkge() RegisterNisierFieldBlkgeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldBlkgeMask) != 0
}

// SetBlkge Block Gap Event Signal Enable
func (r *RegisterNisierType) SetBlkge(value RegisterNisierFieldBlkgeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldBlkgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldBlkgeMask)
	}
}

type RegisterNisierFieldDmaintEnumType bool

const (
	// RegisterNisierFieldDmaintEnumMasked Masked
	RegisterNisierFieldDmaintEnumMasked RegisterNisierFieldDmaintEnumType = false

	// RegisterNisierFieldDmaintEnumEnabled Enabled
	RegisterNisierFieldDmaintEnumEnabled RegisterNisierFieldDmaintEnumType = true

	RegisterNisierFieldDmaintShift = 3
	RegisterNisierFieldDmaintMask  = 0x8
)

// GetDmaint DMA Interrupt Signal Enable
func (r *RegisterNisierType) GetDmaint() RegisterNisierFieldDmaintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldDmaintMask) != 0
}

// SetDmaint DMA Interrupt Signal Enable
func (r *RegisterNisierType) SetDmaint(value RegisterNisierFieldDmaintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldDmaintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldDmaintMask)
	}
}

type RegisterNisierFieldBwrrdyEnumType bool

const (
	// RegisterNisierFieldBwrrdyEnumMasked Masked
	RegisterNisierFieldBwrrdyEnumMasked RegisterNisierFieldBwrrdyEnumType = false

	// RegisterNisierFieldBwrrdyEnumEnabled Enabled
	RegisterNisierFieldBwrrdyEnumEnabled RegisterNisierFieldBwrrdyEnumType = true

	RegisterNisierFieldBwrrdyShift = 4
	RegisterNisierFieldBwrrdyMask  = 0x10
)

// GetBwrrdy Buffer Write Ready Signal Enable
func (r *RegisterNisierType) GetBwrrdy() RegisterNisierFieldBwrrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldBwrrdyMask) != 0
}

// SetBwrrdy Buffer Write Ready Signal Enable
func (r *RegisterNisierType) SetBwrrdy(value RegisterNisierFieldBwrrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldBwrrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldBwrrdyMask)
	}
}

type RegisterNisierFieldBrdrdyEnumType bool

const (
	// RegisterNisierFieldBrdrdyEnumMasked Masked
	RegisterNisierFieldBrdrdyEnumMasked RegisterNisierFieldBrdrdyEnumType = false

	// RegisterNisierFieldBrdrdyEnumEnabled Enabled
	RegisterNisierFieldBrdrdyEnumEnabled RegisterNisierFieldBrdrdyEnumType = true

	RegisterNisierFieldBrdrdyShift = 5
	RegisterNisierFieldBrdrdyMask  = 0x20
)

// GetBrdrdy Buffer Read Ready Signal Enable
func (r *RegisterNisierType) GetBrdrdy() RegisterNisierFieldBrdrdyEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldBrdrdyMask) != 0
}

// SetBrdrdy Buffer Read Ready Signal Enable
func (r *RegisterNisierType) SetBrdrdy(value RegisterNisierFieldBrdrdyEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldBrdrdyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldBrdrdyMask)
	}
}

type RegisterNisierFieldDefault_cinsEnumType bool

const (
	// RegisterNisierFieldDefaultcinsEnumMasked Masked
	RegisterNisierFieldDefaultcinsEnumMasked RegisterNisierFieldDefault_cinsEnumType = false

	// RegisterNisierFieldDefaultcinsEnumEnabled Enabled
	RegisterNisierFieldDefaultcinsEnumEnabled RegisterNisierFieldDefault_cinsEnumType = true

	RegisterNisierFieldDefaultcinsShift = 6
	RegisterNisierFieldDefaultcinsMask  = 0x40
)

// GetDefaultcins Card Insertion Signal Enable
func (r *RegisterNisierType) GetDefaultcins() RegisterNisierFieldDefault_cinsEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldDefaultcinsMask) != 0
}

// SetDefaultcins Card Insertion Signal Enable
func (r *RegisterNisierType) SetDefaultcins(value RegisterNisierFieldDefault_cinsEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldDefaultcinsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldDefaultcinsMask)
	}
}

type RegisterNisierFieldDefault_cremEnumType bool

const (
	// RegisterNisierFieldDefaultcremEnumMasked Masked
	RegisterNisierFieldDefaultcremEnumMasked RegisterNisierFieldDefault_cremEnumType = false

	// RegisterNisierFieldDefaultcremEnumEnabled Enabled
	RegisterNisierFieldDefaultcremEnumEnabled RegisterNisierFieldDefault_cremEnumType = true

	RegisterNisierFieldDefaultcremShift = 7
	RegisterNisierFieldDefaultcremMask  = 0x80
)

// GetDefaultcrem Card Removal Signal Enable
func (r *RegisterNisierType) GetDefaultcrem() RegisterNisierFieldDefault_cremEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldDefaultcremMask) != 0
}

// SetDefaultcrem Card Removal Signal Enable
func (r *RegisterNisierType) SetDefaultcrem(value RegisterNisierFieldDefault_cremEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldDefaultcremMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldDefaultcremMask)
	}
}

type RegisterNisierFieldDefault_cintEnumType bool

const (
	// RegisterNisierFieldDefaultcintEnumMasked Masked
	RegisterNisierFieldDefaultcintEnumMasked RegisterNisierFieldDefault_cintEnumType = false

	// RegisterNisierFieldDefaultcintEnumEnabled Enabled
	RegisterNisierFieldDefaultcintEnumEnabled RegisterNisierFieldDefault_cintEnumType = true

	RegisterNisierFieldDefaultcintShift = 8
	RegisterNisierFieldDefaultcintMask  = 0x100
)

// GetDefaultcint Card Interrupt Signal Enable
func (r *RegisterNisierType) GetDefaultcint() RegisterNisierFieldDefault_cintEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldDefaultcintMask) != 0
}

// SetDefaultcint Card Interrupt Signal Enable
func (r *RegisterNisierType) SetDefaultcint(value RegisterNisierFieldDefault_cintEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldDefaultcintMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldDefaultcintMask)
	}
}

const (
	RegisterNisierFieldEmmcbootarShift = 14
	RegisterNisierFieldEmmcbootarMask  = 0x4000
)

// GetEmmcbootar Boot Acknowledge Received Signal Enable
func (r *RegisterNisierType) GetEmmcbootar() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterNisierFieldEmmcbootarMask) != 0
}

// SetEmmcbootar Boot Acknowledge Received Signal Enable
func (r *RegisterNisierType) SetEmmcbootar(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterNisierFieldEmmcbootarMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterNisierFieldEmmcbootarMask)
	}
}

// RegisterEisierType Error Interrupt Signal Enable
type RegisterEisierType uint16

func (r *RegisterEisierType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEisierType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEisierType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEisierType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEisierType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEisierFieldCmdteoEnumType bool

const (
	// RegisterEisierFieldCmdteoEnumMasked Masked
	RegisterEisierFieldCmdteoEnumMasked RegisterEisierFieldCmdteoEnumType = false

	// RegisterEisierFieldCmdteoEnumEnabled Enabled
	RegisterEisierFieldCmdteoEnumEnabled RegisterEisierFieldCmdteoEnumType = true

	RegisterEisierFieldCmdteoShift = 0
	RegisterEisierFieldCmdteoMask  = 0x1
)

// GetCmdteo Command Timeout Error Signal Enable
func (r *RegisterEisierType) GetCmdteo() RegisterEisierFieldCmdteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldCmdteoMask) != 0
}

// SetCmdteo Command Timeout Error Signal Enable
func (r *RegisterEisierType) SetCmdteo(value RegisterEisierFieldCmdteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldCmdteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldCmdteoMask)
	}
}

type RegisterEisierFieldCmdcrcEnumType bool

const (
	// RegisterEisierFieldCmdcrcEnumMasked Masked
	RegisterEisierFieldCmdcrcEnumMasked RegisterEisierFieldCmdcrcEnumType = false

	// RegisterEisierFieldCmdcrcEnumEnabled Enabled
	RegisterEisierFieldCmdcrcEnumEnabled RegisterEisierFieldCmdcrcEnumType = true

	RegisterEisierFieldCmdcrcShift = 1
	RegisterEisierFieldCmdcrcMask  = 0x2
)

// GetCmdcrc Command CRC Error Signal Enable
func (r *RegisterEisierType) GetCmdcrc() RegisterEisierFieldCmdcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldCmdcrcMask) != 0
}

// SetCmdcrc Command CRC Error Signal Enable
func (r *RegisterEisierType) SetCmdcrc(value RegisterEisierFieldCmdcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldCmdcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldCmdcrcMask)
	}
}

type RegisterEisierFieldCmdendEnumType bool

const (
	// RegisterEisierFieldCmdendEnumMasked Masked
	RegisterEisierFieldCmdendEnumMasked RegisterEisierFieldCmdendEnumType = false

	// RegisterEisierFieldCmdendEnumEnabled Enabled
	RegisterEisierFieldCmdendEnumEnabled RegisterEisierFieldCmdendEnumType = true

	RegisterEisierFieldCmdendShift = 2
	RegisterEisierFieldCmdendMask  = 0x4
)

// GetCmdend Command End Bit Error Signal Enable
func (r *RegisterEisierType) GetCmdend() RegisterEisierFieldCmdendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldCmdendMask) != 0
}

// SetCmdend Command End Bit Error Signal Enable
func (r *RegisterEisierType) SetCmdend(value RegisterEisierFieldCmdendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldCmdendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldCmdendMask)
	}
}

type RegisterEisierFieldCmdidxEnumType bool

const (
	// RegisterEisierFieldCmdidxEnumMasked Masked
	RegisterEisierFieldCmdidxEnumMasked RegisterEisierFieldCmdidxEnumType = false

	// RegisterEisierFieldCmdidxEnumEnabled Enabled
	RegisterEisierFieldCmdidxEnumEnabled RegisterEisierFieldCmdidxEnumType = true

	RegisterEisierFieldCmdidxShift = 3
	RegisterEisierFieldCmdidxMask  = 0x8
)

// GetCmdidx Command Index Error Signal Enable
func (r *RegisterEisierType) GetCmdidx() RegisterEisierFieldCmdidxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldCmdidxMask) != 0
}

// SetCmdidx Command Index Error Signal Enable
func (r *RegisterEisierType) SetCmdidx(value RegisterEisierFieldCmdidxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldCmdidxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldCmdidxMask)
	}
}

type RegisterEisierFieldDatteoEnumType bool

const (
	// RegisterEisierFieldDatteoEnumMasked Masked
	RegisterEisierFieldDatteoEnumMasked RegisterEisierFieldDatteoEnumType = false

	// RegisterEisierFieldDatteoEnumEnabled Enabled
	RegisterEisierFieldDatteoEnumEnabled RegisterEisierFieldDatteoEnumType = true

	RegisterEisierFieldDatteoShift = 4
	RegisterEisierFieldDatteoMask  = 0x10
)

// GetDatteo Data Timeout Error Signal Enable
func (r *RegisterEisierType) GetDatteo() RegisterEisierFieldDatteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldDatteoMask) != 0
}

// SetDatteo Data Timeout Error Signal Enable
func (r *RegisterEisierType) SetDatteo(value RegisterEisierFieldDatteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldDatteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldDatteoMask)
	}
}

type RegisterEisierFieldDatcrcEnumType bool

const (
	// RegisterEisierFieldDatcrcEnumMasked Masked
	RegisterEisierFieldDatcrcEnumMasked RegisterEisierFieldDatcrcEnumType = false

	// RegisterEisierFieldDatcrcEnumEnabled Enabled
	RegisterEisierFieldDatcrcEnumEnabled RegisterEisierFieldDatcrcEnumType = true

	RegisterEisierFieldDatcrcShift = 5
	RegisterEisierFieldDatcrcMask  = 0x20
)

// GetDatcrc Data CRC Error Signal Enable
func (r *RegisterEisierType) GetDatcrc() RegisterEisierFieldDatcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldDatcrcMask) != 0
}

// SetDatcrc Data CRC Error Signal Enable
func (r *RegisterEisierType) SetDatcrc(value RegisterEisierFieldDatcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldDatcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldDatcrcMask)
	}
}

type RegisterEisierFieldDatendEnumType bool

const (
	// RegisterEisierFieldDatendEnumMasked Masked
	RegisterEisierFieldDatendEnumMasked RegisterEisierFieldDatendEnumType = false

	// RegisterEisierFieldDatendEnumEnabled Enabled
	RegisterEisierFieldDatendEnumEnabled RegisterEisierFieldDatendEnumType = true

	RegisterEisierFieldDatendShift = 6
	RegisterEisierFieldDatendMask  = 0x40
)

// GetDatend Data End Bit Error Signal Enable
func (r *RegisterEisierType) GetDatend() RegisterEisierFieldDatendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldDatendMask) != 0
}

// SetDatend Data End Bit Error Signal Enable
func (r *RegisterEisierType) SetDatend(value RegisterEisierFieldDatendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldDatendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldDatendMask)
	}
}

type RegisterEisierFieldCurlimEnumType bool

const (
	// RegisterEisierFieldCurlimEnumMasked Masked
	RegisterEisierFieldCurlimEnumMasked RegisterEisierFieldCurlimEnumType = false

	// RegisterEisierFieldCurlimEnumEnabled Enabled
	RegisterEisierFieldCurlimEnumEnabled RegisterEisierFieldCurlimEnumType = true

	RegisterEisierFieldCurlimShift = 7
	RegisterEisierFieldCurlimMask  = 0x80
)

// GetCurlim Current Limit Error Signal Enable
func (r *RegisterEisierType) GetCurlim() RegisterEisierFieldCurlimEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldCurlimMask) != 0
}

// SetCurlim Current Limit Error Signal Enable
func (r *RegisterEisierType) SetCurlim(value RegisterEisierFieldCurlimEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldCurlimMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldCurlimMask)
	}
}

type RegisterEisierFieldAcmdEnumType bool

const (
	// RegisterEisierFieldAcmdEnumMasked Masked
	RegisterEisierFieldAcmdEnumMasked RegisterEisierFieldAcmdEnumType = false

	// RegisterEisierFieldAcmdEnumEnabled Enabled
	RegisterEisierFieldAcmdEnumEnabled RegisterEisierFieldAcmdEnumType = true

	RegisterEisierFieldAcmdShift = 8
	RegisterEisierFieldAcmdMask  = 0x100
)

// GetAcmd Auto CMD Error Signal Enable
func (r *RegisterEisierType) GetAcmd() RegisterEisierFieldAcmdEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldAcmdMask) != 0
}

// SetAcmd Auto CMD Error Signal Enable
func (r *RegisterEisierType) SetAcmd(value RegisterEisierFieldAcmdEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldAcmdMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldAcmdMask)
	}
}

type RegisterEisierFieldAdmaEnumType bool

const (
	// RegisterEisierFieldAdmaEnumMasked Masked
	RegisterEisierFieldAdmaEnumMasked RegisterEisierFieldAdmaEnumType = false

	// RegisterEisierFieldAdmaEnumEnabled Enabled
	RegisterEisierFieldAdmaEnumEnabled RegisterEisierFieldAdmaEnumType = true

	RegisterEisierFieldAdmaShift = 9
	RegisterEisierFieldAdmaMask  = 0x200
)

// GetAdma ADMA Error Signal Enable
func (r *RegisterEisierType) GetAdma() RegisterEisierFieldAdmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldAdmaMask) != 0
}

// SetAdma ADMA Error Signal Enable
func (r *RegisterEisierType) SetAdma(value RegisterEisierFieldAdmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldAdmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldAdmaMask)
	}
}

const (
	RegisterEisierFieldEmmcbootaeShift = 12
	RegisterEisierFieldEmmcbootaeMask  = 0x1000
)

// GetEmmcbootae Boot Acknowledge Error Signal Enable
func (r *RegisterEisierType) GetEmmcbootae() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEisierFieldEmmcbootaeMask) != 0
}

// SetEmmcbootae Boot Acknowledge Error Signal Enable
func (r *RegisterEisierType) SetEmmcbootae(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEisierFieldEmmcbootaeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEisierFieldEmmcbootaeMask)
	}
}

// RegisterAcesrType Auto CMD Error Status
type RegisterAcesrType uint16

func (r *RegisterAcesrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterAcesrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterAcesrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterAcesrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterAcesrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterAcesrFieldAcmd12neEnumType bool

const (
	// RegisterAcesrFieldAcmd12neEnumExec Executed
	RegisterAcesrFieldAcmd12neEnumExec RegisterAcesrFieldAcmd12neEnumType = false

	// RegisterAcesrFieldAcmd12neEnumNot_exec Not executed
	RegisterAcesrFieldAcmd12neEnumNot_exec RegisterAcesrFieldAcmd12neEnumType = true

	RegisterAcesrFieldAcmd12neShift = 0
	RegisterAcesrFieldAcmd12neMask  = 0x1
)

// GetAcmd12ne Auto CMD12 Not Executed
func (r *RegisterAcesrType) GetAcmd12ne() RegisterAcesrFieldAcmd12neEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldAcmd12neMask) != 0
}

type RegisterAcesrFieldAcmdteoEnumType bool

const (
	// RegisterAcesrFieldAcmdteoEnumNo No error
	RegisterAcesrFieldAcmdteoEnumNo RegisterAcesrFieldAcmdteoEnumType = false

	// RegisterAcesrFieldAcmdteoEnumYes Timeout
	RegisterAcesrFieldAcmdteoEnumYes RegisterAcesrFieldAcmdteoEnumType = true

	RegisterAcesrFieldAcmdteoShift = 1
	RegisterAcesrFieldAcmdteoMask  = 0x2
)

// GetAcmdteo Auto CMD Timeout Error
func (r *RegisterAcesrType) GetAcmdteo() RegisterAcesrFieldAcmdteoEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldAcmdteoMask) != 0
}

type RegisterAcesrFieldAcmdcrcEnumType bool

const (
	// RegisterAcesrFieldAcmdcrcEnumNo No error
	RegisterAcesrFieldAcmdcrcEnumNo RegisterAcesrFieldAcmdcrcEnumType = false

	// RegisterAcesrFieldAcmdcrcEnumYes CRC Error Generated
	RegisterAcesrFieldAcmdcrcEnumYes RegisterAcesrFieldAcmdcrcEnumType = true

	RegisterAcesrFieldAcmdcrcShift = 2
	RegisterAcesrFieldAcmdcrcMask  = 0x4
)

// GetAcmdcrc Auto CMD CRC Error
func (r *RegisterAcesrType) GetAcmdcrc() RegisterAcesrFieldAcmdcrcEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldAcmdcrcMask) != 0
}

type RegisterAcesrFieldAcmdendEnumType bool

const (
	// RegisterAcesrFieldAcmdendEnumNo No error
	RegisterAcesrFieldAcmdendEnumNo RegisterAcesrFieldAcmdendEnumType = false

	// RegisterAcesrFieldAcmdendEnumYes End Bit Error Generated
	RegisterAcesrFieldAcmdendEnumYes RegisterAcesrFieldAcmdendEnumType = true

	RegisterAcesrFieldAcmdendShift = 3
	RegisterAcesrFieldAcmdendMask  = 0x8
)

// GetAcmdend Auto CMD End Bit Error
func (r *RegisterAcesrType) GetAcmdend() RegisterAcesrFieldAcmdendEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldAcmdendMask) != 0
}

type RegisterAcesrFieldAcmdidxEnumType bool

const (
	// RegisterAcesrFieldAcmdidxEnumNo No error
	RegisterAcesrFieldAcmdidxEnumNo RegisterAcesrFieldAcmdidxEnumType = false

	// RegisterAcesrFieldAcmdidxEnumYes Error
	RegisterAcesrFieldAcmdidxEnumYes RegisterAcesrFieldAcmdidxEnumType = true

	RegisterAcesrFieldAcmdidxShift = 4
	RegisterAcesrFieldAcmdidxMask  = 0x10
)

// GetAcmdidx Auto CMD Index Error
func (r *RegisterAcesrType) GetAcmdidx() RegisterAcesrFieldAcmdidxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldAcmdidxMask) != 0
}

type RegisterAcesrFieldCmdniEnumType bool

const (
	// RegisterAcesrFieldCmdniEnumOk No error
	RegisterAcesrFieldCmdniEnumOk RegisterAcesrFieldCmdniEnumType = false

	// RegisterAcesrFieldCmdniEnumNot_issued Not Issued
	RegisterAcesrFieldCmdniEnumNot_issued RegisterAcesrFieldCmdniEnumType = true

	RegisterAcesrFieldCmdniShift = 7
	RegisterAcesrFieldCmdniMask  = 0x80
)

// GetCmdni Command not Issued By Auto CMD12 Error
func (r *RegisterAcesrType) GetCmdni() RegisterAcesrFieldCmdniEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterAcesrFieldCmdniMask) != 0
}

// RegisterHc2rType Host Control 2
type RegisterHc2rType uint16

func (r *RegisterHc2rType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHc2rType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHc2rType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHc2rType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHc2rType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterHc2rFieldDefault_uhsmsEnumType uint8

const (
	// RegisterHc2rFieldDefaultuhsmsEnumSdr12 SDR12
	RegisterHc2rFieldDefaultuhsmsEnumSdr12 RegisterHc2rFieldDefault_uhsmsEnumType = 0x0

	// RegisterHc2rFieldDefaultuhsmsEnumSdr25 SDR25
	RegisterHc2rFieldDefaultuhsmsEnumSdr25 RegisterHc2rFieldDefault_uhsmsEnumType = 0x1

	// RegisterHc2rFieldDefaultuhsmsEnumSdr50 SDR50
	RegisterHc2rFieldDefaultuhsmsEnumSdr50 RegisterHc2rFieldDefault_uhsmsEnumType = 0x2

	// RegisterHc2rFieldDefaultuhsmsEnumSdr104 SDR104
	RegisterHc2rFieldDefaultuhsmsEnumSdr104 RegisterHc2rFieldDefault_uhsmsEnumType = 0x3

	// RegisterHc2rFieldDefaultuhsmsEnumDdr50 DDR50
	RegisterHc2rFieldDefaultuhsmsEnumDdr50 RegisterHc2rFieldDefault_uhsmsEnumType = 0x4

	RegisterHc2rFieldDefaultuhsmsShift = 0
	RegisterHc2rFieldDefaultuhsmsMask  = 0x7
)

// GetDefaultuhsms UHS Mode Select
func (r *RegisterHc2rType) GetDefaultuhsms() RegisterHc2rFieldDefault_uhsmsEnumType {
	return RegisterHc2rFieldDefault_uhsmsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldDefaultuhsmsMask) >> RegisterHc2rFieldDefaultuhsmsShift)
}

// SetDefaultuhsms UHS Mode Select
func (r *RegisterHc2rType) SetDefaultuhsms(value RegisterHc2rFieldDefault_uhsmsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldDefaultuhsmsMask)|(uint16(value)<<RegisterHc2rFieldDefaultuhsmsShift))
}

type RegisterHc2rFieldEmmc_hs200enEnumType uint8

const (
	// RegisterHc2rFieldEmmchs200enEnumSdr12 SDR12
	RegisterHc2rFieldEmmchs200enEnumSdr12 RegisterHc2rFieldEmmc_hs200enEnumType = 0x0

	// RegisterHc2rFieldEmmchs200enEnumSdr25 SDR25
	RegisterHc2rFieldEmmchs200enEnumSdr25 RegisterHc2rFieldEmmc_hs200enEnumType = 0x1

	// RegisterHc2rFieldEmmchs200enEnumSdr50 SDR50
	RegisterHc2rFieldEmmchs200enEnumSdr50 RegisterHc2rFieldEmmc_hs200enEnumType = 0x2

	// RegisterHc2rFieldEmmchs200enEnumSdr104 SDR104
	RegisterHc2rFieldEmmchs200enEnumSdr104 RegisterHc2rFieldEmmc_hs200enEnumType = 0x3

	// RegisterHc2rFieldEmmchs200enEnumDdr50 DDR50
	RegisterHc2rFieldEmmchs200enEnumDdr50 RegisterHc2rFieldEmmc_hs200enEnumType = 0x4

	RegisterHc2rFieldEmmchs200enShift = 0
	RegisterHc2rFieldEmmchs200enMask  = 0xf
)

// GetEmmchs200en HS200 Mode Enable
func (r *RegisterHc2rType) GetEmmchs200en() RegisterHc2rFieldEmmc_hs200enEnumType {
	return RegisterHc2rFieldEmmc_hs200enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldEmmchs200enMask) >> RegisterHc2rFieldEmmchs200enShift)
}

// SetEmmchs200en HS200 Mode Enable
func (r *RegisterHc2rType) SetEmmchs200en(value RegisterHc2rFieldEmmc_hs200enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldEmmchs200enMask)|(uint16(value)<<RegisterHc2rFieldEmmchs200enShift))
}

type RegisterHc2rFieldDefault_vs18enEnumType bool

const (
	// RegisterHc2rFieldDefaultvs18enEnumS33v 3.3V Signaling
	RegisterHc2rFieldDefaultvs18enEnumS33v RegisterHc2rFieldDefault_vs18enEnumType = false

	// RegisterHc2rFieldDefaultvs18enEnumS18v 1.8V Signaling
	RegisterHc2rFieldDefaultvs18enEnumS18v RegisterHc2rFieldDefault_vs18enEnumType = true

	RegisterHc2rFieldDefaultvs18enShift = 3
	RegisterHc2rFieldDefaultvs18enMask  = 0x8
)

// GetDefaultvs18en 1.8V Signaling Enable
func (r *RegisterHc2rType) GetDefaultvs18en() RegisterHc2rFieldDefault_vs18enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldDefaultvs18enMask) != 0
}

// SetDefaultvs18en 1.8V Signaling Enable
func (r *RegisterHc2rType) SetDefaultvs18en(value RegisterHc2rFieldDefault_vs18enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterHc2rFieldDefaultvs18enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldDefaultvs18enMask)
	}
}

type RegisterHc2rFieldDrvselEnumType uint8

const (
	// RegisterHc2rFieldDrvselEnumB Driver Type B is Selected (Default)
	RegisterHc2rFieldDrvselEnumB RegisterHc2rFieldDrvselEnumType = 0x0

	// RegisterHc2rFieldDrvselEnumA Driver Type A is Selected
	RegisterHc2rFieldDrvselEnumA RegisterHc2rFieldDrvselEnumType = 0x1

	// RegisterHc2rFieldDrvselEnumC Driver Type C is Selected
	RegisterHc2rFieldDrvselEnumC RegisterHc2rFieldDrvselEnumType = 0x2

	// RegisterHc2rFieldDrvselEnumD Driver Type D is Selected
	RegisterHc2rFieldDrvselEnumD RegisterHc2rFieldDrvselEnumType = 0x3

	RegisterHc2rFieldDrvselShift = 4
	RegisterHc2rFieldDrvselMask  = 0x30
)

// GetDrvsel Driver Strength Select
func (r *RegisterHc2rType) GetDrvsel() RegisterHc2rFieldDrvselEnumType {
	return RegisterHc2rFieldDrvselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldDrvselMask) >> RegisterHc2rFieldDrvselShift)
}

// SetDrvsel Driver Strength Select
func (r *RegisterHc2rType) SetDrvsel(value RegisterHc2rFieldDrvselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldDrvselMask)|(uint16(value)<<RegisterHc2rFieldDrvselShift))
}

type RegisterHc2rFieldExtunEnumType bool

const (
	// RegisterHc2rFieldExtunEnumNo Not Tuned or Tuning Completed
	RegisterHc2rFieldExtunEnumNo RegisterHc2rFieldExtunEnumType = false

	// RegisterHc2rFieldExtunEnumRequested Execute Tuning
	RegisterHc2rFieldExtunEnumRequested RegisterHc2rFieldExtunEnumType = true

	RegisterHc2rFieldExtunShift = 6
	RegisterHc2rFieldExtunMask  = 0x40
)

// GetExtun Execute Tuning
func (r *RegisterHc2rType) GetExtun() RegisterHc2rFieldExtunEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldExtunMask) != 0
}

// SetExtun Execute Tuning
func (r *RegisterHc2rType) SetExtun(value RegisterHc2rFieldExtunEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterHc2rFieldExtunMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldExtunMask)
	}
}

type RegisterHc2rFieldSlckselEnumType bool

const (
	// RegisterHc2rFieldSlckselEnumFixed Fixed clock is used to sample data
	RegisterHc2rFieldSlckselEnumFixed RegisterHc2rFieldSlckselEnumType = false

	// RegisterHc2rFieldSlckselEnumTuned Tuned clock is used to sample data
	RegisterHc2rFieldSlckselEnumTuned RegisterHc2rFieldSlckselEnumType = true

	RegisterHc2rFieldSlckselShift = 7
	RegisterHc2rFieldSlckselMask  = 0x80
)

// GetSlcksel Sampling Clock Select
func (r *RegisterHc2rType) GetSlcksel() RegisterHc2rFieldSlckselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldSlckselMask) != 0
}

// SetSlcksel Sampling Clock Select
func (r *RegisterHc2rType) SetSlcksel(value RegisterHc2rFieldSlckselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterHc2rFieldSlckselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldSlckselMask)
	}
}

type RegisterHc2rFieldDefault_asintenEnumType bool

const (
	// RegisterHc2rFieldDefaultasintenEnumDisabled Disabled
	RegisterHc2rFieldDefaultasintenEnumDisabled RegisterHc2rFieldDefault_asintenEnumType = false

	// RegisterHc2rFieldDefaultasintenEnumEnabled Enabled
	RegisterHc2rFieldDefaultasintenEnumEnabled RegisterHc2rFieldDefault_asintenEnumType = true

	RegisterHc2rFieldDefaultasintenShift = 14
	RegisterHc2rFieldDefaultasintenMask  = 0x4000
)

// GetDefaultasinten Asynchronous Interrupt Enable
func (r *RegisterHc2rType) GetDefaultasinten() RegisterHc2rFieldDefault_asintenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldDefaultasintenMask) != 0
}

// SetDefaultasinten Asynchronous Interrupt Enable
func (r *RegisterHc2rType) SetDefaultasinten(value RegisterHc2rFieldDefault_asintenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterHc2rFieldDefaultasintenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldDefaultasintenMask)
	}
}

type RegisterHc2rFieldPvalenEnumType bool

const (
	// RegisterHc2rFieldPvalenEnumHost SDCLK and Driver Strength are controlled by Host Controller
	RegisterHc2rFieldPvalenEnumHost RegisterHc2rFieldPvalenEnumType = false

	// RegisterHc2rFieldPvalenEnumAuto Automatic Selection by Preset Value is Enabled
	RegisterHc2rFieldPvalenEnumAuto RegisterHc2rFieldPvalenEnumType = true

	RegisterHc2rFieldPvalenShift = 15
	RegisterHc2rFieldPvalenMask  = 0x8000
)

// GetPvalen Preset Value Enable
func (r *RegisterHc2rType) GetPvalen() RegisterHc2rFieldPvalenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterHc2rFieldPvalenMask) != 0
}

// SetPvalen Preset Value Enable
func (r *RegisterHc2rType) SetPvalen(value RegisterHc2rFieldPvalenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterHc2rFieldPvalenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterHc2rFieldPvalenMask)
	}
}

// RegisterCa0rType Capabilities 0
type RegisterCa0rType uint32

func (r *RegisterCa0rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCa0rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCa0rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCa0rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCa0rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCa0rFieldTeoclkfEnumType uint8

const (
	// RegisterCa0rFieldTeoclkfEnumOther Get information via another method
	RegisterCa0rFieldTeoclkfEnumOther RegisterCa0rFieldTeoclkfEnumType = 0x0

	RegisterCa0rFieldTeoclkfShift = 0
	RegisterCa0rFieldTeoclkfMask  = 0x3f
)

// GetTeoclkf Timeout Clock Frequency
func (r *RegisterCa0rType) GetTeoclkf() RegisterCa0rFieldTeoclkfEnumType {
	return RegisterCa0rFieldTeoclkfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldTeoclkfMask) >> RegisterCa0rFieldTeoclkfShift)
}

type RegisterCa0rFieldTeoclkuEnumType bool

const (
	// RegisterCa0rFieldTeoclkuEnumKhz KHz
	RegisterCa0rFieldTeoclkuEnumKhz RegisterCa0rFieldTeoclkuEnumType = false

	// RegisterCa0rFieldTeoclkuEnumMhz MHz
	RegisterCa0rFieldTeoclkuEnumMhz RegisterCa0rFieldTeoclkuEnumType = true

	RegisterCa0rFieldTeoclkuShift = 7
	RegisterCa0rFieldTeoclkuMask  = 0x80
)

// GetTeoclku Timeout Clock Unit
func (r *RegisterCa0rType) GetTeoclku() RegisterCa0rFieldTeoclkuEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldTeoclkuMask) != 0
}

type RegisterCa0rFieldBaseclkfEnumType uint8

const (
	// RegisterCa0rFieldBaseclkfEnumOther Get information via another method
	RegisterCa0rFieldBaseclkfEnumOther RegisterCa0rFieldBaseclkfEnumType = 0x0

	RegisterCa0rFieldBaseclkfShift = 8
	RegisterCa0rFieldBaseclkfMask  = 0xff00
)

// GetBaseclkf Base Clock Frequency
func (r *RegisterCa0rType) GetBaseclkf() RegisterCa0rFieldBaseclkfEnumType {
	return RegisterCa0rFieldBaseclkfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldBaseclkfMask) >> RegisterCa0rFieldBaseclkfShift)
}

type RegisterCa0rFieldMaxblklEnumType uint8

const (
	// RegisterCa0rFieldMaxblklEnumV_512 512 bytes
	RegisterCa0rFieldMaxblklEnumV_512 RegisterCa0rFieldMaxblklEnumType = 0x0

	// RegisterCa0rFieldMaxblklEnumV_1024 1024 bytes
	RegisterCa0rFieldMaxblklEnumV_1024 RegisterCa0rFieldMaxblklEnumType = 0x1

	// RegisterCa0rFieldMaxblklEnumV_2048 2048 bytes
	RegisterCa0rFieldMaxblklEnumV_2048 RegisterCa0rFieldMaxblklEnumType = 0x2

	RegisterCa0rFieldMaxblklShift = 16
	RegisterCa0rFieldMaxblklMask  = 0x30000
)

// GetMaxblkl Max Block Length
func (r *RegisterCa0rType) GetMaxblkl() RegisterCa0rFieldMaxblklEnumType {
	return RegisterCa0rFieldMaxblklEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldMaxblklMask) >> RegisterCa0rFieldMaxblklShift)
}

type RegisterCa0rFieldEd8supEnumType bool

const (
	// RegisterCa0rFieldEd8supEnumNo 8-bit Bus Width not Supported
	RegisterCa0rFieldEd8supEnumNo RegisterCa0rFieldEd8supEnumType = false

	// RegisterCa0rFieldEd8supEnumYes 8-bit Bus Width Supported
	RegisterCa0rFieldEd8supEnumYes RegisterCa0rFieldEd8supEnumType = true

	RegisterCa0rFieldEd8supShift = 18
	RegisterCa0rFieldEd8supMask  = 0x40000
)

// GetEd8sup 8-bit Support for Embedded Device
func (r *RegisterCa0rType) GetEd8sup() RegisterCa0rFieldEd8supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldEd8supMask) != 0
}

type RegisterCa0rFieldAdma2supEnumType bool

const (
	// RegisterCa0rFieldAdma2supEnumNo ADMA2 not Supported
	RegisterCa0rFieldAdma2supEnumNo RegisterCa0rFieldAdma2supEnumType = false

	// RegisterCa0rFieldAdma2supEnumYes ADMA2 Supported
	RegisterCa0rFieldAdma2supEnumYes RegisterCa0rFieldAdma2supEnumType = true

	RegisterCa0rFieldAdma2supShift = 19
	RegisterCa0rFieldAdma2supMask  = 0x80000
)

// GetAdma2sup ADMA2 Support
func (r *RegisterCa0rType) GetAdma2sup() RegisterCa0rFieldAdma2supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldAdma2supMask) != 0
}

type RegisterCa0rFieldHssupEnumType bool

const (
	// RegisterCa0rFieldHssupEnumNo High Speed not Supported
	RegisterCa0rFieldHssupEnumNo RegisterCa0rFieldHssupEnumType = false

	// RegisterCa0rFieldHssupEnumYes High Speed Supported
	RegisterCa0rFieldHssupEnumYes RegisterCa0rFieldHssupEnumType = true

	RegisterCa0rFieldHssupShift = 21
	RegisterCa0rFieldHssupMask  = 0x200000
)

// GetHssup High Speed Support
func (r *RegisterCa0rType) GetHssup() RegisterCa0rFieldHssupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldHssupMask) != 0
}

type RegisterCa0rFieldSdmasupEnumType bool

const (
	// RegisterCa0rFieldSdmasupEnumNo SDMA not Supported
	RegisterCa0rFieldSdmasupEnumNo RegisterCa0rFieldSdmasupEnumType = false

	// RegisterCa0rFieldSdmasupEnumYes SDMA Supported
	RegisterCa0rFieldSdmasupEnumYes RegisterCa0rFieldSdmasupEnumType = true

	RegisterCa0rFieldSdmasupShift = 22
	RegisterCa0rFieldSdmasupMask  = 0x400000
)

// GetSdmasup SDMA Support
func (r *RegisterCa0rType) GetSdmasup() RegisterCa0rFieldSdmasupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldSdmasupMask) != 0
}

type RegisterCa0rFieldSrsupEnumType bool

const (
	// RegisterCa0rFieldSrsupEnumNo Suspend/Resume not Supported
	RegisterCa0rFieldSrsupEnumNo RegisterCa0rFieldSrsupEnumType = false

	// RegisterCa0rFieldSrsupEnumYes Suspend/Resume Supported
	RegisterCa0rFieldSrsupEnumYes RegisterCa0rFieldSrsupEnumType = true

	RegisterCa0rFieldSrsupShift = 23
	RegisterCa0rFieldSrsupMask  = 0x800000
)

// GetSrsup Suspend/Resume Support
func (r *RegisterCa0rType) GetSrsup() RegisterCa0rFieldSrsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldSrsupMask) != 0
}

type RegisterCa0rFieldV33vsupEnumType bool

const (
	// RegisterCa0rFieldV33vsupEnumNo 3.3V Not Supported
	RegisterCa0rFieldV33vsupEnumNo RegisterCa0rFieldV33vsupEnumType = false

	// RegisterCa0rFieldV33vsupEnumYes 3.3V Supported
	RegisterCa0rFieldV33vsupEnumYes RegisterCa0rFieldV33vsupEnumType = true

	RegisterCa0rFieldV33vsupShift = 24
	RegisterCa0rFieldV33vsupMask  = 0x1000000
)

// GetV33vsup Voltage Support 3.3V
func (r *RegisterCa0rType) GetV33vsup() RegisterCa0rFieldV33vsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldV33vsupMask) != 0
}

type RegisterCa0rFieldV30vsupEnumType bool

const (
	// RegisterCa0rFieldV30vsupEnumNo 3.0V Not Supported
	RegisterCa0rFieldV30vsupEnumNo RegisterCa0rFieldV30vsupEnumType = false

	// RegisterCa0rFieldV30vsupEnumYes 3.0V Supported
	RegisterCa0rFieldV30vsupEnumYes RegisterCa0rFieldV30vsupEnumType = true

	RegisterCa0rFieldV30vsupShift = 25
	RegisterCa0rFieldV30vsupMask  = 0x2000000
)

// GetV30vsup Voltage Support 3.0V
func (r *RegisterCa0rType) GetV30vsup() RegisterCa0rFieldV30vsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldV30vsupMask) != 0
}

type RegisterCa0rFieldV18vsupEnumType bool

const (
	// RegisterCa0rFieldV18vsupEnumNo 1.8V Not Supported
	RegisterCa0rFieldV18vsupEnumNo RegisterCa0rFieldV18vsupEnumType = false

	// RegisterCa0rFieldV18vsupEnumYes 1.8V Supported
	RegisterCa0rFieldV18vsupEnumYes RegisterCa0rFieldV18vsupEnumType = true

	RegisterCa0rFieldV18vsupShift = 26
	RegisterCa0rFieldV18vsupMask  = 0x4000000
)

// GetV18vsup Voltage Support 1.8V
func (r *RegisterCa0rType) GetV18vsup() RegisterCa0rFieldV18vsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldV18vsupMask) != 0
}

type RegisterCa0rFieldSb64supEnumType bool

const (
	// RegisterCa0rFieldSb64supEnumNo 32-bit Address Descriptors and System Bus
	RegisterCa0rFieldSb64supEnumNo RegisterCa0rFieldSb64supEnumType = false

	// RegisterCa0rFieldSb64supEnumYes 64-bit Address Descriptors and System Bus
	RegisterCa0rFieldSb64supEnumYes RegisterCa0rFieldSb64supEnumType = true

	RegisterCa0rFieldSb64supShift = 28
	RegisterCa0rFieldSb64supMask  = 0x10000000
)

// GetSb64sup 64-Bit System Bus Support
func (r *RegisterCa0rType) GetSb64sup() RegisterCa0rFieldSb64supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldSb64supMask) != 0
}

type RegisterCa0rFieldAsintsupEnumType bool

const (
	// RegisterCa0rFieldAsintsupEnumNo Asynchronous Interrupt not Supported
	RegisterCa0rFieldAsintsupEnumNo RegisterCa0rFieldAsintsupEnumType = false

	// RegisterCa0rFieldAsintsupEnumYes Asynchronous Interrupt supported
	RegisterCa0rFieldAsintsupEnumYes RegisterCa0rFieldAsintsupEnumType = true

	RegisterCa0rFieldAsintsupShift = 29
	RegisterCa0rFieldAsintsupMask  = 0x20000000
)

// GetAsintsup Asynchronous Interrupt Support
func (r *RegisterCa0rType) GetAsintsup() RegisterCa0rFieldAsintsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldAsintsupMask) != 0
}

type RegisterCa0rFieldSltypeEnumType uint8

const (
	// RegisterCa0rFieldSltypeEnumRemovable Removable Card Slot
	RegisterCa0rFieldSltypeEnumRemovable RegisterCa0rFieldSltypeEnumType = 0x0

	// RegisterCa0rFieldSltypeEnumEmbedded Embedded Slot for One Device
	RegisterCa0rFieldSltypeEnumEmbedded RegisterCa0rFieldSltypeEnumType = 0x1

	RegisterCa0rFieldSltypeShift = 30
	RegisterCa0rFieldSltypeMask  = 0xc0000000
)

// GetSltype Slot Type
func (r *RegisterCa0rType) GetSltype() RegisterCa0rFieldSltypeEnumType {
	return RegisterCa0rFieldSltypeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa0rFieldSltypeMask) >> RegisterCa0rFieldSltypeShift)
}

// RegisterCa1rType Capabilities 1
type RegisterCa1rType uint32

func (r *RegisterCa1rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCa1rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCa1rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCa1rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCa1rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCa1rFieldSdr50supEnumType bool

const (
	// RegisterCa1rFieldSdr50supEnumNo SDR50 is Not Supported
	RegisterCa1rFieldSdr50supEnumNo RegisterCa1rFieldSdr50supEnumType = false

	// RegisterCa1rFieldSdr50supEnumYes SDR50 is Supported
	RegisterCa1rFieldSdr50supEnumYes RegisterCa1rFieldSdr50supEnumType = true

	RegisterCa1rFieldSdr50supShift = 0
	RegisterCa1rFieldSdr50supMask  = 0x1
)

// GetSdr50sup SDR50 Support
func (r *RegisterCa1rType) GetSdr50sup() RegisterCa1rFieldSdr50supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldSdr50supMask) != 0
}

type RegisterCa1rFieldSdr104supEnumType bool

const (
	// RegisterCa1rFieldSdr104supEnumNo SDR104 is Not Supported
	RegisterCa1rFieldSdr104supEnumNo RegisterCa1rFieldSdr104supEnumType = false

	// RegisterCa1rFieldSdr104supEnumYes SDR104 is Supported
	RegisterCa1rFieldSdr104supEnumYes RegisterCa1rFieldSdr104supEnumType = true

	RegisterCa1rFieldSdr104supShift = 1
	RegisterCa1rFieldSdr104supMask  = 0x2
)

// GetSdr104sup SDR104 Support
func (r *RegisterCa1rType) GetSdr104sup() RegisterCa1rFieldSdr104supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldSdr104supMask) != 0
}

type RegisterCa1rFieldDdr50supEnumType bool

const (
	// RegisterCa1rFieldDdr50supEnumNo DDR50 is Not Supported
	RegisterCa1rFieldDdr50supEnumNo RegisterCa1rFieldDdr50supEnumType = false

	// RegisterCa1rFieldDdr50supEnumYes DDR50 is Supported
	RegisterCa1rFieldDdr50supEnumYes RegisterCa1rFieldDdr50supEnumType = true

	RegisterCa1rFieldDdr50supShift = 2
	RegisterCa1rFieldDdr50supMask  = 0x4
)

// GetDdr50sup DDR50 Support
func (r *RegisterCa1rType) GetDdr50sup() RegisterCa1rFieldDdr50supEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldDdr50supMask) != 0
}

type RegisterCa1rFieldDrvasupEnumType bool

const (
	// RegisterCa1rFieldDrvasupEnumNo Driver Type A is Not Supported
	RegisterCa1rFieldDrvasupEnumNo RegisterCa1rFieldDrvasupEnumType = false

	// RegisterCa1rFieldDrvasupEnumYes Driver Type A is Supported
	RegisterCa1rFieldDrvasupEnumYes RegisterCa1rFieldDrvasupEnumType = true

	RegisterCa1rFieldDrvasupShift = 4
	RegisterCa1rFieldDrvasupMask  = 0x10
)

// GetDrvasup Driver Type A Support
func (r *RegisterCa1rType) GetDrvasup() RegisterCa1rFieldDrvasupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldDrvasupMask) != 0
}

type RegisterCa1rFieldDrvcsupEnumType bool

const (
	// RegisterCa1rFieldDrvcsupEnumNo Driver Type C is Not Supported
	RegisterCa1rFieldDrvcsupEnumNo RegisterCa1rFieldDrvcsupEnumType = false

	// RegisterCa1rFieldDrvcsupEnumYes Driver Type C is Supported
	RegisterCa1rFieldDrvcsupEnumYes RegisterCa1rFieldDrvcsupEnumType = true

	RegisterCa1rFieldDrvcsupShift = 5
	RegisterCa1rFieldDrvcsupMask  = 0x20
)

// GetDrvcsup Driver Type C Support
func (r *RegisterCa1rType) GetDrvcsup() RegisterCa1rFieldDrvcsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldDrvcsupMask) != 0
}

type RegisterCa1rFieldDrvdsupEnumType bool

const (
	// RegisterCa1rFieldDrvdsupEnumNo Driver Type D is Not Supported
	RegisterCa1rFieldDrvdsupEnumNo RegisterCa1rFieldDrvdsupEnumType = false

	// RegisterCa1rFieldDrvdsupEnumYes Driver Type D is Supported
	RegisterCa1rFieldDrvdsupEnumYes RegisterCa1rFieldDrvdsupEnumType = true

	RegisterCa1rFieldDrvdsupShift = 6
	RegisterCa1rFieldDrvdsupMask  = 0x40
)

// GetDrvdsup Driver Type D Support
func (r *RegisterCa1rType) GetDrvdsup() RegisterCa1rFieldDrvdsupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldDrvdsupMask) != 0
}

type RegisterCa1rFieldTcntrtEnumType uint8

const (
	// RegisterCa1rFieldTcntrtEnumDisabled Re-Tuning Timer disabled
	RegisterCa1rFieldTcntrtEnumDisabled RegisterCa1rFieldTcntrtEnumType = 0x0

	// RegisterCa1rFieldTcntrtEnumV_1s 1 second
	RegisterCa1rFieldTcntrtEnumV_1s RegisterCa1rFieldTcntrtEnumType = 0x1

	// RegisterCa1rFieldTcntrtEnumV_2s 2 seconds
	RegisterCa1rFieldTcntrtEnumV_2s RegisterCa1rFieldTcntrtEnumType = 0x2

	// RegisterCa1rFieldTcntrtEnumV_4s 4 seconds
	RegisterCa1rFieldTcntrtEnumV_4s RegisterCa1rFieldTcntrtEnumType = 0x3

	// RegisterCa1rFieldTcntrtEnumV_8s 8 seconds
	RegisterCa1rFieldTcntrtEnumV_8s RegisterCa1rFieldTcntrtEnumType = 0x4

	// RegisterCa1rFieldTcntrtEnumV_16s 16 seconds
	RegisterCa1rFieldTcntrtEnumV_16s RegisterCa1rFieldTcntrtEnumType = 0x5

	// RegisterCa1rFieldTcntrtEnumV_32s 32 seconds
	RegisterCa1rFieldTcntrtEnumV_32s RegisterCa1rFieldTcntrtEnumType = 0x6

	// RegisterCa1rFieldTcntrtEnumV_64s 64 seconds
	RegisterCa1rFieldTcntrtEnumV_64s RegisterCa1rFieldTcntrtEnumType = 0x7

	// RegisterCa1rFieldTcntrtEnumV_128s 128 seconds
	RegisterCa1rFieldTcntrtEnumV_128s RegisterCa1rFieldTcntrtEnumType = 0x8

	// RegisterCa1rFieldTcntrtEnumV_256s 256 seconds
	RegisterCa1rFieldTcntrtEnumV_256s RegisterCa1rFieldTcntrtEnumType = 0x9

	// RegisterCa1rFieldTcntrtEnumV_512s 512 seconds
	RegisterCa1rFieldTcntrtEnumV_512s RegisterCa1rFieldTcntrtEnumType = 0xa

	// RegisterCa1rFieldTcntrtEnumV_1024s 1024 seconds
	RegisterCa1rFieldTcntrtEnumV_1024s RegisterCa1rFieldTcntrtEnumType = 0xb

	// RegisterCa1rFieldTcntrtEnumOther Get information from other source
	RegisterCa1rFieldTcntrtEnumOther RegisterCa1rFieldTcntrtEnumType = 0xf

	RegisterCa1rFieldTcntrtShift = 8
	RegisterCa1rFieldTcntrtMask  = 0xf00
)

// GetTcntrt Timer Count for Re-Tuning
func (r *RegisterCa1rType) GetTcntrt() RegisterCa1rFieldTcntrtEnumType {
	return RegisterCa1rFieldTcntrtEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldTcntrtMask) >> RegisterCa1rFieldTcntrtShift)
}

type RegisterCa1rFieldTsdr50EnumType bool

const (
	// RegisterCa1rFieldTsdr50EnumNo SDR50 does not require tuning
	RegisterCa1rFieldTsdr50EnumNo RegisterCa1rFieldTsdr50EnumType = false

	// RegisterCa1rFieldTsdr50EnumYes SDR50 requires tuning
	RegisterCa1rFieldTsdr50EnumYes RegisterCa1rFieldTsdr50EnumType = true

	RegisterCa1rFieldTsdr50Shift = 13
	RegisterCa1rFieldTsdr50Mask  = 0x2000
)

// GetTsdr50 Use Tuning for SDR50
func (r *RegisterCa1rType) GetTsdr50() RegisterCa1rFieldTsdr50EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldTsdr50Mask) != 0
}

type RegisterCa1rFieldClkmultEnumType uint8

const (
	// RegisterCa1rFieldClkmultEnumNo Clock Multiplier is Not Supported
	RegisterCa1rFieldClkmultEnumNo RegisterCa1rFieldClkmultEnumType = 0x0

	RegisterCa1rFieldClkmultShift = 16
	RegisterCa1rFieldClkmultMask  = 0xff0000
)

// GetClkmult Clock Multiplier
func (r *RegisterCa1rType) GetClkmult() RegisterCa1rFieldClkmultEnumType {
	return RegisterCa1rFieldClkmultEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCa1rFieldClkmultMask) >> RegisterCa1rFieldClkmultShift)
}

// RegisterMccarType Maximum Current Capabilities
type RegisterMccarType uint32

func (r *RegisterMccarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMccarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMccarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMccarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMccarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMccarFieldMaxcur33vEnumType uint8

const (
	// RegisterMccarFieldMaxcur33vEnumOther Get information via another method
	RegisterMccarFieldMaxcur33vEnumOther RegisterMccarFieldMaxcur33vEnumType = 0x0

	// RegisterMccarFieldMaxcur33vEnumV_4ma 4mA
	RegisterMccarFieldMaxcur33vEnumV_4ma RegisterMccarFieldMaxcur33vEnumType = 0x1

	// RegisterMccarFieldMaxcur33vEnumV_8ma 8mA
	RegisterMccarFieldMaxcur33vEnumV_8ma RegisterMccarFieldMaxcur33vEnumType = 0x2

	// RegisterMccarFieldMaxcur33vEnumV_12ma 12mA
	RegisterMccarFieldMaxcur33vEnumV_12ma RegisterMccarFieldMaxcur33vEnumType = 0x3

	RegisterMccarFieldMaxcur33vShift = 0
	RegisterMccarFieldMaxcur33vMask  = 0xff
)

// GetMaxcur33v Maximum Current for 3.3V
func (r *RegisterMccarType) GetMaxcur33v() RegisterMccarFieldMaxcur33vEnumType {
	return RegisterMccarFieldMaxcur33vEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMccarFieldMaxcur33vMask) >> RegisterMccarFieldMaxcur33vShift)
}

type RegisterMccarFieldMaxcur30vEnumType uint8

const (
	// RegisterMccarFieldMaxcur30vEnumOther Get information via another method
	RegisterMccarFieldMaxcur30vEnumOther RegisterMccarFieldMaxcur30vEnumType = 0x0

	// RegisterMccarFieldMaxcur30vEnumV_4ma 4mA
	RegisterMccarFieldMaxcur30vEnumV_4ma RegisterMccarFieldMaxcur30vEnumType = 0x1

	// RegisterMccarFieldMaxcur30vEnumV_8ma 8mA
	RegisterMccarFieldMaxcur30vEnumV_8ma RegisterMccarFieldMaxcur30vEnumType = 0x2

	// RegisterMccarFieldMaxcur30vEnumV_12ma 12mA
	RegisterMccarFieldMaxcur30vEnumV_12ma RegisterMccarFieldMaxcur30vEnumType = 0x3

	RegisterMccarFieldMaxcur30vShift = 8
	RegisterMccarFieldMaxcur30vMask  = 0xff00
)

// GetMaxcur30v Maximum Current for 3.0V
func (r *RegisterMccarType) GetMaxcur30v() RegisterMccarFieldMaxcur30vEnumType {
	return RegisterMccarFieldMaxcur30vEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMccarFieldMaxcur30vMask) >> RegisterMccarFieldMaxcur30vShift)
}

type RegisterMccarFieldMaxcur18vEnumType uint8

const (
	// RegisterMccarFieldMaxcur18vEnumOther Get information via another method
	RegisterMccarFieldMaxcur18vEnumOther RegisterMccarFieldMaxcur18vEnumType = 0x0

	// RegisterMccarFieldMaxcur18vEnumV_4ma 4mA
	RegisterMccarFieldMaxcur18vEnumV_4ma RegisterMccarFieldMaxcur18vEnumType = 0x1

	// RegisterMccarFieldMaxcur18vEnumV_8ma 8mA
	RegisterMccarFieldMaxcur18vEnumV_8ma RegisterMccarFieldMaxcur18vEnumType = 0x2

	// RegisterMccarFieldMaxcur18vEnumV_12ma 12mA
	RegisterMccarFieldMaxcur18vEnumV_12ma RegisterMccarFieldMaxcur18vEnumType = 0x3

	RegisterMccarFieldMaxcur18vShift = 16
	RegisterMccarFieldMaxcur18vMask  = 0xff0000
)

// GetMaxcur18v Maximum Current for 1.8V
func (r *RegisterMccarType) GetMaxcur18v() RegisterMccarFieldMaxcur18vEnumType {
	return RegisterMccarFieldMaxcur18vEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMccarFieldMaxcur18vMask) >> RegisterMccarFieldMaxcur18vShift)
}

// RegisterFeracesType Force Event for Auto CMD Error Status
type RegisterFeracesType uint16

func (r *RegisterFeracesType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFeracesType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFeracesType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFeracesType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFeracesType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFeracesFieldAcmd12neEnumType bool

const (
	// RegisterFeracesFieldAcmd12neEnumNo No Interrupt
	RegisterFeracesFieldAcmd12neEnumNo RegisterFeracesFieldAcmd12neEnumType = false

	// RegisterFeracesFieldAcmd12neEnumYes Interrupt is generated
	RegisterFeracesFieldAcmd12neEnumYes RegisterFeracesFieldAcmd12neEnumType = true

	RegisterFeracesFieldAcmd12neShift = 0
	RegisterFeracesFieldAcmd12neMask  = 0x1
)

// SetAcmd12ne Force Event for Auto CMD12 Not Executed
func (r *RegisterFeracesType) SetAcmd12ne(value RegisterFeracesFieldAcmd12neEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldAcmd12neMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldAcmd12neMask)
	}
}

type RegisterFeracesFieldAcmdteoEnumType bool

const (
	// RegisterFeracesFieldAcmdteoEnumNo No Interrupt
	RegisterFeracesFieldAcmdteoEnumNo RegisterFeracesFieldAcmdteoEnumType = false

	// RegisterFeracesFieldAcmdteoEnumYes Interrupt is generated
	RegisterFeracesFieldAcmdteoEnumYes RegisterFeracesFieldAcmdteoEnumType = true

	RegisterFeracesFieldAcmdteoShift = 1
	RegisterFeracesFieldAcmdteoMask  = 0x2
)

// SetAcmdteo Force Event for Auto CMD Timeout Error
func (r *RegisterFeracesType) SetAcmdteo(value RegisterFeracesFieldAcmdteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldAcmdteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldAcmdteoMask)
	}
}

type RegisterFeracesFieldAcmdcrcEnumType bool

const (
	// RegisterFeracesFieldAcmdcrcEnumNo No Interrupt
	RegisterFeracesFieldAcmdcrcEnumNo RegisterFeracesFieldAcmdcrcEnumType = false

	// RegisterFeracesFieldAcmdcrcEnumYes Interrupt is generated
	RegisterFeracesFieldAcmdcrcEnumYes RegisterFeracesFieldAcmdcrcEnumType = true

	RegisterFeracesFieldAcmdcrcShift = 2
	RegisterFeracesFieldAcmdcrcMask  = 0x4
)

// SetAcmdcrc Force Event for Auto CMD CRC Error
func (r *RegisterFeracesType) SetAcmdcrc(value RegisterFeracesFieldAcmdcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldAcmdcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldAcmdcrcMask)
	}
}

type RegisterFeracesFieldAcmdendEnumType bool

const (
	// RegisterFeracesFieldAcmdendEnumNo No Interrupt
	RegisterFeracesFieldAcmdendEnumNo RegisterFeracesFieldAcmdendEnumType = false

	// RegisterFeracesFieldAcmdendEnumYes Interrupt is generated
	RegisterFeracesFieldAcmdendEnumYes RegisterFeracesFieldAcmdendEnumType = true

	RegisterFeracesFieldAcmdendShift = 3
	RegisterFeracesFieldAcmdendMask  = 0x8
)

// SetAcmdend Force Event for Auto CMD End Bit Error
func (r *RegisterFeracesType) SetAcmdend(value RegisterFeracesFieldAcmdendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldAcmdendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldAcmdendMask)
	}
}

type RegisterFeracesFieldAcmdidxEnumType bool

const (
	// RegisterFeracesFieldAcmdidxEnumNo No Interrupt
	RegisterFeracesFieldAcmdidxEnumNo RegisterFeracesFieldAcmdidxEnumType = false

	// RegisterFeracesFieldAcmdidxEnumYes Interrupt is generated
	RegisterFeracesFieldAcmdidxEnumYes RegisterFeracesFieldAcmdidxEnumType = true

	RegisterFeracesFieldAcmdidxShift = 4
	RegisterFeracesFieldAcmdidxMask  = 0x10
)

// SetAcmdidx Force Event for Auto CMD Index Error
func (r *RegisterFeracesType) SetAcmdidx(value RegisterFeracesFieldAcmdidxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldAcmdidxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldAcmdidxMask)
	}
}

type RegisterFeracesFieldCmdniEnumType bool

const (
	// RegisterFeracesFieldCmdniEnumNo No Interrupt
	RegisterFeracesFieldCmdniEnumNo RegisterFeracesFieldCmdniEnumType = false

	// RegisterFeracesFieldCmdniEnumYes Interrupt is generated
	RegisterFeracesFieldCmdniEnumYes RegisterFeracesFieldCmdniEnumType = true

	RegisterFeracesFieldCmdniShift = 7
	RegisterFeracesFieldCmdniMask  = 0x80
)

// SetCmdni Force Event for Command Not Issued By Auto CMD12 Error
func (r *RegisterFeracesType) SetCmdni(value RegisterFeracesFieldCmdniEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFeracesFieldCmdniMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFeracesFieldCmdniMask)
	}
}

// RegisterFereisType Force Event for Error Interrupt Status
type RegisterFereisType uint16

func (r *RegisterFereisType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFereisType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFereisType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFereisType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFereisType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFereisFieldCmdteoEnumType bool

const (
	// RegisterFereisFieldCmdteoEnumNo No Interrupt
	RegisterFereisFieldCmdteoEnumNo RegisterFereisFieldCmdteoEnumType = false

	// RegisterFereisFieldCmdteoEnumYes Interrupt is generated
	RegisterFereisFieldCmdteoEnumYes RegisterFereisFieldCmdteoEnumType = true

	RegisterFereisFieldCmdteoShift = 0
	RegisterFereisFieldCmdteoMask  = 0x1
)

// SetCmdteo Force Event for Command Timeout Error
func (r *RegisterFereisType) SetCmdteo(value RegisterFereisFieldCmdteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldCmdteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldCmdteoMask)
	}
}

type RegisterFereisFieldCmdcrcEnumType bool

const (
	// RegisterFereisFieldCmdcrcEnumNo No Interrupt
	RegisterFereisFieldCmdcrcEnumNo RegisterFereisFieldCmdcrcEnumType = false

	// RegisterFereisFieldCmdcrcEnumYes Interrupt is generated
	RegisterFereisFieldCmdcrcEnumYes RegisterFereisFieldCmdcrcEnumType = true

	RegisterFereisFieldCmdcrcShift = 1
	RegisterFereisFieldCmdcrcMask  = 0x2
)

// SetCmdcrc Force Event for Command CRC Error
func (r *RegisterFereisType) SetCmdcrc(value RegisterFereisFieldCmdcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldCmdcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldCmdcrcMask)
	}
}

type RegisterFereisFieldCmdendEnumType bool

const (
	// RegisterFereisFieldCmdendEnumNo No Interrupt
	RegisterFereisFieldCmdendEnumNo RegisterFereisFieldCmdendEnumType = false

	// RegisterFereisFieldCmdendEnumYes Interrupt is generated
	RegisterFereisFieldCmdendEnumYes RegisterFereisFieldCmdendEnumType = true

	RegisterFereisFieldCmdendShift = 2
	RegisterFereisFieldCmdendMask  = 0x4
)

// SetCmdend Force Event for Command End Bit Error
func (r *RegisterFereisType) SetCmdend(value RegisterFereisFieldCmdendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldCmdendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldCmdendMask)
	}
}

type RegisterFereisFieldCmdidxEnumType bool

const (
	// RegisterFereisFieldCmdidxEnumNo No Interrupt
	RegisterFereisFieldCmdidxEnumNo RegisterFereisFieldCmdidxEnumType = false

	// RegisterFereisFieldCmdidxEnumYes Interrupt is generated
	RegisterFereisFieldCmdidxEnumYes RegisterFereisFieldCmdidxEnumType = true

	RegisterFereisFieldCmdidxShift = 3
	RegisterFereisFieldCmdidxMask  = 0x8
)

// SetCmdidx Force Event for Command Index Error
func (r *RegisterFereisType) SetCmdidx(value RegisterFereisFieldCmdidxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldCmdidxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldCmdidxMask)
	}
}

type RegisterFereisFieldDatteoEnumType bool

const (
	// RegisterFereisFieldDatteoEnumNo No Interrupt
	RegisterFereisFieldDatteoEnumNo RegisterFereisFieldDatteoEnumType = false

	// RegisterFereisFieldDatteoEnumYes Interrupt is generated
	RegisterFereisFieldDatteoEnumYes RegisterFereisFieldDatteoEnumType = true

	RegisterFereisFieldDatteoShift = 4
	RegisterFereisFieldDatteoMask  = 0x10
)

// SetDatteo Force Event for Data Timeout Error
func (r *RegisterFereisType) SetDatteo(value RegisterFereisFieldDatteoEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldDatteoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldDatteoMask)
	}
}

type RegisterFereisFieldDatcrcEnumType bool

const (
	// RegisterFereisFieldDatcrcEnumNo No Interrupt
	RegisterFereisFieldDatcrcEnumNo RegisterFereisFieldDatcrcEnumType = false

	// RegisterFereisFieldDatcrcEnumYes Interrupt is generated
	RegisterFereisFieldDatcrcEnumYes RegisterFereisFieldDatcrcEnumType = true

	RegisterFereisFieldDatcrcShift = 5
	RegisterFereisFieldDatcrcMask  = 0x20
)

// SetDatcrc Force Event for Data CRC Error
func (r *RegisterFereisType) SetDatcrc(value RegisterFereisFieldDatcrcEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldDatcrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldDatcrcMask)
	}
}

type RegisterFereisFieldDatendEnumType bool

const (
	// RegisterFereisFieldDatendEnumNo No Interrupt
	RegisterFereisFieldDatendEnumNo RegisterFereisFieldDatendEnumType = false

	// RegisterFereisFieldDatendEnumYes Interrupt is generated
	RegisterFereisFieldDatendEnumYes RegisterFereisFieldDatendEnumType = true

	RegisterFereisFieldDatendShift = 6
	RegisterFereisFieldDatendMask  = 0x40
)

// SetDatend Force Event for Data End Bit Error
func (r *RegisterFereisType) SetDatend(value RegisterFereisFieldDatendEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldDatendMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldDatendMask)
	}
}

type RegisterFereisFieldCurlimEnumType bool

const (
	// RegisterFereisFieldCurlimEnumNo No Interrupt
	RegisterFereisFieldCurlimEnumNo RegisterFereisFieldCurlimEnumType = false

	// RegisterFereisFieldCurlimEnumYes Interrupt is generated
	RegisterFereisFieldCurlimEnumYes RegisterFereisFieldCurlimEnumType = true

	RegisterFereisFieldCurlimShift = 7
	RegisterFereisFieldCurlimMask  = 0x80
)

// SetCurlim Force Event for Current Limit Error
func (r *RegisterFereisType) SetCurlim(value RegisterFereisFieldCurlimEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldCurlimMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldCurlimMask)
	}
}

type RegisterFereisFieldAcmdEnumType bool

const (
	// RegisterFereisFieldAcmdEnumNo No Interrupt
	RegisterFereisFieldAcmdEnumNo RegisterFereisFieldAcmdEnumType = false

	// RegisterFereisFieldAcmdEnumYes Interrupt is generated
	RegisterFereisFieldAcmdEnumYes RegisterFereisFieldAcmdEnumType = true

	RegisterFereisFieldAcmdShift = 8
	RegisterFereisFieldAcmdMask  = 0x100
)

// SetAcmd Force Event for Auto CMD Error
func (r *RegisterFereisType) SetAcmd(value RegisterFereisFieldAcmdEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldAcmdMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldAcmdMask)
	}
}

type RegisterFereisFieldAdmaEnumType bool

const (
	// RegisterFereisFieldAdmaEnumNo No Interrupt
	RegisterFereisFieldAdmaEnumNo RegisterFereisFieldAdmaEnumType = false

	// RegisterFereisFieldAdmaEnumYes Interrupt is generated
	RegisterFereisFieldAdmaEnumYes RegisterFereisFieldAdmaEnumType = true

	RegisterFereisFieldAdmaShift = 9
	RegisterFereisFieldAdmaMask  = 0x200
)

// SetAdma Force Event for ADMA Error
func (r *RegisterFereisType) SetAdma(value RegisterFereisFieldAdmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldAdmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldAdmaMask)
	}
}

type RegisterFereisFieldBootaeEnumType bool

const (
	// RegisterFereisFieldBootaeEnumNo No Interrupt
	RegisterFereisFieldBootaeEnumNo RegisterFereisFieldBootaeEnumType = false

	// RegisterFereisFieldBootaeEnumYes Interrupt is generated
	RegisterFereisFieldBootaeEnumYes RegisterFereisFieldBootaeEnumType = true

	RegisterFereisFieldBootaeShift = 12
	RegisterFereisFieldBootaeMask  = 0x1000
)

// SetBootae Force Event for Boot Acknowledge Error
func (r *RegisterFereisType) SetBootae(value RegisterFereisFieldBootaeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFereisFieldBootaeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFereisFieldBootaeMask)
	}
}

// RegisterAesrType ADMA Error Status
type RegisterAesrType uint8

func (r *RegisterAesrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterAesrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterAesrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterAesrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterAesrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterAesrFieldErrstEnumType uint8

const (
	// RegisterAesrFieldErrstEnumStop ST_STOP (Stop DMA)
	RegisterAesrFieldErrstEnumStop RegisterAesrFieldErrstEnumType = 0x0

	// RegisterAesrFieldErrstEnumFds ST_FDS (Fetch Descriptor)
	RegisterAesrFieldErrstEnumFds RegisterAesrFieldErrstEnumType = 0x1

	// RegisterAesrFieldErrstEnumTfr ST_TFR (Transfer Data)
	RegisterAesrFieldErrstEnumTfr RegisterAesrFieldErrstEnumType = 0x3

	RegisterAesrFieldErrstShift = 0
	RegisterAesrFieldErrstMask  = 0x3
)

// GetErrst ADMA Error State
func (r *RegisterAesrType) GetErrst() RegisterAesrFieldErrstEnumType {
	return RegisterAesrFieldErrstEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterAesrFieldErrstMask) >> RegisterAesrFieldErrstShift)
}

type RegisterAesrFieldLmisEnumType bool

const (
	// RegisterAesrFieldLmisEnumNo No Error
	RegisterAesrFieldLmisEnumNo RegisterAesrFieldLmisEnumType = false

	// RegisterAesrFieldLmisEnumYes Error
	RegisterAesrFieldLmisEnumYes RegisterAesrFieldLmisEnumType = true

	RegisterAesrFieldLmisShift = 2
	RegisterAesrFieldLmisMask  = 0x4
)

// GetLmis ADMA Length Mismatch Error
func (r *RegisterAesrType) GetLmis() RegisterAesrFieldLmisEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterAesrFieldLmisMask) != 0
}

// RegisterAsarType ADMA System Address n
type RegisterAsarType uint32

func (r *RegisterAsarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsarFieldAdmasaShift = 0
	RegisterAsarFieldAdmasaMask  = 0xffffffff
)

// GetAdmasa ADMA System Address
func (r *RegisterAsarType) GetAdmasa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAsarFieldAdmasaMask) >> RegisterAsarFieldAdmasaShift)
}

// SetAdmasa ADMA System Address
func (r *RegisterAsarType) SetAdmasa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsarFieldAdmasaMask)|(uint32(value)<<RegisterAsarFieldAdmasaShift))
}

// RegisterPvrType Preset Value n
type RegisterPvrType uint16

func (r *RegisterPvrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPvrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPvrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPvrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPvrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPvrFieldSdclkfselShift = 0
	RegisterPvrFieldSdclkfselMask  = 0x3ff
)

// GetSdclkfsel SDCLK Frequency Select Value for Initialization
func (r *RegisterPvrType) GetSdclkfsel() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterPvrFieldSdclkfselMask) >> RegisterPvrFieldSdclkfselShift)
}

// SetSdclkfsel SDCLK Frequency Select Value for Initialization
func (r *RegisterPvrType) SetSdclkfsel(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPvrFieldSdclkfselMask)|(uint16(value)<<RegisterPvrFieldSdclkfselShift))
}

type RegisterPvrFieldClkgselEnumType bool

const (
	// RegisterPvrFieldClkgselEnumDiv Host Controller Ver2.00 Compatible Clock Generator (Divider)
	RegisterPvrFieldClkgselEnumDiv RegisterPvrFieldClkgselEnumType = false

	// RegisterPvrFieldClkgselEnumProg Programmable Clock Generator
	RegisterPvrFieldClkgselEnumProg RegisterPvrFieldClkgselEnumType = true

	RegisterPvrFieldClkgselShift = 10
	RegisterPvrFieldClkgselMask  = 0x400
)

// GetClkgsel Clock Generator Select Value for Initialization
func (r *RegisterPvrType) GetClkgsel() RegisterPvrFieldClkgselEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterPvrFieldClkgselMask) != 0
}

// SetClkgsel Clock Generator Select Value for Initialization
func (r *RegisterPvrType) SetClkgsel(value RegisterPvrFieldClkgselEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterPvrFieldClkgselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterPvrFieldClkgselMask)
	}
}

type RegisterPvrFieldDrvselEnumType uint8

const (
	// RegisterPvrFieldDrvselEnumB Driver Type B is Selected
	RegisterPvrFieldDrvselEnumB RegisterPvrFieldDrvselEnumType = 0x0

	// RegisterPvrFieldDrvselEnumA Driver Type A is Selected
	RegisterPvrFieldDrvselEnumA RegisterPvrFieldDrvselEnumType = 0x1

	// RegisterPvrFieldDrvselEnumC Driver Type C is Selected
	RegisterPvrFieldDrvselEnumC RegisterPvrFieldDrvselEnumType = 0x2

	// RegisterPvrFieldDrvselEnumD Driver Type D is Selected
	RegisterPvrFieldDrvselEnumD RegisterPvrFieldDrvselEnumType = 0x3

	RegisterPvrFieldDrvselShift = 14
	RegisterPvrFieldDrvselMask  = 0xc000
)

// GetDrvsel Driver Strength Select Value for Initialization
func (r *RegisterPvrType) GetDrvsel() RegisterPvrFieldDrvselEnumType {
	return RegisterPvrFieldDrvselEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterPvrFieldDrvselMask) >> RegisterPvrFieldDrvselShift)
}

// SetDrvsel Driver Strength Select Value for Initialization
func (r *RegisterPvrType) SetDrvsel(value RegisterPvrFieldDrvselEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPvrFieldDrvselMask)|(uint16(value)<<RegisterPvrFieldDrvselShift))
}

// RegisterSisrType Slot Interrupt Status
type RegisterSisrType uint16

func (r *RegisterSisrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSisrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSisrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSisrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSisrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSisrFieldIntsslShift = 0
	RegisterSisrFieldIntsslMask  = 0x1
)

// GetIntssl Interrupt Signal for Each Slot
func (r *RegisterSisrType) GetIntssl() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSisrFieldIntsslMask) != 0
}

// RegisterHcvrType Host Controller Version
type RegisterHcvrType uint16

func (r *RegisterHcvrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHcvrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHcvrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHcvrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHcvrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHcvrFieldSverShift = 0
	RegisterHcvrFieldSverMask  = 0xff
)

// GetSver Spec Version
func (r *RegisterHcvrType) GetSver() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterHcvrFieldSverMask) >> RegisterHcvrFieldSverShift)
}

const (
	RegisterHcvrFieldVverShift = 8
	RegisterHcvrFieldVverMask  = 0xff00
)

// GetVver Vendor Version
func (r *RegisterHcvrType) GetVver() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterHcvrFieldVverMask) >> RegisterHcvrFieldVverShift)
}

// RegisterMc1rType MMC Control 1
type RegisterMc1rType uint8

func (r *RegisterMc1rType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMc1rType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMc1rType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMc1rType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMc1rType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterMc1rFieldCmdtypEnumType uint8

const (
	// RegisterMc1rFieldCmdtypEnumNormal Not a MMC specific command
	RegisterMc1rFieldCmdtypEnumNormal RegisterMc1rFieldCmdtypEnumType = 0x0

	// RegisterMc1rFieldCmdtypEnumWaitirq Wait IRQ Command
	RegisterMc1rFieldCmdtypEnumWaitirq RegisterMc1rFieldCmdtypEnumType = 0x1

	// RegisterMc1rFieldCmdtypEnumStream Stream Command
	RegisterMc1rFieldCmdtypEnumStream RegisterMc1rFieldCmdtypEnumType = 0x2

	// RegisterMc1rFieldCmdtypEnumBoot Boot Command
	RegisterMc1rFieldCmdtypEnumBoot RegisterMc1rFieldCmdtypEnumType = 0x3

	RegisterMc1rFieldCmdtypShift = 0
	RegisterMc1rFieldCmdtypMask  = 0x3
)

// GetCmdtyp e.MMC Command Type
func (r *RegisterMc1rType) GetCmdtyp() RegisterMc1rFieldCmdtypEnumType {
	return RegisterMc1rFieldCmdtypEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldCmdtypMask) >> RegisterMc1rFieldCmdtypShift)
}

// SetCmdtyp e.MMC Command Type
func (r *RegisterMc1rType) SetCmdtyp(value RegisterMc1rFieldCmdtypEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldCmdtypMask)|(uint8(value)<<RegisterMc1rFieldCmdtypShift))
}

const (
	RegisterMc1rFieldDdrShift = 3
	RegisterMc1rFieldDdrMask  = 0x8
)

// GetDdr e.MMC HSDDR Mode
func (r *RegisterMc1rType) GetDdr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldDdrMask) != 0
}

// SetDdr e.MMC HSDDR Mode
func (r *RegisterMc1rType) SetDdr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc1rFieldDdrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldDdrMask)
	}
}

const (
	RegisterMc1rFieldOpdShift = 4
	RegisterMc1rFieldOpdMask  = 0x10
)

// GetOpd e.MMC Open Drain Mode
func (r *RegisterMc1rType) GetOpd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldOpdMask) != 0
}

// SetOpd e.MMC Open Drain Mode
func (r *RegisterMc1rType) SetOpd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc1rFieldOpdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldOpdMask)
	}
}

const (
	RegisterMc1rFieldBootaShift = 5
	RegisterMc1rFieldBootaMask  = 0x20
)

// GetBoota e.MMC Boot Acknowledge Enable
func (r *RegisterMc1rType) GetBoota() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldBootaMask) != 0
}

// SetBoota e.MMC Boot Acknowledge Enable
func (r *RegisterMc1rType) SetBoota(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc1rFieldBootaMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldBootaMask)
	}
}

const (
	RegisterMc1rFieldRstnShift = 6
	RegisterMc1rFieldRstnMask  = 0x40
)

// GetRstn e.MMC Reset Signal
func (r *RegisterMc1rType) GetRstn() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldRstnMask) != 0
}

// SetRstn e.MMC Reset Signal
func (r *RegisterMc1rType) SetRstn(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc1rFieldRstnMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldRstnMask)
	}
}

const (
	RegisterMc1rFieldFcdShift = 7
	RegisterMc1rFieldFcdMask  = 0x80
)

// GetFcd e.MMC Force Card Detect
func (r *RegisterMc1rType) GetFcd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterMc1rFieldFcdMask) != 0
}

// SetFcd e.MMC Force Card Detect
func (r *RegisterMc1rType) SetFcd(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc1rFieldFcdMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc1rFieldFcdMask)
	}
}

// RegisterMc2rType MMC Control 2
type RegisterMc2rType uint8

func (r *RegisterMc2rType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterMc2rType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterMc2rType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterMc2rType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterMc2rType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterMc2rFieldSrespShift = 0
	RegisterMc2rFieldSrespMask  = 0x1
)

// SetSresp e.MMC Abort Wait IRQ
func (r *RegisterMc2rType) SetSresp(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc2rFieldSrespMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc2rFieldSrespMask)
	}
}

const (
	RegisterMc2rFieldAbootShift = 1
	RegisterMc2rFieldAbootMask  = 0x2
)

// SetAboot e.MMC Abort Boot
func (r *RegisterMc2rType) SetAboot(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterMc2rFieldAbootMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterMc2rFieldAbootMask)
	}
}

// RegisterAcrType AHB Control
type RegisterAcrType uint32

func (r *RegisterAcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAcrFieldBmaxEnumType uint8

const (
	RegisterAcrFieldBmaxEnumIncr16 RegisterAcrFieldBmaxEnumType = 0x0
	RegisterAcrFieldBmaxEnumIncr8  RegisterAcrFieldBmaxEnumType = 0x1
	RegisterAcrFieldBmaxEnumIncr4  RegisterAcrFieldBmaxEnumType = 0x2
	RegisterAcrFieldBmaxEnumSingle RegisterAcrFieldBmaxEnumType = 0x3

	RegisterAcrFieldBmaxShift = 0
	RegisterAcrFieldBmaxMask  = 0x3
)

// GetBmax AHB Maximum Burst
func (r *RegisterAcrType) GetBmax() RegisterAcrFieldBmaxEnumType {
	return RegisterAcrFieldBmaxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAcrFieldBmaxMask) >> RegisterAcrFieldBmaxShift)
}

// SetBmax AHB Maximum Burst
func (r *RegisterAcrType) SetBmax(value RegisterAcrFieldBmaxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAcrFieldBmaxMask)|(uint32(value)<<RegisterAcrFieldBmaxShift))
}

// RegisterCc2rType Clock Control 2
type RegisterCc2rType uint32

func (r *RegisterCc2rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCc2rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCc2rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCc2rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCc2rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCc2rFieldFsdclkdEnumType bool

const (
	// RegisterCc2rFieldFsdclkdEnumNoeffect No effect
	RegisterCc2rFieldFsdclkdEnumNoeffect RegisterCc2rFieldFsdclkdEnumType = false

	// RegisterCc2rFieldFsdclkdEnumDisable SDCLK can be stopped at any time after DATA transfer.SDCLK enable forcing for 8 SDCLK cycles is disabled
	RegisterCc2rFieldFsdclkdEnumDisable RegisterCc2rFieldFsdclkdEnumType = true

	RegisterCc2rFieldFsdclkdShift = 0
	RegisterCc2rFieldFsdclkdMask  = 0x1
)

// GetFsdclkd Force SDCK Disabled
func (r *RegisterCc2rType) GetFsdclkd() RegisterCc2rFieldFsdclkdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCc2rFieldFsdclkdMask) != 0
}

// SetFsdclkd Force SDCK Disabled
func (r *RegisterCc2rType) SetFsdclkd(value RegisterCc2rFieldFsdclkdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCc2rFieldFsdclkdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCc2rFieldFsdclkdMask)
	}
}

// RegisterCacrType Capabilities Control
type RegisterCacrType uint32

func (r *RegisterCacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacrFieldCapwrenShift = 0
	RegisterCacrFieldCapwrenMask  = 0x1
)

// GetCapwren Capabilities Registers Write Enable (Required to write the correct frequencies in the Capabilities Registers)
func (r *RegisterCacrType) GetCapwren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacrFieldCapwrenMask) != 0
}

// SetCapwren Capabilities Registers Write Enable (Required to write the correct frequencies in the Capabilities Registers)
func (r *RegisterCacrType) SetCapwren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacrFieldCapwrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacrFieldCapwrenMask)
	}
}

const (
	RegisterCacrFieldKeyShift = 8
	RegisterCacrFieldKeyMask  = 0xff00
)

// GetKey Key (0x46)
func (r *RegisterCacrType) GetKey() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCacrFieldKeyMask) >> RegisterCacrFieldKeyShift)
}

// SetKey Key (0x46)
func (r *RegisterCacrType) SetKey(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCacrFieldKeyMask)|(uint32(value)<<RegisterCacrFieldKeyShift))
}

// RegisterDbgrType Debug
type RegisterDbgrType uint8

func (r *RegisterDbgrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgrType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgrType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterDbgrFieldNidbgEnumType bool

const (
	// RegisterDbgrFieldNidbgEnumIdbg Debugging is intrusive (reads of BDPR from debugger are considered and increment the internal buffer pointer)
	RegisterDbgrFieldNidbgEnumIdbg RegisterDbgrFieldNidbgEnumType = false

	// RegisterDbgrFieldNidbgEnumNidbg Debugging is not intrusive (reads of BDPR from debugger are discarded and do not increment the internal buffer pointer)
	RegisterDbgrFieldNidbgEnumNidbg RegisterDbgrFieldNidbgEnumType = true

	RegisterDbgrFieldNidbgShift = 0
	RegisterDbgrFieldNidbgMask  = 0x1
)

// GetNidbg Non-intrusive debug enable
func (r *RegisterDbgrType) GetNidbg() RegisterDbgrFieldNidbgEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgrFieldNidbgMask) != 0
}

// SetNidbg Non-intrusive debug enable
func (r *RegisterDbgrType) SetNidbg(value RegisterDbgrFieldNidbgEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgrFieldNidbgMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgrFieldNidbgMask)
	}
}
