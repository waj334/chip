//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package nvmctrl

import (
	"unsafe"
	"volatile"
)

var (
	Nvmctrl = (*_nvmctrl)(unsafe.Pointer(uintptr(0x41004000)))
)

type _nvmctrl struct {
	Ctrla    RegisterCtrlaType
	_        [2]byte
	Ctrlb    RegisterCtrlbType
	_        [2]byte
	Param    RegisterParamType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Addr     RegisterAddrType
	Runlock  RegisterRunlockType
	Pbldata  [2]RegisterPbldataType
	Eccerr   RegisterEccerrType
	Dbgctrl  RegisterDbgctrlType
	_        [1]byte
	Seecfg   RegisterSeecfgType
	_        [1]byte
	Seestat  RegisterSeestatType
}

// RegisterCtrlaType Control A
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
	RegisterCtrlaFieldAutowsShift = 2
	RegisterCtrlaFieldAutowsMask  = 0x4
)

// GetAutows Auto Wait State Enable
func (r *RegisterCtrlaType) GetAutows() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldAutowsMask) != 0
}

// SetAutows Auto Wait State Enable
func (r *RegisterCtrlaType) SetAutows(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldAutowsMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldAutowsMask)
	}
}

const (
	RegisterCtrlaFieldSuspenShift = 3
	RegisterCtrlaFieldSuspenMask  = 0x8
)

// GetSuspen Suspend Enable
func (r *RegisterCtrlaType) GetSuspen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldSuspenMask) != 0
}

// SetSuspen Suspend Enable
func (r *RegisterCtrlaType) SetSuspen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldSuspenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldSuspenMask)
	}
}

type RegisterCtrlaFieldWmodeEnumType uint8

const (
	// RegisterCtrlaFieldWmodeEnumMan Manual Write
	RegisterCtrlaFieldWmodeEnumMan RegisterCtrlaFieldWmodeEnumType = 0x0

	// RegisterCtrlaFieldWmodeEnumAdw Automatic Double Word Write
	RegisterCtrlaFieldWmodeEnumAdw RegisterCtrlaFieldWmodeEnumType = 0x1

	// RegisterCtrlaFieldWmodeEnumAqw Automatic Quad Word
	RegisterCtrlaFieldWmodeEnumAqw RegisterCtrlaFieldWmodeEnumType = 0x2

	// RegisterCtrlaFieldWmodeEnumAp Automatic Page Write
	RegisterCtrlaFieldWmodeEnumAp RegisterCtrlaFieldWmodeEnumType = 0x3

	RegisterCtrlaFieldWmodeShift = 4
	RegisterCtrlaFieldWmodeMask  = 0x30
)

// GetWmode Write Mode
func (r *RegisterCtrlaType) GetWmode() RegisterCtrlaFieldWmodeEnumType {
	return RegisterCtrlaFieldWmodeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldWmodeMask) >> RegisterCtrlaFieldWmodeShift)
}

// SetWmode Write Mode
func (r *RegisterCtrlaType) SetWmode(value RegisterCtrlaFieldWmodeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldWmodeMask)|(uint16(value)<<RegisterCtrlaFieldWmodeShift))
}

type RegisterCtrlaFieldPrmEnumType uint8

const (
	// RegisterCtrlaFieldPrmEnumSemiauto NVM block enters low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode upon first access.
	RegisterCtrlaFieldPrmEnumSemiauto RegisterCtrlaFieldPrmEnumType = 0x0

	// RegisterCtrlaFieldPrmEnumFullauto NVM block enters low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode when system is not in standby mode.
	RegisterCtrlaFieldPrmEnumFullauto RegisterCtrlaFieldPrmEnumType = 0x1

	// RegisterCtrlaFieldPrmEnumManual NVM block does not enter low-power mode when entering standby mode. NVM block enters low-power mode when SPRM command is issued. NVM block exits low-power mode upon first access.
	RegisterCtrlaFieldPrmEnumManual RegisterCtrlaFieldPrmEnumType = 0x3

	RegisterCtrlaFieldPrmShift = 6
	RegisterCtrlaFieldPrmMask  = 0xc0
)

// GetPrm Power Reduction Mode during Sleep
func (r *RegisterCtrlaType) GetPrm() RegisterCtrlaFieldPrmEnumType {
	return RegisterCtrlaFieldPrmEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrmMask) >> RegisterCtrlaFieldPrmShift)
}

// SetPrm Power Reduction Mode during Sleep
func (r *RegisterCtrlaType) SetPrm(value RegisterCtrlaFieldPrmEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldPrmMask)|(uint16(value)<<RegisterCtrlaFieldPrmShift))
}

const (
	RegisterCtrlaFieldRwsShift = 8
	RegisterCtrlaFieldRwsMask  = 0xf00
)

// GetRws NVM Read Wait States
func (r *RegisterCtrlaType) GetRws() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldRwsMask) >> RegisterCtrlaFieldRwsShift)
}

// SetRws NVM Read Wait States
func (r *RegisterCtrlaType) SetRws(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldRwsMask)|(uint16(value)<<RegisterCtrlaFieldRwsShift))
}

const (
	RegisterCtrlaFieldAhbns0Shift = 12
	RegisterCtrlaFieldAhbns0Mask  = 0x1000
)

// GetAhbns0 Force AHB0 access to NONSEQ, burst transfers are continuously rearbitrated
func (r *RegisterCtrlaType) GetAhbns0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldAhbns0Mask) != 0
}

// SetAhbns0 Force AHB0 access to NONSEQ, burst transfers are continuously rearbitrated
func (r *RegisterCtrlaType) SetAhbns0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldAhbns0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldAhbns0Mask)
	}
}

