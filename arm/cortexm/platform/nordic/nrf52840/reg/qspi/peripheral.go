//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package qspi

import (
	"unsafe"
	"volatile"
)

var (
	Qspi = (*_qspi)(unsafe.Pointer(uintptr(0x40029000)))
)

type _qspi struct {
	Tasksactivate   RegisterTasksactivateType
	Tasksreadstart  RegisterTasksreadstartType
	Taskswritestart RegisterTaskswritestartType
	Taskserasestart RegisterTaskserasestartType
	Tasksdeactivate RegisterTasksdeactivateType
	_               [236]byte
	Eventsready     RegisterEventsreadyType
	_               [508]byte
	Inten           RegisterIntenType
	Intenset        RegisterIntensetType
	Intenclr        RegisterIntenclrType
	_               [500]byte
	Enable          RegisterEnableType
	Read            _subRead
	Write           _subWrite
	Erase           _subErase
	Psel            _subPsel
	Xipoffset       RegisterXipoffsetType
	Ifconfig0       RegisterIfconfig0Type
	_               [184]byte
	Ifconfig1       RegisterIfconfig1Type
	Status          RegisterStatusType
	_               [12]byte
	Dpmdur          RegisterDpmdurType
	_               [12]byte
	Addrconf        RegisterAddrconfType
	_               [12]byte
	Cinstrconf      RegisterCinstrconfType
	Cinstrdat0      RegisterCinstrdat0Type
	Cinstrdat1      RegisterCinstrdat1Type
	Iftiming        RegisterIftimingType
}

type _subRead struct {
	Src RegisterSrcType
	Dst RegisterDstType
	Cnt RegisterCntType
}

type _subWrite struct {
	Dst RegisterDstType
	Src RegisterSrcType
	Cnt RegisterCntType
}

type _subErase struct {
	Ptr RegisterPtrType
	Len RegisterLenType
}

type _subPsel struct {
	Sck RegisterSckType
	Csn RegisterCsnType
	_   [4]byte
	Io0 RegisterIo0Type
	Io1 RegisterIo1Type
	Io2 RegisterIo2Type
	Io3 RegisterIo3Type
}

// RegisterTasksactivateType Activate QSPI interface
type RegisterTasksactivateType uint32

func (r *RegisterTasksactivateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksactivateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksactivateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksactivateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksactivateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksactivateFieldTasks_activateEnumType bool

const (
	// RegisterTasksactivateFieldTasksactivateEnumTrigger Trigger task
	RegisterTasksactivateFieldTasksactivateEnumTrigger RegisterTasksactivateFieldTasks_activateEnumType = true

	RegisterTasksactivateFieldTasksactivateShift = 0
	RegisterTasksactivateFieldTasksactivateMask  = 0x1
)

// SetTasksactivate Activate QSPI interface
func (r *RegisterTasksactivateType) SetTasksactivate(value RegisterTasksactivateFieldTasks_activateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksactivateFieldTasksactivateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksactivateFieldTasksactivateMask)
	}
}

// RegisterTasksreadstartType Start transfer from external flash memory to internal RAM
type RegisterTasksreadstartType uint32

func (r *RegisterTasksreadstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksreadstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksreadstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksreadstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksreadstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksreadstartFieldTasks_readstartEnumType bool

const (
	// RegisterTasksreadstartFieldTasksreadstartEnumTrigger Trigger task
	RegisterTasksreadstartFieldTasksreadstartEnumTrigger RegisterTasksreadstartFieldTasks_readstartEnumType = true

	RegisterTasksreadstartFieldTasksreadstartShift = 0
	RegisterTasksreadstartFieldTasksreadstartMask  = 0x1
)

// SetTasksreadstart Start transfer from external flash memory to internal RAM
func (r *RegisterTasksreadstartType) SetTasksreadstart(value RegisterTasksreadstartFieldTasks_readstartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksreadstartFieldTasksreadstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksreadstartFieldTasksreadstartMask)
	}
}

// RegisterTaskswritestartType Start transfer from internal RAM to external flash memory
type RegisterTaskswritestartType uint32

func (r *RegisterTaskswritestartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskswritestartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskswritestartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskswritestartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskswritestartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskswritestartFieldTasks_writestartEnumType bool

const (
	// RegisterTaskswritestartFieldTaskswritestartEnumTrigger Trigger task
	RegisterTaskswritestartFieldTaskswritestartEnumTrigger RegisterTaskswritestartFieldTasks_writestartEnumType = true

	RegisterTaskswritestartFieldTaskswritestartShift = 0
	RegisterTaskswritestartFieldTaskswritestartMask  = 0x1
)

// SetTaskswritestart Start transfer from internal RAM to external flash memory
func (r *RegisterTaskswritestartType) SetTaskswritestart(value RegisterTaskswritestartFieldTasks_writestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskswritestartFieldTaskswritestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskswritestartFieldTaskswritestartMask)
	}
}

// RegisterTaskserasestartType Start external flash memory erase operation
type RegisterTaskserasestartType uint32

func (r *RegisterTaskserasestartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskserasestartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskserasestartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskserasestartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskserasestartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskserasestartFieldTasks_erasestartEnumType bool

const (
	// RegisterTaskserasestartFieldTaskserasestartEnumTrigger Trigger task
	RegisterTaskserasestartFieldTaskserasestartEnumTrigger RegisterTaskserasestartFieldTasks_erasestartEnumType = true

	RegisterTaskserasestartFieldTaskserasestartShift = 0
	RegisterTaskserasestartFieldTaskserasestartMask  = 0x1
)

// SetTaskserasestart Start external flash memory erase operation
func (r *RegisterTaskserasestartType) SetTaskserasestart(value RegisterTaskserasestartFieldTasks_erasestartEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskserasestartFieldTaskserasestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskserasestartFieldTaskserasestartMask)
	}
}

// RegisterTasksdeactivateType Deactivate QSPI interface
type RegisterTasksdeactivateType uint32

func (r *RegisterTasksdeactivateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksdeactivateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksdeactivateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksdeactivateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksdeactivateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksdeactivateFieldTasks_deactivateEnumType bool

const (
	// RegisterTasksdeactivateFieldTasksdeactivateEnumTrigger Trigger task
	RegisterTasksdeactivateFieldTasksdeactivateEnumTrigger RegisterTasksdeactivateFieldTasks_deactivateEnumType = true

	RegisterTasksdeactivateFieldTasksdeactivateShift = 0
	RegisterTasksdeactivateFieldTasksdeactivateMask  = 0x1
)

// SetTasksdeactivate Deactivate QSPI interface
func (r *RegisterTasksdeactivateType) SetTasksdeactivate(value RegisterTasksdeactivateFieldTasks_deactivateEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksdeactivateFieldTasksdeactivateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksdeactivateFieldTasksdeactivateMask)
	}
}

// RegisterEventsreadyType QSPI peripheral is ready. This event will be generated as a response to any QSPI task.
type RegisterEventsreadyType uint32

