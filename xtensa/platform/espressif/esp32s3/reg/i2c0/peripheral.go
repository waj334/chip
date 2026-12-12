//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package i2c0

import (
	"unsafe"
	"volatile"
)

var (
	I2c0 = (*_i2c0)(unsafe.Pointer(uintptr(0x60013000)))
	I2c1 = (*_i2c0)(unsafe.Pointer(uintptr(0x60027000)))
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
	Filtercfg        RegisterFiltercfgType
	Clkconf          RegisterClkconfType
	Comd             [8]RegisterComdType
	Sclsttimeout     RegisterSclsttimeoutType
	Sclmainsttimeout RegisterSclmainsttimeoutType
	Sclspconf        RegisterSclspconfType
	Sclstretchconf   RegisterSclstretchconfType
	_                [112]byte
	Date             RegisterDateType
	_                [4]byte
	Txfifostartaddr  RegisterTxfifostartaddrType
	_                [124]byte
	Rxfifostartaddr  RegisterRxfifostartaddrType
}

// RegisterScllowperiodType Configures the low level width of the SCL Clock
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
	RegisterScllowperiodFieldScllowperiodMask  = 0x1ff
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)&^mask)
}

func (r *RegisterCtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrFieldSdaforceoutShift = 0
	RegisterCtrFieldSdaforceoutMask  = 0x1
)

// GetSdaforceout 0: direct output; 1: open drain output.
func (r *RegisterCtrType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSdaforceoutMask) != 0
}

// SetSdaforceout 0: direct output; 1: open drain output.
func (r *RegisterCtrType) SetSdaforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73de)|RegisterCtrFieldSdaforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73de)&^RegisterCtrFieldSdaforceoutMask)
	}
}

const (
	RegisterCtrFieldSclforceoutShift = 1
	RegisterCtrFieldSclforceoutMask  = 0x2
)

// GetSclforceout 0: direct output; 1: open drain output.
func (r *RegisterCtrType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSclforceoutMask) != 0
}

// SetSclforceout 0: direct output; 1: open drain output.
func (r *RegisterCtrType) SetSclforceout(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73dd)|RegisterCtrFieldSclforceoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73dd)&^RegisterCtrFieldSclforceoutMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73db)|RegisterCtrFieldSamplescllevelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73db)&^RegisterCtrFieldSamplescllevelMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73d7)|RegisterCtrFieldRxfullacklevelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73d7)&^RegisterCtrFieldRxfullacklevelMask)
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73cf)|RegisterCtrFieldMsmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73cf)&^RegisterCtrFieldMsmodeMask)
	}
}

const (
	RegisterCtrFieldTransstartShift = 5
	RegisterCtrFieldTransstartMask  = 0x20
)

// SetTransstart Set this bit to start sending the data in txfifo.
//
// SetTransstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetTransstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldTransstartMask)
}

const (
	RegisterCtrFieldTxlsbfirstShift = 6
	RegisterCtrFieldTxlsbfirstMask  = 0x40
)

// GetTxlsbfirst This bit is used to control the sending mode for data needing to be sent. 1: send data from the least significant bit; 0: send data from the most significant bit.
func (r *RegisterCtrType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst This bit is used to control the sending mode for data needing to be sent. 1: send data from the least significant bit; 0: send data from the most significant bit.
func (r *RegisterCtrType) SetTxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x739f)|RegisterCtrFieldTxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x739f)&^RegisterCtrFieldTxlsbfirstMask)
	}
}

const (
	RegisterCtrFieldRxlsbfirstShift = 7
	RegisterCtrFieldRxlsbfirstMask  = 0x80
)

// GetRxlsbfirst This bit is used to control the storage mode for received data. 1: receive data from the least significant bit; 0: receive data from the most significant bit.
func (r *RegisterCtrType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst This bit is used to control the storage mode for received data. 1: receive data from the least significant bit; 0: receive data from the most significant bit.
func (r *RegisterCtrType) SetRxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x735f)|RegisterCtrFieldRxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x735f)&^RegisterCtrFieldRxlsbfirstMask)
	}
}

const (
	RegisterCtrFieldClkenShift = 8
	RegisterCtrFieldClkenMask  = 0x100
)

// GetClken Reserved
func (r *RegisterCtrType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldClkenMask) != 0
}

// SetClken Reserved
func (r *RegisterCtrType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x72df)|RegisterCtrFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x72df)&^RegisterCtrFieldClkenMask)
	}
}

const (
	RegisterCtrFieldArbitrationenShift = 9
	RegisterCtrFieldArbitrationenMask  = 0x200
)

// GetArbitrationen This is the enable bit for arbitration_lost.
func (r *RegisterCtrType) GetArbitrationen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldArbitrationenMask) != 0
}

// SetArbitrationen This is the enable bit for arbitration_lost.
func (r *RegisterCtrType) SetArbitrationen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x71df)|RegisterCtrFieldArbitrationenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x71df)&^RegisterCtrFieldArbitrationenMask)
	}
}

const (
	RegisterCtrFieldFsmrstShift = 10
	RegisterCtrFieldFsmrstMask  = 0x400
)

// SetFsmrst This register is used to reset the scl FMS.
//
// SetFsmrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetFsmrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldFsmrstMask)
}

const (
	RegisterCtrFieldConfupgateShift = 11
	RegisterCtrFieldConfupgateMask  = 0x800
)

// SetConfupgate synchronization bit
//
// SetConfupgate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetConfupgate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldConfupgateMask)
}

const (
	RegisterCtrFieldSlvtxautostartenShift = 12
	RegisterCtrFieldSlvtxautostartenMask  = 0x1000
)

// GetSlvtxautostarten This is the enable bit for slave to send data automatically
func (r *RegisterCtrType) GetSlvtxautostarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSlvtxautostartenMask) != 0
}

// SetSlvtxautostarten This is the enable bit for slave to send data automatically
func (r *RegisterCtrType) SetSlvtxautostarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x63df)|RegisterCtrFieldSlvtxautostartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x63df)&^RegisterCtrFieldSlvtxautostartenMask)
	}
}

const (
	RegisterCtrFieldAddr10bitrwcheckenShift = 13
	RegisterCtrFieldAddr10bitrwcheckenMask  = 0x2000
)

// GetAddr10bitrwchecken This is the enable bit to check if the r/w bit of 10bit addressing consists with I2C protocol
func (r *RegisterCtrType) GetAddr10bitrwchecken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldAddr10bitrwcheckenMask) != 0
}

