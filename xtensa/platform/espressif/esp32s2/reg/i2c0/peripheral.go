//go:build xtensa && lx7 && esp32s2

package i2c0

import (
	"unsafe"
	"volatile"
)

var (
	I2c0 = (*_i2c0)(unsafe.Pointer(uintptr(0x3f413000)))
	I2c1 = (*_i2c0)(unsafe.Pointer(uintptr(0x3f427000)))
)

type _i2c0 struct {
	Scllowperiod     RegisterScllowperiodType
	Ctr              RegisterCtrType
	Sr               RegisterSrType
	To               RegisterToType
	Slaveaddr        RegisterSlaveaddrType
	Fifost           RegisterFifostType
	Fifoconf         RegisterFifoconfType
	Data             RegisterDataType
	Intraw           RegisterIntrawType
	Intclr           RegisterIntclrType
	Intena           RegisterIntenaType
	Intstatus        RegisterIntstatusType
	Sdahold          RegisterSdaholdType
	Sdasample        RegisterSdasampleType
	Sclhighperiod    RegisterSclhighperiodType
	_                [4]byte
	Sclstarthold     RegisterSclstartholdType
	Sclrstartsetup   RegisterSclrstartsetupType
	Sclstophold      RegisterSclstopholdType
	Sclstopsetup     RegisterSclstopsetupType
	Sclfiltercfg     RegisterSclfiltercfgType
	Sdafiltercfg     RegisterSdafiltercfgType
	Comd             [16]RegisterComdType
	Sclsttimeout     RegisterSclsttimeoutType
	Sclmainsttimeout RegisterSclmainsttimeoutType
	Sclspconf        RegisterSclspconfType
	Sclstretchconf   RegisterSclstretchconfType
	_                [80]byte
	Date             RegisterDateType
}

// RegisterScllowperiodType Configures the low level width of the SCL clock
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
	RegisterScllowperiodFieldScllowperiodMask  = 0x3fff
)

// GetScllowperiod This register is used to configure for how long SCL remains low in master mode, in I2C module clock cycles.
func (r *RegisterScllowperiodType) GetScllowperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScllowperiodFieldScllowperiodMask) >> RegisterScllowperiodFieldScllowperiodShift)
}

// SetScllowperiod This register is used to configure for how long SCL remains low in master mode, in I2C module clock cycles.
func (r *RegisterScllowperiodType) SetScllowperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowperiodFieldScllowperiodMask)|(uint32(value)<<RegisterScllowperiodFieldScllowperiodShift))
}

// RegisterCtrType Transmission setting
type RegisterCtrType uint32

func (r *RegisterCtrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrFieldSdaforceoutShift = 0
	RegisterCtrFieldSdaforceoutMask  = 0x1
)

// GetSdaforceout 0: direct output. 1: open drain output.
func (r *RegisterCtrType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSdaforceoutMask) != 0
}

// SetSdaforceout 0: direct output. 1: open drain output.
func (r *RegisterCtrType) SetSdaforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldSdaforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldSdaforceoutMask)
	}
}

const (
	RegisterCtrFieldSclforceoutShift = 1
	RegisterCtrFieldSclforceoutMask  = 0x2
)

// GetSclforceout 0: direct output. 1: open drain output.
func (r *RegisterCtrType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSclforceoutMask) != 0
}

// SetSclforceout 0: direct output. 1: open drain output.
func (r *RegisterCtrType) SetSclforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldSclforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldSclforceoutMask)
	}
}

const (
	RegisterCtrFieldSamplescllevelShift = 2
	RegisterCtrFieldSamplescllevelMask  = 0x4
)

// GetSamplescllevel This register is used to select the sample mode. 1: sample SDA data on the SCL low level. 0: sample SDA data on the SCL high level.
func (r *RegisterCtrType) GetSamplescllevel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSamplescllevelMask) != 0
}

// SetSamplescllevel This register is used to select the sample mode. 1: sample SDA data on the SCL low level. 0: sample SDA data on the SCL high level.
func (r *RegisterCtrType) SetSamplescllevel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldSamplescllevelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldSamplescllevelMask)
	}
}

const (
	RegisterCtrFieldRxfullacklevelShift = 3
	RegisterCtrFieldRxfullacklevelMask  = 0x8
)

// GetRxfullacklevel This register is used to configure the ACK value that need to sent by master when the rx_fifo_cnt has reached the threshold.
func (r *RegisterCtrType) GetRxfullacklevel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxfullacklevelMask) != 0
}

// SetRxfullacklevel This register is used to configure the ACK value that need to sent by master when the rx_fifo_cnt has reached the threshold.
func (r *RegisterCtrType) SetRxfullacklevel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldRxfullacklevelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldRxfullacklevelMask)
	}
}

const (
	RegisterCtrFieldMsmodeShift = 4
	RegisterCtrFieldMsmodeMask  = 0x10
)

// GetMsmode Set this bit to configure the module as an I2C Master. Clear this bit to configure the module as an I2C Slave.
func (r *RegisterCtrType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldMsmodeMask) != 0
}

// SetMsmode Set this bit to configure the module as an I2C Master. Clear this bit to configure the module as an I2C Slave.
func (r *RegisterCtrType) SetMsmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldMsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldMsmodeMask)
	}
}

const (
	RegisterCtrFieldTransstartShift = 5
	RegisterCtrFieldTransstartMask  = 0x20
)

// GetTransstart Set this bit to start sending the data in TX FIFO.
func (r *RegisterCtrType) GetTransstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTransstartMask) != 0
}

// SetTransstart Set this bit to start sending the data in TX FIFO.
func (r *RegisterCtrType) SetTransstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldTransstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldTransstartMask)
	}
}

const (
	RegisterCtrFieldTxlsbfirstShift = 6
	RegisterCtrFieldTxlsbfirstMask  = 0x40
)

// GetTxlsbfirst This bit is used to control the sending mode for data needing to be sent. 1: send data from the least significant bit. 0: send data from the most significant bit.
func (r *RegisterCtrType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst This bit is used to control the sending mode for data needing to be sent. 1: send data from the least significant bit. 0: send data from the most significant bit.
func (r *RegisterCtrType) SetTxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldTxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldTxlsbfirstMask)
	}
}

const (
	RegisterCtrFieldRxlsbfirstShift = 7
	RegisterCtrFieldRxlsbfirstMask  = 0x80
)

// GetRxlsbfirst This bit is used to control the storage mode for received data. 1: receive data from the least significant bit. 0: receive data from the most significant bit.
func (r *RegisterCtrType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst This bit is used to control the storage mode for received data. 1: receive data from the least significant bit. 0: receive data from the most significant bit.
func (r *RegisterCtrType) SetRxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldRxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldRxlsbfirstMask)
	}
}

const (
	RegisterCtrFieldClkenShift = 8
	RegisterCtrFieldClkenMask  = 0x100
)

// GetClken Reserved.
func (r *RegisterCtrType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldClkenMask) != 0
}

// SetClken Reserved.
func (r *RegisterCtrType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldClkenMask)
	}
}

const (
	RegisterCtrFieldArbitrationenShift = 9
	RegisterCtrFieldArbitrationenMask  = 0x200
)

// GetArbitrationen This is the enable bit for I2C bus arbitration function.
func (r *RegisterCtrType) GetArbitrationen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldArbitrationenMask) != 0
}

// SetArbitrationen This is the enable bit for I2C bus arbitration function.
func (r *RegisterCtrType) SetArbitrationen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldArbitrationenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldArbitrationenMask)
	}
}

const (
	RegisterCtrFieldFsmrstShift = 10
	RegisterCtrFieldFsmrstMask  = 0x400
)

// GetFsmrst This register is used to reset the SCL_FSM.
func (r *RegisterCtrType) GetFsmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldFsmrstMask) != 0
}

