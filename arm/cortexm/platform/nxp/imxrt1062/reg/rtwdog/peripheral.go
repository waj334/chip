//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package rtwdog

import (
	"unsafe"
	"volatile"
)

var (
	Rtwdog = (*_rtwdog)(unsafe.Pointer(uintptr(0x400bc000)))
)

type _rtwdog struct {
	Cs    RegisterCsType
	Cnt   RegisterCntType
	Toval RegisterTovalType
	Win   RegisterWinType
}

// RegisterCsType Watchdog Control and Status Register
type RegisterCsType uint32

func (r *RegisterCsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCsType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCsType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3ff)&^mask)
}

func (r *RegisterCsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCsFieldStopEnumType bool

const (
	// RegisterCsFieldStopEnumStop_0 Watchdog disabled in chip stop mode.
	RegisterCsFieldStopEnumStop_0 RegisterCsFieldStopEnumType = false

	// RegisterCsFieldStopEnumStop_1 Watchdog enabled in chip stop mode.
	RegisterCsFieldStopEnumStop_1 RegisterCsFieldStopEnumType = true

	RegisterCsFieldStopShift = 0
	RegisterCsFieldStopMask  = 0x1
)

// GetStop Stop Enable
func (r *RegisterCsType) GetStop() RegisterCsFieldStopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldStopMask) != 0
}

// SetStop Stop Enable
func (r *RegisterCsType) SetStop(value RegisterCsFieldStopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fe)|RegisterCsFieldStopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fe)&^RegisterCsFieldStopMask)
	}
}

type RegisterCsFieldWaitEnumType bool

const (
	// RegisterCsFieldWaitEnumWait_0 Watchdog disabled in chip wait mode.
	RegisterCsFieldWaitEnumWait_0 RegisterCsFieldWaitEnumType = false

	// RegisterCsFieldWaitEnumWait_1 Watchdog enabled in chip wait mode.
	RegisterCsFieldWaitEnumWait_1 RegisterCsFieldWaitEnumType = true

	RegisterCsFieldWaitShift = 1
	RegisterCsFieldWaitMask  = 0x2
)

// GetWait Wait Enable
func (r *RegisterCsType) GetWait() RegisterCsFieldWaitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldWaitMask) != 0
}

// SetWait Wait Enable
func (r *RegisterCsType) SetWait(value RegisterCsFieldWaitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fd)|RegisterCsFieldWaitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fd)&^RegisterCsFieldWaitMask)
	}
}

type RegisterCsFieldDbgEnumType bool

const (
	// RegisterCsFieldDbgEnumDbg_0 Watchdog disabled in chip debug mode.
	RegisterCsFieldDbgEnumDbg_0 RegisterCsFieldDbgEnumType = false

	// RegisterCsFieldDbgEnumDbg_1 Watchdog enabled in chip debug mode.
	RegisterCsFieldDbgEnumDbg_1 RegisterCsFieldDbgEnumType = true

	RegisterCsFieldDbgShift = 2
	RegisterCsFieldDbgMask  = 0x4
)

// GetDbg Debug Enable
func (r *RegisterCsType) GetDbg() RegisterCsFieldDbgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldDbgMask) != 0
}

// SetDbg Debug Enable
func (r *RegisterCsType) SetDbg(value RegisterCsFieldDbgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fb)|RegisterCsFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3fb)&^RegisterCsFieldDbgMask)
	}
}

type RegisterCsFieldTstEnumType uint8

const (
	// RegisterCsFieldTstEnumTst_0 Watchdog test mode disabled.
	RegisterCsFieldTstEnumTst_0 RegisterCsFieldTstEnumType = 0x0

	// RegisterCsFieldTstEnumTst_1 Watchdog user mode enabled. (Watchdog test mode disabled.) After testing the watchdog, software should use this setting to indicate that the watchdog is functioning normally in user mode.
	RegisterCsFieldTstEnumTst_1 RegisterCsFieldTstEnumType = 0x1

	// RegisterCsFieldTstEnumTst_2 Watchdog test mode enabled, only the low byte is used. CNT[CNTLOW] is compared with TOVAL[TOVALLOW].
	RegisterCsFieldTstEnumTst_2 RegisterCsFieldTstEnumType = 0x2

	// RegisterCsFieldTstEnumTst_3 Watchdog test mode enabled, only the high byte is used. CNT[CNTHIGH] is compared with TOVAL[TOVALHIGH].
	RegisterCsFieldTstEnumTst_3 RegisterCsFieldTstEnumType = 0x3

	RegisterCsFieldTstShift = 3
	RegisterCsFieldTstMask  = 0x18
)