// SetAddr10bitrwchecken This is the enable bit to check if the r/w bit of 10bit addressing consists with I2C protocol
func (r *RegisterCtrType) SetAddr10bitrwchecken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x53df)|RegisterCtrFieldAddr10bitrwcheckenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x53df)&^RegisterCtrFieldAddr10bitrwcheckenMask)
	}
}

const (
	RegisterCtrFieldAddrbroadcastingenShift = 14
	RegisterCtrFieldAddrbroadcastingenMask  = 0x4000
)

// GetAddrbroadcastingen This is the enable bit to support the 7bit general call function.
func (r *RegisterCtrType) GetAddrbroadcastingen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldAddrbroadcastingenMask) != 0
}

// SetAddrbroadcastingen This is the enable bit to support the 7bit general call function.
func (r *RegisterCtrType) SetAddrbroadcastingen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33df)|RegisterCtrFieldAddrbroadcastingenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33df)&^RegisterCtrFieldAddrbroadcastingenMask)
	}
}

// RegisterSrType Describe I2C work status.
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

// GetResprec The received ACK value in master mode or slave mode. 0: ACK, 1: NACK.
func (r *RegisterSrType) GetResprec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldResprecMask) != 0
}

const (
	RegisterSrFieldSlaverwShift = 1
	RegisterSrFieldSlaverwMask  = 0x2
)

// GetSlaverw When in slave mode, 1: master reads from slave; 0: master writes to slave.
func (r *RegisterSrType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaverwMask) != 0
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

// GetBusbusy 1: the I2C bus is busy transferring data; 0: the I2C bus is in idle state.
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

// GetStretchcause The cause of stretching SCL low in slave mode. 0: stretching SCL low at the beginning of I2C read data state. 1: stretching SCL low when I2C Tx FIFO is empty in slave mode. 2: stretching SCL low when I2C Rx FIFO is full in slave mode.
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

// GetSclmainstatelast This field indicates the states of the I2C module state machine. 0: Idle; 1: Address shift; 2: ACK address; 3: Rx data; 4: Tx data; 5: Send ACK; 6: Wait ACK
func (r *RegisterSrType) GetSclmainstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclmainstatelastMask) >> RegisterSrFieldSclmainstatelastShift)
}

const (
	RegisterSrFieldSclstatelastShift = 28
	RegisterSrFieldSclstatelastMask  = 0x70000000
)

// GetSclstatelast This field indicates the states of the state machine used to produce SCL. 0: Idle; 1: Start; 2: Negative edge; 3: Low; 4: Positive edge; 5: High; 6: Stop
func (r *RegisterSrType) GetSclstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclstatelastMask) >> RegisterSrFieldSclstatelastShift)
}

// RegisterToType Setting time out control for receiving data.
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
	RegisterToFieldTimeoutvalueMask  = 0x1f
)

// GetTimeoutvalue This register is used to configure the timeout for receiving a data bit in APB clock cycles.
func (r *RegisterToType) GetTimeoutvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutvalueMask) >> RegisterToFieldTimeoutvalueShift)
}

// SetTimeoutvalue This register is used to configure the timeout for receiving a data bit in APB clock cycles.
func (r *RegisterToType) SetTimeoutvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutvalueMask)|(uint32(value)<<RegisterToFieldTimeoutvalueShift))
}

const (
	RegisterToFieldTimeoutenShift = 5
	RegisterToFieldTimeoutenMask  = 0x20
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

// RegisterFifostType FIFO status register.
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
	RegisterFifostFieldRxfiforaddrShift = 0
	RegisterFifostFieldRxfiforaddrMask  = 0x1f
)

// GetRxfiforaddr This is the offset address of the APB reading from rxfifo
func (r *RegisterFifostType) GetRxfiforaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfiforaddrMask) >> RegisterFifostFieldRxfiforaddrShift)
}

const (
	RegisterFifostFieldRxfifowaddrShift = 5
	RegisterFifostFieldRxfifowaddrMask  = 0x3e0
)

// GetRxfifowaddr This is the offset address of i2c module receiving data and writing to rxfifo.
func (r *RegisterFifostType) GetRxfifowaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfifowaddrMask) >> RegisterFifostFieldRxfifowaddrShift)
}

const (
	RegisterFifostFieldTxfiforaddrShift = 10
	RegisterFifostFieldTxfiforaddrMask  = 0x7c00
)

// GetTxfiforaddr This is the offset address of i2c module reading from txfifo.
func (r *RegisterFifostType) GetTxfiforaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfiforaddrMask) >> RegisterFifostFieldTxfiforaddrShift)
}

const (
	RegisterFifostFieldTxfifowaddrShift = 15
	RegisterFifostFieldTxfifowaddrMask  = 0xf8000
)

// GetTxfifowaddr This is the offset address of APB bus writing to txfifo.
func (r *RegisterFifostType) GetTxfifowaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfifowaddrMask) >> RegisterFifostFieldTxfifowaddrShift)
}

const (
	RegisterFifostFieldSlaverwpointShift = 22
	RegisterFifostFieldSlaverwpointMask  = 0x3fc00000
)

// GetSlaverwpoint The received data in I2C slave mode.
func (r *RegisterFifostType) GetSlaverwpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldSlaverwpointMask) >> RegisterFifostFieldSlaverwpointShift)
}

// RegisterFifoconfType FIFO configuration register.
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

// GetRxfifowmthrhd The water mark threshold of rx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and rx FIFO counter is bigger than reg_rxfifo_wm_thrhd[4:0], reg_rxfifo_wm_int_raw bit will be valid.
func (r *RegisterFifoconfType) GetRxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifowmthrhdMask) >> RegisterFifoconfFieldRxfifowmthrhdShift)
}

// SetRxfifowmthrhd The water mark threshold of rx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and rx FIFO counter is bigger than reg_rxfifo_wm_thrhd[4:0], reg_rxfifo_wm_int_raw bit will be valid.
func (r *RegisterFifoconfType) SetRxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldRxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldTxfifowmthrhdShift = 5
	RegisterFifoconfFieldTxfifowmthrhdMask  = 0x3e0
)

// GetTxfifowmthrhd The water mark threshold of tx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and tx FIFO counter is smaller than reg_txfifo_wm_thrhd[4:0], reg_txfifo_wm_int_raw bit will be valid.
func (r *RegisterFifoconfType) GetTxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifowmthrhdMask) >> RegisterFifoconfFieldTxfifowmthrhdShift)
}

// SetTxfifowmthrhd The water mark threshold of tx FIFO in nonfifo access mode. When reg_reg_fifo_prt_en is 1 and tx FIFO counter is smaller than reg_txfifo_wm_thrhd[4:0], reg_txfifo_wm_int_raw bit will be valid.
func (r *RegisterFifoconfType) SetTxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldTxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldNonfifoenShift = 10
	RegisterFifoconfFieldNonfifoenMask  = 0x400
)

