//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package i2s

import (
	"unsafe"
	"volatile"
)

var (
	I2s = (*_i2s)(unsafe.Pointer(uintptr(0x40025000)))
)

type _i2s struct {
	Tasksstart     RegisterTasksstartType
	Tasksstop      RegisterTasksstopType
	_              [252]byte
	Eventsrxptrupd RegisterEventsrxptrupdType
	Eventsstopped  RegisterEventsstoppedType
	_              [8]byte
	Eventstxptrupd RegisterEventstxptrupdType
	_              [488]byte
	Inten          RegisterIntenType
	Intenset       RegisterIntensetType
	Intenclr       RegisterIntenclrType
	_              [500]byte
	Enable         RegisterEnableType
	Config         _subConfig
	_              [12]byte
	Rxd            _subRxd
	_              [4]byte
	Txd            _subTxd
	_              [12]byte
	Rxtxd          _subRxtxd
	_              [12]byte
	Psel           _subPsel
}

type _subConfig struct {
	Mode     RegisterModeType
	Rxen     RegisterRxenType
	Txen     RegisterTxenType
	Mcken    RegisterMckenType
	Mckfreq  RegisterMckfreqType
	Ratio    RegisterRatioType
	Swidth   RegisterSwidthType
	Align    RegisterAlignType
	Format   RegisterFormatType
	Channels RegisterChannelsType
}

type _subRxd struct {
	Ptr RegisterPtrType
}

type _subTxd struct {
	Ptr RegisterPtrType
}

type _subRxtxd struct {
	Maxcnt RegisterMaxcntType
}

type _subPsel struct {
	Mck   RegisterMckType
	Sck   RegisterSckType
	Lrck  RegisterLrckType
	Sdin  RegisterSdinType
	Sdout RegisterSdoutType
}

// RegisterTasksstartType Starts continuous I2S transfer. Also starts MCK generator when this is enabled.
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

// SetTasksstart Starts continuous I2S transfer. Also starts MCK generator when this is enabled.
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stops I2S transfer. Also stops MCK generator. Triggering this task will cause the STOPPED event to be generated.
type RegisterTasksstopType uint32

func (r *RegisterTasksstopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstopFieldTasks_stopEnumType bool

const (
	// RegisterTasksstopFieldTasksstopEnumTrigger Trigger task
	RegisterTasksstopFieldTasksstopEnumTrigger RegisterTasksstopFieldTasks_stopEnumType = true

	RegisterTasksstopFieldTasksstopShift = 0
	RegisterTasksstopFieldTasksstopMask  = 0x1
)

// SetTasksstop Stops I2S transfer. Also stops MCK generator. Triggering this task will cause the STOPPED event to be generated.
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterEventsrxptrupdType The RXD.PTR register has been copied to internal double-buffers. When the I2S module is started and RX is enabled, this event will be generated for every RXTXD.MAXCNT words that are received on the SDIN pin.
type RegisterEventsrxptrupdType uint32

func (r *RegisterEventsrxptrupdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsrxptrupdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsrxptrupdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsrxptrupdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsrxptrupdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsrxptrupdFieldEvents_rxptrupdEnumType bool

const (
	// RegisterEventsrxptrupdFieldEventsrxptrupdEnumNotgenerated Event not generated
	RegisterEventsrxptrupdFieldEventsrxptrupdEnumNotgenerated RegisterEventsrxptrupdFieldEvents_rxptrupdEnumType = false

	// RegisterEventsrxptrupdFieldEventsrxptrupdEnumGenerated Event generated
	RegisterEventsrxptrupdFieldEventsrxptrupdEnumGenerated RegisterEventsrxptrupdFieldEvents_rxptrupdEnumType = true

	RegisterEventsrxptrupdFieldEventsrxptrupdShift = 0
	RegisterEventsrxptrupdFieldEventsrxptrupdMask  = 0x1
)

// GetEventsrxptrupd The RXD.PTR register has been copied to internal double-buffers. When the I2S module is started and RX is enabled, this event will be generated for every RXTXD.MAXCNT words that are received on the SDIN pin.
func (r *RegisterEventsrxptrupdType) GetEventsrxptrupd() RegisterEventsrxptrupdFieldEvents_rxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsrxptrupdFieldEventsrxptrupdMask) != 0
}

// SetEventsrxptrupd The RXD.PTR register has been copied to internal double-buffers. When the I2S module is started and RX is enabled, this event will be generated for every RXTXD.MAXCNT words that are received on the SDIN pin.
func (r *RegisterEventsrxptrupdType) SetEventsrxptrupd(value RegisterEventsrxptrupdFieldEvents_rxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsrxptrupdFieldEventsrxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsrxptrupdFieldEventsrxptrupdMask)
	}
}

// RegisterEventsstoppedType I2S transfer stopped.
type RegisterEventsstoppedType uint32

