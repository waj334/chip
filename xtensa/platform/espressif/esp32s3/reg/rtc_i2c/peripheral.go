//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package rtc_i2c

import (
	"unsafe"
	"volatile"
)

var (
	RtcI2c = (*_rtcI2c)(unsafe.Pointer(uintptr(0x60008c00)))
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
	Cmd0           RegisterCmd0Type
	Cmd1           RegisterCmd1Type
	Cmd2           RegisterCmd2Type
	Cmd3           RegisterCmd3Type
	Cmd4           RegisterCmd4Type
	Cmd5           RegisterCmd5Type
	Cmd6           RegisterCmd6Type
	Cmd7           RegisterCmd7Type
	Cmd8           RegisterCmd8Type
	Cmd9           RegisterCmd9Type
	Cmd10          RegisterCmd10Type
	Cmd11          RegisterCmd11Type
	Cmd12          RegisterCmd12Type
	Cmd13          RegisterCmd13Type
	Cmd14          RegisterCmd14Type
	Cmd15          RegisterCmd15Type
	_              [132]byte
	Date           RegisterDateType
}

// RegisterScllowType configure low scl period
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

// GetPeriod time period that scl =0
func (r *RegisterScllowType) GetPeriod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScllowFieldPeriodMask) >> RegisterScllowFieldPeriodShift)
}

// SetPeriod time period that scl =0
func (r *RegisterScllowType) SetPeriod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowFieldPeriodMask)|(uint32(value)<<RegisterScllowFieldPeriodShift))
}

// RegisterCtrlType configure i2c ctrl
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

// GetSdaforceout 1=push pull,0=open drain
func (r *RegisterCtrlType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSdaforceoutMask) != 0
}

// SetSdaforceout 1=push pull,0=open drain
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

// GetSclforceout 1=push pull,0=open drain
func (r *RegisterCtrlType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSclforceoutMask) != 0
}

// SetSclforceout 1=push pull,0=open drain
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

// GetMsmode 1=master,0=slave
func (r *RegisterCtrlType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMsmodeMask) != 0
}

// SetMsmode 1=master,0=slave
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

// GetTransstart force start
func (r *RegisterCtrlType) GetTransstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTransstartMask) != 0
}

// SetTransstart force start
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

// GetTxlsbfirst transit lsb first
func (r *RegisterCtrlType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst transit lsb first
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

// GetRxlsbfirst receive lsb first
func (r *RegisterCtrlType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst receive lsb first
func (r *RegisterCtrlType) SetRxlsbfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRxlsbfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRxlsbfirstMask)
	}
}

const (
	RegisterCtrlFieldI2cctrlclkgateenShift = 29
	RegisterCtrlFieldI2cctrlclkgateenMask  = 0x20000000
)

// GetI2cctrlclkgateen configure i2c ctrl clk enable
func (r *RegisterCtrlType) GetI2cctrlclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldI2cctrlclkgateenMask) != 0
}

// SetI2cctrlclkgateen configure i2c ctrl clk enable
func (r *RegisterCtrlType) SetI2cctrlclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldI2cctrlclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldI2cctrlclkgateenMask)
	}
}

const (
	RegisterCtrlFieldI2cresetShift = 30
	RegisterCtrlFieldI2cresetMask  = 0x40000000
)

// GetI2creset rtc i2c sw reset
func (r *RegisterCtrlType) GetI2creset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldI2cresetMask) != 0
}

// SetI2creset rtc i2c sw reset
func (r *RegisterCtrlType) SetI2creset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldI2cresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldI2cresetMask)
	}
}

const (
	RegisterCtrlFieldI2cclkenShift = 31
	RegisterCtrlFieldI2cclkenMask  = 0x80000000
)

// GetI2cclken rtc i2c reg clk gating
func (r *RegisterCtrlType) GetI2cclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldI2cclkenMask) != 0
}