func (r *RegisterEventsreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsreadyFieldEvents_readyEnumType bool

const (
	// RegisterEventsreadyFieldEventsreadyEnumNotgenerated Event not generated
	RegisterEventsreadyFieldEventsreadyEnumNotgenerated RegisterEventsreadyFieldEvents_readyEnumType = false

	// RegisterEventsreadyFieldEventsreadyEnumGenerated Event generated
	RegisterEventsreadyFieldEventsreadyEnumGenerated RegisterEventsreadyFieldEvents_readyEnumType = true

	RegisterEventsreadyFieldEventsreadyShift = 0
	RegisterEventsreadyFieldEventsreadyMask  = 0x1
)

// GetEventsready QSPI peripheral is ready. This event will be generated as a response to any QSPI task.
func (r *RegisterEventsreadyType) GetEventsready() RegisterEventsreadyFieldEvents_readyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsreadyFieldEventsreadyMask) != 0
}

// SetEventsready QSPI peripheral is ready. This event will be generated as a response to any QSPI task.
func (r *RegisterEventsreadyType) SetEventsready(value RegisterEventsreadyFieldEvents_readyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsreadyFieldEventsreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsreadyFieldEventsreadyMask)
	}
}

// RegisterIntenType Enable or disable interrupt
type RegisterIntenType uint32

func (r *RegisterIntenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenFieldReadyEnumType bool

const (
	// RegisterIntenFieldReadyEnumDisabled Disable
	RegisterIntenFieldReadyEnumDisabled RegisterIntenFieldReadyEnumType = false

	// RegisterIntenFieldReadyEnumEnabled Enable
	RegisterIntenFieldReadyEnumEnabled RegisterIntenFieldReadyEnumType = true

	RegisterIntenFieldReadyShift = 0
	RegisterIntenFieldReadyMask  = 0x1
)

// GetReady Enable or disable interrupt for event READY
func (r *RegisterIntenType) GetReady() RegisterIntenFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldReadyMask) != 0
}

// SetReady Enable or disable interrupt for event READY
func (r *RegisterIntenType) SetReady(value RegisterIntenFieldReadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldReadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldReadyMask)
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

type RegisterIntensetFieldReadyEnumType bool

const (
	// RegisterIntensetFieldReadyEnumDisabled Read: Disabled
	RegisterIntensetFieldReadyEnumDisabled RegisterIntensetFieldReadyEnumType = false

	// RegisterIntensetFieldReadyEnumEnabled Read: Enabled
	RegisterIntensetFieldReadyEnumEnabled RegisterIntensetFieldReadyEnumType = true

	// RegisterIntensetFieldReadyEnumSet Enable
	RegisterIntensetFieldReadyEnumSet RegisterIntensetFieldReadyEnumType = true

	RegisterIntensetFieldReadyShift = 0
	RegisterIntensetFieldReadyMask  = 0x1
)

// GetReady Write '1' to enable interrupt for event READY
func (r *RegisterIntensetType) GetReady() RegisterIntensetFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldReadyMask) != 0
}

// SetReady Write '1' to enable interrupt for event READY
//
// SetReady sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetReady() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldReadyMask)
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

type RegisterIntenclrFieldReadyEnumType bool

const (
	// RegisterIntenclrFieldReadyEnumDisabled Read: Disabled
	RegisterIntenclrFieldReadyEnumDisabled RegisterIntenclrFieldReadyEnumType = false

	// RegisterIntenclrFieldReadyEnumEnabled Read: Enabled
	RegisterIntenclrFieldReadyEnumEnabled RegisterIntenclrFieldReadyEnumType = true

	// RegisterIntenclrFieldReadyEnumClear Disable
	RegisterIntenclrFieldReadyEnumClear RegisterIntenclrFieldReadyEnumType = true

	RegisterIntenclrFieldReadyShift = 0
	RegisterIntenclrFieldReadyMask  = 0x1
)

// GetReady Write '1' to disable interrupt for event READY
func (r *RegisterIntenclrType) GetReady() RegisterIntenclrFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldReadyMask) != 0
}

// ClearReady Write '1' to disable interrupt for event READY
//
// ClearReady clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearReady() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldReadyMask)
}

// RegisterEnableType Enable QSPI peripheral and acquire the pins selected in PSELn registers
type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEnableFieldEnableEnumType bool

const (
	// RegisterEnableFieldEnableEnumDisabled Disable QSPI
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled Enable QSPI
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable or disable QSPI
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable or disable QSPI
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterXipoffsetType Address offset into the external memory for Execute in Place operation.
type RegisterXipoffsetType uint32

func (r *RegisterXipoffsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXipoffsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXipoffsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXipoffsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXipoffsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXipoffsetFieldXipoffsetShift = 0
	RegisterXipoffsetFieldXipoffsetMask  = 0xffffffff
)

// GetXipoffset Address offset into the external memory for Execute in Place operation. Value must be a multiple of 4.
func (r *RegisterXipoffsetType) GetXipoffset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterXipoffsetFieldXipoffsetMask) >> RegisterXipoffsetFieldXipoffsetShift)
}

// SetXipoffset Address offset into the external memory for Execute in Place operation. Value must be a multiple of 4.
func (r *RegisterXipoffsetType) SetXipoffset(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXipoffsetFieldXipoffsetMask)|(uint32(value)<<RegisterXipoffsetFieldXipoffsetShift))
}

// RegisterIfconfig0Type Interface configuration.
type RegisterIfconfig0Type uint32

func (r *RegisterIfconfig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIfconfig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIfconfig0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIfconfig0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIfconfig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIfconfig0FieldReadocEnumType uint8

const (
	// RegisterIfconfig0FieldReadocEnumFastread Single data line SPI. FAST_READ (opcode 0x0B).
	RegisterIfconfig0FieldReadocEnumFastread RegisterIfconfig0FieldReadocEnumType = 0x0

	// RegisterIfconfig0FieldReadocEnumRead2o Dual data line SPI. READ2O (opcode 0x3B).
	RegisterIfconfig0FieldReadocEnumRead2o RegisterIfconfig0FieldReadocEnumType = 0x1

	// RegisterIfconfig0FieldReadocEnumRead2io Dual data line SPI. READ2IO (opcode 0xBB).
	RegisterIfconfig0FieldReadocEnumRead2io RegisterIfconfig0FieldReadocEnumType = 0x2

	// RegisterIfconfig0FieldReadocEnumRead4o Quad data line SPI. READ4O (opcode 0x6B).
	RegisterIfconfig0FieldReadocEnumRead4o RegisterIfconfig0FieldReadocEnumType = 0x3

	// RegisterIfconfig0FieldReadocEnumRead4io Quad data line SPI. READ4IO (opcode 0xEB).
	RegisterIfconfig0FieldReadocEnumRead4io RegisterIfconfig0FieldReadocEnumType = 0x4

	RegisterIfconfig0FieldReadocShift = 0
	RegisterIfconfig0FieldReadocMask  = 0x7
)

// GetReadoc Configure number of data lines and opcode used for reading.
func (r *RegisterIfconfig0Type) GetReadoc() RegisterIfconfig0FieldReadocEnumType {
	return RegisterIfconfig0FieldReadocEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig0FieldReadocMask) >> RegisterIfconfig0FieldReadocShift)
}

// SetReadoc Configure number of data lines and opcode used for reading.
func (r *RegisterIfconfig0Type) SetReadoc(value RegisterIfconfig0FieldReadocEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig0FieldReadocMask)|(uint32(value)<<RegisterIfconfig0FieldReadocShift))
}

