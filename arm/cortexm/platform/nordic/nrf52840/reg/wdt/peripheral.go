//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package wdt

import (
	"unsafe"
	"volatile"
)

var (
	Wdt = (*_wdt)(unsafe.Pointer(uintptr(0x40010000)))
)

type _wdt struct {
	Tasksstart    RegisterTasksstartType
	_             [252]byte
	Eventstimeout RegisterEventstimeoutType
	_             [512]byte
	Intenset      RegisterIntensetType
	Intenclr      RegisterIntenclrType
	_             [244]byte
	Runstatus     RegisterRunstatusType
	Reqstatus     RegisterReqstatusType
	_             [252]byte
	Crv           RegisterCrvType
	Rren          RegisterRrenType
	Config        RegisterConfigType
	_             [240]byte
	Rr            [8]RegisterRrType
}

// RegisterTasksstartType Start the watchdog
type RegisterTasksstartType uint32

func (r *RegisterTasksstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartFieldTasks_startEnumType bool

const (
	// RegisterTasksstartFieldTasksstartEnumTrigger Trigger task
	RegisterTasksstartFieldTasksstartEnumTrigger RegisterTasksstartFieldTasks_startEnumType = true

	RegisterTasksstartFieldTasksstartShift = 0
	RegisterTasksstartFieldTasksstartMask  = 0x1
)

// SetTasksstart Start the watchdog
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterEventstimeoutType Watchdog timeout
type RegisterEventstimeoutType uint32

func (r *RegisterEventstimeoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstimeoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstimeoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstimeoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstimeoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstimeoutFieldEvents_timeoutEnumType bool

const (
	// RegisterEventstimeoutFieldEventstimeoutEnumNotgenerated Event not generated
	RegisterEventstimeoutFieldEventstimeoutEnumNotgenerated RegisterEventstimeoutFieldEvents_timeoutEnumType = false

	// RegisterEventstimeoutFieldEventstimeoutEnumGenerated Event generated
	RegisterEventstimeoutFieldEventstimeoutEnumGenerated RegisterEventstimeoutFieldEvents_timeoutEnumType = true

	RegisterEventstimeoutFieldEventstimeoutShift = 0
	RegisterEventstimeoutFieldEventstimeoutMask  = 0x1
)

// GetEventstimeout Watchdog timeout
func (r *RegisterEventstimeoutType) GetEventstimeout() RegisterEventstimeoutFieldEvents_timeoutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstimeoutFieldEventstimeoutMask) != 0
}

// SetEventstimeout Watchdog timeout
func (r *RegisterEventstimeoutType) SetEventstimeout(value RegisterEventstimeoutFieldEvents_timeoutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstimeoutFieldEventstimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstimeoutFieldEventstimeoutMask)
	}
}

// RegisterIntensetType Enable interrupt
type RegisterIntensetType uint32

func (r *RegisterIntensetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntensetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldTimeoutEnumType bool

const (
	// RegisterIntensetFieldTimeoutEnumDisabled Read: Disabled
	RegisterIntensetFieldTimeoutEnumDisabled RegisterIntensetFieldTimeoutEnumType = false

	// RegisterIntensetFieldTimeoutEnumEnabled Read: Enabled
	RegisterIntensetFieldTimeoutEnumEnabled RegisterIntensetFieldTimeoutEnumType = true

	// RegisterIntensetFieldTimeoutEnumSet Enable
	RegisterIntensetFieldTimeoutEnumSet RegisterIntensetFieldTimeoutEnumType = true

	RegisterIntensetFieldTimeoutShift = 0
	RegisterIntensetFieldTimeoutMask  = 0x1
)

// GetTimeout Write '1' to enable interrupt for event TIMEOUT
func (r *RegisterIntensetType) GetTimeout() RegisterIntensetFieldTimeoutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTimeoutMask) != 0
}

// SetTimeout Write '1' to enable interrupt for event TIMEOUT
//
// SetTimeout sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetTimeout() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldTimeoutMask)
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldTimeoutEnumType bool

const (
	// RegisterIntenclrFieldTimeoutEnumDisabled Read: Disabled
	RegisterIntenclrFieldTimeoutEnumDisabled RegisterIntenclrFieldTimeoutEnumType = false

	// RegisterIntenclrFieldTimeoutEnumEnabled Read: Enabled
	RegisterIntenclrFieldTimeoutEnumEnabled RegisterIntenclrFieldTimeoutEnumType = true

	// RegisterIntenclrFieldTimeoutEnumClear Disable
	RegisterIntenclrFieldTimeoutEnumClear RegisterIntenclrFieldTimeoutEnumType = true

	RegisterIntenclrFieldTimeoutShift = 0
	RegisterIntenclrFieldTimeoutMask  = 0x1
)

