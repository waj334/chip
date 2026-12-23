//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package i2c0

import (
	"unsafe"
	"volatile"
)

var (
	I2c0 = (*_i2c0)(unsafe.Pointer(uintptr(0x3ff53000)))
	I2c1 = (*_i2c0)(unsafe.Pointer(uintptr(0x3ff67000)))

	Instances = [2]*_i2c0{
		I2c0,
		I2c1,
	}
)

type _i2c0 struct {
	Scllowperiod   RegisterScllowperiodType
	Ctr            RegisterCtrType
	Sr             RegisterSrType
	To             RegisterToType
	Slaveaddr      RegisterSlaveaddrType
	Rxfifost       RegisterRxfifostType
	Fifoconf       RegisterFifoconfType
	Data           RegisterDataType
	Intraw         RegisterIntrawType
	Intclr         RegisterIntclrType
	Intena         RegisterIntenaType
	Intstatus      RegisterIntstatusType
	Sdahold        RegisterSdaholdType
	Sdasample      RegisterSdasampleType
	Sclhighperiod  RegisterSclhighperiodType
	_              [4]byte
	Sclstarthold   RegisterSclstartholdType
	Sclrstartsetup RegisterSclrstartsetupType
	Sclstophold    RegisterSclstopholdType
	Sclstopsetup   RegisterSclstopsetupType
	Sclfiltercfg   RegisterSclfiltercfgType
	Sdafiltercfg   RegisterSdafiltercfgType
	Comd           [16]RegisterComdType
	_              [96]byte
	Date           RegisterDateType
	_              [4]byte
	Fifostartaddr  RegisterFifostartaddrType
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
	RegisterScllowperiodFieldScllowperiodMask  = 0x3fff
)

// GetScllowperiod This register is used to configure the low level width of SCL clock.
func (r *RegisterScllowperiodType) GetScllowperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScllowperiodFieldScllowperiodMask) >> RegisterScllowperiodFieldScllowperiodShift)
}

// SetScllowperiod This register is used to configure the low level width of SCL clock.
func (r *RegisterScllowperiodType) SetScllowperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowperiodFieldScllowperiodMask)|(uint32(value)<<RegisterScllowperiodFieldScllowperiodShift))
}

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

// GetSdaforceout 1: normally ouput sda data 0: exchange the function of sda_o and sda_oe (sda_o is the original internal output sda signal sda_oe is the enable bit for the internal output sda signal)
func (r *RegisterCtrType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSdaforceoutMask) != 0
}

// SetSdaforceout 1: normally ouput sda data 0: exchange the function of sda_o and sda_oe (sda_o is the original internal output sda signal sda_oe is the enable bit for the internal output sda signal)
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

// GetSclforceout 1: normally ouput scl clock 0: exchange the function of scl_o and scl_oe (scl_o is the original internal output scl signal scl_oe is the enable bit for the internal output scl signal)
func (r *RegisterCtrType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSclforceoutMask) != 0
}

// SetSclforceout 1: normally ouput scl clock 0: exchange the function of scl_o and scl_oe (scl_o is the original internal output scl signal scl_oe is the enable bit for the internal output scl signal)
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

// GetSamplescllevel Set this bit to sample data in SCL low level. clear this bit to sample data in SCL high level.
func (r *RegisterCtrType) GetSamplescllevel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSamplescllevelMask) != 0
}

// SetSamplescllevel Set this bit to sample data in SCL low level. clear this bit to sample data in SCL high level.
func (r *RegisterCtrType) SetSamplescllevel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldSamplescllevelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldSamplescllevelMask)
	}
}

const (
	RegisterCtrFieldMsmodeShift = 4
	RegisterCtrFieldMsmodeMask  = 0x10
)

// GetMsmode Set this bit to configure the module as i2c master clear this bit to configure the module as i2c slave.
func (r *RegisterCtrType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldMsmodeMask) != 0
}

// SetMsmode Set this bit to configure the module as i2c master clear this bit to configure the module as i2c slave.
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

// GetTransstart Set this bit to start sending data in txfifo.
func (r *RegisterCtrType) GetTransstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTransstartMask) != 0
}

// SetTransstart Set this bit to start sending data in txfifo.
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

// GetTxlsbfirst This bit is used to control the sending mode for data need to be send. 1: receive data from most significant bit 0: receive data from least significant bit
func (r *RegisterCtrType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst This bit is used to control the sending mode for data need to be send. 1: receive data from most significant bit 0: receive data from least significant bit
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

// GetRxlsbfirst This bit is used to control the storage mode for received datas. 1: receive data from most significant bit 0: receive data from least significant bit
func (r *RegisterCtrType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst This bit is used to control the storage mode for received datas. 1: receive data from most significant bit 0: receive data from least significant bit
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

// GetClken This is the clock gating control bit for reading or writing registers.
func (r *RegisterCtrType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldClkenMask) != 0
}

// SetClken This is the clock gating control bit for reading or writing registers.
func (r *RegisterCtrType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrFieldClkenMask)
	}
}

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
	RegisterSrFieldAckrecShift = 0
	RegisterSrFieldAckrecMask  = 0x1
)