// GetNonfifoen Set this bit to enable APB nonfifo access.
func (r *RegisterFifoconfType) GetNonfifoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifoenMask) != 0
}

// SetNonfifoen Set this bit to enable APB nonfifo access.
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

// GetRxfiforst Set this bit to reset rx-fifo.
func (r *RegisterFifoconfType) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfiforstMask) != 0
}

// SetRxfiforst Set this bit to reset rx-fifo.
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

// GetTxfiforst Set this bit to reset tx-fifo.
func (r *RegisterFifoconfType) GetTxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfiforstMask) != 0
}

// SetTxfiforst Set this bit to reset tx-fifo.
func (r *RegisterFifoconfType) SetTxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldTxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfiforstMask)
	}
}

const (
	RegisterFifoconfFieldFifoprtenShift = 14
	RegisterFifoconfFieldFifoprtenMask  = 0x4000
)

// GetFifoprten The control enable bit of FIFO pointer in non-fifo access mode. This bit controls the valid bits and the interrupts of tx/rx_fifo overflow, underflow, full and empty.
func (r *RegisterFifoconfType) GetFifoprten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoprtenMask) != 0
}

// SetFifoprten The control enable bit of FIFO pointer in non-fifo access mode. This bit controls the valid bits and the interrupts of tx/rx_fifo overflow, underflow, full and empty.
func (r *RegisterFifoconfType) SetFifoprten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldFifoprtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldFifoprtenMask)
	}
}

// RegisterDataType Rx FIFO read data.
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

// GetFifordata The value of rx FIFO read data.
func (r *RegisterDataType) GetFifordata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldFifordataMask) >> RegisterDataFieldFifordataShift)
}

// SetFifordata The value of rx FIFO read data.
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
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

// ClearRxfifowmintraw The raw interrupt bit for I2C_RXFIFO_WM_INT interrupt.
//
// ClearRxfifowmintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifowmintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifowmintrawMask)
}

const (
	RegisterIntrawFieldTxfifowmintrawShift = 1
	RegisterIntrawFieldTxfifowmintrawMask  = 0x2
)

// GetTxfifowmintraw The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntrawType) GetTxfifowmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifowmintrawMask) != 0
}

// ClearTxfifowmintraw The raw interrupt bit for I2C_TXFIFO_WM_INT interrupt.
//
// ClearTxfifowmintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxfifowmintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxfifowmintrawMask)
}

const (
	RegisterIntrawFieldRxfifoovfintrawShift = 2
	RegisterIntrawFieldRxfifoovfintrawMask  = 0x4
)

// GetRxfifoovfintraw The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntrawType) GetRxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoovfintrawMask) != 0
}

// ClearRxfifoovfintraw The raw interrupt bit for I2C_RXFIFO_OVF_INT interrupt.
//
// ClearRxfifoovfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifoovfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifoovfintrawMask)
}

const (
	RegisterIntrawFieldEnddetectintrawShift = 3
	RegisterIntrawFieldEnddetectintrawMask  = 0x8
)

// GetEnddetectintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntrawType) GetEnddetectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldEnddetectintrawMask) != 0
}

// ClearEnddetectintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
//
// ClearEnddetectintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearEnddetectintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldEnddetectintrawMask)
}

const (
	RegisterIntrawFieldBytetransdoneintrawShift = 4
	RegisterIntrawFieldBytetransdoneintrawMask  = 0x10
)

// GetBytetransdoneintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntrawType) GetBytetransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBytetransdoneintrawMask) != 0
}

// ClearBytetransdoneintraw The raw interrupt bit for the I2C_END_DETECT_INT interrupt.
//
// ClearBytetransdoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearBytetransdoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldBytetransdoneintrawMask)
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 5
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x20
)

// GetArbitrationlostintraw The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

// ClearArbitrationlostintraw The raw interrupt bit for the I2C_ARBITRATION_LOST_INT interrupt.
//
// ClearArbitrationlostintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearArbitrationlostintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldArbitrationlostintrawMask)
}

const (
	RegisterIntrawFieldMsttxfifoudfintrawShift = 6
	RegisterIntrawFieldMsttxfifoudfintrawMask  = 0x40
)

// GetMsttxfifoudfintraw The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntrawType) GetMsttxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMsttxfifoudfintrawMask) != 0
}

// ClearMsttxfifoudfintraw The raw interrupt bit for I2C_TRANS_COMPLETE_INT interrupt.
//
// ClearMsttxfifoudfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearMsttxfifoudfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldMsttxfifoudfintrawMask)
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 7
	RegisterIntrawFieldTranscompleteintrawMask  = 0x80
)

// GetTranscompleteintraw The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

// ClearTranscompleteintraw The raw interrupt bit for the I2C_TRANS_COMPLETE_INT interrupt.
//
// ClearTranscompleteintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTranscompleteintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTranscompleteintrawMask)
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 8
	RegisterIntrawFieldTimeoutintrawMask  = 0x100
)

// GetTimeoutintraw The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

// ClearTimeoutintraw The raw interrupt bit for the I2C_TIME_OUT_INT interrupt.
//
// ClearTimeoutintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimeoutintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTimeoutintrawMask)
}

const (
	RegisterIntrawFieldTransstartintrawShift = 9
	RegisterIntrawFieldTransstartintrawMask  = 0x200
)

// GetTransstartintraw The raw interrupt bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntrawType) GetTransstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTransstartintrawMask) != 0
}

// ClearTransstartintraw The raw interrupt bit for the I2C_TRANS_START_INT interrupt.
//
// ClearTransstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTransstartintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTransstartintrawMask)
}

const (
	RegisterIntrawFieldNackintrawShift = 10
	RegisterIntrawFieldNackintrawMask  = 0x400
)

// GetNackintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntrawType) GetNackintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldNackintrawMask) != 0
}

// ClearNackintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
//
// ClearNackintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearNackintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldNackintrawMask)
}

const (
	RegisterIntrawFieldTxfifoovfintrawShift = 11
	RegisterIntrawFieldTxfifoovfintrawMask  = 0x800
)

// GetTxfifoovfintraw The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntrawType) GetTxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifoovfintrawMask) != 0
}

// ClearTxfifoovfintraw The raw interrupt bit for I2C_TXFIFO_OVF_INT interrupt.
//
// ClearTxfifoovfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxfifoovfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxfifoovfintrawMask)
}

const (
	RegisterIntrawFieldRxfifoudfintrawShift = 12
	RegisterIntrawFieldRxfifoudfintrawMask  = 0x1000
)