// SetI2cclken rtc i2c reg clk gating
func (r *RegisterCtrlType) SetI2cclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldI2cclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldI2cclkenMask)
	}
}

// RegisterStatusType get i2c status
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

// GetAckrec ack response
func (r *RegisterStatusType) GetAckrec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldAckrecMask) != 0
}

const (
	RegisterStatusFieldSlaverwShift = 1
	RegisterStatusFieldSlaverwMask  = 0x2
)

// GetSlaverw slave read or write
func (r *RegisterStatusType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSlaverwMask) != 0
}

const (
	RegisterStatusFieldArblostShift = 2
	RegisterStatusFieldArblostMask  = 0x4
)

// GetArblost arbitration is lost
func (r *RegisterStatusType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldArblostMask) != 0
}

const (
	RegisterStatusFieldBusbusyShift = 3
	RegisterStatusFieldBusbusyMask  = 0x8
)

// GetBusbusy bus is busy
func (r *RegisterStatusType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBusbusyMask) != 0
}

const (
	RegisterStatusFieldSlaveaddressedShift = 4
	RegisterStatusFieldSlaveaddressedMask  = 0x10
)

// GetSlaveaddressed slave reg sub address
func (r *RegisterStatusType) GetSlaveaddressed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSlaveaddressedMask) != 0
}

const (
	RegisterStatusFieldBytetransShift = 5
	RegisterStatusFieldBytetransMask  = 0x20
)

// GetBytetrans One byte transit done
func (r *RegisterStatusType) GetBytetrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBytetransMask) != 0
}

const (
	RegisterStatusFieldOpcntShift = 6
	RegisterStatusFieldOpcntMask  = 0xc0
)

// GetOpcnt which operation is working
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

// RegisterToType configure time out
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

// GetTimeout time out threshold
func (r *RegisterToType) GetTimeout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutMask) >> RegisterToFieldTimeoutShift)
}

// SetTimeout time out threshold
func (r *RegisterToType) SetTimeout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutMask)|(uint32(value)<<RegisterToFieldTimeoutShift))
}

// RegisterSlaveaddrType configure slave id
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

// GetAddr10biten i2c 10bit mode enable
func (r *RegisterSlaveaddrType) GetAddr10biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldAddr10bitenMask) != 0
}

// SetAddr10biten i2c 10bit mode enable
func (r *RegisterSlaveaddrType) SetAddr10biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrFieldAddr10bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldAddr10bitenMask)
	}
}

// RegisterSclhighType configure high scl period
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

// GetPeriod time period that scl = 1
func (r *RegisterSclhighType) GetPeriod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighFieldPeriodMask) >> RegisterSclhighFieldPeriodShift)
}

// SetPeriod time period that scl = 1
func (r *RegisterSclhighType) SetPeriod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighFieldPeriodMask)|(uint32(value)<<RegisterSclhighFieldPeriodShift))
}

// RegisterSdadutyType configure sda duty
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

// GetNum time period for SDA to toggle after SCL goes low
func (r *RegisterSdadutyType) GetNum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSdadutyFieldNumMask) >> RegisterSdadutyFieldNumShift)
}

// SetNum time period for SDA to toggle after SCL goes low
func (r *RegisterSdadutyType) SetNum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdadutyFieldNumMask)|(uint32(value)<<RegisterSdadutyFieldNumShift))
}

// RegisterSclstartperiodType configure scl start period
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

// GetSclstartperiod time period for SCL to toggle after I2C start is triggered
func (r *RegisterSclstartperiodType) GetSclstartperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartperiodFieldSclstartperiodMask) >> RegisterSclstartperiodFieldSclstartperiodShift)
}

// SetSclstartperiod time period for SCL to toggle after I2C start is triggered
func (r *RegisterSclstartperiodType) SetSclstartperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartperiodFieldSclstartperiodMask)|(uint32(value)<<RegisterSclstartperiodFieldSclstartperiodShift))
}