// SetFsmrst This register is used to reset the SCL_FSM.
func (r *RegisterCtrType) SetFsmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldFsmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldFsmrstMask)
	}
}

const (
	RegisterCtrFieldRefalwaysonShift = 11
	RegisterCtrFieldRefalwaysonMask  = 0x800
)

// GetRefalwayson This register is used to control the REF_TICK.
func (r *RegisterCtrType) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRefalwaysonMask) != 0
}

// SetRefalwayson This register is used to control the REF_TICK.
func (r *RegisterCtrType) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldRefalwaysonMask)
	}
}

// RegisterSrType Describe I2C work status
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldResprecShift = 0
	RegisterSrFieldResprecMask  = 0x1
)

// GetResprec The received ACK value in master mode or slave mode. 0: ACK. 1: NACK.
func (r *RegisterSrType) GetResprec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldResprecMask) != 0
}

const (
	RegisterSrFieldSlaverwShift = 1
	RegisterSrFieldSlaverwMask  = 0x2
)

// GetSlaverw When in slave mode, 1: master reads from slave. 0: master writes to slave.
func (r *RegisterSrType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaverwMask) != 0
}

const (
	RegisterSrFieldTimeoutShift = 2
	RegisterSrFieldTimeoutMask  = 0x4
)

// GetTimeout When the I2C controller takes more than I2C_TIME_OUT clocks to receive a data bit, this field changes to 1.
func (r *RegisterSrType) GetTimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTimeoutMask) != 0
}

const (
	RegisterSrFieldArblostShift = 3
	RegisterSrFieldArblostMask  = 0x8
)

// GetArblost When the I2C controller loses control of SCL line, this register changes to 1.
func (r *RegisterSrType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldArblostMask) != 0
}

const (
	RegisterSrFieldBusbusyShift = 4
	RegisterSrFieldBusbusyMask  = 0x10
)

// GetBusbusy 1: the I2C bus is busy transferring data. 0: the I2C bus is in idle state.
func (r *RegisterSrType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBusbusyMask) != 0
}

const (
	RegisterSrFieldSlaveaddressedShift = 5
	RegisterSrFieldSlaveaddressedMask  = 0x20
)

// GetSlaveaddressed When configured as an I2C Slave, and the address sent by the master is equal to the address of the slave, then this bit will be of high level.
func (r *RegisterSrType) GetSlaveaddressed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaveaddressedMask) != 0
}

const (
	RegisterSrFieldBytetransShift = 6
	RegisterSrFieldBytetransMask  = 0x40
)

// GetBytetrans This field changes to 1 when one byte is transferred.
func (r *RegisterSrType) GetBytetrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBytetransMask) != 0
}

const (
	RegisterSrFieldRxfifocntShift = 8
	RegisterSrFieldRxfifocntMask  = 0x3f00
)

// GetRxfifocnt This field represents the amount of data needed to be sent.
func (r *RegisterSrType) GetRxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRxfifocntMask) >> RegisterSrFieldRxfifocntShift)
}

const (
	RegisterSrFieldStretchcauseShift = 14
	RegisterSrFieldStretchcauseMask  = 0xc000
)

// GetStretchcause The cause of stretching SCL low in slave mode. 0: stretching SCL low at the beginning of I2C read data state. 1: stretching SCL low when I2C TX FIFO is empty in slave mode. 2: stretching SCL low when I2C RX FIFO is full in slave mode.
func (r *RegisterSrType) GetStretchcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldStretchcauseMask) >> RegisterSrFieldStretchcauseShift)
}

const (
	RegisterSrFieldTxfifocntShift = 18
	RegisterSrFieldTxfifocntMask  = 0xfc0000
)

// GetTxfifocnt This field stores the amount of received data in RAM.
func (r *RegisterSrType) GetTxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTxfifocntMask) >> RegisterSrFieldTxfifocntShift)
}

const (
	RegisterSrFieldSclmainstatelastShift = 24
	RegisterSrFieldSclmainstatelastMask  = 0x7000000
)

// GetSclmainstatelast This field indicates the states of the I2C module state machine. 0: Idle. 1: Address shift. 2: ACK address. 3: RX data. 4: TX data. 5: Send ACK. 6: Wait ACK
func (r *RegisterSrType) GetSclmainstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclmainstatelastMask) >> RegisterSrFieldSclmainstatelastShift)
}

const (
	RegisterSrFieldSclstatelastShift = 28
	RegisterSrFieldSclstatelastMask  = 0x70000000
)

// GetSclstatelast This field indicates the states of the state machine used to produce SCL. 0: Idle. 1: Start. 2: Negative edge. 3: Low. 4: Positive edge. 5: High. 6: Stop
func (r *RegisterSrType) GetSclstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclstatelastMask) >> RegisterSrFieldSclstatelastShift)
}

// RegisterToType Setting time out control for receiving data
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
	RegisterToFieldTimeoutvalueShift = 0
	RegisterToFieldTimeoutvalueMask  = 0xffffff
)

// GetTimeoutvalue This register is used to configure the timeout for receiving a data bit in APB clock cycles.
func (r *RegisterToType) GetTimeoutvalue() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutvalueMask) >> RegisterToFieldTimeoutvalueShift)
}

// SetTimeoutvalue This register is used to configure the timeout for receiving a data bit in APB clock cycles.
func (r *RegisterToType) SetTimeoutvalue(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutvalueMask)|(uint32(value)<<RegisterToFieldTimeoutvalueShift))
}

const (
	RegisterToFieldTimeoutenShift = 24
	RegisterToFieldTimeoutenMask  = 0x1000000
)

// GetTimeouten This is the enable bit for time out control.
func (r *RegisterToType) GetTimeouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutenMask) != 0
}

// SetTimeouten This is the enable bit for time out control.
func (r *RegisterToType) SetTimeouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterToFieldTimeoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutenMask)
	}
}

// RegisterSlaveaddrType Local slave address setting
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

// GetSlaveaddr When configured as an I2C Slave, this field is used to configure the slave address.
func (r *RegisterSlaveaddrType) GetSlaveaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldSlaveaddrMask) >> RegisterSlaveaddrFieldSlaveaddrShift)
}

// SetSlaveaddr When configured as an I2C Slave, this field is used to configure the slave address.
func (r *RegisterSlaveaddrType) SetSlaveaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldSlaveaddrMask)|(uint32(value)<<RegisterSlaveaddrFieldSlaveaddrShift))
}

const (
	RegisterSlaveaddrFieldAddr10bitenShift = 31
	RegisterSlaveaddrFieldAddr10bitenMask  = 0x80000000
)

// GetAddr10biten This field is used to enable the slave 10-bit addressing mode in master mode.
func (r *RegisterSlaveaddrType) GetAddr10biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldAddr10bitenMask) != 0
}

// SetAddr10biten This field is used to enable the slave 10-bit addressing mode in master mode.
func (r *RegisterSlaveaddrType) SetAddr10biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrFieldAddr10bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldAddr10bitenMask)
	}
}

// RegisterFifostType FIFO status register
type RegisterFifostType uint32

func (r *RegisterFifostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifostFieldRxfifostartaddrShift = 0
	RegisterFifostFieldRxfifostartaddrMask  = 0x1f
)

// GetRxfifostartaddr This is the offset address of the last received data, as described in I2C_NONFIFO_RX_THRES.
func (r *RegisterFifostType) GetRxfifostartaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfifostartaddrMask) >> RegisterFifostFieldRxfifostartaddrShift)
}

const (
	RegisterFifostFieldRxfifoendaddrShift = 5
	RegisterFifostFieldRxfifoendaddrMask  = 0x3e0
)

// GetRxfifoendaddr This is the offset address of the last received data, as described in I2C_NONFIFO_RX_THRES. This value refreshes when an I2C_RXFIFO_UDF_INT or I2C_TRANS_COMPLETE_INT interrupt is generated.
func (r *RegisterFifostType) GetRxfifoendaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfifoendaddrMask) >> RegisterFifostFieldRxfifoendaddrShift)
}