// GetTst Watchdog Test
func (r *RegisterCsType) GetTst() RegisterCsFieldTstEnumType {
	return RegisterCsFieldTstEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldTstMask) >> RegisterCsFieldTstShift)
}

// SetTst Watchdog Test
func (r *RegisterCsType) SetTst(value RegisterCsFieldTstEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3e7)|(uint32(value)<<RegisterCsFieldTstShift))
}

type RegisterCsFieldUpdateEnumType bool

const (
	// RegisterCsFieldUpdateEnumUpdate_0 Updates not allowed. After the initial configuration, the watchdog cannot be later modified without forcing a reset.
	RegisterCsFieldUpdateEnumUpdate_0 RegisterCsFieldUpdateEnumType = false

	// RegisterCsFieldUpdateEnumUpdate_1 Updates allowed. Software can modify the watchdog configuration registers within 128 bus clocks after performing the unlock write sequence.
	RegisterCsFieldUpdateEnumUpdate_1 RegisterCsFieldUpdateEnumType = true

	RegisterCsFieldUpdateShift = 5
	RegisterCsFieldUpdateMask  = 0x20
)

// GetUpdate Allow updates
func (r *RegisterCsType) GetUpdate() RegisterCsFieldUpdateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldUpdateMask) != 0
}

// SetUpdate Allow updates
func (r *RegisterCsType) SetUpdate(value RegisterCsFieldUpdateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3df)|RegisterCsFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3df)&^RegisterCsFieldUpdateMask)
	}
}

type RegisterCsFieldIntEnumType bool

const (
	// RegisterCsFieldIntEnumInt_0 Watchdog interrupts are disabled. Watchdog resets are not delayed.
	RegisterCsFieldIntEnumInt_0 RegisterCsFieldIntEnumType = false

	// RegisterCsFieldIntEnumInt_1 Watchdog interrupts are enabled. Watchdog resets are delayed by 128 bus clocks from the interrupt vector fetch.
	RegisterCsFieldIntEnumInt_1 RegisterCsFieldIntEnumType = true

	RegisterCsFieldIntShift = 6
	RegisterCsFieldIntMask  = 0x40
)

// GetInt Watchdog Interrupt
func (r *RegisterCsType) GetInt() RegisterCsFieldIntEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldIntMask) != 0
}

// SetInt Watchdog Interrupt
func (r *RegisterCsType) SetInt(value RegisterCsFieldIntEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3bf)|RegisterCsFieldIntMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3bf)&^RegisterCsFieldIntMask)
	}
}

type RegisterCsFieldEnEnumType bool

const (
	// RegisterCsFieldEnEnumEn_0 Watchdog disabled.
	RegisterCsFieldEnEnumEn_0 RegisterCsFieldEnEnumType = false

	// RegisterCsFieldEnEnumEn_1 Watchdog enabled.
	RegisterCsFieldEnEnumEn_1 RegisterCsFieldEnEnumType = true

	RegisterCsFieldEnShift = 7
	RegisterCsFieldEnMask  = 0x80
)

// GetEn Watchdog Enable
func (r *RegisterCsType) GetEn() RegisterCsFieldEnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldEnMask) != 0
}

// SetEn Watchdog Enable
func (r *RegisterCsType) SetEn(value RegisterCsFieldEnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb37f)|RegisterCsFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb37f)&^RegisterCsFieldEnMask)
	}
}

type RegisterCsFieldClkEnumType uint8

const (
	// RegisterCsFieldClkEnumClk_0 Bus clock
	RegisterCsFieldClkEnumClk_0 RegisterCsFieldClkEnumType = 0x0

	// RegisterCsFieldClkEnumClk_1 LPO clock
	RegisterCsFieldClkEnumClk_1 RegisterCsFieldClkEnumType = 0x1

	// RegisterCsFieldClkEnumClk_2 INTCLK (internal clock)
	RegisterCsFieldClkEnumClk_2 RegisterCsFieldClkEnumType = 0x2

	// RegisterCsFieldClkEnumClk_3 ERCLK (external reference clock)
	RegisterCsFieldClkEnumClk_3 RegisterCsFieldClkEnumType = 0x3

	RegisterCsFieldClkShift = 8
	RegisterCsFieldClkMask  = 0x300
)

// GetClk Watchdog Clock
func (r *RegisterCsType) GetClk() RegisterCsFieldClkEnumType {
	return RegisterCsFieldClkEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldClkMask) >> RegisterCsFieldClkShift)
}

