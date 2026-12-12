//go:build riscv && rv32 && rv32imc && esp32c3

package i2c0

import (
	"unsafe"
	"volatile"
)

var (
	I2c0 = (*_i2c0)(unsafe.Pointer(uintptr(0x60013000)))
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

// RegisterScllowperiodType I2C_SCL_LOW_PERIOD_REG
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

// GetScllowperiod reg_scl_low_period
func (r *RegisterScllowperiodType) GetScllowperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterScllowperiodFieldScllowperiodMask) >> RegisterScllowperiodFieldScllowperiodShift)
}

// SetScllowperiod reg_scl_low_period
func (r *RegisterScllowperiodType) SetScllowperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScllowperiodFieldScllowperiodMask)|(uint32(value)<<RegisterScllowperiodFieldScllowperiodShift))
}

// RegisterCtrType I2C_CTR_REG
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

// GetSdaforceout reg_sda_force_out
func (r *RegisterCtrType) GetSdaforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSdaforceoutMask) != 0
}

// SetSdaforceout reg_sda_force_out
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

// GetSclforceout reg_scl_force_out
func (r *RegisterCtrType) GetSclforceout() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSclforceoutMask) != 0
}

// SetSclforceout reg_scl_force_out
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

// GetSamplescllevel reg_sample_scl_level
func (r *RegisterCtrType) GetSamplescllevel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSamplescllevelMask) != 0
}

// SetSamplescllevel reg_sample_scl_level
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

// GetRxfullacklevel reg_rx_full_ack_level
func (r *RegisterCtrType) GetRxfullacklevel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxfullacklevelMask) != 0
}

// SetRxfullacklevel reg_rx_full_ack_level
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

// GetMsmode reg_ms_mode
func (r *RegisterCtrType) GetMsmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldMsmodeMask) != 0
}

// SetMsmode reg_ms_mode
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

// SetTransstart reg_trans_start
//
// SetTransstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetTransstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldTransstartMask)
}

const (
	RegisterCtrFieldTxlsbfirstShift = 6
	RegisterCtrFieldTxlsbfirstMask  = 0x40
)

// GetTxlsbfirst reg_tx_lsb_first
func (r *RegisterCtrType) GetTxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldTxlsbfirstMask) != 0
}

// SetTxlsbfirst reg_tx_lsb_first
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

// GetRxlsbfirst reg_rx_lsb_first
func (r *RegisterCtrType) GetRxlsbfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRxlsbfirstMask) != 0
}

// SetRxlsbfirst reg_rx_lsb_first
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

// GetClken reg_clk_en
func (r *RegisterCtrType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldClkenMask) != 0
}

// SetClken reg_clk_en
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

// GetArbitrationen reg_arbitration_en
func (r *RegisterCtrType) GetArbitrationen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldArbitrationenMask) != 0
}

// SetArbitrationen reg_arbitration_en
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

// SetFsmrst reg_fsm_rst
//
// SetFsmrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetFsmrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldFsmrstMask)
}

const (
	RegisterCtrFieldConfupgateShift = 11
	RegisterCtrFieldConfupgateMask  = 0x800
)

// SetConfupgate reg_conf_upgate
//
// SetConfupgate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrType) SetConfupgate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x73df)|RegisterCtrFieldConfupgateMask)
}

const (
	RegisterCtrFieldSlvtxautostartenShift = 12
	RegisterCtrFieldSlvtxautostartenMask  = 0x1000
)

// GetSlvtxautostarten reg_slv_tx_auto_start_en
func (r *RegisterCtrType) GetSlvtxautostarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldSlvtxautostartenMask) != 0
}

// SetSlvtxautostarten reg_slv_tx_auto_start_en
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

// GetAddr10bitrwchecken reg_addr_10bit_rw_check_en
func (r *RegisterCtrType) GetAddr10bitrwchecken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldAddr10bitrwcheckenMask) != 0
}

// SetAddr10bitrwchecken reg_addr_10bit_rw_check_en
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

// GetAddrbroadcastingen reg_addr_broadcasting_en
func (r *RegisterCtrType) GetAddrbroadcastingen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldAddrbroadcastingenMask) != 0
}

// SetAddrbroadcastingen reg_addr_broadcasting_en
func (r *RegisterCtrType) SetAddrbroadcastingen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33df)|RegisterCtrFieldAddrbroadcastingenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33df)&^RegisterCtrFieldAddrbroadcastingenMask)
	}
}

// RegisterSrType I2C_SR_REG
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

// GetResprec reg_resp_rec
func (r *RegisterSrType) GetResprec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldResprecMask) != 0
}

const (
	RegisterSrFieldSlaverwShift = 1
	RegisterSrFieldSlaverwMask  = 0x2
)

// GetSlaverw reg_slave_rw
func (r *RegisterSrType) GetSlaverw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaverwMask) != 0
}

const (
	RegisterSrFieldArblostShift = 3
	RegisterSrFieldArblostMask  = 0x8
)

// GetArblost reg_arb_lost
func (r *RegisterSrType) GetArblost() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldArblostMask) != 0
}

const (
	RegisterSrFieldBusbusyShift = 4
	RegisterSrFieldBusbusyMask  = 0x10
)

// GetBusbusy reg_bus_busy
func (r *RegisterSrType) GetBusbusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldBusbusyMask) != 0
}

const (
	RegisterSrFieldSlaveaddressedShift = 5
	RegisterSrFieldSlaveaddressedMask  = 0x20
)

// GetSlaveaddressed reg_slave_addressed
func (r *RegisterSrType) GetSlaveaddressed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSlaveaddressedMask) != 0
}

const (
	RegisterSrFieldRxfifocntShift = 8
	RegisterSrFieldRxfifocntMask  = 0x3f00
)

// GetRxfifocnt reg_rxfifo_cnt
func (r *RegisterSrType) GetRxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldRxfifocntMask) >> RegisterSrFieldRxfifocntShift)
}

const (
	RegisterSrFieldStretchcauseShift = 14
	RegisterSrFieldStretchcauseMask  = 0xc000
)

// GetStretchcause reg_stretch_cause
func (r *RegisterSrType) GetStretchcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldStretchcauseMask) >> RegisterSrFieldStretchcauseShift)
}

const (
	RegisterSrFieldTxfifocntShift = 18
	RegisterSrFieldTxfifocntMask  = 0xfc0000
)

// GetTxfifocnt reg_txfifo_cnt
func (r *RegisterSrType) GetTxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldTxfifocntMask) >> RegisterSrFieldTxfifocntShift)
}

