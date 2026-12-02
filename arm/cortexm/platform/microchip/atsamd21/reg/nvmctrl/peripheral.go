//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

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
	Param    RegisterParamType
	Intenclr RegisterIntenclrType
	_        [3]byte
	Intenset RegisterIntensetType
	_        [3]byte
	Intflag  RegisterIntflagType
	_        [3]byte
	Status   RegisterStatusType
	_        [2]byte
	Addr     RegisterAddrType
	Lock     RegisterLockType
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

type RegisterCtrlaFieldCmdEnumType uint8

const (
	// RegisterCtrlaFieldCmdEnumEr Erase Row - Erases the row addressed by the ADDR register.
	RegisterCtrlaFieldCmdEnumEr RegisterCtrlaFieldCmdEnumType = 0x2

	// RegisterCtrlaFieldCmdEnumWp Write Page - Writes the contents of the page buffer to the page addressed by the ADDR register.
	RegisterCtrlaFieldCmdEnumWp RegisterCtrlaFieldCmdEnumType = 0x4

	// RegisterCtrlaFieldCmdEnumEar Erase Auxiliary Row - Erases the auxiliary row addressed by the ADDR register. This command can be given only when the security bit is not set and only to the user configuration row.
	RegisterCtrlaFieldCmdEnumEar RegisterCtrlaFieldCmdEnumType = 0x5

	// RegisterCtrlaFieldCmdEnumWap Write Auxiliary Page - Writes the contents of the page buffer to the page addressed by the ADDR register. This command can be given only when the security bit is not set and only to the user configuration row.
	RegisterCtrlaFieldCmdEnumWap RegisterCtrlaFieldCmdEnumType = 0x6

	// RegisterCtrlaFieldCmdEnumSf Security Flow Command
	RegisterCtrlaFieldCmdEnumSf RegisterCtrlaFieldCmdEnumType = 0xa

	// RegisterCtrlaFieldCmdEnumWl Write lockbits
	RegisterCtrlaFieldCmdEnumWl RegisterCtrlaFieldCmdEnumType = 0xf

	// RegisterCtrlaFieldCmdEnumLr Lock Region - Locks the region containing the address location in the ADDR register.
	RegisterCtrlaFieldCmdEnumLr RegisterCtrlaFieldCmdEnumType = 0x40

	// RegisterCtrlaFieldCmdEnumUr Unlock Region - Unlocks the region containing the address location in the ADDR register.
	RegisterCtrlaFieldCmdEnumUr RegisterCtrlaFieldCmdEnumType = 0x41

	// RegisterCtrlaFieldCmdEnumSprm Sets the power reduction mode.
	RegisterCtrlaFieldCmdEnumSprm RegisterCtrlaFieldCmdEnumType = 0x42

	// RegisterCtrlaFieldCmdEnumCprm Clears the power reduction mode.
	RegisterCtrlaFieldCmdEnumCprm RegisterCtrlaFieldCmdEnumType = 0x43

	// RegisterCtrlaFieldCmdEnumPbc Page Buffer Clear - Clears the page buffer.
	RegisterCtrlaFieldCmdEnumPbc RegisterCtrlaFieldCmdEnumType = 0x44

	// RegisterCtrlaFieldCmdEnumSsb Set Security Bit - Sets the security bit by writing 0x00 to the first byte in the lockbit row.
	RegisterCtrlaFieldCmdEnumSsb RegisterCtrlaFieldCmdEnumType = 0x45

	// RegisterCtrlaFieldCmdEnumInvall Invalidates all cache lines.
	RegisterCtrlaFieldCmdEnumInvall RegisterCtrlaFieldCmdEnumType = 0x46

	RegisterCtrlaFieldCmdShift = 0
	RegisterCtrlaFieldCmdMask  = 0x7f
)

// GetCmd Command
func (r *RegisterCtrlaType) GetCmd() RegisterCtrlaFieldCmdEnumType {
	return RegisterCtrlaFieldCmdEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldCmdMask) >> RegisterCtrlaFieldCmdShift)
}

// SetCmd Command
func (r *RegisterCtrlaType) SetCmd(value RegisterCtrlaFieldCmdEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldCmdMask)|(uint16(value)<<RegisterCtrlaFieldCmdShift))
}