const (
	RegisterFifostFieldTxfifostartaddrShift = 10
	RegisterFifostFieldTxfifostartaddrMask  = 0x7c00
)

// GetTxfifostartaddr This is the offset address of the first sent data, as described in I2C_NONFIFO_TX_THRES.
func (r *RegisterFifostType) GetTxfifostartaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfifostartaddrMask) >> RegisterFifostFieldTxfifostartaddrShift)
}

const (
	RegisterFifostFieldTxfifoendaddrShift = 15
	RegisterFifostFieldTxfifoendaddrMask  = 0xf8000
)

// GetTxfifoendaddr This is the offset address of the last sent data, as described in I2C_NONFIFO_TX_THRES. The value refreshes when an I2C_TXFIFO_OVF_INT or I2C_TRANS_COMPLETE_INT interrupt is generated.
func (r *RegisterFifostType) GetTxfifoendaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfifoendaddrMask) >> RegisterFifostFieldTxfifoendaddrShift)
}

const (
	RegisterFifostFieldRxupdateShift = 20
	RegisterFifostFieldRxupdateMask  = 0x100000
)

// SetRxupdate Write 0 or 1 to I2C_RX_UPDATE to update the value of I2C_RXFIFO_END_ADDR and I2C_RXFIFO_START_ADDR.
func (r *RegisterFifostType) SetRxupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifostFieldRxupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifostFieldRxupdateMask)
	}
}

const (
	RegisterFifostFieldTxupdateShift = 21
	RegisterFifostFieldTxupdateMask  = 0x200000
)

// SetTxupdate Write 0 or 1 to I2C_TX_UPDATE to update the value of I2C_TXFIFO_END_ADDR and I2C_TXFIFO_START_ADDR.
func (r *RegisterFifostType) SetTxupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifostFieldTxupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifostFieldTxupdateMask)
	}
}

const (
	RegisterFifostFieldSlaverwpointShift = 22
	RegisterFifostFieldSlaverwpointMask  = 0x3fc00000
)

// GetSlaverwpoint The received data in I2C slave mode.
func (r *RegisterFifostType) GetSlaverwpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldSlaverwpointMask) >> RegisterFifostFieldSlaverwpointShift)
}

// RegisterFifoconfType FIFO configuration register
type RegisterFifoconfType uint32

func (r *RegisterFifoconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifoconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifoconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifoconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifoconfFieldRxfifowmthrhdShift = 0
	RegisterFifoconfFieldRxfifowmthrhdMask  = 0x1f
)

// GetRxfifowmthrhd The water mark threshold of RX FIFO in non-FIFO mode. When I2C_FIFO_PRT_EN is 1 and RX FIFO counter is bigger than I2C_RXFIFO_WM_THRHD[4:0], I2C_RXFIFO_WM_INT_RAW bit will be valid.
func (r *RegisterFifoconfType) GetRxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifowmthrhdMask) >> RegisterFifoconfFieldRxfifowmthrhdShift)
}

// SetRxfifowmthrhd The water mark threshold of RX FIFO in non-FIFO mode. When I2C_FIFO_PRT_EN is 1 and RX FIFO counter is bigger than I2C_RXFIFO_WM_THRHD[4:0], I2C_RXFIFO_WM_INT_RAW bit will be valid.
func (r *RegisterFifoconfType) SetRxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldRxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldTxfifowmthrhdShift = 5
	RegisterFifoconfFieldTxfifowmthrhdMask  = 0x3e0
)

// GetTxfifowmthrhd The water mark threshold of TX FIFO in non-FIFO mode. When I2C_FIFO_PRT_EN is 1 and TX FIFO counter is smaller than I2C_TXFIFO_WM_THRHD[4:0], I2C_TXFIFO_WM_INT_RAW bit will be valid.
func (r *RegisterFifoconfType) GetTxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifowmthrhdMask) >> RegisterFifoconfFieldTxfifowmthrhdShift)
}

// SetTxfifowmthrhd The water mark threshold of TX FIFO in non-FIFO mode. When I2C_FIFO_PRT_EN is 1 and TX FIFO counter is smaller than I2C_TXFIFO_WM_THRHD[4:0], I2C_TXFIFO_WM_INT_RAW bit will be valid.
func (r *RegisterFifoconfType) SetTxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldTxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldNonfifoenShift = 10
	RegisterFifoconfFieldNonfifoenMask  = 0x400
)

// GetNonfifoen Set this bit to enable APB non-FIFO mode.
func (r *RegisterFifoconfType) GetNonfifoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifoenMask) != 0
}

// SetNonfifoen Set this bit to enable APB non-FIFO mode.
func (r *RegisterFifoconfType) SetNonfifoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldNonfifoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldNonfifoenMask)
	}
}

const (
	RegisterFifoconfFieldFifoaddrcfgenShift = 11
	RegisterFifoconfFieldFifoaddrcfgenMask  = 0x800
)

// GetFifoaddrcfgen When this bit is set to 1, the byte received after the I2C address byte represents the offset address in the I2C Slave RAM.
func (r *RegisterFifoconfType) GetFifoaddrcfgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoaddrcfgenMask) != 0
}

// SetFifoaddrcfgen When this bit is set to 1, the byte received after the I2C address byte represents the offset address in the I2C Slave RAM.
func (r *RegisterFifoconfType) SetFifoaddrcfgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldFifoaddrcfgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldFifoaddrcfgenMask)
	}
}

const (
	RegisterFifoconfFieldRxfiforstShift = 12
	RegisterFifoconfFieldRxfiforstMask  = 0x1000
)

// GetRxfiforst Set this bit to reset RX FIFO.
func (r *RegisterFifoconfType) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfiforstMask) != 0
}

// SetRxfiforst Set this bit to reset RX FIFO.
func (r *RegisterFifoconfType) SetRxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldRxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfiforstMask)
	}
}

const (
	RegisterFifoconfFieldTxfiforstShift = 13
	RegisterFifoconfFieldTxfiforstMask  = 0x2000
)

// GetTxfiforst Set this bit to reset TX FIFO.
func (r *RegisterFifoconfType) GetTxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfiforstMask) != 0
}

// SetTxfiforst Set this bit to reset TX FIFO.
func (r *RegisterFifoconfType) SetTxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldTxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfiforstMask)
	}
}

const (
	RegisterFifoconfFieldNonfiforxthresShift = 14
	RegisterFifoconfFieldNonfiforxthresMask  = 0xfc000
)

// GetNonfiforxthres When I2C receives more than I2C_NONFIFO_RX_THRES bytes of data, it will generate an I2C_RXFIFO_UDF_INT interrupt and update the current offset address of the received data.
func (r *RegisterFifoconfType) GetNonfiforxthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfiforxthresMask) >> RegisterFifoconfFieldNonfiforxthresShift)
}

// SetNonfiforxthres When I2C receives more than I2C_NONFIFO_RX_THRES bytes of data, it will generate an I2C_RXFIFO_UDF_INT interrupt and update the current offset address of the received data.
func (r *RegisterFifoconfType) SetNonfiforxthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldNonfiforxthresMask)|(uint32(value)<<RegisterFifoconfFieldNonfiforxthresShift))
}

const (
	RegisterFifoconfFieldNonfifotxthresShift = 20
	RegisterFifoconfFieldNonfifotxthresMask  = 0x3f00000
)

// GetNonfifotxthres When I2C sends more than I2C_NONFIFO_TX_THRES bytes of data, it will generate an I2C_TXFIFO_OVF_INT interrupt and update the current offset address of the sent data.
func (r *RegisterFifoconfType) GetNonfifotxthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifotxthresMask) >> RegisterFifoconfFieldNonfifotxthresShift)
}