func (r *RegisterEventsstoppedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsstoppedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsstoppedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsstoppedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsstoppedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsstoppedFieldEvents_stoppedEnumType bool

const (
	// RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated Event not generated
	RegisterEventsstoppedFieldEventsstoppedEnumNotgenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = false

	// RegisterEventsstoppedFieldEventsstoppedEnumGenerated Event generated
	RegisterEventsstoppedFieldEventsstoppedEnumGenerated RegisterEventsstoppedFieldEvents_stoppedEnumType = true

	RegisterEventsstoppedFieldEventsstoppedShift = 0
	RegisterEventsstoppedFieldEventsstoppedMask  = 0x1
)

// GetEventsstopped I2S transfer stopped.
func (r *RegisterEventsstoppedType) GetEventsstopped() RegisterEventsstoppedFieldEvents_stoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstoppedFieldEventsstoppedMask) != 0
}

// SetEventsstopped I2S transfer stopped.
func (r *RegisterEventsstoppedType) SetEventsstopped(value RegisterEventsstoppedFieldEvents_stoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstoppedFieldEventsstoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstoppedFieldEventsstoppedMask)
	}
}

// RegisterEventstxptrupdType The TDX.PTR register has been copied to internal double-buffers. When the I2S module is started and TX is enabled, this event will be generated for every RXTXD.MAXCNT words that are sent on the SDOUT pin.
type RegisterEventstxptrupdType uint32

func (r *RegisterEventstxptrupdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventstxptrupdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventstxptrupdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventstxptrupdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventstxptrupdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventstxptrupdFieldEvents_txptrupdEnumType bool

const (
	// RegisterEventstxptrupdFieldEventstxptrupdEnumNotgenerated Event not generated
	RegisterEventstxptrupdFieldEventstxptrupdEnumNotgenerated RegisterEventstxptrupdFieldEvents_txptrupdEnumType = false

	// RegisterEventstxptrupdFieldEventstxptrupdEnumGenerated Event generated
	RegisterEventstxptrupdFieldEventstxptrupdEnumGenerated RegisterEventstxptrupdFieldEvents_txptrupdEnumType = true

	RegisterEventstxptrupdFieldEventstxptrupdShift = 0
	RegisterEventstxptrupdFieldEventstxptrupdMask  = 0x1
)

// GetEventstxptrupd The TDX.PTR register has been copied to internal double-buffers. When the I2S module is started and TX is enabled, this event will be generated for every RXTXD.MAXCNT words that are sent on the SDOUT pin.
func (r *RegisterEventstxptrupdType) GetEventstxptrupd() RegisterEventstxptrupdFieldEvents_txptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventstxptrupdFieldEventstxptrupdMask) != 0
}

// SetEventstxptrupd The TDX.PTR register has been copied to internal double-buffers. When the I2S module is started and TX is enabled, this event will be generated for every RXTXD.MAXCNT words that are sent on the SDOUT pin.
func (r *RegisterEventstxptrupdType) SetEventstxptrupd(value RegisterEventstxptrupdFieldEvents_txptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventstxptrupdFieldEventstxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventstxptrupdFieldEventstxptrupdMask)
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

type RegisterIntenFieldRxptrupdEnumType bool

const (
	// RegisterIntenFieldRxptrupdEnumDisabled Disable
	RegisterIntenFieldRxptrupdEnumDisabled RegisterIntenFieldRxptrupdEnumType = false

	// RegisterIntenFieldRxptrupdEnumEnabled Enable
	RegisterIntenFieldRxptrupdEnumEnabled RegisterIntenFieldRxptrupdEnumType = true

	RegisterIntenFieldRxptrupdShift = 1
	RegisterIntenFieldRxptrupdMask  = 0x2
)

// GetRxptrupd Enable or disable interrupt for event RXPTRUPD
func (r *RegisterIntenType) GetRxptrupd() RegisterIntenFieldRxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldRxptrupdMask) != 0
}

// SetRxptrupd Enable or disable interrupt for event RXPTRUPD
func (r *RegisterIntenType) SetRxptrupd(value RegisterIntenFieldRxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldRxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldRxptrupdMask)
	}
}

type RegisterIntenFieldStoppedEnumType bool

const (
	// RegisterIntenFieldStoppedEnumDisabled Disable
	RegisterIntenFieldStoppedEnumDisabled RegisterIntenFieldStoppedEnumType = false

	// RegisterIntenFieldStoppedEnumEnabled Enable
	RegisterIntenFieldStoppedEnumEnabled RegisterIntenFieldStoppedEnumType = true

	RegisterIntenFieldStoppedShift = 2
	RegisterIntenFieldStoppedMask  = 0x4
)

// GetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) GetStopped() RegisterIntenFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldStoppedMask) != 0
}

// SetStopped Enable or disable interrupt for event STOPPED
func (r *RegisterIntenType) SetStopped(value RegisterIntenFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldStoppedMask)
	}
}

type RegisterIntenFieldTxptrupdEnumType bool