type RegisterIfconfig0FieldWriteocEnumType uint8

const (
	// RegisterIfconfig0FieldWriteocEnumPp Single data line SPI. PP (opcode 0x02).
	RegisterIfconfig0FieldWriteocEnumPp RegisterIfconfig0FieldWriteocEnumType = 0x0

	// RegisterIfconfig0FieldWriteocEnumPp2o Dual data line SPI. PP2O (opcode 0xA2).
	RegisterIfconfig0FieldWriteocEnumPp2o RegisterIfconfig0FieldWriteocEnumType = 0x1

	// RegisterIfconfig0FieldWriteocEnumPp4o Quad data line SPI. PP4O (opcode 0x32).
	RegisterIfconfig0FieldWriteocEnumPp4o RegisterIfconfig0FieldWriteocEnumType = 0x2

	// RegisterIfconfig0FieldWriteocEnumPp4io Quad data line SPI. PP4IO (opcode 0x38).
	RegisterIfconfig0FieldWriteocEnumPp4io RegisterIfconfig0FieldWriteocEnumType = 0x3

	RegisterIfconfig0FieldWriteocShift = 3
	RegisterIfconfig0FieldWriteocMask  = 0x38
)

// GetWriteoc Configure number of data lines and opcode used for writing.
func (r *RegisterIfconfig0Type) GetWriteoc() RegisterIfconfig0FieldWriteocEnumType {
	return RegisterIfconfig0FieldWriteocEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig0FieldWriteocMask) >> RegisterIfconfig0FieldWriteocShift)
}

// SetWriteoc Configure number of data lines and opcode used for writing.
func (r *RegisterIfconfig0Type) SetWriteoc(value RegisterIfconfig0FieldWriteocEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig0FieldWriteocMask)|(uint32(value)<<RegisterIfconfig0FieldWriteocShift))
}

type RegisterIfconfig0FieldAddrmodeEnumType bool

const (
	// RegisterIfconfig0FieldAddrmodeEnum24bit 24-bit addressing.
	RegisterIfconfig0FieldAddrmodeEnum24bit RegisterIfconfig0FieldAddrmodeEnumType = false

	// RegisterIfconfig0FieldAddrmodeEnum32bit 32-bit addressing.
	RegisterIfconfig0FieldAddrmodeEnum32bit RegisterIfconfig0FieldAddrmodeEnumType = true

	RegisterIfconfig0FieldAddrmodeShift = 6
	RegisterIfconfig0FieldAddrmodeMask  = 0x40
)

// GetAddrmode Addressing mode.
func (r *RegisterIfconfig0Type) GetAddrmode() RegisterIfconfig0FieldAddrmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig0FieldAddrmodeMask) != 0
}

// SetAddrmode Addressing mode.
func (r *RegisterIfconfig0Type) SetAddrmode(value RegisterIfconfig0FieldAddrmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIfconfig0FieldAddrmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig0FieldAddrmodeMask)
	}
}

type RegisterIfconfig0FieldDpmenableEnumType bool

const (
	// RegisterIfconfig0FieldDpmenableEnumDisable Disable DPM feature.
	RegisterIfconfig0FieldDpmenableEnumDisable RegisterIfconfig0FieldDpmenableEnumType = false

	// RegisterIfconfig0FieldDpmenableEnumEnable Enable DPM feature.
	RegisterIfconfig0FieldDpmenableEnumEnable RegisterIfconfig0FieldDpmenableEnumType = true

	RegisterIfconfig0FieldDpmenableShift = 7
	RegisterIfconfig0FieldDpmenableMask  = 0x80
)

// GetDpmenable Enable deep power-down mode (DPM) feature.
func (r *RegisterIfconfig0Type) GetDpmenable() RegisterIfconfig0FieldDpmenableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig0FieldDpmenableMask) != 0
}

// SetDpmenable Enable deep power-down mode (DPM) feature.
func (r *RegisterIfconfig0Type) SetDpmenable(value RegisterIfconfig0FieldDpmenableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIfconfig0FieldDpmenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig0FieldDpmenableMask)
	}
}

type RegisterIfconfig0FieldPpsizeEnumType bool

const (
	// RegisterIfconfig0FieldPpsizeEnum256bytes 256 bytes.
	RegisterIfconfig0FieldPpsizeEnum256bytes RegisterIfconfig0FieldPpsizeEnumType = false

	// RegisterIfconfig0FieldPpsizeEnum512bytes 512 bytes.
	RegisterIfconfig0FieldPpsizeEnum512bytes RegisterIfconfig0FieldPpsizeEnumType = true

	RegisterIfconfig0FieldPpsizeShift = 12
	RegisterIfconfig0FieldPpsizeMask  = 0x1000
)

// GetPpsize Page size for commands PP, PP2O, PP4O and PP4IO.
func (r *RegisterIfconfig0Type) GetPpsize() RegisterIfconfig0FieldPpsizeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig0FieldPpsizeMask) != 0
}

// SetPpsize Page size for commands PP, PP2O, PP4O and PP4IO.
func (r *RegisterIfconfig0Type) SetPpsize(value RegisterIfconfig0FieldPpsizeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIfconfig0FieldPpsizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig0FieldPpsizeMask)
	}
}

// RegisterIfconfig1Type Interface configuration.
type RegisterIfconfig1Type uint32

func (r *RegisterIfconfig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIfconfig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIfconfig1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIfconfig1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIfconfig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIfconfig1FieldSckdelayShift = 0
	RegisterIfconfig1FieldSckdelayMask  = 0xff
)

// GetSckdelay Minimum amount of time that the CSN pin must stay high before it can go low again. Value is specified in number of 16 MHz periods (62.5 ns).
func (r *RegisterIfconfig1Type) GetSckdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig1FieldSckdelayMask) >> RegisterIfconfig1FieldSckdelayShift)
}

// SetSckdelay Minimum amount of time that the CSN pin must stay high before it can go low again. Value is specified in number of 16 MHz periods (62.5 ns).
func (r *RegisterIfconfig1Type) SetSckdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig1FieldSckdelayMask)|(uint32(value)<<RegisterIfconfig1FieldSckdelayShift))
}

type RegisterIfconfig1FieldDpmenEnumType bool

const (
	// RegisterIfconfig1FieldDpmenEnumExit Exit DPM.
	RegisterIfconfig1FieldDpmenEnumExit RegisterIfconfig1FieldDpmenEnumType = false

	// RegisterIfconfig1FieldDpmenEnumEnter Enter DPM.
	RegisterIfconfig1FieldDpmenEnumEnter RegisterIfconfig1FieldDpmenEnumType = true

	RegisterIfconfig1FieldDpmenShift = 24
	RegisterIfconfig1FieldDpmenMask  = 0x1000000
)

// GetDpmen Enter/exit deep power-down mode (DPM) for external flash memory.
func (r *RegisterIfconfig1Type) GetDpmen() RegisterIfconfig1FieldDpmenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig1FieldDpmenMask) != 0
}