// RegisterSclstopperiodType configure scl stop period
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

// GetSclstopperiod time period for SCL to stop after I2C end is triggered
func (r *RegisterSclstopperiodType) GetSclstopperiod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopperiodFieldSclstopperiodMask) >> RegisterSclstopperiodFieldSclstopperiodShift)
}

// SetSclstopperiod time period for SCL to stop after I2C end is triggered
func (r *RegisterSclstopperiodType) SetSclstopperiod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopperiodFieldSclstopperiodMask)|(uint32(value)<<RegisterSclstopperiodFieldSclstopperiodShift))
}

// RegisterIntclrType interrupt clear register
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

// SetSlavetrancompintclr clear slave transit complete interrupt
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

// SetArbitrationlostintclr clear arbitration lost interrupt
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

// SetMastertrancompintclr clear master transit complete interrupt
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

// SetTranscompleteintclr clear transit complete interrupt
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

// SetTimeoutintclr clear time out interrupt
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

// SetAckerrintclr clear ack error interrupt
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

// SetRxdataintclr clear receive data interrupt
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

// SetTxdataintclr clear transit load data complete interrupt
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

// SetDetectstartintclr clear detect start interrupt
func (r *RegisterIntclrType) SetDetectstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDetectstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDetectstartintclrMask)
	}
}

// RegisterIntrawType interrupt raw register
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

// GetSlavetrancompintraw slave transit complete interrupt raw
func (r *RegisterIntrawType) GetSlavetrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavetrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 1
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x2
)

// GetArbitrationlostintraw arbitration lost interrupt raw
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

const (
	RegisterIntrawFieldMastertrancompintrawShift = 2
	RegisterIntrawFieldMastertrancompintrawMask  = 0x4
)

// GetMastertrancompintraw master transit complete interrupt raw
func (r *RegisterIntrawType) GetMastertrancompintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMastertrancompintrawMask) != 0
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 3
	RegisterIntrawFieldTranscompleteintrawMask  = 0x8
)

// GetTranscompleteintraw transit complete interrupt raw
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 4
	RegisterIntrawFieldTimeoutintrawMask  = 0x10
)

// GetTimeoutintraw time out interrupt raw
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

const (
	RegisterIntrawFieldAckerrintrawShift = 5
	RegisterIntrawFieldAckerrintrawMask  = 0x20
)

// GetAckerrintraw ack error interrupt raw
func (r *RegisterIntrawType) GetAckerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAckerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRxdataintrawShift = 6
	RegisterIntrawFieldRxdataintrawMask  = 0x40
)

// GetRxdataintraw receive data interrupt raw
func (r *RegisterIntrawType) GetRxdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxdataintrawMask) != 0
}

const (
	RegisterIntrawFieldTxdataintrawShift = 7
	RegisterIntrawFieldTxdataintrawMask  = 0x80
)

// GetTxdataintraw transit data interrupt raw
func (r *RegisterIntrawType) GetTxdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxdataintrawMask) != 0
}

const (
	RegisterIntrawFieldDetectstartintrawShift = 8
	RegisterIntrawFieldDetectstartintrawMask  = 0x100
)

// GetDetectstartintraw detect start interrupt raw
func (r *RegisterIntrawType) GetDetectstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDetectstartintrawMask) != 0
}

// RegisterIntstType interrupt state register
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

// GetSlavetrancompintst slave transit complete interrupt state
func (r *RegisterIntstType) GetSlavetrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSlavetrancompintstMask) != 0
}

const (
	RegisterIntstFieldArbitrationlostintstShift = 1
	RegisterIntstFieldArbitrationlostintstMask  = 0x2
)

// GetArbitrationlostintst arbitration lost interrupt state
func (r *RegisterIntstType) GetArbitrationlostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldArbitrationlostintstMask) != 0
}

const (
	RegisterIntstFieldMastertrancompintstShift = 2
	RegisterIntstFieldMastertrancompintstMask  = 0x4
)