const (
	RegisterSrFieldSclmainstatelastShift = 24
	RegisterSrFieldSclmainstatelastMask  = 0x7000000
)

// GetSclmainstatelast reg_scl_main_state_last
func (r *RegisterSrType) GetSclmainstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclmainstatelastMask) >> RegisterSrFieldSclmainstatelastShift)
}

const (
	RegisterSrFieldSclstatelastShift = 28
	RegisterSrFieldSclstatelastMask  = 0x70000000
)

// GetSclstatelast reg_scl_state_last
func (r *RegisterSrType) GetSclstatelast() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldSclstatelastMask) >> RegisterSrFieldSclstatelastShift)
}

// RegisterToType I2C_TO_REG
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

// GetTimeoutvalue reg_time_out_value
func (r *RegisterToType) GetTimeoutvalue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutvalueMask) >> RegisterToFieldTimeoutvalueShift)
}

// SetTimeoutvalue reg_time_out_value
func (r *RegisterToType) SetTimeoutvalue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutvalueMask)|(uint32(value)<<RegisterToFieldTimeoutvalueShift))
}

const (
	RegisterToFieldTimeoutenShift = 5
	RegisterToFieldTimeoutenMask  = 0x20
)

// GetTimeouten reg_time_out_en
func (r *RegisterToType) GetTimeouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterToFieldTimeoutenMask) != 0
}

// SetTimeouten reg_time_out_en
func (r *RegisterToType) SetTimeouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterToFieldTimeoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterToFieldTimeoutenMask)
	}
}

// RegisterSlaveaddrType I2C_SLAVE_ADDR_REG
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

// GetSlaveaddr reg_slave_addr
func (r *RegisterSlaveaddrType) GetSlaveaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldSlaveaddrMask) >> RegisterSlaveaddrFieldSlaveaddrShift)
}

// SetSlaveaddr reg_slave_addr
func (r *RegisterSlaveaddrType) SetSlaveaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldSlaveaddrMask)|(uint32(value)<<RegisterSlaveaddrFieldSlaveaddrShift))
}

const (
	RegisterSlaveaddrFieldAddr10bitenShift = 31
	RegisterSlaveaddrFieldAddr10bitenMask  = 0x80000000
)

// GetAddr10biten reg_addr_10bit_en
func (r *RegisterSlaveaddrType) GetAddr10biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlaveaddrFieldAddr10bitenMask) != 0
}

// SetAddr10biten reg_addr_10bit_en
func (r *RegisterSlaveaddrType) SetAddr10biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlaveaddrFieldAddr10bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlaveaddrFieldAddr10bitenMask)
	}
}

// RegisterFifostType I2C_FIFO_ST_REG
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

// GetRxfiforaddr reg_rxfifo_raddr
func (r *RegisterFifostType) GetRxfiforaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfiforaddrMask) >> RegisterFifostFieldRxfiforaddrShift)
}

const (
	RegisterFifostFieldRxfifowaddrShift = 5
	RegisterFifostFieldRxfifowaddrMask  = 0x3e0
)

// GetRxfifowaddr reg_rxfifo_waddr
func (r *RegisterFifostType) GetRxfifowaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRxfifowaddrMask) >> RegisterFifostFieldRxfifowaddrShift)
}

const (
	RegisterFifostFieldTxfiforaddrShift = 10
	RegisterFifostFieldTxfiforaddrMask  = 0x7c00
)

// GetTxfiforaddr reg_txfifo_raddr
func (r *RegisterFifostType) GetTxfiforaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfiforaddrMask) >> RegisterFifostFieldTxfiforaddrShift)
}

const (
	RegisterFifostFieldTxfifowaddrShift = 15
	RegisterFifostFieldTxfifowaddrMask  = 0xf8000
)

// GetTxfifowaddr reg_txfifo_waddr
func (r *RegisterFifostType) GetTxfifowaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldTxfifowaddrMask) >> RegisterFifostFieldTxfifowaddrShift)
}

const (
	RegisterFifostFieldSlaverwpointShift = 22
	RegisterFifostFieldSlaverwpointMask  = 0x3fc00000
)

// GetSlaverwpoint reg_slave_rw_point
func (r *RegisterFifostType) GetSlaverwpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldSlaverwpointMask) >> RegisterFifostFieldSlaverwpointShift)
}

// RegisterFifoconfType I2C_FIFO_CONF_REG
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

// GetRxfifowmthrhd reg_rxfifo_wm_thrhd
func (r *RegisterFifoconfType) GetRxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifowmthrhdMask) >> RegisterFifoconfFieldRxfifowmthrhdShift)
}

// SetRxfifowmthrhd reg_rxfifo_wm_thrhd
func (r *RegisterFifoconfType) SetRxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldRxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldTxfifowmthrhdShift = 5
	RegisterFifoconfFieldTxfifowmthrhdMask  = 0x3e0
)

// GetTxfifowmthrhd reg_txfifo_wm_thrhd
func (r *RegisterFifoconfType) GetTxfifowmthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifowmthrhdMask) >> RegisterFifoconfFieldTxfifowmthrhdShift)
}

// SetTxfifowmthrhd reg_txfifo_wm_thrhd
func (r *RegisterFifoconfType) SetTxfifowmthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifowmthrhdMask)|(uint32(value)<<RegisterFifoconfFieldTxfifowmthrhdShift))
}

const (
	RegisterFifoconfFieldNonfifoenShift = 10
	RegisterFifoconfFieldNonfifoenMask  = 0x400
)

// GetNonfifoen reg_nonfifo_en
func (r *RegisterFifoconfType) GetNonfifoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldNonfifoenMask) != 0
}

// SetNonfifoen reg_nonfifo_en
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

// GetFifoaddrcfgen reg_fifo_addr_cfg_en
func (r *RegisterFifoconfType) GetFifoaddrcfgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoaddrcfgenMask) != 0
}

// SetFifoaddrcfgen reg_fifo_addr_cfg_en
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

// GetRxfiforst reg_rx_fifo_rst
func (r *RegisterFifoconfType) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfiforstMask) != 0
}

// SetRxfiforst reg_rx_fifo_rst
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

// GetTxfiforst reg_tx_fifo_rst
func (r *RegisterFifoconfType) GetTxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfiforstMask) != 0
}

// SetTxfiforst reg_tx_fifo_rst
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

// GetFifoprten reg_fifo_prt_en
func (r *RegisterFifoconfType) GetFifoprten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldFifoprtenMask) != 0
}

// SetFifoprten reg_fifo_prt_en
func (r *RegisterFifoconfType) SetFifoprten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldFifoprtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldFifoprtenMask)
	}
}

