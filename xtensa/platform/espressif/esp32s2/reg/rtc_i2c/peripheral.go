//go:build xtensa && lx7 && esp32s2

package rtc_i2c

import (
	"unsafe"
	"volatile"
)

var (
	RtcI2c = (*_rtcI2c)(unsafe.Pointer(uintptr(0x3f408c00)))
)

type _rtcI2c struct {
	Scllow         RegisterScllowType
	Ctrl           RegisterCtrlType
	Status         RegisterStatusType
	To             RegisterToType
	Slaveaddr      RegisterSlaveaddrType
	Sclhigh        RegisterSclhighType
	Sdaduty        RegisterSdadutyType
	Sclstartperiod RegisterSclstartperiodType
	Sclstopperiod  RegisterSclstopperiodType
	Intclr         RegisterIntclrType
	Intraw         RegisterIntrawType
	Intst          RegisterIntstType
	Intena         RegisterIntenaType
	Data           RegisterDataType
	Cmd            [16]RegisterCmdType
	_              [132]byte
	Date           RegisterDateType
}

// RegisterScllowType Configure the low level width of SCL
type RegisterScllowType uint32

func (r *RegisterScllowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScllowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScllowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScllowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScllowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScllowFieldPeriodShift = 0
	RegisterScllowFieldPeriodMask  = 0xfffff
)

// GetPeriod This register is used to configure how many clock cycles SCL remains low.
func (r *RegisterScllowType) GetPeriod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScllowFieldPeriodMask) >> RegisterScllowFieldPeriodShift)
}

// SetPeriod This register is used to configure how many clock cycles SCL remains low.
func (r *RegisterScllowType) SetPeriod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowFieldPeriodMask)|(uint32(value)<<RegisterScllowFieldPeriodShift))
}

// RegisterCtrlType Transmission setting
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

// GetSdaforceout SDA output mode. 0: open drain. 1: push pull.
func (r *RegisterCtrlType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSdaforceoutMask) != 0
}

// SetSdaforceout SDA output mode. 0: open drain. 1: push pull.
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

// GetSclforceout SCL output mode. 0: open drain. 1: push pull.
func (r *RegisterCtrlType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSclforceoutMask) != 0
}

// SetSclforceout SCL output mode. 0: open drain. 1: push pull.
func (r *RegisterCtrlType) SetSclforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSclforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSclforceoutMask)
	}
}

const (
	RegisterCtrlFieldMsmodeShift = 2
	RegisterCtrlFieldMsmodeMask  = 0x4
)

// GetMsmode Set this bit to configure RTC I²C as a master.
func (r *RegisterCtrlType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMsmodeMask) != 0
}

// SetMsmode Set this bit to configure RTC I²C as a master.
func (r *RegisterCtrlType) SetMsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMsmodeMask)
	}
}

const (
	RegisterCtrlFieldTransstartShift = 3
	RegisterCtrlFieldTransstartMask  = 0x8
)

// GetTransstart Set this bit to 1, RTC I2C starts sending data.
func (r *RegisterCtrlType) GetTransstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTransstartMask) != 0
}

// SetTransstart Set this bit to 1, RTC I2C starts sending data.
func (r *RegisterCtrlType) SetTransstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTransstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTransstartMask)
	}
}

const (
	RegisterCtrlFieldTxlsbfirstShift = 4
	RegisterCtrlFieldTxlsbfirstMask  = 0x10
)

// GetTxlsbfirst This bit is used to control the sending mode. 0: send data from the most significant bit. 1: send data from the least significant bit.
func (r *RegisterCtrlType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst This bit is used to control the sending mode. 0: send data from the most significant bit. 1: send data from the least significant bit.
func (r *RegisterCtrlType) SetTxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxlsbfirstMask)
	}
}

const (
	RegisterCtrlFieldRxlsbfirstShift = 5
	RegisterCtrlFieldRxlsbfirstMask  = 0x20
)