const (
	RegisterCtrlaFieldAhbns1Shift = 13
	RegisterCtrlaFieldAhbns1Mask  = 0x2000
)

// GetAhbns1 Force AHB1 access to NONSEQ, burst transfers are continuously rearbitrated
func (r *RegisterCtrlaType) GetAhbns1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldAhbns1Mask) != 0
}

// SetAhbns1 Force AHB1 access to NONSEQ, burst transfers are continuously rearbitrated
func (r *RegisterCtrlaType) SetAhbns1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldAhbns1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldAhbns1Mask)
	}
}

const (
	RegisterCtrlaFieldCachedis0Shift = 14
	RegisterCtrlaFieldCachedis0Mask  = 0x4000
)

// GetCachedis0 AHB0 Cache Disable
func (r *RegisterCtrlaType) GetCachedis0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldCachedis0Mask) != 0
}

// SetCachedis0 AHB0 Cache Disable
func (r *RegisterCtrlaType) SetCachedis0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldCachedis0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldCachedis0Mask)
	}
}

const (
	RegisterCtrlaFieldCachedis1Shift = 15
	RegisterCtrlaFieldCachedis1Mask  = 0x8000
)

// GetCachedis1 AHB1 Cache Disable
func (r *RegisterCtrlaType) GetCachedis1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldCachedis1Mask) != 0
}

// SetCachedis1 AHB1 Cache Disable
func (r *RegisterCtrlaType) SetCachedis1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterCtrlaFieldCachedis1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldCachedis1Mask)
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

type RegisterCtrlbFieldCmdEnumType uint8

const (
	// RegisterCtrlbFieldCmdEnumEp Erase Page - Only supported in the USER and AUX pages.
	RegisterCtrlbFieldCmdEnumEp RegisterCtrlbFieldCmdEnumType = 0x0

	// RegisterCtrlbFieldCmdEnumEb Erase Block - Erases the block addressed by the ADDR register, not supported in the user page
	RegisterCtrlbFieldCmdEnumEb RegisterCtrlbFieldCmdEnumType = 0x1

	// RegisterCtrlbFieldCmdEnumWp Write Page - Writes the contents of the page buffer to the page addressed by the ADDR register, not supported in the user page
	RegisterCtrlbFieldCmdEnumWp RegisterCtrlbFieldCmdEnumType = 0x3

	// RegisterCtrlbFieldCmdEnumWqw Write Quad Word - Writes a 128-bit word at the location addressed by the ADDR register.
	RegisterCtrlbFieldCmdEnumWqw RegisterCtrlbFieldCmdEnumType = 0x4

	// RegisterCtrlbFieldCmdEnumSwrst Software Reset - Power-Cycle the NVM memory and replay the device automatic calibration procedure and resets the module configuration registers
	RegisterCtrlbFieldCmdEnumSwrst RegisterCtrlbFieldCmdEnumType = 0x10

	// RegisterCtrlbFieldCmdEnumLr Lock Region - Locks the region containing the address location in the ADDR register.
	RegisterCtrlbFieldCmdEnumLr RegisterCtrlbFieldCmdEnumType = 0x11

	// RegisterCtrlbFieldCmdEnumUr Unlock Region - Unlocks the region containing the address location in the ADDR register.
	RegisterCtrlbFieldCmdEnumUr RegisterCtrlbFieldCmdEnumType = 0x12

	// RegisterCtrlbFieldCmdEnumSprm Sets the power reduction mode.
	RegisterCtrlbFieldCmdEnumSprm RegisterCtrlbFieldCmdEnumType = 0x13

	// RegisterCtrlbFieldCmdEnumCprm Clears the power reduction mode.
	RegisterCtrlbFieldCmdEnumCprm RegisterCtrlbFieldCmdEnumType = 0x14

	// RegisterCtrlbFieldCmdEnumPbc Page Buffer Clear - Clears the page buffer.
	RegisterCtrlbFieldCmdEnumPbc RegisterCtrlbFieldCmdEnumType = 0x15

	// RegisterCtrlbFieldCmdEnumSsb Set Security Bit
	RegisterCtrlbFieldCmdEnumSsb RegisterCtrlbFieldCmdEnumType = 0x16

	// RegisterCtrlbFieldCmdEnumBkswrst Bank swap and system reset, if SMEE is used also reallocate SMEE data into the opposite BANK
	RegisterCtrlbFieldCmdEnumBkswrst RegisterCtrlbFieldCmdEnumType = 0x17

	// RegisterCtrlbFieldCmdEnumCelck Chip Erase Lock - DSU.CE command is not available
	RegisterCtrlbFieldCmdEnumCelck RegisterCtrlbFieldCmdEnumType = 0x18

	// RegisterCtrlbFieldCmdEnumCeulck Chip Erase Unlock - DSU.CE command is available
	RegisterCtrlbFieldCmdEnumCeulck RegisterCtrlbFieldCmdEnumType = 0x19

	// RegisterCtrlbFieldCmdEnumSbpdis Sets STATUS.BPDIS, Boot loader protection is discarded until CBPDIS is issued or next start-up sequence
	RegisterCtrlbFieldCmdEnumSbpdis RegisterCtrlbFieldCmdEnumType = 0x1a

	// RegisterCtrlbFieldCmdEnumCbpdis Clears STATUS.BPDIS, Boot loader protection is not discarded
	RegisterCtrlbFieldCmdEnumCbpdis RegisterCtrlbFieldCmdEnumType = 0x1b

	// RegisterCtrlbFieldCmdEnumAsees0 Activate SmartEEPROM Sector 0, deactivate Sector 1
	RegisterCtrlbFieldCmdEnumAsees0 RegisterCtrlbFieldCmdEnumType = 0x30

	// RegisterCtrlbFieldCmdEnumAsees1 Activate SmartEEPROM Sector 1, deactivate Sector 0
	RegisterCtrlbFieldCmdEnumAsees1 RegisterCtrlbFieldCmdEnumType = 0x31

	// RegisterCtrlbFieldCmdEnumSeeraloc Starts SmartEEPROM sector reallocation algorithm
	RegisterCtrlbFieldCmdEnumSeeraloc RegisterCtrlbFieldCmdEnumType = 0x32

	// RegisterCtrlbFieldCmdEnumSeeflush Flush SMEE data when in buffered mode
	RegisterCtrlbFieldCmdEnumSeeflush RegisterCtrlbFieldCmdEnumType = 0x33

	// RegisterCtrlbFieldCmdEnumLsee Lock access to SmartEEPROM data from any mean
	RegisterCtrlbFieldCmdEnumLsee RegisterCtrlbFieldCmdEnumType = 0x34

	// RegisterCtrlbFieldCmdEnumUsee Unlock access to SmartEEPROM data
	RegisterCtrlbFieldCmdEnumUsee RegisterCtrlbFieldCmdEnumType = 0x35

	// RegisterCtrlbFieldCmdEnumLseer Lock access to the SmartEEPROM Register Address Space (above 64KB)
	RegisterCtrlbFieldCmdEnumLseer RegisterCtrlbFieldCmdEnumType = 0x36

	// RegisterCtrlbFieldCmdEnumUseer Unlock access to the SmartEEPROM Register Address Space (above 64KB)
	RegisterCtrlbFieldCmdEnumUseer RegisterCtrlbFieldCmdEnumType = 0x37

	RegisterCtrlbFieldCmdShift = 0
	RegisterCtrlbFieldCmdMask  = 0x7f
)