// RegisterDataType I2C_FIFO_DATA_REG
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

// GetFifordata reg_fifo_rdata
func (r *RegisterDataType) GetFifordata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldFifordataMask) >> RegisterDataFieldFifordataShift)
}

// SetFifordata reg_fifo_rdata
func (r *RegisterDataType) SetFifordata(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldFifordataMask)|(uint32(value)<<RegisterDataFieldFifordataShift))
}

// RegisterIntrawType I2C_INT_RAW_REG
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

// GetRxfifowmintraw reg_rxfifo_wm_int_raw
func (r *RegisterIntrawType) GetRxfifowmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifowmintrawMask) != 0
}

// ClearRxfifowmintraw reg_rxfifo_wm_int_raw
//
// ClearRxfifowmintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifowmintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifowmintrawMask)
}

const (
	RegisterIntrawFieldTxfifowmintrawShift = 1
	RegisterIntrawFieldTxfifowmintrawMask  = 0x2
)

// GetTxfifowmintraw reg_txfifo_wm_int_raw
func (r *RegisterIntrawType) GetTxfifowmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifowmintrawMask) != 0
}

// ClearTxfifowmintraw reg_txfifo_wm_int_raw
//
// ClearTxfifowmintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxfifowmintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxfifowmintrawMask)
}

const (
	RegisterIntrawFieldRxfifoovfintrawShift = 2
	RegisterIntrawFieldRxfifoovfintrawMask  = 0x4
)

// GetRxfifoovfintraw reg_rxfifo_ovf_int_raw
func (r *RegisterIntrawType) GetRxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoovfintrawMask) != 0
}

// ClearRxfifoovfintraw reg_rxfifo_ovf_int_raw
//
// ClearRxfifoovfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifoovfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifoovfintrawMask)
}

const (
	RegisterIntrawFieldEnddetectintrawShift = 3
	RegisterIntrawFieldEnddetectintrawMask  = 0x8
)

// GetEnddetectintraw reg_end_detect_int_raw
func (r *RegisterIntrawType) GetEnddetectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldEnddetectintrawMask) != 0
}

// ClearEnddetectintraw reg_end_detect_int_raw
//
// ClearEnddetectintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearEnddetectintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldEnddetectintrawMask)
}

const (
	RegisterIntrawFieldBytetransdoneintrawShift = 4
	RegisterIntrawFieldBytetransdoneintrawMask  = 0x10
)

// GetBytetransdoneintraw reg_byte_trans_done_int_raw
func (r *RegisterIntrawType) GetBytetransdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBytetransdoneintrawMask) != 0
}

// ClearBytetransdoneintraw reg_byte_trans_done_int_raw
//
// ClearBytetransdoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearBytetransdoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldBytetransdoneintrawMask)
}

const (
	RegisterIntrawFieldArbitrationlostintrawShift = 5
	RegisterIntrawFieldArbitrationlostintrawMask  = 0x20
)

// GetArbitrationlostintraw reg_arbitration_lost_int_raw
func (r *RegisterIntrawType) GetArbitrationlostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArbitrationlostintrawMask) != 0
}

// ClearArbitrationlostintraw reg_arbitration_lost_int_raw
//
// ClearArbitrationlostintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearArbitrationlostintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldArbitrationlostintrawMask)
}

const (
	RegisterIntrawFieldMsttxfifoudfintrawShift = 6
	RegisterIntrawFieldMsttxfifoudfintrawMask  = 0x40
)

// GetMsttxfifoudfintraw reg_mst_txfifo_udf_int_raw
func (r *RegisterIntrawType) GetMsttxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMsttxfifoudfintrawMask) != 0
}

// ClearMsttxfifoudfintraw reg_mst_txfifo_udf_int_raw
//
// ClearMsttxfifoudfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearMsttxfifoudfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldMsttxfifoudfintrawMask)
}

const (
	RegisterIntrawFieldTranscompleteintrawShift = 7
	RegisterIntrawFieldTranscompleteintrawMask  = 0x80
)

// GetTranscompleteintraw reg_trans_complete_int_raw
func (r *RegisterIntrawType) GetTranscompleteintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTranscompleteintrawMask) != 0
}

// ClearTranscompleteintraw reg_trans_complete_int_raw
//
// ClearTranscompleteintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTranscompleteintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTranscompleteintrawMask)
}

const (
	RegisterIntrawFieldTimeoutintrawShift = 8
	RegisterIntrawFieldTimeoutintrawMask  = 0x100
)

// GetTimeoutintraw reg_time_out_int_raw
func (r *RegisterIntrawType) GetTimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimeoutintrawMask) != 0
}

// ClearTimeoutintraw reg_time_out_int_raw
//
// ClearTimeoutintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTimeoutintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTimeoutintrawMask)
}

const (
	RegisterIntrawFieldTransstartintrawShift = 9
	RegisterIntrawFieldTransstartintrawMask  = 0x200
)

// GetTransstartintraw reg_trans_start_int_raw
func (r *RegisterIntrawType) GetTransstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTransstartintrawMask) != 0
}

// ClearTransstartintraw reg_trans_start_int_raw
//
// ClearTransstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTransstartintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTransstartintrawMask)
}

const (
	RegisterIntrawFieldNackintrawShift = 10
	RegisterIntrawFieldNackintrawMask  = 0x400
)

// GetNackintraw reg_nack_int_raw
func (r *RegisterIntrawType) GetNackintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldNackintrawMask) != 0
}

// ClearNackintraw reg_nack_int_raw
//
// ClearNackintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearNackintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldNackintrawMask)
}

const (
	RegisterIntrawFieldTxfifoovfintrawShift = 11
	RegisterIntrawFieldTxfifoovfintrawMask  = 0x800
)

// GetTxfifoovfintraw reg_txfifo_ovf_int_raw
func (r *RegisterIntrawType) GetTxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifoovfintrawMask) != 0
}

// ClearTxfifoovfintraw reg_txfifo_ovf_int_raw
//
// ClearTxfifoovfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxfifoovfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxfifoovfintrawMask)
}

const (
	RegisterIntrawFieldRxfifoudfintrawShift = 12
	RegisterIntrawFieldRxfifoudfintrawMask  = 0x1000
)

// GetRxfifoudfintraw reg_rxfifo_udf_int_raw
func (r *RegisterIntrawType) GetRxfifoudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoudfintrawMask) != 0
}