// SetNonfifotxthres When I2C sends more than I2C_NONFIFO_TX_THRES bytes of data, it will generate an I2C_TXFIFO_OVF_INT interrupt and update the current offset address of the sent data.
func (r *RegisterFifoconfType) SetNonfifotxthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldNonfifotxthresMask)|(uint32(value)<<RegisterFifoconfFieldNonfifotxthresShift))
}

const (
	RegisterFifoconfFieldFifoprtenShift = 26
	RegisterFifoconfFieldFifoprtenMask  = 0x4000000
)

// GetFifoprten The control enable bit of FIFO pointer in non-FIFO mode. This bit controls the valid bits and the interrupts of TX/RX FIFO overflow, underflow, full and empty.
func (r *RegisterFifoconfType) GetFifoprten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoprtenMask) != 0
}

// SetFifoprten The control enable bit of FIFO pointer in non-FIFO mode. This bit controls the valid bits and the interrupts of TX/RX FIFO overflow, underflow, full and empty.
func (r *RegisterFifoconfType) SetFifoprten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldFifoprtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldFifoprtenMask)
	}
}

// RegisterDataType RX FIFO read data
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
	RegisterDataFieldFifordataShift = 0
	RegisterDataFieldFifordataMask  = 0xff
)

// GetFifordata The value of RX FIFO read data.
func (r *RegisterDataType) GetFifordata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldFifordataMask) >> RegisterDataFieldFifordataShift)
}

// SetFifordata The value of RX FIFO read data.
func (r *RegisterDataType) SetFifordata(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldFifordataMask)|(uint32(value)<<RegisterDataFieldFifordataShift))
}

// RegisterIntrawType Raw interrupt status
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
	RegisterIntrawFieldRxfifowmintrawShift = 0
	RegisterIntrawFieldRxfifowmintrawMask  = 0x1
)

// GetRxfifowmintraw The raw interrupt bit for I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntrawType) GetRxfifowmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifowmintrawMask) != 0
}

const (
	RegisterIntrawFieldTxfifowmintrawShift = 1
	RegisterIntrawFieldTxfifowmintrawMask  = 0x2
)

// GetTxfifowmintraw The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntrawType) GetTxfifowmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifowmintrawMask) != 0
}

const (
	RegisterIntrawFieldRxfifoovfintrawShift = 2
	RegisterIntrawFieldRxfifoovfintrawMask  = 0x4
)

// GetRxfifoovfintraw The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntrawType) GetRxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoovfintrawMask) != 0
}

const (
	RegisterIntrawFieldEnddetectintrawShift = 3
	RegisterIntrawFieldEnddetectintrawMask  = 0x8
)

// GetEnddetectintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntrawType) GetEnddetectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldEnddetectintrawMask) != 0
}

const (
	RegisterIntrawFieldBytetransdoneintrawShift = 4
	RegisterIntrawFieldBytetransdoneintrawMask  = 0x10
)

// GetBytetransdoneintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntrawType) GetBytetransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBytetransdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 5
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x20
)

// GetArbitrationlostintraw The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

const (
	RegisterIntrawFieldMsttxfifoudfintrawShift = 6
	RegisterIntrawFieldMsttxfifoudfintrawMask  = 0x40
)

// GetMsttxfifoudfintraw The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntrawType) GetMsttxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMsttxfifoudfintrawMask) != 0
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 7
	RegisterIntrawFieldTranscompleteintrawMask  = 0x80
)

// GetTranscompleteintraw The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 8
	RegisterIntrawFieldTimeoutintrawMask  = 0x100
)

// GetTimeoutintraw The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

const (
	RegisterIntrawFieldTransstartintrawShift = 9
	RegisterIntrawFieldTransstartintrawMask  = 0x200
)

// GetTransstartintraw The raw interrupt bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntrawType) GetTransstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTransstartintrawMask) != 0
}

const (
	RegisterIntrawFieldNackintrawShift = 10
	RegisterIntrawFieldNackintrawMask  = 0x400
)

// GetNackintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntrawType) GetNackintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldNackintrawMask) != 0
}

const (
	RegisterIntrawFieldTxfifoovfintrawShift = 11
	RegisterIntrawFieldTxfifoovfintrawMask  = 0x800
)

// GetTxfifoovfintraw The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntrawType) GetTxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifoovfintrawMask) != 0
}

const (
	RegisterIntrawFieldRxfifoudfintrawShift = 12
	RegisterIntrawFieldRxfifoudfintrawMask  = 0x1000
)

// GetRxfifoudfintraw The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntrawType) GetRxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoudfintrawMask) != 0
}

const (
	RegisterIntrawFieldSclsttointrawShift = 13
	RegisterIntrawFieldSclsttointrawMask  = 0x2000
)

// GetSclsttointraw The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntrawType) GetSclsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclsttointrawMask) != 0
}

const (
	RegisterIntrawFieldSclmainsttointrawShift = 14
	RegisterIntrawFieldSclmainsttointrawMask  = 0x4000
)

// GetSclmainsttointraw The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntrawType) GetSclmainsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclmainsttointrawMask) != 0
}

const (
	RegisterIntrawFieldDetstartintrawShift = 15
	RegisterIntrawFieldDetstartintrawMask  = 0x8000
)

// GetDetstartintraw The raw interrupt bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntrawType) GetDetstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDetstartintrawMask) != 0
}

const (
	RegisterIntrawFieldSlavestretchintrawShift = 16
	RegisterIntrawFieldSlavestretchintrawMask  = 0x10000
)

// GetSlavestretchintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntrawType) GetSlavestretchintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavestretchintrawMask) != 0
}

// RegisterIntclrType Interrupt clear bits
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
	RegisterIntclrFieldRxfifowmintclrShift = 0
	RegisterIntclrFieldRxfifowmintclrMask  = 0x1
)

// SetRxfifowmintclr Set this bit to clear I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntclrType) SetRxfifowmintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifowmintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifowmintclrMask)
	}
}

const (
	RegisterIntclrFieldTxfifowmintclrShift = 1
	RegisterIntclrFieldTxfifowmintclrMask  = 0x2
)

// SetTxfifowmintclr Set this bit to clear I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntclrType) SetTxfifowmintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxfifowmintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxfifowmintclrMask)
	}
}

const (
	RegisterIntclrFieldRxfifoovfintclrShift = 2
	RegisterIntclrFieldRxfifoovfintclrMask  = 0x4
)

// SetRxfifoovfintclr Set this bit to clear I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntclrType) SetRxfifoovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifoovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifoovfintclrMask)
	}
}

const (
	RegisterIntclrFieldEnddetectintclrShift = 3
	RegisterIntclrFieldEnddetectintclrMask  = 0x8
)

// SetEnddetectintclr Set this bit to clear the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntclrType) SetEnddetectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldEnddetectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldEnddetectintclrMask)
	}
}

const (
	RegisterIntclrFieldBytetransdoneintclrShift = 4
	RegisterIntclrFieldBytetransdoneintclrMask  = 0x10
)

// SetBytetransdoneintclr Set this bit to clear the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntclrType) SetBytetransdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldBytetransdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldBytetransdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 5
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x20
)

// SetArbitrationlostintclr Set this bit to clear the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntclrType) SetArbitrationlostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldArbitrationlostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldArbitrationlostintclrMask)
	}
}

const (
	RegisterIntclrFieldMsttxfifoudfintclrShift = 6
	RegisterIntclrFieldMsttxfifoudfintclrMask  = 0x40
)

// SetMsttxfifoudfintclr Set this bit to clear I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntclrType) SetMsttxfifoudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldMsttxfifoudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldMsttxfifoudfintclrMask)
	}
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 7
	RegisterIntclrFieldTranscompleteintclrMask  = 0x80
)

// SetTranscompleteintclr Set this bit to clear the I2C_TRANS_COMPLETE_INT interrupt.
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