// GetTimeout Write '1' to disable interrupt for event TIMEOUT
func (r *RegisterIntenclrType) GetTimeout() RegisterIntenclrFieldTimeoutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTimeoutMask) != 0
}

// ClearTimeout Write '1' to disable interrupt for event TIMEOUT
//
// ClearTimeout clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearTimeout() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldTimeoutMask)
}

// RegisterRunstatusType Run status
type RegisterRunstatusType uint32

func (r *RegisterRunstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRunstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRunstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRunstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRunstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRunstatusFieldRunstatusEnumType bool

const (
	// RegisterRunstatusFieldRunstatusEnumNotrunning Watchdog not running
	RegisterRunstatusFieldRunstatusEnumNotrunning RegisterRunstatusFieldRunstatusEnumType = false

	// RegisterRunstatusFieldRunstatusEnumRunning Watchdog is running
	RegisterRunstatusFieldRunstatusEnumRunning RegisterRunstatusFieldRunstatusEnumType = true

	RegisterRunstatusFieldRunstatusShift = 0
	RegisterRunstatusFieldRunstatusMask  = 0x1
)

// GetRunstatus Indicates whether or not the watchdog is running
func (r *RegisterRunstatusType) GetRunstatus() RegisterRunstatusFieldRunstatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRunstatusFieldRunstatusMask) != 0
}

// RegisterReqstatusType Request status
type RegisterReqstatusType uint32

func (r *RegisterReqstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReqstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReqstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReqstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReqstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterReqstatusFieldRr0EnumType bool

const (
	// RegisterReqstatusFieldRr0EnumDisabledorrequested RR[0] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr0EnumDisabledorrequested RegisterReqstatusFieldRr0EnumType = false

	// RegisterReqstatusFieldRr0EnumEnabledandunrequested RR[0] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr0EnumEnabledandunrequested RegisterReqstatusFieldRr0EnumType = true

	RegisterReqstatusFieldRr0Shift = 0
	RegisterReqstatusFieldRr0Mask  = 0x1
)

// GetRr0 Request status for RR[0] register
func (r *RegisterReqstatusType) GetRr0() RegisterReqstatusFieldRr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr0Mask) != 0
}

type RegisterReqstatusFieldRr1EnumType bool

const (
	// RegisterReqstatusFieldRr1EnumDisabledorrequested RR[1] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr1EnumDisabledorrequested RegisterReqstatusFieldRr1EnumType = false

	// RegisterReqstatusFieldRr1EnumEnabledandunrequested RR[1] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr1EnumEnabledandunrequested RegisterReqstatusFieldRr1EnumType = true

	RegisterReqstatusFieldRr1Shift = 1
	RegisterReqstatusFieldRr1Mask  = 0x2
)

// GetRr1 Request status for RR[1] register
func (r *RegisterReqstatusType) GetRr1() RegisterReqstatusFieldRr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr1Mask) != 0
}

type RegisterReqstatusFieldRr2EnumType bool

const (
	// RegisterReqstatusFieldRr2EnumDisabledorrequested RR[2] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr2EnumDisabledorrequested RegisterReqstatusFieldRr2EnumType = false

	// RegisterReqstatusFieldRr2EnumEnabledandunrequested RR[2] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr2EnumEnabledandunrequested RegisterReqstatusFieldRr2EnumType = true

	RegisterReqstatusFieldRr2Shift = 2
	RegisterReqstatusFieldRr2Mask  = 0x4
)

// GetRr2 Request status for RR[2] register
func (r *RegisterReqstatusType) GetRr2() RegisterReqstatusFieldRr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr2Mask) != 0
}

type RegisterReqstatusFieldRr3EnumType bool

const (
	// RegisterReqstatusFieldRr3EnumDisabledorrequested RR[3] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr3EnumDisabledorrequested RegisterReqstatusFieldRr3EnumType = false

	// RegisterReqstatusFieldRr3EnumEnabledandunrequested RR[3] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr3EnumEnabledandunrequested RegisterReqstatusFieldRr3EnumType = true

	RegisterReqstatusFieldRr3Shift = 3
	RegisterReqstatusFieldRr3Mask  = 0x8
)

// GetRr3 Request status for RR[3] register
func (r *RegisterReqstatusType) GetRr3() RegisterReqstatusFieldRr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr3Mask) != 0
}