// ClearRxfifoudfintraw reg_rxfifo_udf_int_raw
//
// ClearRxfifoudfintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxfifoudfintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxfifoudfintrawMask)
}

const (
	RegisterIntrawFieldSclsttointrawShift = 13
	RegisterIntrawFieldSclsttointrawMask  = 0x2000
)

// GetSclsttointraw reg_scl_st_to_int_raw
func (r *RegisterIntrawType) GetSclsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclsttointrawMask) != 0
}

// ClearSclsttointraw reg_scl_st_to_int_raw
//
// ClearSclsttointraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSclsttointraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSclsttointrawMask)
}

const (
	RegisterIntrawFieldSclmainsttointrawShift = 14
	RegisterIntrawFieldSclmainsttointrawMask  = 0x4000
)

// GetSclmainsttointraw reg_scl_main_st_to_int_raw
func (r *RegisterIntrawType) GetSclmainsttointraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSclmainsttointrawMask) != 0
}

// ClearSclmainsttointraw reg_scl_main_st_to_int_raw
//
// ClearSclmainsttointraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSclmainsttointraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSclmainsttointrawMask)
}

const (
	RegisterIntrawFieldDetstartintrawShift = 15
	RegisterIntrawFieldDetstartintrawMask  = 0x8000
)

// GetDetstartintraw reg_det_start_int_raw
func (r *RegisterIntrawType) GetDetstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDetstartintrawMask) != 0
}

// ClearDetstartintraw reg_det_start_int_raw
//
// ClearDetstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearDetstartintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldDetstartintrawMask)
}

const (
	RegisterIntrawFieldSlavestretchintrawShift = 16
	RegisterIntrawFieldSlavestretchintrawMask  = 0x10000
)

// GetSlavestretchintraw reg_slave_stretch_int_raw
func (r *RegisterIntrawType) GetSlavestretchintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlavestretchintrawMask) != 0
}

// ClearSlavestretchintraw reg_slave_stretch_int_raw
//
// ClearSlavestretchintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearSlavestretchintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldSlavestretchintrawMask)
}

const (
	RegisterIntrawFieldGeneralcallintrawShift = 17
	RegisterIntrawFieldGeneralcallintrawMask  = 0x20000
)

// GetGeneralcallintraw reg_general_call_int_raw
func (r *RegisterIntrawType) GetGeneralcallintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldGeneralcallintrawMask) != 0
}

// ClearGeneralcallintraw reg_general_call_int_raw
//
// ClearGeneralcallintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearGeneralcallintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldGeneralcallintrawMask)
}

// RegisterIntclrType I2C_INT_CLR_REG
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

// ClearRxfifowmintclr reg_rxfifo_wm_int_clr
//
// ClearRxfifowmintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifowmintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifowmintclrMask)
}

const (
	RegisterIntclrFieldTxfifowmintclrShift = 1
	RegisterIntclrFieldTxfifowmintclrMask  = 0x2
)

// ClearTxfifowmintclr reg_txfifo_wm_int_clr
//
// ClearTxfifowmintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxfifowmintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxfifowmintclrMask)
}

const (
	RegisterIntclrFieldRxfifoovfintclrShift = 2
	RegisterIntclrFieldRxfifoovfintclrMask  = 0x4
)

// ClearRxfifoovfintclr reg_rxfifo_ovf_int_clr
//
// ClearRxfifoovfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifoovfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifoovfintclrMask)
}

const (
	RegisterIntclrFieldEnddetectintclrShift = 3
	RegisterIntclrFieldEnddetectintclrMask  = 0x8
)

// ClearEnddetectintclr reg_end_detect_int_clr
//
// ClearEnddetectintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearEnddetectintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldEnddetectintclrMask)
}

const (
	RegisterIntclrFieldBytetransdoneintclrShift = 4
	RegisterIntclrFieldBytetransdoneintclrMask  = 0x10
)

// ClearBytetransdoneintclr reg_byte_trans_done_int_clr
//
// ClearBytetransdoneintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearBytetransdoneintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldBytetransdoneintclrMask)
}

const (
	RegisterIntclrFieldArbitrationlostintclrShift = 5
	RegisterIntclrFieldArbitrationlostintclrMask  = 0x20
)

// ClearArbitrationlostintclr reg_arbitration_lost_int_clr
//
// ClearArbitrationlostintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearArbitrationlostintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldArbitrationlostintclrMask)
}

const (
	RegisterIntclrFieldMsttxfifoudfintclrShift = 6
	RegisterIntclrFieldMsttxfifoudfintclrMask  = 0x40
)

// ClearMsttxfifoudfintclr reg_mst_txfifo_udf_int_clr
//
// ClearMsttxfifoudfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearMsttxfifoudfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldMsttxfifoudfintclrMask)
}

const (
	RegisterIntclrFieldTranscompleteintclrShift = 7
	RegisterIntclrFieldTranscompleteintclrMask  = 0x80
)

// ClearTranscompleteintclr reg_trans_complete_int_clr
//
// ClearTranscompleteintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTranscompleteintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTranscompleteintclrMask)
}

const (
	RegisterIntclrFieldTimeoutintclrShift = 8
	RegisterIntclrFieldTimeoutintclrMask  = 0x100
)

// ClearTimeoutintclr reg_time_out_int_clr
//
// ClearTimeoutintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTimeoutintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTimeoutintclrMask)
}

const (
	RegisterIntclrFieldTransstartintclrShift = 9
	RegisterIntclrFieldTransstartintclrMask  = 0x200
)

// ClearTransstartintclr reg_trans_start_int_clr
//
// ClearTransstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTransstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTransstartintclrMask)
}

const (
	RegisterIntclrFieldNackintclrShift = 10
	RegisterIntclrFieldNackintclrMask  = 0x400
)

// ClearNackintclr reg_nack_int_clr
//
// ClearNackintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearNackintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldNackintclrMask)
}

const (
	RegisterIntclrFieldTxfifoovfintclrShift = 11
	RegisterIntclrFieldTxfifoovfintclrMask  = 0x800
)

// ClearTxfifoovfintclr reg_txfifo_ovf_int_clr
//
// ClearTxfifoovfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxfifoovfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxfifoovfintclrMask)
}

const (
	RegisterIntclrFieldRxfifoudfintclrShift = 12
	RegisterIntclrFieldRxfifoudfintclrMask  = 0x1000
)

// ClearRxfifoudfintclr reg_rxfifo_udf_int_clr
//
// ClearRxfifoudfintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxfifoudfintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxfifoudfintclrMask)
}

const (
	RegisterIntclrFieldSclsttointclrShift = 13
	RegisterIntclrFieldSclsttointclrMask  = 0x2000
)