// SetTimeoutintclr Set this bit to clear the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntclrType) SetTimeoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimeoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimeoutintclrMask)
	}
}

const (
	RegisterIntclrFieldTransstartintclrShift = 9
	RegisterIntclrFieldTransstartintclrMask  = 0x200
)

// SetTransstartintclr Set this bit to clear the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntclrType) SetTransstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTransstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTransstartintclrMask)
	}
}

const (
	RegisterIntclrFieldNackintclrShift = 10
	RegisterIntclrFieldNackintclrMask  = 0x400
)

// SetNackintclr Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntclrType) SetNackintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldNackintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldNackintclrMask)
	}
}

const (
	RegisterIntclrFieldTxfifoovfintclrShift = 11
	RegisterIntclrFieldTxfifoovfintclrMask  = 0x800
)

// SetTxfifoovfintclr Set this bit to clear I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntclrType) SetTxfifoovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxfifoovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxfifoovfintclrMask)
	}
}

const (
	RegisterIntclrFieldRxfifoudfintclrShift = 12
	RegisterIntclrFieldRxfifoudfintclrMask  = 0x1000
)

// SetRxfifoudfintclr Set this bit to clear I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntclrType) SetRxfifoudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifoudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifoudfintclrMask)
	}
}

const (
	RegisterIntclrFieldSclsttointclrShift = 13
	RegisterIntclrFieldSclsttointclrMask  = 0x2000
)

// SetSclsttointclr Set this bit to clear I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntclrType) SetSclsttointclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSclsttointclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSclsttointclrMask)
	}
}

const (
	RegisterIntclrFieldSclmainsttointclrShift = 14
	RegisterIntclrFieldSclmainsttointclrMask  = 0x4000
)

// SetSclmainsttointclr Set this bit to clear I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntclrType) SetSclmainsttointclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSclmainsttointclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSclmainsttointclrMask)
	}
}

const (
	RegisterIntclrFieldDetstartintclrShift = 15
	RegisterIntclrFieldDetstartintclrMask  = 0x8000
)

// SetDetstartintclr Set this bit to clear I2C_DET_START_INT interrupt.
func (r *RegisterIntclrType) SetDetstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDetstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDetstartintclrMask)
	}
}

const (
	RegisterIntclrFieldSlavestretchintclrShift = 16
	RegisterIntclrFieldSlavestretchintclrMask  = 0x10000
)

// SetSlavestretchintclr Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntclrType) SetSlavestretchintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlavestretchintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlavestretchintclrMask)
	}
}

// RegisterIntenaType Interrupt enable bits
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
	RegisterIntenaFieldRxfifowmintenaShift = 0
	RegisterIntenaFieldRxfifowmintenaMask  = 0x1
)

// GetRxfifowmintena The raw interrupt bit for I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) GetRxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifowmintenaMask) != 0
}

// SetRxfifowmintena The raw interrupt bit for I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) SetRxfifowmintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifowmintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifowmintenaMask)
	}
}

const (
	RegisterIntenaFieldTxfifowmintenaShift = 1
	RegisterIntenaFieldTxfifowmintenaMask  = 0x2
)

// GetTxfifowmintena The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) GetTxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifowmintenaMask) != 0
}

// SetTxfifowmintena The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) SetTxfifowmintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxfifowmintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxfifowmintenaMask)
	}
}

const (
	RegisterIntenaFieldRxfifoovfintenaShift = 2
	RegisterIntenaFieldRxfifoovfintenaMask  = 0x4
)

// GetRxfifoovfintena The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) GetRxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoovfintenaMask) != 0
}

// SetRxfifoovfintena The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) SetRxfifoovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifoovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifoovfintenaMask)
	}
}

const (
	RegisterIntenaFieldEnddetectintenaShift = 3
	RegisterIntenaFieldEnddetectintenaMask  = 0x8
)

// GetEnddetectintena The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) GetEnddetectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldEnddetectintenaMask) != 0
}

// SetEnddetectintena The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) SetEnddetectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldEnddetectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldEnddetectintenaMask)
	}
}

const (
	RegisterIntenaFieldBytetransdoneintenaShift = 4
	RegisterIntenaFieldBytetransdoneintenaMask  = 0x10
)

// GetBytetransdoneintena The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) GetBytetransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBytetransdoneintenaMask) != 0
}

// SetBytetransdoneintena The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) SetBytetransdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldBytetransdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldBytetransdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldArbitrationlostintenaShift = 5
	RegisterIntenaFieldArbitrationlostintenaMask  = 0x20
)

// GetArbitrationlostintena The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntenaType) SetArbitrationlostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldArbitrationlostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldArbitrationlostintenaMask)
	}
}

const (
	RegisterIntenaFieldMsttxfifoudfintenaShift = 6
	RegisterIntenaFieldMsttxfifoudfintenaMask  = 0x40
)

// GetMsttxfifoudfintena The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) GetMsttxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMsttxfifoudfintenaMask) != 0
}

// SetMsttxfifoudfintena The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) SetMsttxfifoudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldMsttxfifoudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldMsttxfifoudfintenaMask)
	}
}

const (
	RegisterIntenaFieldTranscompleteintenaShift = 7
	RegisterIntenaFieldTranscompleteintenaMask  = 0x80
)

// GetTranscompleteintena The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) SetTranscompleteintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTranscompleteintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTranscompleteintenaMask)
	}
}

const (
	RegisterIntenaFieldTimeoutintenaShift = 8
	RegisterIntenaFieldTimeoutintenaMask  = 0x100
)

// GetTimeoutintena The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntenaType) SetTimeoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimeoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimeoutintenaMask)
	}
}

const (
	RegisterIntenaFieldTransstartintenaShift = 9
	RegisterIntenaFieldTransstartintenaMask  = 0x200
)

// GetTransstartintena The raw interrupt bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntenaType) GetTransstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTransstartintenaMask) != 0
}

// SetTransstartintena The raw interrupt bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntenaType) SetTransstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTransstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTransstartintenaMask)
	}
}

const (
	RegisterIntenaFieldNackintenaShift = 10
	RegisterIntenaFieldNackintenaMask  = 0x400
)

// GetNackintena The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) GetNackintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldNackintenaMask) != 0
}

// SetNackintena The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) SetNackintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldNackintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldNackintenaMask)
	}
}

const (
	RegisterIntenaFieldTxfifoovfintenaShift = 11
	RegisterIntenaFieldTxfifoovfintenaMask  = 0x800
)

// GetTxfifoovfintena The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifoovfintenaMask) != 0
}

// SetTxfifoovfintena The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) SetTxfifoovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxfifoovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxfifoovfintenaMask)
	}
}

const (
	RegisterIntenaFieldRxfifoudfintenaShift = 12
	RegisterIntenaFieldRxfifoudfintenaMask  = 0x1000
)

// GetRxfifoudfintena The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntenaType) GetRxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoudfintenaMask) != 0
}

// SetRxfifoudfintena The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntenaType) SetRxfifoudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifoudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifoudfintenaMask)
	}
}

const (
	RegisterIntenaFieldSclsttointenaShift = 13
	RegisterIntenaFieldSclsttointenaMask  = 0x2000
)

// GetSclsttointena The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntenaType) GetSclsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclsttointenaMask) != 0
}

// SetSclsttointena The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntenaType) SetSclsttointena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSclsttointenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSclsttointenaMask)
	}
}

const (
	RegisterIntenaFieldSclmainsttointenaShift = 14
	RegisterIntenaFieldSclmainsttointenaMask  = 0x4000
)

// GetSclmainsttointena The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntenaType) GetSclmainsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclmainsttointenaMask) != 0
}

// SetSclmainsttointena The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntenaType) SetSclmainsttointena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSclmainsttointenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSclmainsttointenaMask)
	}
}