const (
	// RegisterIntenFieldTxptrupdEnumDisabled Disable
	RegisterIntenFieldTxptrupdEnumDisabled RegisterIntenFieldTxptrupdEnumType = false

	// RegisterIntenFieldTxptrupdEnumEnabled Enable
	RegisterIntenFieldTxptrupdEnumEnabled RegisterIntenFieldTxptrupdEnumType = true

	RegisterIntenFieldTxptrupdShift = 5
	RegisterIntenFieldTxptrupdMask  = 0x20
)

// GetTxptrupd Enable or disable interrupt for event TXPTRUPD
func (r *RegisterIntenType) GetTxptrupd() RegisterIntenFieldTxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldTxptrupdMask) != 0
}

// SetTxptrupd Enable or disable interrupt for event TXPTRUPD
func (r *RegisterIntenType) SetTxptrupd(value RegisterIntenFieldTxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldTxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldTxptrupdMask)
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

func (r *RegisterIntensetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntensetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntensetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntensetFieldRxptrupdEnumType bool

const (
	// RegisterIntensetFieldRxptrupdEnumDisabled Read: Disabled
	RegisterIntensetFieldRxptrupdEnumDisabled RegisterIntensetFieldRxptrupdEnumType = false

	// RegisterIntensetFieldRxptrupdEnumEnabled Read: Enabled
	RegisterIntensetFieldRxptrupdEnumEnabled RegisterIntensetFieldRxptrupdEnumType = true

	// RegisterIntensetFieldRxptrupdEnumSet Enable
	RegisterIntensetFieldRxptrupdEnumSet RegisterIntensetFieldRxptrupdEnumType = true

	RegisterIntensetFieldRxptrupdShift = 1
	RegisterIntensetFieldRxptrupdMask  = 0x2
)

// GetRxptrupd Write '1' to enable interrupt for event RXPTRUPD
func (r *RegisterIntensetType) GetRxptrupd() RegisterIntensetFieldRxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldRxptrupdMask) != 0
}

// SetRxptrupd Write '1' to enable interrupt for event RXPTRUPD
func (r *RegisterIntensetType) SetRxptrupd(value RegisterIntensetFieldRxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldRxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldRxptrupdMask)
	}
}

type RegisterIntensetFieldStoppedEnumType bool

const (
	// RegisterIntensetFieldStoppedEnumDisabled Read: Disabled
	RegisterIntensetFieldStoppedEnumDisabled RegisterIntensetFieldStoppedEnumType = false

	// RegisterIntensetFieldStoppedEnumEnabled Read: Enabled
	RegisterIntensetFieldStoppedEnumEnabled RegisterIntensetFieldStoppedEnumType = true

	// RegisterIntensetFieldStoppedEnumSet Enable
	RegisterIntensetFieldStoppedEnumSet RegisterIntensetFieldStoppedEnumType = true

	RegisterIntensetFieldStoppedShift = 2
	RegisterIntensetFieldStoppedMask  = 0x4
)

// GetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) GetStopped() RegisterIntensetFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldStoppedMask) != 0
}

// SetStopped Write '1' to enable interrupt for event STOPPED
func (r *RegisterIntensetType) SetStopped(value RegisterIntensetFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldStoppedMask)
	}
}

type RegisterIntensetFieldTxptrupdEnumType bool

const (
	// RegisterIntensetFieldTxptrupdEnumDisabled Read: Disabled
	RegisterIntensetFieldTxptrupdEnumDisabled RegisterIntensetFieldTxptrupdEnumType = false

	// RegisterIntensetFieldTxptrupdEnumEnabled Read: Enabled
	RegisterIntensetFieldTxptrupdEnumEnabled RegisterIntensetFieldTxptrupdEnumType = true

	// RegisterIntensetFieldTxptrupdEnumSet Enable
	RegisterIntensetFieldTxptrupdEnumSet RegisterIntensetFieldTxptrupdEnumType = true

	RegisterIntensetFieldTxptrupdShift = 5
	RegisterIntensetFieldTxptrupdMask  = 0x20
)

// GetTxptrupd Write '1' to enable interrupt for event TXPTRUPD
func (r *RegisterIntensetType) GetTxptrupd() RegisterIntensetFieldTxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldTxptrupdMask) != 0
}

// SetTxptrupd Write '1' to enable interrupt for event TXPTRUPD
func (r *RegisterIntensetType) SetTxptrupd(value RegisterIntensetFieldTxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldTxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldTxptrupdMask)
	}
}

// RegisterIntenclrType Disable interrupt
type RegisterIntenclrType uint32