// ClearSclsttointclr reg_scl_st_to_int_clr
//
// ClearSclsttointclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSclsttointclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSclsttointclrMask)
}

const (
	RegisterIntclrFieldSclmainsttointclrShift = 14
	RegisterIntclrFieldSclmainsttointclrMask  = 0x4000
)

// ClearSclmainsttointclr reg_scl_main_st_to_int_clr
//
// ClearSclmainsttointclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSclmainsttointclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSclmainsttointclrMask)
}

const (
	RegisterIntclrFieldDetstartintclrShift = 15
	RegisterIntclrFieldDetstartintclrMask  = 0x8000
)

// ClearDetstartintclr reg_det_start_int_clr
//
// ClearDetstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearDetstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldDetstartintclrMask)
}

const (
	RegisterIntclrFieldSlavestretchintclrShift = 16
	RegisterIntclrFieldSlavestretchintclrMask  = 0x10000
)

// ClearSlavestretchintclr reg_slave_stretch_int_clr
//
// ClearSlavestretchintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearSlavestretchintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSlavestretchintclrMask)
}

const (
	RegisterIntclrFieldGeneralcallintclrShift = 17
	RegisterIntclrFieldGeneralcallintclrMask  = 0x20000
)

// ClearGeneralcallintclr reg_general_call_int_clr
//
// ClearGeneralcallintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearGeneralcallintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldGeneralcallintclrMask)
}

// RegisterIntenaType I2C_INT_ENA_REG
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

// GetRxfifowmintena reg_rxfifo_wm_int_ena
func (r *RegisterIntenaType) GetRxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifowmintenaMask) != 0
}

// SetRxfifowmintena reg_rxfifo_wm_int_ena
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

// GetTxfifowmintena reg_txfifo_wm_int_ena
func (r *RegisterIntenaType) GetTxfifowmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifowmintenaMask) != 0
}

// SetTxfifowmintena reg_txfifo_wm_int_ena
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

// GetRxfifoovfintena reg_rxfifo_ovf_int_ena
func (r *RegisterIntenaType) GetRxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoovfintenaMask) != 0
}

// SetRxfifoovfintena reg_rxfifo_ovf_int_ena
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

// GetEnddetectintena reg_end_detect_int_ena
func (r *RegisterIntenaType) GetEnddetectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldEnddetectintenaMask) != 0
}

// SetEnddetectintena reg_end_detect_int_ena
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

// GetBytetransdoneintena reg_byte_trans_done_int_ena
func (r *RegisterIntenaType) GetBytetransdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBytetransdoneintenaMask) != 0
}

// SetBytetransdoneintena reg_byte_trans_done_int_ena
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

// GetArbitrationlostintena reg_arbitration_lost_int_ena
func (r *RegisterIntenaType) GetArbitrationlostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArbitrationlostintenaMask) != 0
}

// SetArbitrationlostintena reg_arbitration_lost_int_ena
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

// GetMsttxfifoudfintena reg_mst_txfifo_udf_int_ena
func (r *RegisterIntenaType) GetMsttxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMsttxfifoudfintenaMask) != 0
}

// SetMsttxfifoudfintena reg_mst_txfifo_udf_int_ena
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

// GetTranscompleteintena reg_trans_complete_int_ena
func (r *RegisterIntenaType) GetTranscompleteintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTranscompleteintenaMask) != 0
}

// SetTranscompleteintena reg_trans_complete_int_ena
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

// GetTimeoutintena reg_time_out_int_ena
func (r *RegisterIntenaType) GetTimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimeoutintenaMask) != 0
}

// SetTimeoutintena reg_time_out_int_ena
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

// GetTransstartintena reg_trans_start_int_ena
func (r *RegisterIntenaType) GetTransstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTransstartintenaMask) != 0
}

// SetTransstartintena reg_trans_start_int_ena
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

// GetNackintena reg_nack_int_ena
func (r *RegisterIntenaType) GetNackintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldNackintenaMask) != 0
}

// SetNackintena reg_nack_int_ena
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

// GetTxfifoovfintena reg_txfifo_ovf_int_ena
func (r *RegisterIntenaType) GetTxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifoovfintenaMask) != 0
}

// SetTxfifoovfintena reg_txfifo_ovf_int_ena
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

// GetRxfifoudfintena reg_rxfifo_udf_int_ena
func (r *RegisterIntenaType) GetRxfifoudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoudfintenaMask) != 0
}

// SetRxfifoudfintena reg_rxfifo_udf_int_ena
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

// GetSclsttointena reg_scl_st_to_int_ena
func (r *RegisterIntenaType) GetSclsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclsttointenaMask) != 0
}

// SetSclsttointena reg_scl_st_to_int_ena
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

// GetSclmainsttointena reg_scl_main_st_to_int_ena
func (r *RegisterIntenaType) GetSclmainsttointena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSclmainsttointenaMask) != 0
}

// SetSclmainsttointena reg_scl_main_st_to_int_ena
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

// GetDetstartintena reg_det_start_int_ena
func (r *RegisterIntenaType) GetDetstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDetstartintenaMask) != 0
}

// SetDetstartintena reg_det_start_int_ena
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

// GetSlavestretchintena reg_slave_stretch_int_ena
func (r *RegisterIntenaType) GetSlavestretchintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlavestretchintenaMask) != 0
}

// SetSlavestretchintena reg_slave_stretch_int_ena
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

// GetGeneralcallintena reg_general_call_int_ena
func (r *RegisterIntenaType) GetGeneralcallintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldGeneralcallintenaMask) != 0
}

// SetGeneralcallintena reg_general_call_int_ena
func (r *RegisterIntenaType) SetGeneralcallintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldGeneralcallintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldGeneralcallintenaMask)
	}
}

// RegisterIntstatusType I2C_INT_STATUS_REG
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

// GetRxfifowmintst reg_rxfifo_wm_int_st
func (r *RegisterIntstatusType) GetRxfifowmintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifowmintstMask) != 0
}

const (
	RegisterIntstatusFieldTxfifowmintstShift = 1
	RegisterIntstatusFieldTxfifowmintstMask  = 0x2
)

// GetTxfifowmintst reg_txfifo_wm_int_st
func (r *RegisterIntstatusType) GetTxfifowmintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxfifowmintstMask) != 0
}

const (
	RegisterIntstatusFieldRxfifoovfintstShift = 2
	RegisterIntstatusFieldRxfifoovfintstMask  = 0x4
)