// GetRxlsbfirst This bit is used to control the storage mode for received data. 0: receive data from the most significant bit. 1: receive data from the least significant bit.
func (r *RegisterCtrlType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst This bit is used to control the storage mode for received data. 0: receive data from the most significant bit. 1: receive data from the least significant bit.
func (r *RegisterCtrlType) SetRxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRxlsbfirstMask)
	}
}

const (
	RegisterCtrlFieldClkgateenShift = 29
	RegisterCtrlFieldClkgateenMask  = 0x20000000
)

// GetClkgateen RTC I²C controller clock gate.
func (r *RegisterCtrlType) GetClkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkgateenMask) != 0
}

// SetClkgateen RTC I²C controller clock gate.
func (r *RegisterCtrlType) SetClkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkgateenMask)
	}
}

const (
	RegisterCtrlFieldResetShift = 30
	RegisterCtrlFieldResetMask  = 0x40000000
)

// GetReset RTC I²C software reset.
func (r *RegisterCtrlType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldResetMask) != 0
}

// SetReset RTC I²C software reset.
func (r *RegisterCtrlType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldResetMask)
	}
}

const (
	RegisterCtrlFieldClkenShift = 31
	RegisterCtrlFieldClkenMask  = 0x80000000
)

// GetClken rtc i2c reg clk gating
func (r *RegisterCtrlType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkenMask) != 0
}

// SetClken rtc i2c reg clk gating
func (r *RegisterCtrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkenMask)
	}
}

// RegisterStatusType RTC I2C status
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

const (
	RegisterStatusFieldAckrecShift = 0
	RegisterStatusFieldAckrecMask  = 0x1
)

// GetAckrec The received ACK value. 0: ACK. 1: NACK.
func (r *RegisterStatusType) GetAckrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldAckrecMask) != 0
}

const (
	RegisterStatusFieldSlaverwShift = 1
	RegisterStatusFieldSlaverwMask  = 0x2
)

// GetSlaverw 0: master writes to slave. 1: master reads from slave.
func (r *RegisterStatusType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSlaverwMask) != 0
}

const (
	RegisterStatusFieldArblostShift = 2
	RegisterStatusFieldArblostMask  = 0x4
)

// GetArblost When the RTC I2C loses control of SCL line, the register changes to 1.
func (r *RegisterStatusType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldArblostMask) != 0
}

const (
	RegisterStatusFieldBusbusyShift = 3
	RegisterStatusFieldBusbusyMask  = 0x8
)

// GetBusbusy 0: RTC I2C bus is in idle state. 1: RTC I2C bus is busy transferring data.
func (r *RegisterStatusType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBusbusyMask) != 0
}

const (
	RegisterStatusFieldSlaveaddressedShift = 4
	RegisterStatusFieldSlaveaddressedMask  = 0x10
)

// GetSlaveaddressed When the address sent by the master matches the address of the slave, then this bit will be set.
func (r *RegisterStatusType) GetSlaveaddressed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSlaveaddressedMask) != 0
}

const (
	RegisterStatusFieldBytetransShift = 5
	RegisterStatusFieldBytetransMask  = 0x20
)

// GetBytetrans This field changes to 1 when one byte is transferred.
func (r *RegisterStatusType) GetBytetrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBytetransMask) != 0
}

const (
	RegisterStatusFieldOpcntShift = 6
	RegisterStatusFieldOpcntMask  = 0xc0
)

// GetOpcnt Indicate which operation is working.
func (r *RegisterStatusType) GetOpcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOpcntMask) >> RegisterStatusFieldOpcntShift)
}

const (
	RegisterStatusFieldShiftShift = 16
	RegisterStatusFieldShiftMask  = 0xff0000
)

// GetShift shifter content
func (r *RegisterStatusType) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldShiftMask) >> RegisterStatusFieldShiftShift)
}

const (
	RegisterStatusFieldSclmainstatelastShift = 24
	RegisterStatusFieldSclmainstatelastMask  = 0x7000000
)

// GetSclmainstatelast i2c last main status
func (r *RegisterStatusType) GetSclmainstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSclmainstatelastMask) >> RegisterStatusFieldSclmainstatelastShift)
}