// GetAckrec This register stores the value of ACK bit.
func (r *RegisterSrType) GetAckrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldAckrecMask) != 0
}

const (
	RegisterSrFieldSlaverwShift = 1
	RegisterSrFieldSlaverwMask  = 0x2
)

// GetSlaverw when in slave mode 1: master read slave 0: master write slave.
func (r *RegisterSrType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaverwMask) != 0
}

const (
	RegisterSrFieldTimeoutShift = 2
	RegisterSrFieldTimeoutMask  = 0x4
)

// GetTimeout when I2C takes more than time_out_reg clocks to receive a data then this register changes to high level.
func (r *RegisterSrType) GetTimeout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTimeoutMask) != 0
}

const (
	RegisterSrFieldArblostShift = 3
	RegisterSrFieldArblostMask  = 0x8
)

// GetArblost when I2C lost control of SDA line this register changes to high level.
func (r *RegisterSrType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldArblostMask) != 0
}

const (
	RegisterSrFieldBusbusyShift = 4
	RegisterSrFieldBusbusyMask  = 0x10
)

// GetBusbusy 1:I2C bus is busy transferring data. 0:I2C bus is in idle state.
func (r *RegisterSrType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBusbusyMask) != 0
}

const (
	RegisterSrFieldSlaveaddressedShift = 5
	RegisterSrFieldSlaveaddressedMask  = 0x20
)

// GetSlaveaddressed when configured as i2c slave and the address send by master is equal to slave's address then this bit will be high level.
func (r *RegisterSrType) GetSlaveaddressed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaveaddressedMask) != 0
}

const (
	RegisterSrFieldBytetransShift = 6
	RegisterSrFieldBytetransMask  = 0x40
)

// GetBytetrans This register changes to high level when one byte is transferred.
func (r *RegisterSrType) GetBytetrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBytetransMask) != 0
}

const (
	RegisterSrFieldRxfifocntShift = 8
	RegisterSrFieldRxfifocntMask  = 0x3f00
)

// GetRxfifocnt This register represent the amount of data need to send.
func (r *RegisterSrType) GetRxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRxfifocntMask) >> RegisterSrFieldRxfifocntShift)
}

const (
	RegisterSrFieldTxfifocntShift = 18
	RegisterSrFieldTxfifocntMask  = 0xfc0000
)

// GetTxfifocnt This register stores the amount of received data in ram.
func (r *RegisterSrType) GetTxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTxfifocntMask) >> RegisterSrFieldTxfifocntShift)
}

const (
	RegisterSrFieldSclmainstatelastShift = 24
	RegisterSrFieldSclmainstatelastMask  = 0x7000000
)

// GetSclmainstatelast This register stores the value of state machine for i2c module. 3'h0: SCL_MAIN_IDLE 3'h1: SCL_ADDRESS_SHIFT 3'h2: SCL_ACK_ADDRESS 3'h3: SCL_RX_DATA 3'h4 SCL_TX_DATA 3'h5:SCL_SEND_ACK 3'h6:SCL_WAIT_ACK
func (r *RegisterSrType) GetSclmainstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclmainstatelastMask) >> RegisterSrFieldSclmainstatelastShift)
}

const (
	RegisterSrFieldSclstatelastShift = 28
	RegisterSrFieldSclstatelastMask  = 0x70000000
)

// GetSclstatelast This register stores the value of state machine to produce SCL. 3'h0: SCL_IDLE 3'h1:SCL_START 3'h2:SCL_LOW_EDGE 3'h3: SCL_LOW 3'h4:SCL_HIGH_EDGE 3'h5:SCL_HIGH 3'h6:SCL_STOP
func (r *RegisterSrType) GetSclstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclstatelastMask) >> RegisterSrFieldSclstatelastShift)
}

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

// GetTimeout This register is used to configure the max clock number of receiving a data.
func (r *RegisterToType) GetTimeout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutMask) >> RegisterToFieldTimeoutShift)
}

// SetTimeout This register is used to configure the max clock number of receiving a data.
func (r *RegisterToType) SetTimeout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutMask)|(uint32(value)<<RegisterToFieldTimeoutShift))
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

// GetSlaveaddr when configured as i2c slave this register is used to configure slave's address.
func (r *RegisterSlaveaddrType) GetSlaveaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldSlaveaddrMask) >> RegisterSlaveaddrFieldSlaveaddrShift)
}

// SetSlaveaddr when configured as i2c slave this register is used to configure slave's address.
func (r *RegisterSlaveaddrType) SetSlaveaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldSlaveaddrMask)|(uint32(value)<<RegisterSlaveaddrFieldSlaveaddrShift))
}

const (
	RegisterSlaveaddrFieldAddr10bitenShift = 31
	RegisterSlaveaddrFieldAddr10bitenMask  = 0x80000000
)

// GetAddr10biten This register is used to enable slave 10bit address mode.
func (r *RegisterSlaveaddrType) GetAddr10biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldAddr10bitenMask) != 0
}

// SetAddr10biten This register is used to enable slave 10bit address mode.
func (r *RegisterSlaveaddrType) SetAddr10biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrFieldAddr10bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldAddr10bitenMask)
	}
}

type RegisterRxfifostType uint32