func (r *RegisterIntenclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntenclrFieldRxptrupdEnumType bool

const (
	// RegisterIntenclrFieldRxptrupdEnumDisabled Read: Disabled
	RegisterIntenclrFieldRxptrupdEnumDisabled RegisterIntenclrFieldRxptrupdEnumType = false

	// RegisterIntenclrFieldRxptrupdEnumEnabled Read: Enabled
	RegisterIntenclrFieldRxptrupdEnumEnabled RegisterIntenclrFieldRxptrupdEnumType = true

	// RegisterIntenclrFieldRxptrupdEnumClear Disable
	RegisterIntenclrFieldRxptrupdEnumClear RegisterIntenclrFieldRxptrupdEnumType = true

	RegisterIntenclrFieldRxptrupdShift = 1
	RegisterIntenclrFieldRxptrupdMask  = 0x2
)

// GetRxptrupd Write '1' to disable interrupt for event RXPTRUPD
func (r *RegisterIntenclrType) GetRxptrupd() RegisterIntenclrFieldRxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldRxptrupdMask) != 0
}

// SetRxptrupd Write '1' to disable interrupt for event RXPTRUPD
func (r *RegisterIntenclrType) SetRxptrupd(value RegisterIntenclrFieldRxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldRxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldRxptrupdMask)
	}
}

type RegisterIntenclrFieldStoppedEnumType bool

const (
	// RegisterIntenclrFieldStoppedEnumDisabled Read: Disabled
	RegisterIntenclrFieldStoppedEnumDisabled RegisterIntenclrFieldStoppedEnumType = false

	// RegisterIntenclrFieldStoppedEnumEnabled Read: Enabled
	RegisterIntenclrFieldStoppedEnumEnabled RegisterIntenclrFieldStoppedEnumType = true

	// RegisterIntenclrFieldStoppedEnumClear Disable
	RegisterIntenclrFieldStoppedEnumClear RegisterIntenclrFieldStoppedEnumType = true

	RegisterIntenclrFieldStoppedShift = 2
	RegisterIntenclrFieldStoppedMask  = 0x4
)

// GetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) GetStopped() RegisterIntenclrFieldStoppedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldStoppedMask) != 0
}

// SetStopped Write '1' to disable interrupt for event STOPPED
func (r *RegisterIntenclrType) SetStopped(value RegisterIntenclrFieldStoppedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldStoppedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldStoppedMask)
	}
}

type RegisterIntenclrFieldTxptrupdEnumType bool

const (
	// RegisterIntenclrFieldTxptrupdEnumDisabled Read: Disabled
	RegisterIntenclrFieldTxptrupdEnumDisabled RegisterIntenclrFieldTxptrupdEnumType = false

	// RegisterIntenclrFieldTxptrupdEnumEnabled Read: Enabled
	RegisterIntenclrFieldTxptrupdEnumEnabled RegisterIntenclrFieldTxptrupdEnumType = true

	// RegisterIntenclrFieldTxptrupdEnumClear Disable
	RegisterIntenclrFieldTxptrupdEnumClear RegisterIntenclrFieldTxptrupdEnumType = true

	RegisterIntenclrFieldTxptrupdShift = 5
	RegisterIntenclrFieldTxptrupdMask  = 0x20
)

// GetTxptrupd Write '1' to disable interrupt for event TXPTRUPD
func (r *RegisterIntenclrType) GetTxptrupd() RegisterIntenclrFieldTxptrupdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldTxptrupdMask) != 0
}

// SetTxptrupd Write '1' to disable interrupt for event TXPTRUPD
func (r *RegisterIntenclrType) SetTxptrupd(value RegisterIntenclrFieldTxptrupdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldTxptrupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldTxptrupdMask)
	}
}

// RegisterEnableType Enable I2S module.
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
	// RegisterEnableFieldEnableEnumDisabled Disable
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled Enable
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable I2S module.
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable I2S module.
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterModeType I2S mode.
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModeFieldModeEnumType bool

const (
	// RegisterModeFieldModeEnumMaster Master mode. SCK and LRCK generated from internal master clcok (MCK) and output on pins defined by PSEL.xxx.
	RegisterModeFieldModeEnumMaster RegisterModeFieldModeEnumType = false

	// RegisterModeFieldModeEnumSlave Slave mode. SCK and LRCK generated by external master and received on pins defined by PSEL.xxx
	RegisterModeFieldModeEnumSlave RegisterModeFieldModeEnumType = true

	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x1
)

// GetMode I2S mode.
func (r *RegisterModeType) GetMode() RegisterModeFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) != 0
}

// SetMode I2S mode.
func (r *RegisterModeType) SetMode(value RegisterModeFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)
	}
}

// RegisterRxenType Reception (RX) enable.
type RegisterRxenType uint32

func (r *RegisterRxenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRxenFieldRxenEnumType bool

const (
	// RegisterRxenFieldRxenEnumDisabled Reception disabled and now data will be written to the RXD.PTR address.
	RegisterRxenFieldRxenEnumDisabled RegisterRxenFieldRxenEnumType = false

	// RegisterRxenFieldRxenEnumEnabled Reception enabled.
	RegisterRxenFieldRxenEnumEnabled RegisterRxenFieldRxenEnumType = true

	RegisterRxenFieldRxenShift = 0
	RegisterRxenFieldRxenMask  = 0x1
)

// GetRxen Reception (RX) enable.
func (r *RegisterRxenType) GetRxen() RegisterRxenFieldRxenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxenFieldRxenMask) != 0
}