// GetMastertrancompintst master transit complete interrupt state
func (r *RegisterIntstType) GetMastertrancompintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldMastertrancompintstMask) != 0
}

const (
	RegisterIntstFieldTranscompleteintstShift = 3
	RegisterIntstFieldTranscompleteintstMask  = 0x8
)

// GetTranscompleteintst transit complete interrupt state
func (r *RegisterIntstType) GetTranscompleteintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTranscompleteintstMask) != 0
}

const (
	RegisterIntstFieldTimeoutintstShift = 4
	RegisterIntstFieldTimeoutintstMask  = 0x10
)

// GetTimeoutintst time out interrupt state
func (r *RegisterIntstType) GetTimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimeoutintstMask) != 0
}

const (
	RegisterIntstFieldAckerrintstShift = 5
	RegisterIntstFieldAckerrintstMask  = 0x20
)

// GetAckerrintst ack error interrupt state
func (r *RegisterIntstType) GetAckerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAckerrintstMask) != 0
}

const (
	RegisterIntstFieldRxdataintstShift = 6
	RegisterIntstFieldRxdataintstMask  = 0x40
)

// GetRxdataintst receive data interrupt state
func (r *RegisterIntstType) GetRxdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxdataintstMask) != 0
}

const (
	RegisterIntstFieldTxdataintstShift = 7
	RegisterIntstFieldTxdataintstMask  = 0x80
)

// GetTxdataintst transit data interrupt state
func (r *RegisterIntstType) GetTxdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxdataintstMask) != 0
}

const (
	RegisterIntstFieldDetectstartintstShift = 8
	RegisterIntstFieldDetectstartintstMask  = 0x100
)

// GetDetectstartintst detect start interrupt state
func (r *RegisterIntstType) GetDetectstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDetectstartintstMask) != 0
}

// RegisterIntenaType interrupt enable register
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

// GetSlavetrancompintena enable slave transit complete interrupt
func (r *RegisterIntenaType) GetSlavetrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavetrancompintenaMask) != 0
}

// SetSlavetrancompintena enable slave transit complete interrupt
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

// GetArbitrationlostintena enable arbitration lost interrupt
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena enable arbitration lost interrupt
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

// GetMastertrancompintena enable master transit complete interrupt
func (r *RegisterIntenaType) GetMastertrancompintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMastertrancompintenaMask) != 0
}

// SetMastertrancompintena enable master transit complete interrupt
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

// GetTranscompleteintena enable transit complete interrupt
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena enable transit complete interrupt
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

// GetTimeoutintena enable time out interrupt
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena enable time out interrupt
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

// GetAckerrintena enable eack error interrupt
func (r *RegisterIntenaType) GetAckerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAckerrintenaMask) != 0
}

// SetAckerrintena enable eack error interrupt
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

// GetRxdataintena enable receive data interrupt
func (r *RegisterIntenaType) GetRxdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxdataintenaMask) != 0
}

// SetRxdataintena enable receive data interrupt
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

// GetTxdataintena enable transit data interrupt
func (r *RegisterIntenaType) GetTxdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxdataintenaMask) != 0
}

// SetTxdataintena enable transit data interrupt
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

// GetDetectstartintena enable detect start interrupt
func (r *RegisterIntenaType) GetDetectstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDetectstartintenaMask) != 0
}

// SetDetectstartintena enable detect start interrupt
func (r *RegisterIntenaType) SetDetectstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDetectstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDetectstartintenaMask)
	}
}

// RegisterDataType get i2c data status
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
	RegisterDataFieldI2crdataShift = 0
	RegisterDataFieldI2crdataMask  = 0xff
)

// GetI2crdata data received
func (r *RegisterDataType) GetI2crdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldI2crdataMask) >> RegisterDataFieldI2crdataShift)
}