// SetDpmen Enter/exit deep power-down mode (DPM) for external flash memory.
func (r *RegisterIfconfig1Type) SetDpmen(value RegisterIfconfig1FieldDpmenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIfconfig1FieldDpmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig1FieldDpmenMask)
	}
}

type RegisterIfconfig1FieldSpimodeEnumType bool

const (
	// RegisterIfconfig1FieldSpimodeEnumMode0 Mode 0: Data are captured on the clock rising edge and data is output on a falling edge. Base level of clock is 0 (CPOL=0, CPHA=0).
	RegisterIfconfig1FieldSpimodeEnumMode0 RegisterIfconfig1FieldSpimodeEnumType = false

	// RegisterIfconfig1FieldSpimodeEnumMode3 Mode 3: Data are captured on the clock falling edge and data is output on a rising edge. Base level of clock is 1 (CPOL=1, CPHA=1).
	RegisterIfconfig1FieldSpimodeEnumMode3 RegisterIfconfig1FieldSpimodeEnumType = true

	RegisterIfconfig1FieldSpimodeShift = 25
	RegisterIfconfig1FieldSpimodeMask  = 0x2000000
)

// GetSpimode Select SPI mode.
func (r *RegisterIfconfig1Type) GetSpimode() RegisterIfconfig1FieldSpimodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig1FieldSpimodeMask) != 0
}

// SetSpimode Select SPI mode.
func (r *RegisterIfconfig1Type) SetSpimode(value RegisterIfconfig1FieldSpimodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIfconfig1FieldSpimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig1FieldSpimodeMask)
	}
}

const (
	RegisterIfconfig1FieldSckfreqShift = 28
	RegisterIfconfig1FieldSckfreqMask  = 0xf0000000
)

// GetSckfreq SCK frequency is given as 32 MHz / (SCKFREQ + 1).
func (r *RegisterIfconfig1Type) GetSckfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIfconfig1FieldSckfreqMask) >> RegisterIfconfig1FieldSckfreqShift)
}

// SetSckfreq SCK frequency is given as 32 MHz / (SCKFREQ + 1).
func (r *RegisterIfconfig1Type) SetSckfreq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIfconfig1FieldSckfreqMask)|(uint32(value)<<RegisterIfconfig1FieldSckfreqShift))
}

// RegisterStatusType Status register.
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStatusFieldDpmEnumType bool

const (
	// RegisterStatusFieldDpmEnumDisabled External flash is not in DPM.
	RegisterStatusFieldDpmEnumDisabled RegisterStatusFieldDpmEnumType = false

	// RegisterStatusFieldDpmEnumEnabled External flash is in DPM.
	RegisterStatusFieldDpmEnumEnabled RegisterStatusFieldDpmEnumType = true

	RegisterStatusFieldDpmShift = 2
	RegisterStatusFieldDpmMask  = 0x4
)

// GetDpm Deep power-down mode (DPM) status of external flash.
func (r *RegisterStatusType) GetDpm() RegisterStatusFieldDpmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpmMask) != 0
}

type RegisterStatusFieldReadyEnumType bool

const (
	// RegisterStatusFieldReadyEnumReady QSPI peripheral is ready. It is allowed to trigger new tasks, writing custom instructions or enter/exit DPM.
	RegisterStatusFieldReadyEnumReady RegisterStatusFieldReadyEnumType = true

	// RegisterStatusFieldReadyEnumBusy QSPI peripheral is busy. It is not allowed to trigger any new tasks, writing custom instructions or enter/exit DPM.
	RegisterStatusFieldReadyEnumBusy RegisterStatusFieldReadyEnumType = false

	RegisterStatusFieldReadyShift = 3
	RegisterStatusFieldReadyMask  = 0x8
)

// GetReady Ready status.
func (r *RegisterStatusType) GetReady() RegisterStatusFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldReadyMask) != 0
}

const (
	RegisterStatusFieldSregShift = 24
	RegisterStatusFieldSregMask  = 0xff000000
)

// GetSreg Value of external flash device Status Register. When the external flash has two bytes status register this field includes the value of the low byte.
func (r *RegisterStatusType) GetSreg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSregMask) >> RegisterStatusFieldSregShift)
}

// RegisterDpmdurType Set the duration required to enter/exit deep power-down mode (DPM).
type RegisterDpmdurType uint32

func (r *RegisterDpmdurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpmdurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpmdurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpmdurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpmdurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpmdurFieldEnterShift = 0
	RegisterDpmdurFieldEnterMask  = 0xffff
)

// GetEnter Duration needed by external flash to enter DPM. Duration is given as ENTER * 256 * 62.5 ns.
func (r *RegisterDpmdurType) GetEnter() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpmdurFieldEnterMask) >> RegisterDpmdurFieldEnterShift)
}

// SetEnter Duration needed by external flash to enter DPM. Duration is given as ENTER * 256 * 62.5 ns.
func (r *RegisterDpmdurType) SetEnter(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpmdurFieldEnterMask)|(uint32(value)<<RegisterDpmdurFieldEnterShift))
}

const (
	RegisterDpmdurFieldExitShift = 16
	RegisterDpmdurFieldExitMask  = 0xffff0000
)

// GetExit Duration needed by external flash to exit DPM. Duration is given as EXIT * 256 * 62.5 ns.
func (r *RegisterDpmdurType) GetExit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpmdurFieldExitMask) >> RegisterDpmdurFieldExitShift)
}

// SetExit Duration needed by external flash to exit DPM. Duration is given as EXIT * 256 * 62.5 ns.
func (r *RegisterDpmdurType) SetExit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpmdurFieldExitMask)|(uint32(value)<<RegisterDpmdurFieldExitShift))
}

// RegisterAddrconfType Extended address configuration.
type RegisterAddrconfType uint32

func (r *RegisterAddrconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrconfFieldOpcodeShift = 0
	RegisterAddrconfFieldOpcodeMask  = 0xff
)

// GetOpcode Opcode that enters the 32-bit addressing mode.
func (r *RegisterAddrconfType) GetOpcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldOpcodeMask) >> RegisterAddrconfFieldOpcodeShift)
}

// SetOpcode Opcode that enters the 32-bit addressing mode.
func (r *RegisterAddrconfType) SetOpcode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldOpcodeMask)|(uint32(value)<<RegisterAddrconfFieldOpcodeShift))
}

const (
	RegisterAddrconfFieldByte0Shift = 8
	RegisterAddrconfFieldByte0Mask  = 0xff00
)

// GetByte0 Byte 0 following opcode.
func (r *RegisterAddrconfType) GetByte0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldByte0Mask) >> RegisterAddrconfFieldByte0Shift)
}

// SetByte0 Byte 0 following opcode.
func (r *RegisterAddrconfType) SetByte0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldByte0Mask)|(uint32(value)<<RegisterAddrconfFieldByte0Shift))
}

const (
	RegisterAddrconfFieldByte1Shift = 16
	RegisterAddrconfFieldByte1Mask  = 0xff0000
)

// GetByte1 Byte 1 following byte 0.
func (r *RegisterAddrconfType) GetByte1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldByte1Mask) >> RegisterAddrconfFieldByte1Shift)
}

// SetByte1 Byte 1 following byte 0.
func (r *RegisterAddrconfType) SetByte1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldByte1Mask)|(uint32(value)<<RegisterAddrconfFieldByte1Shift))
}