// SetRxen Reception (RX) enable.
func (r *RegisterRxenType) SetRxen(value RegisterRxenFieldRxenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxenFieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxenFieldRxenMask)
	}
}

// RegisterTxenType Transmission (TX) enable.
type RegisterTxenType uint32

func (r *RegisterTxenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTxenFieldTxenEnumType bool

const (
	// RegisterTxenFieldTxenEnumDisabled Transmission disabled and now data will be read from the RXD.TXD address.
	RegisterTxenFieldTxenEnumDisabled RegisterTxenFieldTxenEnumType = false

	// RegisterTxenFieldTxenEnumEnabled Transmission enabled.
	RegisterTxenFieldTxenEnumEnabled RegisterTxenFieldTxenEnumType = true

	RegisterTxenFieldTxenShift = 0
	RegisterTxenFieldTxenMask  = 0x1
)

// GetTxen Transmission (TX) enable.
func (r *RegisterTxenType) GetTxen() RegisterTxenFieldTxenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxenFieldTxenMask) != 0
}

// SetTxen Transmission (TX) enable.
func (r *RegisterTxenType) SetTxen(value RegisterTxenFieldTxenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxenFieldTxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxenFieldTxenMask)
	}
}

// RegisterMckenType Master clock generator enable.
type RegisterMckenType uint32

func (r *RegisterMckenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMckenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMckenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMckenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMckenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMckenFieldMckenEnumType bool

const (
	// RegisterMckenFieldMckenEnumDisabled Master clock generator disabled and PSEL.MCK not connected(available as GPIO).
	RegisterMckenFieldMckenEnumDisabled RegisterMckenFieldMckenEnumType = false

	// RegisterMckenFieldMckenEnumEnabled Master clock generator running and MCK output on PSEL.MCK.
	RegisterMckenFieldMckenEnumEnabled RegisterMckenFieldMckenEnumType = true

	RegisterMckenFieldMckenShift = 0
	RegisterMckenFieldMckenMask  = 0x1
)

// GetMcken Master clock generator enable.
func (r *RegisterMckenType) GetMcken() RegisterMckenFieldMckenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMckenFieldMckenMask) != 0
}

// SetMcken Master clock generator enable.
func (r *RegisterMckenType) SetMcken(value RegisterMckenFieldMckenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMckenFieldMckenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMckenFieldMckenMask)
	}
}

// RegisterMckfreqType Master clock generator frequency.
type RegisterMckfreqType uint32

func (r *RegisterMckfreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMckfreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMckfreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMckfreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMckfreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMckfreqFieldMckfreqEnumType uint32

const (
	// RegisterMckfreqFieldMckfreqEnum32mdiv8 32 MHz / 8 = 4.0 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv8 RegisterMckfreqFieldMckfreqEnumType = 0x20000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv10 32 MHz / 10 = 3.2 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv10 RegisterMckfreqFieldMckfreqEnumType = 0x18000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv11 32 MHz / 11 = 2.9090909 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv11 RegisterMckfreqFieldMckfreqEnumType = 0x16000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv15 32 MHz / 15 = 2.1333333 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv15 RegisterMckfreqFieldMckfreqEnumType = 0x11000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv16 32 MHz / 16 = 2.0 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv16 RegisterMckfreqFieldMckfreqEnumType = 0x10000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv21 32 MHz / 21 = 1.5238095
	RegisterMckfreqFieldMckfreqEnum32mdiv21 RegisterMckfreqFieldMckfreqEnumType = 0xc000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv23 32 MHz / 23 = 1.3913043 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv23 RegisterMckfreqFieldMckfreqEnumType = 0xb000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv30 32 MHz / 30 = 1.0666667 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv30 RegisterMckfreqFieldMckfreqEnumType = 0x8800000

	// RegisterMckfreqFieldMckfreqEnum32mdiv31 32 MHz / 31 = 1.0322581 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv31 RegisterMckfreqFieldMckfreqEnumType = 0x8400000

	// RegisterMckfreqFieldMckfreqEnum32mdiv32 32 MHz / 32 = 1.0 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv32 RegisterMckfreqFieldMckfreqEnumType = 0x8000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv42 32 MHz / 42 = 0.7619048 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv42 RegisterMckfreqFieldMckfreqEnumType = 0x6000000

	// RegisterMckfreqFieldMckfreqEnum32mdiv63 32 MHz / 63 = 0.5079365 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv63 RegisterMckfreqFieldMckfreqEnumType = 0x4100000

	// RegisterMckfreqFieldMckfreqEnum32mdiv125 32 MHz / 125 = 0.256 MHz
	RegisterMckfreqFieldMckfreqEnum32mdiv125 RegisterMckfreqFieldMckfreqEnumType = 0x20c0000

	RegisterMckfreqFieldMckfreqShift = 0
	RegisterMckfreqFieldMckfreqMask  = 0xffffffff
)

// GetMckfreq Master clock generator frequency.
func (r *RegisterMckfreqType) GetMckfreq() RegisterMckfreqFieldMckfreqEnumType {
	return RegisterMckfreqFieldMckfreqEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMckfreqFieldMckfreqMask) >> RegisterMckfreqFieldMckfreqShift)
}