const (
	RegisterIntenaFieldDetstartintenaShift = 15
	RegisterIntenaFieldDetstartintenaMask  = 0x8000
)

// GetDetstartintena The raw interrupt bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntenaType) GetDetstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDetstartintenaMask) != 0
}

// SetDetstartintena The raw interrupt bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntenaType) SetDetstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDetstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDetstartintenaMask)
	}
}

const (
	RegisterIntenaFieldSlavestretchintenaShift = 16
	RegisterIntenaFieldSlavestretchintenaMask  = 0x10000
)

// GetSlavestretchintena The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) GetSlavestretchintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavestretchintenaMask) != 0
}

// SetSlavestretchintena The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) SetSlavestretchintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlavestretchintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlavestretchintenaMask)
	}
}

// RegisterIntstatusType Status of captured I2C communication events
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
	RegisterIntstatusFieldRxfifowmintstShift = 0
	RegisterIntstatusFieldRxfifowmintstMask  = 0x1
)

// GetRxfifowmintst The masked interrupt status bit for I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntstatusType) GetRxfifowmintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifowmintstMask) != 0
}

const (
	RegisterIntstatusFieldTxfifowmintstShift = 1
	RegisterIntstatusFieldTxfifowmintstMask  = 0x2
)

// GetTxfifowmintst The masked interrupt status bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntstatusType) GetTxfifowmintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxfifowmintstMask) != 0
}

const (
	RegisterIntstatusFieldRxfifoovfintstShift = 2
	RegisterIntstatusFieldRxfifoovfintstMask  = 0x4
)

// GetRxfifoovfintst The masked interrupt status bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntstatusType) GetRxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifoovfintstMask) != 0
}

const (
	RegisterIntstatusFieldEnddetectintstShift = 3
	RegisterIntstatusFieldEnddetectintstMask  = 0x8
)

// GetEnddetectintst The masked interrupt status bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntstatusType) GetEnddetectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldEnddetectintstMask) != 0
}

const (
	RegisterIntstatusFieldBytetransdoneintstShift = 4
	RegisterIntstatusFieldBytetransdoneintstMask  = 0x10
)

// GetBytetransdoneintst The masked interrupt status bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntstatusType) GetBytetransdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldBytetransdoneintstMask) != 0
}

const (
	RegisterIntstatusFieldArbitrationlostintstShift = 5
	RegisterIntstatusFieldArbitrationlostintstMask  = 0x20
)

// GetArbitrationlostintst The masked interrupt status bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntstatusType) GetArbitrationlostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldArbitrationlostintstMask) != 0
}

const (
	RegisterIntstatusFieldMsttxfifoudfintstShift = 6
	RegisterIntstatusFieldMsttxfifoudfintstMask  = 0x40
)

// GetMsttxfifoudfintst The masked interrupt status bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntstatusType) GetMsttxfifoudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldMsttxfifoudfintstMask) != 0
}

const (
	RegisterIntstatusFieldTranscompleteintstShift = 7
	RegisterIntstatusFieldTranscompleteintstMask  = 0x80
)

// GetTranscompleteintst The masked interrupt status bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntstatusType) GetTranscompleteintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTranscompleteintstMask) != 0
}

const (
	RegisterIntstatusFieldTimeoutintstShift = 8
	RegisterIntstatusFieldTimeoutintstMask  = 0x100
)

// GetTimeoutintst The masked interrupt status bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntstatusType) GetTimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTimeoutintstMask) != 0
}

const (
	RegisterIntstatusFieldTransstartintstShift = 9
	RegisterIntstatusFieldTransstartintstMask  = 0x200
)

// GetTransstartintst The masked interrupt status bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntstatusType) GetTransstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTransstartintstMask) != 0
}

const (
	RegisterIntstatusFieldNackintstShift = 10
	RegisterIntstatusFieldNackintstMask  = 0x400
)

// GetNackintst The masked interrupt status bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntstatusType) GetNackintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldNackintstMask) != 0
}

const (
	RegisterIntstatusFieldTxfifoovfintstShift = 11
	RegisterIntstatusFieldTxfifoovfintstMask  = 0x800
)

// GetTxfifoovfintst The masked interrupt status bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntstatusType) GetTxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxfifoovfintstMask) != 0
}

const (
	RegisterIntstatusFieldRxfifoudfintstShift = 12
	RegisterIntstatusFieldRxfifoudfintstMask  = 0x1000
)

// GetRxfifoudfintst The masked interrupt status bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntstatusType) GetRxfifoudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifoudfintstMask) != 0
}

const (
	RegisterIntstatusFieldSclsttointstShift = 13
	RegisterIntstatusFieldSclsttointstMask  = 0x2000
)

// GetSclsttointst The masked interrupt status bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntstatusType) GetSclsttointst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSclsttointstMask) != 0
}

const (
	RegisterIntstatusFieldSclmainsttointstShift = 14
	RegisterIntstatusFieldSclmainsttointstMask  = 0x4000
)

// GetSclmainsttointst The masked interrupt status bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntstatusType) GetSclmainsttointst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSclmainsttointstMask) != 0
}

const (
	RegisterIntstatusFieldDetstartintstShift = 15
	RegisterIntstatusFieldDetstartintstMask  = 0x8000
)

// GetDetstartintst The masked interrupt status bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntstatusType) GetDetstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDetstartintstMask) != 0
}

const (
	RegisterIntstatusFieldSlavestretchintstShift = 16
	RegisterIntstatusFieldSlavestretchintstMask  = 0x10000
)

// GetSlavestretchintst The masked interrupt status bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntstatusType) GetSlavestretchintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSlavestretchintstMask) != 0
}

// RegisterSdaholdType Configures the hold time after a negative SCL edge
type RegisterSdaholdType uint32

func (r *RegisterSdaholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdaholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdaholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdaholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdaholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdaholdFieldTimeShift = 0
	RegisterSdaholdFieldTimeMask  = 0x3ff
)

// GetTime This register is used to configure the interval between changing the SDA output level and the falling edge of SCL, in I2C module clock cycles.
func (r *RegisterSdaholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdaholdFieldTimeMask) >> RegisterSdaholdFieldTimeShift)
}

// SetTime This register is used to configure the interval between changing the SDA output level and the falling edge of SCL, in I2C module clock cycles.
func (r *RegisterSdaholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdaholdFieldTimeMask)|(uint32(value)<<RegisterSdaholdFieldTimeShift))
}

// RegisterSdasampleType Configures the sample time after a positive SCL edge
type RegisterSdasampleType uint32

func (r *RegisterSdasampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdasampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdasampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdasampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdasampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdasampleFieldTimeShift = 0
	RegisterSdasampleFieldTimeMask  = 0x3ff
)

// GetTime This register is used to configure the interval between the rising edge of SCL and the level sampling time of SDA, in I2C module clock cycles.
func (r *RegisterSdasampleType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdasampleFieldTimeMask) >> RegisterSdasampleFieldTimeShift)
}

// SetTime This register is used to configure the interval between the rising edge of SCL and the level sampling time of SDA, in I2C module clock cycles.
func (r *RegisterSdasampleType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdasampleFieldTimeMask)|(uint32(value)<<RegisterSdasampleFieldTimeShift))
}

// RegisterSclhighperiodType Configures the high level width of the SCL clock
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
	RegisterSclhighperiodFieldSclhighperiodMask  = 0x3fff
)

// GetSclhighperiod This register is used to configure for how long SCL remains high in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) GetSclhighperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclhighperiodMask) >> RegisterSclhighperiodFieldSclhighperiodShift)
}

// SetSclhighperiod This register is used to configure for how long SCL remains high in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) SetSclhighperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclhighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclhighperiodShift))
}

const (
	RegisterSclhighperiodFieldSclwaithighperiodShift = 14
	RegisterSclhighperiodFieldSclwaithighperiodMask  = 0xfffc000
)