// SetClk Watchdog Clock
func (r *RegisterCsType) SetClk(value RegisterCsFieldClkEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb0ff)|(uint32(value)<<RegisterCsFieldClkShift))
}

type RegisterCsFieldRcsEnumType bool

const (
	// RegisterCsFieldRcsEnumRcs_0 Reconfiguring WDOG.
	RegisterCsFieldRcsEnumRcs_0 RegisterCsFieldRcsEnumType = false

	// RegisterCsFieldRcsEnumRcs_1 Reconfiguration is successful.
	RegisterCsFieldRcsEnumRcs_1 RegisterCsFieldRcsEnumType = true

	RegisterCsFieldRcsShift = 10
	RegisterCsFieldRcsMask  = 0x400
)

// GetRcs Reconfiguration Success
func (r *RegisterCsType) GetRcs() RegisterCsFieldRcsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldRcsMask) != 0
}

type RegisterCsFieldUlkEnumType bool

const (
	// RegisterCsFieldUlkEnumUlk_0 WDOG is locked.
	RegisterCsFieldUlkEnumUlk_0 RegisterCsFieldUlkEnumType = false

	// RegisterCsFieldUlkEnumUlk_1 WDOG is unlocked.
	RegisterCsFieldUlkEnumUlk_1 RegisterCsFieldUlkEnumType = true

	RegisterCsFieldUlkShift = 11
	RegisterCsFieldUlkMask  = 0x800
)

// GetUlk Unlock status
func (r *RegisterCsType) GetUlk() RegisterCsFieldUlkEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldUlkMask) != 0
}

type RegisterCsFieldPresEnumType bool

const (
	// RegisterCsFieldPresEnumPres_0 256 prescaler disabled.
	RegisterCsFieldPresEnumPres_0 RegisterCsFieldPresEnumType = false

	// RegisterCsFieldPresEnumPres_1 256 prescaler enabled.
	RegisterCsFieldPresEnumPres_1 RegisterCsFieldPresEnumType = true

	RegisterCsFieldPresShift = 12
	RegisterCsFieldPresMask  = 0x1000
)

// GetPres Watchdog prescaler
func (r *RegisterCsType) GetPres() RegisterCsFieldPresEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldPresMask) != 0
}

// SetPres Watchdog prescaler
func (r *RegisterCsType) SetPres(value RegisterCsFieldPresEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xa3ff)|RegisterCsFieldPresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xa3ff)&^RegisterCsFieldPresMask)
	}
}

type RegisterCsFieldCmd32enEnumType bool

const (
	// RegisterCsFieldCmd32enEnumCmd32en_0 Disables support for 32-bit refresh/unlock command write words. Only 16-bit or 8-bit is supported.
	RegisterCsFieldCmd32enEnumCmd32en_0 RegisterCsFieldCmd32enEnumType = false

	// RegisterCsFieldCmd32enEnumCmd32en_1 Enables support for 32-bit refresh/unlock command write words. 16-bit or 8-bit is NOT supported.
	RegisterCsFieldCmd32enEnumCmd32en_1 RegisterCsFieldCmd32enEnumType = true

	RegisterCsFieldCmd32enShift = 13
	RegisterCsFieldCmd32enMask  = 0x2000
)

// GetCmd32en Enables or disables WDOG support for 32-bit (otherwise 16-bit or 8-bit) refresh/unlock command write words
func (r *RegisterCsType) GetCmd32en() RegisterCsFieldCmd32enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldCmd32enMask) != 0
}

// SetCmd32en Enables or disables WDOG support for 32-bit (otherwise 16-bit or 8-bit) refresh/unlock command write words
func (r *RegisterCsType) SetCmd32en(value RegisterCsFieldCmd32enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x93ff)|RegisterCsFieldCmd32enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x93ff)&^RegisterCsFieldCmd32enMask)
	}
}

type RegisterCsFieldFlgEnumType bool

const (
	// RegisterCsFieldFlgEnumFlg_0 No interrupt occurred.
	RegisterCsFieldFlgEnumFlg_0 RegisterCsFieldFlgEnumType = false

	// RegisterCsFieldFlgEnumFlg_1 An interrupt occurred.
	RegisterCsFieldFlgEnumFlg_1 RegisterCsFieldFlgEnumType = true

	RegisterCsFieldFlgShift = 14
	RegisterCsFieldFlgMask  = 0x4000
)

// GetFlg Watchdog Interrupt Flag
func (r *RegisterCsType) GetFlg() RegisterCsFieldFlgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldFlgMask) != 0
}