// SetMckfreq Master clock generator frequency.
func (r *RegisterMckfreqType) SetMckfreq(value RegisterMckfreqFieldMckfreqEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMckfreqFieldMckfreqMask)|(uint32(value)<<RegisterMckfreqFieldMckfreqShift))
}

// RegisterRatioType MCK / LRCK ratio.
type RegisterRatioType uint32

func (r *RegisterRatioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRatioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRatioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRatioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRatioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRatioFieldRatioEnumType uint8

const (
	// RegisterRatioFieldRatioEnum32x LRCK = MCK / 32
	RegisterRatioFieldRatioEnum32x RegisterRatioFieldRatioEnumType = 0x0

	// RegisterRatioFieldRatioEnum48x LRCK = MCK / 48
	RegisterRatioFieldRatioEnum48x RegisterRatioFieldRatioEnumType = 0x1

	// RegisterRatioFieldRatioEnum64x LRCK = MCK / 64
	RegisterRatioFieldRatioEnum64x RegisterRatioFieldRatioEnumType = 0x2

	// RegisterRatioFieldRatioEnum96x LRCK = MCK / 96
	RegisterRatioFieldRatioEnum96x RegisterRatioFieldRatioEnumType = 0x3

	// RegisterRatioFieldRatioEnum128x LRCK = MCK / 128
	RegisterRatioFieldRatioEnum128x RegisterRatioFieldRatioEnumType = 0x4

	// RegisterRatioFieldRatioEnum192x LRCK = MCK / 192
	RegisterRatioFieldRatioEnum192x RegisterRatioFieldRatioEnumType = 0x5

	// RegisterRatioFieldRatioEnum256x LRCK = MCK / 256
	RegisterRatioFieldRatioEnum256x RegisterRatioFieldRatioEnumType = 0x6

	// RegisterRatioFieldRatioEnum384x LRCK = MCK / 384
	RegisterRatioFieldRatioEnum384x RegisterRatioFieldRatioEnumType = 0x7

	// RegisterRatioFieldRatioEnum512x LRCK = MCK / 512
	RegisterRatioFieldRatioEnum512x RegisterRatioFieldRatioEnumType = 0x8

	RegisterRatioFieldRatioShift = 0
	RegisterRatioFieldRatioMask  = 0xf
)

// GetRatio MCK / LRCK ratio.
func (r *RegisterRatioType) GetRatio() RegisterRatioFieldRatioEnumType {
	return RegisterRatioFieldRatioEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRatioFieldRatioMask) >> RegisterRatioFieldRatioShift)
}

// SetRatio MCK / LRCK ratio.
func (r *RegisterRatioType) SetRatio(value RegisterRatioFieldRatioEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRatioFieldRatioMask)|(uint32(value)<<RegisterRatioFieldRatioShift))
}

// RegisterSwidthType Sample width.
type RegisterSwidthType uint32

func (r *RegisterSwidthType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwidthType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwidthType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwidthType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwidthType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwidthFieldSwidthEnumType uint8

const (
	// RegisterSwidthFieldSwidthEnum8bit 8 bit.
	RegisterSwidthFieldSwidthEnum8bit RegisterSwidthFieldSwidthEnumType = 0x0

	// RegisterSwidthFieldSwidthEnum16bit 16 bit.
	RegisterSwidthFieldSwidthEnum16bit RegisterSwidthFieldSwidthEnumType = 0x1

	// RegisterSwidthFieldSwidthEnum24bit 24 bit.
	RegisterSwidthFieldSwidthEnum24bit RegisterSwidthFieldSwidthEnumType = 0x2

	RegisterSwidthFieldSwidthShift = 0
	RegisterSwidthFieldSwidthMask  = 0x3
)

// GetSwidth Sample width.
func (r *RegisterSwidthType) GetSwidth() RegisterSwidthFieldSwidthEnumType {
	return RegisterSwidthFieldSwidthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwidthFieldSwidthMask) >> RegisterSwidthFieldSwidthShift)
}

// SetSwidth Sample width.
func (r *RegisterSwidthType) SetSwidth(value RegisterSwidthFieldSwidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwidthFieldSwidthMask)|(uint32(value)<<RegisterSwidthFieldSwidthShift))
}

// RegisterAlignType Alignment of sample within a frame.
type RegisterAlignType uint32