const (
	RegisterStatusFieldSclstatelastShift = 28
	RegisterStatusFieldSclstatelastMask  = 0x70000000
)

// GetSclstatelast scl last status
func (r *RegisterStatusType) GetSclstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSclstatelastMask) >> RegisterStatusFieldSclstatelastShift)
}

// RegisterToType Configure RTC I2C timeout
type RegisterToType uint32

func (r *RegisterToType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterToType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterToType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterToType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterToType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterToFieldTimeoutShift = 0
	RegisterToFieldTimeoutMask  = 0xfffff
)

// GetTimeout Timeout threshold
func (r *RegisterToType) GetTimeout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutMask) >> RegisterToFieldTimeoutShift)
}

// SetTimeout Timeout threshold
func (r *RegisterToType) SetTimeout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutMask)|(uint32(value)<<RegisterToFieldTimeoutShift))
}

// RegisterSlaveaddrType Configure slave address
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

// GetSlaveaddr slave address
func (r *RegisterSlaveaddrType) GetSlaveaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldSlaveaddrMask) >> RegisterSlaveaddrFieldSlaveaddrShift)
}

// SetSlaveaddr slave address
func (r *RegisterSlaveaddrType) SetSlaveaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldSlaveaddrMask)|(uint32(value)<<RegisterSlaveaddrFieldSlaveaddrShift))
}

const (
	RegisterSlaveaddrFieldAddr10bitenShift = 31
	RegisterSlaveaddrFieldAddr10bitenMask  = 0x80000000
)

// GetAddr10biten This field is used to enable the slave 10-bit addressing mode.
func (r *RegisterSlaveaddrType) GetAddr10biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldAddr10bitenMask) != 0
}

// SetAddr10biten This field is used to enable the slave 10-bit addressing mode.
func (r *RegisterSlaveaddrType) SetAddr10biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrFieldAddr10bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldAddr10bitenMask)
	}
}

// RegisterSclhighType Configure the high level width of SCL
type RegisterSclhighType uint32

func (r *RegisterSclhighType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclhighType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclhighType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclhighType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclhighType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclhighFieldPeriodShift = 0
	RegisterSclhighFieldPeriodMask  = 0xfffff
)

// GetPeriod This register is used to configure how many cycles SCL remains high.
func (r *RegisterSclhighType) GetPeriod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighFieldPeriodMask) >> RegisterSclhighFieldPeriodShift)
}

// SetPeriod This register is used to configure how many cycles SCL remains high.
func (r *RegisterSclhighType) SetPeriod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighFieldPeriodMask)|(uint32(value)<<RegisterSclhighFieldPeriodShift))
}

// RegisterSdadutyType Configure the SDA hold time after a negative SCL edge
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
	RegisterSdadutyFieldNumShift = 0
	RegisterSdadutyFieldNumMask  = 0xfffff
)

// GetNum The number of clock cycles between the SDA switch and the falling edge of SCL.
func (r *RegisterSdadutyType) GetNum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSdadutyFieldNumMask) >> RegisterSdadutyFieldNumShift)
}

// SetNum The number of clock cycles between the SDA switch and the falling edge of SCL.
func (r *RegisterSdadutyType) SetNum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdadutyFieldNumMask)|(uint32(value)<<RegisterSdadutyFieldNumShift))
}

// RegisterSclstartperiodType Configure the delay between the SDA and SCL negative edge for a start condition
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

// GetSclstartperiod Number of clock cycles to wait after generating a start condition.
func (r *RegisterSclstartperiodType) GetSclstartperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartperiodFieldSclstartperiodMask) >> RegisterSclstartperiodFieldSclstartperiodShift)
}

// SetSclstartperiod Number of clock cycles to wait after generating a start condition.
func (r *RegisterSclstartperiodType) SetSclstartperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartperiodFieldSclstartperiodMask)|(uint32(value)<<RegisterSclstartperiodFieldSclstartperiodShift))
}

// RegisterSclstopperiodType Configure the delay between SDA and SCL positive edge for a stop condition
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