func (r *RegisterRxfifostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxfifostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxfifostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxfifostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxfifostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxfifostFieldRxfifostartaddrShift = 0
	RegisterRxfifostFieldRxfifostartaddrMask  = 0x1f
)

// GetRxfifostartaddr This is the offset address of the last receiving data as described in nonfifo_rx_thres_register.
func (r *RegisterRxfifostType) GetRxfifostartaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostFieldRxfifostartaddrMask) >> RegisterRxfifostFieldRxfifostartaddrShift)
}

const (
	RegisterRxfifostFieldRxfifoendaddrShift = 5
	RegisterRxfifostFieldRxfifoendaddrMask  = 0x3e0
)

// GetRxfifoendaddr This is the offset address of the first receiving data as described in nonfifo_rx_thres_register.
func (r *RegisterRxfifostType) GetRxfifoendaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostFieldRxfifoendaddrMask) >> RegisterRxfifostFieldRxfifoendaddrShift)
}

const (
	RegisterRxfifostFieldTxfifostartaddrShift = 10
	RegisterRxfifostFieldTxfifostartaddrMask  = 0x7c00
)

// GetTxfifostartaddr This is the offset address of the first sending data as described in nonfifo_tx_thres register.
func (r *RegisterRxfifostType) GetTxfifostartaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostFieldTxfifostartaddrMask) >> RegisterRxfifostFieldTxfifostartaddrShift)
}

const (
	RegisterRxfifostFieldTxfifoendaddrShift = 15
	RegisterRxfifostFieldTxfifoendaddrMask  = 0xf8000
)

// GetTxfifoendaddr This is the offset address of the last sending data as described in nonfifo_tx_thres register.
func (r *RegisterRxfifostType) GetTxfifoendaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostFieldTxfifoendaddrMask) >> RegisterRxfifostFieldTxfifoendaddrShift)
}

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
	RegisterFifoconfFieldRxfifofullthrhdShift = 0
	RegisterFifoconfFieldRxfifofullthrhdMask  = 0x1f
)

func (r *RegisterFifoconfType) GetRxfifofullthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifofullthrhdMask) >> RegisterFifoconfFieldRxfifofullthrhdShift)
}

func (r *RegisterFifoconfType) SetRxfifofullthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifofullthrhdMask)|(uint32(value)<<RegisterFifoconfFieldRxfifofullthrhdShift))
}

const (
	RegisterFifoconfFieldTxfifoemptythrhdShift = 5
	RegisterFifoconfFieldTxfifoemptythrhdMask  = 0x3e0
)

// GetTxfifoemptythrhd Config txfifo empty threhd value when using apb fifo access
func (r *RegisterFifoconfType) GetTxfifoemptythrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifoemptythrhdMask) >> RegisterFifoconfFieldTxfifoemptythrhdShift)
}

// SetTxfifoemptythrhd Config txfifo empty threhd value when using apb fifo access
func (r *RegisterFifoconfType) SetTxfifoemptythrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifoemptythrhdMask)|(uint32(value)<<RegisterFifoconfFieldTxfifoemptythrhdShift))
}

const (
	RegisterFifoconfFieldNonfifoenShift = 10
	RegisterFifoconfFieldNonfifoenMask  = 0x400
)

// GetNonfifoen Set this bit to enble apb nonfifo access.
func (r *RegisterFifoconfType) GetNonfifoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifoenMask) != 0
}

// SetNonfifoen Set this bit to enble apb nonfifo access.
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

// GetFifoaddrcfgen When this bit is set to 1 then the byte after address represent the offset address of I2C Slave's ram.
func (r *RegisterFifoconfType) GetFifoaddrcfgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoaddrcfgenMask) != 0
}

// SetFifoaddrcfgen When this bit is set to 1 then the byte after address represent the offset address of I2C Slave's ram.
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

// GetRxfiforst Set this bit to reset rx fifo when using apb fifo access.
func (r *RegisterFifoconfType) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfiforstMask) != 0
}

// SetRxfiforst Set this bit to reset rx fifo when using apb fifo access.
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

// GetTxfiforst Set this bit to reset tx fifo when using apb fifo access.
func (r *RegisterFifoconfType) GetTxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfiforstMask) != 0
}

// SetTxfiforst Set this bit to reset tx fifo when using apb fifo access.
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

// GetNonfiforxthres when I2C receives more than nonfifo_rx_thres data it will produce rx_send_full_int_raw interrupt and update the current offset address of the receiving data.
func (r *RegisterFifoconfType) GetNonfiforxthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfiforxthresMask) >> RegisterFifoconfFieldNonfiforxthresShift)
}

// SetNonfiforxthres when I2C receives more than nonfifo_rx_thres data it will produce rx_send_full_int_raw interrupt and update the current offset address of the receiving data.
func (r *RegisterFifoconfType) SetNonfiforxthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldNonfiforxthresMask)|(uint32(value)<<RegisterFifoconfFieldNonfiforxthresShift))
}

const (
	RegisterFifoconfFieldNonfifotxthresShift = 20
	RegisterFifoconfFieldNonfifotxthresMask  = 0x3f00000
)