// GetRxfifoudfintraw The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntrawType) GetRxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoudfintrawMask) != 0
}

// ClearRxfifoudfintraw The raw interrupt bit for I2C_RXFIFO_UDF_INT interrupt.
//
// ClearRxfifoudfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifoudfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifoudfintrawMask)
}

const (
	RegisterIntrawFieldSclsttointrawShift = 13
	RegisterIntrawFieldSclsttointrawMask  = 0x2000
)

// GetSclsttointraw The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntrawType) GetSclsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclsttointrawMask) != 0
}

// ClearSclsttointraw The raw interrupt bit for I2C_SCL_ST_TO_INT interrupt.
//
// ClearSclsttointraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSclsttointraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSclsttointrawMask)
}

const (
	RegisterIntrawFieldSclmainsttointrawShift = 14
	RegisterIntrawFieldSclmainsttointrawMask  = 0x4000
)

// GetSclmainsttointraw The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntrawType) GetSclmainsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclmainsttointrawMask) != 0
}

// ClearSclmainsttointraw The raw interrupt bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
//
// ClearSclmainsttointraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSclmainsttointraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSclmainsttointrawMask)
}

const (
	RegisterIntrawFieldDetstartintrawShift = 15
	RegisterIntrawFieldDetstartintrawMask  = 0x8000
)

// GetDetstartintraw The raw interrupt bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntrawType) GetDetstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDetstartintrawMask) != 0
}

// ClearDetstartintraw The raw interrupt bit for I2C_DET_START_INT interrupt.
//
// ClearDetstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearDetstartintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldDetstartintrawMask)
}

const (
	RegisterIntrawFieldSlavestretchintrawShift = 16
	RegisterIntrawFieldSlavestretchintrawMask  = 0x10000
)

// GetSlavestretchintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntrawType) GetSlavestretchintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavestretchintrawMask) != 0
}

// ClearSlavestretchintraw The raw interrupt bit for I2C_SLAVE_STRETCH_INT interrupt.
//
// ClearSlavestretchintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSlavestretchintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSlavestretchintrawMask)
}

const (
	RegisterIntrawFieldGeneralcallintrawShift = 17
	RegisterIntrawFieldGeneralcallintrawMask  = 0x20000
)

// GetGeneralcallintraw The raw interrupt bit for I2C_GENARAL_CALL_INT interrupt.
func (r *RegisterIntrawType) GetGeneralcallintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldGeneralcallintrawMask) != 0
}

// ClearGeneralcallintraw The raw interrupt bit for I2C_GENARAL_CALL_INT interrupt.
//
// ClearGeneralcallintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearGeneralcallintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldGeneralcallintrawMask)
}

// RegisterIntclrType Interrupt clear bits
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldRxfifowmintclrShift = 0
	RegisterIntclrFieldRxfifowmintclrMask  = 0x1
)

// ClearRxfifowmintclr Set this bit to clear I2C_RXFIFO_WM_INT interrupt.
//
// ClearRxfifowmintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifowmintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifowmintclrMask)
}

const (
	RegisterIntclrFieldTxfifowmintclrShift = 1
	RegisterIntclrFieldTxfifowmintclrMask  = 0x2
)

// ClearTxfifowmintclr Set this bit to clear I2C_TXFIFO_WM_INT interrupt.
//
// ClearTxfifowmintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxfifowmintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxfifowmintclrMask)
}

const (
	RegisterIntclrFieldRxfifoovfintclrShift = 2
	RegisterIntclrFieldRxfifoovfintclrMask  = 0x4
)

// ClearRxfifoovfintclr Set this bit to clear I2C_RXFIFO_OVF_INT interrupt.
//
// ClearRxfifoovfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifoovfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifoovfintclrMask)
}

const (
	RegisterIntclrFieldEnddetectintclrShift = 3
	RegisterIntclrFieldEnddetectintclrMask  = 0x8
)

// ClearEnddetectintclr Set this bit to clear the I2C_END_DETECT_INT interrupt.
//
// ClearEnddetectintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearEnddetectintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldEnddetectintclrMask)
}

const (
	RegisterIntclrFieldBytetransdoneintclrShift = 4
	RegisterIntclrFieldBytetransdoneintclrMask  = 0x10
)

// ClearBytetransdoneintclr Set this bit to clear the I2C_END_DETECT_INT interrupt.
//
// ClearBytetransdoneintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearBytetransdoneintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldBytetransdoneintclrMask)
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 5
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x20
)

// ClearArbitrationlostintclr Set this bit to clear the I2C_ARBITRATION_LOST_INT interrupt.
//
// ClearArbitrationlostintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearArbitrationlostintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldArbitrationlostintclrMask)
}

const (
	RegisterIntclrFieldMsttxfifoudfintclrShift = 6
	RegisterIntclrFieldMsttxfifoudfintclrMask  = 0x40
)

// ClearMsttxfifoudfintclr Set this bit to clear I2C_TRANS_COMPLETE_INT interrupt.
//
// ClearMsttxfifoudfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearMsttxfifoudfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldMsttxfifoudfintclrMask)
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 7
	RegisterIntclrFieldTranscompleteintclrMask  = 0x80
)

// ClearTranscompleteintclr Set this bit to clear the I2C_TRANS_COMPLETE_INT interrupt.
//
// ClearTranscompleteintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTranscompleteintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTranscompleteintclrMask)
}

const (
	RegisterIntclrFieldTimeoutintclrShift = 8
	RegisterIntclrFieldTimeoutintclrMask  = 0x100
)

// ClearTimeoutintclr Set this bit to clear the I2C_TIME_OUT_INT interrupt.
//
// ClearTimeoutintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimeoutintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimeoutintclrMask)
}

const (
	RegisterIntclrFieldTransstartintclrShift = 9
	RegisterIntclrFieldTransstartintclrMask  = 0x200
)

// ClearTransstartintclr Set this bit to clear the I2C_TRANS_START_INT interrupt.
//
// ClearTransstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTransstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTransstartintclrMask)
}

const (
	RegisterIntclrFieldNackintclrShift = 10
	RegisterIntclrFieldNackintclrMask  = 0x400
)

// ClearNackintclr Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.
//
// ClearNackintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearNackintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldNackintclrMask)
}

const (
	RegisterIntclrFieldTxfifoovfintclrShift = 11
	RegisterIntclrFieldTxfifoovfintclrMask  = 0x800
)

// ClearTxfifoovfintclr Set this bit to clear I2C_TXFIFO_OVF_INT interrupt.
//
// ClearTxfifoovfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxfifoovfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxfifoovfintclrMask)
}