const (
	RegisterDataFieldSlavetxdataShift = 8
	RegisterDataFieldSlavetxdataMask  = 0xff00
)

// GetSlavetxdata data sent by slave
func (r *RegisterDataType) GetSlavetxdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldSlavetxdataMask) >> RegisterDataFieldSlavetxdataShift)
}

// SetSlavetxdata data sent by slave
func (r *RegisterDataType) SetSlavetxdata(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldSlavetxdataMask)|(uint32(value)<<RegisterDataFieldSlavetxdataShift))
}

const (
	RegisterDataFieldI2cdoneShift = 31
	RegisterDataFieldI2cdoneMask  = 0x80000000
)

// GetI2cdone i2c done
func (r *RegisterDataType) GetI2cdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldI2cdoneMask) != 0
}

// RegisterCmd0Type i2c commond0 register
type RegisterCmd0Type uint32

func (r *RegisterCmd0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd0FieldCommand0Shift = 0
	RegisterCmd0FieldCommand0Mask  = 0x3fff
)

// GetCommand0 command0
func (r *RegisterCmd0Type) GetCommand0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd0FieldCommand0Mask) >> RegisterCmd0FieldCommand0Shift)
}

// SetCommand0 command0
func (r *RegisterCmd0Type) SetCommand0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd0FieldCommand0Mask)|(uint32(value)<<RegisterCmd0FieldCommand0Shift))
}

const (
	RegisterCmd0FieldCommand0doneShift = 31
	RegisterCmd0FieldCommand0doneMask  = 0x80000000
)

// GetCommand0done command0_done
func (r *RegisterCmd0Type) GetCommand0done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd0FieldCommand0doneMask) != 0
}

// RegisterCmd1Type i2c commond1 register
type RegisterCmd1Type uint32

func (r *RegisterCmd1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd1FieldCommand1Shift = 0
	RegisterCmd1FieldCommand1Mask  = 0x3fff
)

// GetCommand1 command1
func (r *RegisterCmd1Type) GetCommand1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd1FieldCommand1Mask) >> RegisterCmd1FieldCommand1Shift)
}

// SetCommand1 command1
func (r *RegisterCmd1Type) SetCommand1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd1FieldCommand1Mask)|(uint32(value)<<RegisterCmd1FieldCommand1Shift))
}

const (
	RegisterCmd1FieldCommand1doneShift = 31
	RegisterCmd1FieldCommand1doneMask  = 0x80000000
)

// GetCommand1done command1_done
func (r *RegisterCmd1Type) GetCommand1done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd1FieldCommand1doneMask) != 0
}

// RegisterCmd2Type i2c commond2 register
type RegisterCmd2Type uint32

func (r *RegisterCmd2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd2FieldCommand2Shift = 0
	RegisterCmd2FieldCommand2Mask  = 0x3fff
)

// GetCommand2 command2
func (r *RegisterCmd2Type) GetCommand2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd2FieldCommand2Mask) >> RegisterCmd2FieldCommand2Shift)
}

// SetCommand2 command2
func (r *RegisterCmd2Type) SetCommand2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd2FieldCommand2Mask)|(uint32(value)<<RegisterCmd2FieldCommand2Shift))
}

const (
	RegisterCmd2FieldCommand2doneShift = 31
	RegisterCmd2FieldCommand2doneMask  = 0x80000000
)

// GetCommand2done command2_done
func (r *RegisterCmd2Type) GetCommand2done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd2FieldCommand2doneMask) != 0
}

// RegisterCmd3Type i2c commond3 register
type RegisterCmd3Type uint32

func (r *RegisterCmd3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd3FieldCommand3Shift = 0
	RegisterCmd3FieldCommand3Mask  = 0x3fff
)

// GetCommand3 command3
func (r *RegisterCmd3Type) GetCommand3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd3FieldCommand3Mask) >> RegisterCmd3FieldCommand3Shift)
}