type RegisterCtrlaFieldCmdexEnumType uint8

const (
	// RegisterCtrlaFieldCmdexEnumKey Execution Key
	RegisterCtrlaFieldCmdexEnumKey RegisterCtrlaFieldCmdexEnumType = 0xa5

	RegisterCtrlaFieldCmdexShift = 8
	RegisterCtrlaFieldCmdexMask  = 0xff00
)

// GetCmdex Command Execution
func (r *RegisterCtrlaType) GetCmdex() RegisterCtrlaFieldCmdexEnumType {
	return RegisterCtrlaFieldCmdexEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldCmdexMask) >> RegisterCtrlaFieldCmdexShift)
}

// SetCmdex Command Execution
func (r *RegisterCtrlaType) SetCmdex(value RegisterCtrlaFieldCmdexEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterCtrlaFieldCmdexMask)|(uint16(value)<<RegisterCtrlaFieldCmdexShift))
}

// RegisterCtrlbType Control B
type RegisterCtrlbType uint32

func (r *RegisterCtrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrlbFieldRwsEnumType uint8

const (
	// RegisterCtrlbFieldRwsEnumSingle Single Auto Wait State
	RegisterCtrlbFieldRwsEnumSingle RegisterCtrlbFieldRwsEnumType = 0x0

	// RegisterCtrlbFieldRwsEnumHalf Half Auto Wait State
	RegisterCtrlbFieldRwsEnumHalf RegisterCtrlbFieldRwsEnumType = 0x1

	// RegisterCtrlbFieldRwsEnumDual Dual Auto Wait State
	RegisterCtrlbFieldRwsEnumDual RegisterCtrlbFieldRwsEnumType = 0x2

	RegisterCtrlbFieldRwsShift = 1
	RegisterCtrlbFieldRwsMask  = 0x1e
)

// GetRws NVM Read Wait States
func (r *RegisterCtrlbType) GetRws() RegisterCtrlbFieldRwsEnumType {
	return RegisterCtrlbFieldRwsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldRwsMask) >> RegisterCtrlbFieldRwsShift)
}

// SetRws NVM Read Wait States
func (r *RegisterCtrlbType) SetRws(value RegisterCtrlbFieldRwsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldRwsMask)|(uint32(value)<<RegisterCtrlbFieldRwsShift))
}

const (
	RegisterCtrlbFieldManwShift = 7
	RegisterCtrlbFieldManwMask  = 0x80
)

// GetManw Manual Write
func (r *RegisterCtrlbType) GetManw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldManwMask) != 0
}

// SetManw Manual Write
func (r *RegisterCtrlbType) SetManw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldManwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldManwMask)
	}
}

type RegisterCtrlbFieldSleepprmEnumType uint8

const (
	// RegisterCtrlbFieldSleepprmEnumWakeonaccess NVM block enters low-power mode when entering sleep.NVM block exits low-power mode upon first access.
	RegisterCtrlbFieldSleepprmEnumWakeonaccess RegisterCtrlbFieldSleepprmEnumType = 0x0

	// RegisterCtrlbFieldSleepprmEnumWakeupinstant NVM block enters low-power mode when entering sleep.NVM block exits low-power mode when exiting sleep.
	RegisterCtrlbFieldSleepprmEnumWakeupinstant RegisterCtrlbFieldSleepprmEnumType = 0x1

	// RegisterCtrlbFieldSleepprmEnumDisabled Auto power reduction disabled.
	RegisterCtrlbFieldSleepprmEnumDisabled RegisterCtrlbFieldSleepprmEnumType = 0x3

	RegisterCtrlbFieldSleepprmShift = 8
	RegisterCtrlbFieldSleepprmMask  = 0x300
)

// GetSleepprm Power Reduction Mode during Sleep
func (r *RegisterCtrlbType) GetSleepprm() RegisterCtrlbFieldSleepprmEnumType {
	return RegisterCtrlbFieldSleepprmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldSleepprmMask) >> RegisterCtrlbFieldSleepprmShift)
}