// GetSclwaithighperiod This register is used to configure for the SCL_FSM's waiting period for SCL to go high in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) GetSclwaithighperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclwaithighperiodMask) >> RegisterSclhighperiodFieldSclwaithighperiodShift)
}

// SetSclwaithighperiod This register is used to configure for the SCL_FSM's waiting period for SCL to go high in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) SetSclwaithighperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclwaithighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclwaithighperiodShift))
}

// RegisterSclstartholdType Configures the interval between pulling SDA low and pulling SCL low when the master generates a START condition
type RegisterSclstartholdType uint32

func (r *RegisterSclstartholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstartholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstartholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstartholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstartholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstartholdFieldTimeShift = 0
	RegisterSclstartholdFieldTimeMask  = 0x3ff
)

// GetTime This register is used to configure interval between pulling SDA low and pulling SCL low when the master generates a START condition, in I2C module clock cycles.
func (r *RegisterSclstartholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartholdFieldTimeMask) >> RegisterSclstartholdFieldTimeShift)
}

// SetTime This register is used to configure interval between pulling SDA low and pulling SCL low when the master generates a START condition, in I2C module clock cycles.
func (r *RegisterSclstartholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartholdFieldTimeMask)|(uint32(value)<<RegisterSclstartholdFieldTimeShift))
}

// RegisterSclrstartsetupType Configures the interval between the positive edge of SCL and the negative edge of SDA
type RegisterSclrstartsetupType uint32

func (r *RegisterSclrstartsetupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclrstartsetupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclrstartsetupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclrstartsetupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclrstartsetupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclrstartsetupFieldTimeShift = 0
	RegisterSclrstartsetupFieldTimeMask  = 0x3ff
)

// GetTime This register is used to configure the interval between the positive edge of SCL and the negative edge of SDA for a RESTART condition, in I2C module clock cycles.
func (r *RegisterSclrstartsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclrstartsetupFieldTimeMask) >> RegisterSclrstartsetupFieldTimeShift)
}

// SetTime This register is used to configure the interval between the positive edge of SCL and the negative edge of SDA for a RESTART condition, in I2C module clock cycles.
func (r *RegisterSclrstartsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclrstartsetupFieldTimeMask)|(uint32(value)<<RegisterSclrstartsetupFieldTimeShift))
}

// RegisterSclstopholdType Configures the delay after the SCL clock edge for a stop condition
type RegisterSclstopholdType uint32

func (r *RegisterSclstopholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstopholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstopholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstopholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstopholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstopholdFieldTimeShift = 0
	RegisterSclstopholdFieldTimeMask  = 0x3fff
)

// GetTime This register is used to configure the delay after the STOP condition, in I2C module clock cycles.
func (r *RegisterSclstopholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopholdFieldTimeMask) >> RegisterSclstopholdFieldTimeShift)
}

// SetTime This register is used to configure the delay after the STOP condition, in I2C module clock cycles.
func (r *RegisterSclstopholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopholdFieldTimeMask)|(uint32(value)<<RegisterSclstopholdFieldTimeShift))
}

// RegisterSclstopsetupType Configures the delay between the SDA and SCL positive edge for a stop condition
type RegisterSclstopsetupType uint32

func (r *RegisterSclstopsetupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstopsetupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstopsetupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstopsetupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstopsetupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstopsetupFieldTimeShift = 0
	RegisterSclstopsetupFieldTimeMask  = 0x3ff
)

// GetTime This register is used to configure the time between the positive edge of SCL and the positive edge of SDA, in I2C module clock cycles.
func (r *RegisterSclstopsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopsetupFieldTimeMask) >> RegisterSclstopsetupFieldTimeShift)
}

// SetTime This register is used to configure the time between the positive edge of SCL and the positive edge of SDA, in I2C module clock cycles.
func (r *RegisterSclstopsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopsetupFieldTimeMask)|(uint32(value)<<RegisterSclstopsetupFieldTimeShift))
}

// RegisterSclfiltercfgType SCL filter configuration register
type RegisterSclfiltercfgType uint32

func (r *RegisterSclfiltercfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclfiltercfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclfiltercfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclfiltercfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclfiltercfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclfiltercfgFieldSclfilterthresShift = 0
	RegisterSclfiltercfgFieldSclfilterthresMask  = 0xf
)

// GetSclfilterthres When a pulse on the SCL input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterSclfiltercfgType) GetSclfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclfiltercfgFieldSclfilterthresMask) >> RegisterSclfiltercfgFieldSclfilterthresShift)
}

// SetSclfilterthres When a pulse on the SCL input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterSclfiltercfgType) SetSclfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclfiltercfgFieldSclfilterthresMask)|(uint32(value)<<RegisterSclfiltercfgFieldSclfilterthresShift))
}

const (
	RegisterSclfiltercfgFieldSclfilterenShift = 4
	RegisterSclfiltercfgFieldSclfilterenMask  = 0x10
)

// GetSclfilteren This is the filter enable bit for SCL.
func (r *RegisterSclfiltercfgType) GetSclfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclfiltercfgFieldSclfilterenMask) != 0
}

// SetSclfilteren This is the filter enable bit for SCL.
func (r *RegisterSclfiltercfgType) SetSclfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclfiltercfgFieldSclfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclfiltercfgFieldSclfilterenMask)
	}
}

// RegisterSdafiltercfgType SDA filter configuration register
type RegisterSdafiltercfgType uint32

func (r *RegisterSdafiltercfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdafiltercfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdafiltercfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdafiltercfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdafiltercfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdafiltercfgFieldSdafilterthresShift = 0
	RegisterSdafiltercfgFieldSdafilterthresMask  = 0xf
)

// GetSdafilterthres When a pulse on the SDA input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterSdafiltercfgType) GetSdafilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdafiltercfgFieldSdafilterthresMask) >> RegisterSdafiltercfgFieldSdafilterthresShift)
}

// SetSdafilterthres When a pulse on the SDA input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterSdafiltercfgType) SetSdafilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdafiltercfgFieldSdafilterthresMask)|(uint32(value)<<RegisterSdafiltercfgFieldSdafilterthresShift))
}

const (
	RegisterSdafiltercfgFieldSdafilterenShift = 4
	RegisterSdafiltercfgFieldSdafilterenMask  = 0x10
)

// GetSdafilteren This is the filter enable bit for SDA.
func (r *RegisterSdafiltercfgType) GetSdafilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdafiltercfgFieldSdafilterenMask) != 0
}

// SetSdafilteren This is the filter enable bit for SDA.
func (r *RegisterSdafiltercfgType) SetSdafilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdafiltercfgFieldSdafilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdafiltercfgFieldSdafilterenMask)
	}
}

// RegisterComdType I2C command register %s
type RegisterComdType uint32

func (r *RegisterComdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterComdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterComdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterComdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterComdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterComdFieldCommandShift = 0
	RegisterComdFieldCommandMask  = 0x3fff
)

// GetCommand This is the content of command 0. It consists of three parts: op_code is the command, 0: RSTART. 1: WRITE. 2: READ. 3: STOP. 4: END. byte_num represents the number of bytes that need to be sent or received. ack_check_en, ack_exp and ack are used to control the ACK bit. See I2C cmd structure for more information.
func (r *RegisterComdType) GetCommand() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommandMask) >> RegisterComdFieldCommandShift)
}

// SetCommand This is the content of command 0. It consists of three parts: op_code is the command, 0: RSTART. 1: WRITE. 2: READ. 3: STOP. 4: END. byte_num represents the number of bytes that need to be sent or received. ack_check_en, ack_exp and ack are used to control the ACK bit. See I2C cmd structure for more information.
func (r *RegisterComdType) SetCommand(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommandMask)|(uint32(value)<<RegisterComdFieldCommandShift))
}

const (
	RegisterComdFieldCommanddoneShift = 31
	RegisterComdFieldCommanddoneMask  = 0x80000000
)