func (r *RegisterAlignType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlignType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlignType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlignType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlignType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAlignFieldAlignEnumType bool

const (
	// RegisterAlignFieldAlignEnumLeft Left-aligned.
	RegisterAlignFieldAlignEnumLeft RegisterAlignFieldAlignEnumType = false

	// RegisterAlignFieldAlignEnumRight Right-aligned.
	RegisterAlignFieldAlignEnumRight RegisterAlignFieldAlignEnumType = true

	RegisterAlignFieldAlignShift = 0
	RegisterAlignFieldAlignMask  = 0x1
)

// GetAlign Alignment of sample within a frame.
func (r *RegisterAlignType) GetAlign() RegisterAlignFieldAlignEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAlignFieldAlignMask) != 0
}

// SetAlign Alignment of sample within a frame.
func (r *RegisterAlignType) SetAlign(value RegisterAlignFieldAlignEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAlignFieldAlignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAlignFieldAlignMask)
	}
}

// RegisterFormatType Frame format.
type RegisterFormatType uint32

func (r *RegisterFormatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFormatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFormatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFormatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFormatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFormatFieldFormatEnumType bool

const (
	// RegisterFormatFieldFormatEnumI2s Original I2S format.
	RegisterFormatFieldFormatEnumI2s RegisterFormatFieldFormatEnumType = false

	// RegisterFormatFieldFormatEnumAligned Alternate (left- or right-aligned) format.
	RegisterFormatFieldFormatEnumAligned RegisterFormatFieldFormatEnumType = true

	RegisterFormatFieldFormatShift = 0
	RegisterFormatFieldFormatMask  = 0x1
)

// GetFormat Frame format.
func (r *RegisterFormatType) GetFormat() RegisterFormatFieldFormatEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFormatFieldFormatMask) != 0
}

// SetFormat Frame format.
func (r *RegisterFormatType) SetFormat(value RegisterFormatFieldFormatEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFormatFieldFormatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFormatFieldFormatMask)
	}
}

// RegisterChannelsType Enable channels.
type RegisterChannelsType uint32

func (r *RegisterChannelsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChannelsFieldChannelsEnumType uint8

const (
	// RegisterChannelsFieldChannelsEnumStereo Stereo.
	RegisterChannelsFieldChannelsEnumStereo RegisterChannelsFieldChannelsEnumType = 0x0

	// RegisterChannelsFieldChannelsEnumLeft Left only.
	RegisterChannelsFieldChannelsEnumLeft RegisterChannelsFieldChannelsEnumType = 0x1

	// RegisterChannelsFieldChannelsEnumRight Right only.
	RegisterChannelsFieldChannelsEnumRight RegisterChannelsFieldChannelsEnumType = 0x2

	RegisterChannelsFieldChannelsShift = 0
	RegisterChannelsFieldChannelsMask  = 0x3
)

// GetChannels Enable channels.
func (r *RegisterChannelsType) GetChannels() RegisterChannelsFieldChannelsEnumType {
	return RegisterChannelsFieldChannelsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelsFieldChannelsMask) >> RegisterChannelsFieldChannelsShift)
}

// SetChannels Enable channels.
func (r *RegisterChannelsType) SetChannels(value RegisterChannelsFieldChannelsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelsFieldChannelsMask)|(uint32(value)<<RegisterChannelsFieldChannelsShift))
}

// RegisterPtrType Receive buffer RAM start address.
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

// GetPtr Receive buffer Data RAM start address. When receiving, words containing samples will be written to this address. This address is a word aligned Data RAM address.
func (r *RegisterPtrType) GetPtr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPtrFieldPtrMask) >> RegisterPtrFieldPtrShift)
}

// SetPtr Receive buffer Data RAM start address. When receiving, words containing samples will be written to this address. This address is a word aligned Data RAM address.
func (r *RegisterPtrType) SetPtr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPtrFieldPtrMask)|(uint32(value)<<RegisterPtrFieldPtrShift))
}

// RegisterMaxcntType Size of RXD and TXD buffers.
type RegisterMaxcntType uint32

func (r *RegisterMaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaxcntFieldMaxcntShift = 0
	RegisterMaxcntFieldMaxcntMask  = 0x3fff
)

// GetMaxcnt Size of RXD and TXD buffers in number of 32 bit words.
func (r *RegisterMaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMaxcntFieldMaxcntMask) >> RegisterMaxcntFieldMaxcntShift)
}

// SetMaxcnt Size of RXD and TXD buffers in number of 32 bit words.
func (r *RegisterMaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxcntFieldMaxcntMask)|(uint32(value)<<RegisterMaxcntFieldMaxcntShift))
}

// RegisterMckType Pin select for MCK signal.
type RegisterMckType uint32

func (r *RegisterMckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMckFieldPinShift = 0
	RegisterMckFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterMckType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMckFieldPinMask) >> RegisterMckFieldPinShift)
}

// SetPin Pin number
func (r *RegisterMckType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMckFieldPinMask)|(uint32(value)<<RegisterMckFieldPinShift))
}

const (
	RegisterMckFieldPortShift = 5
	RegisterMckFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterMckType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMckFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterMckType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMckFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMckFieldPortMask)
	}
}