// SetCmd Command
func (r *RegisterCtrlbType) SetCmd(value RegisterCtrlbFieldCmdEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldCmdMask)|(uint16(value)<<RegisterCtrlbFieldCmdShift))
}

type RegisterCtrlbFieldCmdexEnumType uint8

const (
	// RegisterCtrlbFieldCmdexEnumKey Execution Key
	RegisterCtrlbFieldCmdexEnumKey RegisterCtrlbFieldCmdexEnumType = 0xa5

	RegisterCtrlbFieldCmdexShift = 8
	RegisterCtrlbFieldCmdexMask  = 0xff00
)

// SetCmdex Command Execution
func (r *RegisterCtrlbType) SetCmdex(value RegisterCtrlbFieldCmdexEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlbFieldCmdexMask)|(uint16(value)<<RegisterCtrlbFieldCmdexShift))
}

// RegisterParamType NVM Parameter
type RegisterParamType uint32

func (r *RegisterParamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterParamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterParamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterParamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterParamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterParamFieldNvmpShift = 0
	RegisterParamFieldNvmpMask  = 0xffff
)

// GetNvmp NVM Pages
func (r *RegisterParamType) GetNvmp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldNvmpMask) >> RegisterParamFieldNvmpShift)
}

type RegisterParamFieldPszEnumType uint8

const (
	// RegisterParamFieldPszEnumV_8 8 bytes
	RegisterParamFieldPszEnumV_8 RegisterParamFieldPszEnumType = 0x0

	// RegisterParamFieldPszEnumV_16 16 bytes
	RegisterParamFieldPszEnumV_16 RegisterParamFieldPszEnumType = 0x1

	// RegisterParamFieldPszEnumV_32 32 bytes
	RegisterParamFieldPszEnumV_32 RegisterParamFieldPszEnumType = 0x2

	// RegisterParamFieldPszEnumV_64 64 bytes
	RegisterParamFieldPszEnumV_64 RegisterParamFieldPszEnumType = 0x3

	// RegisterParamFieldPszEnumV_128 128 bytes
	RegisterParamFieldPszEnumV_128 RegisterParamFieldPszEnumType = 0x4

	// RegisterParamFieldPszEnumV_256 256 bytes
	RegisterParamFieldPszEnumV_256 RegisterParamFieldPszEnumType = 0x5

	// RegisterParamFieldPszEnumV_512 512 bytes
	RegisterParamFieldPszEnumV_512 RegisterParamFieldPszEnumType = 0x6

	// RegisterParamFieldPszEnumV_1024 1024 bytes
	RegisterParamFieldPszEnumV_1024 RegisterParamFieldPszEnumType = 0x7

	RegisterParamFieldPszShift = 16
	RegisterParamFieldPszMask  = 0x70000
)

// GetPsz Page Size
func (r *RegisterParamType) GetPsz() RegisterParamFieldPszEnumType {
	return RegisterParamFieldPszEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldPszMask) >> RegisterParamFieldPszShift)
}

type RegisterParamFieldSeeEnumType bool

const (
	// RegisterParamFieldSeeEnumA 163840 bytes
	RegisterParamFieldSeeEnumA RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_9 147456 bytes
	RegisterParamFieldSeeEnumV_9 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_8 131072 bytes
	RegisterParamFieldSeeEnumV_8 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_7 114688 bytes
	RegisterParamFieldSeeEnumV_7 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_6 98304 bytes
	RegisterParamFieldSeeEnumV_6 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_5 81920 bytes
	RegisterParamFieldSeeEnumV_5 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_4 65536 bytes
	RegisterParamFieldSeeEnumV_4 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_3 49152 bytes
	RegisterParamFieldSeeEnumV_3 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_2 32768 bytes
	RegisterParamFieldSeeEnumV_2 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_1 16384 bytes
	RegisterParamFieldSeeEnumV_1 RegisterParamFieldSeeEnumType = true

	// RegisterParamFieldSeeEnumV_0 0 bytes
	RegisterParamFieldSeeEnumV_0 RegisterParamFieldSeeEnumType = false

	RegisterParamFieldSeeShift = 31
	RegisterParamFieldSeeMask  = 0x80000000
)