type RegisterAddrconfFieldModeEnumType uint8

const (
	// RegisterAddrconfFieldModeEnumNoinstr Do not send any instruction.
	RegisterAddrconfFieldModeEnumNoinstr RegisterAddrconfFieldModeEnumType = 0x0

	// RegisterAddrconfFieldModeEnumOpcode Send opcode.
	RegisterAddrconfFieldModeEnumOpcode RegisterAddrconfFieldModeEnumType = 0x1

	// RegisterAddrconfFieldModeEnumOpbyte0 Send opcode, byte0.
	RegisterAddrconfFieldModeEnumOpbyte0 RegisterAddrconfFieldModeEnumType = 0x2

	// RegisterAddrconfFieldModeEnumAll Send opcode, byte0, byte1.
	RegisterAddrconfFieldModeEnumAll RegisterAddrconfFieldModeEnumType = 0x3

	RegisterAddrconfFieldModeShift = 24
	RegisterAddrconfFieldModeMask  = 0x3000000
)

// GetMode Extended addressing mode.
func (r *RegisterAddrconfType) GetMode() RegisterAddrconfFieldModeEnumType {
	return RegisterAddrconfFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldModeMask) >> RegisterAddrconfFieldModeShift)
}

// SetMode Extended addressing mode.
func (r *RegisterAddrconfType) SetMode(value RegisterAddrconfFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldModeMask)|(uint32(value)<<RegisterAddrconfFieldModeShift))
}

type RegisterAddrconfFieldWipwaitEnumType bool

const (
	// RegisterAddrconfFieldWipwaitEnumDisable No wait.
	RegisterAddrconfFieldWipwaitEnumDisable RegisterAddrconfFieldWipwaitEnumType = false

	// RegisterAddrconfFieldWipwaitEnumEnable Wait.
	RegisterAddrconfFieldWipwaitEnumEnable RegisterAddrconfFieldWipwaitEnumType = true

	RegisterAddrconfFieldWipwaitShift = 26
	RegisterAddrconfFieldWipwaitMask  = 0x4000000
)

// GetWipwait Wait for write complete before sending command.
func (r *RegisterAddrconfType) GetWipwait() RegisterAddrconfFieldWipwaitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldWipwaitMask) != 0
}

// SetWipwait Wait for write complete before sending command.
func (r *RegisterAddrconfType) SetWipwait(value RegisterAddrconfFieldWipwaitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrconfFieldWipwaitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldWipwaitMask)
	}
}

type RegisterAddrconfFieldWrenEnumType bool

const (
	// RegisterAddrconfFieldWrenEnumDisable Do not send WREN.
	RegisterAddrconfFieldWrenEnumDisable RegisterAddrconfFieldWrenEnumType = false

	// RegisterAddrconfFieldWrenEnumEnable Send WREN.
	RegisterAddrconfFieldWrenEnumEnable RegisterAddrconfFieldWrenEnumType = true

	RegisterAddrconfFieldWrenShift = 27
	RegisterAddrconfFieldWrenMask  = 0x8000000
)

// GetWren Send WREN (write enable opcode 0x06) before instruction.
func (r *RegisterAddrconfType) GetWren() RegisterAddrconfFieldWrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAddrconfFieldWrenMask) != 0
}

// SetWren Send WREN (write enable opcode 0x06) before instruction.
func (r *RegisterAddrconfType) SetWren(value RegisterAddrconfFieldWrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAddrconfFieldWrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAddrconfFieldWrenMask)
	}
}

// RegisterCinstrconfType Custom instruction configuration register.
type RegisterCinstrconfType uint32

func (r *RegisterCinstrconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCinstrconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCinstrconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCinstrconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCinstrconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCinstrconfFieldOpcodeShift = 0
	RegisterCinstrconfFieldOpcodeMask  = 0xff
)

// GetOpcode Opcode of Custom instruction.
func (r *RegisterCinstrconfType) GetOpcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldOpcodeMask) >> RegisterCinstrconfFieldOpcodeShift)
}

// SetOpcode Opcode of Custom instruction.
func (r *RegisterCinstrconfType) SetOpcode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldOpcodeMask)|(uint32(value)<<RegisterCinstrconfFieldOpcodeShift))
}

type RegisterCinstrconfFieldLengthEnumType uint8

const (
	// RegisterCinstrconfFieldLengthEnum1b Send opcode only.
	RegisterCinstrconfFieldLengthEnum1b RegisterCinstrconfFieldLengthEnumType = 0x1

	// RegisterCinstrconfFieldLengthEnum2b Send opcode, CINSTRDAT0.BYTE0.
	RegisterCinstrconfFieldLengthEnum2b RegisterCinstrconfFieldLengthEnumType = 0x2

	// RegisterCinstrconfFieldLengthEnum3b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE1.
	RegisterCinstrconfFieldLengthEnum3b RegisterCinstrconfFieldLengthEnumType = 0x3

	// RegisterCinstrconfFieldLengthEnum4b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE2.
	RegisterCinstrconfFieldLengthEnum4b RegisterCinstrconfFieldLengthEnumType = 0x4

	// RegisterCinstrconfFieldLengthEnum5b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT0.BYTE3.
	RegisterCinstrconfFieldLengthEnum5b RegisterCinstrconfFieldLengthEnumType = 0x5

	// RegisterCinstrconfFieldLengthEnum6b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE4.
	RegisterCinstrconfFieldLengthEnum6b RegisterCinstrconfFieldLengthEnumType = 0x6

	// RegisterCinstrconfFieldLengthEnum7b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE5.
	RegisterCinstrconfFieldLengthEnum7b RegisterCinstrconfFieldLengthEnumType = 0x7

	// RegisterCinstrconfFieldLengthEnum8b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE6.
	RegisterCinstrconfFieldLengthEnum8b RegisterCinstrconfFieldLengthEnumType = 0x8

	// RegisterCinstrconfFieldLengthEnum9b Send opcode, CINSTRDAT0.BYTE0 -&gt; CINSTRDAT1.BYTE7.
	RegisterCinstrconfFieldLengthEnum9b RegisterCinstrconfFieldLengthEnumType = 0x9

	RegisterCinstrconfFieldLengthShift = 8
	RegisterCinstrconfFieldLengthMask  = 0xf00
)

// GetLength Length of custom instruction in number of bytes.
func (r *RegisterCinstrconfType) GetLength() RegisterCinstrconfFieldLengthEnumType {
	return RegisterCinstrconfFieldLengthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldLengthMask) >> RegisterCinstrconfFieldLengthShift)
}

// SetLength Length of custom instruction in number of bytes.
func (r *RegisterCinstrconfType) SetLength(value RegisterCinstrconfFieldLengthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldLengthMask)|(uint32(value)<<RegisterCinstrconfFieldLengthShift))
}

const (
	RegisterCinstrconfFieldLio2Shift = 12
	RegisterCinstrconfFieldLio2Mask  = 0x1000
)

// GetLio2 Level of the IO2 pin (if connected) during transmission of custom instruction.
func (r *RegisterCinstrconfType) GetLio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldLio2Mask) != 0
}