// GetNonfifotxthres when I2C sends more than nonfifo_tx_thres data it will produce tx_send_empty_int_raw interrupt and update the current offset address of the sending data.
func (r *RegisterFifoconfType) GetNonfifotxthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifotxthresMask) >> RegisterFifoconfFieldNonfifotxthresShift)
}

// SetNonfifotxthres when I2C sends more than nonfifo_tx_thres data it will produce tx_send_empty_int_raw interrupt and update the current offset address of the sending data.
func (r *RegisterFifoconfType) SetNonfifotxthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldNonfifotxthresMask)|(uint32(value)<<RegisterFifoconfFieldNonfifotxthresShift))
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

const (
	RegisterDataFieldFifordataShift = 0
	RegisterDataFieldFifordataMask  = 0xff
)

// GetFifordata The register represent the byte data read from rxfifo when use apb fifo access
func (r *RegisterDataType) GetFifordata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldFifordataMask) >> RegisterDataFieldFifordataShift)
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
	RegisterIntrawFieldRxfifofullintrawShift = 0
	RegisterIntrawFieldRxfifofullintrawMask  = 0x1
)

// GetRxfifofullintraw The raw interrupt status bit for rxfifo full when use apb fifo access.
func (r *RegisterIntrawType) GetRxfifofullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifofullintrawMask) != 0
}

const (
	RegisterIntrawFieldTxfifoemptyintrawShift = 1
	RegisterIntrawFieldTxfifoemptyintrawMask  = 0x2
)

// GetTxfifoemptyintraw The raw interrupt status bit for txfifo empty when use apb fifo access.
func (r *RegisterIntrawType) GetTxfifoemptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifoemptyintrawMask) != 0
}

const (
	RegisterIntrawFieldRxfifoovfintrawShift = 2
	RegisterIntrawFieldRxfifoovfintrawMask  = 0x4
)

// GetRxfifoovfintraw The raw interrupt status bit for receiving data overflow when use apb fifo access.
func (r *RegisterIntrawType) GetRxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoovfintrawMask) != 0
}

const (
	RegisterIntrawFieldEnddetectintrawShift = 3
	RegisterIntrawFieldEnddetectintrawMask  = 0x8
)

// GetEnddetectintraw The raw interrupt status bit for end_detect_int interrupt. when I2C deals with the END command it will produce end_detect_int interrupt.
func (r *RegisterIntrawType) GetEnddetectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldEnddetectintrawMask) != 0
}

const (
	RegisterIntrawFieldSlavetrancompintrawShift = 4
	RegisterIntrawFieldSlavetrancompintrawMask  = 0x10
)

// GetSlavetrancompintraw The raw interrupt status bit for slave_tran_comp_int interrupt. when I2C Slave detectsthe STOP bit it will produce slave_tran_comp_int interrupt.
func (r *RegisterIntrawType) GetSlavetrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavetrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 5
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x20
)

// GetArbitrationlostintraw The raw interrupt status bit for arbitration_lost_int interrupt.when I2C lost the usage right of I2C BUS it will produce arbitration_lost_int interrupt.
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

const (
	RegisterIntrawFieldMastertrancompintrawShift = 6
	RegisterIntrawFieldMastertrancompintrawMask  = 0x40
)

// GetMastertrancompintraw The raw interrupt status bit for master_tra_comp_int interrupt. when I2C Master sends or receives a byte it will produce master_tran_comp_int interrupt.
func (r *RegisterIntrawType) GetMastertrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMastertrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 7
	RegisterIntrawFieldTranscompleteintrawMask  = 0x80
)

// GetTranscompleteintraw The raw interrupt status bit for trans_complete_int interrupt. when I2C Master finished STOP command it will produce trans_complete_int interrupt.
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 8
	RegisterIntrawFieldTimeoutintrawMask  = 0x100
)

// GetTimeoutintraw The raw interrupt status bit for time_out_int interrupt. when I2C takes a lot of time to receive a data it will produce time_out_int interrupt.
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

const (
	RegisterIntrawFieldTransstartintrawShift = 9
	RegisterIntrawFieldTransstartintrawMask  = 0x200
)

// GetTransstartintraw The raw interrupt status bit for trans_start_int interrupt. when I2C sends the START bit it will produce trans_start_int interrupt.
func (r *RegisterIntrawType) GetTransstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTransstartintrawMask) != 0
}

const (
	RegisterIntrawFieldAckerrintrawShift = 10
	RegisterIntrawFieldAckerrintrawMask  = 0x400
)

// GetAckerrintraw The raw interrupt status bit for ack_err_int interrupt. when I2C receives a wrong ACK bit it will produce ack_err_int interrupt..
func (r *RegisterIntrawType) GetAckerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAckerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRxrecfullintrawShift = 11
	RegisterIntrawFieldRxrecfullintrawMask  = 0x800
)

// GetRxrecfullintraw The raw interrupt status bit for rx_rec_full_int interrupt. when I2C receives more data than nonfifo_rx_thres it will produce rx_rec_full_int interrupt.
func (r *RegisterIntrawType) GetRxrecfullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxrecfullintrawMask) != 0
}