// GetSee SmartEEPROM Supported
func (r *RegisterParamType) GetSee() RegisterParamFieldSeeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldSeeMask) != 0
}

// RegisterIntenclrType Interrupt Enable Clear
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
	RegisterIntenclrFieldDoneShift = 0
	RegisterIntenclrFieldDoneMask  = 0x1
)

// GetDone Command Done Interrupt Clear
func (r *RegisterIntenclrType) GetDone() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldDoneMask) != 0
}

// SetDone Command Done Interrupt Clear
func (r *RegisterIntenclrType) SetDone(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldDoneMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldDoneMask)
	}
}

const (
	RegisterIntenclrFieldAddreShift = 1
	RegisterIntenclrFieldAddreMask  = 0x2
)

// GetAddre Address Error
func (r *RegisterIntenclrType) GetAddre() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldAddreMask) != 0
}

// SetAddre Address Error
func (r *RegisterIntenclrType) SetAddre(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldAddreMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldAddreMask)
	}
}

const (
	RegisterIntenclrFieldProgeShift = 2
	RegisterIntenclrFieldProgeMask  = 0x4
)

// GetProge Programming Error Interrupt Clear
func (r *RegisterIntenclrType) GetProge() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldProgeMask) != 0
}

// SetProge Programming Error Interrupt Clear
func (r *RegisterIntenclrType) SetProge(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldProgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldProgeMask)
	}
}

const (
	RegisterIntenclrFieldLockeShift = 3
	RegisterIntenclrFieldLockeMask  = 0x8
)

// GetLocke Lock Error Interrupt Clear
func (r *RegisterIntenclrType) GetLocke() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldLockeMask) != 0
}

// SetLocke Lock Error Interrupt Clear
func (r *RegisterIntenclrType) SetLocke(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldLockeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldLockeMask)
	}
}

const (
	RegisterIntenclrFieldEccseShift = 4
	RegisterIntenclrFieldEccseMask  = 0x10
)

// GetEccse ECC Single Error Interrupt Clear
func (r *RegisterIntenclrType) GetEccse() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldEccseMask) != 0
}

// SetEccse ECC Single Error Interrupt Clear
func (r *RegisterIntenclrType) SetEccse(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldEccseMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldEccseMask)
	}
}

const (
	RegisterIntenclrFieldEccdeShift = 5
	RegisterIntenclrFieldEccdeMask  = 0x20
)

// GetEccde ECC Dual Error Interrupt Clear
func (r *RegisterIntenclrType) GetEccde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldEccdeMask) != 0
}

// SetEccde ECC Dual Error Interrupt Clear
func (r *RegisterIntenclrType) SetEccde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldEccdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldEccdeMask)
	}
}

const (
	RegisterIntenclrFieldNvmeShift = 6
	RegisterIntenclrFieldNvmeMask  = 0x40
)

// GetNvme NVM Error Interrupt Clear
func (r *RegisterIntenclrType) GetNvme() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldNvmeMask) != 0
}

// SetNvme NVM Error Interrupt Clear
func (r *RegisterIntenclrType) SetNvme(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldNvmeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldNvmeMask)
	}
}

const (
	RegisterIntenclrFieldSuspShift = 7
	RegisterIntenclrFieldSuspMask  = 0x80
)

// GetSusp Suspended Write Or Erase Interrupt Clear
func (r *RegisterIntenclrType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSuspMask) != 0
}

// SetSusp Suspended Write Or Erase Interrupt Clear
func (r *RegisterIntenclrType) SetSusp(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldSuspMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldSuspMask)
	}
}

const (
	RegisterIntenclrFieldSeesfullShift = 8
	RegisterIntenclrFieldSeesfullMask  = 0x100
)

// GetSeesfull Active SEES Full Interrupt Clear
func (r *RegisterIntenclrType) GetSeesfull() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSeesfullMask) != 0
}

// SetSeesfull Active SEES Full Interrupt Clear
func (r *RegisterIntenclrType) SetSeesfull(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldSeesfullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldSeesfullMask)
	}
}

const (
	RegisterIntenclrFieldSeesovfShift = 9
	RegisterIntenclrFieldSeesovfMask  = 0x200
)

// GetSeesovf Active SEES Overflow Interrupt Clear
func (r *RegisterIntenclrType) GetSeesovf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSeesovfMask) != 0
}

// SetSeesovf Active SEES Overflow Interrupt Clear
func (r *RegisterIntenclrType) SetSeesovf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldSeesovfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldSeesovfMask)
	}
}

const (
	RegisterIntenclrFieldSeewrcShift = 10
	RegisterIntenclrFieldSeewrcMask  = 0x400
)

// GetSeewrc SEE Write Completed Interrupt Clear
func (r *RegisterIntenclrType) GetSeewrc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntenclrFieldSeewrcMask) != 0
}

// SetSeewrc SEE Write Completed Interrupt Clear
func (r *RegisterIntenclrType) SetSeewrc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntenclrFieldSeewrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntenclrFieldSeewrcMask)
	}
}

// RegisterIntensetType Interrupt Enable Set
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
	RegisterIntensetFieldDoneShift = 0
	RegisterIntensetFieldDoneMask  = 0x1
)