type RegisterReqstatusFieldRr4EnumType bool

const (
	// RegisterReqstatusFieldRr4EnumDisabledorrequested RR[4] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr4EnumDisabledorrequested RegisterReqstatusFieldRr4EnumType = false

	// RegisterReqstatusFieldRr4EnumEnabledandunrequested RR[4] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr4EnumEnabledandunrequested RegisterReqstatusFieldRr4EnumType = true

	RegisterReqstatusFieldRr4Shift = 4
	RegisterReqstatusFieldRr4Mask  = 0x10
)

// GetRr4 Request status for RR[4] register
func (r *RegisterReqstatusType) GetRr4() RegisterReqstatusFieldRr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr4Mask) != 0
}

type RegisterReqstatusFieldRr5EnumType bool

const (
	// RegisterReqstatusFieldRr5EnumDisabledorrequested RR[5] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr5EnumDisabledorrequested RegisterReqstatusFieldRr5EnumType = false

	// RegisterReqstatusFieldRr5EnumEnabledandunrequested RR[5] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr5EnumEnabledandunrequested RegisterReqstatusFieldRr5EnumType = true

	RegisterReqstatusFieldRr5Shift = 5
	RegisterReqstatusFieldRr5Mask  = 0x20
)

// GetRr5 Request status for RR[5] register
func (r *RegisterReqstatusType) GetRr5() RegisterReqstatusFieldRr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr5Mask) != 0
}

type RegisterReqstatusFieldRr6EnumType bool

const (
	// RegisterReqstatusFieldRr6EnumDisabledorrequested RR[6] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr6EnumDisabledorrequested RegisterReqstatusFieldRr6EnumType = false

	// RegisterReqstatusFieldRr6EnumEnabledandunrequested RR[6] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr6EnumEnabledandunrequested RegisterReqstatusFieldRr6EnumType = true

	RegisterReqstatusFieldRr6Shift = 6
	RegisterReqstatusFieldRr6Mask  = 0x40
)

// GetRr6 Request status for RR[6] register
func (r *RegisterReqstatusType) GetRr6() RegisterReqstatusFieldRr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr6Mask) != 0
}

type RegisterReqstatusFieldRr7EnumType bool

const (
	// RegisterReqstatusFieldRr7EnumDisabledorrequested RR[7] register is not enabled, or are already requesting reload
	RegisterReqstatusFieldRr7EnumDisabledorrequested RegisterReqstatusFieldRr7EnumType = false

	// RegisterReqstatusFieldRr7EnumEnabledandunrequested RR[7] register is enabled, and are not yet requesting reload
	RegisterReqstatusFieldRr7EnumEnabledandunrequested RegisterReqstatusFieldRr7EnumType = true

	RegisterReqstatusFieldRr7Shift = 7
	RegisterReqstatusFieldRr7Mask  = 0x80
)

// GetRr7 Request status for RR[7] register
func (r *RegisterReqstatusType) GetRr7() RegisterReqstatusFieldRr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReqstatusFieldRr7Mask) != 0
}

// RegisterCrvType Counter reload value
type RegisterCrvType uint32

func (r *RegisterCrvType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrvType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrvType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrvType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrvType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrvFieldCrvShift = 0
	RegisterCrvFieldCrvMask  = 0xffffffff
)

// GetCrv Counter reload value in number of cycles of the 32.768 kHz clock
func (r *RegisterCrvType) GetCrv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrvFieldCrvMask) >> RegisterCrvFieldCrvShift)
}

// SetCrv Counter reload value in number of cycles of the 32.768 kHz clock
func (r *RegisterCrvType) SetCrv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrvFieldCrvMask)|(uint32(value)<<RegisterCrvFieldCrvShift))
}

// RegisterRrenType Enable register for reload request registers
type RegisterRrenType uint32

func (r *RegisterRrenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRrenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRrenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRrenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRrenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRrenFieldRr0EnumType bool

const (
	// RegisterRrenFieldRr0EnumDisabled Disable RR[0] register
	RegisterRrenFieldRr0EnumDisabled RegisterRrenFieldRr0EnumType = false

	// RegisterRrenFieldRr0EnumEnabled Enable RR[0] register
	RegisterRrenFieldRr0EnumEnabled RegisterRrenFieldRr0EnumType = true

	RegisterRrenFieldRr0Shift = 0
	RegisterRrenFieldRr0Mask  = 0x1
)

// GetRr0 Enable or disable RR[0] register
func (r *RegisterRrenType) GetRr0() RegisterRrenFieldRr0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr0Mask) != 0
}