// GetSclstopperiod Number of clock cycles to wait before generating a stop condition.
func (r *RegisterSclstopperiodType) GetSclstopperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopperiodFieldSclstopperiodMask) >> RegisterSclstopperiodFieldSclstopperiodShift)
}

// SetSclstopperiod Number of clock cycles to wait before generating a stop condition.
func (r *RegisterSclstopperiodType) SetSclstopperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopperiodFieldSclstopperiodMask)|(uint32(value)<<RegisterSclstopperiodFieldSclstopperiodShift))
}

// RegisterIntclrType Clear RTC I2C interrupt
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
	RegisterIntclrFieldSlavetrancompintclrShift = 0
	RegisterIntclrFieldSlavetrancompintclrMask  = 0x1
)

// SetSlavetrancompintclr RTC_I2C_SLAVE_TRAN_COMP_INT interrupt clear bit
func (r *RegisterIntclrType) SetSlavetrancompintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlavetrancompintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlavetrancompintclrMask)
	}
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 1
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x2
)

// SetArbitrationlostintclr RTC_I2C_ARBITRATION_LOST_INT interrupt clear bit
func (r *RegisterIntclrType) SetArbitrationlostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldArbitrationlostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldArbitrationlostintclrMask)
	}
}

const (
	RegisterIntclrFieldMastertrancompintclrShift = 2
	RegisterIntclrFieldMastertrancompintclrMask  = 0x4
)

// SetMastertrancompintclr RTC_I2C_MASTER_TRAN_COMP_INT interrupt clear bit
func (r *RegisterIntclrType) SetMastertrancompintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldMastertrancompintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldMastertrancompintclrMask)
	}
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 3
	RegisterIntclrFieldTranscompleteintclrMask  = 0x8
)

// SetTranscompleteintclr RTC_I2C_TRANS_COMPLETE_INT interrupt clear bit
func (r *RegisterIntclrType) SetTranscompleteintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTranscompleteintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTranscompleteintclrMask)
	}
}

const (
	RegisterIntclrFieldTimeoutintclrShift = 4
	RegisterIntclrFieldTimeoutintclrMask  = 0x10
)

// SetTimeoutintclr RTC_I2C_TIME_OUT_INT interrupt clear bit
func (r *RegisterIntclrType) SetTimeoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimeoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimeoutintclrMask)
	}
}

const (
	RegisterIntclrFieldAckerrintclrShift = 5
	RegisterIntclrFieldAckerrintclrMask  = 0x20
)

// SetAckerrintclr RTC_I2C_ACK_ERR_INT interrupt clear bit
func (r *RegisterIntclrType) SetAckerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAckerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAckerrintclrMask)
	}
}

const (
	RegisterIntclrFieldRxdataintclrShift = 6
	RegisterIntclrFieldRxdataintclrMask  = 0x40
)

// SetRxdataintclr RTC_I2C_RX_DATA_INT interrupt clear bit
func (r *RegisterIntclrType) SetRxdataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxdataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxdataintclrMask)
	}
}

const (
	RegisterIntclrFieldTxdataintclrShift = 7
	RegisterIntclrFieldTxdataintclrMask  = 0x80
)

// SetTxdataintclr RTC_I2C_TX_DATA_INT interrupt clear bit
func (r *RegisterIntclrType) SetTxdataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxdataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxdataintclrMask)
	}
}

const (
	RegisterIntclrFieldDetectstartintclrShift = 8
	RegisterIntclrFieldDetectstartintclrMask  = 0x100
)

// SetDetectstartintclr RTC_I2C_DETECT_START_INT interrupt clear bit
func (r *RegisterIntclrType) SetDetectstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDetectstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDetectstartintclrMask)
	}
}

// RegisterIntrawType RTC I2C raw interrupt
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
	RegisterIntrawFieldSlavetrancompintrawShift = 0
	RegisterIntrawFieldSlavetrancompintrawMask  = 0x1
)