// SetLio2 Level of the IO2 pin (if connected) during transmission of custom instruction.
func (r *RegisterCinstrconfType) SetLio2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldLio2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldLio2Mask)
	}
}

const (
	RegisterCinstrconfFieldLio3Shift = 13
	RegisterCinstrconfFieldLio3Mask  = 0x2000
)

// GetLio3 Level of the IO3 pin (if connected) during transmission of custom instruction.
func (r *RegisterCinstrconfType) GetLio3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldLio3Mask) != 0
}

// SetLio3 Level of the IO3 pin (if connected) during transmission of custom instruction.
func (r *RegisterCinstrconfType) SetLio3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldLio3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldLio3Mask)
	}
}

type RegisterCinstrconfFieldWipwaitEnumType bool

const (
	// RegisterCinstrconfFieldWipwaitEnumDisable No wait.
	RegisterCinstrconfFieldWipwaitEnumDisable RegisterCinstrconfFieldWipwaitEnumType = false

	// RegisterCinstrconfFieldWipwaitEnumEnable Wait.
	RegisterCinstrconfFieldWipwaitEnumEnable RegisterCinstrconfFieldWipwaitEnumType = true

	RegisterCinstrconfFieldWipwaitShift = 14
	RegisterCinstrconfFieldWipwaitMask  = 0x4000
)

// GetWipwait Wait for write complete before sending command.
func (r *RegisterCinstrconfType) GetWipwait() RegisterCinstrconfFieldWipwaitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldWipwaitMask) != 0
}

// SetWipwait Wait for write complete before sending command.
func (r *RegisterCinstrconfType) SetWipwait(value RegisterCinstrconfFieldWipwaitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldWipwaitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldWipwaitMask)
	}
}

type RegisterCinstrconfFieldWrenEnumType bool

const (
	// RegisterCinstrconfFieldWrenEnumDisable Do not send WREN.
	RegisterCinstrconfFieldWrenEnumDisable RegisterCinstrconfFieldWrenEnumType = false

	// RegisterCinstrconfFieldWrenEnumEnable Send WREN.
	RegisterCinstrconfFieldWrenEnumEnable RegisterCinstrconfFieldWrenEnumType = true

	RegisterCinstrconfFieldWrenShift = 15
	RegisterCinstrconfFieldWrenMask  = 0x8000
)

// GetWren Send WREN (write enable opcode 0x06) before instruction.
func (r *RegisterCinstrconfType) GetWren() RegisterCinstrconfFieldWrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldWrenMask) != 0
}

// SetWren Send WREN (write enable opcode 0x06) before instruction.
func (r *RegisterCinstrconfType) SetWren(value RegisterCinstrconfFieldWrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldWrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldWrenMask)
	}
}

type RegisterCinstrconfFieldLfenEnumType bool

const (
	// RegisterCinstrconfFieldLfenEnumDisable Long frame mode disabled
	RegisterCinstrconfFieldLfenEnumDisable RegisterCinstrconfFieldLfenEnumType = false

	// RegisterCinstrconfFieldLfenEnumEnable Long frame mode enabled
	RegisterCinstrconfFieldLfenEnumEnable RegisterCinstrconfFieldLfenEnumType = true

	RegisterCinstrconfFieldLfenShift = 16
	RegisterCinstrconfFieldLfenMask  = 0x10000
)

// GetLfen Enable long frame mode. When enabled, a custom instruction transaction has to be ended by writing the LFSTOP field.
func (r *RegisterCinstrconfType) GetLfen() RegisterCinstrconfFieldLfenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldLfenMask) != 0
}

// SetLfen Enable long frame mode. When enabled, a custom instruction transaction has to be ended by writing the LFSTOP field.
func (r *RegisterCinstrconfType) SetLfen(value RegisterCinstrconfFieldLfenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldLfenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldLfenMask)
	}
}

type RegisterCinstrconfFieldLfstopEnumType bool

const (
	// RegisterCinstrconfFieldLfstopEnumStop Stop
	RegisterCinstrconfFieldLfstopEnumStop RegisterCinstrconfFieldLfstopEnumType = true

	RegisterCinstrconfFieldLfstopShift = 17
	RegisterCinstrconfFieldLfstopMask  = 0x20000
)

// GetLfstop Stop (finalize) long frame transaction
func (r *RegisterCinstrconfType) GetLfstop() RegisterCinstrconfFieldLfstopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCinstrconfFieldLfstopMask) != 0
}

// SetLfstop Stop (finalize) long frame transaction
func (r *RegisterCinstrconfType) SetLfstop(value RegisterCinstrconfFieldLfstopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCinstrconfFieldLfstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCinstrconfFieldLfstopMask)
	}
}

// RegisterCinstrdat0Type Custom instruction data register 0.
type RegisterCinstrdat0Type uint32

func (r *RegisterCinstrdat0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCinstrdat0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCinstrdat0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCinstrdat0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCinstrdat0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCinstrdat0FieldByte0Shift = 0
	RegisterCinstrdat0FieldByte0Mask  = 0xff
)

// GetByte0 Data byte 0
func (r *RegisterCinstrdat0Type) GetByte0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat0FieldByte0Mask) >> RegisterCinstrdat0FieldByte0Shift)
}

// SetByte0 Data byte 0
func (r *RegisterCinstrdat0Type) SetByte0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat0FieldByte0Mask)|(uint32(value)<<RegisterCinstrdat0FieldByte0Shift))
}

const (
	RegisterCinstrdat0FieldByte1Shift = 8
	RegisterCinstrdat0FieldByte1Mask  = 0xff00
)

// GetByte1 Data byte 1
func (r *RegisterCinstrdat0Type) GetByte1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat0FieldByte1Mask) >> RegisterCinstrdat0FieldByte1Shift)
}

// SetByte1 Data byte 1
func (r *RegisterCinstrdat0Type) SetByte1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat0FieldByte1Mask)|(uint32(value)<<RegisterCinstrdat0FieldByte1Shift))
}

const (
	RegisterCinstrdat0FieldByte2Shift = 16
	RegisterCinstrdat0FieldByte2Mask  = 0xff0000
)

// GetByte2 Data byte 2
func (r *RegisterCinstrdat0Type) GetByte2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat0FieldByte2Mask) >> RegisterCinstrdat0FieldByte2Shift)
}

// SetByte2 Data byte 2
func (r *RegisterCinstrdat0Type) SetByte2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat0FieldByte2Mask)|(uint32(value)<<RegisterCinstrdat0FieldByte2Shift))
}

const (
	RegisterCinstrdat0FieldByte3Shift = 24
	RegisterCinstrdat0FieldByte3Mask  = 0xff000000
)

// GetByte3 Data byte 3
func (r *RegisterCinstrdat0Type) GetByte3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat0FieldByte3Mask) >> RegisterCinstrdat0FieldByte3Shift)
}

// SetByte3 Data byte 3
func (r *RegisterCinstrdat0Type) SetByte3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat0FieldByte3Mask)|(uint32(value)<<RegisterCinstrdat0FieldByte3Shift))
}

// RegisterCinstrdat1Type Custom instruction data register 1.
type RegisterCinstrdat1Type uint32