const (
	RegisterIntclrFieldRxfifoudfintclrShift = 12
	RegisterIntclrFieldRxfifoudfintclrMask  = 0x1000
)

// ClearRxfifoudfintclr Set this bit to clear I2C_RXFIFO_UDF_INT interrupt.
//
// ClearRxfifoudfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifoudfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifoudfintclrMask)
}

const (
	RegisterIntclrFieldSclsttointclrShift = 13
	RegisterIntclrFieldSclsttointclrMask  = 0x2000
)

// ClearSclsttointclr Set this bit to clear I2C_SCL_ST_TO_INT interrupt.
//
// ClearSclsttointclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSclsttointclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSclsttointclrMask)
}

const (
	RegisterIntclrFieldSclmainsttointclrShift = 14
	RegisterIntclrFieldSclmainsttointclrMask  = 0x4000
)

// ClearSclmainsttointclr Set this bit to clear I2C_SCL_MAIN_ST_TO_INT interrupt.
//
// ClearSclmainsttointclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSclmainsttointclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSclmainsttointclrMask)
}

const (
	RegisterIntclrFieldDetstartintclrShift = 15
	RegisterIntclrFieldDetstartintclrMask  = 0x8000
)

// ClearDetstartintclr Set this bit to clear I2C_DET_START_INT interrupt.
//
// ClearDetstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearDetstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldDetstartintclrMask)
}

const (
	RegisterIntclrFieldSlavestretchintclrShift = 16
	RegisterIntclrFieldSlavestretchintclrMask  = 0x10000
)

// ClearSlavestretchintclr Set this bit to clear I2C_SLAVE_STRETCH_INT interrupt.
//
// ClearSlavestretchintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSlavestretchintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSlavestretchintclrMask)
}

const (
	RegisterIntclrFieldGeneralcallintclrShift = 17
	RegisterIntclrFieldGeneralcallintclrMask  = 0x20000
)

// ClearGeneralcallintclr Set this bit for I2C_GENARAL_CALL_INT interrupt.
//
// ClearGeneralcallintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearGeneralcallintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldGeneralcallintclrMask)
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

// GetRxfifowmintena The interrupt enable bit for I2C_RXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) GetRxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifowmintenaMask) != 0
}

// SetRxfifowmintena The interrupt enable bit for I2C_RXFIFO_WM_INT interrupt.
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

// GetTxfifowmintena The interrupt enable bit for I2C_TXFIFO_WM_INT interrupt.
func (r *RegisterIntenaType) GetTxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifowmintenaMask) != 0
}

// SetTxfifowmintena The interrupt enable bit for I2C_TXFIFO_WM_INT interrupt.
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

// GetRxfifoovfintena The interrupt enable bit for I2C_RXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) GetRxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoovfintenaMask) != 0
}

// SetRxfifoovfintena The interrupt enable bit for I2C_RXFIFO_OVF_INT interrupt.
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

// GetEnddetectintena The interrupt enable bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) GetEnddetectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldEnddetectintenaMask) != 0
}

// SetEnddetectintena The interrupt enable bit for the I2C_END_DETECT_INT interrupt.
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

// GetBytetransdoneintena The interrupt enable bit for the I2C_END_DETECT_INT interrupt.
func (r *RegisterIntenaType) GetBytetransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBytetransdoneintenaMask) != 0
}

// SetBytetransdoneintena The interrupt enable bit for the I2C_END_DETECT_INT interrupt.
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

// GetArbitrationlostintena The interrupt enable bit for the I2C_ARBITRATION_LOST_INT interrupt.
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena The interrupt enable bit for the I2C_ARBITRATION_LOST_INT interrupt.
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

// GetMsttxfifoudfintena The interrupt enable bit for I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) GetMsttxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMsttxfifoudfintenaMask) != 0
}

// SetMsttxfifoudfintena The interrupt enable bit for I2C_TRANS_COMPLETE_INT interrupt.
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

// GetTranscompleteintena The interrupt enable bit for the I2C_TRANS_COMPLETE_INT interrupt.
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena The interrupt enable bit for the I2C_TRANS_COMPLETE_INT interrupt.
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

// GetTimeoutintena The interrupt enable bit for the I2C_TIME_OUT_INT interrupt.
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena The interrupt enable bit for the I2C_TIME_OUT_INT interrupt.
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

// GetTransstartintena The interrupt enable bit for the I2C_TRANS_START_INT interrupt.
func (r *RegisterIntenaType) GetTransstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTransstartintenaMask) != 0
}

// SetTransstartintena The interrupt enable bit for the I2C_TRANS_START_INT interrupt.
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

// GetNackintena The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) GetNackintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldNackintenaMask) != 0
}

// SetNackintena The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.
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

// GetTxfifoovfintena The interrupt enable bit for I2C_TXFIFO_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifoovfintenaMask) != 0
}

// SetTxfifoovfintena The interrupt enable bit for I2C_TXFIFO_OVF_INT interrupt.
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

// GetRxfifoudfintena The interrupt enable bit for I2C_RXFIFO_UDF_INT interrupt.
func (r *RegisterIntenaType) GetRxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoudfintenaMask) != 0
}

// SetRxfifoudfintena The interrupt enable bit for I2C_RXFIFO_UDF_INT interrupt.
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

// GetSclsttointena The interrupt enable bit for I2C_SCL_ST_TO_INT interrupt.
func (r *RegisterIntenaType) GetSclsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclsttointenaMask) != 0
}

// SetSclsttointena The interrupt enable bit for I2C_SCL_ST_TO_INT interrupt.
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

// GetSclmainsttointena The interrupt enable bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
func (r *RegisterIntenaType) GetSclmainsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclmainsttointenaMask) != 0
}

// SetSclmainsttointena The interrupt enable bit for I2C_SCL_MAIN_ST_TO_INT interrupt.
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

// GetDetstartintena The interrupt enable bit for I2C_DET_START_INT interrupt.
func (r *RegisterIntenaType) GetDetstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDetstartintenaMask) != 0
}

// SetDetstartintena The interrupt enable bit for I2C_DET_START_INT interrupt.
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

// GetSlavestretchintena The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) GetSlavestretchintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavestretchintenaMask) != 0
}

// SetSlavestretchintena The interrupt enable bit for I2C_SLAVE_STRETCH_INT interrupt.
func (r *RegisterIntenaType) SetSlavestretchintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlavestretchintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlavestretchintenaMask)
	}
}

const (
	RegisterIntenaFieldGeneralcallintenaShift = 17
	RegisterIntenaFieldGeneralcallintenaMask  = 0x20000
)

