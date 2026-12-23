//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package rtc_i2c

import (
	"unsafe"
	"volatile"
)

var (
	RtcI2c = (*_rtcI2c)(unsafe.Pointer(uintptr(0x3ff48c00)))
)

type _rtcI2c struct {
	Scllowperiod   RegisterScllowperiodType
	Ctrl           RegisterCtrlType
	Debugstatus    RegisterDebugstatusType
	Timeout        RegisterTimeoutType
	Slaveaddr      RegisterSlaveaddrType
	_              [8]byte
	Data           RegisterDataType
	Intraw         RegisterIntrawType
	Intclr         RegisterIntclrType
	Inten          RegisterIntenType
	Intst          RegisterIntstType
	Sdaduty        RegisterSdadutyType
	_              [4]byte
	Sclhighperiod  RegisterSclhighperiodType
	_              [4]byte
	Sclstartperiod RegisterSclstartperiodType
	Sclstopperiod  RegisterSclstopperiodType
	Cmd            RegisterCmdType
}

type RegisterScllowperiodType uint32

func (r *RegisterScllowperiodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScllowperiodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScllowperiodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScllowperiodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScllowperiodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScllowperiodFieldScllowperiodShift = 0
	RegisterScllowperiodFieldScllowperiodMask  = 0x1ffffff
)

// GetScllowperiod number of cycles that scl == 0
func (r *RegisterScllowperiodType) GetScllowperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScllowperiodFieldScllowperiodMask) >> RegisterScllowperiodFieldScllowperiodShift)
}

// SetScllowperiod number of cycles that scl == 0
func (r *RegisterScllowperiodType) SetScllowperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowperiodFieldScllowperiodMask)|(uint32(value)<<RegisterScllowperiodFieldScllowperiodShift))
}

type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSdaforceoutShift = 0
	RegisterCtrlFieldSdaforceoutMask  = 0x1
)

// GetSdaforceout SDA is push-pull (1) or open-drain (0)
func (r *RegisterCtrlType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSdaforceoutMask) != 0
}

// SetSdaforceout SDA is push-pull (1) or open-drain (0)
func (r *RegisterCtrlType) SetSdaforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSdaforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSdaforceoutMask)
	}
}

const (
	RegisterCtrlFieldSclforceoutShift = 1
	RegisterCtrlFieldSclforceoutMask  = 0x2
)

// GetSclforceout SCL is push-pull (1) or open-drain (0)
func (r *RegisterCtrlType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSclforceoutMask) != 0
}

// SetSclforceout SCL is push-pull (1) or open-drain (0)
func (r *RegisterCtrlType) SetSclforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSclforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSclforceoutMask)
	}
}

const (
	RegisterCtrlFieldMsmodeShift = 4
	RegisterCtrlFieldMsmodeMask  = 0x10
)

// GetMsmode Master (1) or slave (0)
func (r *RegisterCtrlType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMsmodeMask) != 0
}

// SetMsmode Master (1) or slave (0)
func (r *RegisterCtrlType) SetMsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMsmodeMask)
	}
}

const (
	RegisterCtrlFieldTransstartShift = 5
	RegisterCtrlFieldTransstartMask  = 0x20
)

// GetTransstart Force to generate start condition
func (r *RegisterCtrlType) GetTransstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTransstartMask) != 0
}

// SetTransstart Force to generate start condition
func (r *RegisterCtrlType) SetTransstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTransstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTransstartMask)
	}
}

const (
	RegisterCtrlFieldTxlsbfirstShift = 6
	RegisterCtrlFieldTxlsbfirstMask  = 0x40
)

// GetTxlsbfirst Send LSB first
func (r *RegisterCtrlType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst Send LSB first
func (r *RegisterCtrlType) SetTxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxlsbfirstMask)
	}
}

const (
	RegisterCtrlFieldRxlsbfirstShift = 7
	RegisterCtrlFieldRxlsbfirstMask  = 0x80
)

// GetRxlsbfirst Receive LSB first
func (r *RegisterCtrlType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst Receive LSB first
func (r *RegisterCtrlType) SetRxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRxlsbfirstMask)
	}
}

type RegisterDebugstatusType uint32

func (r *RegisterDebugstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugstatusFieldAckvalShift = 0
	RegisterDebugstatusFieldAckvalMask  = 0x1
)

// GetAckval The value of an acknowledge signal on the bus
func (r *RegisterDebugstatusType) GetAckval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldAckvalMask) != 0
}