// SetCommand3 command3
func (r *RegisterCmd3Type) SetCommand3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd3FieldCommand3Mask)|(uint32(value)<<RegisterCmd3FieldCommand3Shift))
}

const (
	RegisterCmd3FieldCommand3doneShift = 31
	RegisterCmd3FieldCommand3doneMask  = 0x80000000
)

// GetCommand3done command3_done
func (r *RegisterCmd3Type) GetCommand3done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd3FieldCommand3doneMask) != 0
}

// RegisterCmd4Type i2c commond4 register
type RegisterCmd4Type uint32

func (r *RegisterCmd4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd4FieldCommand4Shift = 0
	RegisterCmd4FieldCommand4Mask  = 0x3fff
)

// GetCommand4 command4
func (r *RegisterCmd4Type) GetCommand4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd4FieldCommand4Mask) >> RegisterCmd4FieldCommand4Shift)
}

// SetCommand4 command4
func (r *RegisterCmd4Type) SetCommand4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd4FieldCommand4Mask)|(uint32(value)<<RegisterCmd4FieldCommand4Shift))
}

const (
	RegisterCmd4FieldCommand4doneShift = 31
	RegisterCmd4FieldCommand4doneMask  = 0x80000000
)

// GetCommand4done command4_done
func (r *RegisterCmd4Type) GetCommand4done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd4FieldCommand4doneMask) != 0
}

// RegisterCmd5Type i2c commond5_register
type RegisterCmd5Type uint32

func (r *RegisterCmd5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd5FieldCommand5Shift = 0
	RegisterCmd5FieldCommand5Mask  = 0x3fff
)

// GetCommand5 command5
func (r *RegisterCmd5Type) GetCommand5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd5FieldCommand5Mask) >> RegisterCmd5FieldCommand5Shift)
}

// SetCommand5 command5
func (r *RegisterCmd5Type) SetCommand5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd5FieldCommand5Mask)|(uint32(value)<<RegisterCmd5FieldCommand5Shift))
}

const (
	RegisterCmd5FieldCommand5doneShift = 31
	RegisterCmd5FieldCommand5doneMask  = 0x80000000
)

// GetCommand5done command5_done
func (r *RegisterCmd5Type) GetCommand5done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd5FieldCommand5doneMask) != 0
}

// RegisterCmd6Type i2c commond6 register
type RegisterCmd6Type uint32

func (r *RegisterCmd6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd6FieldCommand6Shift = 0
	RegisterCmd6FieldCommand6Mask  = 0x3fff
)

// GetCommand6 command6
func (r *RegisterCmd6Type) GetCommand6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd6FieldCommand6Mask) >> RegisterCmd6FieldCommand6Shift)
}

// SetCommand6 command6
func (r *RegisterCmd6Type) SetCommand6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd6FieldCommand6Mask)|(uint32(value)<<RegisterCmd6FieldCommand6Shift))
}

const (
	RegisterCmd6FieldCommand6doneShift = 31
	RegisterCmd6FieldCommand6doneMask  = 0x80000000
)

// GetCommand6done command6_done
func (r *RegisterCmd6Type) GetCommand6done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd6FieldCommand6doneMask) != 0
}

// RegisterCmd7Type i2c commond7 register
type RegisterCmd7Type uint32

func (r *RegisterCmd7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd7FieldCommand7Shift = 0
	RegisterCmd7FieldCommand7Mask  = 0x3fff
)

// GetCommand7 command7
func (r *RegisterCmd7Type) GetCommand7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd7FieldCommand7Mask) >> RegisterCmd7FieldCommand7Shift)
}

// SetCommand7 command7
func (r *RegisterCmd7Type) SetCommand7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd7FieldCommand7Mask)|(uint32(value)<<RegisterCmd7FieldCommand7Shift))
}

const (
	RegisterCmd7FieldCommand7doneShift = 31
	RegisterCmd7FieldCommand7doneMask  = 0x80000000
)