// GetGeneralcallintena The interrupt enable bit for I2C_GENARAL_CALL_INT interrupt.
func (r *RegisterIntenaType) GetGeneralcallintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldGeneralcallintenaMask) != 0
}

// SetGeneralcallintena The interrupt enable bit for I2C_GENARAL_CALL_INT interrupt.
func (r *RegisterIntenaType) SetGeneralcallintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldGeneralcallintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldGeneralcallintenaMask)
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

const (
	RegisterIntstatusFieldGeneralcallintstShift = 17
	RegisterIntstatusFieldGeneralcallintstMask  = 0x20000
)

// GetGeneralcallintst The masked interrupt status bit for I2C_GENARAL_CALL_INT interrupt.
func (r *RegisterIntstatusType) GetGeneralcallintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldGeneralcallintstMask) != 0
}

// RegisterSdaholdType Configures the hold time after a negative SCL edge.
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
	RegisterSdaholdFieldTimeMask  = 0x1ff
)

// GetTime This register is used to configure the time to hold the data after the negative edge of SCL, in I2C module clock cycles.
func (r *RegisterSdaholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdaholdFieldTimeMask) >> RegisterSdaholdFieldTimeShift)
}

// SetTime This register is used to configure the time to hold the data after the negative edge of SCL, in I2C module clock cycles.
func (r *RegisterSdaholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdaholdFieldTimeMask)|(uint32(value)<<RegisterSdaholdFieldTimeShift))
}

// RegisterSdasampleType Configures the sample time after a positive SCL edge.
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
	RegisterSdasampleFieldTimeMask  = 0x1ff
)

// GetTime This register is used to configure for how long SDA is sampled, in I2C module clock cycles.
func (r *RegisterSdasampleType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdasampleFieldTimeMask) >> RegisterSdasampleFieldTimeShift)
}

// SetTime This register is used to configure for how long SDA is sampled, in I2C module clock cycles.
func (r *RegisterSdasampleType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdasampleFieldTimeMask)|(uint32(value)<<RegisterSdasampleFieldTimeShift))
}

// RegisterSclhighperiodType Configures the high level width of SCL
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
	RegisterSclhighperiodFieldSclhighperiodMask  = 0x1ff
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
	RegisterSclhighperiodFieldSclwaithighperiodShift = 9
	RegisterSclhighperiodFieldSclwaithighperiodMask  = 0xfe00
)

// GetSclwaithighperiod This register is used to configure for the SCL_FSM's waiting period for SCL high level in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) GetSclwaithighperiod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclwaithighperiodMask) >> RegisterSclhighperiodFieldSclwaithighperiodShift)
}

// SetSclwaithighperiod This register is used to configure for the SCL_FSM's waiting period for SCL high level in master mode, in I2C module clock cycles.
func (r *RegisterSclhighperiodType) SetSclwaithighperiod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclwaithighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclwaithighperiodShift))
}

// RegisterSclstartholdType Configures the delay between the SDA and SCL negative edge for a start condition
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
	RegisterSclstartholdFieldTimeMask  = 0x1ff
)

// GetTime This register is used to configure the time between the negative edge of SDA and the negative edge of SCL for a START condition, in I2C module clock cycles.
func (r *RegisterSclstartholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartholdFieldTimeMask) >> RegisterSclstartholdFieldTimeShift)
}

// SetTime This register is used to configure the time between the negative edge of SDA and the negative edge of SCL for a START condition, in I2C module clock cycles.
func (r *RegisterSclstartholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartholdFieldTimeMask)|(uint32(value)<<RegisterSclstartholdFieldTimeShift))
}

// RegisterSclrstartsetupType Configures the delay between the positive edge of SCL and the negative edge of SDA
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
	RegisterSclrstartsetupFieldTimeMask  = 0x1ff
)

// GetTime This register is used to configure the time between the positive edge of SCL and the negative edge of SDA for a RESTART condition, in I2C module clock cycles.
func (r *RegisterSclrstartsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclrstartsetupFieldTimeMask) >> RegisterSclrstartsetupFieldTimeShift)
}

// SetTime This register is used to configure the time between the positive edge of SCL and the negative edge of SDA for a RESTART condition, in I2C module clock cycles.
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
	RegisterSclstopholdFieldTimeMask  = 0x1ff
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
	RegisterSclstopsetupFieldTimeMask  = 0x1ff
)

// GetTime This register is used to configure the time between the positive edge of SCL and the positive edge of SDA, in I2C module clock cycles.
func (r *RegisterSclstopsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopsetupFieldTimeMask) >> RegisterSclstopsetupFieldTimeShift)
}

// SetTime This register is used to configure the time between the positive edge of SCL and the positive edge of SDA, in I2C module clock cycles.
func (r *RegisterSclstopsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopsetupFieldTimeMask)|(uint32(value)<<RegisterSclstopsetupFieldTimeShift))
}

// RegisterFiltercfgType SCL and SDA filter configuration register
type RegisterFiltercfgType uint32

func (r *RegisterFiltercfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFiltercfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFiltercfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFiltercfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFiltercfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFiltercfgFieldSclfilterthresShift = 0
	RegisterFiltercfgFieldSclfilterthresMask  = 0xf
)

// GetSclfilterthres When a pulse on the SCL input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterFiltercfgType) GetSclfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSclfilterthresMask) >> RegisterFiltercfgFieldSclfilterthresShift)
}

// SetSclfilterthres When a pulse on the SCL input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterFiltercfgType) SetSclfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSclfilterthresMask)|(uint32(value)<<RegisterFiltercfgFieldSclfilterthresShift))
}

const (
	RegisterFiltercfgFieldSdafilterthresShift = 4
	RegisterFiltercfgFieldSdafilterthresMask  = 0xf0
)

// GetSdafilterthres When a pulse on the SDA input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterFiltercfgType) GetSdafilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSdafilterthresMask) >> RegisterFiltercfgFieldSdafilterthresShift)
}

// SetSdafilterthres When a pulse on the SDA input has smaller width than this register value in I2C module clock cycles, the I2C controller will ignore that pulse.
func (r *RegisterFiltercfgType) SetSdafilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSdafilterthresMask)|(uint32(value)<<RegisterFiltercfgFieldSdafilterthresShift))
}

const (
	RegisterFiltercfgFieldSclfilterenShift = 8
	RegisterFiltercfgFieldSclfilterenMask  = 0x100
)

// GetSclfilteren This is the filter enable bit for SCL.
func (r *RegisterFiltercfgType) GetSclfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSclfilterenMask) != 0
}

// SetSclfilteren This is the filter enable bit for SCL.
func (r *RegisterFiltercfgType) SetSclfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFiltercfgFieldSclfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSclfilterenMask)
	}
}