// GetSlavetrancompintraw RTC_I2C_SLAVE_TRAN_COMP_INT interrupt raw bit
func (r *RegisterIntrawType) GetSlavetrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavetrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 1
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x2
)

// GetArbitrationlostintraw RTC_I2C_ARBITRATION_LOST_INT interrupt raw bit
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

const (
	RegisterIntrawFieldMastertrancompintrawShift = 2
	RegisterIntrawFieldMastertrancompintrawMask  = 0x4
)

// GetMastertrancompintraw RTC_I2C_MASTER_TRAN_COMP_INT interrupt raw bit
func (r *RegisterIntrawType) GetMastertrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMastertrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 3
	RegisterIntrawFieldTranscompleteintrawMask  = 0x8
)

// GetTranscompleteintraw RTC_I2C_TRANS_COMPLETE_INT interrupt raw bit
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 4
	RegisterIntrawFieldTimeoutintrawMask  = 0x10
)

// GetTimeoutintraw RTC_I2C_TIME_OUT_INT interrupt raw bit
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

const (
	RegisterIntrawFieldAckerrintrawShift = 5
	RegisterIntrawFieldAckerrintrawMask  = 0x20
)

// GetAckerrintraw RTC_I2C_ACK_ERR_INT interrupt raw bit
func (r *RegisterIntrawType) GetAckerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAckerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRxdataintrawShift = 6
	RegisterIntrawFieldRxdataintrawMask  = 0x40
)

// GetRxdataintraw RTC_I2C_RX_DATA_INT interrupt raw bit
func (r *RegisterIntrawType) GetRxdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxdataintrawMask) != 0
}

const (
	RegisterIntrawFieldTxdataintrawShift = 7
	RegisterIntrawFieldTxdataintrawMask  = 0x80
)

// GetTxdataintraw RTC_I2C_TX_DATA_INT interrupt raw bit
func (r *RegisterIntrawType) GetTxdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxdataintrawMask) != 0
}

const (
	RegisterIntrawFieldDetectstartintrawShift = 8
	RegisterIntrawFieldDetectstartintrawMask  = 0x100
)

// GetDetectstartintraw RTC_I2C_DETECT_START_INT interrupt raw bit
func (r *RegisterIntrawType) GetDetectstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDetectstartintrawMask) != 0
}

// RegisterIntstType RTC I2C interrupt status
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

const (
	RegisterIntstFieldSlavetrancompintstShift = 0
	RegisterIntstFieldSlavetrancompintstMask  = 0x1
)

// GetSlavetrancompintst RTC_I2C_SLAVE_TRAN_COMP_INT interrupt status bit
func (r *RegisterIntstType) GetSlavetrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSlavetrancompintstMask) != 0
}

const (
	RegisterIntstFieldArbitrationlostintstShift = 1
	RegisterIntstFieldArbitrationlostintstMask  = 0x2
)

// GetArbitrationlostintst RTC_I2C_ARBITRATION_LOST_INT interrupt status bit
func (r *RegisterIntstType) GetArbitrationlostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldArbitrationlostintstMask) != 0
}

const (
	RegisterIntstFieldMastertrancompintstShift = 2
	RegisterIntstFieldMastertrancompintstMask  = 0x4
)

// GetMastertrancompintst RTC_I2C_MASTER_TRAN_COMP_INT interrupt status bit
func (r *RegisterIntstType) GetMastertrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldMastertrancompintstMask) != 0
}

const (
	RegisterIntstFieldTranscompleteintstShift = 3
	RegisterIntstFieldTranscompleteintstMask  = 0x8
)

// GetTranscompleteintst RTC_I2C_TRANS_COMPLETE_INT interrupt status bit
func (r *RegisterIntstType) GetTranscompleteintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTranscompleteintstMask) != 0
}

const (
	RegisterIntstFieldTimeoutintstShift = 4
	RegisterIntstFieldTimeoutintstMask  = 0x10
)

// GetTimeoutintst RTC_I2C_TIME_OUT_INT interrupt status bit
func (r *RegisterIntstType) GetTimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimeoutintstMask) != 0
}