// SetAckval The value of an acknowledge signal on the bus
func (r *RegisterDebugstatusType) SetAckval(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldAckvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldAckvalMask)
	}
}

const (
	RegisterDebugstatusFieldSlaverwShift = 1
	RegisterDebugstatusFieldSlaverwMask  = 0x2
)

// GetSlaverw When working as a slave, the value of R/W bit received
func (r *RegisterDebugstatusType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldSlaverwMask) != 0
}

// SetSlaverw When working as a slave, the value of R/W bit received
func (r *RegisterDebugstatusType) SetSlaverw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldSlaverwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldSlaverwMask)
	}
}

const (
	RegisterDebugstatusFieldTimedoutShift = 2
	RegisterDebugstatusFieldTimedoutMask  = 0x4
)

// GetTimedout Transfer has timed out
func (r *RegisterDebugstatusType) GetTimedout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldTimedoutMask) != 0
}

// SetTimedout Transfer has timed out
func (r *RegisterDebugstatusType) SetTimedout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldTimedoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldTimedoutMask)
	}
}

const (
	RegisterDebugstatusFieldArblostShift = 3
	RegisterDebugstatusFieldArblostMask  = 0x8
)

// GetArblost When working as a master, lost control of I2C bus
func (r *RegisterDebugstatusType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldArblostMask) != 0
}

// SetArblost When working as a master, lost control of I2C bus
func (r *RegisterDebugstatusType) SetArblost(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldArblostMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldArblostMask)
	}
}

const (
	RegisterDebugstatusFieldBusbusyShift = 4
	RegisterDebugstatusFieldBusbusyMask  = 0x10
)

// GetBusbusy operation is in progress
func (r *RegisterDebugstatusType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldBusbusyMask) != 0
}

// SetBusbusy operation is in progress
func (r *RegisterDebugstatusType) SetBusbusy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldBusbusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldBusbusyMask)
	}
}

const (
	RegisterDebugstatusFieldSlaveaddrmatchShift = 5
	RegisterDebugstatusFieldSlaveaddrmatchMask  = 0x20
)

// GetSlaveaddrmatch When working as a slave, whether address was matched
func (r *RegisterDebugstatusType) GetSlaveaddrmatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldSlaveaddrmatchMask) != 0
}

// SetSlaveaddrmatch When working as a slave, whether address was matched
func (r *RegisterDebugstatusType) SetSlaveaddrmatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldSlaveaddrmatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldSlaveaddrmatchMask)
	}
}

const (
	RegisterDebugstatusFieldBytetransShift = 6
	RegisterDebugstatusFieldBytetransMask  = 0x40
)

// GetBytetrans 8 bit transmit done
func (r *RegisterDebugstatusType) GetBytetrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldBytetransMask) != 0
}

// SetBytetrans 8 bit transmit done
func (r *RegisterDebugstatusType) SetBytetrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugstatusFieldBytetransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldBytetransMask)
	}
}

const (
	RegisterDebugstatusFieldMainstateShift = 25
	RegisterDebugstatusFieldMainstateMask  = 0xe000000
)

// GetMainstate state of the main state machine
func (r *RegisterDebugstatusType) GetMainstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldMainstateMask) >> RegisterDebugstatusFieldMainstateShift)
}

// SetMainstate state of the main state machine
func (r *RegisterDebugstatusType) SetMainstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldMainstateMask)|(uint32(value)<<RegisterDebugstatusFieldMainstateShift))
}

const (
	RegisterDebugstatusFieldSclstateShift = 28
	RegisterDebugstatusFieldSclstateMask  = 0x70000000
)

// GetSclstate state of SCL state machine
func (r *RegisterDebugstatusType) GetSclstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugstatusFieldSclstateMask) >> RegisterDebugstatusFieldSclstateShift)
}

// SetSclstate state of SCL state machine
func (r *RegisterDebugstatusType) SetSclstate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugstatusFieldSclstateMask)|(uint32(value)<<RegisterDebugstatusFieldSclstateShift))
}

type RegisterTimeoutType uint32

func (r *RegisterTimeoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimeoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimeoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimeoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimeoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimeoutFieldTimeoutShift = 0
	RegisterTimeoutFieldTimeoutMask  = 0xfffff
)

// GetTimeout Maximum number of FAST_CLK cycles that the transmission can take
func (r *RegisterTimeoutType) GetTimeout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimeoutFieldTimeoutMask) >> RegisterTimeoutFieldTimeoutShift)
}