const (
	RegisterIntrawFieldTxsendemptyintrawShift = 12
	RegisterIntrawFieldTxsendemptyintrawMask  = 0x1000
)

// GetTxsendemptyintraw The raw interrupt status bit for tx_send_empty_int interrupt.when I2C sends more data than nonfifo_tx_thres it will produce tx_send_empty_int interrupt..
func (r *RegisterIntrawType) GetTxsendemptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxsendemptyintrawMask) != 0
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
	RegisterIntclrFieldRxfifofullintclrShift = 0
	RegisterIntclrFieldRxfifofullintclrMask  = 0x1
)

// SetRxfifofullintclr Set this bit to clear the rxfifo_full_int interrupt.
func (r *RegisterIntclrType) SetRxfifofullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifofullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifofullintclrMask)
	}
}

const (
	RegisterIntclrFieldTxfifoemptyintclrShift = 1
	RegisterIntclrFieldTxfifoemptyintclrMask  = 0x2
)

// SetTxfifoemptyintclr Set this bit to clear the txfifo_empty_int interrupt.
func (r *RegisterIntclrType) SetTxfifoemptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxfifoemptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxfifoemptyintclrMask)
	}
}

const (
	RegisterIntclrFieldRxfifoovfintclrShift = 2
	RegisterIntclrFieldRxfifoovfintclrMask  = 0x4
)

// SetRxfifoovfintclr Set this bit to clear the rxfifo_ovf_int interrupt.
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

// SetEnddetectintclr Set this bit to clear the end_detect_int interrupt.
func (r *RegisterIntclrType) SetEnddetectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldEnddetectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldEnddetectintclrMask)
	}
}

const (
	RegisterIntclrFieldSlavetrancompintclrShift = 4
	RegisterIntclrFieldSlavetrancompintclrMask  = 0x10
)

// SetSlavetrancompintclr Set this bit to clear the slave_tran_comp_int interrupt.
func (r *RegisterIntclrType) SetSlavetrancompintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlavetrancompintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlavetrancompintclrMask)
	}
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 5
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x20
)

// SetArbitrationlostintclr Set this bit to clear the arbitration_lost_int interrupt.
func (r *RegisterIntclrType) SetArbitrationlostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldArbitrationlostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldArbitrationlostintclrMask)
	}
}

const (
	RegisterIntclrFieldMastertrancompintclrShift = 6
	RegisterIntclrFieldMastertrancompintclrMask  = 0x40
)

// SetMastertrancompintclr Set this bit to clear the master_tran_comp interrupt.
func (r *RegisterIntclrType) SetMastertrancompintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldMastertrancompintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldMastertrancompintclrMask)
	}
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 7
	RegisterIntclrFieldTranscompleteintclrMask  = 0x80
)

// SetTranscompleteintclr Set this bit to clear the trans_complete_int interrupt.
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

// SetTimeoutintclr Set this bit to clear the time_out_int interrupt.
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

// SetTransstartintclr Set this bit to clear the trans_start_int interrupt.
func (r *RegisterIntclrType) SetTransstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTransstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTransstartintclrMask)
	}
}

const (
	RegisterIntclrFieldAckerrintclrShift = 10
	RegisterIntclrFieldAckerrintclrMask  = 0x400
)

// SetAckerrintclr Set this bit to clear the ack_err_int interrupt.
func (r *RegisterIntclrType) SetAckerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAckerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAckerrintclrMask)
	}
}

const (
	RegisterIntclrFieldRxrecfullintclrShift = 11
	RegisterIntclrFieldRxrecfullintclrMask  = 0x800
)

// SetRxrecfullintclr Set this bit to clear the rx_rec_full_int interrupt.
func (r *RegisterIntclrType) SetRxrecfullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxrecfullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxrecfullintclrMask)
	}
}

const (
	RegisterIntclrFieldTxsendemptyintclrShift = 12
	RegisterIntclrFieldTxsendemptyintclrMask  = 0x1000
)

// SetTxsendemptyintclr Set this bit to clear the tx_send_empty_int interrupt.
func (r *RegisterIntclrType) SetTxsendemptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxsendemptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxsendemptyintclrMask)
	}
}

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
	RegisterIntenaFieldRxfifofullintenaShift = 0
	RegisterIntenaFieldRxfifofullintenaMask  = 0x1
)

// GetRxfifofullintena The enable bit for rxfifo_full_int interrupt.
func (r *RegisterIntenaType) GetRxfifofullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifofullintenaMask) != 0
}

// SetRxfifofullintena The enable bit for rxfifo_full_int interrupt.
func (r *RegisterIntenaType) SetRxfifofullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifofullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifofullintenaMask)
	}
}

const (
	RegisterIntenaFieldTxfifoemptyintenaShift = 1
	RegisterIntenaFieldTxfifoemptyintenaMask  = 0x2
)

// GetTxfifoemptyintena The enable bit for txfifo_empty_int interrupt.
func (r *RegisterIntenaType) GetTxfifoemptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifoemptyintenaMask) != 0
}

// SetTxfifoemptyintena The enable bit for txfifo_empty_int interrupt.
func (r *RegisterIntenaType) SetTxfifoemptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxfifoemptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxfifoemptyintenaMask)
	}
}