// GetRxfifoovfintst reg_rxfifo_ovf_int_st
func (r *RegisterIntstatusType) GetRxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifoovfintstMask) != 0
}

const (
	RegisterIntstatusFieldEnddetectintstShift = 3
	RegisterIntstatusFieldEnddetectintstMask  = 0x8
)

// GetEnddetectintst reg_end_detect_int_st
func (r *RegisterIntstatusType) GetEnddetectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldEnddetectintstMask) != 0
}

const (
	RegisterIntstatusFieldBytetransdoneintstShift = 4
	RegisterIntstatusFieldBytetransdoneintstMask  = 0x10
)

// GetBytetransdoneintst reg_byte_trans_done_int_st
func (r *RegisterIntstatusType) GetBytetransdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldBytetransdoneintstMask) != 0
}

const (
	RegisterIntstatusFieldArbitrationlostintstShift = 5
	RegisterIntstatusFieldArbitrationlostintstMask  = 0x20
)

// GetArbitrationlostintst reg_arbitration_lost_int_st
func (r *RegisterIntstatusType) GetArbitrationlostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldArbitrationlostintstMask) != 0
}

const (
	RegisterIntstatusFieldMsttxfifoudfintstShift = 6
	RegisterIntstatusFieldMsttxfifoudfintstMask  = 0x40
)

// GetMsttxfifoudfintst reg_mst_txfifo_udf_int_st
func (r *RegisterIntstatusType) GetMsttxfifoudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldMsttxfifoudfintstMask) != 0
}

const (
	RegisterIntstatusFieldTranscompleteintstShift = 7
	RegisterIntstatusFieldTranscompleteintstMask  = 0x80
)

// GetTranscompleteintst reg_trans_complete_int_st
func (r *RegisterIntstatusType) GetTranscompleteintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTranscompleteintstMask) != 0
}

const (
	RegisterIntstatusFieldTimeoutintstShift = 8
	RegisterIntstatusFieldTimeoutintstMask  = 0x100
)

// GetTimeoutintst reg_time_out_int_st
func (r *RegisterIntstatusType) GetTimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTimeoutintstMask) != 0
}

const (
	RegisterIntstatusFieldTransstartintstShift = 9
	RegisterIntstatusFieldTransstartintstMask  = 0x200
)

// GetTransstartintst reg_trans_start_int_st
func (r *RegisterIntstatusType) GetTransstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTransstartintstMask) != 0
}

const (
	RegisterIntstatusFieldNackintstShift = 10
	RegisterIntstatusFieldNackintstMask  = 0x400
)

// GetNackintst reg_nack_int_st
func (r *RegisterIntstatusType) GetNackintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldNackintstMask) != 0
}

const (
	RegisterIntstatusFieldTxfifoovfintstShift = 11
	RegisterIntstatusFieldTxfifoovfintstMask  = 0x800
)

// GetTxfifoovfintst reg_txfifo_ovf_int_st
func (r *RegisterIntstatusType) GetTxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTxfifoovfintstMask) != 0
}

const (
	RegisterIntstatusFieldRxfifoudfintstShift = 12
	RegisterIntstatusFieldRxfifoudfintstMask  = 0x1000
)

// GetRxfifoudfintst reg_rxfifo_udf_int_st
func (r *RegisterIntstatusType) GetRxfifoudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRxfifoudfintstMask) != 0
}

const (
	RegisterIntstatusFieldSclsttointstShift = 13
	RegisterIntstatusFieldSclsttointstMask  = 0x2000
)

// GetSclsttointst reg_scl_st_to_int_st
func (r *RegisterIntstatusType) GetSclsttointst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSclsttointstMask) != 0
}

const (
	RegisterIntstatusFieldSclmainsttointstShift = 14
	RegisterIntstatusFieldSclmainsttointstMask  = 0x4000
)

// GetSclmainsttointst reg_scl_main_st_to_int_st
func (r *RegisterIntstatusType) GetSclmainsttointst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSclmainsttointstMask) != 0
}

const (
	RegisterIntstatusFieldDetstartintstShift = 15
	RegisterIntstatusFieldDetstartintstMask  = 0x8000
)

// GetDetstartintst reg_det_start_int_st
func (r *RegisterIntstatusType) GetDetstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDetstartintstMask) != 0
}

const (
	RegisterIntstatusFieldSlavestretchintstShift = 16
	RegisterIntstatusFieldSlavestretchintstMask  = 0x10000
)

// GetSlavestretchintst reg_slave_stretch_int_st
func (r *RegisterIntstatusType) GetSlavestretchintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldSlavestretchintstMask) != 0
}

const (
	RegisterIntstatusFieldGeneralcallintstShift = 17
	RegisterIntstatusFieldGeneralcallintstMask  = 0x20000
)

// GetGeneralcallintst reg_general_call_int_st
func (r *RegisterIntstatusType) GetGeneralcallintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldGeneralcallintstMask) != 0
}

// RegisterSdaholdType I2C_SDA_HOLD_REG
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

// GetTime reg_sda_hold_time
func (r *RegisterSdaholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdaholdFieldTimeMask) >> RegisterSdaholdFieldTimeShift)
}

// SetTime reg_sda_hold_time
func (r *RegisterSdaholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdaholdFieldTimeMask)|(uint32(value)<<RegisterSdaholdFieldTimeShift))
}

// RegisterSdasampleType I2C_SDA_SAMPLE_REG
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

// GetTime reg_sda_sample_time
func (r *RegisterSdasampleType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdasampleFieldTimeMask) >> RegisterSdasampleFieldTimeShift)
}

// SetTime reg_sda_sample_time
func (r *RegisterSdasampleType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdasampleFieldTimeMask)|(uint32(value)<<RegisterSdasampleFieldTimeShift))
}

// RegisterSclhighperiodType I2C_SCL_HIGH_PERIOD_REG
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

// GetSclhighperiod reg_scl_high_period
func (r *RegisterSclhighperiodType) GetSclhighperiod() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclhighperiodMask) >> RegisterSclhighperiodFieldSclhighperiodShift)
}

// SetSclhighperiod reg_scl_high_period
func (r *RegisterSclhighperiodType) SetSclhighperiod(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclhighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclhighperiodShift))
}

const (
	RegisterSclhighperiodFieldSclwaithighperiodShift = 9
	RegisterSclhighperiodFieldSclwaithighperiodMask  = 0xfe00
)

// GetSclwaithighperiod reg_scl_wait_high_period
func (r *RegisterSclhighperiodType) GetSclwaithighperiod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclhighperiodFieldSclwaithighperiodMask) >> RegisterSclhighperiodFieldSclwaithighperiodShift)
}