// SetTimeout Maximum number of FAST_CLK cycles that the transmission can take
func (r *RegisterTimeoutType) SetTimeout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimeoutFieldTimeoutMask)|(uint32(value)<<RegisterTimeoutFieldTimeoutShift))
}

type RegisterSlaveaddrType uint32

func (r *RegisterSlaveaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlaveaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlaveaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlaveaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlaveaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlaveaddrFieldSlaveaddrShift = 0
	RegisterSlaveaddrFieldSlaveaddrMask  = 0x7fff
)

// GetSlaveaddr local slave address
func (r *RegisterSlaveaddrType) GetSlaveaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldSlaveaddrMask) >> RegisterSlaveaddrFieldSlaveaddrShift)
}

// SetSlaveaddr local slave address
func (r *RegisterSlaveaddrType) SetSlaveaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldSlaveaddrMask)|(uint32(value)<<RegisterSlaveaddrFieldSlaveaddrShift))
}

const (
	RegisterSlaveaddrField10bitShift = 31
	RegisterSlaveaddrField10bitMask  = 0x80000000
)

// GetN10bit Set if local slave address is 10-bit
func (r *RegisterSlaveaddrType) GetN10bit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrField10bitMask) != 0
}

// SetN10bit Set if local slave address is 10-bit
func (r *RegisterSlaveaddrType) SetN10bit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrField10bitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrField10bitMask)
	}
}

type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldSlavetranscompleteintrawShift = 3
	RegisterIntrawFieldSlavetranscompleteintrawMask  = 0x8
)

// GetSlavetranscompleteintraw Slave accepted 1 byte and address matched
func (r *RegisterIntrawType) GetSlavetranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavetranscompleteintrawMask) != 0
}

// SetSlavetranscompleteintraw Slave accepted 1 byte and address matched
func (r *RegisterIntrawType) SetSlavetranscompleteintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldSlavetranscompleteintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldSlavetranscompleteintrawMask)
	}
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 4
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x10
)

// GetArbitrationlostintraw Master lost arbitration
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

// SetArbitrationlostintraw Master lost arbitration
func (r *RegisterIntrawType) SetArbitrationlostintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldArbitrationlostintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldArbitrationlostintrawMask)
	}
}

const (
	RegisterIntrawFieldMastertranscompleteintrawShift = 5
	RegisterIntrawFieldMastertranscompleteintrawMask  = 0x20
)

func (r *RegisterIntrawType) GetMastertranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMastertranscompleteintrawMask) != 0
}

func (r *RegisterIntrawType) SetMastertranscompleteintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldMastertranscompleteintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldMastertranscompleteintrawMask)
	}
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 6
	RegisterIntrawFieldTranscompleteintrawMask  = 0x40
)

// GetTranscompleteintraw Stop condition has been detected interrupt raw status
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

// SetTranscompleteintraw Stop condition has been detected interrupt raw status
func (r *RegisterIntrawType) SetTranscompleteintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTranscompleteintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTranscompleteintrawMask)
	}
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 7
	RegisterIntrawFieldTimeoutintrawMask  = 0x80
)

// GetTimeoutintraw time out interrupt raw status
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldSlavetranscompleteintclrShift = 4
	RegisterIntclrFieldSlavetranscompleteintclrMask  = 0x10
)

func (r *RegisterIntclrType) GetSlavetranscompleteintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntclrFieldSlavetranscompleteintclrMask) != 0
}

func (r *RegisterIntclrType) SetSlavetranscompleteintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlavetranscompleteintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlavetranscompleteintclrMask)
	}
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 5
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x20
)

func (r *RegisterIntclrType) GetArbitrationlostintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntclrFieldArbitrationlostintclrMask) != 0
}

func (r *RegisterIntclrType) SetArbitrationlostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldArbitrationlostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldArbitrationlostintclrMask)
	}
}

const (
	RegisterIntclrFieldMastertranscompleteintclrShift = 6
	RegisterIntclrFieldMastertranscompleteintclrMask  = 0x40
)

func (r *RegisterIntclrType) GetMastertranscompleteintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntclrFieldMastertranscompleteintclrMask) != 0
}

func (r *RegisterIntclrType) SetMastertranscompleteintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldMastertranscompleteintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldMastertranscompleteintclrMask)
	}
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 7
	RegisterIntclrFieldTranscompleteintclrMask  = 0x80
)