// GetDone Command Done Interrupt Enable
func (r *RegisterIntensetType) GetDone() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldDoneMask) != 0
}

// SetDone Command Done Interrupt Enable
func (r *RegisterIntensetType) SetDone(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldDoneMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldDoneMask)
	}
}

const (
	RegisterIntensetFieldAddreShift = 1
	RegisterIntensetFieldAddreMask  = 0x2
)

// GetAddre Address Error Interrupt Enable
func (r *RegisterIntensetType) GetAddre() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldAddreMask) != 0
}

// SetAddre Address Error Interrupt Enable
func (r *RegisterIntensetType) SetAddre(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldAddreMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldAddreMask)
	}
}

const (
	RegisterIntensetFieldProgeShift = 2
	RegisterIntensetFieldProgeMask  = 0x4
)

// GetProge Programming Error Interrupt Enable
func (r *RegisterIntensetType) GetProge() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldProgeMask) != 0
}

// SetProge Programming Error Interrupt Enable
func (r *RegisterIntensetType) SetProge(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldProgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldProgeMask)
	}
}

const (
	RegisterIntensetFieldLockeShift = 3
	RegisterIntensetFieldLockeMask  = 0x8
)

// GetLocke Lock Error Interrupt Enable
func (r *RegisterIntensetType) GetLocke() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldLockeMask) != 0
}

// SetLocke Lock Error Interrupt Enable
func (r *RegisterIntensetType) SetLocke(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldLockeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldLockeMask)
	}
}

const (
	RegisterIntensetFieldEccseShift = 4
	RegisterIntensetFieldEccseMask  = 0x10
)

// GetEccse ECC Single Error Interrupt Enable
func (r *RegisterIntensetType) GetEccse() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldEccseMask) != 0
}

// SetEccse ECC Single Error Interrupt Enable
func (r *RegisterIntensetType) SetEccse(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldEccseMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldEccseMask)
	}
}

const (
	RegisterIntensetFieldEccdeShift = 5
	RegisterIntensetFieldEccdeMask  = 0x20
)

// GetEccde ECC Dual Error Interrupt Enable
func (r *RegisterIntensetType) GetEccde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldEccdeMask) != 0
}

// SetEccde ECC Dual Error Interrupt Enable
func (r *RegisterIntensetType) SetEccde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldEccdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldEccdeMask)
	}
}

const (
	RegisterIntensetFieldNvmeShift = 6
	RegisterIntensetFieldNvmeMask  = 0x40
)

// GetNvme NVM Error Interrupt Enable
func (r *RegisterIntensetType) GetNvme() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldNvmeMask) != 0
}

// SetNvme NVM Error Interrupt Enable
func (r *RegisterIntensetType) SetNvme(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldNvmeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldNvmeMask)
	}
}

const (
	RegisterIntensetFieldSuspShift = 7
	RegisterIntensetFieldSuspMask  = 0x80
)

// GetSusp Suspended Write Or Erase Interrupt Enable
func (r *RegisterIntensetType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSuspMask) != 0
}

// SetSusp Suspended Write Or Erase Interrupt Enable
func (r *RegisterIntensetType) SetSusp(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldSuspMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldSuspMask)
	}
}

const (
	RegisterIntensetFieldSeesfullShift = 8
	RegisterIntensetFieldSeesfullMask  = 0x100
)

// GetSeesfull Active SEES Full Interrupt Enable
func (r *RegisterIntensetType) GetSeesfull() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSeesfullMask) != 0
}

// SetSeesfull Active SEES Full Interrupt Enable
func (r *RegisterIntensetType) SetSeesfull(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldSeesfullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldSeesfullMask)
	}
}

const (
	RegisterIntensetFieldSeesovfShift = 9
	RegisterIntensetFieldSeesovfMask  = 0x200
)

// GetSeesovf Active SEES Overflow Interrupt Enable
func (r *RegisterIntensetType) GetSeesovf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSeesovfMask) != 0
}

// SetSeesovf Active SEES Overflow Interrupt Enable
func (r *RegisterIntensetType) SetSeesovf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldSeesovfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldSeesovfMask)
	}
}

const (
	RegisterIntensetFieldSeewrcShift = 10
	RegisterIntensetFieldSeewrcMask  = 0x400
)

// GetSeewrc SEE Write Completed Interrupt Enable
func (r *RegisterIntensetType) GetSeewrc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntensetFieldSeewrcMask) != 0
}

// SetSeewrc SEE Write Completed Interrupt Enable
func (r *RegisterIntensetType) SetSeewrc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntensetFieldSeewrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntensetFieldSeewrcMask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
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
	RegisterIntflagFieldDoneShift = 0
	RegisterIntflagFieldDoneMask  = 0x1
)

// GetDone Command Done
func (r *RegisterIntflagType) GetDone() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldDoneMask) != 0
}

// SetDone Command Done
func (r *RegisterIntflagType) SetDone(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldDoneMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldDoneMask)
	}
}

const (
	RegisterIntflagFieldAddreShift = 1
	RegisterIntflagFieldAddreMask  = 0x2
)

// GetAddre Address Error
func (r *RegisterIntflagType) GetAddre() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldAddreMask) != 0
}

// SetAddre Address Error
func (r *RegisterIntflagType) SetAddre(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldAddreMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldAddreMask)
	}
}

const (
	RegisterIntflagFieldProgeShift = 2
	RegisterIntflagFieldProgeMask  = 0x4
)

// GetProge Programming Error
func (r *RegisterIntflagType) GetProge() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldProgeMask) != 0
}