const (
	RegisterFiltercfgFieldSdafilterenShift = 9
	RegisterFiltercfgFieldSdafilterenMask  = 0x200
)

// GetSdafilteren This is the filter enable bit for SDA.
func (r *RegisterFiltercfgType) GetSdafilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSdafilterenMask) != 0
}

// SetSdafilteren This is the filter enable bit for SDA.
func (r *RegisterFiltercfgType) SetSdafilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFiltercfgFieldSdafilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSdafilterenMask)
	}
}

// RegisterClkconfType I2C CLK configuration register
type RegisterClkconfType uint32

func (r *RegisterClkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkconfFieldSclkdivnumShift = 0
	RegisterClkconfFieldSclkdivnumMask  = 0xff
)

// GetSclkdivnum the integral part of the fractional divisor for i2c module
func (r *RegisterClkconfType) GetSclkdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivnumMask) >> RegisterClkconfFieldSclkdivnumShift)
}

// SetSclkdivnum the integral part of the fractional divisor for i2c module
func (r *RegisterClkconfType) SetSclkdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivnumMask)|(uint32(value)<<RegisterClkconfFieldSclkdivnumShift))
}

const (
	RegisterClkconfFieldSclkdivaShift = 8
	RegisterClkconfFieldSclkdivaMask  = 0x3f00
)

// GetSclkdiva the numerator of the fractional part of the fractional divisor for i2c module
func (r *RegisterClkconfType) GetSclkdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivaMask) >> RegisterClkconfFieldSclkdivaShift)
}

// SetSclkdiva the numerator of the fractional part of the fractional divisor for i2c module
func (r *RegisterClkconfType) SetSclkdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivaMask)|(uint32(value)<<RegisterClkconfFieldSclkdivaShift))
}

const (
	RegisterClkconfFieldSclkdivbShift = 14
	RegisterClkconfFieldSclkdivbMask  = 0xfc000
)

// GetSclkdivb the denominator of the fractional part of the fractional divisor for i2c module
func (r *RegisterClkconfType) GetSclkdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivbMask) >> RegisterClkconfFieldSclkdivbShift)
}

// SetSclkdivb the denominator of the fractional part of the fractional divisor for i2c module
func (r *RegisterClkconfType) SetSclkdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivbMask)|(uint32(value)<<RegisterClkconfFieldSclkdivbShift))
}

const (
	RegisterClkconfFieldSclkselShift = 20
	RegisterClkconfFieldSclkselMask  = 0x100000
)

// GetSclksel The clock selection for i2c module:0-XTAL;1-CLK_8MHz.
func (r *RegisterClkconfType) GetSclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkselMask) != 0
}

// SetSclksel The clock selection for i2c module:0-XTAL;1-CLK_8MHz.
func (r *RegisterClkconfType) SetSclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldSclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkselMask)
	}
}

const (
	RegisterClkconfFieldSclkactiveShift = 21
	RegisterClkconfFieldSclkactiveMask  = 0x200000
)

// GetSclkactive The clock switch for i2c module
func (r *RegisterClkconfType) GetSclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkactiveMask) != 0
}

// SetSclkactive The clock switch for i2c module
func (r *RegisterClkconfType) SetSclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldSclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkactiveMask)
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

// GetCommand This is the content of command 0. It consists of three parts: op_code is the command, 0: RSTART; 1: WRITE; 2: READ; 3: STOP; 4: END. Byte_num represents the number of bytes that need to be sent or received. ack_check_en, ack_exp and ack are used to control the ACK bit. See I2C cmd structure for more Information.
func (r *RegisterComdType) GetCommand() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommandMask) >> RegisterComdFieldCommandShift)
}

// SetCommand This is the content of command 0. It consists of three parts: op_code is the command, 0: RSTART; 1: WRITE; 2: READ; 3: STOP; 4: END. Byte_num represents the number of bytes that need to be sent or received. ack_check_en, ack_exp and ack are used to control the ACK bit. See I2C cmd structure for more Information.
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
	RegisterSclsttimeoutFieldSclsttoi2cShift = 0
	RegisterSclsttimeoutFieldSclsttoi2cMask  = 0x1f
)

// GetSclsttoi2c The threshold value of SCL_FSM state unchanged period. It should be o more than 23
func (r *RegisterSclsttimeoutType) GetSclsttoi2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclsttimeoutFieldSclsttoi2cMask) >> RegisterSclsttimeoutFieldSclsttoi2cShift)
}

// SetSclsttoi2c The threshold value of SCL_FSM state unchanged period. It should be o more than 23
func (r *RegisterSclsttimeoutType) SetSclsttoi2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclsttimeoutFieldSclsttoi2cMask)|(uint32(value)<<RegisterSclsttimeoutFieldSclsttoi2cShift))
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
	RegisterSclmainsttimeoutFieldSclmainsttoi2cShift = 0
	RegisterSclmainsttimeoutFieldSclmainsttoi2cMask  = 0x1f
)

// GetSclmainsttoi2c The threshold value of SCL_MAIN_FSM state unchanged period.nIt should be o more than 23
func (r *RegisterSclmainsttimeoutType) GetSclmainsttoi2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclmainsttimeoutFieldSclmainsttoi2cMask) >> RegisterSclmainsttimeoutFieldSclmainsttoi2cShift)
}

// SetSclmainsttoi2c The threshold value of SCL_MAIN_FSM state unchanged period.nIt should be o more than 23
func (r *RegisterSclmainsttimeoutType) SetSclmainsttoi2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclmainsttimeoutFieldSclmainsttoi2cMask)|(uint32(value)<<RegisterSclmainsttimeoutFieldSclmainsttoi2cShift))
}

// RegisterSclspconfType Power configuration register
type RegisterSclspconfType uint32

func (r *RegisterSclspconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclspconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSclspconfType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfe)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSclspconfType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfe)&^mask)
}

func (r *RegisterSclspconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclspconfFieldSclrstslvenShift = 0
	RegisterSclspconfFieldSclrstslvenMask  = 0x1
)

// GetSclrstslven When I2C master is IDLE, set this bit to send out SCL pulses. The number of pulses equals to reg_scl_rst_slv_num[4:0].
func (r *RegisterSclspconfType) GetSclrstslven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvenMask) != 0
}

// SetSclrstslven When I2C master is IDLE, set this bit to send out SCL pulses. The number of pulses equals to reg_scl_rst_slv_num[4:0].
//
// SetSclrstslven sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSclspconfType) SetSclrstslven() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfe)|RegisterSclspconfFieldSclrstslvenMask)
}

const (
	RegisterSclspconfFieldSclrstslvnumShift = 1
	RegisterSclspconfFieldSclrstslvnumMask  = 0x3e
)