// SetSleepprm Power Reduction Mode during Sleep
func (r *RegisterCtrlbType) SetSleepprm(value RegisterCtrlbFieldSleepprmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldSleepprmMask)|(uint32(value)<<RegisterCtrlbFieldSleepprmShift))
}

type RegisterCtrlbFieldReadmodeEnumType uint8

const (
	// RegisterCtrlbFieldReadmodeEnumNo_miss_penalty The NVM Controller (cache system) does not insert wait states on a cache miss. Gives the best system performance.
	RegisterCtrlbFieldReadmodeEnumNo_miss_penalty RegisterCtrlbFieldReadmodeEnumType = 0x0

	// RegisterCtrlbFieldReadmodeEnumLow_power Reduces power consumption of the cache system, but inserts a wait state each time there is a cache miss. This mode may not be relevant if CPU performance is required, as the application will be stalled and may lead to increase run time.
	RegisterCtrlbFieldReadmodeEnumLow_power RegisterCtrlbFieldReadmodeEnumType = 0x1

	// RegisterCtrlbFieldReadmodeEnumDeterministic The cache system ensures that a cache hit or miss takes the same amount of time, determined by the number of programmed flash wait states. This mode can be used for real-time applications that require deterministic execution timings.
	RegisterCtrlbFieldReadmodeEnumDeterministic RegisterCtrlbFieldReadmodeEnumType = 0x2

	RegisterCtrlbFieldReadmodeShift = 16
	RegisterCtrlbFieldReadmodeMask  = 0x30000
)

// GetReadmode NVMCTRL Read Mode
func (r *RegisterCtrlbType) GetReadmode() RegisterCtrlbFieldReadmodeEnumType {
	return RegisterCtrlbFieldReadmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldReadmodeMask) >> RegisterCtrlbFieldReadmodeShift)
}

// SetReadmode NVMCTRL Read Mode
func (r *RegisterCtrlbType) SetReadmode(value RegisterCtrlbFieldReadmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldReadmodeMask)|(uint32(value)<<RegisterCtrlbFieldReadmodeShift))
}

const (
	RegisterCtrlbFieldCachedisShift = 18
	RegisterCtrlbFieldCachedisMask  = 0x40000
)

// GetCachedis Cache Disable
func (r *RegisterCtrlbType) GetCachedis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlbFieldCachedisMask) != 0
}

// SetCachedis Cache Disable
func (r *RegisterCtrlbType) SetCachedis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlbFieldCachedisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlbFieldCachedisMask)
	}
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

// SetNvmp NVM Pages
func (r *RegisterParamType) SetNvmp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterParamFieldNvmpMask)|(uint32(value)<<RegisterParamFieldNvmpShift))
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

// SetPsz Page Size
func (r *RegisterParamType) SetPsz(value RegisterParamFieldPszEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterParamFieldPszMask)|(uint32(value)<<RegisterParamFieldPszShift))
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
	RegisterIntenclrFieldReadyShift = 0
	RegisterIntenclrFieldReadyMask  = 0x1
)

// GetReady NVM Ready Interrupt Enable
func (r *RegisterIntenclrType) GetReady() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldReadyMask) != 0
}

// SetReady NVM Ready Interrupt Enable
func (r *RegisterIntenclrType) SetReady(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldReadyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldReadyMask)
	}
}

const (
	RegisterIntenclrFieldErrorShift = 1
	RegisterIntenclrFieldErrorMask  = 0x2
)

// GetError Error Interrupt Enable
func (r *RegisterIntenclrType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// SetError Error Interrupt Enable
func (r *RegisterIntenclrType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntenclrFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntenclrFieldErrorMask)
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
	RegisterIntensetFieldReadyShift = 0
	RegisterIntensetFieldReadyMask  = 0x1
)

// GetReady NVM Ready Interrupt Enable
func (r *RegisterIntensetType) GetReady() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldReadyMask) != 0
}

// SetReady NVM Ready Interrupt Enable
func (r *RegisterIntensetType) SetReady(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldReadyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldReadyMask)
	}
}

const (
	RegisterIntensetFieldErrorShift = 1
	RegisterIntensetFieldErrorMask  = 0x2
)