// GetCommanddone When command 0 is done in I2C Master mode, this bit changes to high level.
func (r *RegisterComdType) GetCommanddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommanddoneMask) != 0
}

// SetCommanddone When command 0 is done in I2C Master mode, this bit changes to high level.
func (r *RegisterComdType) SetCommanddone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterComdFieldCommanddoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommanddoneMask)
	}
}

// RegisterSclsttimeoutType SCL status time out register
type RegisterSclsttimeoutType uint32

func (r *RegisterSclsttimeoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclsttimeoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclsttimeoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclsttimeoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclsttimeoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclsttimeoutFieldSclsttoShift = 0
	RegisterSclsttimeoutFieldSclsttoMask  = 0xffffff
)

// GetSclstto The threshold value of SCL_FSM state unchanged period.
func (r *RegisterSclsttimeoutType) GetSclstto() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclsttimeoutFieldSclsttoMask) >> RegisterSclsttimeoutFieldSclsttoShift)
}

// SetSclstto The threshold value of SCL_FSM state unchanged period.
func (r *RegisterSclsttimeoutType) SetSclstto(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclsttimeoutFieldSclsttoMask)|(uint32(value)<<RegisterSclsttimeoutFieldSclsttoShift))
}

// RegisterSclmainsttimeoutType SCL main status time out register
type RegisterSclmainsttimeoutType uint32

func (r *RegisterSclmainsttimeoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclmainsttimeoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclmainsttimeoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclmainsttimeoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclmainsttimeoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclmainsttimeoutFieldSclmainsttoShift = 0
	RegisterSclmainsttimeoutFieldSclmainsttoMask  = 0xffffff
)

// GetSclmainstto The threshold value of SCL_MAIN_FSM state unchanged period.
func (r *RegisterSclmainsttimeoutType) GetSclmainstto() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclmainsttimeoutFieldSclmainsttoMask) >> RegisterSclmainsttimeoutFieldSclmainsttoShift)
}

// SetSclmainstto The threshold value of SCL_MAIN_FSM state unchanged period.
func (r *RegisterSclmainsttimeoutType) SetSclmainstto(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclmainsttimeoutFieldSclmainsttoMask)|(uint32(value)<<RegisterSclmainsttimeoutFieldSclmainsttoShift))
}

// RegisterSclspconfType Power configuration register
type RegisterSclspconfType uint32

func (r *RegisterSclspconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclspconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclspconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclspconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclspconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclspconfFieldSclrstslvenShift = 0
	RegisterSclspconfFieldSclrstslvenMask  = 0x1
)

// GetSclrstslven When I2C master is IDLE, set this bit to send out SCL pulses. The number of pulses equals to I2C_SCL_RST_SLV_NUM[4:0].
func (r *RegisterSclspconfType) GetSclrstslven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvenMask) != 0
}

// SetSclrstslven When I2C master is IDLE, set this bit to send out SCL pulses. The number of pulses equals to I2C_SCL_RST_SLV_NUM[4:0].
func (r *RegisterSclspconfType) SetSclrstslven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclspconfFieldSclrstslvenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclspconfFieldSclrstslvenMask)
	}
}

const (
	RegisterSclspconfFieldSclrstslvnumShift = 1
	RegisterSclspconfFieldSclrstslvnumMask  = 0x3e
)

// GetSclrstslvnum Configure the pulses of SCL generated in I2C master mode. Valid when I2C_SCL_RST_SLV_EN is 1.
func (r *RegisterSclspconfType) GetSclrstslvnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvnumMask) >> RegisterSclspconfFieldSclrstslvnumShift)
}

// SetSclrstslvnum Configure the pulses of SCL generated in I2C master mode. Valid when I2C_SCL_RST_SLV_EN is 1.
func (r *RegisterSclspconfType) SetSclrstslvnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclspconfFieldSclrstslvnumMask)|(uint32(value)<<RegisterSclspconfFieldSclrstslvnumShift))
}

const (
	RegisterSclspconfFieldSclpdenShift = 6
	RegisterSclspconfFieldSclpdenMask  = 0x40
)

// GetSclpden The power down enable bit for the I2C output SCL line. 1: Power down. 0: Not power down. Set I2C_SCL_FORCE_OUT and I2C_SCL_PD_EN to 1 to stretch SCL low.
func (r *RegisterSclspconfType) GetSclpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclpdenMask) != 0
}

// SetSclpden The power down enable bit for the I2C output SCL line. 1: Power down. 0: Not power down. Set I2C_SCL_FORCE_OUT and I2C_SCL_PD_EN to 1 to stretch SCL low.
func (r *RegisterSclspconfType) SetSclpden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclspconfFieldSclpdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclspconfFieldSclpdenMask)
	}
}

const (
	RegisterSclspconfFieldSdapdenShift = 7
	RegisterSclspconfFieldSdapdenMask  = 0x80
)

// GetSdapden The power down enable bit for the I2C output SDA line. 1: Power down. 0: Not power down. Set I2C_SDA_FORCE_OUT and I2C_SDA_PD_EN to 1 to stretch SDA low.
func (r *RegisterSclspconfType) GetSdapden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSdapdenMask) != 0
}

// SetSdapden The power down enable bit for the I2C output SDA line. 1: Power down. 0: Not power down. Set I2C_SDA_FORCE_OUT and I2C_SDA_PD_EN to 1 to stretch SDA low.
func (r *RegisterSclspconfType) SetSdapden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclspconfFieldSdapdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclspconfFieldSdapdenMask)
	}
}

// RegisterSclstretchconfType Set SCL stretch of I2C slave
type RegisterSclstretchconfType uint32

func (r *RegisterSclstretchconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclstretchconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclstretchconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclstretchconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclstretchconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclstretchconfFieldStretchprotectnumShift = 0
	RegisterSclstretchconfFieldStretchprotectnumMask  = 0x3ff
)

// GetStretchprotectnum Configure the period of I2C slave stretching SCL line.
func (r *RegisterSclstretchconfType) GetStretchprotectnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldStretchprotectnumMask) >> RegisterSclstretchconfFieldStretchprotectnumShift)
}

// SetStretchprotectnum Configure the period of I2C slave stretching SCL line.
func (r *RegisterSclstretchconfType) SetStretchprotectnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstretchconfFieldStretchprotectnumMask)|(uint32(value)<<RegisterSclstretchconfFieldStretchprotectnumShift))
}

const (
	RegisterSclstretchconfFieldSlavesclstretchenShift = 10
	RegisterSclstretchconfFieldSlavesclstretchenMask  = 0x400
)

// GetSlavesclstretchen The enable bit for slave SCL stretch function. 1: Enable. 0: Disable. The SCL output line will be stretched low when I2C_SLAVE_SCL_STRETCH_EN is 1 and stretch event happens. The stretch cause can be seen in I2C_STRETCH_CAUSE.
func (r *RegisterSclstretchconfType) GetSlavesclstretchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavesclstretchenMask) != 0
}

// SetSlavesclstretchen The enable bit for slave SCL stretch function. 1: Enable. 0: Disable. The SCL output line will be stretched low when I2C_SLAVE_SCL_STRETCH_EN is 1 and stretch event happens. The stretch cause can be seen in I2C_STRETCH_CAUSE.
func (r *RegisterSclstretchconfType) SetSlavesclstretchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclstretchconfFieldSlavesclstretchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclstretchconfFieldSlavesclstretchenMask)
	}
}

const (
	RegisterSclstretchconfFieldSlavesclstretchclrShift = 11
	RegisterSclstretchconfFieldSlavesclstretchclrMask  = 0x800
)

// SetSlavesclstretchclr Set this bit to clear the I2C slave SCL stretch function.
func (r *RegisterSclstretchconfType) SetSlavesclstretchclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSclstretchconfFieldSlavesclstretchclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSclstretchconfFieldSlavesclstretchclrMask)
	}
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
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate This is the the version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the the version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