const (
	RegisterIntenaFieldRxfifoovfintenaShift = 2
	RegisterIntenaFieldRxfifoovfintenaMask  = 0x4
)

// GetRxfifoovfintena The enable bit for rxfifo_ovf_int interrupt.
func (r *RegisterIntenaType) GetRxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoovfintenaMask) != 0
}

// SetRxfifoovfintena The enable bit for rxfifo_ovf_int interrupt.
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

// GetEnddetectintena The enable bit for end_detect_int interrupt.
func (r *RegisterIntenaType) GetEnddetectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldEnddetectintenaMask) != 0
}

// SetEnddetectintena The enable bit for end_detect_int interrupt.
func (r *RegisterIntenaType) SetEnddetectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldEnddetectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldEnddetectintenaMask)
	}
}

const (
	RegisterIntenaFieldSlavetrancompintenaShift = 4
	RegisterIntenaFieldSlavetrancompintenaMask  = 0x10
)

// GetSlavetrancompintena The enable bit for slave_tran_comp_int interrupt.
func (r *RegisterIntenaType) GetSlavetrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavetrancompintenaMask) != 0
}

// SetSlavetrancompintena The enable bit for slave_tran_comp_int interrupt.
func (r *RegisterIntenaType) SetSlavetrancompintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlavetrancompintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlavetrancompintenaMask)
	}
}

const (
	RegisterIntenaFieldArbitrationlostintenaShift = 5
	RegisterIntenaFieldArbitrationlostintenaMask  = 0x20
)

// GetArbitrationlostintena The enable bit for arbitration_lost_int interrupt.
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena The enable bit for arbitration_lost_int interrupt.
func (r *RegisterIntenaType) SetArbitrationlostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldArbitrationlostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldArbitrationlostintenaMask)
	}
}

const (
	RegisterIntenaFieldMastertrancompintenaShift = 6
	RegisterIntenaFieldMastertrancompintenaMask  = 0x40
)

// GetMastertrancompintena The enable bit for master_tran_comp_int interrupt.
func (r *RegisterIntenaType) GetMastertrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMastertrancompintenaMask) != 0
}

// SetMastertrancompintena The enable bit for master_tran_comp_int interrupt.
func (r *RegisterIntenaType) SetMastertrancompintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldMastertrancompintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldMastertrancompintenaMask)
	}
}

const (
	RegisterIntenaFieldTranscompleteintenaShift = 7
	RegisterIntenaFieldTranscompleteintenaMask  = 0x80
)

// GetTranscompleteintena The enable bit for trans_complete_int interrupt.
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena The enable bit for trans_complete_int interrupt.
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

// GetTimeoutintena The enable bit for time_out_int interrupt.
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena The enable bit for time_out_int interrupt.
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

// GetTransstartintena The enable bit for trans_start_int interrupt.
func (r *RegisterIntenaType) GetTransstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTransstartintenaMask) != 0
}

// SetTransstartintena The enable bit for trans_start_int interrupt.
func (r *RegisterIntenaType) SetTransstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTransstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTransstartintenaMask)
	}
}

const (
	RegisterIntenaFieldAckerrintenaShift = 10
	RegisterIntenaFieldAckerrintenaMask  = 0x400
)

// GetAckerrintena The enable bit for ack_err_int interrupt.
func (r *RegisterIntenaType) GetAckerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAckerrintenaMask) != 0
}

// SetAckerrintena The enable bit for ack_err_int interrupt.
func (r *RegisterIntenaType) SetAckerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAckerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAckerrintenaMask)
	}
}

const (
	RegisterIntenaFieldRxrecfullintenaShift = 11
	RegisterIntenaFieldRxrecfullintenaMask  = 0x800
)

// GetRxrecfullintena The enable bit for rx_rec_full_int interrupt.
func (r *RegisterIntenaType) GetRxrecfullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxrecfullintenaMask) != 0
}

// SetRxrecfullintena The enable bit for rx_rec_full_int interrupt.
func (r *RegisterIntenaType) SetRxrecfullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxrecfullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxrecfullintenaMask)
	}
}

const (
	RegisterIntenaFieldTxsendemptyintenaShift = 12
	RegisterIntenaFieldTxsendemptyintenaMask  = 0x1000
)

// GetTxsendemptyintena The enable bit for tx_send_empty_int interrupt.
func (r *RegisterIntenaType) GetTxsendemptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxsendemptyintenaMask) != 0
}

// SetTxsendemptyintena The enable bit for tx_send_empty_int interrupt.
func (r *RegisterIntenaType) SetTxsendemptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxsendemptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxsendemptyintenaMask)
	}
}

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
	RegisterIntstatusFieldRxfifofullintstShift = 0
	RegisterIntstatusFieldRxfifofullintstMask  = 0x1
)

// GetRxfifofullintst The masked interrupt status for rxfifo_full_int interrupt.
func (r *RegisterIntstatusType) GetRxfifofullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifofullintstMask) != 0
}

const (
	RegisterIntstatusFieldTxfifoemptyintstShift = 1
	RegisterIntstatusFieldTxfifoemptyintstMask  = 0x2
)