// GetSclrstslvnum Configure the pulses of SCL generated in I2C master mode. Valid when reg_scl_rst_slv_en is 1.
func (r *RegisterSclspconfType) GetSclrstslvnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvnumMask) >> RegisterSclspconfFieldSclrstslvnumShift)
}

// SetSclrstslvnum Configure the pulses of SCL generated in I2C master mode. Valid when reg_scl_rst_slv_en is 1.
func (r *RegisterSclspconfType) SetSclrstslvnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xc0)|(uint32(value)<<RegisterSclspconfFieldSclrstslvnumShift))
}

const (
	RegisterSclspconfFieldSclpdenShift = 6
	RegisterSclspconfFieldSclpdenMask  = 0x40
)

// GetSclpden The power down enable bit for the I2C output SCL line. 1: Power down. 0: Not power down. Set reg_scl_force_out and reg_scl_pd_en to 1 to stretch SCL low.
func (r *RegisterSclspconfType) GetSclpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclpdenMask) != 0
}

// SetSclpden The power down enable bit for the I2C output SCL line. 1: Power down. 0: Not power down. Set reg_scl_force_out and reg_scl_pd_en to 1 to stretch SCL low.
func (r *RegisterSclspconfType) SetSclpden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbe)|RegisterSclspconfFieldSclpdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbe)&^RegisterSclspconfFieldSclpdenMask)
	}
}

const (
	RegisterSclspconfFieldSdapdenShift = 7
	RegisterSclspconfFieldSdapdenMask  = 0x80
)

// GetSdapden The power down enable bit for the I2C output SDA line. 1: Power down. 0: Not power down. Set reg_sda_force_out and reg_sda_pd_en to 1 to stretch SDA low.
func (r *RegisterSclspconfType) GetSdapden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSdapdenMask) != 0
}

// SetSdapden The power down enable bit for the I2C output SDA line. 1: Power down. 0: Not power down. Set reg_sda_force_out and reg_sda_pd_en to 1 to stretch SDA low.
func (r *RegisterSclspconfType) SetSdapden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e)|RegisterSclspconfFieldSdapdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e)&^RegisterSclspconfFieldSdapdenMask)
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSclstretchconfType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSclstretchconfType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3400)|(uint32(value)<<RegisterSclstretchconfFieldStretchprotectnumShift))
}

const (
	RegisterSclstretchconfFieldSlavesclstretchenShift = 10
	RegisterSclstretchconfFieldSlavesclstretchenMask  = 0x400
)

// GetSlavesclstretchen The enable bit for slave SCL stretch function. 1: Enable. 0: Disable. The SCL output line will be stretched low when reg_slave_scl_stretch_en is 1 and stretch event happens. The stretch cause can be seen in reg_stretch_cause.
func (r *RegisterSclstretchconfType) GetSlavesclstretchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavesclstretchenMask) != 0
}

// SetSlavesclstretchen The enable bit for slave SCL stretch function. 1: Enable. 0: Disable. The SCL output line will be stretched low when reg_slave_scl_stretch_en is 1 and stretch event happens. The stretch cause can be seen in reg_stretch_cause.
func (r *RegisterSclstretchconfType) SetSlavesclstretchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33ff)|RegisterSclstretchconfFieldSlavesclstretchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33ff)&^RegisterSclstretchconfFieldSlavesclstretchenMask)
	}
}

const (
	RegisterSclstretchconfFieldSlavesclstretchclrShift = 11
	RegisterSclstretchconfFieldSlavesclstretchclrMask  = 0x800
)

// ClearSlavesclstretchclr Set this bit to clear the I2C slave SCL stretch function.
//
// ClearSlavesclstretchclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSclstretchconfType) ClearSlavesclstretchclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff)|RegisterSclstretchconfFieldSlavesclstretchclrMask)
}

const (
	RegisterSclstretchconfFieldSlavebyteackctlenShift = 12
	RegisterSclstretchconfFieldSlavebyteackctlenMask  = 0x1000
)

// GetSlavebyteackctlen The enable bit for slave to control ACK level function.
func (r *RegisterSclstretchconfType) GetSlavebyteackctlen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavebyteackctlenMask) != 0
}

// SetSlavebyteackctlen The enable bit for slave to control ACK level function.
func (r *RegisterSclstretchconfType) SetSlavebyteackctlen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x27ff)|RegisterSclstretchconfFieldSlavebyteackctlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x27ff)&^RegisterSclstretchconfFieldSlavebyteackctlenMask)
	}
}

const (
	RegisterSclstretchconfFieldSlavebyteacklvlShift = 13
	RegisterSclstretchconfFieldSlavebyteacklvlMask  = 0x2000
)

// GetSlavebyteacklvl Set the ACK level when slave controlling ACK level function enables.
func (r *RegisterSclstretchconfType) GetSlavebyteacklvl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavebyteacklvlMask) != 0
}

// SetSlavebyteacklvl Set the ACK level when slave controlling ACK level function enables.
func (r *RegisterSclstretchconfType) SetSlavebyteacklvl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17ff)|RegisterSclstretchconfFieldSlavebyteacklvlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17ff)&^RegisterSclstretchconfFieldSlavebyteacklvlMask)
	}
}

// RegisterDateType Version register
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

// GetDate This is the the version register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the the version register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterTxfifostartaddrType I2C TXFIFO base address register
type RegisterTxfifostartaddrType uint32

func (r *RegisterTxfifostartaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxfifostartaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxfifostartaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxfifostartaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxfifostartaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxfifostartaddrFieldTxfifostartaddrShift = 0
	RegisterTxfifostartaddrFieldTxfifostartaddrMask  = 0xffffffff
)

// GetTxfifostartaddr This is the I2C txfifo first address.
func (r *RegisterTxfifostartaddrType) GetTxfifostartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTxfifostartaddrFieldTxfifostartaddrMask) >> RegisterTxfifostartaddrFieldTxfifostartaddrShift)
}

// RegisterRxfifostartaddrType I2C RXFIFO base address register
type RegisterRxfifostartaddrType uint32

func (r *RegisterRxfifostartaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxfifostartaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxfifostartaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxfifostartaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxfifostartaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxfifostartaddrFieldRxfifostartaddrShift = 0
	RegisterRxfifostartaddrFieldRxfifostartaddrMask  = 0xffffffff
)

// GetRxfifostartaddr This is the I2C rxfifo first address.
func (r *RegisterRxfifostartaddrType) GetRxfifostartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostartaddrFieldRxfifostartaddrMask) >> RegisterRxfifostartaddrFieldRxfifostartaddrShift)
}