// SetProge Programming Error
func (r *RegisterIntflagType) SetProge(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldProgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldProgeMask)
	}
}

const (
	RegisterIntflagFieldLockeShift = 3
	RegisterIntflagFieldLockeMask  = 0x8
)

// GetLocke Lock Error
func (r *RegisterIntflagType) GetLocke() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldLockeMask) != 0
}

// SetLocke Lock Error
func (r *RegisterIntflagType) SetLocke(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldLockeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldLockeMask)
	}
}

const (
	RegisterIntflagFieldEccseShift = 4
	RegisterIntflagFieldEccseMask  = 0x10
)

// GetEccse ECC Single Error
func (r *RegisterIntflagType) GetEccse() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldEccseMask) != 0
}

// SetEccse ECC Single Error
func (r *RegisterIntflagType) SetEccse(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldEccseMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldEccseMask)
	}
}

const (
	RegisterIntflagFieldEccdeShift = 5
	RegisterIntflagFieldEccdeMask  = 0x20
)

// GetEccde ECC Dual Error
func (r *RegisterIntflagType) GetEccde() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldEccdeMask) != 0
}

// SetEccde ECC Dual Error
func (r *RegisterIntflagType) SetEccde(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldEccdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldEccdeMask)
	}
}

const (
	RegisterIntflagFieldNvmeShift = 6
	RegisterIntflagFieldNvmeMask  = 0x40
)

// GetNvme NVM Error
func (r *RegisterIntflagType) GetNvme() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldNvmeMask) != 0
}

// SetNvme NVM Error
func (r *RegisterIntflagType) SetNvme(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldNvmeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldNvmeMask)
	}
}

const (
	RegisterIntflagFieldSuspShift = 7
	RegisterIntflagFieldSuspMask  = 0x80
)

// GetSusp Suspended Write Or Erase Operation
func (r *RegisterIntflagType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSuspMask) != 0
}

// SetSusp Suspended Write Or Erase Operation
func (r *RegisterIntflagType) SetSusp(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldSuspMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldSuspMask)
	}
}

const (
	RegisterIntflagFieldSeesfullShift = 8
	RegisterIntflagFieldSeesfullMask  = 0x100
)

// GetSeesfull Active SEES Full
func (r *RegisterIntflagType) GetSeesfull() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSeesfullMask) != 0
}

// SetSeesfull Active SEES Full
func (r *RegisterIntflagType) SetSeesfull(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldSeesfullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldSeesfullMask)
	}
}

const (
	RegisterIntflagFieldSeesovfShift = 9
	RegisterIntflagFieldSeesovfMask  = 0x200
)

// GetSeesovf Active SEES Overflow
func (r *RegisterIntflagType) GetSeesovf() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSeesovfMask) != 0
}

// SetSeesovf Active SEES Overflow
func (r *RegisterIntflagType) SetSeesovf(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldSeesovfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldSeesovfMask)
	}
}

const (
	RegisterIntflagFieldSeewrcShift = 10
	RegisterIntflagFieldSeewrcMask  = 0x400
)

// GetSeewrc SEE Write Completed
func (r *RegisterIntflagType) GetSeewrc() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterIntflagFieldSeewrcMask) != 0
}

// SetSeewrc SEE Write Completed
func (r *RegisterIntflagType) SetSeewrc(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterIntflagFieldSeewrcMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterIntflagFieldSeewrcMask)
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
	RegisterStatusFieldReadyShift = 0
	RegisterStatusFieldReadyMask  = 0x1
)

// GetReady Ready to accept a command
func (r *RegisterStatusType) GetReady() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldReadyMask) != 0
}

const (
	RegisterStatusFieldPrmShift = 1
	RegisterStatusFieldPrmMask  = 0x2
)

// GetPrm Power Reduction Mode
func (r *RegisterStatusType) GetPrm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPrmMask) != 0
}

const (
	RegisterStatusFieldLoadShift = 2
	RegisterStatusFieldLoadMask  = 0x4
)

// GetLoad NVM Page Buffer Active Loading
func (r *RegisterStatusType) GetLoad() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLoadMask) != 0
}

const (
	RegisterStatusFieldSuspShift = 3
	RegisterStatusFieldSuspMask  = 0x8
)

// GetSusp NVM Write Or Erase Operation Is Suspended
func (r *RegisterStatusType) GetSusp() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSuspMask) != 0
}

const (
	RegisterStatusFieldAfirstShift = 4
	RegisterStatusFieldAfirstMask  = 0x10
)

// GetAfirst BANKA First
func (r *RegisterStatusType) GetAfirst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldAfirstMask) != 0
}

const (
	RegisterStatusFieldBpdisShift = 5
	RegisterStatusFieldBpdisMask  = 0x20
)

// GetBpdis Boot Loader Protection Disable
func (r *RegisterStatusType) GetBpdis() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBpdisMask) != 0
}

type RegisterStatusFieldBootprotEnumType uint8