// GetCommand7done command7_done
func (r *RegisterCmd7Type) GetCommand7done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd7FieldCommand7doneMask) != 0
}

// RegisterCmd8Type i2c commond8 register
type RegisterCmd8Type uint32

func (r *RegisterCmd8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd8FieldCommand8Shift = 0
	RegisterCmd8FieldCommand8Mask  = 0x3fff
)

// GetCommand8 command8
func (r *RegisterCmd8Type) GetCommand8() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd8FieldCommand8Mask) >> RegisterCmd8FieldCommand8Shift)
}

// SetCommand8 command8
func (r *RegisterCmd8Type) SetCommand8(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd8FieldCommand8Mask)|(uint32(value)<<RegisterCmd8FieldCommand8Shift))
}

const (
	RegisterCmd8FieldCommand8doneShift = 31
	RegisterCmd8FieldCommand8doneMask  = 0x80000000
)

// GetCommand8done command8_done
func (r *RegisterCmd8Type) GetCommand8done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd8FieldCommand8doneMask) != 0
}

// RegisterCmd9Type i2c commond9 register
type RegisterCmd9Type uint32

func (r *RegisterCmd9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd9FieldCommand9Shift = 0
	RegisterCmd9FieldCommand9Mask  = 0x3fff
)

// GetCommand9 command9
func (r *RegisterCmd9Type) GetCommand9() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd9FieldCommand9Mask) >> RegisterCmd9FieldCommand9Shift)
}

// SetCommand9 command9
func (r *RegisterCmd9Type) SetCommand9(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd9FieldCommand9Mask)|(uint32(value)<<RegisterCmd9FieldCommand9Shift))
}

const (
	RegisterCmd9FieldCommand9doneShift = 31
	RegisterCmd9FieldCommand9doneMask  = 0x80000000
)

// GetCommand9done command9_done
func (r *RegisterCmd9Type) GetCommand9done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd9FieldCommand9doneMask) != 0
}

// RegisterCmd10Type i2c commond10 register
type RegisterCmd10Type uint32

func (r *RegisterCmd10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd10FieldCommand10Shift = 0
	RegisterCmd10FieldCommand10Mask  = 0x3fff
)

// GetCommand10 command10
func (r *RegisterCmd10Type) GetCommand10() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd10FieldCommand10Mask) >> RegisterCmd10FieldCommand10Shift)
}

// SetCommand10 command10
func (r *RegisterCmd10Type) SetCommand10(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd10FieldCommand10Mask)|(uint32(value)<<RegisterCmd10FieldCommand10Shift))
}

const (
	RegisterCmd10FieldCommand10doneShift = 31
	RegisterCmd10FieldCommand10doneMask  = 0x80000000
)

// GetCommand10done command10_done
func (r *RegisterCmd10Type) GetCommand10done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd10FieldCommand10doneMask) != 0
}

// RegisterCmd11Type i2c commond11 register
type RegisterCmd11Type uint32

func (r *RegisterCmd11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd11FieldCommand11Shift = 0
	RegisterCmd11FieldCommand11Mask  = 0x3fff
)

// GetCommand11 command11
func (r *RegisterCmd11Type) GetCommand11() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd11FieldCommand11Mask) >> RegisterCmd11FieldCommand11Shift)
}

// SetCommand11 command11
func (r *RegisterCmd11Type) SetCommand11(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd11FieldCommand11Mask)|(uint32(value)<<RegisterCmd11FieldCommand11Shift))
}

const (
	RegisterCmd11FieldCommand11doneShift = 31
	RegisterCmd11FieldCommand11doneMask  = 0x80000000
)

// GetCommand11done command11_done
func (r *RegisterCmd11Type) GetCommand11done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd11FieldCommand11doneMask) != 0
}

// RegisterCmd12Type i2c commond12 register
type RegisterCmd12Type uint32

func (r *RegisterCmd12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd12FieldCommand12Shift = 0
	RegisterCmd12FieldCommand12Mask  = 0x3fff
)