// SetSclwaithighperiod reg_scl_wait_high_period
func (r *RegisterSclhighperiodType) SetSclwaithighperiod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclhighperiodFieldSclwaithighperiodMask)|(uint32(value)<<RegisterSclhighperiodFieldSclwaithighperiodShift))
}

// RegisterSclstartholdType I2C_SCL_START_HOLD_REG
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

// GetTime reg_scl_start_hold_time
func (r *RegisterSclstartholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstartholdFieldTimeMask) >> RegisterSclstartholdFieldTimeShift)
}

// SetTime reg_scl_start_hold_time
func (r *RegisterSclstartholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstartholdFieldTimeMask)|(uint32(value)<<RegisterSclstartholdFieldTimeShift))
}

// RegisterSclrstartsetupType I2C_SCL_RSTART_SETUP_REG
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

// GetTime reg_scl_rstart_setup_time
func (r *RegisterSclrstartsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclrstartsetupFieldTimeMask) >> RegisterSclrstartsetupFieldTimeShift)
}

// SetTime reg_scl_rstart_setup_time
func (r *RegisterSclrstartsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclrstartsetupFieldTimeMask)|(uint32(value)<<RegisterSclrstartsetupFieldTimeShift))
}

// RegisterSclstopholdType I2C_SCL_STOP_HOLD_REG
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

// GetTime reg_scl_stop_hold_time
func (r *RegisterSclstopholdType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopholdFieldTimeMask) >> RegisterSclstopholdFieldTimeShift)
}

// SetTime reg_scl_stop_hold_time
func (r *RegisterSclstopholdType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopholdFieldTimeMask)|(uint32(value)<<RegisterSclstopholdFieldTimeShift))
}

// RegisterSclstopsetupType I2C_SCL_STOP_SETUP_REG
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

// GetTime reg_scl_stop_setup_time
func (r *RegisterSclstopsetupType) GetTime() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstopsetupFieldTimeMask) >> RegisterSclstopsetupFieldTimeShift)
}

// SetTime reg_scl_stop_setup_time
func (r *RegisterSclstopsetupType) SetTime(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclstopsetupFieldTimeMask)|(uint32(value)<<RegisterSclstopsetupFieldTimeShift))
}

// RegisterFiltercfgType I2C_FILTER_CFG_REG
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

// GetSclfilterthres reg_scl_filter_thres
func (r *RegisterFiltercfgType) GetSclfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSclfilterthresMask) >> RegisterFiltercfgFieldSclfilterthresShift)
}

// SetSclfilterthres reg_scl_filter_thres
func (r *RegisterFiltercfgType) SetSclfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSclfilterthresMask)|(uint32(value)<<RegisterFiltercfgFieldSclfilterthresShift))
}

const (
	RegisterFiltercfgFieldSdafilterthresShift = 4
	RegisterFiltercfgFieldSdafilterthresMask  = 0xf0
)

// GetSdafilterthres reg_sda_filter_thres
func (r *RegisterFiltercfgType) GetSdafilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSdafilterthresMask) >> RegisterFiltercfgFieldSdafilterthresShift)
}

// SetSdafilterthres reg_sda_filter_thres
func (r *RegisterFiltercfgType) SetSdafilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSdafilterthresMask)|(uint32(value)<<RegisterFiltercfgFieldSdafilterthresShift))
}

const (
	RegisterFiltercfgFieldSclfilterenShift = 8
	RegisterFiltercfgFieldSclfilterenMask  = 0x100
)

// GetSclfilteren reg_scl_filter_en
func (r *RegisterFiltercfgType) GetSclfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSclfilterenMask) != 0
}

// SetSclfilteren reg_scl_filter_en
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

// GetSdafilteren reg_sda_filter_en
func (r *RegisterFiltercfgType) GetSdafilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFiltercfgFieldSdafilterenMask) != 0
}

// SetSdafilteren reg_sda_filter_en
func (r *RegisterFiltercfgType) SetSdafilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFiltercfgFieldSdafilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFiltercfgFieldSdafilterenMask)
	}
}

// RegisterClkconfType I2C_CLK_CONF_REG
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

// GetSclkdivnum reg_sclk_div_num
func (r *RegisterClkconfType) GetSclkdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivnumMask) >> RegisterClkconfFieldSclkdivnumShift)
}

// SetSclkdivnum reg_sclk_div_num
func (r *RegisterClkconfType) SetSclkdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivnumMask)|(uint32(value)<<RegisterClkconfFieldSclkdivnumShift))
}

const (
	RegisterClkconfFieldSclkdivaShift = 8
	RegisterClkconfFieldSclkdivaMask  = 0x3f00
)

// GetSclkdiva reg_sclk_div_a
func (r *RegisterClkconfType) GetSclkdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivaMask) >> RegisterClkconfFieldSclkdivaShift)
}

// SetSclkdiva reg_sclk_div_a
func (r *RegisterClkconfType) SetSclkdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivaMask)|(uint32(value)<<RegisterClkconfFieldSclkdivaShift))
}

const (
	RegisterClkconfFieldSclkdivbShift = 14
	RegisterClkconfFieldSclkdivbMask  = 0xfc000
)

// GetSclkdivb reg_sclk_div_b
func (r *RegisterClkconfType) GetSclkdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkdivbMask) >> RegisterClkconfFieldSclkdivbShift)
}

// SetSclkdivb reg_sclk_div_b
func (r *RegisterClkconfType) SetSclkdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkdivbMask)|(uint32(value)<<RegisterClkconfFieldSclkdivbShift))
}

const (
	RegisterClkconfFieldSclkselShift = 20
	RegisterClkconfFieldSclkselMask  = 0x100000
)

// GetSclksel reg_sclk_sel
func (r *RegisterClkconfType) GetSclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkselMask) != 0
}

// SetSclksel reg_sclk_sel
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

// GetSclkactive reg_sclk_active
func (r *RegisterClkconfType) GetSclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSclkactiveMask) != 0
}

// SetSclkactive reg_sclk_active
func (r *RegisterClkconfType) SetSclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldSclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSclkactiveMask)
	}
}

// RegisterComdType I2C_COMD%s_REG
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

// GetCommand reg_command
func (r *RegisterComdType) GetCommand() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommandMask) >> RegisterComdFieldCommandShift)
}

// SetCommand reg_command
func (r *RegisterComdType) SetCommand(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommandMask)|(uint32(value)<<RegisterComdFieldCommandShift))
}