const (
	RegisterIntstFieldAckerrintstShift = 5
	RegisterIntstFieldAckerrintstMask  = 0x20
)

// GetAckerrintst RTC_I2C_ACK_ERR_INT interrupt status bit
func (r *RegisterIntstType) GetAckerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAckerrintstMask) != 0
}

const (
	RegisterIntstFieldRxdataintstShift = 6
	RegisterIntstFieldRxdataintstMask  = 0x40
)

// GetRxdataintst RTC_I2C_RX_DATA_INT interrupt status bit
func (r *RegisterIntstType) GetRxdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxdataintstMask) != 0
}

const (
	RegisterIntstFieldTxdataintstShift = 7
	RegisterIntstFieldTxdataintstMask  = 0x80
)

// GetTxdataintst RTC_I2C_TX_DATA_INT interrupt status bit
func (r *RegisterIntstType) GetTxdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxdataintstMask) != 0
}

const (
	RegisterIntstFieldDetectstartintstShift = 8
	RegisterIntstFieldDetectstartintstMask  = 0x100
)

// GetDetectstartintst RTC_I2C_DETECT_START_INT interrupt status bit
func (r *RegisterIntstType) GetDetectstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDetectstartintstMask) != 0
}

// RegisterIntenaType Enable RTC I2C interrupt
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldSlavetrancompintenaShift = 0
	RegisterIntenaFieldSlavetrancompintenaMask  = 0x1
)

// GetSlavetrancompintena RTC_I2C_SLAVE_TRAN_COMP_INT interrupt enable bit
func (r *RegisterIntenaType) GetSlavetrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavetrancompintenaMask) != 0
}

// SetSlavetrancompintena RTC_I2C_SLAVE_TRAN_COMP_INT interrupt enable bit
func (r *RegisterIntenaType) SetSlavetrancompintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlavetrancompintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlavetrancompintenaMask)
	}
}

const (
	RegisterIntenaFieldArbitrationlostintenaShift = 1
	RegisterIntenaFieldArbitrationlostintenaMask  = 0x2
)

// GetArbitrationlostintena RTC_I2C_ARBITRATION_LOST_INT interrupt enable bit
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena RTC_I2C_ARBITRATION_LOST_INT interrupt enable bit
func (r *RegisterIntenaType) SetArbitrationlostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldArbitrationlostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldArbitrationlostintenaMask)
	}
}

const (
	RegisterIntenaFieldMastertrancompintenaShift = 2
	RegisterIntenaFieldMastertrancompintenaMask  = 0x4
)

// GetMastertrancompintena RTC_I2C_MASTER_TRAN_COMP_INT interrupt enable bit
func (r *RegisterIntenaType) GetMastertrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMastertrancompintenaMask) != 0
}

// SetMastertrancompintena RTC_I2C_MASTER_TRAN_COMP_INT interrupt enable bit
func (r *RegisterIntenaType) SetMastertrancompintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldMastertrancompintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldMastertrancompintenaMask)
	}
}

const (
	RegisterIntenaFieldTranscompleteintenaShift = 3
	RegisterIntenaFieldTranscompleteintenaMask  = 0x8
)

// GetTranscompleteintena RTC_I2C_TRANS_COMPLETE_INT interrupt enable bit
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena RTC_I2C_TRANS_COMPLETE_INT interrupt enable bit
func (r *RegisterIntenaType) SetTranscompleteintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTranscompleteintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTranscompleteintenaMask)
	}
}

const (
	RegisterIntenaFieldTimeoutintenaShift = 4
	RegisterIntenaFieldTimeoutintenaMask  = 0x10
)

// GetTimeoutintena RTC_I2C_TIME_OUT_INT interrupt enable bit
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena RTC_I2C_TIME_OUT_INT interrupt enable bit
func (r *RegisterIntenaType) SetTimeoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimeoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimeoutintenaMask)
	}
}

const (
	RegisterIntenaFieldAckerrintenaShift = 5
	RegisterIntenaFieldAckerrintenaMask  = 0x20
)