// GetTxfifoemptyintst The masked interrupt status for txfifo_empty_int interrupt.
func (r *RegisterIntstatusType) GetTxfifoemptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxfifoemptyintstMask) != 0
}

const (
	RegisterIntstatusFieldRxfifoovfintstShift = 2
	RegisterIntstatusFieldRxfifoovfintstMask  = 0x4
)

// GetRxfifoovfintst The masked interrupt status for rxfifo_ovf_int interrupt.
func (r *RegisterIntstatusType) GetRxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifoovfintstMask) != 0
}

const (
	RegisterIntstatusFieldEnddetectintstShift = 3
	RegisterIntstatusFieldEnddetectintstMask  = 0x8
)

// GetEnddetectintst The masked interrupt status for end_detect_int interrupt.
func (r *RegisterIntstatusType) GetEnddetectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldEnddetectintstMask) != 0
}

const (
	RegisterIntstatusFieldSlavetrancompintstShift = 4
	RegisterIntstatusFieldSlavetrancompintstMask  = 0x10
)

// GetSlavetrancompintst The masked interrupt status for slave_tran_comp_int interrupt.
func (r *RegisterIntstatusType) GetSlavetrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSlavetrancompintstMask) != 0
}

const (
	RegisterIntstatusFieldArbitrationlostintstShift = 5
	RegisterIntstatusFieldArbitrationlostintstMask  = 0x20
)

// GetArbitrationlostintst The masked interrupt status for arbitration_lost_int interrupt.
func (r *RegisterIntstatusType) GetArbitrationlostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldArbitrationlostintstMask) != 0
}

const (
	RegisterIntstatusFieldMastertrancompintstShift = 6
	RegisterIntstatusFieldMastertrancompintstMask  = 0x40
)

// GetMastertrancompintst The masked interrupt status for master_tran_comp_int interrupt.
func (r *RegisterIntstatusType) GetMastertrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldMastertrancompintstMask) != 0
}

const (
	RegisterIntstatusFieldTranscompleteintstShift = 7
	RegisterIntstatusFieldTranscompleteintstMask  = 0x80
)

// GetTranscompleteintst The masked interrupt status for trans_complete_int interrupt.
func (r *RegisterIntstatusType) GetTranscompleteintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTranscompleteintstMask) != 0
}

const (
	RegisterIntstatusFieldTimeoutintstShift = 8
	RegisterIntstatusFieldTimeoutintstMask  = 0x100
)

// GetTimeoutintst The masked interrupt status for time_out_int interrupt.
func (r *RegisterIntstatusType) GetTimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTimeoutintstMask) != 0
}

const (
	RegisterIntstatusFieldTransstartintstShift = 9
	RegisterIntstatusFieldTransstartintstMask  = 0x200
)

// GetTransstartintst The masked interrupt status for trans_start_int interrupt.
func (r *RegisterIntstatusType) GetTransstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTransstartintstMask) != 0
}

const (
	RegisterIntstatusFieldAckerrintstShift = 10
	RegisterIntstatusFieldAckerrintstMask  = 0x400
)

// GetAckerrintst The masked interrupt status for ack_err_int interrupt.
func (r *RegisterIntstatusType) GetAckerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldAckerrintstMask) != 0
}

const (
	RegisterIntstatusFieldRxrecfullintstShift = 11
	RegisterIntstatusFieldRxrecfullintstMask  = 0x800
)

// GetRxrecfullintst The masked interrupt status for rx_rec_full_int interrupt.
func (r *RegisterIntstatusType) GetRxrecfullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxrecfullintstMask) != 0
}

const (
	RegisterIntstatusFieldTxsendemptyintstShift = 12
	RegisterIntstatusFieldTxsendemptyintstMask  = 0x1000
)

// GetTxsendemptyintst The masked interrupt status for tx_send_empty_int interrupt.
func (r *RegisterIntstatusType) GetTxsendemptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxsendemptyintstMask) != 0
}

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

// GetTime This register is used to configure the clock num I2C used to hold the data after the negedge of SCL.
func (r *RegisterSdaholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdaholdFieldTimeMask) >> RegisterSdaholdFieldTimeShift)
}

// SetTime This register is used to configure the clock num I2C used to hold the data after the negedge of SCL.
func (r *RegisterSdaholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdaholdFieldTimeMask)|(uint32(value)<<RegisterSdaholdFieldTimeShift))
}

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

// GetTime This register is used to configure the clock num I2C used to sample data on SDA after the posedge of SCL
func (r *RegisterSdasampleType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdasampleFieldTimeMask) >> RegisterSdasampleFieldTimeShift)
}

// SetTime This register is used to configure the clock num I2C used to sample data on SDA after the posedge of SCL
func (r *RegisterSdasampleType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdasampleFieldTimeMask)|(uint32(value)<<RegisterSdasampleFieldTimeShift))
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
	RegisterSclhighperiodFieldSclhighperiodMask  = 0x3fff
)

// GetSclhighperiod This register is used to configure the clock num during SCL is low level.
func (r *RegisterSclhighperiodType) GetSclhighperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclhighperiodMask) >> RegisterSclhighperiodFieldSclhighperiodShift)
}