// GetCommand12 command12
func (r *RegisterCmd12Type) GetCommand12() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd12FieldCommand12Mask) >> RegisterCmd12FieldCommand12Shift)
}

// SetCommand12 command12
func (r *RegisterCmd12Type) SetCommand12(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd12FieldCommand12Mask)|(uint32(value)<<RegisterCmd12FieldCommand12Shift))
}

const (
	RegisterCmd12FieldCommand12doneShift = 31
	RegisterCmd12FieldCommand12doneMask  = 0x80000000
)

// GetCommand12done command12_done
func (r *RegisterCmd12Type) GetCommand12done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd12FieldCommand12doneMask) != 0
}

// RegisterCmd13Type i2c commond13 register
type RegisterCmd13Type uint32

func (r *RegisterCmd13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd13FieldCommand13Shift = 0
	RegisterCmd13FieldCommand13Mask  = 0x3fff
)

// GetCommand13 command13
func (r *RegisterCmd13Type) GetCommand13() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd13FieldCommand13Mask) >> RegisterCmd13FieldCommand13Shift)
}

// SetCommand13 command13
func (r *RegisterCmd13Type) SetCommand13(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd13FieldCommand13Mask)|(uint32(value)<<RegisterCmd13FieldCommand13Shift))
}

const (
	RegisterCmd13FieldCommand13doneShift = 31
	RegisterCmd13FieldCommand13doneMask  = 0x80000000
)

// GetCommand13done command13_done
func (r *RegisterCmd13Type) GetCommand13done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd13FieldCommand13doneMask) != 0
}

// RegisterCmd14Type i2c commond14 register
type RegisterCmd14Type uint32

func (r *RegisterCmd14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd14FieldCommand14Shift = 0
	RegisterCmd14FieldCommand14Mask  = 0x3fff
)

// GetCommand14 command14
func (r *RegisterCmd14Type) GetCommand14() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd14FieldCommand14Mask) >> RegisterCmd14FieldCommand14Shift)
}

// SetCommand14 command14
func (r *RegisterCmd14Type) SetCommand14(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd14FieldCommand14Mask)|(uint32(value)<<RegisterCmd14FieldCommand14Shift))
}

const (
	RegisterCmd14FieldCommand14doneShift = 31
	RegisterCmd14FieldCommand14doneMask  = 0x80000000
)

// GetCommand14done command14_done
func (r *RegisterCmd14Type) GetCommand14done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd14FieldCommand14doneMask) != 0
}

// RegisterCmd15Type i2c commond15 register
type RegisterCmd15Type uint32

func (r *RegisterCmd15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmd15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmd15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmd15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmd15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmd15FieldCommand15Shift = 0
	RegisterCmd15FieldCommand15Mask  = 0x3fff
)

// GetCommand15 command15
func (r *RegisterCmd15Type) GetCommand15() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmd15FieldCommand15Mask) >> RegisterCmd15FieldCommand15Shift)
}

// SetCommand15 command15
func (r *RegisterCmd15Type) SetCommand15(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmd15FieldCommand15Mask)|(uint32(value)<<RegisterCmd15FieldCommand15Shift))
}

const (
	RegisterCmd15FieldCommand15doneShift = 31
	RegisterCmd15FieldCommand15doneMask  = 0x80000000
)

// GetCommand15done command15_done
func (r *RegisterCmd15Type) GetCommand15done() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmd15FieldCommand15doneMask) != 0
}

// RegisterDateType version register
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
	RegisterDateFieldI2cdateShift = 0
	RegisterDateFieldI2cdateMask  = 0xfffffff
)

// GetI2cdate version
func (r *RegisterDateType) GetI2cdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldI2cdateMask) >> RegisterDateFieldI2cdateShift)
}

// SetI2cdate version
func (r *RegisterDateType) SetI2cdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldI2cdateMask)|(uint32(value)<<RegisterDateFieldI2cdateShift))
}