const (
	// RegisterStatusFieldBootprotEnumV_0 0 kbytes
	RegisterStatusFieldBootprotEnumV_0 RegisterStatusFieldBootprotEnumType = 0xf

	// RegisterStatusFieldBootprotEnumV_8 8 kbytes
	RegisterStatusFieldBootprotEnumV_8 RegisterStatusFieldBootprotEnumType = 0xe

	// RegisterStatusFieldBootprotEnumV_16 16 kbytes
	RegisterStatusFieldBootprotEnumV_16 RegisterStatusFieldBootprotEnumType = 0xd

	// RegisterStatusFieldBootprotEnumV_24 24 kbytes
	RegisterStatusFieldBootprotEnumV_24 RegisterStatusFieldBootprotEnumType = 0xc

	// RegisterStatusFieldBootprotEnumV_32 32 kbytes
	RegisterStatusFieldBootprotEnumV_32 RegisterStatusFieldBootprotEnumType = 0xb

	// RegisterStatusFieldBootprotEnumV_40 40 kbytes
	RegisterStatusFieldBootprotEnumV_40 RegisterStatusFieldBootprotEnumType = 0xa

	// RegisterStatusFieldBootprotEnumV_48 48 kbytes
	RegisterStatusFieldBootprotEnumV_48 RegisterStatusFieldBootprotEnumType = 0x9

	// RegisterStatusFieldBootprotEnumV_56 56 kbytes
	RegisterStatusFieldBootprotEnumV_56 RegisterStatusFieldBootprotEnumType = 0x8

	// RegisterStatusFieldBootprotEnumV_64 64 kbytes
	RegisterStatusFieldBootprotEnumV_64 RegisterStatusFieldBootprotEnumType = 0x7

	// RegisterStatusFieldBootprotEnumV_72 72 kbytes
	RegisterStatusFieldBootprotEnumV_72 RegisterStatusFieldBootprotEnumType = 0x6

	// RegisterStatusFieldBootprotEnumV_80 80 kbytes
	RegisterStatusFieldBootprotEnumV_80 RegisterStatusFieldBootprotEnumType = 0x5

	// RegisterStatusFieldBootprotEnumV_88 88 kbytes
	RegisterStatusFieldBootprotEnumV_88 RegisterStatusFieldBootprotEnumType = 0x4

	// RegisterStatusFieldBootprotEnumV_96 96 kbytes
	RegisterStatusFieldBootprotEnumV_96 RegisterStatusFieldBootprotEnumType = 0x3

	// RegisterStatusFieldBootprotEnumV_104 104 kbytes
	RegisterStatusFieldBootprotEnumV_104 RegisterStatusFieldBootprotEnumType = 0x2

	// RegisterStatusFieldBootprotEnumV_112 112 kbytes
	RegisterStatusFieldBootprotEnumV_112 RegisterStatusFieldBootprotEnumType = 0x1

	// RegisterStatusFieldBootprotEnumV_120 120 kbytes
	RegisterStatusFieldBootprotEnumV_120 RegisterStatusFieldBootprotEnumType = 0x0

	RegisterStatusFieldBootprotShift = 8
	RegisterStatusFieldBootprotMask  = 0xf00
)

// GetBootprot Boot Loader Protection Size
func (r *RegisterStatusType) GetBootprot() RegisterStatusFieldBootprotEnumType {
	return RegisterStatusFieldBootprotEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldBootprotMask) >> RegisterStatusFieldBootprotShift)
}

// RegisterAddrType Address
type RegisterAddrType uint32

func (r *RegisterAddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrFieldAddrShift = 0
	RegisterAddrFieldAddrMask  = 0xffffff
)

// GetAddr NVM Address
func (r *RegisterAddrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr NVM Address
func (r *RegisterAddrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

// RegisterRunlockType Lock Section
type RegisterRunlockType uint32

func (r *RegisterRunlockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRunlockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRunlockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRunlockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRunlockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRunlockFieldRunlockShift = 0
	RegisterRunlockFieldRunlockMask  = 0xffffffff
)

// GetRunlock Region Un-Lock Bits
func (r *RegisterRunlockType) GetRunlock() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRunlockFieldRunlockMask) >> RegisterRunlockFieldRunlockShift)
}

// RegisterPbldataType Page Buffer Load Data x
type RegisterPbldataType uint32

func (r *RegisterPbldataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPbldataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPbldataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPbldataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPbldataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPbldataFieldDataShift = 0
	RegisterPbldataFieldDataMask  = 0xffffffff
)

// GetData Page Buffer Data
func (r *RegisterPbldataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPbldataFieldDataMask) >> RegisterPbldataFieldDataShift)
}

// RegisterEccerrType ECC Error Status Register
type RegisterEccerrType uint32

func (r *RegisterEccerrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEccerrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEccerrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEccerrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEccerrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEccerrFieldAddrShift = 0
	RegisterEccerrFieldAddrMask  = 0xffffff
)

// GetAddr Error Address
func (r *RegisterEccerrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrFieldAddrMask) >> RegisterEccerrFieldAddrShift)
}

type RegisterEccerrFieldTypelEnumType uint8

const (
	// RegisterEccerrFieldTypelEnumNone No Error Detected Since Last Read
	RegisterEccerrFieldTypelEnumNone RegisterEccerrFieldTypelEnumType = 0x0

	// RegisterEccerrFieldTypelEnumSingle At Least One Single Error Detected Since last Read
	RegisterEccerrFieldTypelEnumSingle RegisterEccerrFieldTypelEnumType = 0x1

	// RegisterEccerrFieldTypelEnumDual At Least One Dual Error Detected Since Last Read
	RegisterEccerrFieldTypelEnumDual RegisterEccerrFieldTypelEnumType = 0x2

	RegisterEccerrFieldTypelShift = 28
	RegisterEccerrFieldTypelMask  = 0x30000000
)

// GetTypel Low Double-Word Error Type
func (r *RegisterEccerrType) GetTypel() RegisterEccerrFieldTypelEnumType {
	return RegisterEccerrFieldTypelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrFieldTypelMask) >> RegisterEccerrFieldTypelShift)
}

type RegisterEccerrFieldTypehEnumType uint8