func (r *RegisterCinstrdat1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCinstrdat1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCinstrdat1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCinstrdat1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCinstrdat1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCinstrdat1FieldByte4Shift = 0
	RegisterCinstrdat1FieldByte4Mask  = 0xff
)

// GetByte4 Data byte 4
func (r *RegisterCinstrdat1Type) GetByte4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat1FieldByte4Mask) >> RegisterCinstrdat1FieldByte4Shift)
}

// SetByte4 Data byte 4
func (r *RegisterCinstrdat1Type) SetByte4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat1FieldByte4Mask)|(uint32(value)<<RegisterCinstrdat1FieldByte4Shift))
}

const (
	RegisterCinstrdat1FieldByte5Shift = 8
	RegisterCinstrdat1FieldByte5Mask  = 0xff00
)

// GetByte5 Data byte 5
func (r *RegisterCinstrdat1Type) GetByte5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat1FieldByte5Mask) >> RegisterCinstrdat1FieldByte5Shift)
}

// SetByte5 Data byte 5
func (r *RegisterCinstrdat1Type) SetByte5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat1FieldByte5Mask)|(uint32(value)<<RegisterCinstrdat1FieldByte5Shift))
}

const (
	RegisterCinstrdat1FieldByte6Shift = 16
	RegisterCinstrdat1FieldByte6Mask  = 0xff0000
)

// GetByte6 Data byte 6
func (r *RegisterCinstrdat1Type) GetByte6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat1FieldByte6Mask) >> RegisterCinstrdat1FieldByte6Shift)
}

// SetByte6 Data byte 6
func (r *RegisterCinstrdat1Type) SetByte6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat1FieldByte6Mask)|(uint32(value)<<RegisterCinstrdat1FieldByte6Shift))
}

const (
	RegisterCinstrdat1FieldByte7Shift = 24
	RegisterCinstrdat1FieldByte7Mask  = 0xff000000
)

// GetByte7 Data byte 7
func (r *RegisterCinstrdat1Type) GetByte7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCinstrdat1FieldByte7Mask) >> RegisterCinstrdat1FieldByte7Shift)
}

// SetByte7 Data byte 7
func (r *RegisterCinstrdat1Type) SetByte7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCinstrdat1FieldByte7Mask)|(uint32(value)<<RegisterCinstrdat1FieldByte7Shift))
}

// RegisterIftimingType SPI interface timing.
type RegisterIftimingType uint32

func (r *RegisterIftimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIftimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIftimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIftimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIftimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIftimingFieldRxdelayShift = 8
	RegisterIftimingFieldRxdelayMask  = 0x700
)

// GetRxdelay Timing related to sampling of the input serial data. The value of RXDELAY specifies the number of 64 MHz cycles (15.625 ns) delay from the the rising edge of the SPI Clock (SCK) until the input serial data is sampled. As en example, if set to 0 the input serial data is sampled on the rising edge of SCK.
func (r *RegisterIftimingType) GetRxdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIftimingFieldRxdelayMask) >> RegisterIftimingFieldRxdelayShift)
}

// SetRxdelay Timing related to sampling of the input serial data. The value of RXDELAY specifies the number of 64 MHz cycles (15.625 ns) delay from the the rising edge of the SPI Clock (SCK) until the input serial data is sampled. As en example, if set to 0 the input serial data is sampled on the rising edge of SCK.
func (r *RegisterIftimingType) SetRxdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIftimingFieldRxdelayMask)|(uint32(value)<<RegisterIftimingFieldRxdelayShift))
}

// RegisterSrcType Flash memory source address
type RegisterSrcType uint32

func (r *RegisterSrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrcFieldSrcShift = 0
	RegisterSrcFieldSrcMask  = 0xffffffff
)

// GetSrc Word-aligned flash memory source address.
func (r *RegisterSrcType) GetSrc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrcFieldSrcMask) >> RegisterSrcFieldSrcShift)
}

// SetSrc Word-aligned flash memory source address.
func (r *RegisterSrcType) SetSrc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrcFieldSrcMask)|(uint32(value)<<RegisterSrcFieldSrcShift))
}

// RegisterDstType RAM destination address
type RegisterDstType uint32

func (r *RegisterDstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDstFieldDstShift = 0
	RegisterDstFieldDstMask  = 0xffffffff
)

// GetDst Word-aligned RAM destination address.
func (r *RegisterDstType) GetDst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDstFieldDstMask) >> RegisterDstFieldDstShift)
}

// SetDst Word-aligned RAM destination address.
func (r *RegisterDstType) SetDst(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDstFieldDstMask)|(uint32(value)<<RegisterDstFieldDstShift))
}

// RegisterCntType Read transfer length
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
	RegisterCntFieldCntShift = 0
	RegisterCntFieldCntMask  = 0x3ffff
)

// GetCnt Read transfer length in number of bytes. The length must be a multiple of 4 bytes.
func (r *RegisterCntType) GetCnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCntFieldCntMask) >> RegisterCntFieldCntShift)
}

// SetCnt Read transfer length in number of bytes. The length must be a multiple of 4 bytes.
func (r *RegisterCntType) SetCnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCntFieldCntMask)|(uint32(value)<<RegisterCntFieldCntShift))
}

// RegisterPtrType Start address of flash block to be erased
type RegisterPtrType uint32

func (r *RegisterPtrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPtrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPtrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPtrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPtrFieldPtrShift = 0
	RegisterPtrFieldPtrMask  = 0xffffffff
)

// GetPtr Word-aligned start address of block to be erased.
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr Word-aligned start address of block to be erased.
func (r *RegisterPtrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldPtrMask)|(uint32(value)<<RegisterPtrFieldPtrShift))
}

// RegisterLenType Size of block to be erased.
type RegisterLenType uint32

func (r *RegisterLenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLenFieldLenEnumType uint8

const (
	// RegisterLenFieldLenEnum4kb Erase 4 kB block (flash command 0x20)
	RegisterLenFieldLenEnum4kb RegisterLenFieldLenEnumType = 0x0

	// RegisterLenFieldLenEnum64kb Erase 64 kB block (flash command 0xD8)
	RegisterLenFieldLenEnum64kb RegisterLenFieldLenEnumType = 0x1

	// RegisterLenFieldLenEnumAll Erase all (flash command 0xC7)
	RegisterLenFieldLenEnumAll RegisterLenFieldLenEnumType = 0x2

	RegisterLenFieldLenShift = 0
	RegisterLenFieldLenMask  = 0x3
)

// GetLen LEN
func (r *RegisterLenType) GetLen() RegisterLenFieldLenEnumType {
	return RegisterLenFieldLenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLenFieldLenMask) >> RegisterLenFieldLenShift)
}

// SetLen LEN
func (r *RegisterLenType) SetLen(value RegisterLenFieldLenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLenFieldLenMask)|(uint32(value)<<RegisterLenFieldLenShift))
}

// RegisterSckType Pin select for serial clock SCK
type RegisterSckType uint32

func (r *RegisterSckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSckFieldPinShift = 0
	RegisterSckFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSckType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPinMask) >> RegisterSckFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSckType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPinMask)|(uint32(value)<<RegisterSckFieldPinShift))
}

const (
	RegisterSckFieldPortShift = 5
	RegisterSckFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSckType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSckType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldPortMask)
	}
}