// ClearFlg Watchdog Interrupt Flag
//
// ClearFlg clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCsType) ClearFlg() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb3ff)|RegisterCsFieldFlgMask)
}

type RegisterCsFieldWinEnumType bool

const (
	// RegisterCsFieldWinEnumWin_0 Window mode disabled.
	RegisterCsFieldWinEnumWin_0 RegisterCsFieldWinEnumType = false

	// RegisterCsFieldWinEnumWin_1 Window mode enabled.
	RegisterCsFieldWinEnumWin_1 RegisterCsFieldWinEnumType = true

	RegisterCsFieldWinShift = 15
	RegisterCsFieldWinMask  = 0x8000
)

// GetWin Watchdog Window
func (r *RegisterCsType) GetWin() RegisterCsFieldWinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsFieldWinMask) != 0
}

// SetWin Watchdog Window
func (r *RegisterCsType) SetWin(value RegisterCsFieldWinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33ff)|RegisterCsFieldWinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33ff)&^RegisterCsFieldWinMask)
	}
}

// RegisterCntType Watchdog Counter Register
type RegisterCntType uint32

func (r *RegisterCntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCntFieldCntlowShift = 0
	RegisterCntFieldCntlowMask  = 0xff
)

// GetCntlow Low byte of the Watchdog Counter
func (r *RegisterCntType) GetCntlow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCntFieldCntlowMask) >> RegisterCntFieldCntlowShift)
}

// SetCntlow Low byte of the Watchdog Counter
func (r *RegisterCntType) SetCntlow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCntFieldCntlowMask)|(uint32(value)<<RegisterCntFieldCntlowShift))
}

const (
	RegisterCntFieldCnthighShift = 8
	RegisterCntFieldCnthighMask  = 0xff00
)

// GetCnthigh High byte of the Watchdog Counter
func (r *RegisterCntType) GetCnthigh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCntFieldCnthighMask) >> RegisterCntFieldCnthighShift)
}

// SetCnthigh High byte of the Watchdog Counter
func (r *RegisterCntType) SetCnthigh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCntFieldCnthighMask)|(uint32(value)<<RegisterCntFieldCnthighShift))
}

// RegisterTovalType Watchdog Timeout Value Register
type RegisterTovalType uint32

func (r *RegisterTovalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTovalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTovalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTovalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTovalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTovalFieldTovallowShift = 0
	RegisterTovalFieldTovallowMask  = 0xff
)

// GetTovallow Low byte of the timeout value
func (r *RegisterTovalType) GetTovallow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTovalFieldTovallowMask) >> RegisterTovalFieldTovallowShift)
}

// SetTovallow Low byte of the timeout value
func (r *RegisterTovalType) SetTovallow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTovalFieldTovallowMask)|(uint32(value)<<RegisterTovalFieldTovallowShift))
}

const (
	RegisterTovalFieldTovalhighShift = 8
	RegisterTovalFieldTovalhighMask  = 0xff00
)

// GetTovalhigh High byte of the timeout value
func (r *RegisterTovalType) GetTovalhigh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTovalFieldTovalhighMask) >> RegisterTovalFieldTovalhighShift)
}

// SetTovalhigh High byte of the timeout value
func (r *RegisterTovalType) SetTovalhigh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTovalFieldTovalhighMask)|(uint32(value)<<RegisterTovalFieldTovalhighShift))
}

// RegisterWinType Watchdog Window Register
type RegisterWinType uint32

func (r *RegisterWinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWinFieldWinlowShift = 0
	RegisterWinFieldWinlowMask  = 0xff
)

// GetWinlow Low byte of Watchdog Window
func (r *RegisterWinType) GetWinlow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWinFieldWinlowMask) >> RegisterWinFieldWinlowShift)
}

// SetWinlow Low byte of Watchdog Window
func (r *RegisterWinType) SetWinlow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWinFieldWinlowMask)|(uint32(value)<<RegisterWinFieldWinlowShift))
}

const (
	RegisterWinFieldWinhighShift = 8
	RegisterWinFieldWinhighMask  = 0xff00
)

// GetWinhigh High byte of Watchdog Window
func (r *RegisterWinType) GetWinhigh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWinFieldWinhighMask) >> RegisterWinFieldWinhighShift)
}

// SetWinhigh High byte of Watchdog Window
func (r *RegisterWinType) SetWinhigh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWinFieldWinhighMask)|(uint32(value)<<RegisterWinFieldWinhighShift))
}