type RegisterMckFieldConnectEnumType bool

const (
	// RegisterMckFieldConnectEnumDisconnected Disconnect
	RegisterMckFieldConnectEnumDisconnected RegisterMckFieldConnectEnumType = true

	// RegisterMckFieldConnectEnumConnected Connect
	RegisterMckFieldConnectEnumConnected RegisterMckFieldConnectEnumType = false

	RegisterMckFieldConnectShift = 31
	RegisterMckFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterMckType) GetConnect() RegisterMckFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMckFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterMckType) SetConnect(value RegisterMckFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMckFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMckFieldConnectMask)
	}
}

// RegisterSckType Pin select for SCK signal.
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

// RegisterLrckType Pin select for LRCK signal.
type RegisterLrckType uint32

func (r *RegisterLrckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLrckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLrckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLrckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLrckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLrckFieldPinShift = 0
	RegisterLrckFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterLrckType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLrckFieldPinMask) >> RegisterLrckFieldPinShift)
}

// SetPin Pin number
func (r *RegisterLrckType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLrckFieldPinMask)|(uint32(value)<<RegisterLrckFieldPinShift))
}

const (
	RegisterLrckFieldPortShift = 5
	RegisterLrckFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterLrckType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLrckFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterLrckType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLrckFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLrckFieldPortMask)
	}
}

type RegisterLrckFieldConnectEnumType bool

const (
	// RegisterLrckFieldConnectEnumDisconnected Disconnect
	RegisterLrckFieldConnectEnumDisconnected RegisterLrckFieldConnectEnumType = true

	// RegisterLrckFieldConnectEnumConnected Connect
	RegisterLrckFieldConnectEnumConnected RegisterLrckFieldConnectEnumType = false

	RegisterLrckFieldConnectShift = 31
	RegisterLrckFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterLrckType) GetConnect() RegisterLrckFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLrckFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterLrckType) SetConnect(value RegisterLrckFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLrckFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLrckFieldConnectMask)
	}
}

// RegisterSdinType Pin select for SDIN signal.
type RegisterSdinType uint32

func (r *RegisterSdinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdinFieldPinShift = 0
	RegisterSdinFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSdinType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdinFieldPinMask) >> RegisterSdinFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSdinType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdinFieldPinMask)|(uint32(value)<<RegisterSdinFieldPinShift))
}

const (
	RegisterSdinFieldPortShift = 5
	RegisterSdinFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSdinType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdinFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSdinType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdinFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdinFieldPortMask)
	}
}

type RegisterSdinFieldConnectEnumType bool

const (
	// RegisterSdinFieldConnectEnumDisconnected Disconnect
	RegisterSdinFieldConnectEnumDisconnected RegisterSdinFieldConnectEnumType = true

	// RegisterSdinFieldConnectEnumConnected Connect
	RegisterSdinFieldConnectEnumConnected RegisterSdinFieldConnectEnumType = false

	RegisterSdinFieldConnectShift = 31
	RegisterSdinFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSdinType) GetConnect() RegisterSdinFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdinFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSdinType) SetConnect(value RegisterSdinFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdinFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdinFieldConnectMask)
	}
}

// RegisterSdoutType Pin select for SDOUT signal.
type RegisterSdoutType uint32

func (r *RegisterSdoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdoutFieldPinShift = 0
	RegisterSdoutFieldPinMask  = 0x1f
)

// GetPin Pin number
func (r *RegisterSdoutType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdoutFieldPinMask) >> RegisterSdoutFieldPinShift)
}

// SetPin Pin number
func (r *RegisterSdoutType) SetPin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdoutFieldPinMask)|(uint32(value)<<RegisterSdoutFieldPinShift))
}

const (
	RegisterSdoutFieldPortShift = 5
	RegisterSdoutFieldPortMask  = 0x20
)

// GetPort Port number
func (r *RegisterSdoutType) GetPort() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdoutFieldPortMask) != 0
}

// SetPort Port number
func (r *RegisterSdoutType) SetPort(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdoutFieldPortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdoutFieldPortMask)
	}
}

type RegisterSdoutFieldConnectEnumType bool

const (
	// RegisterSdoutFieldConnectEnumDisconnected Disconnect
	RegisterSdoutFieldConnectEnumDisconnected RegisterSdoutFieldConnectEnumType = true

	// RegisterSdoutFieldConnectEnumConnected Connect
	RegisterSdoutFieldConnectEnumConnected RegisterSdoutFieldConnectEnumType = false

	RegisterSdoutFieldConnectShift = 31
	RegisterSdoutFieldConnectMask  = 0x80000000
)

// GetConnect Connection
func (r *RegisterSdoutType) GetConnect() RegisterSdoutFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdoutFieldConnectMask) != 0
}

// SetConnect Connection
func (r *RegisterSdoutType) SetConnect(value RegisterSdoutFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdoutFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdoutFieldConnectMask)
	}
}