const (
	RegisterComdFieldCommanddoneShift = 31
	RegisterComdFieldCommanddoneMask  = 0x80000000
)

// GetCommanddone reg_command_done
func (r *RegisterComdType) GetCommanddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterComdFieldCommanddoneMask) != 0
}

// SetCommanddone reg_command_done
func (r *RegisterComdType) SetCommanddone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterComdFieldCommanddoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterComdFieldCommanddoneMask)
	}
}

// RegisterSclsttimeoutType I2C_SCL_ST_TIME_OUT_REG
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

// GetSclsttoi2c reg_scl_st_to_regno more than 23
func (r *RegisterSclsttimeoutType) GetSclsttoi2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclsttimeoutFieldSclsttoi2cMask) >> RegisterSclsttimeoutFieldSclsttoi2cShift)
}

// SetSclsttoi2c reg_scl_st_to_regno more than 23
func (r *RegisterSclsttimeoutType) SetSclsttoi2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclsttimeoutFieldSclsttoi2cMask)|(uint32(value)<<RegisterSclsttimeoutFieldSclsttoi2cShift))
}

// RegisterSclmainsttimeoutType I2C_SCL_MAIN_ST_TIME_OUT_REG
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

// GetSclmainsttoi2c reg_scl_main_st_to_regno more than 23
func (r *RegisterSclmainsttimeoutType) GetSclmainsttoi2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclmainsttimeoutFieldSclmainsttoi2cMask) >> RegisterSclmainsttimeoutFieldSclmainsttoi2cShift)
}

// SetSclmainsttoi2c reg_scl_main_st_to_regno more than 23
func (r *RegisterSclmainsttimeoutType) SetSclmainsttoi2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclmainsttimeoutFieldSclmainsttoi2cMask)|(uint32(value)<<RegisterSclmainsttimeoutFieldSclmainsttoi2cShift))
}

// RegisterSclspconfType I2C_SCL_SP_CONF_REG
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

// GetSclrstslven reg_scl_rst_slv_en
func (r *RegisterSclspconfType) GetSclrstslven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvenMask) != 0
}

// SetSclrstslven reg_scl_rst_slv_en
//
// SetSclrstslven sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSclspconfType) SetSclrstslven() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfe)|RegisterSclspconfFieldSclrstslvenMask)
}

const (
	RegisterSclspconfFieldSclrstslvnumShift = 1
	RegisterSclspconfFieldSclrstslvnumMask  = 0x3e
)

// GetSclrstslvnum reg_scl_rst_slv_num
func (r *RegisterSclspconfType) GetSclrstslvnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclrstslvnumMask) >> RegisterSclspconfFieldSclrstslvnumShift)
}

// SetSclrstslvnum reg_scl_rst_slv_num
func (r *RegisterSclspconfType) SetSclrstslvnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xc0)|(uint32(value)<<RegisterSclspconfFieldSclrstslvnumShift))
}

const (
	RegisterSclspconfFieldSclpdenShift = 6
	RegisterSclspconfFieldSclpdenMask  = 0x40
)

// GetSclpden reg_scl_pd_en
func (r *RegisterSclspconfType) GetSclpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSclpdenMask) != 0
}

// SetSclpden reg_scl_pd_en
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

// GetSdapden reg_sda_pd_en
func (r *RegisterSclspconfType) GetSdapden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclspconfFieldSdapdenMask) != 0
}

// SetSdapden reg_sda_pd_en
func (r *RegisterSclspconfType) SetSdapden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e)|RegisterSclspconfFieldSdapdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7e)&^RegisterSclspconfFieldSdapdenMask)
	}
}

// RegisterSclstretchconfType I2C_SCL_STRETCH_CONF_REG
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

// GetStretchprotectnum reg_stretch_protect_num
func (r *RegisterSclstretchconfType) GetStretchprotectnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldStretchprotectnumMask) >> RegisterSclstretchconfFieldStretchprotectnumShift)
}

// SetStretchprotectnum reg_stretch_protect_num
func (r *RegisterSclstretchconfType) SetStretchprotectnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3400)|(uint32(value)<<RegisterSclstretchconfFieldStretchprotectnumShift))
}

const (
	RegisterSclstretchconfFieldSlavesclstretchenShift = 10
	RegisterSclstretchconfFieldSlavesclstretchenMask  = 0x400
)

// GetSlavesclstretchen reg_slave_scl_stretch_en
func (r *RegisterSclstretchconfType) GetSlavesclstretchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavesclstretchenMask) != 0
}

// SetSlavesclstretchen reg_slave_scl_stretch_en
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

// ClearSlavesclstretchclr reg_slave_scl_stretch_clr
//
// ClearSlavesclstretchclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSclstretchconfType) ClearSlavesclstretchclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff)|RegisterSclstretchconfFieldSlavesclstretchclrMask)
}

const (
	RegisterSclstretchconfFieldSlavebyteackctlenShift = 12
	RegisterSclstretchconfFieldSlavebyteackctlenMask  = 0x1000
)

// GetSlavebyteackctlen reg_slave_byte_ack_ctl_en
func (r *RegisterSclstretchconfType) GetSlavebyteackctlen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavebyteackctlenMask) != 0
}

// SetSlavebyteackctlen reg_slave_byte_ack_ctl_en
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

// GetSlavebyteacklvl reg_slave_byte_ack_lvl
func (r *RegisterSclstretchconfType) GetSlavebyteacklvl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSclstretchconfFieldSlavebyteacklvlMask) != 0
}

// SetSlavebyteacklvl reg_slave_byte_ack_lvl
func (r *RegisterSclstretchconfType) SetSlavebyteacklvl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17ff)|RegisterSclstretchconfFieldSlavebyteacklvlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17ff)&^RegisterSclstretchconfFieldSlavebyteacklvlMask)
	}
}

// RegisterDateType I2C_DATE_REG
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

// GetDate reg_date
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate reg_date
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterTxfifostartaddrType I2C_TXFIFO_START_ADDR_REG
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

// GetTxfifostartaddr reg_txfifo_start_addr.
func (r *RegisterTxfifostartaddrType) GetTxfifostartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTxfifostartaddrFieldTxfifostartaddrMask) >> RegisterTxfifostartaddrFieldTxfifostartaddrShift)
}

// RegisterRxfifostartaddrType I2C_RXFIFO_START_ADDR_REG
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

// GetRxfifostartaddr reg_rxfifo_start_addr.
func (r *RegisterRxfifostartaddrType) GetRxfifostartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxfifostartaddrFieldRxfifostartaddrMask) >> RegisterRxfifostartaddrFieldRxfifostartaddrShift)
}