// SetSclhighperiod This register is used to configure the clock num during SCL is low level.
func (r *RegisterSclhighperiodType) SetSclhighperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclhighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclhighperiodShift))
}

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

// GetTime This register is used to configure the clock num between the negedge of SDA and negedge of SCL for start mark.
func (r *RegisterSclstartholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartholdFieldTimeMask) >> RegisterSclstartholdFieldTimeShift)
}

// SetTime This register is used to configure the clock num between the negedge of SDA and negedge of SCL for start mark.
func (r *RegisterSclstartholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartholdFieldTimeMask)|(uint32(value)<<RegisterSclstartholdFieldTimeShift))
}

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

// GetTime This register is used to configure the clock num between the posedge of SCL and the negedge of SDA for restart mark.
func (r *RegisterSclrstartsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclrstartsetupFieldTimeMask) >> RegisterSclrstartsetupFieldTimeShift)
}

// SetTime This register is used to configure the clock num between the posedge of SCL and the negedge of SDA for restart mark.
func (r *RegisterSclrstartsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclrstartsetupFieldTimeMask)|(uint32(value)<<RegisterSclrstartsetupFieldTimeShift))
}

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

// GetTime This register is used to configure the clock num after the STOP bit's posedge.
func (r *RegisterSclstopholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopholdFieldTimeMask) >> RegisterSclstopholdFieldTimeShift)
}

// SetTime This register is used to configure the clock num after the STOP bit's posedge.
func (r *RegisterSclstopholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopholdFieldTimeMask)|(uint32(value)<<RegisterSclstopholdFieldTimeShift))
}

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

// GetTime This register is used to configure the clock num between the posedge of SCL and the posedge of SDA.
func (r *RegisterSclstopsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopsetupFieldTimeMask) >> RegisterSclstopsetupFieldTimeShift)
}

// SetTime This register is used to configure the clock num between the posedge of SCL and the posedge of SDA.
func (r *RegisterSclstopsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopsetupFieldTimeMask)|(uint32(value)<<RegisterSclstopsetupFieldTimeShift))
}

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
	RegisterSclfiltercfgFieldSclfilterthresMask  = 0x7
)

// GetSclfilterthres When input SCL's pulse width is smaller than this register value I2C ignores this pulse.
func (r *RegisterSclfiltercfgType) GetSclfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclfiltercfgFieldSclfilterthresMask) >> RegisterSclfiltercfgFieldSclfilterthresShift)
}

// SetSclfilterthres When input SCL's pulse width is smaller than this register value I2C ignores this pulse.
func (r *RegisterSclfiltercfgType) SetSclfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclfiltercfgFieldSclfilterthresMask)|(uint32(value)<<RegisterSclfiltercfgFieldSclfilterthresShift))
}

const (
	RegisterSclfiltercfgFieldSclfilterenShift = 3
	RegisterSclfiltercfgFieldSclfilterenMask  = 0x8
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
	RegisterSdafiltercfgFieldSdafilterthresMask  = 0x7
)

// GetSdafilterthres When input SCL's pulse width is smaller than this register value I2C ignores this pulse.
func (r *RegisterSdafiltercfgType) GetSdafilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdafiltercfgFieldSdafilterthresMask) >> RegisterSdafiltercfgFieldSdafilterthresShift)
}

// SetSdafilterthres When input SCL's pulse width is smaller than this register value I2C ignores this pulse.
func (r *RegisterSdafiltercfgType) SetSdafilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdafiltercfgFieldSdafilterthresMask)|(uint32(value)<<RegisterSdafiltercfgFieldSdafilterthresShift))
}

const (
	RegisterSdafiltercfgFieldSdafilterenShift = 3
	RegisterSdafiltercfgFieldSdafilterenMask  = 0x8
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

// GetCommand This is the content of command0. It consists of three part. op_code is the command 0: RSTART 1: WRITE 2: READ 3: STOP . 4:END. Byte_num represent the number of data need to be send or data need to be received. ack_check_en ack_exp and ack value are used to control the ack bit.
func (r *RegisterComdType) GetCommand() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommandMask) >> RegisterComdFieldCommandShift)
}

// SetCommand This is the content of command0. It consists of three part. op_code is the command 0: RSTART 1: WRITE 2: READ 3: STOP . 4:END. Byte_num represent the number of data need to be send or data need to be received. ack_check_en ack_exp and ack value are used to control the ack bit.
func (r *RegisterComdType) SetCommand(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommandMask)|(uint32(value)<<RegisterComdFieldCommandShift))
}

const (
	RegisterComdFieldCommanddoneShift = 31
	RegisterComdFieldCommanddoneMask  = 0x80000000
)

// GetCommanddone When command0 is done in I2C Master mode this bit changes to high level.
func (r *RegisterComdType) GetCommanddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommanddoneMask) != 0
}

// SetCommanddone When command0 is done in I2C Master mode this bit changes to high level.
func (r *RegisterComdType) SetCommanddone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterComdFieldCommanddoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommanddoneMask)
	}
}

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

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

type RegisterFifostartaddrType uint32

func (r *RegisterFifostartaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifostartaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifostartaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifostartaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifostartaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