const (
	// RegisterEccerrFieldTypehEnumNone No Error Detected Since Last Read
	RegisterEccerrFieldTypehEnumNone RegisterEccerrFieldTypehEnumType = 0x0

	// RegisterEccerrFieldTypehEnumSingle At Least One Single Error Detected Since last Read
	RegisterEccerrFieldTypehEnumSingle RegisterEccerrFieldTypehEnumType = 0x1

	// RegisterEccerrFieldTypehEnumDual At Least One Dual Error Detected Since Last Read
	RegisterEccerrFieldTypehEnumDual RegisterEccerrFieldTypehEnumType = 0x2

	RegisterEccerrFieldTypehShift = 30
	RegisterEccerrFieldTypehMask  = 0xc0000000
)

// GetTypeh High Double-Word Error Type
func (r *RegisterEccerrType) GetTypeh() RegisterEccerrFieldTypehEnumType {
	return RegisterEccerrFieldTypehEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEccerrFieldTypehMask) >> RegisterEccerrFieldTypehShift)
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
	RegisterDbgctrlFieldEccdisShift = 0
	RegisterDbgctrlFieldEccdisMask  = 0x1
)

// GetEccdis Debugger ECC Read Disable
func (r *RegisterDbgctrlType) GetEccdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldEccdisMask) != 0
}

// SetEccdis Debugger ECC Read Disable
func (r *RegisterDbgctrlType) SetEccdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldEccdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldEccdisMask)
	}
}

const (
	RegisterDbgctrlFieldEccelogShift = 1
	RegisterDbgctrlFieldEccelogMask  = 0x2
)

// GetEccelog Debugger ECC Error Tracking Mode
func (r *RegisterDbgctrlType) GetEccelog() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldEccelogMask) != 0
}

// SetEccelog Debugger ECC Error Tracking Mode
func (r *RegisterDbgctrlType) SetEccelog(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldEccelogMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldEccelogMask)
	}
}

// RegisterSeecfgType SmartEEPROM Configuration Register
type RegisterSeecfgType uint8

func (r *RegisterSeecfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSeecfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSeecfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSeecfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSeecfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterSeecfgFieldWmodeEnumType bool

const (
	// RegisterSeecfgFieldWmodeEnumUnbuffered A NVM write command is issued after each write in the pagebuffer
	RegisterSeecfgFieldWmodeEnumUnbuffered RegisterSeecfgFieldWmodeEnumType = false

	// RegisterSeecfgFieldWmodeEnumBuffered A NVM write command is issued when a write to a new page is requested
	RegisterSeecfgFieldWmodeEnumBuffered RegisterSeecfgFieldWmodeEnumType = true

	RegisterSeecfgFieldWmodeShift = 0
	RegisterSeecfgFieldWmodeMask  = 0x1
)

// GetWmode Write Mode
func (r *RegisterSeecfgType) GetWmode() RegisterSeecfgFieldWmodeEnumType {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSeecfgFieldWmodeMask) != 0
}

// SetWmode Write Mode
func (r *RegisterSeecfgType) SetWmode(value RegisterSeecfgFieldWmodeEnumType) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSeecfgFieldWmodeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSeecfgFieldWmodeMask)
	}
}

const (
	RegisterSeecfgFieldAprdisShift = 1
	RegisterSeecfgFieldAprdisMask  = 0x2
)

// GetAprdis Automatic Page Reallocation Disable
func (r *RegisterSeecfgType) GetAprdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterSeecfgFieldAprdisMask) != 0
}

// SetAprdis Automatic Page Reallocation Disable
func (r *RegisterSeecfgType) SetAprdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterSeecfgFieldAprdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterSeecfgFieldAprdisMask)
	}
}

// RegisterSeestatType SmartEEPROM Status Register
type RegisterSeestatType uint32

func (r *RegisterSeestatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSeestatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSeestatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSeestatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSeestatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSeestatFieldAseesShift = 0
	RegisterSeestatFieldAseesMask  = 0x1
)

// GetAsees Active SmartEEPROM Sector
func (r *RegisterSeestatType) GetAsees() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldAseesMask) != 0
}

const (
	RegisterSeestatFieldLoadShift = 1
	RegisterSeestatFieldLoadMask  = 0x2
)

// GetLoad Page Buffer Loaded
func (r *RegisterSeestatType) GetLoad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldLoadMask) != 0
}

const (
	RegisterSeestatFieldBusyShift = 2
	RegisterSeestatFieldBusyMask  = 0x4
)

// GetBusy Busy
func (r *RegisterSeestatType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldBusyMask) != 0
}

const (
	RegisterSeestatFieldLockShift = 3
	RegisterSeestatFieldLockMask  = 0x8
)

// GetLock SmartEEPROM Write Access Is Locked
func (r *RegisterSeestatType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldLockMask) != 0
}

const (
	RegisterSeestatFieldRlockShift = 4
	RegisterSeestatFieldRlockMask  = 0x10
)

// GetRlock SmartEEPROM Write Access To Register Address Space Is Locked
func (r *RegisterSeestatType) GetRlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldRlockMask) != 0
}

const (
	RegisterSeestatFieldSblkShift = 8
	RegisterSeestatFieldSblkMask  = 0xf00
)

// GetSblk Blocks Number In a Sector
func (r *RegisterSeestatType) GetSblk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldSblkMask) >> RegisterSeestatFieldSblkShift)
}

const (
	RegisterSeestatFieldPszShift = 16
	RegisterSeestatFieldPszMask  = 0x70000
)

// GetPsz SmartEEPROM Page Size
func (r *RegisterSeestatType) GetPsz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSeestatFieldPszMask) >> RegisterSeestatFieldPszShift)
}