// GetAckerrintena RTC_I2C_ACK_ERR_INT interrupt enable bit
func (r *RegisterIntenaType) GetAckerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAckerrintenaMask) != 0
}

// SetAckerrintena RTC_I2C_ACK_ERR_INT interrupt enable bit
func (r *RegisterIntenaType) SetAckerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAckerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAckerrintenaMask)
	}
}

const (
	RegisterIntenaFieldRxdataintenaShift = 6
	RegisterIntenaFieldRxdataintenaMask  = 0x40
)

// GetRxdataintena RTC_I2C_RX_DATA_INT interrupt enable bit
func (r *RegisterIntenaType) GetRxdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxdataintenaMask) != 0
}

// SetRxdataintena RTC_I2C_RX_DATA_INT interrupt enable bit
func (r *RegisterIntenaType) SetRxdataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxdataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxdataintenaMask)
	}
}

const (
	RegisterIntenaFieldTxdataintenaShift = 7
	RegisterIntenaFieldTxdataintenaMask  = 0x80
)

// GetTxdataintena RTC_I2C_TX_DATA_INT interrupt enable bit
func (r *RegisterIntenaType) GetTxdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxdataintenaMask) != 0
}

// SetTxdataintena RTC_I2C_TX_DATA_INT interrupt enable bit
func (r *RegisterIntenaType) SetTxdataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxdataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxdataintenaMask)
	}
}

const (
	RegisterIntenaFieldDetectstartintenaShift = 8
	RegisterIntenaFieldDetectstartintenaMask  = 0x100
)

// GetDetectstartintena RTC_I2C_DETECT_START_INT interrupt enable bit
func (r *RegisterIntenaType) GetDetectstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDetectstartintenaMask) != 0
}

// SetDetectstartintena RTC_I2C_DETECT_START_INT interrupt enable bit
func (r *RegisterIntenaType) SetDetectstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDetectstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDetectstartintenaMask)
	}
}

// RegisterDataType RTC I2C read data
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

const (
	RegisterDataFieldRdataShift = 0
	RegisterDataFieldRdataMask  = 0xff
)

// GetRdata Data received
func (r *RegisterDataType) GetRdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldRdataMask) >> RegisterDataFieldRdataShift)
}

const (
	RegisterDataFieldSlavetxdataShift = 8
	RegisterDataFieldSlavetxdataMask  = 0xff00
)

// GetSlavetxdata The data sent by slave
func (r *RegisterDataType) GetSlavetxdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldSlavetxdataMask) >> RegisterDataFieldSlavetxdataShift)
}

// SetSlavetxdata The data sent by slave
func (r *RegisterDataType) SetSlavetxdata(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldSlavetxdataMask)|(uint32(value)<<RegisterDataFieldSlavetxdataShift))
}

const (
	RegisterDataFieldDoneShift = 31
	RegisterDataFieldDoneMask  = 0x80000000
)

// GetDone RTC I2C transmission is done.
func (r *RegisterDataType) GetDone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldDoneMask) != 0
}

// RegisterCmdType RTC I2C Command %s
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
	RegisterCmdFieldCommandShift = 0
	RegisterCmdFieldCommandMask  = 0x3fff
)

// GetCommand Content of command 0. For more information, please refer to the register I2C_COMD0_REG in Chapter I²C Controller
func (r *RegisterCmdType) GetCommand() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldCommandMask) >> RegisterCmdFieldCommandShift)
}

// SetCommand Content of command 0. For more information, please refer to the register I2C_COMD0_REG in Chapter I²C Controller
func (r *RegisterCmdType) SetCommand(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldCommandMask)|(uint32(value)<<RegisterCmdFieldCommandShift))
}

const (
	RegisterCmdFieldCommanddoneShift = 31
	RegisterCmdFieldCommanddoneMask  = 0x80000000
)

// GetCommanddone When command 0 is done, this bit changes to 1.
func (r *RegisterCmdType) GetCommanddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldCommanddoneMask) != 0
}

// RegisterDateType Version control register
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate Version control register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