func (r *RegisterIntclrType) GetTranscompleteintclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntclrFieldTranscompleteintclrMask) != 0
}

func (r *RegisterIntclrType) SetTranscompleteintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTranscompleteintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTranscompleteintclrMask)
	}
}

const (
	RegisterIntclrFieldTimeoutintclrShift = 8
	RegisterIntclrFieldTimeoutintclrMask  = 0x100
)

func (r *RegisterIntclrType) SetTimeoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimeoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimeoutintclrMask)
	}
}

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

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSdadutyType uint32

func (r *RegisterSdadutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdadutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdadutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdadutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdadutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdadutyFieldSdadutyShift = 0
	RegisterSdadutyFieldSdadutyMask  = 0xfffff
)

// GetSdaduty Number of FAST_CLK cycles SDA will switch after falling edge of SCL
func (r *RegisterSdadutyType) GetSdaduty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSdadutyFieldSdadutyMask) >> RegisterSdadutyFieldSdadutyShift)
}

// SetSdaduty Number of FAST_CLK cycles SDA will switch after falling edge of SCL
func (r *RegisterSdadutyType) SetSdaduty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdadutyFieldSdadutyMask)|(uint32(value)<<RegisterSdadutyFieldSdadutyShift))
}

type RegisterSclhighperiodType uint32

func (r *RegisterSclhighperiodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclhighperiodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclhighperiodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclhighperiodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclhighperiodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclhighperiodFieldSclhighperiodShift = 0
	RegisterSclhighperiodFieldSclhighperiodMask  = 0xfffff
)

// GetSclhighperiod Number of FAST_CLK cycles for SCL to be high
func (r *RegisterSclhighperiodType) GetSclhighperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclhighperiodMask) >> RegisterSclhighperiodFieldSclhighperiodShift)
}

// SetSclhighperiod Number of FAST_CLK cycles for SCL to be high
func (r *RegisterSclhighperiodType) SetSclhighperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclhighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclhighperiodShift))
}

type RegisterSclstartperiodType uint32

func (r *RegisterSclstartperiodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstartperiodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstartperiodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstartperiodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstartperiodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstartperiodFieldSclstartperiodShift = 0
	RegisterSclstartperiodFieldSclstartperiodMask  = 0xfffff
)

// GetSclstartperiod Number of FAST_CLK cycles to wait before generating start condition
func (r *RegisterSclstartperiodType) GetSclstartperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartperiodFieldSclstartperiodMask) >> RegisterSclstartperiodFieldSclstartperiodShift)
}

// SetSclstartperiod Number of FAST_CLK cycles to wait before generating start condition
func (r *RegisterSclstartperiodType) SetSclstartperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartperiodFieldSclstartperiodMask)|(uint32(value)<<RegisterSclstartperiodFieldSclstartperiodShift))
}

type RegisterSclstopperiodType uint32

func (r *RegisterSclstopperiodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstopperiodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstopperiodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstopperiodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstopperiodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstopperiodFieldSclstopperiodShift = 0
	RegisterSclstopperiodFieldSclstopperiodMask  = 0xfffff
)

// GetSclstopperiod Number of FAST_CLK cycles to wait before generating stop condition
func (r *RegisterSclstopperiodType) GetSclstopperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopperiodFieldSclstopperiodMask) >> RegisterSclstopperiodFieldSclstopperiodShift)
}

// SetSclstopperiod Number of FAST_CLK cycles to wait before generating stop condition
func (r *RegisterSclstopperiodType) SetSclstopperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopperiodFieldSclstopperiodMask)|(uint32(value)<<RegisterSclstopperiodFieldSclstopperiodShift))
}

type RegisterCmdType uint32

func (r *RegisterCmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdFieldValShift = 0
	RegisterCmdFieldValMask  = 0x3fff
)

// GetVal Command content
func (r *RegisterCmdType) GetVal() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldValMask) >> RegisterCmdFieldValShift)
}

// SetVal Command content
func (r *RegisterCmdType) SetVal(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldValMask)|(uint32(value)<<RegisterCmdFieldValShift))
}

const (
	RegisterCmdFieldDoneShift = 31
	RegisterCmdFieldDoneMask  = 0x80000000
)

// GetDone Bit is set by HW when command is done
func (r *RegisterCmdType) GetDone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldDoneMask) != 0
}

// SetDone Bit is set by HW when command is done
func (r *RegisterCmdType) SetDone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldDoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldDoneMask)
	}
}