// SetRr0 Enable or disable RR[0] register
func (r *RegisterRrenType) SetRr0(value RegisterRrenFieldRr0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr0Mask)
	}
}

type RegisterRrenFieldRr1EnumType bool

const (
	// RegisterRrenFieldRr1EnumDisabled Disable RR[1] register
	RegisterRrenFieldRr1EnumDisabled RegisterRrenFieldRr1EnumType = false

	// RegisterRrenFieldRr1EnumEnabled Enable RR[1] register
	RegisterRrenFieldRr1EnumEnabled RegisterRrenFieldRr1EnumType = true

	RegisterRrenFieldRr1Shift = 1
	RegisterRrenFieldRr1Mask  = 0x2
)

// GetRr1 Enable or disable RR[1] register
func (r *RegisterRrenType) GetRr1() RegisterRrenFieldRr1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr1Mask) != 0
}

// SetRr1 Enable or disable RR[1] register
func (r *RegisterRrenType) SetRr1(value RegisterRrenFieldRr1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr1Mask)
	}
}

type RegisterRrenFieldRr2EnumType bool

const (
	// RegisterRrenFieldRr2EnumDisabled Disable RR[2] register
	RegisterRrenFieldRr2EnumDisabled RegisterRrenFieldRr2EnumType = false

	// RegisterRrenFieldRr2EnumEnabled Enable RR[2] register
	RegisterRrenFieldRr2EnumEnabled RegisterRrenFieldRr2EnumType = true

	RegisterRrenFieldRr2Shift = 2
	RegisterRrenFieldRr2Mask  = 0x4
)

// GetRr2 Enable or disable RR[2] register
func (r *RegisterRrenType) GetRr2() RegisterRrenFieldRr2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr2Mask) != 0
}

// SetRr2 Enable or disable RR[2] register
func (r *RegisterRrenType) SetRr2(value RegisterRrenFieldRr2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr2Mask)
	}
}

type RegisterRrenFieldRr3EnumType bool

const (
	// RegisterRrenFieldRr3EnumDisabled Disable RR[3] register
	RegisterRrenFieldRr3EnumDisabled RegisterRrenFieldRr3EnumType = false

	// RegisterRrenFieldRr3EnumEnabled Enable RR[3] register
	RegisterRrenFieldRr3EnumEnabled RegisterRrenFieldRr3EnumType = true

	RegisterRrenFieldRr3Shift = 3
	RegisterRrenFieldRr3Mask  = 0x8
)

// GetRr3 Enable or disable RR[3] register
func (r *RegisterRrenType) GetRr3() RegisterRrenFieldRr3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr3Mask) != 0
}

// SetRr3 Enable or disable RR[3] register
func (r *RegisterRrenType) SetRr3(value RegisterRrenFieldRr3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr3Mask)
	}
}

type RegisterRrenFieldRr4EnumType bool

const (
	// RegisterRrenFieldRr4EnumDisabled Disable RR[4] register
	RegisterRrenFieldRr4EnumDisabled RegisterRrenFieldRr4EnumType = false

	// RegisterRrenFieldRr4EnumEnabled Enable RR[4] register
	RegisterRrenFieldRr4EnumEnabled RegisterRrenFieldRr4EnumType = true

	RegisterRrenFieldRr4Shift = 4
	RegisterRrenFieldRr4Mask  = 0x10
)

// GetRr4 Enable or disable RR[4] register
func (r *RegisterRrenType) GetRr4() RegisterRrenFieldRr4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr4Mask) != 0
}

// SetRr4 Enable or disable RR[4] register
func (r *RegisterRrenType) SetRr4(value RegisterRrenFieldRr4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr4Mask)
	}
}

type RegisterRrenFieldRr5EnumType bool

const (
	// RegisterRrenFieldRr5EnumDisabled Disable RR[5] register
	RegisterRrenFieldRr5EnumDisabled RegisterRrenFieldRr5EnumType = false

	// RegisterRrenFieldRr5EnumEnabled Enable RR[5] register
	RegisterRrenFieldRr5EnumEnabled RegisterRrenFieldRr5EnumType = true

	RegisterRrenFieldRr5Shift = 5
	RegisterRrenFieldRr5Mask  = 0x20
)

// GetRr5 Enable or disable RR[5] register
func (r *RegisterRrenType) GetRr5() RegisterRrenFieldRr5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr5Mask) != 0
}

// SetRr5 Enable or disable RR[5] register
func (r *RegisterRrenType) SetRr5(value RegisterRrenFieldRr5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr5Mask)
	}
}