type RegisterSckFieldConnectEnumType bool

const (
	// RegisterSckFieldConnectEnumDisconnected Disconnect
	RegisterSckFieldConnectEnumDisconnected RegisterSckFieldConnectEnumType = true

	// RegisterSckFieldConnectEnumConnected Connect
	RegisterSckFieldConnectEnumConnected RegisterSckFieldConnectEnumType = false

	RegisterSckFieldConnectShift = 31
	RegisterSckFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSckType) GetConnect() RegisterSckFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSckFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSckType) SetConnect(value RegisterSckFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSckFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSckFieldConnectMask)
	}
}

// RegisterCsnType Pin select for chip select signal CSN.
type RegisterCsnType uint32

func (r *RegisterCsnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsnFieldPinShift = 0
	RegisterCsnFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterCsnType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldPinMask) >> RegisterCsnFieldPinShift)
}

// SetPin Pin number
func (r *RegisterCsnType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldPinMask)|(uint32(value)<<RegisterCsnFieldPinShift))
}

const (
	RegisterCsnFieldPortShift = 5
	RegisterCsnFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterCsnType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterCsnType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsnFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldPortMask)
	}
}

type RegisterCsnFieldConnectEnumType bool

const (
	// RegisterCsnFieldConnectEnumDisconnected Disconnect
	RegisterCsnFieldConnectEnumDisconnected RegisterCsnFieldConnectEnumType = true

	// RegisterCsnFieldConnectEnumConnected Connect
	RegisterCsnFieldConnectEnumConnected RegisterCsnFieldConnectEnumType = false

	RegisterCsnFieldConnectShift = 31
	RegisterCsnFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterCsnType) GetConnect() RegisterCsnFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsnFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterCsnType) SetConnect(value RegisterCsnFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsnFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsnFieldConnectMask)
	}
}

// RegisterIo0Type Pin select for serial data MOSI/IO0.
type RegisterIo0Type uint32

func (r *RegisterIo0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIo0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIo0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIo0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIo0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIo0FieldPinShift = 0
	RegisterIo0FieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterIo0Type) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIo0FieldPinMask) >> RegisterIo0FieldPinShift)
}

// SetPin Pin number
func (r *RegisterIo0Type) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIo0FieldPinMask)|(uint32(value)<<RegisterIo0FieldPinShift))
}

const (
	RegisterIo0FieldPortShift = 5
	RegisterIo0FieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterIo0Type) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo0FieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterIo0Type) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo0FieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo0FieldPortMask)
	}
}

type RegisterIo0FieldConnectEnumType bool

const (
	// RegisterIo0FieldConnectEnumDisconnected Disconnect
	RegisterIo0FieldConnectEnumDisconnected RegisterIo0FieldConnectEnumType = true

	// RegisterIo0FieldConnectEnumConnected Connect
	RegisterIo0FieldConnectEnumConnected RegisterIo0FieldConnectEnumType = false

	RegisterIo0FieldConnectShift = 31
	RegisterIo0FieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterIo0Type) GetConnect() RegisterIo0FieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo0FieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterIo0Type) SetConnect(value RegisterIo0FieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo0FieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo0FieldConnectMask)
	}
}

// RegisterIo1Type Pin select for serial data MISO/IO1.
type RegisterIo1Type uint32

func (r *RegisterIo1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIo1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIo1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIo1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIo1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIo1FieldPinShift = 0
	RegisterIo1FieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterIo1Type) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIo1FieldPinMask) >> RegisterIo1FieldPinShift)
}

// SetPin Pin number
func (r *RegisterIo1Type) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIo1FieldPinMask)|(uint32(value)<<RegisterIo1FieldPinShift))
}

const (
	RegisterIo1FieldPortShift = 5
	RegisterIo1FieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterIo1Type) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo1FieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterIo1Type) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo1FieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo1FieldPortMask)
	}
}

type RegisterIo1FieldConnectEnumType bool

const (
	// RegisterIo1FieldConnectEnumDisconnected Disconnect
	RegisterIo1FieldConnectEnumDisconnected RegisterIo1FieldConnectEnumType = true

	// RegisterIo1FieldConnectEnumConnected Connect
	RegisterIo1FieldConnectEnumConnected RegisterIo1FieldConnectEnumType = false

	RegisterIo1FieldConnectShift = 31
	RegisterIo1FieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterIo1Type) GetConnect() RegisterIo1FieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo1FieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterIo1Type) SetConnect(value RegisterIo1FieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo1FieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo1FieldConnectMask)
	}
}

// RegisterIo2Type Pin select for serial data IO2.
type RegisterIo2Type uint32

func (r *RegisterIo2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIo2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIo2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIo2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIo2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIo2FieldPinShift = 0
	RegisterIo2FieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterIo2Type) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIo2FieldPinMask) >> RegisterIo2FieldPinShift)
}

// SetPin Pin number
func (r *RegisterIo2Type) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIo2FieldPinMask)|(uint32(value)<<RegisterIo2FieldPinShift))
}

const (
	RegisterIo2FieldPortShift = 5
	RegisterIo2FieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterIo2Type) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo2FieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterIo2Type) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo2FieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo2FieldPortMask)
	}
}

type RegisterIo2FieldConnectEnumType bool

const (
	// RegisterIo2FieldConnectEnumDisconnected Disconnect
	RegisterIo2FieldConnectEnumDisconnected RegisterIo2FieldConnectEnumType = true

	// RegisterIo2FieldConnectEnumConnected Connect
	RegisterIo2FieldConnectEnumConnected RegisterIo2FieldConnectEnumType = false

	RegisterIo2FieldConnectShift = 31
	RegisterIo2FieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterIo2Type) GetConnect() RegisterIo2FieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo2FieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterIo2Type) SetConnect(value RegisterIo2FieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo2FieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo2FieldConnectMask)
	}
}

// RegisterIo3Type Pin select for serial data IO3.
type RegisterIo3Type uint32

func (r *RegisterIo3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIo3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIo3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIo3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIo3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIo3FieldPinShift = 0
	RegisterIo3FieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterIo3Type) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIo3FieldPinMask) >> RegisterIo3FieldPinShift)
}

// SetPin Pin number
func (r *RegisterIo3Type) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIo3FieldPinMask)|(uint32(value)<<RegisterIo3FieldPinShift))
}

const (
	RegisterIo3FieldPortShift = 5
	RegisterIo3FieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterIo3Type) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo3FieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterIo3Type) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo3FieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo3FieldPortMask)
	}
}

type RegisterIo3FieldConnectEnumType bool

const (
	// RegisterIo3FieldConnectEnumDisconnected Disconnect
	RegisterIo3FieldConnectEnumDisconnected RegisterIo3FieldConnectEnumType = true

	// RegisterIo3FieldConnectEnumConnected Connect
	RegisterIo3FieldConnectEnumConnected RegisterIo3FieldConnectEnumType = false

	RegisterIo3FieldConnectShift = 31
	RegisterIo3FieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterIo3Type) GetConnect() RegisterIo3FieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIo3FieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterIo3Type) SetConnect(value RegisterIo3FieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIo3FieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIo3FieldConnectMask)
	}
}