// GetError Error Interrupt Enable
func (r *RegisterIntensetType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrorMask) != 0
}

// SetError Error Interrupt Enable
func (r *RegisterIntensetType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntensetFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntensetFieldErrorMask)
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
	RegisterIntflagFieldReadyShift = 0
	RegisterIntflagFieldReadyMask  = 0x1
)

// GetReady NVM Ready
func (r *RegisterIntflagType) GetReady() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldReadyMask) != 0
}

// SetReady NVM Ready
func (r *RegisterIntflagType) SetReady(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldReadyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldReadyMask)
	}
}

const (
	RegisterIntflagFieldErrorShift = 1
	RegisterIntflagFieldErrorMask  = 0x2
)

// GetError Error
func (r *RegisterIntflagType) GetError() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrorMask) != 0
}

// SetError Error
func (r *RegisterIntflagType) SetError(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterIntflagFieldErrorMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterIntflagFieldErrorMask)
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
	RegisterStatusFieldPrmShift = 0
	RegisterStatusFieldPrmMask  = 0x1
)

// GetPrm Power Reduction Mode
func (r *RegisterStatusType) GetPrm() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldPrmMask) != 0
}

// SetPrm Power Reduction Mode
func (r *RegisterStatusType) SetPrm(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldPrmMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldPrmMask)
	}
}

const (
	RegisterStatusFieldLoadShift = 1
	RegisterStatusFieldLoadMask  = 0x2
)

// GetLoad NVM Page Buffer Active Loading
func (r *RegisterStatusType) GetLoad() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLoadMask) != 0
}

// SetLoad NVM Page Buffer Active Loading
func (r *RegisterStatusType) SetLoad(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldLoadMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldLoadMask)
	}
}

const (
	RegisterStatusFieldProgeShift = 2
	RegisterStatusFieldProgeMask  = 0x4
)

// GetProge Programming Error Status
func (r *RegisterStatusType) GetProge() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldProgeMask) != 0
}

// SetProge Programming Error Status
func (r *RegisterStatusType) SetProge(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldProgeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldProgeMask)
	}
}

const (
	RegisterStatusFieldLockeShift = 3
	RegisterStatusFieldLockeMask  = 0x8
)

// GetLocke Lock Error Status
func (r *RegisterStatusType) GetLocke() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldLockeMask) != 0
}

// SetLocke Lock Error Status
func (r *RegisterStatusType) SetLocke(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldLockeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldLockeMask)
	}
}

const (
	RegisterStatusFieldNvmeShift = 4
	RegisterStatusFieldNvmeMask  = 0x10
)

// GetNvme NVM Error
func (r *RegisterStatusType) GetNvme() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldNvmeMask) != 0
}

// SetNvme NVM Error
func (r *RegisterStatusType) SetNvme(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldNvmeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldNvmeMask)
	}
}

const (
	RegisterStatusFieldSbShift = 8
	RegisterStatusFieldSbMask  = 0x100
)

// GetSb Security Bit Status
func (r *RegisterStatusType) GetSb() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterStatusFieldSbMask) != 0
}

// SetSb Security Bit Status
func (r *RegisterStatusType) SetSb(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterStatusFieldSbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterStatusFieldSbMask)
	}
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
	RegisterAddrFieldAddrMask  = 0x3fffff
)

// GetAddr NVM Address
func (r *RegisterAddrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrFieldAddrMask) >> RegisterAddrFieldAddrShift)
}

// SetAddr NVM Address
func (r *RegisterAddrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrFieldAddrMask)|(uint32(value)<<RegisterAddrFieldAddrShift))
}

// RegisterLockType Lock Section
type RegisterLockType uint16

func (r *RegisterLockType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLockType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLockType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLockType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLockType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLockFieldLockShift = 0
	RegisterLockFieldLockMask  = 0xffff
)

// GetLock Region Lock Bits
func (r *RegisterLockType) GetLock() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLockFieldLockMask) >> RegisterLockFieldLockShift)
}

// SetLock Region Lock Bits
func (r *RegisterLockType) SetLock(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLockFieldLockMask)|(uint16(value)<<RegisterLockFieldLockShift))
}