type RegisterRrenFieldRr6EnumType bool

const (
	// RegisterRrenFieldRr6EnumDisabled Disable RR[6] register
	RegisterRrenFieldRr6EnumDisabled RegisterRrenFieldRr6EnumType = false

	// RegisterRrenFieldRr6EnumEnabled Enable RR[6] register
	RegisterRrenFieldRr6EnumEnabled RegisterRrenFieldRr6EnumType = true

	RegisterRrenFieldRr6Shift = 6
	RegisterRrenFieldRr6Mask  = 0x40
)

// GetRr6 Enable or disable RR[6] register
func (r *RegisterRrenType) GetRr6() RegisterRrenFieldRr6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr6Mask) != 0
}

// SetRr6 Enable or disable RR[6] register
func (r *RegisterRrenType) SetRr6(value RegisterRrenFieldRr6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr6Mask)
	}
}

type RegisterRrenFieldRr7EnumType bool

const (
	// RegisterRrenFieldRr7EnumDisabled Disable RR[7] register
	RegisterRrenFieldRr7EnumDisabled RegisterRrenFieldRr7EnumType = false

	// RegisterRrenFieldRr7EnumEnabled Enable RR[7] register
	RegisterRrenFieldRr7EnumEnabled RegisterRrenFieldRr7EnumType = true

	RegisterRrenFieldRr7Shift = 7
	RegisterRrenFieldRr7Mask  = 0x80
)

// GetRr7 Enable or disable RR[7] register
func (r *RegisterRrenType) GetRr7() RegisterRrenFieldRr7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRrenFieldRr7Mask) != 0
}

// SetRr7 Enable or disable RR[7] register
func (r *RegisterRrenType) SetRr7(value RegisterRrenFieldRr7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRrenFieldRr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRrenFieldRr7Mask)
	}
}

// RegisterConfigType Configuration register
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigFieldSleepEnumType bool

const (
	// RegisterConfigFieldSleepEnumPause Pause watchdog while the CPU is sleeping
	RegisterConfigFieldSleepEnumPause RegisterConfigFieldSleepEnumType = false

	// RegisterConfigFieldSleepEnumRun Keep the watchdog running while the CPU is sleeping
	RegisterConfigFieldSleepEnumRun RegisterConfigFieldSleepEnumType = true

	RegisterConfigFieldSleepShift = 0
	RegisterConfigFieldSleepMask  = 0x1
)

// GetSleep Configure the watchdog to either be paused, or kept running, while the CPU is sleeping
func (r *RegisterConfigType) GetSleep() RegisterConfigFieldSleepEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSleepMask) != 0
}

// SetSleep Configure the watchdog to either be paused, or kept running, while the CPU is sleeping
func (r *RegisterConfigType) SetSleep(value RegisterConfigFieldSleepEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldSleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldSleepMask)
	}
}

type RegisterConfigFieldHaltEnumType bool

const (
	// RegisterConfigFieldHaltEnumPause Pause watchdog while the CPU is halted by the debugger
	RegisterConfigFieldHaltEnumPause RegisterConfigFieldHaltEnumType = false

	// RegisterConfigFieldHaltEnumRun Keep the watchdog running while the CPU is halted by the debugger
	RegisterConfigFieldHaltEnumRun RegisterConfigFieldHaltEnumType = true

	RegisterConfigFieldHaltShift = 3
	RegisterConfigFieldHaltMask  = 0x8
)

// GetHalt Configure the watchdog to either be paused, or kept running, while the CPU is halted by the debugger
func (r *RegisterConfigType) GetHalt() RegisterConfigFieldHaltEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldHaltMask) != 0
}

// SetHalt Configure the watchdog to either be paused, or kept running, while the CPU is halted by the debugger
func (r *RegisterConfigType) SetHalt(value RegisterConfigFieldHaltEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfigFieldHaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldHaltMask)
	}
}

// RegisterRrType Description collection: Reload request n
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

type RegisterRrFieldRrEnumType uint32

const (
	// RegisterRrFieldRrEnumReload Value to request a reload of the watchdog timer
	RegisterRrFieldRrEnumReload RegisterRrFieldRrEnumType = 0x6e524635

	RegisterRrFieldRrShift = 0
	RegisterRrFieldRrMask  = 0xffffffff
)

// SetRr Reload request register
func (r *RegisterRrType) SetRr(value RegisterRrFieldRrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRrFieldRrMask)|(uint32(value)<<RegisterRrFieldRrShift))
}
