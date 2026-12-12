//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package i2c0

import (
	"unsafe"
	"volatile"
)

var (
	I2c0 = (*_i2c0)(unsafe.Pointer(uintptr(0x40044000)))
	I2c1 = (*_i2c0)(unsafe.Pointer(uintptr(0x40048000)))

	Instances = [2]*_i2c0{
		I2c0,
		I2c1,
	}
)

type _i2c0 struct {
	Iccon             RegisterIcconType
	Ictar             RegisterIctarType
	Icsar             RegisterIcsarType
	_                 [4]byte
	Icdatacmd         RegisterIcdatacmdType
	Icsssclhcnt       RegisterIcsssclhcntType
	Icssscllcnt       RegisterIcssscllcntType
	Icfssclhcnt       RegisterIcfssclhcntType
	Icfsscllcnt       RegisterIcfsscllcntType
	_                 [8]byte
	Icintrstat        RegisterIcintrstatType
	Icintrmask        RegisterIcintrmaskType
	Icrawintrstat     RegisterIcrawintrstatType
	Icrxtl            RegisterIcrxtlType
	Ictxtl            RegisterIctxtlType
	Icclrintr         RegisterIcclrintrType
	Icclrrxunder      RegisterIcclrrxunderType
	Icclrrxover       RegisterIcclrrxoverType
	Icclrtxover       RegisterIcclrtxoverType
	Icclrrdreq        RegisterIcclrrdreqType
	Icclrtxabrt       RegisterIcclrtxabrtType
	Icclrrxdone       RegisterIcclrrxdoneType
	Icclractivity     RegisterIcclractivityType
	Icclrstopdet      RegisterIcclrstopdetType
	Icclrstartdet     RegisterIcclrstartdetType
	Icclrgencall      RegisterIcclrgencallType
	Icenable          RegisterIcenableType
	Icstatus          RegisterIcstatusType
	Ictxflr           RegisterIctxflrType
	Icrxflr           RegisterIcrxflrType
	Icsdahold         RegisterIcsdaholdType
	Ictxabrtsource    RegisterIctxabrtsourceType
	Icslvdatanackonly RegisterIcslvdatanackonlyType
	Icdmacr           RegisterIcdmacrType
	Icdmatdlr         RegisterIcdmatdlrType
	Icdmardlr         RegisterIcdmardlrType
	Icsdasetup        RegisterIcsdasetupType
	Icackgeneralcall  RegisterIcackgeneralcallType
	Icenablestatus    RegisterIcenablestatusType
	Icfsspklen        RegisterIcfsspklenType
	_                 [4]byte
	Icclrrestartdet   RegisterIcclrrestartdetType
	_                 [72]byte
	Iccompparam1      RegisterIccompparam1Type
	Iccompversion     RegisterIccompversionType
	Iccomptype        RegisterIccomptypeType
}

// RegisterIcconType I2C Control Register. This register can be written only when the DW_apb_i2c is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. Read/Write Access: - bit 10 is read only. - bit 11 is read only - bit 16 is read only - bit 17 is read only - bits 18 and 19 are read only.
type RegisterIcconType uint32

func (r *RegisterIcconType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcconType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcconType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcconType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcconType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcconFieldMaster_modeEnumType bool

const (
	// RegisterIcconFieldMastermodeEnumDisabled Master mode is disabled
	RegisterIcconFieldMastermodeEnumDisabled RegisterIcconFieldMaster_modeEnumType = false

	// RegisterIcconFieldMastermodeEnumEnabled Master mode is enabled
	RegisterIcconFieldMastermodeEnumEnabled RegisterIcconFieldMaster_modeEnumType = true

	RegisterIcconFieldMastermodeShift = 0
	RegisterIcconFieldMastermodeMask  = 0x1
)

// GetMastermode This bit controls whether the DW_apb_i2c master is enabled. NOTE: Software should ensure that if this bit is written with '1' then bit 6 should also be written with a '1'.
func (r *RegisterIcconType) GetMastermode() RegisterIcconFieldMaster_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldMastermodeMask) != 0
}

// SetMastermode This bit controls whether the DW_apb_i2c master is enabled. NOTE: Software should ensure that if this bit is written with '1' then bit 6 should also be written with a '1'.
func (r *RegisterIcconType) SetMastermode(value RegisterIcconFieldMaster_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldMastermodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldMastermodeMask)
	}
}

type RegisterIcconFieldSpeedEnumType uint8

const (
	// RegisterIcconFieldSpeedEnumStandard Standard Speed mode of operation
	RegisterIcconFieldSpeedEnumStandard RegisterIcconFieldSpeedEnumType = 0x1

	// RegisterIcconFieldSpeedEnumFast Fast or Fast Plus mode of operation
	RegisterIcconFieldSpeedEnumFast RegisterIcconFieldSpeedEnumType = 0x2

	// RegisterIcconFieldSpeedEnumHigh High Speed mode of operation
	RegisterIcconFieldSpeedEnumHigh RegisterIcconFieldSpeedEnumType = 0x3

	RegisterIcconFieldSpeedShift = 1
	RegisterIcconFieldSpeedMask  = 0x6
)

// GetSpeed These bits control at which speed the DW_apb_i2c operates; its setting is relevant only if one is operating the DW_apb_i2c in master mode. Hardware protects against illegal values being programmed by software. These bits must be programmed appropriately for slave mode also, as it is used to capture correct value of spike filter as per the speed mode. This register should be programmed only with a value in the range of 1 to IC_MAX_SPEED_MODE; otherwise, hardware updates this register with the value of IC_MAX_SPEED_MODE. 1: standard mode (100 kbit/s) 2: fast mode (<=400 kbit/s) or fast mode plus (<=1000Kbit/s) 3: high speed mode (3.4 Mbit/s) Note: This field is not applicable when IC_ULTRA_FAST_MODE=1
func (r *RegisterIcconType) GetSpeed() RegisterIcconFieldSpeedEnumType {
	return RegisterIcconFieldSpeedEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldSpeedMask) >> RegisterIcconFieldSpeedShift)
}

// SetSpeed These bits control at which speed the DW_apb_i2c operates; its setting is relevant only if one is operating the DW_apb_i2c in master mode. Hardware protects against illegal values being programmed by software. These bits must be programmed appropriately for slave mode also, as it is used to capture correct value of spike filter as per the speed mode. This register should be programmed only with a value in the range of 1 to IC_MAX_SPEED_MODE; otherwise, hardware updates this register with the value of IC_MAX_SPEED_MODE. 1: standard mode (100 kbit/s) 2: fast mode (<=400 kbit/s) or fast mode plus (<=1000Kbit/s) 3: high speed mode (3.4 Mbit/s) Note: This field is not applicable when IC_ULTRA_FAST_MODE=1
func (r *RegisterIcconType) SetSpeed(value RegisterIcconFieldSpeedEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldSpeedMask)|(uint32(value)<<RegisterIcconFieldSpeedShift))
}

type RegisterIcconFieldIc_10bitaddr_slaveEnumType bool

const (
	// RegisterIcconFieldIc10bitaddrslaveEnumAddr_7bits Slave 7Bit addressing
	RegisterIcconFieldIc10bitaddrslaveEnumAddr_7bits RegisterIcconFieldIc_10bitaddr_slaveEnumType = false

	// RegisterIcconFieldIc10bitaddrslaveEnumAddr_10bits Slave 10Bit addressing
	RegisterIcconFieldIc10bitaddrslaveEnumAddr_10bits RegisterIcconFieldIc_10bitaddr_slaveEnumType = true

	RegisterIcconFieldIc10bitaddrslaveShift = 3
	RegisterIcconFieldIc10bitaddrslaveMask  = 0x8
)

// GetIc10bitaddrslave When acting as a slave, this bit controls whether the DW_apb_i2c responds to 7- or 10-bit addresses. - 0: 7-bit addressing. The DW_apb_i2c ignores transactions that involve 10-bit addressing; for 7-bit addressing, only the lower 7 bits of the IC_SAR register are compared. - 1: 10-bit addressing. The DW_apb_i2c responds to only 10-bit addressing transfers that match the full 10 bits of the IC_SAR register.
func (r *RegisterIcconType) GetIc10bitaddrslave() RegisterIcconFieldIc_10bitaddr_slaveEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldIc10bitaddrslaveMask) != 0
}

// SetIc10bitaddrslave When acting as a slave, this bit controls whether the DW_apb_i2c responds to 7- or 10-bit addresses. - 0: 7-bit addressing. The DW_apb_i2c ignores transactions that involve 10-bit addressing; for 7-bit addressing, only the lower 7 bits of the IC_SAR register are compared. - 1: 10-bit addressing. The DW_apb_i2c responds to only 10-bit addressing transfers that match the full 10 bits of the IC_SAR register.
func (r *RegisterIcconType) SetIc10bitaddrslave(value RegisterIcconFieldIc_10bitaddr_slaveEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldIc10bitaddrslaveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldIc10bitaddrslaveMask)
	}
}

type RegisterIcconFieldIc_10bitaddr_masterEnumType bool

const (
	// RegisterIcconFieldIc10bitaddrmasterEnumAddr_7bits Master 7Bit addressing mode
	RegisterIcconFieldIc10bitaddrmasterEnumAddr_7bits RegisterIcconFieldIc_10bitaddr_masterEnumType = false

	// RegisterIcconFieldIc10bitaddrmasterEnumAddr_10bits Master 10Bit addressing mode
	RegisterIcconFieldIc10bitaddrmasterEnumAddr_10bits RegisterIcconFieldIc_10bitaddr_masterEnumType = true

	RegisterIcconFieldIc10bitaddrmasterShift = 4
	RegisterIcconFieldIc10bitaddrmasterMask  = 0x10
)

// GetIc10bitaddrmaster Controls whether the DW_apb_i2c starts its transfers in 7- or 10-bit addressing mode when acting as a master. - 0: 7-bit addressing - 1: 10-bit addressing
func (r *RegisterIcconType) GetIc10bitaddrmaster() RegisterIcconFieldIc_10bitaddr_masterEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldIc10bitaddrmasterMask) != 0
}

// SetIc10bitaddrmaster Controls whether the DW_apb_i2c starts its transfers in 7- or 10-bit addressing mode when acting as a master. - 0: 7-bit addressing - 1: 10-bit addressing
func (r *RegisterIcconType) SetIc10bitaddrmaster(value RegisterIcconFieldIc_10bitaddr_masterEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldIc10bitaddrmasterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldIc10bitaddrmasterMask)
	}
}

type RegisterIcconFieldIc_restart_enEnumType bool

const (
	// RegisterIcconFieldIcrestartenEnumDisabled Master restart disabled
	RegisterIcconFieldIcrestartenEnumDisabled RegisterIcconFieldIc_restart_enEnumType = false

	// RegisterIcconFieldIcrestartenEnumEnabled Master restart enabled
	RegisterIcconFieldIcrestartenEnumEnabled RegisterIcconFieldIc_restart_enEnumType = true

	RegisterIcconFieldIcrestartenShift = 5
	RegisterIcconFieldIcrestartenMask  = 0x20
)

// GetIcrestarten Determines whether RESTART conditions may be sent when acting as a master. Some older slaves do not support handling RESTART conditions; however, RESTART conditions are used in several DW_apb_i2c operations. When RESTART is disabled, the master is prohibited from performing the following functions: - Sending a START BYTE - Performing any high-speed mode operation - High-speed mode operation - Performing direction changes in combined format mode - Performing a read operation with a 10-bit address By replacing RESTART condition followed by a STOP and a subsequent START condition, split operations are broken down into multiple DW_apb_i2c transfers. If the above operations are performed, it will result in setting bit 6 (TX_ABRT) of the IC_RAW_INTR_STAT register. Reset value: ENABLED
func (r *RegisterIcconType) GetIcrestarten() RegisterIcconFieldIc_restart_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldIcrestartenMask) != 0
}

// SetIcrestarten Determines whether RESTART conditions may be sent when acting as a master. Some older slaves do not support handling RESTART conditions; however, RESTART conditions are used in several DW_apb_i2c operations. When RESTART is disabled, the master is prohibited from performing the following functions: - Sending a START BYTE - Performing any high-speed mode operation - High-speed mode operation - Performing direction changes in combined format mode - Performing a read operation with a 10-bit address By replacing RESTART condition followed by a STOP and a subsequent START condition, split operations are broken down into multiple DW_apb_i2c transfers. If the above operations are performed, it will result in setting bit 6 (TX_ABRT) of the IC_RAW_INTR_STAT register. Reset value: ENABLED
func (r *RegisterIcconType) SetIcrestarten(value RegisterIcconFieldIc_restart_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldIcrestartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldIcrestartenMask)
	}
}

type RegisterIcconFieldIc_slave_disableEnumType bool

const (
	// RegisterIcconFieldIcslavedisableEnumSlave_enabled Slave mode is enabled
	RegisterIcconFieldIcslavedisableEnumSlave_enabled RegisterIcconFieldIc_slave_disableEnumType = false

	// RegisterIcconFieldIcslavedisableEnumSlave_disabled Slave mode is disabled
	RegisterIcconFieldIcslavedisableEnumSlave_disabled RegisterIcconFieldIc_slave_disableEnumType = true

	RegisterIcconFieldIcslavedisableShift = 6
	RegisterIcconFieldIcslavedisableMask  = 0x40
)

// GetIcslavedisable This bit controls whether I2C has its slave disabled, which means once the presetn signal is applied, then this bit is set and the slave is disabled. If this bit is set (slave is disabled), DW_apb_i2c functions only as a master and does not perform any action that requires a slave. NOTE: Software should ensure that if this bit is written with 0, then bit 0 should also be written with a 0.
func (r *RegisterIcconType) GetIcslavedisable() RegisterIcconFieldIc_slave_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldIcslavedisableMask) != 0
}

// SetIcslavedisable This bit controls whether I2C has its slave disabled, which means once the presetn signal is applied, then this bit is set and the slave is disabled. If this bit is set (slave is disabled), DW_apb_i2c functions only as a master and does not perform any action that requires a slave. NOTE: Software should ensure that if this bit is written with 0, then bit 0 should also be written with a 0.
func (r *RegisterIcconType) SetIcslavedisable(value RegisterIcconFieldIc_slave_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldIcslavedisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldIcslavedisableMask)
	}
}

type RegisterIcconFieldStop_det_ifaddressedEnumType bool

const (
	// RegisterIcconFieldStopdetifaddressedEnumDisabled slave issues STOP_DET intr always
	RegisterIcconFieldStopdetifaddressedEnumDisabled RegisterIcconFieldStop_det_ifaddressedEnumType = false

	// RegisterIcconFieldStopdetifaddressedEnumEnabled slave issues STOP_DET intr only if addressed
	RegisterIcconFieldStopdetifaddressedEnumEnabled RegisterIcconFieldStop_det_ifaddressedEnumType = true

	RegisterIcconFieldStopdetifaddressedShift = 7
	RegisterIcconFieldStopdetifaddressedMask  = 0x80
)

// GetStopdetifaddressed In slave mode: - 1'b1: issues the STOP_DET interrupt only when it is addressed. - 1'b0: issues the STOP_DET irrespective of whether it's addressed or not. Reset value: 0x0 NOTE: During a general call address, this slave does not issue the STOP_DET interrupt if STOP_DET_IF_ADDRESSED = 1'b1, even if the slave responds to the general call address by generating ACK. The STOP_DET interrupt is generated only when the transmitted address matches the slave address (SAR).
func (r *RegisterIcconType) GetStopdetifaddressed() RegisterIcconFieldStop_det_ifaddressedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldStopdetifaddressedMask) != 0
}

// SetStopdetifaddressed In slave mode: - 1'b1: issues the STOP_DET interrupt only when it is addressed. - 1'b0: issues the STOP_DET irrespective of whether it's addressed or not. Reset value: 0x0 NOTE: During a general call address, this slave does not issue the STOP_DET interrupt if STOP_DET_IF_ADDRESSED = 1'b1, even if the slave responds to the general call address by generating ACK. The STOP_DET interrupt is generated only when the transmitted address matches the slave address (SAR).
func (r *RegisterIcconType) SetStopdetifaddressed(value RegisterIcconFieldStop_det_ifaddressedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldStopdetifaddressedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldStopdetifaddressedMask)
	}
}

type RegisterIcconFieldTx_empty_ctrlEnumType bool

const (
	// RegisterIcconFieldTxemptyctrlEnumDisabled Default behaviour of TX_EMPTY interrupt
	RegisterIcconFieldTxemptyctrlEnumDisabled RegisterIcconFieldTx_empty_ctrlEnumType = false

	// RegisterIcconFieldTxemptyctrlEnumEnabled Controlled generation of TX_EMPTY interrupt
	RegisterIcconFieldTxemptyctrlEnumEnabled RegisterIcconFieldTx_empty_ctrlEnumType = true

	RegisterIcconFieldTxemptyctrlShift = 8
	RegisterIcconFieldTxemptyctrlMask  = 0x100
)

// GetTxemptyctrl This bit controls the generation of the TX_EMPTY interrupt, as described in the IC_RAW_INTR_STAT register. Reset value: 0x0.
func (r *RegisterIcconType) GetTxemptyctrl() RegisterIcconFieldTx_empty_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldTxemptyctrlMask) != 0
}

// SetTxemptyctrl This bit controls the generation of the TX_EMPTY interrupt, as described in the IC_RAW_INTR_STAT register. Reset value: 0x0.
func (r *RegisterIcconType) SetTxemptyctrl(value RegisterIcconFieldTx_empty_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldTxemptyctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldTxemptyctrlMask)
	}
}

type RegisterIcconFieldRx_fifo_full_hld_ctrlEnumType bool

const (
	// RegisterIcconFieldRxfifofullhldctrlEnumDisabled Overflow when RX_FIFO is full
	RegisterIcconFieldRxfifofullhldctrlEnumDisabled RegisterIcconFieldRx_fifo_full_hld_ctrlEnumType = false

	// RegisterIcconFieldRxfifofullhldctrlEnumEnabled Hold bus when RX_FIFO is full
	RegisterIcconFieldRxfifofullhldctrlEnumEnabled RegisterIcconFieldRx_fifo_full_hld_ctrlEnumType = true

	RegisterIcconFieldRxfifofullhldctrlShift = 9
	RegisterIcconFieldRxfifofullhldctrlMask  = 0x200
)

// GetRxfifofullhldctrl This bit controls whether DW_apb_i2c should hold the bus when the Rx FIFO is physically full to its RX_BUFFER_DEPTH, as described in the IC_RX_FULL_HLD_BUS_EN parameter. Reset value: 0x0.
func (r *RegisterIcconType) GetRxfifofullhldctrl() RegisterIcconFieldRx_fifo_full_hld_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldRxfifofullhldctrlMask) != 0
}

// SetRxfifofullhldctrl This bit controls whether DW_apb_i2c should hold the bus when the Rx FIFO is physically full to its RX_BUFFER_DEPTH, as described in the IC_RX_FULL_HLD_BUS_EN parameter. Reset value: 0x0.
func (r *RegisterIcconType) SetRxfifofullhldctrl(value RegisterIcconFieldRx_fifo_full_hld_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcconFieldRxfifofullhldctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcconFieldRxfifofullhldctrlMask)
	}
}

const (
	RegisterIcconFieldStopdetifmasteractiveShift = 10
	RegisterIcconFieldStopdetifmasteractiveMask  = 0x400
)

// GetStopdetifmasteractive Master issues the STOP_DET interrupt irrespective of whether master is active or not
func (r *RegisterIcconType) GetStopdetifmasteractive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcconFieldStopdetifmasteractiveMask) != 0
}

// RegisterIctarType I2C Target Address Register This register is 12 bits wide, and bits 31:12 are reserved. This register can be written to only when IC_ENABLE[0] is set to 0. Note: If the software or application is aware that the DW_apb_i2c is not using the TAR address for the pending commands in the Tx FIFO, then it is possible to update the TAR address even while the Tx FIFO has entries (IC_STATUS[2]= 0). - It is not necessary to perform any write to this register if DW_apb_i2c is enabled as an I2C slave only.
type RegisterIctarType uint32

func (r *RegisterIctarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIctarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIctarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIctarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIctarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIctarFieldIctarShift = 0
	RegisterIctarFieldIctarMask  = 0x3ff
)

// GetIctar This is the target address for any master transaction. When transmitting a General Call, these bits are ignored. To generate a START BYTE, the CPU needs to write only once into these bits. If the IC_TAR and IC_SAR are the same, loopback exists but the FIFOs are shared between master and slave, so full loopback is not feasible. Only one direction loopback mode is supported (simplex), not duplex. A master cannot transmit to itself; it can transmit to only a slave.
func (r *RegisterIctarType) GetIctar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIctarFieldIctarMask) >> RegisterIctarFieldIctarShift)
}

// SetIctar This is the target address for any master transaction. When transmitting a General Call, these bits are ignored. To generate a START BYTE, the CPU needs to write only once into these bits. If the IC_TAR and IC_SAR are the same, loopback exists but the FIFOs are shared between master and slave, so full loopback is not feasible. Only one direction loopback mode is supported (simplex), not duplex. A master cannot transmit to itself; it can transmit to only a slave.
func (r *RegisterIctarType) SetIctar(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIctarFieldIctarMask)|(uint32(value)<<RegisterIctarFieldIctarShift))
}

type RegisterIctarFieldGc_or_startEnumType bool

const (
	// RegisterIctarFieldGcorstartEnumGeneral_call GENERAL_CALL byte transmission
	RegisterIctarFieldGcorstartEnumGeneral_call RegisterIctarFieldGc_or_startEnumType = false

	// RegisterIctarFieldGcorstartEnumStart_byte START byte transmission
	RegisterIctarFieldGcorstartEnumStart_byte RegisterIctarFieldGc_or_startEnumType = true

	RegisterIctarFieldGcorstartShift = 10
	RegisterIctarFieldGcorstartMask  = 0x400
)

// GetGcorstart If bit 11 (SPECIAL) is set to 1 and bit 13(Device-ID) is set to 0, then this bit indicates whether a General Call or START byte command is to be performed by the DW_apb_i2c. - 0: General Call Address - after issuing a General Call, only writes may be performed. Attempting to issue a read command results in setting bit 6 (TX_ABRT) of the IC_RAW_INTR_STAT register. The DW_apb_i2c remains in General Call mode until the SPECIAL bit value (bit 11) is cleared. - 1: START BYTE Reset value: 0x0
func (r *RegisterIctarType) GetGcorstart() RegisterIctarFieldGc_or_startEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctarFieldGcorstartMask) != 0
}

// SetGcorstart If bit 11 (SPECIAL) is set to 1 and bit 13(Device-ID) is set to 0, then this bit indicates whether a General Call or START byte command is to be performed by the DW_apb_i2c. - 0: General Call Address - after issuing a General Call, only writes may be performed. Attempting to issue a read command results in setting bit 6 (TX_ABRT) of the IC_RAW_INTR_STAT register. The DW_apb_i2c remains in General Call mode until the SPECIAL bit value (bit 11) is cleared. - 1: START BYTE Reset value: 0x0
func (r *RegisterIctarType) SetGcorstart(value RegisterIctarFieldGc_or_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIctarFieldGcorstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIctarFieldGcorstartMask)
	}
}

type RegisterIctarFieldSpecialEnumType bool

const (
	// RegisterIctarFieldSpecialEnumDisabled Disables programming of GENERAL_CALL or START_BYTE transmission
	RegisterIctarFieldSpecialEnumDisabled RegisterIctarFieldSpecialEnumType = false

	// RegisterIctarFieldSpecialEnumEnabled Enables programming of GENERAL_CALL or START_BYTE transmission
	RegisterIctarFieldSpecialEnumEnabled RegisterIctarFieldSpecialEnumType = true

	RegisterIctarFieldSpecialShift = 11
	RegisterIctarFieldSpecialMask  = 0x800
)

// GetSpecial This bit indicates whether software performs a Device-ID or General Call or START BYTE command. - 0: ignore bit 10 GC_OR_START and use IC_TAR normally - 1: perform special I2C command as specified in Device_ID or GC_OR_START bit Reset value: 0x0
func (r *RegisterIctarType) GetSpecial() RegisterIctarFieldSpecialEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctarFieldSpecialMask) != 0
}

// SetSpecial This bit indicates whether software performs a Device-ID or General Call or START BYTE command. - 0: ignore bit 10 GC_OR_START and use IC_TAR normally - 1: perform special I2C command as specified in Device_ID or GC_OR_START bit Reset value: 0x0
func (r *RegisterIctarType) SetSpecial(value RegisterIctarFieldSpecialEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIctarFieldSpecialMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIctarFieldSpecialMask)
	}
}

// RegisterIcsarType I2C Slave Address Register
type RegisterIcsarType uint32

func (r *RegisterIcsarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcsarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcsarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcsarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsarFieldIcsarShift = 0
	RegisterIcsarFieldIcsarMask  = 0x3ff
)

// GetIcsar The IC_SAR holds the slave address when the I2C is operating as a slave. For 7-bit addressing, only IC_SAR[6:0] is used. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. Note: The default values cannot be any of the reserved address locations: that is, 0x00 to 0x07, or 0x78 to 0x7f. The correct operation of the device is not guaranteed if you program the IC_SAR or IC_TAR to a reserved value. Refer to <<table_I2C_firstbyte_bit_defs>> for a complete list of these reserved values.
func (r *RegisterIcsarType) GetIcsar() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsarFieldIcsarMask) >> RegisterIcsarFieldIcsarShift)
}

// SetIcsar The IC_SAR holds the slave address when the I2C is operating as a slave. For 7-bit addressing, only IC_SAR[6:0] is used. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. Note: The default values cannot be any of the reserved address locations: that is, 0x00 to 0x07, or 0x78 to 0x7f. The correct operation of the device is not guaranteed if you program the IC_SAR or IC_TAR to a reserved value. Refer to <<table_I2C_firstbyte_bit_defs>> for a complete list of these reserved values.
func (r *RegisterIcsarType) SetIcsar(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcsarFieldIcsarMask)|(uint32(value)<<RegisterIcsarFieldIcsarShift))
}

// RegisterIcdatacmdType I2C Rx/Tx Data Buffer and Command Register; this is the register the CPU writes to when filling the TX FIFO and the CPU reads from when retrieving bytes from RX FIFO. The size of the register changes as follows: Write: - 11 bits when IC_EMPTYFIFO_HOLD_MASTER_EN=1 - 9 bits when IC_EMPTYFIFO_HOLD_MASTER_EN=0 Read: - 12 bits when IC_FIRST_DATA_BYTE_STATUS = 1 - 8 bits when IC_FIRST_DATA_BYTE_STATUS = 0 Note: In order for the DW_apb_i2c to continue acknowledging reads, a read command should be written for every byte that is to be received; otherwise the DW_apb_i2c will stop acknowledging.
type RegisterIcdatacmdType uint32

func (r *RegisterIcdatacmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcdatacmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIcdatacmdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIcdatacmdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)&^mask)
}

func (r *RegisterIcdatacmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcdatacmdFieldDatShift = 0
	RegisterIcdatacmdFieldDatMask  = 0xff
)

// GetDat This register contains the data to be transmitted or received on the I2C bus. If you are writing to this register and want to perform a read, bits 7:0 (DAT) are ignored by the DW_apb_i2c. However, when you read this register, these bits return the value of data received on the DW_apb_i2c interface. Reset value: 0x0
func (r *RegisterIcdatacmdType) GetDat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcdatacmdFieldDatMask) >> RegisterIcdatacmdFieldDatShift)
}

// SetDat This register contains the data to be transmitted or received on the I2C bus. If you are writing to this register and want to perform a read, bits 7:0 (DAT) are ignored by the DW_apb_i2c. However, when you read this register, these bits return the value of data received on the DW_apb_i2c interface. Reset value: 0x0
func (r *RegisterIcdatacmdType) SetDat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterIcdatacmdFieldDatShift))
}

type RegisterIcdatacmdFieldCmdEnumType bool

const (
	// RegisterIcdatacmdFieldCmdEnumWrite Master Write Command
	RegisterIcdatacmdFieldCmdEnumWrite RegisterIcdatacmdFieldCmdEnumType = false

	// RegisterIcdatacmdFieldCmdEnumRead Master Read Command
	RegisterIcdatacmdFieldCmdEnumRead RegisterIcdatacmdFieldCmdEnumType = true

	RegisterIcdatacmdFieldCmdShift = 8
	RegisterIcdatacmdFieldCmdMask  = 0x100
)

// GetCmd This bit controls whether a read or a write is performed. This bit does not control the direction when the DW_apb_i2con acts as a slave. It controls only the direction when it acts as a master. When a command is entered in the TX FIFO, this bit distinguishes the write and read commands. In slave-receiver mode, this bit is a 'don't care' because writes to this register are not required. In slave-transmitter mode, a '0' indicates that the data in IC_DATA_CMD is to be transmitted. When programming this bit, you should remember the following: attempting to perform a read operation after a General Call command has been sent results in a TX_ABRT interrupt (bit 6 of the IC_RAW_INTR_STAT register), unless bit 11 (SPECIAL) in the IC_TAR register has been cleared. If a '1' is written to this bit after receiving a RD_REQ interrupt, then a TX_ABRT interrupt occurs. Reset value: 0x0
func (r *RegisterIcdatacmdType) GetCmd() RegisterIcdatacmdFieldCmdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdatacmdFieldCmdMask) != 0
}

// SetCmd This bit controls whether a read or a write is performed. This bit does not control the direction when the DW_apb_i2con acts as a slave. It controls only the direction when it acts as a master. When a command is entered in the TX FIFO, this bit distinguishes the write and read commands. In slave-receiver mode, this bit is a 'don't care' because writes to this register are not required. In slave-transmitter mode, a '0' indicates that the data in IC_DATA_CMD is to be transmitted. When programming this bit, you should remember the following: attempting to perform a read operation after a General Call command has been sent results in a TX_ABRT interrupt (bit 6 of the IC_RAW_INTR_STAT register), unless bit 11 (SPECIAL) in the IC_TAR register has been cleared. If a '1' is written to this bit after receiving a RD_REQ interrupt, then a TX_ABRT interrupt occurs. Reset value: 0x0
//
// SetCmd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcdatacmdType) SetCmd() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterIcdatacmdFieldCmdMask)
}

type RegisterIcdatacmdFieldStopEnumType bool

const (
	// RegisterIcdatacmdFieldStopEnumDisable Don't Issue STOP after this command
	RegisterIcdatacmdFieldStopEnumDisable RegisterIcdatacmdFieldStopEnumType = false

	// RegisterIcdatacmdFieldStopEnumEnable Issue STOP after this command
	RegisterIcdatacmdFieldStopEnumEnable RegisterIcdatacmdFieldStopEnumType = true

	RegisterIcdatacmdFieldStopShift = 9
	RegisterIcdatacmdFieldStopMask  = 0x200
)

// GetStop This bit controls whether a STOP is issued after the byte is sent or received. - 1 - STOP is issued after this byte, regardless of whether or not the Tx FIFO is empty. If the Tx FIFO is not empty, the master immediately tries to start a new transfer by issuing a START and arbitrating for the bus. - 0 - STOP is not issued after this byte, regardless of whether or not the Tx FIFO is empty. If the Tx FIFO is not empty, the master continues the current transfer by sending/receiving data bytes according to the value of the CMD bit. If the Tx FIFO is empty, the master holds the SCL line low and stalls the bus until a new command is available in the Tx FIFO. Reset value: 0x0
func (r *RegisterIcdatacmdType) GetStop() RegisterIcdatacmdFieldStopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdatacmdFieldStopMask) != 0
}

// SetStop This bit controls whether a STOP is issued after the byte is sent or received. - 1 - STOP is issued after this byte, regardless of whether or not the Tx FIFO is empty. If the Tx FIFO is not empty, the master immediately tries to start a new transfer by issuing a START and arbitrating for the bus. - 0 - STOP is not issued after this byte, regardless of whether or not the Tx FIFO is empty. If the Tx FIFO is not empty, the master continues the current transfer by sending/receiving data bytes according to the value of the CMD bit. If the Tx FIFO is empty, the master holds the SCL line low and stalls the bus until a new command is available in the Tx FIFO. Reset value: 0x0
//
// SetStop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcdatacmdType) SetStop() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterIcdatacmdFieldStopMask)
}

type RegisterIcdatacmdFieldRestartEnumType bool

const (
	// RegisterIcdatacmdFieldRestartEnumDisable Don't Issue RESTART before this command
	RegisterIcdatacmdFieldRestartEnumDisable RegisterIcdatacmdFieldRestartEnumType = false

	// RegisterIcdatacmdFieldRestartEnumEnable Issue RESTART before this command
	RegisterIcdatacmdFieldRestartEnumEnable RegisterIcdatacmdFieldRestartEnumType = true

	RegisterIcdatacmdFieldRestartShift = 10
	RegisterIcdatacmdFieldRestartMask  = 0x400
)

// GetRestart This bit controls whether a RESTART is issued before the byte is sent or received. 1 - If IC_RESTART_EN is 1, a RESTART is issued before the data is sent/received (according to the value of CMD), regardless of whether or not the transfer direction is changing from the previous command; if IC_RESTART_EN is 0, a STOP followed by a START is issued instead. 0 - If IC_RESTART_EN is 1, a RESTART is issued only if the transfer direction is changing from the previous command; if IC_RESTART_EN is 0, a STOP followed by a START is issued instead. Reset value: 0x0
func (r *RegisterIcdatacmdType) GetRestart() RegisterIcdatacmdFieldRestartEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdatacmdFieldRestartMask) != 0
}

// SetRestart This bit controls whether a RESTART is issued before the byte is sent or received. 1 - If IC_RESTART_EN is 1, a RESTART is issued before the data is sent/received (according to the value of CMD), regardless of whether or not the transfer direction is changing from the previous command; if IC_RESTART_EN is 0, a STOP followed by a START is issued instead. 0 - If IC_RESTART_EN is 1, a RESTART is issued only if the transfer direction is changing from the previous command; if IC_RESTART_EN is 0, a STOP followed by a START is issued instead. Reset value: 0x0
//
// SetRestart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcdatacmdType) SetRestart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterIcdatacmdFieldRestartMask)
}

type RegisterIcdatacmdFieldFirst_data_byteEnumType bool

const (
	// RegisterIcdatacmdFieldFirstdatabyteEnumInactive Sequential data byte received
	RegisterIcdatacmdFieldFirstdatabyteEnumInactive RegisterIcdatacmdFieldFirst_data_byteEnumType = false

	// RegisterIcdatacmdFieldFirstdatabyteEnumActive Non sequential data byte received
	RegisterIcdatacmdFieldFirstdatabyteEnumActive RegisterIcdatacmdFieldFirst_data_byteEnumType = true

	RegisterIcdatacmdFieldFirstdatabyteShift = 11
	RegisterIcdatacmdFieldFirstdatabyteMask  = 0x800
)

// GetFirstdatabyte Indicates the first data byte received after the address phase for receive transfer in Master receiver or Slave receiver mode. Reset value : 0x0 NOTE: In case of APB_DATA_WIDTH=8, 1. The user has to perform two APB Reads to IC_DATA_CMD in order to get status on 11 bit. 2. In order to read the 11 bit, the user has to perform the first data byte read [7:0] (offset 0x10) and then perform the second read [15:8] (offset 0x11) in order to know the status of 11 bit (whether the data received in previous read is a first data byte or not). 3. The 11th bit is an optional read field, user can ignore 2nd byte read [15:8] (offset 0x11) if not interested in FIRST_DATA_BYTE status.
func (r *RegisterIcdatacmdType) GetFirstdatabyte() RegisterIcdatacmdFieldFirst_data_byteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdatacmdFieldFirstdatabyteMask) != 0
}

// RegisterIcsssclhcntType Standard Speed I2C Clock SCL High Count Register
type RegisterIcsssclhcntType uint32

func (r *RegisterIcsssclhcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsssclhcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcsssclhcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcsssclhcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcsssclhcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsssclhcntFieldIcsssclhcntShift = 0
	RegisterIcsssclhcntFieldIcsssclhcntMask  = 0xffff
)

// GetIcsssclhcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock high-period count for standard speed. For more information, refer to 'IC_CLK Frequency Configuration'. This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 6; hardware prevents values less than this being written, and if attempted results in 6 being set. For designs with APB_DATA_WIDTH = 8, the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed. NOTE: This register must not be programmed to a value higher than 65525, because DW_apb_i2c uses a 16-bit counter to flag an I2C bus idle condition when this counter reaches a value of IC_SS_SCL_HCNT + 10.
func (r *RegisterIcsssclhcntType) GetIcsssclhcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsssclhcntFieldIcsssclhcntMask) >> RegisterIcsssclhcntFieldIcsssclhcntShift)
}

// SetIcsssclhcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock high-period count for standard speed. For more information, refer to 'IC_CLK Frequency Configuration'. This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 6; hardware prevents values less than this being written, and if attempted results in 6 being set. For designs with APB_DATA_WIDTH = 8, the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed. NOTE: This register must not be programmed to a value higher than 65525, because DW_apb_i2c uses a 16-bit counter to flag an I2C bus idle condition when this counter reaches a value of IC_SS_SCL_HCNT + 10.
func (r *RegisterIcsssclhcntType) SetIcsssclhcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcsssclhcntFieldIcsssclhcntMask)|(uint32(value)<<RegisterIcsssclhcntFieldIcsssclhcntShift))
}

// RegisterIcssscllcntType Standard Speed I2C Clock SCL Low Count Register
type RegisterIcssscllcntType uint32

func (r *RegisterIcssscllcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcssscllcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcssscllcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcssscllcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcssscllcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcssscllcntFieldIcssscllcntShift = 0
	RegisterIcssscllcntFieldIcssscllcntMask  = 0xffff
)

// GetIcssscllcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock low period count for standard speed. For more information, refer to 'IC_CLK Frequency Configuration' This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 8; hardware prevents values less than this being written, and if attempted, results in 8 being set. For designs with APB_DATA_WIDTH = 8, the order of programming is important to ensure the correct operation of DW_apb_i2c. The lower byte must be programmed first, and then the upper byte is programmed.
func (r *RegisterIcssscllcntType) GetIcssscllcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcssscllcntFieldIcssscllcntMask) >> RegisterIcssscllcntFieldIcssscllcntShift)
}

// SetIcssscllcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock low period count for standard speed. For more information, refer to 'IC_CLK Frequency Configuration' This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 8; hardware prevents values less than this being written, and if attempted, results in 8 being set. For designs with APB_DATA_WIDTH = 8, the order of programming is important to ensure the correct operation of DW_apb_i2c. The lower byte must be programmed first, and then the upper byte is programmed.
func (r *RegisterIcssscllcntType) SetIcssscllcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcssscllcntFieldIcssscllcntMask)|(uint32(value)<<RegisterIcssscllcntFieldIcssscllcntShift))
}

// RegisterIcfssclhcntType Fast Mode or Fast Mode Plus I2C Clock SCL High Count Register
type RegisterIcfssclhcntType uint32

func (r *RegisterIcfssclhcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcfssclhcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcfssclhcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcfssclhcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcfssclhcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcfssclhcntFieldIcfssclhcntShift = 0
	RegisterIcfssclhcntFieldIcfssclhcntMask  = 0xffff
)

// GetIcfssclhcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock high-period count for fast mode or fast mode plus. It is used in high-speed mode to send the Master Code and START BYTE or General CALL. For more information, refer to 'IC_CLK Frequency Configuration'. This register goes away and becomes read-only returning 0s if IC_MAX_SPEED_MODE = standard. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 6; hardware prevents values less than this being written, and if attempted results in 6 being set. For designs with APB_DATA_WIDTH == 8 the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed.
func (r *RegisterIcfssclhcntType) GetIcfssclhcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcfssclhcntFieldIcfssclhcntMask) >> RegisterIcfssclhcntFieldIcfssclhcntShift)
}

// SetIcfssclhcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock high-period count for fast mode or fast mode plus. It is used in high-speed mode to send the Master Code and START BYTE or General CALL. For more information, refer to 'IC_CLK Frequency Configuration'. This register goes away and becomes read-only returning 0s if IC_MAX_SPEED_MODE = standard. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 6; hardware prevents values less than this being written, and if attempted results in 6 being set. For designs with APB_DATA_WIDTH == 8 the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed.
func (r *RegisterIcfssclhcntType) SetIcfssclhcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcfssclhcntFieldIcfssclhcntMask)|(uint32(value)<<RegisterIcfssclhcntFieldIcfssclhcntShift))
}

// RegisterIcfsscllcntType Fast Mode or Fast Mode Plus I2C Clock SCL Low Count Register
type RegisterIcfsscllcntType uint32

func (r *RegisterIcfsscllcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcfsscllcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcfsscllcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcfsscllcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcfsscllcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcfsscllcntFieldIcfsscllcntShift = 0
	RegisterIcfsscllcntFieldIcfsscllcntMask  = 0xffff
)

// GetIcfsscllcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock low period count for fast speed. It is used in high-speed mode to send the Master Code and START BYTE or General CALL. For more information, refer to 'IC_CLK Frequency Configuration'. This register goes away and becomes read-only returning 0s if IC_MAX_SPEED_MODE = standard. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 8; hardware prevents values less than this being written, and if attempted results in 8 being set. For designs with APB_DATA_WIDTH = 8 the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed. If the value is less than 8 then the count value gets changed to 8.
func (r *RegisterIcfsscllcntType) GetIcfsscllcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcfsscllcntFieldIcfsscllcntMask) >> RegisterIcfsscllcntFieldIcfsscllcntShift)
}

// SetIcfsscllcnt This register must be set before any I2C bus transaction can take place to ensure proper I/O timing. This register sets the SCL clock low period count for fast speed. It is used in high-speed mode to send the Master Code and START BYTE or General CALL. For more information, refer to 'IC_CLK Frequency Configuration'. This register goes away and becomes read-only returning 0s if IC_MAX_SPEED_MODE = standard. This register can be written only when the I2C interface is disabled, which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 8; hardware prevents values less than this being written, and if attempted results in 8 being set. For designs with APB_DATA_WIDTH = 8 the order of programming is important to ensure the correct operation of the DW_apb_i2c. The lower byte must be programmed first. Then the upper byte is programmed. If the value is less than 8 then the count value gets changed to 8.
func (r *RegisterIcfsscllcntType) SetIcfsscllcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcfsscllcntFieldIcfsscllcntMask)|(uint32(value)<<RegisterIcfsscllcntFieldIcfsscllcntShift))
}

// RegisterIcintrstatType I2C Interrupt Status Register Each bit in this register has a corresponding mask bit in the IC_INTR_MASK register. These bits are cleared by reading the matching interrupt clear register. The unmasked raw versions of these bits are available in the IC_RAW_INTR_STAT register.
type RegisterIcintrstatType uint32

func (r *RegisterIcintrstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcintrstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcintrstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcintrstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcintrstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcintrstatFieldR_rx_underEnumType bool

const (
	// RegisterIcintrstatFieldRrxunderEnumInactive RX_UNDER interrupt is inactive
	RegisterIcintrstatFieldRrxunderEnumInactive RegisterIcintrstatFieldR_rx_underEnumType = false

	// RegisterIcintrstatFieldRrxunderEnumActive RX_UNDER interrupt is active
	RegisterIcintrstatFieldRrxunderEnumActive RegisterIcintrstatFieldR_rx_underEnumType = true

	RegisterIcintrstatFieldRrxunderShift = 0
	RegisterIcintrstatFieldRrxunderMask  = 0x1
)

// GetRrxunder See IC_RAW_INTR_STAT for a detailed description of R_RX_UNDER bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrxunder() RegisterIcintrstatFieldR_rx_underEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrxunderMask) != 0
}

type RegisterIcintrstatFieldR_rx_overEnumType bool

const (
	// RegisterIcintrstatFieldRrxoverEnumInactive R_RX_OVER interrupt is inactive
	RegisterIcintrstatFieldRrxoverEnumInactive RegisterIcintrstatFieldR_rx_overEnumType = false

	// RegisterIcintrstatFieldRrxoverEnumActive R_RX_OVER interrupt is active
	RegisterIcintrstatFieldRrxoverEnumActive RegisterIcintrstatFieldR_rx_overEnumType = true

	RegisterIcintrstatFieldRrxoverShift = 1
	RegisterIcintrstatFieldRrxoverMask  = 0x2
)

// GetRrxover See IC_RAW_INTR_STAT for a detailed description of R_RX_OVER bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrxover() RegisterIcintrstatFieldR_rx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrxoverMask) != 0
}

type RegisterIcintrstatFieldR_rx_fullEnumType bool

const (
	// RegisterIcintrstatFieldRrxfullEnumInactive R_RX_FULL interrupt is inactive
	RegisterIcintrstatFieldRrxfullEnumInactive RegisterIcintrstatFieldR_rx_fullEnumType = false

	// RegisterIcintrstatFieldRrxfullEnumActive R_RX_FULL interrupt is active
	RegisterIcintrstatFieldRrxfullEnumActive RegisterIcintrstatFieldR_rx_fullEnumType = true

	RegisterIcintrstatFieldRrxfullShift = 2
	RegisterIcintrstatFieldRrxfullMask  = 0x4
)

// GetRrxfull See IC_RAW_INTR_STAT for a detailed description of R_RX_FULL bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrxfull() RegisterIcintrstatFieldR_rx_fullEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrxfullMask) != 0
}

type RegisterIcintrstatFieldR_tx_overEnumType bool

const (
	// RegisterIcintrstatFieldRtxoverEnumInactive R_TX_OVER interrupt is inactive
	RegisterIcintrstatFieldRtxoverEnumInactive RegisterIcintrstatFieldR_tx_overEnumType = false

	// RegisterIcintrstatFieldRtxoverEnumActive R_TX_OVER interrupt is active
	RegisterIcintrstatFieldRtxoverEnumActive RegisterIcintrstatFieldR_tx_overEnumType = true

	RegisterIcintrstatFieldRtxoverShift = 3
	RegisterIcintrstatFieldRtxoverMask  = 0x8
)

// GetRtxover See IC_RAW_INTR_STAT for a detailed description of R_TX_OVER bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRtxover() RegisterIcintrstatFieldR_tx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRtxoverMask) != 0
}

type RegisterIcintrstatFieldR_tx_emptyEnumType bool

const (
	// RegisterIcintrstatFieldRtxemptyEnumInactive R_TX_EMPTY interrupt is inactive
	RegisterIcintrstatFieldRtxemptyEnumInactive RegisterIcintrstatFieldR_tx_emptyEnumType = false

	// RegisterIcintrstatFieldRtxemptyEnumActive R_TX_EMPTY interrupt is active
	RegisterIcintrstatFieldRtxemptyEnumActive RegisterIcintrstatFieldR_tx_emptyEnumType = true

	RegisterIcintrstatFieldRtxemptyShift = 4
	RegisterIcintrstatFieldRtxemptyMask  = 0x10
)

// GetRtxempty See IC_RAW_INTR_STAT for a detailed description of R_TX_EMPTY bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRtxempty() RegisterIcintrstatFieldR_tx_emptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRtxemptyMask) != 0
}

type RegisterIcintrstatFieldR_rd_reqEnumType bool

const (
	// RegisterIcintrstatFieldRrdreqEnumInactive R_RD_REQ interrupt is inactive
	RegisterIcintrstatFieldRrdreqEnumInactive RegisterIcintrstatFieldR_rd_reqEnumType = false

	// RegisterIcintrstatFieldRrdreqEnumActive R_RD_REQ interrupt is active
	RegisterIcintrstatFieldRrdreqEnumActive RegisterIcintrstatFieldR_rd_reqEnumType = true

	RegisterIcintrstatFieldRrdreqShift = 5
	RegisterIcintrstatFieldRrdreqMask  = 0x20
)

// GetRrdreq See IC_RAW_INTR_STAT for a detailed description of R_RD_REQ bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrdreq() RegisterIcintrstatFieldR_rd_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrdreqMask) != 0
}

type RegisterIcintrstatFieldR_tx_abrtEnumType bool

const (
	// RegisterIcintrstatFieldRtxabrtEnumInactive R_TX_ABRT interrupt is inactive
	RegisterIcintrstatFieldRtxabrtEnumInactive RegisterIcintrstatFieldR_tx_abrtEnumType = false

	// RegisterIcintrstatFieldRtxabrtEnumActive R_TX_ABRT interrupt is active
	RegisterIcintrstatFieldRtxabrtEnumActive RegisterIcintrstatFieldR_tx_abrtEnumType = true

	RegisterIcintrstatFieldRtxabrtShift = 6
	RegisterIcintrstatFieldRtxabrtMask  = 0x40
)

// GetRtxabrt See IC_RAW_INTR_STAT for a detailed description of R_TX_ABRT bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRtxabrt() RegisterIcintrstatFieldR_tx_abrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRtxabrtMask) != 0
}

type RegisterIcintrstatFieldR_rx_doneEnumType bool

const (
	// RegisterIcintrstatFieldRrxdoneEnumInactive R_RX_DONE interrupt is inactive
	RegisterIcintrstatFieldRrxdoneEnumInactive RegisterIcintrstatFieldR_rx_doneEnumType = false

	// RegisterIcintrstatFieldRrxdoneEnumActive R_RX_DONE interrupt is active
	RegisterIcintrstatFieldRrxdoneEnumActive RegisterIcintrstatFieldR_rx_doneEnumType = true

	RegisterIcintrstatFieldRrxdoneShift = 7
	RegisterIcintrstatFieldRrxdoneMask  = 0x80
)

// GetRrxdone See IC_RAW_INTR_STAT for a detailed description of R_RX_DONE bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrxdone() RegisterIcintrstatFieldR_rx_doneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrxdoneMask) != 0
}

type RegisterIcintrstatFieldR_activityEnumType bool

const (
	// RegisterIcintrstatFieldRactivityEnumInactive R_ACTIVITY interrupt is inactive
	RegisterIcintrstatFieldRactivityEnumInactive RegisterIcintrstatFieldR_activityEnumType = false

	// RegisterIcintrstatFieldRactivityEnumActive R_ACTIVITY interrupt is active
	RegisterIcintrstatFieldRactivityEnumActive RegisterIcintrstatFieldR_activityEnumType = true

	RegisterIcintrstatFieldRactivityShift = 8
	RegisterIcintrstatFieldRactivityMask  = 0x100
)

// GetRactivity See IC_RAW_INTR_STAT for a detailed description of R_ACTIVITY bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRactivity() RegisterIcintrstatFieldR_activityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRactivityMask) != 0
}

type RegisterIcintrstatFieldR_stop_detEnumType bool

const (
	// RegisterIcintrstatFieldRstopdetEnumInactive R_STOP_DET interrupt is inactive
	RegisterIcintrstatFieldRstopdetEnumInactive RegisterIcintrstatFieldR_stop_detEnumType = false

	// RegisterIcintrstatFieldRstopdetEnumActive R_STOP_DET interrupt is active
	RegisterIcintrstatFieldRstopdetEnumActive RegisterIcintrstatFieldR_stop_detEnumType = true

	RegisterIcintrstatFieldRstopdetShift = 9
	RegisterIcintrstatFieldRstopdetMask  = 0x200
)

// GetRstopdet See IC_RAW_INTR_STAT for a detailed description of R_STOP_DET bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRstopdet() RegisterIcintrstatFieldR_stop_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRstopdetMask) != 0
}

type RegisterIcintrstatFieldR_start_detEnumType bool

const (
	// RegisterIcintrstatFieldRstartdetEnumInactive R_START_DET interrupt is inactive
	RegisterIcintrstatFieldRstartdetEnumInactive RegisterIcintrstatFieldR_start_detEnumType = false

	// RegisterIcintrstatFieldRstartdetEnumActive R_START_DET interrupt is active
	RegisterIcintrstatFieldRstartdetEnumActive RegisterIcintrstatFieldR_start_detEnumType = true

	RegisterIcintrstatFieldRstartdetShift = 10
	RegisterIcintrstatFieldRstartdetMask  = 0x400
)

// GetRstartdet See IC_RAW_INTR_STAT for a detailed description of R_START_DET bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRstartdet() RegisterIcintrstatFieldR_start_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRstartdetMask) != 0
}

type RegisterIcintrstatFieldR_gen_callEnumType bool

const (
	// RegisterIcintrstatFieldRgencallEnumInactive R_GEN_CALL interrupt is inactive
	RegisterIcintrstatFieldRgencallEnumInactive RegisterIcintrstatFieldR_gen_callEnumType = false

	// RegisterIcintrstatFieldRgencallEnumActive R_GEN_CALL interrupt is active
	RegisterIcintrstatFieldRgencallEnumActive RegisterIcintrstatFieldR_gen_callEnumType = true

	RegisterIcintrstatFieldRgencallShift = 11
	RegisterIcintrstatFieldRgencallMask  = 0x800
)

// GetRgencall See IC_RAW_INTR_STAT for a detailed description of R_GEN_CALL bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRgencall() RegisterIcintrstatFieldR_gen_callEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRgencallMask) != 0
}

type RegisterIcintrstatFieldR_restart_detEnumType bool

const (
	// RegisterIcintrstatFieldRrestartdetEnumInactive R_RESTART_DET interrupt is inactive
	RegisterIcintrstatFieldRrestartdetEnumInactive RegisterIcintrstatFieldR_restart_detEnumType = false

	// RegisterIcintrstatFieldRrestartdetEnumActive R_RESTART_DET interrupt is active
	RegisterIcintrstatFieldRrestartdetEnumActive RegisterIcintrstatFieldR_restart_detEnumType = true

	RegisterIcintrstatFieldRrestartdetShift = 12
	RegisterIcintrstatFieldRrestartdetMask  = 0x1000
)

// GetRrestartdet See IC_RAW_INTR_STAT for a detailed description of R_RESTART_DET bit. Reset value: 0x0
func (r *RegisterIcintrstatType) GetRrestartdet() RegisterIcintrstatFieldR_restart_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrstatFieldRrestartdetMask) != 0
}

// RegisterIcintrmaskType I2C Interrupt Mask Register. These bits mask their corresponding interrupt status bits. This register is active low; a value of 0 masks the interrupt, whereas a value of 1 unmasks the interrupt.
type RegisterIcintrmaskType uint32

func (r *RegisterIcintrmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcintrmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcintrmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcintrmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcintrmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcintrmaskFieldM_rx_underEnumType bool

const (
	// RegisterIcintrmaskFieldMrxunderEnumEnabled RX_UNDER interrupt is masked
	RegisterIcintrmaskFieldMrxunderEnumEnabled RegisterIcintrmaskFieldM_rx_underEnumType = false

	// RegisterIcintrmaskFieldMrxunderEnumDisabled RX_UNDER interrupt is unmasked
	RegisterIcintrmaskFieldMrxunderEnumDisabled RegisterIcintrmaskFieldM_rx_underEnumType = true

	RegisterIcintrmaskFieldMrxunderShift = 0
	RegisterIcintrmaskFieldMrxunderMask  = 0x1
)

// GetMrxunder This bit masks the R_RX_UNDER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMrxunder() RegisterIcintrmaskFieldM_rx_underEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrxunderMask) != 0
}

// SetMrxunder This bit masks the R_RX_UNDER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMrxunder(value RegisterIcintrmaskFieldM_rx_underEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrxunderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrxunderMask)
	}
}

type RegisterIcintrmaskFieldM_rx_overEnumType bool

const (
	// RegisterIcintrmaskFieldMrxoverEnumEnabled RX_OVER interrupt is masked
	RegisterIcintrmaskFieldMrxoverEnumEnabled RegisterIcintrmaskFieldM_rx_overEnumType = false

	// RegisterIcintrmaskFieldMrxoverEnumDisabled RX_OVER interrupt is unmasked
	RegisterIcintrmaskFieldMrxoverEnumDisabled RegisterIcintrmaskFieldM_rx_overEnumType = true

	RegisterIcintrmaskFieldMrxoverShift = 1
	RegisterIcintrmaskFieldMrxoverMask  = 0x2
)

// GetMrxover This bit masks the R_RX_OVER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMrxover() RegisterIcintrmaskFieldM_rx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrxoverMask) != 0
}

// SetMrxover This bit masks the R_RX_OVER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMrxover(value RegisterIcintrmaskFieldM_rx_overEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrxoverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrxoverMask)
	}
}

type RegisterIcintrmaskFieldM_rx_fullEnumType bool

const (
	// RegisterIcintrmaskFieldMrxfullEnumEnabled RX_FULL interrupt is masked
	RegisterIcintrmaskFieldMrxfullEnumEnabled RegisterIcintrmaskFieldM_rx_fullEnumType = false

	// RegisterIcintrmaskFieldMrxfullEnumDisabled RX_FULL interrupt is unmasked
	RegisterIcintrmaskFieldMrxfullEnumDisabled RegisterIcintrmaskFieldM_rx_fullEnumType = true

	RegisterIcintrmaskFieldMrxfullShift = 2
	RegisterIcintrmaskFieldMrxfullMask  = 0x4
)

// GetMrxfull This bit masks the R_RX_FULL interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMrxfull() RegisterIcintrmaskFieldM_rx_fullEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrxfullMask) != 0
}

// SetMrxfull This bit masks the R_RX_FULL interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMrxfull(value RegisterIcintrmaskFieldM_rx_fullEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrxfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrxfullMask)
	}
}

type RegisterIcintrmaskFieldM_tx_overEnumType bool

const (
	// RegisterIcintrmaskFieldMtxoverEnumEnabled TX_OVER interrupt is masked
	RegisterIcintrmaskFieldMtxoverEnumEnabled RegisterIcintrmaskFieldM_tx_overEnumType = false

	// RegisterIcintrmaskFieldMtxoverEnumDisabled TX_OVER interrupt is unmasked
	RegisterIcintrmaskFieldMtxoverEnumDisabled RegisterIcintrmaskFieldM_tx_overEnumType = true

	RegisterIcintrmaskFieldMtxoverShift = 3
	RegisterIcintrmaskFieldMtxoverMask  = 0x8
)

// GetMtxover This bit masks the R_TX_OVER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMtxover() RegisterIcintrmaskFieldM_tx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMtxoverMask) != 0
}

// SetMtxover This bit masks the R_TX_OVER interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMtxover(value RegisterIcintrmaskFieldM_tx_overEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMtxoverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMtxoverMask)
	}
}

type RegisterIcintrmaskFieldM_tx_emptyEnumType bool

const (
	// RegisterIcintrmaskFieldMtxemptyEnumEnabled TX_EMPTY interrupt is masked
	RegisterIcintrmaskFieldMtxemptyEnumEnabled RegisterIcintrmaskFieldM_tx_emptyEnumType = false

	// RegisterIcintrmaskFieldMtxemptyEnumDisabled TX_EMPTY interrupt is unmasked
	RegisterIcintrmaskFieldMtxemptyEnumDisabled RegisterIcintrmaskFieldM_tx_emptyEnumType = true

	RegisterIcintrmaskFieldMtxemptyShift = 4
	RegisterIcintrmaskFieldMtxemptyMask  = 0x10
)

// GetMtxempty This bit masks the R_TX_EMPTY interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMtxempty() RegisterIcintrmaskFieldM_tx_emptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMtxemptyMask) != 0
}

// SetMtxempty This bit masks the R_TX_EMPTY interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMtxempty(value RegisterIcintrmaskFieldM_tx_emptyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMtxemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMtxemptyMask)
	}
}

type RegisterIcintrmaskFieldM_rd_reqEnumType bool

const (
	// RegisterIcintrmaskFieldMrdreqEnumEnabled RD_REQ interrupt is masked
	RegisterIcintrmaskFieldMrdreqEnumEnabled RegisterIcintrmaskFieldM_rd_reqEnumType = false

	// RegisterIcintrmaskFieldMrdreqEnumDisabled RD_REQ interrupt is unmasked
	RegisterIcintrmaskFieldMrdreqEnumDisabled RegisterIcintrmaskFieldM_rd_reqEnumType = true

	RegisterIcintrmaskFieldMrdreqShift = 5
	RegisterIcintrmaskFieldMrdreqMask  = 0x20
)

// GetMrdreq This bit masks the R_RD_REQ interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMrdreq() RegisterIcintrmaskFieldM_rd_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrdreqMask) != 0
}

// SetMrdreq This bit masks the R_RD_REQ interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMrdreq(value RegisterIcintrmaskFieldM_rd_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrdreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrdreqMask)
	}
}

type RegisterIcintrmaskFieldM_tx_abrtEnumType bool

const (
	// RegisterIcintrmaskFieldMtxabrtEnumEnabled TX_ABORT interrupt is masked
	RegisterIcintrmaskFieldMtxabrtEnumEnabled RegisterIcintrmaskFieldM_tx_abrtEnumType = false

	// RegisterIcintrmaskFieldMtxabrtEnumDisabled TX_ABORT interrupt is unmasked
	RegisterIcintrmaskFieldMtxabrtEnumDisabled RegisterIcintrmaskFieldM_tx_abrtEnumType = true

	RegisterIcintrmaskFieldMtxabrtShift = 6
	RegisterIcintrmaskFieldMtxabrtMask  = 0x40
)

// GetMtxabrt This bit masks the R_TX_ABRT interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMtxabrt() RegisterIcintrmaskFieldM_tx_abrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMtxabrtMask) != 0
}

// SetMtxabrt This bit masks the R_TX_ABRT interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMtxabrt(value RegisterIcintrmaskFieldM_tx_abrtEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMtxabrtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMtxabrtMask)
	}
}

type RegisterIcintrmaskFieldM_rx_doneEnumType bool

const (
	// RegisterIcintrmaskFieldMrxdoneEnumEnabled RX_DONE interrupt is masked
	RegisterIcintrmaskFieldMrxdoneEnumEnabled RegisterIcintrmaskFieldM_rx_doneEnumType = false

	// RegisterIcintrmaskFieldMrxdoneEnumDisabled RX_DONE interrupt is unmasked
	RegisterIcintrmaskFieldMrxdoneEnumDisabled RegisterIcintrmaskFieldM_rx_doneEnumType = true

	RegisterIcintrmaskFieldMrxdoneShift = 7
	RegisterIcintrmaskFieldMrxdoneMask  = 0x80
)

// GetMrxdone This bit masks the R_RX_DONE interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMrxdone() RegisterIcintrmaskFieldM_rx_doneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrxdoneMask) != 0
}

// SetMrxdone This bit masks the R_RX_DONE interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMrxdone(value RegisterIcintrmaskFieldM_rx_doneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrxdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrxdoneMask)
	}
}

type RegisterIcintrmaskFieldM_activityEnumType bool

const (
	// RegisterIcintrmaskFieldMactivityEnumEnabled ACTIVITY interrupt is masked
	RegisterIcintrmaskFieldMactivityEnumEnabled RegisterIcintrmaskFieldM_activityEnumType = false

	// RegisterIcintrmaskFieldMactivityEnumDisabled ACTIVITY interrupt is unmasked
	RegisterIcintrmaskFieldMactivityEnumDisabled RegisterIcintrmaskFieldM_activityEnumType = true

	RegisterIcintrmaskFieldMactivityShift = 8
	RegisterIcintrmaskFieldMactivityMask  = 0x100
)

// GetMactivity This bit masks the R_ACTIVITY interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) GetMactivity() RegisterIcintrmaskFieldM_activityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMactivityMask) != 0
}

// SetMactivity This bit masks the R_ACTIVITY interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) SetMactivity(value RegisterIcintrmaskFieldM_activityEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMactivityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMactivityMask)
	}
}

type RegisterIcintrmaskFieldM_stop_detEnumType bool

const (
	// RegisterIcintrmaskFieldMstopdetEnumEnabled STOP_DET interrupt is masked
	RegisterIcintrmaskFieldMstopdetEnumEnabled RegisterIcintrmaskFieldM_stop_detEnumType = false

	// RegisterIcintrmaskFieldMstopdetEnumDisabled STOP_DET interrupt is unmasked
	RegisterIcintrmaskFieldMstopdetEnumDisabled RegisterIcintrmaskFieldM_stop_detEnumType = true

	RegisterIcintrmaskFieldMstopdetShift = 9
	RegisterIcintrmaskFieldMstopdetMask  = 0x200
)

// GetMstopdet This bit masks the R_STOP_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) GetMstopdet() RegisterIcintrmaskFieldM_stop_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMstopdetMask) != 0
}

// SetMstopdet This bit masks the R_STOP_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) SetMstopdet(value RegisterIcintrmaskFieldM_stop_detEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMstopdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMstopdetMask)
	}
}

type RegisterIcintrmaskFieldM_start_detEnumType bool

const (
	// RegisterIcintrmaskFieldMstartdetEnumEnabled START_DET interrupt is masked
	RegisterIcintrmaskFieldMstartdetEnumEnabled RegisterIcintrmaskFieldM_start_detEnumType = false

	// RegisterIcintrmaskFieldMstartdetEnumDisabled START_DET interrupt is unmasked
	RegisterIcintrmaskFieldMstartdetEnumDisabled RegisterIcintrmaskFieldM_start_detEnumType = true

	RegisterIcintrmaskFieldMstartdetShift = 10
	RegisterIcintrmaskFieldMstartdetMask  = 0x400
)

// GetMstartdet This bit masks the R_START_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) GetMstartdet() RegisterIcintrmaskFieldM_start_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMstartdetMask) != 0
}

// SetMstartdet This bit masks the R_START_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) SetMstartdet(value RegisterIcintrmaskFieldM_start_detEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMstartdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMstartdetMask)
	}
}

type RegisterIcintrmaskFieldM_gen_callEnumType bool

const (
	// RegisterIcintrmaskFieldMgencallEnumEnabled GEN_CALL interrupt is masked
	RegisterIcintrmaskFieldMgencallEnumEnabled RegisterIcintrmaskFieldM_gen_callEnumType = false

	// RegisterIcintrmaskFieldMgencallEnumDisabled GEN_CALL interrupt is unmasked
	RegisterIcintrmaskFieldMgencallEnumDisabled RegisterIcintrmaskFieldM_gen_callEnumType = true

	RegisterIcintrmaskFieldMgencallShift = 11
	RegisterIcintrmaskFieldMgencallMask  = 0x800
)

// GetMgencall This bit masks the R_GEN_CALL interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) GetMgencall() RegisterIcintrmaskFieldM_gen_callEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMgencallMask) != 0
}

// SetMgencall This bit masks the R_GEN_CALL interrupt in IC_INTR_STAT register. Reset value: 0x1
func (r *RegisterIcintrmaskType) SetMgencall(value RegisterIcintrmaskFieldM_gen_callEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMgencallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMgencallMask)
	}
}

type RegisterIcintrmaskFieldM_restart_detEnumType bool

const (
	// RegisterIcintrmaskFieldMrestartdetEnumEnabled RESTART_DET interrupt is masked
	RegisterIcintrmaskFieldMrestartdetEnumEnabled RegisterIcintrmaskFieldM_restart_detEnumType = false

	// RegisterIcintrmaskFieldMrestartdetEnumDisabled RESTART_DET interrupt is unmasked
	RegisterIcintrmaskFieldMrestartdetEnumDisabled RegisterIcintrmaskFieldM_restart_detEnumType = true

	RegisterIcintrmaskFieldMrestartdetShift = 12
	RegisterIcintrmaskFieldMrestartdetMask  = 0x1000
)

// GetMrestartdet This bit masks the R_RESTART_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) GetMrestartdet() RegisterIcintrmaskFieldM_restart_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcintrmaskFieldMrestartdetMask) != 0
}

// SetMrestartdet This bit masks the R_RESTART_DET interrupt in IC_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcintrmaskType) SetMrestartdet(value RegisterIcintrmaskFieldM_restart_detEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcintrmaskFieldMrestartdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcintrmaskFieldMrestartdetMask)
	}
}

// RegisterIcrawintrstatType I2C Raw Interrupt Status Register Unlike the IC_INTR_STAT register, these bits are not masked so they always show the true status of the DW_apb_i2c.
type RegisterIcrawintrstatType uint32

func (r *RegisterIcrawintrstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcrawintrstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcrawintrstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcrawintrstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcrawintrstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcrawintrstatFieldRx_underEnumType bool

const (
	// RegisterIcrawintrstatFieldRxunderEnumInactive RX_UNDER interrupt is inactive
	RegisterIcrawintrstatFieldRxunderEnumInactive RegisterIcrawintrstatFieldRx_underEnumType = false

	// RegisterIcrawintrstatFieldRxunderEnumActive RX_UNDER interrupt is active
	RegisterIcrawintrstatFieldRxunderEnumActive RegisterIcrawintrstatFieldRx_underEnumType = true

	RegisterIcrawintrstatFieldRxunderShift = 0
	RegisterIcrawintrstatFieldRxunderMask  = 0x1
)

// GetRxunder Set if the processor attempts to read the receive buffer when it is empty by reading from the IC_DATA_CMD register. If the module is disabled (IC_ENABLE[0]=0), this bit keeps its level until the master or slave state machines go into idle, and when ic_en goes to 0, this interrupt is cleared. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRxunder() RegisterIcrawintrstatFieldRx_underEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRxunderMask) != 0
}

type RegisterIcrawintrstatFieldRx_overEnumType bool

const (
	// RegisterIcrawintrstatFieldRxoverEnumInactive RX_OVER interrupt is inactive
	RegisterIcrawintrstatFieldRxoverEnumInactive RegisterIcrawintrstatFieldRx_overEnumType = false

	// RegisterIcrawintrstatFieldRxoverEnumActive RX_OVER interrupt is active
	RegisterIcrawintrstatFieldRxoverEnumActive RegisterIcrawintrstatFieldRx_overEnumType = true

	RegisterIcrawintrstatFieldRxoverShift = 1
	RegisterIcrawintrstatFieldRxoverMask  = 0x2
)

// GetRxover Set if the receive buffer is completely filled to IC_RX_BUFFER_DEPTH and an additional byte is received from an external I2C device. The DW_apb_i2c acknowledges this, but any data bytes received after the FIFO is full are lost. If the module is disabled (IC_ENABLE[0]=0), this bit keeps its level until the master or slave state machines go into idle, and when ic_en goes to 0, this interrupt is cleared. Note: If bit 9 of the IC_CON register (RX_FIFO_FULL_HLD_CTRL) is programmed to HIGH, then the RX_OVER interrupt never occurs, because the Rx FIFO never overflows. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRxover() RegisterIcrawintrstatFieldRx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRxoverMask) != 0
}

type RegisterIcrawintrstatFieldRx_fullEnumType bool

const (
	// RegisterIcrawintrstatFieldRxfullEnumInactive RX_FULL interrupt is inactive
	RegisterIcrawintrstatFieldRxfullEnumInactive RegisterIcrawintrstatFieldRx_fullEnumType = false

	// RegisterIcrawintrstatFieldRxfullEnumActive RX_FULL interrupt is active
	RegisterIcrawintrstatFieldRxfullEnumActive RegisterIcrawintrstatFieldRx_fullEnumType = true

	RegisterIcrawintrstatFieldRxfullShift = 2
	RegisterIcrawintrstatFieldRxfullMask  = 0x4
)

// GetRxfull Set when the receive buffer reaches or goes above the RX_TL threshold in the IC_RX_TL register. It is automatically cleared by hardware when buffer level goes below the threshold. If the module is disabled (IC_ENABLE[0]=0), the RX FIFO is flushed and held in reset; therefore the RX FIFO is not full. So this bit is cleared once the IC_ENABLE bit 0 is programmed with a 0, regardless of the activity that continues. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRxfull() RegisterIcrawintrstatFieldRx_fullEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRxfullMask) != 0
}

type RegisterIcrawintrstatFieldTx_overEnumType bool

const (
	// RegisterIcrawintrstatFieldTxoverEnumInactive TX_OVER interrupt is inactive
	RegisterIcrawintrstatFieldTxoverEnumInactive RegisterIcrawintrstatFieldTx_overEnumType = false

	// RegisterIcrawintrstatFieldTxoverEnumActive TX_OVER interrupt is active
	RegisterIcrawintrstatFieldTxoverEnumActive RegisterIcrawintrstatFieldTx_overEnumType = true

	RegisterIcrawintrstatFieldTxoverShift = 3
	RegisterIcrawintrstatFieldTxoverMask  = 0x8
)

// GetTxover Set during transmit if the transmit buffer is filled to IC_TX_BUFFER_DEPTH and the processor attempts to issue another I2C command by writing to the IC_DATA_CMD register. When the module is disabled, this bit keeps its level until the master or slave state machines go into idle, and when ic_en goes to 0, this interrupt is cleared. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetTxover() RegisterIcrawintrstatFieldTx_overEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldTxoverMask) != 0
}

type RegisterIcrawintrstatFieldTx_emptyEnumType bool

const (
	// RegisterIcrawintrstatFieldTxemptyEnumInactive TX_EMPTY interrupt is inactive
	RegisterIcrawintrstatFieldTxemptyEnumInactive RegisterIcrawintrstatFieldTx_emptyEnumType = false

	// RegisterIcrawintrstatFieldTxemptyEnumActive TX_EMPTY interrupt is active
	RegisterIcrawintrstatFieldTxemptyEnumActive RegisterIcrawintrstatFieldTx_emptyEnumType = true

	RegisterIcrawintrstatFieldTxemptyShift = 4
	RegisterIcrawintrstatFieldTxemptyMask  = 0x10
)

// GetTxempty The behavior of the TX_EMPTY interrupt status differs based on the TX_EMPTY_CTRL selection in the IC_CON register. - When TX_EMPTY_CTRL = 0: This bit is set to 1 when the transmit buffer is at or below the threshold value set in the IC_TX_TL register. - When TX_EMPTY_CTRL = 1: This bit is set to 1 when the transmit buffer is at or below the threshold value set in the IC_TX_TL register and the transmission of the address/data from the internal shift register for the most recently popped command is completed. It is automatically cleared by hardware when the buffer level goes above the threshold. When IC_ENABLE[0] is set to 0, the TX FIFO is flushed and held in reset. There the TX FIFO looks like it has no data within it, so this bit is set to 1, provided there is activity in the master or slave state machines. When there is no longer any activity, then with ic_en=0, this bit is set to 0. Reset value: 0x0.
func (r *RegisterIcrawintrstatType) GetTxempty() RegisterIcrawintrstatFieldTx_emptyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldTxemptyMask) != 0
}

type RegisterIcrawintrstatFieldRd_reqEnumType bool

const (
	// RegisterIcrawintrstatFieldRdreqEnumInactive RD_REQ interrupt is inactive
	RegisterIcrawintrstatFieldRdreqEnumInactive RegisterIcrawintrstatFieldRd_reqEnumType = false

	// RegisterIcrawintrstatFieldRdreqEnumActive RD_REQ interrupt is active
	RegisterIcrawintrstatFieldRdreqEnumActive RegisterIcrawintrstatFieldRd_reqEnumType = true

	RegisterIcrawintrstatFieldRdreqShift = 5
	RegisterIcrawintrstatFieldRdreqMask  = 0x20
)

// GetRdreq This bit is set to 1 when DW_apb_i2c is acting as a slave and another I2C master is attempting to read data from DW_apb_i2c. The DW_apb_i2c holds the I2C bus in a wait state (SCL=0) until this interrupt is serviced, which means that the slave has been addressed by a remote master that is asking for data to be transferred. The processor must respond to this interrupt and then write the requested data to the IC_DATA_CMD register. This bit is set to 0 just after the processor reads the IC_CLR_RD_REQ register. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRdreq() RegisterIcrawintrstatFieldRd_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRdreqMask) != 0
}

type RegisterIcrawintrstatFieldTx_abrtEnumType bool

const (
	// RegisterIcrawintrstatFieldTxabrtEnumInactive TX_ABRT interrupt is inactive
	RegisterIcrawintrstatFieldTxabrtEnumInactive RegisterIcrawintrstatFieldTx_abrtEnumType = false

	// RegisterIcrawintrstatFieldTxabrtEnumActive TX_ABRT interrupt is active
	RegisterIcrawintrstatFieldTxabrtEnumActive RegisterIcrawintrstatFieldTx_abrtEnumType = true

	RegisterIcrawintrstatFieldTxabrtShift = 6
	RegisterIcrawintrstatFieldTxabrtMask  = 0x40
)

// GetTxabrt This bit indicates if DW_apb_i2c, as an I2C transmitter, is unable to complete the intended actions on the contents of the transmit FIFO. This situation can occur both as an I2C master or an I2C slave, and is referred to as a 'transmit abort'. When this bit is set to 1, the IC_TX_ABRT_SOURCE register indicates the reason why the transmit abort takes places. Note: The DW_apb_i2c flushes/resets/empties the TX_FIFO and RX_FIFO whenever there is a transmit abort caused by any of the events tracked by the IC_TX_ABRT_SOURCE register. The FIFOs remains in this flushed state until the register IC_CLR_TX_ABRT is read. Once this read is performed, the Tx FIFO is then ready to accept more data bytes from the APB interface. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetTxabrt() RegisterIcrawintrstatFieldTx_abrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldTxabrtMask) != 0
}

type RegisterIcrawintrstatFieldRx_doneEnumType bool

const (
	// RegisterIcrawintrstatFieldRxdoneEnumInactive RX_DONE interrupt is inactive
	RegisterIcrawintrstatFieldRxdoneEnumInactive RegisterIcrawintrstatFieldRx_doneEnumType = false

	// RegisterIcrawintrstatFieldRxdoneEnumActive RX_DONE interrupt is active
	RegisterIcrawintrstatFieldRxdoneEnumActive RegisterIcrawintrstatFieldRx_doneEnumType = true

	RegisterIcrawintrstatFieldRxdoneShift = 7
	RegisterIcrawintrstatFieldRxdoneMask  = 0x80
)

// GetRxdone When the DW_apb_i2c is acting as a slave-transmitter, this bit is set to 1 if the master does not acknowledge a transmitted byte. This occurs on the last byte of the transmission, indicating that the transmission is done. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRxdone() RegisterIcrawintrstatFieldRx_doneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRxdoneMask) != 0
}

type RegisterIcrawintrstatFieldActivityEnumType bool

const (
	// RegisterIcrawintrstatFieldActivityEnumInactive RAW_INTR_ACTIVITY interrupt is inactive
	RegisterIcrawintrstatFieldActivityEnumInactive RegisterIcrawintrstatFieldActivityEnumType = false

	// RegisterIcrawintrstatFieldActivityEnumActive RAW_INTR_ACTIVITY interrupt is active
	RegisterIcrawintrstatFieldActivityEnumActive RegisterIcrawintrstatFieldActivityEnumType = true

	RegisterIcrawintrstatFieldActivityShift = 8
	RegisterIcrawintrstatFieldActivityMask  = 0x100
)

// GetActivity This bit captures DW_apb_i2c activity and stays set until it is cleared. There are four ways to clear it: - Disabling the DW_apb_i2c - Reading the IC_CLR_ACTIVITY register - Reading the IC_CLR_INTR register - System reset Once this bit is set, it stays set unless one of the four methods is used to clear it. Even if the DW_apb_i2c module is idle, this bit remains set until cleared, indicating that there was activity on the bus. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetActivity() RegisterIcrawintrstatFieldActivityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldActivityMask) != 0
}

type RegisterIcrawintrstatFieldStop_detEnumType bool

const (
	// RegisterIcrawintrstatFieldStopdetEnumInactive STOP_DET interrupt is inactive
	RegisterIcrawintrstatFieldStopdetEnumInactive RegisterIcrawintrstatFieldStop_detEnumType = false

	// RegisterIcrawintrstatFieldStopdetEnumActive STOP_DET interrupt is active
	RegisterIcrawintrstatFieldStopdetEnumActive RegisterIcrawintrstatFieldStop_detEnumType = true

	RegisterIcrawintrstatFieldStopdetShift = 9
	RegisterIcrawintrstatFieldStopdetMask  = 0x200
)

// GetStopdet Indicates whether a STOP condition has occurred on the I2C interface regardless of whether DW_apb_i2c is operating in slave or master mode. In Slave Mode: - If IC_CON[7]=1'b1 (STOP_DET_IFADDRESSED), the STOP_DET interrupt will be issued only if slave is addressed. Note: During a general call address, this slave does not issue a STOP_DET interrupt if STOP_DET_IF_ADDRESSED=1'b1, even if the slave responds to the general call address by generating ACK. The STOP_DET interrupt is generated only when the transmitted address matches the slave address (SAR). - If IC_CON[7]=1'b0 (STOP_DET_IFADDRESSED), the STOP_DET interrupt is issued irrespective of whether it is being addressed. In Master Mode: - If IC_CON[10]=1'b1 (STOP_DET_IF_MASTER_ACTIVE),the STOP_DET interrupt will be issued only if Master is active. - If IC_CON[10]=1'b0 (STOP_DET_IFADDRESSED),the STOP_DET interrupt will be issued irrespective of whether master is active or not. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetStopdet() RegisterIcrawintrstatFieldStop_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldStopdetMask) != 0
}

type RegisterIcrawintrstatFieldStart_detEnumType bool

const (
	// RegisterIcrawintrstatFieldStartdetEnumInactive START_DET interrupt is inactive
	RegisterIcrawintrstatFieldStartdetEnumInactive RegisterIcrawintrstatFieldStart_detEnumType = false

	// RegisterIcrawintrstatFieldStartdetEnumActive START_DET interrupt is active
	RegisterIcrawintrstatFieldStartdetEnumActive RegisterIcrawintrstatFieldStart_detEnumType = true

	RegisterIcrawintrstatFieldStartdetShift = 10
	RegisterIcrawintrstatFieldStartdetMask  = 0x400
)

// GetStartdet Indicates whether a START or RESTART condition has occurred on the I2C interface regardless of whether DW_apb_i2c is operating in slave or master mode. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetStartdet() RegisterIcrawintrstatFieldStart_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldStartdetMask) != 0
}

type RegisterIcrawintrstatFieldGen_callEnumType bool

const (
	// RegisterIcrawintrstatFieldGencallEnumInactive GEN_CALL interrupt is inactive
	RegisterIcrawintrstatFieldGencallEnumInactive RegisterIcrawintrstatFieldGen_callEnumType = false

	// RegisterIcrawintrstatFieldGencallEnumActive GEN_CALL interrupt is active
	RegisterIcrawintrstatFieldGencallEnumActive RegisterIcrawintrstatFieldGen_callEnumType = true

	RegisterIcrawintrstatFieldGencallShift = 11
	RegisterIcrawintrstatFieldGencallMask  = 0x800
)

// GetGencall Set only when a General Call address is received and it is acknowledged. It stays set until it is cleared either by disabling DW_apb_i2c or when the CPU reads bit 0 of the IC_CLR_GEN_CALL register. DW_apb_i2c stores the received data in the Rx buffer. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetGencall() RegisterIcrawintrstatFieldGen_callEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldGencallMask) != 0
}

type RegisterIcrawintrstatFieldRestart_detEnumType bool

const (
	// RegisterIcrawintrstatFieldRestartdetEnumInactive RESTART_DET interrupt is inactive
	RegisterIcrawintrstatFieldRestartdetEnumInactive RegisterIcrawintrstatFieldRestart_detEnumType = false

	// RegisterIcrawintrstatFieldRestartdetEnumActive RESTART_DET interrupt is active
	RegisterIcrawintrstatFieldRestartdetEnumActive RegisterIcrawintrstatFieldRestart_detEnumType = true

	RegisterIcrawintrstatFieldRestartdetShift = 12
	RegisterIcrawintrstatFieldRestartdetMask  = 0x1000
)

// GetRestartdet Indicates whether a RESTART condition has occurred on the I2C interface when DW_apb_i2c is operating in Slave mode and the slave is being addressed. Enabled only when IC_SLV_RESTART_DET_EN=1. Note: However, in high-speed mode or during a START BYTE transfer, the RESTART comes before the address field as per the I2C protocol. In this case, the slave is not the addressed slave when the RESTART is issued, therefore DW_apb_i2c does not generate the RESTART_DET interrupt. Reset value: 0x0
func (r *RegisterIcrawintrstatType) GetRestartdet() RegisterIcrawintrstatFieldRestart_detEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcrawintrstatFieldRestartdetMask) != 0
}

// RegisterIcrxtlType I2C Receive FIFO Threshold Register
type RegisterIcrxtlType uint32

func (r *RegisterIcrxtlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcrxtlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcrxtlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcrxtlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcrxtlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcrxtlFieldRxtlShift = 0
	RegisterIcrxtlFieldRxtlMask  = 0xff
)

// GetRxtl Receive FIFO Threshold Level. Controls the level of entries (or above) that triggers the RX_FULL interrupt (bit 2 in IC_RAW_INTR_STAT register). The valid range is 0-255, with the additional restriction that hardware does not allow this value to be set to a value larger than the depth of the buffer. If an attempt is made to do that, the actual value set will be the maximum depth of the buffer. A value of 0 sets the threshold for 1 entry, and a value of 255 sets the threshold for 256 entries.
func (r *RegisterIcrxtlType) GetRxtl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcrxtlFieldRxtlMask) >> RegisterIcrxtlFieldRxtlShift)
}

// SetRxtl Receive FIFO Threshold Level. Controls the level of entries (or above) that triggers the RX_FULL interrupt (bit 2 in IC_RAW_INTR_STAT register). The valid range is 0-255, with the additional restriction that hardware does not allow this value to be set to a value larger than the depth of the buffer. If an attempt is made to do that, the actual value set will be the maximum depth of the buffer. A value of 0 sets the threshold for 1 entry, and a value of 255 sets the threshold for 256 entries.
func (r *RegisterIcrxtlType) SetRxtl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcrxtlFieldRxtlMask)|(uint32(value)<<RegisterIcrxtlFieldRxtlShift))
}

// RegisterIctxtlType I2C Transmit FIFO Threshold Register
type RegisterIctxtlType uint32

func (r *RegisterIctxtlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIctxtlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIctxtlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIctxtlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIctxtlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIctxtlFieldTxtlShift = 0
	RegisterIctxtlFieldTxtlMask  = 0xff
)

// GetTxtl Transmit FIFO Threshold Level. Controls the level of entries (or below) that trigger the TX_EMPTY interrupt (bit 4 in IC_RAW_INTR_STAT register). The valid range is 0-255, with the additional restriction that it may not be set to value larger than the depth of the buffer. If an attempt is made to do that, the actual value set will be the maximum depth of the buffer. A value of 0 sets the threshold for 0 entries, and a value of 255 sets the threshold for 255 entries.
func (r *RegisterIctxtlType) GetTxtl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIctxtlFieldTxtlMask) >> RegisterIctxtlFieldTxtlShift)
}

// SetTxtl Transmit FIFO Threshold Level. Controls the level of entries (or below) that trigger the TX_EMPTY interrupt (bit 4 in IC_RAW_INTR_STAT register). The valid range is 0-255, with the additional restriction that it may not be set to value larger than the depth of the buffer. If an attempt is made to do that, the actual value set will be the maximum depth of the buffer. A value of 0 sets the threshold for 0 entries, and a value of 255 sets the threshold for 255 entries.
func (r *RegisterIctxtlType) SetTxtl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIctxtlFieldTxtlMask)|(uint32(value)<<RegisterIctxtlFieldTxtlShift))
}

// RegisterIcclrintrType Clear Combined and Individual Interrupt Register
type RegisterIcclrintrType uint32

func (r *RegisterIcclrintrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrintrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrintrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrintrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrintrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrintrFieldClrintrShift = 0
	RegisterIcclrintrFieldClrintrMask  = 0x1
)

// GetClrintr Read this register to clear the combined interrupt, all individual interrupts, and the IC_TX_ABRT_SOURCE register. This bit does not clear hardware clearable interrupts but software clearable interrupts. Refer to Bit 9 of the IC_TX_ABRT_SOURCE register for an exception to clearing IC_TX_ABRT_SOURCE. Reset value: 0x0
func (r *RegisterIcclrintrType) GetClrintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrintrFieldClrintrMask) != 0
}

// RegisterIcclrrxunderType Clear RX_UNDER Interrupt Register
type RegisterIcclrrxunderType uint32

func (r *RegisterIcclrrxunderType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrrxunderType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrrxunderType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrrxunderType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrrxunderType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrrxunderFieldClrrxunderShift = 0
	RegisterIcclrrxunderFieldClrrxunderMask  = 0x1
)

// GetClrrxunder Read this register to clear the RX_UNDER interrupt (bit 0) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrrxunderType) GetClrrxunder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrrxunderFieldClrrxunderMask) != 0
}

// RegisterIcclrrxoverType Clear RX_OVER Interrupt Register
type RegisterIcclrrxoverType uint32

func (r *RegisterIcclrrxoverType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrrxoverType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrrxoverType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrrxoverType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrrxoverType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrrxoverFieldClrrxoverShift = 0
	RegisterIcclrrxoverFieldClrrxoverMask  = 0x1
)

// GetClrrxover Read this register to clear the RX_OVER interrupt (bit 1) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrrxoverType) GetClrrxover() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrrxoverFieldClrrxoverMask) != 0
}

// RegisterIcclrtxoverType Clear TX_OVER Interrupt Register
type RegisterIcclrtxoverType uint32

func (r *RegisterIcclrtxoverType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrtxoverType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrtxoverType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrtxoverType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrtxoverType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrtxoverFieldClrtxoverShift = 0
	RegisterIcclrtxoverFieldClrtxoverMask  = 0x1
)

// GetClrtxover Read this register to clear the TX_OVER interrupt (bit 3) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrtxoverType) GetClrtxover() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrtxoverFieldClrtxoverMask) != 0
}

// RegisterIcclrrdreqType Clear RD_REQ Interrupt Register
type RegisterIcclrrdreqType uint32

func (r *RegisterIcclrrdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrrdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrrdreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrrdreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrrdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrrdreqFieldClrrdreqShift = 0
	RegisterIcclrrdreqFieldClrrdreqMask  = 0x1
)

// GetClrrdreq Read this register to clear the RD_REQ interrupt (bit 5) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrrdreqType) GetClrrdreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrrdreqFieldClrrdreqMask) != 0
}

// RegisterIcclrtxabrtType Clear TX_ABRT Interrupt Register
type RegisterIcclrtxabrtType uint32

func (r *RegisterIcclrtxabrtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrtxabrtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrtxabrtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrtxabrtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrtxabrtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrtxabrtFieldClrtxabrtShift = 0
	RegisterIcclrtxabrtFieldClrtxabrtMask  = 0x1
)

// GetClrtxabrt Read this register to clear the TX_ABRT interrupt (bit 6) of the IC_RAW_INTR_STAT register, and the IC_TX_ABRT_SOURCE register. This also releases the TX FIFO from the flushed/reset state, allowing more writes to the TX FIFO. Refer to Bit 9 of the IC_TX_ABRT_SOURCE register for an exception to clearing IC_TX_ABRT_SOURCE. Reset value: 0x0
func (r *RegisterIcclrtxabrtType) GetClrtxabrt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrtxabrtFieldClrtxabrtMask) != 0
}

// RegisterIcclrrxdoneType Clear RX_DONE Interrupt Register
type RegisterIcclrrxdoneType uint32

func (r *RegisterIcclrrxdoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrrxdoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrrxdoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrrxdoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrrxdoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrrxdoneFieldClrrxdoneShift = 0
	RegisterIcclrrxdoneFieldClrrxdoneMask  = 0x1
)

// GetClrrxdone Read this register to clear the RX_DONE interrupt (bit 7) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrrxdoneType) GetClrrxdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrrxdoneFieldClrrxdoneMask) != 0
}

// RegisterIcclractivityType Clear ACTIVITY Interrupt Register
type RegisterIcclractivityType uint32

func (r *RegisterIcclractivityType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclractivityType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclractivityType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclractivityType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclractivityType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclractivityFieldClractivityShift = 0
	RegisterIcclractivityFieldClractivityMask  = 0x1
)

// GetClractivity Reading this register clears the ACTIVITY interrupt if the I2C is not active anymore. If the I2C module is still active on the bus, the ACTIVITY interrupt bit continues to be set. It is automatically cleared by hardware if the module is disabled and if there is no further activity on the bus. The value read from this register to get status of the ACTIVITY interrupt (bit 8) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclractivityType) GetClractivity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclractivityFieldClractivityMask) != 0
}

// RegisterIcclrstopdetType Clear STOP_DET Interrupt Register
type RegisterIcclrstopdetType uint32

func (r *RegisterIcclrstopdetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrstopdetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrstopdetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrstopdetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrstopdetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrstopdetFieldClrstopdetShift = 0
	RegisterIcclrstopdetFieldClrstopdetMask  = 0x1
)

// GetClrstopdet Read this register to clear the STOP_DET interrupt (bit 9) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrstopdetType) GetClrstopdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrstopdetFieldClrstopdetMask) != 0
}

// RegisterIcclrstartdetType Clear START_DET Interrupt Register
type RegisterIcclrstartdetType uint32

func (r *RegisterIcclrstartdetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrstartdetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrstartdetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrstartdetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrstartdetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrstartdetFieldClrstartdetShift = 0
	RegisterIcclrstartdetFieldClrstartdetMask  = 0x1
)

// GetClrstartdet Read this register to clear the START_DET interrupt (bit 10) of the IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrstartdetType) GetClrstartdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrstartdetFieldClrstartdetMask) != 0
}

// RegisterIcclrgencallType Clear GEN_CALL Interrupt Register
type RegisterIcclrgencallType uint32

func (r *RegisterIcclrgencallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrgencallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrgencallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrgencallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrgencallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrgencallFieldClrgencallShift = 0
	RegisterIcclrgencallFieldClrgencallMask  = 0x1
)

// GetClrgencall Read this register to clear the GEN_CALL interrupt (bit 11) of IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrgencallType) GetClrgencall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrgencallFieldClrgencallMask) != 0
}

// RegisterIcenableType I2C Enable Register
type RegisterIcenableType uint32

func (r *RegisterIcenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcenableFieldEnableEnumType bool

const (
	// RegisterIcenableFieldEnableEnumDisabled I2C is disabled
	RegisterIcenableFieldEnableEnumDisabled RegisterIcenableFieldEnableEnumType = false

	// RegisterIcenableFieldEnableEnumEnabled I2C is enabled
	RegisterIcenableFieldEnableEnumEnabled RegisterIcenableFieldEnableEnumType = true

	RegisterIcenableFieldEnableShift = 0
	RegisterIcenableFieldEnableMask  = 0x1
)

// GetEnable Controls whether the DW_apb_i2c is enabled. - 0: Disables DW_apb_i2c (TX and RX FIFOs are held in an erased state) - 1: Enables DW_apb_i2c Software can disable DW_apb_i2c while it is active. However, it is important that care be taken to ensure that DW_apb_i2c is disabled properly. A recommended procedure is described in 'Disabling DW_apb_i2c'. When DW_apb_i2c is disabled, the following occurs: - The TX FIFO and RX FIFO get flushed. - Status bits in the IC_INTR_STAT register are still active until DW_apb_i2c goes into IDLE state. If the module is transmitting, it stops as well as deletes the contents of the transmit buffer after the current transfer is complete. If the module is receiving, the DW_apb_i2c stops the current transfer at the end of the current byte and does not acknowledge the transfer. In systems with asynchronous pclk and ic_clk when IC_CLK_TYPE parameter set to asynchronous (1), there is a two ic_clk delay when enabling or disabling the DW_apb_i2c. For a detailed description on how to disable DW_apb_i2c, refer to 'Disabling DW_apb_i2c' Reset value: 0x0
func (r *RegisterIcenableType) GetEnable() RegisterIcenableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenableFieldEnableMask) != 0
}

// SetEnable Controls whether the DW_apb_i2c is enabled. - 0: Disables DW_apb_i2c (TX and RX FIFOs are held in an erased state) - 1: Enables DW_apb_i2c Software can disable DW_apb_i2c while it is active. However, it is important that care be taken to ensure that DW_apb_i2c is disabled properly. A recommended procedure is described in 'Disabling DW_apb_i2c'. When DW_apb_i2c is disabled, the following occurs: - The TX FIFO and RX FIFO get flushed. - Status bits in the IC_INTR_STAT register are still active until DW_apb_i2c goes into IDLE state. If the module is transmitting, it stops as well as deletes the contents of the transmit buffer after the current transfer is complete. If the module is receiving, the DW_apb_i2c stops the current transfer at the end of the current byte and does not acknowledge the transfer. In systems with asynchronous pclk and ic_clk when IC_CLK_TYPE parameter set to asynchronous (1), there is a two ic_clk delay when enabling or disabling the DW_apb_i2c. For a detailed description on how to disable DW_apb_i2c, refer to 'Disabling DW_apb_i2c' Reset value: 0x0
func (r *RegisterIcenableType) SetEnable(value RegisterIcenableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcenableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcenableFieldEnableMask)
	}
}

type RegisterIcenableFieldAbortEnumType bool

const (
	// RegisterIcenableFieldAbortEnumDisable ABORT operation not in progress
	RegisterIcenableFieldAbortEnumDisable RegisterIcenableFieldAbortEnumType = false

	// RegisterIcenableFieldAbortEnumEnabled ABORT operation in progress
	RegisterIcenableFieldAbortEnumEnabled RegisterIcenableFieldAbortEnumType = true

	RegisterIcenableFieldAbortShift = 1
	RegisterIcenableFieldAbortMask  = 0x2
)

// GetAbort When set, the controller initiates the transfer abort. - 0: ABORT not initiated or ABORT done - 1: ABORT operation in progress The software can abort the I2C transfer in master mode by setting this bit. The software can set this bit only when ENABLE is already set; otherwise, the controller ignores any write to ABORT bit. The software cannot clear the ABORT bit once set. In response to an ABORT, the controller issues a STOP and flushes the Tx FIFO after completing the current transfer, then sets the TX_ABORT interrupt after the abort operation. The ABORT bit is cleared automatically after the abort operation. For a detailed description on how to abort I2C transfers, refer to 'Aborting I2C Transfers'. Reset value: 0x0
func (r *RegisterIcenableType) GetAbort() RegisterIcenableFieldAbortEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenableFieldAbortMask) != 0
}

// SetAbort When set, the controller initiates the transfer abort. - 0: ABORT not initiated or ABORT done - 1: ABORT operation in progress The software can abort the I2C transfer in master mode by setting this bit. The software can set this bit only when ENABLE is already set; otherwise, the controller ignores any write to ABORT bit. The software cannot clear the ABORT bit once set. In response to an ABORT, the controller issues a STOP and flushes the Tx FIFO after completing the current transfer, then sets the TX_ABORT interrupt after the abort operation. The ABORT bit is cleared automatically after the abort operation. For a detailed description on how to abort I2C transfers, refer to 'Aborting I2C Transfers'. Reset value: 0x0
func (r *RegisterIcenableType) SetAbort(value RegisterIcenableFieldAbortEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcenableFieldAbortMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcenableFieldAbortMask)
	}
}

type RegisterIcenableFieldTx_cmd_blockEnumType bool

const (
	// RegisterIcenableFieldTxcmdblockEnumNot_blocked Tx Command execution not blocked
	RegisterIcenableFieldTxcmdblockEnumNot_blocked RegisterIcenableFieldTx_cmd_blockEnumType = false

	// RegisterIcenableFieldTxcmdblockEnumBlocked Tx Command execution blocked
	RegisterIcenableFieldTxcmdblockEnumBlocked RegisterIcenableFieldTx_cmd_blockEnumType = true

	RegisterIcenableFieldTxcmdblockShift = 2
	RegisterIcenableFieldTxcmdblockMask  = 0x4
)

// GetTxcmdblock In Master mode: - 1'b1: Blocks the transmission of data on I2C bus even if Tx FIFO has data to transmit. - 1'b0: The transmission of data starts on I2C bus automatically, as soon as the first data is available in the Tx FIFO. Note: To block the execution of Master commands, set the TX_CMD_BLOCK bit only when Tx FIFO is empty (IC_STATUS[2]==1) and Master is in Idle state (IC_STATUS[5] == 0). Any further commands put in the Tx FIFO are not executed until TX_CMD_BLOCK bit is unset. Reset value: IC_TX_CMD_BLOCK_DEFAULT
func (r *RegisterIcenableType) GetTxcmdblock() RegisterIcenableFieldTx_cmd_blockEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenableFieldTxcmdblockMask) != 0
}

// SetTxcmdblock In Master mode: - 1'b1: Blocks the transmission of data on I2C bus even if Tx FIFO has data to transmit. - 1'b0: The transmission of data starts on I2C bus automatically, as soon as the first data is available in the Tx FIFO. Note: To block the execution of Master commands, set the TX_CMD_BLOCK bit only when Tx FIFO is empty (IC_STATUS[2]==1) and Master is in Idle state (IC_STATUS[5] == 0). Any further commands put in the Tx FIFO are not executed until TX_CMD_BLOCK bit is unset. Reset value: IC_TX_CMD_BLOCK_DEFAULT
func (r *RegisterIcenableType) SetTxcmdblock(value RegisterIcenableFieldTx_cmd_blockEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcenableFieldTxcmdblockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcenableFieldTxcmdblockMask)
	}
}

// RegisterIcstatusType I2C Status Register This is a read-only register used to indicate the current transfer status and FIFO status. The status register may be read at any time. None of the bits in this register request an interrupt. When the I2C is disabled by writing 0 in bit 0 of the IC_ENABLE register: - Bits 1 and 2 are set to 1 - Bits 3 and 10 are set to 0 When the master or slave state machines goes to idle and ic_en=0: - Bits 5 and 6 are set to 0
type RegisterIcstatusType uint32

func (r *RegisterIcstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcstatusFieldActivityEnumType bool

const (
	// RegisterIcstatusFieldActivityEnumInactive I2C is idle
	RegisterIcstatusFieldActivityEnumInactive RegisterIcstatusFieldActivityEnumType = false

	// RegisterIcstatusFieldActivityEnumActive I2C is active
	RegisterIcstatusFieldActivityEnumActive RegisterIcstatusFieldActivityEnumType = true

	RegisterIcstatusFieldActivityShift = 0
	RegisterIcstatusFieldActivityMask  = 0x1
)

// GetActivity I2C Activity Status. Reset value: 0x0
func (r *RegisterIcstatusType) GetActivity() RegisterIcstatusFieldActivityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldActivityMask) != 0
}

type RegisterIcstatusFieldTfnfEnumType bool

const (
	// RegisterIcstatusFieldTfnfEnumFull Tx FIFO is full
	RegisterIcstatusFieldTfnfEnumFull RegisterIcstatusFieldTfnfEnumType = false

	// RegisterIcstatusFieldTfnfEnumNot_full Tx FIFO not full
	RegisterIcstatusFieldTfnfEnumNot_full RegisterIcstatusFieldTfnfEnumType = true

	RegisterIcstatusFieldTfnfShift = 1
	RegisterIcstatusFieldTfnfMask  = 0x2
)

// GetTfnf Transmit FIFO Not Full. Set when the transmit FIFO contains one or more empty locations, and is cleared when the FIFO is full. - 0: Transmit FIFO is full - 1: Transmit FIFO is not full Reset value: 0x1
func (r *RegisterIcstatusType) GetTfnf() RegisterIcstatusFieldTfnfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldTfnfMask) != 0
}

type RegisterIcstatusFieldTfeEnumType bool

const (
	// RegisterIcstatusFieldTfeEnumNon_empty Tx FIFO not empty
	RegisterIcstatusFieldTfeEnumNon_empty RegisterIcstatusFieldTfeEnumType = false

	// RegisterIcstatusFieldTfeEnumEmpty Tx FIFO is empty
	RegisterIcstatusFieldTfeEnumEmpty RegisterIcstatusFieldTfeEnumType = true

	RegisterIcstatusFieldTfeShift = 2
	RegisterIcstatusFieldTfeMask  = 0x4
)

// GetTfe Transmit FIFO Completely Empty. When the transmit FIFO is completely empty, this bit is set. When it contains one or more valid entries, this bit is cleared. This bit field does not request an interrupt. - 0: Transmit FIFO is not empty - 1: Transmit FIFO is empty Reset value: 0x1
func (r *RegisterIcstatusType) GetTfe() RegisterIcstatusFieldTfeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldTfeMask) != 0
}

type RegisterIcstatusFieldRfneEnumType bool

const (
	// RegisterIcstatusFieldRfneEnumEmpty Rx FIFO is empty
	RegisterIcstatusFieldRfneEnumEmpty RegisterIcstatusFieldRfneEnumType = false

	// RegisterIcstatusFieldRfneEnumNot_empty Rx FIFO not empty
	RegisterIcstatusFieldRfneEnumNot_empty RegisterIcstatusFieldRfneEnumType = true

	RegisterIcstatusFieldRfneShift = 3
	RegisterIcstatusFieldRfneMask  = 0x8
)

// GetRfne Receive FIFO Not Empty. This bit is set when the receive FIFO contains one or more entries; it is cleared when the receive FIFO is empty. - 0: Receive FIFO is empty - 1: Receive FIFO is not empty Reset value: 0x0
func (r *RegisterIcstatusType) GetRfne() RegisterIcstatusFieldRfneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldRfneMask) != 0
}

type RegisterIcstatusFieldRffEnumType bool

const (
	// RegisterIcstatusFieldRffEnumNot_full Rx FIFO not full
	RegisterIcstatusFieldRffEnumNot_full RegisterIcstatusFieldRffEnumType = false

	// RegisterIcstatusFieldRffEnumFull Rx FIFO is full
	RegisterIcstatusFieldRffEnumFull RegisterIcstatusFieldRffEnumType = true

	RegisterIcstatusFieldRffShift = 4
	RegisterIcstatusFieldRffMask  = 0x10
)

// GetRff Receive FIFO Completely Full. When the receive FIFO is completely full, this bit is set. When the receive FIFO contains one or more empty location, this bit is cleared. - 0: Receive FIFO is not full - 1: Receive FIFO is full Reset value: 0x0
func (r *RegisterIcstatusType) GetRff() RegisterIcstatusFieldRffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldRffMask) != 0
}

type RegisterIcstatusFieldMst_activityEnumType bool

const (
	// RegisterIcstatusFieldMstactivityEnumIdle Master is idle
	RegisterIcstatusFieldMstactivityEnumIdle RegisterIcstatusFieldMst_activityEnumType = false

	// RegisterIcstatusFieldMstactivityEnumActive Master not idle
	RegisterIcstatusFieldMstactivityEnumActive RegisterIcstatusFieldMst_activityEnumType = true

	RegisterIcstatusFieldMstactivityShift = 5
	RegisterIcstatusFieldMstactivityMask  = 0x20
)

// GetMstactivity Master FSM Activity Status. When the Master Finite State Machine (FSM) is not in the IDLE state, this bit is set. - 0: Master FSM is in IDLE state so the Master part of DW_apb_i2c is not Active - 1: Master FSM is not in IDLE state so the Master part of DW_apb_i2c is Active Note: IC_STATUS[0]-that is, ACTIVITY bit-is the OR of SLV_ACTIVITY and MST_ACTIVITY bits. Reset value: 0x0
func (r *RegisterIcstatusType) GetMstactivity() RegisterIcstatusFieldMst_activityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldMstactivityMask) != 0
}

type RegisterIcstatusFieldSlv_activityEnumType bool

const (
	// RegisterIcstatusFieldSlvactivityEnumIdle Slave is idle
	RegisterIcstatusFieldSlvactivityEnumIdle RegisterIcstatusFieldSlv_activityEnumType = false

	// RegisterIcstatusFieldSlvactivityEnumActive Slave not idle
	RegisterIcstatusFieldSlvactivityEnumActive RegisterIcstatusFieldSlv_activityEnumType = true

	RegisterIcstatusFieldSlvactivityShift = 6
	RegisterIcstatusFieldSlvactivityMask  = 0x40
)

// GetSlvactivity Slave FSM Activity Status. When the Slave Finite State Machine (FSM) is not in the IDLE state, this bit is set. - 0: Slave FSM is in IDLE state so the Slave part of DW_apb_i2c is not Active - 1: Slave FSM is not in IDLE state so the Slave part of DW_apb_i2c is Active Reset value: 0x0
func (r *RegisterIcstatusType) GetSlvactivity() RegisterIcstatusFieldSlv_activityEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcstatusFieldSlvactivityMask) != 0
}

// RegisterIctxflrType I2C Transmit FIFO Level Register This register contains the number of valid data entries in the transmit FIFO buffer. It is cleared whenever: - The I2C is disabled - There is a transmit abort - that is, TX_ABRT bit is set in the IC_RAW_INTR_STAT register - The slave bulk transmit mode is aborted The register increments whenever data is placed into the transmit FIFO and decrements when data is taken from the transmit FIFO.
type RegisterIctxflrType uint32

func (r *RegisterIctxflrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIctxflrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIctxflrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIctxflrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIctxflrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIctxflrFieldTxflrShift = 0
	RegisterIctxflrFieldTxflrMask  = 0x1f
)

// GetTxflr Transmit FIFO Level. Contains the number of valid data entries in the transmit FIFO. Reset value: 0x0
func (r *RegisterIctxflrType) GetTxflr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIctxflrFieldTxflrMask) >> RegisterIctxflrFieldTxflrShift)
}

// RegisterIcrxflrType I2C Receive FIFO Level Register This register contains the number of valid data entries in the receive FIFO buffer. It is cleared whenever: - The I2C is disabled - Whenever there is a transmit abort caused by any of the events tracked in IC_TX_ABRT_SOURCE The register increments whenever data is placed into the receive FIFO and decrements when data is taken from the receive FIFO.
type RegisterIcrxflrType uint32

func (r *RegisterIcrxflrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcrxflrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcrxflrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcrxflrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcrxflrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcrxflrFieldRxflrShift = 0
	RegisterIcrxflrFieldRxflrMask  = 0x1f
)

// GetRxflr Receive FIFO Level. Contains the number of valid data entries in the receive FIFO. Reset value: 0x0
func (r *RegisterIcrxflrType) GetRxflr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcrxflrFieldRxflrMask) >> RegisterIcrxflrFieldRxflrShift)
}

// RegisterIcsdaholdType I2C SDA Hold Time Length Register The bits [15:0] of this register are used to control the hold time of SDA during transmit in both slave and master mode (after SCL goes from HIGH to LOW). The bits [23:16] of this register are used to extend the SDA transition (if any) whenever SCL is HIGH in the receiver in either master or slave mode. Writes to this register succeed only when IC_ENABLE[0]=0. The values in this register are in units of ic_clk period. The value programmed in IC_SDA_TX_HOLD must be greater than the minimum hold time in each mode (one cycle in master mode, seven cycles in slave mode) for the value to be implemented. The programmed SDA hold time during transmit (IC_SDA_TX_HOLD) cannot exceed at any time the duration of the low part of scl. Therefore the programmed value cannot be larger than N_SCL_LOW-2, where N_SCL_LOW is the duration of the low part of the scl period measured in ic_clk cycles.
type RegisterIcsdaholdType uint32

func (r *RegisterIcsdaholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsdaholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcsdaholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcsdaholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcsdaholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsdaholdFieldIcsdatxholdShift = 0
	RegisterIcsdaholdFieldIcsdatxholdMask  = 0xffff
)

// GetIcsdatxhold Sets the required SDA hold time in units of ic_clk period, when DW_apb_i2c acts as a transmitter. Reset value: IC_DEFAULT_SDA_HOLD[15:0].
func (r *RegisterIcsdaholdType) GetIcsdatxhold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsdaholdFieldIcsdatxholdMask) >> RegisterIcsdaholdFieldIcsdatxholdShift)
}

// SetIcsdatxhold Sets the required SDA hold time in units of ic_clk period, when DW_apb_i2c acts as a transmitter. Reset value: IC_DEFAULT_SDA_HOLD[15:0].
func (r *RegisterIcsdaholdType) SetIcsdatxhold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcsdaholdFieldIcsdatxholdMask)|(uint32(value)<<RegisterIcsdaholdFieldIcsdatxholdShift))
}

const (
	RegisterIcsdaholdFieldIcsdarxholdShift = 16
	RegisterIcsdaholdFieldIcsdarxholdMask  = 0xff0000
)

// GetIcsdarxhold Sets the required SDA hold time in units of ic_clk period, when DW_apb_i2c acts as a receiver. Reset value: IC_DEFAULT_SDA_HOLD[23:16].
func (r *RegisterIcsdaholdType) GetIcsdarxhold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcsdaholdFieldIcsdarxholdMask) >> RegisterIcsdaholdFieldIcsdarxholdShift)
}

// SetIcsdarxhold Sets the required SDA hold time in units of ic_clk period, when DW_apb_i2c acts as a receiver. Reset value: IC_DEFAULT_SDA_HOLD[23:16].
func (r *RegisterIcsdaholdType) SetIcsdarxhold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcsdaholdFieldIcsdarxholdMask)|(uint32(value)<<RegisterIcsdaholdFieldIcsdarxholdShift))
}

// RegisterIctxabrtsourceType I2C Transmit Abort Source Register This register has 32 bits that indicate the source of the TX_ABRT bit. Except for Bit 9, this register is cleared whenever the IC_CLR_TX_ABRT register or the IC_CLR_INTR register is read. To clear Bit 9, the source of the ABRT_SBYTE_NORSTRT must be fixed first; RESTART must be enabled (IC_CON[5]=1), the SPECIAL bit must be cleared (IC_TAR[11]), or the GC_OR_START bit must be cleared (IC_TAR[10]). Once the source of the ABRT_SBYTE_NORSTRT is fixed, then this bit can be cleared in the same manner as other bits in this register. If the source of the ABRT_SBYTE_NORSTRT is not fixed before attempting to clear this bit, Bit 9 clears for one cycle and is then re-asserted.
type RegisterIctxabrtsourceType uint32

func (r *RegisterIctxabrtsourceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIctxabrtsourceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIctxabrtsourceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIctxabrtsourceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIctxabrtsourceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIctxabrtsourceFieldAbrt_7b_addr_noackEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrt7baddrnoackEnumInactive This abort is not generated
	RegisterIctxabrtsourceFieldAbrt7baddrnoackEnumInactive RegisterIctxabrtsourceFieldAbrt_7b_addr_noackEnumType = false

	// RegisterIctxabrtsourceFieldAbrt7baddrnoackEnumActive This abort is generated because of NOACK for 7-bit address
	RegisterIctxabrtsourceFieldAbrt7baddrnoackEnumActive RegisterIctxabrtsourceFieldAbrt_7b_addr_noackEnumType = true

	RegisterIctxabrtsourceFieldAbrt7baddrnoackShift = 0
	RegisterIctxabrtsourceFieldAbrt7baddrnoackMask  = 0x1
)

// GetAbrt7baddrnoack This field indicates that the Master is in 7-bit addressing mode and the address sent was not acknowledged by any slave. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrt7baddrnoack() RegisterIctxabrtsourceFieldAbrt_7b_addr_noackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrt7baddrnoackMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_10addr1_noackEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrt10addr1noackEnumInactive This abort is not generated
	RegisterIctxabrtsourceFieldAbrt10addr1noackEnumInactive RegisterIctxabrtsourceFieldAbrt_10addr1_noackEnumType = false

	// RegisterIctxabrtsourceFieldAbrt10addr1noackEnumActive Byte 1 of 10Bit Address not ACKed by any slave
	RegisterIctxabrtsourceFieldAbrt10addr1noackEnumActive RegisterIctxabrtsourceFieldAbrt_10addr1_noackEnumType = true

	RegisterIctxabrtsourceFieldAbrt10addr1noackShift = 1
	RegisterIctxabrtsourceFieldAbrt10addr1noackMask  = 0x2
)

// GetAbrt10addr1noack This field indicates that the Master is in 10-bit address mode and the first 10-bit address byte was not acknowledged by any slave. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrt10addr1noack() RegisterIctxabrtsourceFieldAbrt_10addr1_noackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrt10addr1noackMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_10addr2_noackEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrt10addr2noackEnumInactive This abort is not generated
	RegisterIctxabrtsourceFieldAbrt10addr2noackEnumInactive RegisterIctxabrtsourceFieldAbrt_10addr2_noackEnumType = false

	// RegisterIctxabrtsourceFieldAbrt10addr2noackEnumActive Byte 2 of 10Bit Address not ACKed by any slave
	RegisterIctxabrtsourceFieldAbrt10addr2noackEnumActive RegisterIctxabrtsourceFieldAbrt_10addr2_noackEnumType = true

	RegisterIctxabrtsourceFieldAbrt10addr2noackShift = 2
	RegisterIctxabrtsourceFieldAbrt10addr2noackMask  = 0x4
)

// GetAbrt10addr2noack This field indicates that the Master is in 10-bit address mode and that the second address byte of the 10-bit address was not acknowledged by any slave. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrt10addr2noack() RegisterIctxabrtsourceFieldAbrt_10addr2_noackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrt10addr2noackMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_txdata_noackEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrttxdatanoackEnumAbrt_txdata_noack_void Transmitted data non-ACKed by addressed slave-scenario not present
	RegisterIctxabrtsourceFieldAbrttxdatanoackEnumAbrt_txdata_noack_void RegisterIctxabrtsourceFieldAbrt_txdata_noackEnumType = false

	// RegisterIctxabrtsourceFieldAbrttxdatanoackEnumAbrt_txdata_noack_generated Transmitted data not ACKed by addressed slave
	RegisterIctxabrtsourceFieldAbrttxdatanoackEnumAbrt_txdata_noack_generated RegisterIctxabrtsourceFieldAbrt_txdata_noackEnumType = true

	RegisterIctxabrtsourceFieldAbrttxdatanoackShift = 3
	RegisterIctxabrtsourceFieldAbrttxdatanoackMask  = 0x8
)

// GetAbrttxdatanoack This field indicates the master-mode only bit. When the master receives an acknowledgement for the address, but when it sends data byte(s) following the address, it did not receive an acknowledge from the remote slave(s). Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrttxdatanoack() RegisterIctxabrtsourceFieldAbrt_txdata_noackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrttxdatanoackMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_gcall_noackEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtgcallnoackEnumAbrt_gcall_noack_void GCALL not ACKed by any slave-scenario not present
	RegisterIctxabrtsourceFieldAbrtgcallnoackEnumAbrt_gcall_noack_void RegisterIctxabrtsourceFieldAbrt_gcall_noackEnumType = false

	// RegisterIctxabrtsourceFieldAbrtgcallnoackEnumAbrt_gcall_noack_generated GCALL not ACKed by any slave
	RegisterIctxabrtsourceFieldAbrtgcallnoackEnumAbrt_gcall_noack_generated RegisterIctxabrtsourceFieldAbrt_gcall_noackEnumType = true

	RegisterIctxabrtsourceFieldAbrtgcallnoackShift = 4
	RegisterIctxabrtsourceFieldAbrtgcallnoackMask  = 0x10
)

// GetAbrtgcallnoack This field indicates that DW_apb_i2c in master mode has sent a General Call and no slave on the bus acknowledged the General Call. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtgcallnoack() RegisterIctxabrtsourceFieldAbrt_gcall_noackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtgcallnoackMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_gcall_readEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtgcallreadEnumAbrt_gcall_read_void GCALL is followed by read from bus-scenario not present
	RegisterIctxabrtsourceFieldAbrtgcallreadEnumAbrt_gcall_read_void RegisterIctxabrtsourceFieldAbrt_gcall_readEnumType = false

	// RegisterIctxabrtsourceFieldAbrtgcallreadEnumAbrt_gcall_read_generated GCALL is followed by read from bus
	RegisterIctxabrtsourceFieldAbrtgcallreadEnumAbrt_gcall_read_generated RegisterIctxabrtsourceFieldAbrt_gcall_readEnumType = true

	RegisterIctxabrtsourceFieldAbrtgcallreadShift = 5
	RegisterIctxabrtsourceFieldAbrtgcallreadMask  = 0x20
)

// GetAbrtgcallread This field indicates that DW_apb_i2c in the master mode has sent a General Call but the user programmed the byte following the General Call to be a read from the bus (IC_DATA_CMD[9] is set to 1). Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtgcallread() RegisterIctxabrtsourceFieldAbrt_gcall_readEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtgcallreadMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_hs_ackdetEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrthsackdetEnumAbrt_hs_ack_void HS Master code ACKed in HS Mode- scenario not present
	RegisterIctxabrtsourceFieldAbrthsackdetEnumAbrt_hs_ack_void RegisterIctxabrtsourceFieldAbrt_hs_ackdetEnumType = false

	// RegisterIctxabrtsourceFieldAbrthsackdetEnumAbrt_hs_ack_generated HS Master code ACKed in HS Mode
	RegisterIctxabrtsourceFieldAbrthsackdetEnumAbrt_hs_ack_generated RegisterIctxabrtsourceFieldAbrt_hs_ackdetEnumType = true

	RegisterIctxabrtsourceFieldAbrthsackdetShift = 6
	RegisterIctxabrtsourceFieldAbrthsackdetMask  = 0x40
)

// GetAbrthsackdet This field indicates that the Master is in High Speed mode and the High Speed Master code was acknowledged (wrong behavior). Reset value: 0x0 Role of DW_apb_i2c: Master
func (r *RegisterIctxabrtsourceType) GetAbrthsackdet() RegisterIctxabrtsourceFieldAbrt_hs_ackdetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrthsackdetMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_sbyte_ackdetEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtsbyteackdetEnumAbrt_sbyte_ackdet_void ACK detected for START byte- scenario not present
	RegisterIctxabrtsourceFieldAbrtsbyteackdetEnumAbrt_sbyte_ackdet_void RegisterIctxabrtsourceFieldAbrt_sbyte_ackdetEnumType = false

	// RegisterIctxabrtsourceFieldAbrtsbyteackdetEnumAbrt_sbyte_ackdet_generated ACK detected for START byte
	RegisterIctxabrtsourceFieldAbrtsbyteackdetEnumAbrt_sbyte_ackdet_generated RegisterIctxabrtsourceFieldAbrt_sbyte_ackdetEnumType = true

	RegisterIctxabrtsourceFieldAbrtsbyteackdetShift = 7
	RegisterIctxabrtsourceFieldAbrtsbyteackdetMask  = 0x80
)

// GetAbrtsbyteackdet This field indicates that the Master has sent a START Byte and the START Byte was acknowledged (wrong behavior). Reset value: 0x0 Role of DW_apb_i2c: Master
func (r *RegisterIctxabrtsourceType) GetAbrtsbyteackdet() RegisterIctxabrtsourceFieldAbrt_sbyte_ackdetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtsbyteackdetMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_hs_norstrtEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrthsnorstrtEnumAbrt_hs_norstrt_void User trying to switch Master to HS mode when RESTART disabled- scenario not present
	RegisterIctxabrtsourceFieldAbrthsnorstrtEnumAbrt_hs_norstrt_void RegisterIctxabrtsourceFieldAbrt_hs_norstrtEnumType = false

	// RegisterIctxabrtsourceFieldAbrthsnorstrtEnumAbrt_hs_norstrt_generated User trying to switch Master to HS mode when RESTART disabled
	RegisterIctxabrtsourceFieldAbrthsnorstrtEnumAbrt_hs_norstrt_generated RegisterIctxabrtsourceFieldAbrt_hs_norstrtEnumType = true

	RegisterIctxabrtsourceFieldAbrthsnorstrtShift = 8
	RegisterIctxabrtsourceFieldAbrthsnorstrtMask  = 0x100
)

// GetAbrthsnorstrt This field indicates that the restart is disabled (IC_RESTART_EN bit (IC_CON[5]) =0) and the user is trying to use the master to transfer data in High Speed mode. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrthsnorstrt() RegisterIctxabrtsourceFieldAbrt_hs_norstrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrthsnorstrtMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_sbyte_norstrtEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtsbytenorstrtEnumAbrt_sbyte_norstrt_void User trying to send START byte when RESTART disabled- scenario not present
	RegisterIctxabrtsourceFieldAbrtsbytenorstrtEnumAbrt_sbyte_norstrt_void RegisterIctxabrtsourceFieldAbrt_sbyte_norstrtEnumType = false

	// RegisterIctxabrtsourceFieldAbrtsbytenorstrtEnumAbrt_sbyte_norstrt_generated User trying to send START byte when RESTART disabled
	RegisterIctxabrtsourceFieldAbrtsbytenorstrtEnumAbrt_sbyte_norstrt_generated RegisterIctxabrtsourceFieldAbrt_sbyte_norstrtEnumType = true

	RegisterIctxabrtsourceFieldAbrtsbytenorstrtShift = 9
	RegisterIctxabrtsourceFieldAbrtsbytenorstrtMask  = 0x200
)

// GetAbrtsbytenorstrt To clear Bit 9, the source of the ABRT_SBYTE_NORSTRT must be fixed first; restart must be enabled (IC_CON[5]=1), the SPECIAL bit must be cleared (IC_TAR[11]), or the GC_OR_START bit must be cleared (IC_TAR[10]). Once the source of the ABRT_SBYTE_NORSTRT is fixed, then this bit can be cleared in the same manner as other bits in this register. If the source of the ABRT_SBYTE_NORSTRT is not fixed before attempting to clear this bit, bit 9 clears for one cycle and then gets reasserted. When this field is set to 1, the restart is disabled (IC_RESTART_EN bit (IC_CON[5]) =0) and the user is trying to send a START Byte. Reset value: 0x0 Role of DW_apb_i2c: Master
func (r *RegisterIctxabrtsourceType) GetAbrtsbytenorstrt() RegisterIctxabrtsourceFieldAbrt_sbyte_norstrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtsbytenorstrtMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_10b_rd_norstrtEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrt10brdnorstrtEnumAbrt_10b_rd_void Master not trying to read in 10Bit addressing mode when RESTART disabled
	RegisterIctxabrtsourceFieldAbrt10brdnorstrtEnumAbrt_10b_rd_void RegisterIctxabrtsourceFieldAbrt_10b_rd_norstrtEnumType = false

	// RegisterIctxabrtsourceFieldAbrt10brdnorstrtEnumAbrt_10b_rd_generated Master trying to read in 10Bit addressing mode when RESTART disabled
	RegisterIctxabrtsourceFieldAbrt10brdnorstrtEnumAbrt_10b_rd_generated RegisterIctxabrtsourceFieldAbrt_10b_rd_norstrtEnumType = true

	RegisterIctxabrtsourceFieldAbrt10brdnorstrtShift = 10
	RegisterIctxabrtsourceFieldAbrt10brdnorstrtMask  = 0x400
)

// GetAbrt10brdnorstrt This field indicates that the restart is disabled (IC_RESTART_EN bit (IC_CON[5]) =0) and the master sends a read command in 10-bit addressing mode. Reset value: 0x0 Role of DW_apb_i2c: Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrt10brdnorstrt() RegisterIctxabrtsourceFieldAbrt_10b_rd_norstrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrt10brdnorstrtMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_master_disEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtmasterdisEnumAbrt_master_dis_void User initiating master operation when MASTER disabled- scenario not present
	RegisterIctxabrtsourceFieldAbrtmasterdisEnumAbrt_master_dis_void RegisterIctxabrtsourceFieldAbrt_master_disEnumType = false

	// RegisterIctxabrtsourceFieldAbrtmasterdisEnumAbrt_master_dis_generated User initiating master operation when MASTER disabled
	RegisterIctxabrtsourceFieldAbrtmasterdisEnumAbrt_master_dis_generated RegisterIctxabrtsourceFieldAbrt_master_disEnumType = true

	RegisterIctxabrtsourceFieldAbrtmasterdisShift = 11
	RegisterIctxabrtsourceFieldAbrtmasterdisMask  = 0x800
)

// GetAbrtmasterdis This field indicates that the User tries to initiate a Master operation with the Master mode disabled. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Master-Receiver
func (r *RegisterIctxabrtsourceType) GetAbrtmasterdis() RegisterIctxabrtsourceFieldAbrt_master_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtmasterdisMask) != 0
}

type RegisterIctxabrtsourceFieldArb_lostEnumType bool

const (
	// RegisterIctxabrtsourceFieldArblostEnumAbrt_lost_void Master or Slave-Transmitter lost arbitration- scenario not present
	RegisterIctxabrtsourceFieldArblostEnumAbrt_lost_void RegisterIctxabrtsourceFieldArb_lostEnumType = false

	// RegisterIctxabrtsourceFieldArblostEnumAbrt_lost_generated Master or Slave-Transmitter lost arbitration
	RegisterIctxabrtsourceFieldArblostEnumAbrt_lost_generated RegisterIctxabrtsourceFieldArb_lostEnumType = true

	RegisterIctxabrtsourceFieldArblostShift = 12
	RegisterIctxabrtsourceFieldArblostMask  = 0x1000
)

// GetArblost This field specifies that the Master has lost arbitration, or if IC_TX_ABRT_SOURCE[14] is also set, then the slave transmitter has lost arbitration. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Slave-Transmitter
func (r *RegisterIctxabrtsourceType) GetArblost() RegisterIctxabrtsourceFieldArb_lostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldArblostMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_slvflush_txfifoEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtslvflushtxfifoEnumAbrt_slvflush_txfifo_void Slave flushes existing data in TX-FIFO upon getting read command- scenario not present
	RegisterIctxabrtsourceFieldAbrtslvflushtxfifoEnumAbrt_slvflush_txfifo_void RegisterIctxabrtsourceFieldAbrt_slvflush_txfifoEnumType = false

	// RegisterIctxabrtsourceFieldAbrtslvflushtxfifoEnumAbrt_slvflush_txfifo_generated Slave flushes existing data in TX-FIFO upon getting read command
	RegisterIctxabrtsourceFieldAbrtslvflushtxfifoEnumAbrt_slvflush_txfifo_generated RegisterIctxabrtsourceFieldAbrt_slvflush_txfifoEnumType = true

	RegisterIctxabrtsourceFieldAbrtslvflushtxfifoShift = 13
	RegisterIctxabrtsourceFieldAbrtslvflushtxfifoMask  = 0x2000
)

// GetAbrtslvflushtxfifo This field specifies that the Slave has received a read command and some data exists in the TX FIFO, so the slave issues a TX_ABRT interrupt to flush old data in TX FIFO. Reset value: 0x0 Role of DW_apb_i2c: Slave-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtslvflushtxfifo() RegisterIctxabrtsourceFieldAbrt_slvflush_txfifoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtslvflushtxfifoMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_slv_arblostEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtslvarblostEnumAbrt_slv_arblost_void Slave lost arbitration to remote master- scenario not present
	RegisterIctxabrtsourceFieldAbrtslvarblostEnumAbrt_slv_arblost_void RegisterIctxabrtsourceFieldAbrt_slv_arblostEnumType = false

	// RegisterIctxabrtsourceFieldAbrtslvarblostEnumAbrt_slv_arblost_generated Slave lost arbitration to remote master
	RegisterIctxabrtsourceFieldAbrtslvarblostEnumAbrt_slv_arblost_generated RegisterIctxabrtsourceFieldAbrt_slv_arblostEnumType = true

	RegisterIctxabrtsourceFieldAbrtslvarblostShift = 14
	RegisterIctxabrtsourceFieldAbrtslvarblostMask  = 0x4000
)

// GetAbrtslvarblost This field indicates that a Slave has lost the bus while transmitting data to a remote master. IC_TX_ABRT_SOURCE[12] is set at the same time. Note: Even though the slave never 'owns' the bus, something could go wrong on the bus. This is a fail safe check. For instance, during a data transmission at the low-to-high transition of SCL, if what is on the data bus is not what is supposed to be transmitted, then DW_apb_i2c no longer own the bus. Reset value: 0x0 Role of DW_apb_i2c: Slave-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtslvarblost() RegisterIctxabrtsourceFieldAbrt_slv_arblostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtslvarblostMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_slvrd_intxEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtslvrdintxEnumAbrt_slvrd_intx_void Slave trying to transmit to remote master in read mode- scenario not present
	RegisterIctxabrtsourceFieldAbrtslvrdintxEnumAbrt_slvrd_intx_void RegisterIctxabrtsourceFieldAbrt_slvrd_intxEnumType = false

	// RegisterIctxabrtsourceFieldAbrtslvrdintxEnumAbrt_slvrd_intx_generated Slave trying to transmit to remote master in read mode
	RegisterIctxabrtsourceFieldAbrtslvrdintxEnumAbrt_slvrd_intx_generated RegisterIctxabrtsourceFieldAbrt_slvrd_intxEnumType = true

	RegisterIctxabrtsourceFieldAbrtslvrdintxShift = 15
	RegisterIctxabrtsourceFieldAbrtslvrdintxMask  = 0x8000
)

// GetAbrtslvrdintx 1: When the processor side responds to a slave mode request for data to be transmitted to a remote master and user writes a 1 in CMD (bit 8) of IC_DATA_CMD register. Reset value: 0x0 Role of DW_apb_i2c: Slave-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtslvrdintx() RegisterIctxabrtsourceFieldAbrt_slvrd_intxEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtslvrdintxMask) != 0
}

type RegisterIctxabrtsourceFieldAbrt_user_abrtEnumType bool

const (
	// RegisterIctxabrtsourceFieldAbrtuserabrtEnumAbrt_user_abrt_void Transfer abort detected by master- scenario not present
	RegisterIctxabrtsourceFieldAbrtuserabrtEnumAbrt_user_abrt_void RegisterIctxabrtsourceFieldAbrt_user_abrtEnumType = false

	// RegisterIctxabrtsourceFieldAbrtuserabrtEnumAbrt_user_abrt_generated Transfer abort detected by master
	RegisterIctxabrtsourceFieldAbrtuserabrtEnumAbrt_user_abrt_generated RegisterIctxabrtsourceFieldAbrt_user_abrtEnumType = true

	RegisterIctxabrtsourceFieldAbrtuserabrtShift = 16
	RegisterIctxabrtsourceFieldAbrtuserabrtMask  = 0x10000
)

// GetAbrtuserabrt This is a master-mode-only bit. Master has detected the transfer abort (IC_ENABLE[1]) Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter
func (r *RegisterIctxabrtsourceType) GetAbrtuserabrt() RegisterIctxabrtsourceFieldAbrt_user_abrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldAbrtuserabrtMask) != 0
}

const (
	RegisterIctxabrtsourceFieldTxflushcntShift = 23
	RegisterIctxabrtsourceFieldTxflushcntMask  = 0xff800000
)

// GetTxflushcnt This field indicates the number of Tx FIFO Data Commands which are flushed due to TX_ABRT interrupt. It is cleared whenever I2C is disabled. Reset value: 0x0 Role of DW_apb_i2c: Master-Transmitter or Slave-Transmitter
func (r *RegisterIctxabrtsourceType) GetTxflushcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIctxabrtsourceFieldTxflushcntMask) >> RegisterIctxabrtsourceFieldTxflushcntShift)
}

// RegisterIcslvdatanackonlyType Generate Slave Data NACK Register The register is used to generate a NACK for the data part of a transfer when DW_apb_i2c is acting as a slave-receiver. This register only exists when the IC_SLV_DATA_NACK_ONLY parameter is set to 1. When this parameter disabled, this register does not exist and writing to the register's address has no effect. A write can occur on this register if both of the following conditions are met: - DW_apb_i2c is disabled (IC_ENABLE[0] = 0) - Slave part is inactive (IC_STATUS[6] = 0) Note: The IC_STATUS[6] is a register read-back location for the internal slv_activity signal; the user should poll this before writing the ic_slv_data_nack_only bit.
type RegisterIcslvdatanackonlyType uint32

func (r *RegisterIcslvdatanackonlyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcslvdatanackonlyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcslvdatanackonlyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcslvdatanackonlyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcslvdatanackonlyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcslvdatanackonlyFieldNackEnumType bool

const (
	// RegisterIcslvdatanackonlyFieldNackEnumDisabled Slave receiver generates NACK normally
	RegisterIcslvdatanackonlyFieldNackEnumDisabled RegisterIcslvdatanackonlyFieldNackEnumType = false

	// RegisterIcslvdatanackonlyFieldNackEnumEnabled Slave receiver generates NACK upon data reception only
	RegisterIcslvdatanackonlyFieldNackEnumEnabled RegisterIcslvdatanackonlyFieldNackEnumType = true

	RegisterIcslvdatanackonlyFieldNackShift = 0
	RegisterIcslvdatanackonlyFieldNackMask  = 0x1
)

// GetNack Generate NACK. This NACK generation only occurs when DW_apb_i2c is a slave-receiver. If this register is set to a value of 1, it can only generate a NACK after a data byte is received; hence, the data transfer is aborted and the data received is not pushed to the receive buffer. When the register is set to a value of 0, it generates NACK/ACK, depending on normal criteria. - 1: generate NACK after data byte received - 0: generate NACK/ACK normally Reset value: 0x0
func (r *RegisterIcslvdatanackonlyType) GetNack() RegisterIcslvdatanackonlyFieldNackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcslvdatanackonlyFieldNackMask) != 0
}

// SetNack Generate NACK. This NACK generation only occurs when DW_apb_i2c is a slave-receiver. If this register is set to a value of 1, it can only generate a NACK after a data byte is received; hence, the data transfer is aborted and the data received is not pushed to the receive buffer. When the register is set to a value of 0, it generates NACK/ACK, depending on normal criteria. - 1: generate NACK after data byte received - 0: generate NACK/ACK normally Reset value: 0x0
func (r *RegisterIcslvdatanackonlyType) SetNack(value RegisterIcslvdatanackonlyFieldNackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcslvdatanackonlyFieldNackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcslvdatanackonlyFieldNackMask)
	}
}

// RegisterIcdmacrType DMA Control Register The register is used to enable the DMA Controller interface operation. There is a separate bit for transmit and receive. This can be programmed regardless of the state of IC_ENABLE.
type RegisterIcdmacrType uint32

func (r *RegisterIcdmacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcdmacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcdmacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcdmacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcdmacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcdmacrFieldRdmaeEnumType bool

const (
	// RegisterIcdmacrFieldRdmaeEnumDisabled Receive FIFO DMA channel disabled
	RegisterIcdmacrFieldRdmaeEnumDisabled RegisterIcdmacrFieldRdmaeEnumType = false

	// RegisterIcdmacrFieldRdmaeEnumEnabled Receive FIFO DMA channel enabled
	RegisterIcdmacrFieldRdmaeEnumEnabled RegisterIcdmacrFieldRdmaeEnumType = true

	RegisterIcdmacrFieldRdmaeShift = 0
	RegisterIcdmacrFieldRdmaeMask  = 0x1
)

// GetRdmae Receive DMA Enable. This bit enables/disables the receive FIFO DMA channel. Reset value: 0x0
func (r *RegisterIcdmacrType) GetRdmae() RegisterIcdmacrFieldRdmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdmacrFieldRdmaeMask) != 0
}

// SetRdmae Receive DMA Enable. This bit enables/disables the receive FIFO DMA channel. Reset value: 0x0
func (r *RegisterIcdmacrType) SetRdmae(value RegisterIcdmacrFieldRdmaeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcdmacrFieldRdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcdmacrFieldRdmaeMask)
	}
}

type RegisterIcdmacrFieldTdmaeEnumType bool

const (
	// RegisterIcdmacrFieldTdmaeEnumDisabled transmit FIFO DMA channel disabled
	RegisterIcdmacrFieldTdmaeEnumDisabled RegisterIcdmacrFieldTdmaeEnumType = false

	// RegisterIcdmacrFieldTdmaeEnumEnabled Transmit FIFO DMA channel enabled
	RegisterIcdmacrFieldTdmaeEnumEnabled RegisterIcdmacrFieldTdmaeEnumType = true

	RegisterIcdmacrFieldTdmaeShift = 1
	RegisterIcdmacrFieldTdmaeMask  = 0x2
)

// GetTdmae Transmit DMA Enable. This bit enables/disables the transmit FIFO DMA channel. Reset value: 0x0
func (r *RegisterIcdmacrType) GetTdmae() RegisterIcdmacrFieldTdmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcdmacrFieldTdmaeMask) != 0
}

// SetTdmae Transmit DMA Enable. This bit enables/disables the transmit FIFO DMA channel. Reset value: 0x0
func (r *RegisterIcdmacrType) SetTdmae(value RegisterIcdmacrFieldTdmaeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcdmacrFieldTdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcdmacrFieldTdmaeMask)
	}
}

// RegisterIcdmatdlrType DMA Transmit Data Level Register
type RegisterIcdmatdlrType uint32

func (r *RegisterIcdmatdlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcdmatdlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcdmatdlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcdmatdlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcdmatdlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcdmatdlrFieldDmatdlShift = 0
	RegisterIcdmatdlrFieldDmatdlMask  = 0xf
)

// GetDmatdl Transmit Data Level. This bit field controls the level at which a DMA request is made by the transmit logic. It is equal to the watermark level; that is, the dma_tx_req signal is generated when the number of valid data entries in the transmit FIFO is equal to or below this field value, and TDMAE = 1. Reset value: 0x0
func (r *RegisterIcdmatdlrType) GetDmatdl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcdmatdlrFieldDmatdlMask) >> RegisterIcdmatdlrFieldDmatdlShift)
}

// SetDmatdl Transmit Data Level. This bit field controls the level at which a DMA request is made by the transmit logic. It is equal to the watermark level; that is, the dma_tx_req signal is generated when the number of valid data entries in the transmit FIFO is equal to or below this field value, and TDMAE = 1. Reset value: 0x0
func (r *RegisterIcdmatdlrType) SetDmatdl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcdmatdlrFieldDmatdlMask)|(uint32(value)<<RegisterIcdmatdlrFieldDmatdlShift))
}

// RegisterIcdmardlrType I2C Receive Data Level Register
type RegisterIcdmardlrType uint32

func (r *RegisterIcdmardlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcdmardlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcdmardlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcdmardlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcdmardlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcdmardlrFieldDmardlShift = 0
	RegisterIcdmardlrFieldDmardlMask  = 0xf
)

// GetDmardl Receive Data Level. This bit field controls the level at which a DMA request is made by the receive logic. The watermark level = DMARDL+1; that is, dma_rx_req is generated when the number of valid data entries in the receive FIFO is equal to or more than this field value + 1, and RDMAE =1. For instance, when DMARDL is 0, then dma_rx_req is asserted when 1 or more data entries are present in the receive FIFO. Reset value: 0x0
func (r *RegisterIcdmardlrType) GetDmardl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcdmardlrFieldDmardlMask) >> RegisterIcdmardlrFieldDmardlShift)
}

// SetDmardl Receive Data Level. This bit field controls the level at which a DMA request is made by the receive logic. The watermark level = DMARDL+1; that is, dma_rx_req is generated when the number of valid data entries in the receive FIFO is equal to or more than this field value + 1, and RDMAE =1. For instance, when DMARDL is 0, then dma_rx_req is asserted when 1 or more data entries are present in the receive FIFO. Reset value: 0x0
func (r *RegisterIcdmardlrType) SetDmardl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcdmardlrFieldDmardlMask)|(uint32(value)<<RegisterIcdmardlrFieldDmardlShift))
}

// RegisterIcsdasetupType I2C SDA Setup Register This register controls the amount of time delay (in terms of number of ic_clk clock periods) introduced in the rising edge of SCL - relative to SDA changing - when DW_apb_i2c services a read request in a slave-transmitter operation. The relevant I2C requirement is tSU:DAT (note 4) as detailed in the I2C Bus Specification. This register must be programmed with a value equal to or greater than 2. Writes to this register succeed only when IC_ENABLE[0] = 0. Note: The length of setup time is calculated using [(IC_SDA_SETUP - 1) * (ic_clk_period)], so if the user requires 10 ic_clk periods of setup time, they should program a value of 11. The IC_SDA_SETUP register is only used by the DW_apb_i2c when operating as a slave transmitter.
type RegisterIcsdasetupType uint32

func (r *RegisterIcsdasetupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsdasetupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcsdasetupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcsdasetupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcsdasetupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsdasetupFieldSdasetupShift = 0
	RegisterIcsdasetupFieldSdasetupMask  = 0xff
)

// GetSdasetup SDA Setup. It is recommended that if the required delay is 1000ns, then for an ic_clk frequency of 10 MHz, IC_SDA_SETUP should be programmed to a value of 11. IC_SDA_SETUP must be programmed with a minimum value of 2.
func (r *RegisterIcsdasetupType) GetSdasetup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcsdasetupFieldSdasetupMask) >> RegisterIcsdasetupFieldSdasetupShift)
}

// SetSdasetup SDA Setup. It is recommended that if the required delay is 1000ns, then for an ic_clk frequency of 10 MHz, IC_SDA_SETUP should be programmed to a value of 11. IC_SDA_SETUP must be programmed with a minimum value of 2.
func (r *RegisterIcsdasetupType) SetSdasetup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcsdasetupFieldSdasetupMask)|(uint32(value)<<RegisterIcsdasetupFieldSdasetupShift))
}

// RegisterIcackgeneralcallType I2C ACK General Call Register The register controls whether DW_apb_i2c responds with a ACK or NACK when it receives an I2C General Call address. This register is applicable only when the DW_apb_i2c is in slave mode.
type RegisterIcackgeneralcallType uint32

func (r *RegisterIcackgeneralcallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcackgeneralcallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcackgeneralcallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcackgeneralcallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcackgeneralcallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcackgeneralcallFieldAck_gen_callEnumType bool

const (
	// RegisterIcackgeneralcallFieldAckgencallEnumDisabled Generate NACK for a General Call
	RegisterIcackgeneralcallFieldAckgencallEnumDisabled RegisterIcackgeneralcallFieldAck_gen_callEnumType = false

	// RegisterIcackgeneralcallFieldAckgencallEnumEnabled Generate ACK for a General Call
	RegisterIcackgeneralcallFieldAckgencallEnumEnabled RegisterIcackgeneralcallFieldAck_gen_callEnumType = true

	RegisterIcackgeneralcallFieldAckgencallShift = 0
	RegisterIcackgeneralcallFieldAckgencallMask  = 0x1
)

// GetAckgencall ACK General Call. When set to 1, DW_apb_i2c responds with a ACK (by asserting ic_data_oe) when it receives a General Call. Otherwise, DW_apb_i2c responds with a NACK (by negating ic_data_oe).
func (r *RegisterIcackgeneralcallType) GetAckgencall() RegisterIcackgeneralcallFieldAck_gen_callEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcackgeneralcallFieldAckgencallMask) != 0
}

// SetAckgencall ACK General Call. When set to 1, DW_apb_i2c responds with a ACK (by asserting ic_data_oe) when it receives a General Call. Otherwise, DW_apb_i2c responds with a NACK (by negating ic_data_oe).
func (r *RegisterIcackgeneralcallType) SetAckgencall(value RegisterIcackgeneralcallFieldAck_gen_callEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcackgeneralcallFieldAckgencallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcackgeneralcallFieldAckgencallMask)
	}
}

// RegisterIcenablestatusType I2C Enable Status Register The register is used to report the DW_apb_i2c hardware status when the IC_ENABLE[0] register is set from 1 to 0; that is, when DW_apb_i2c is disabled. If IC_ENABLE[0] has been set to 1, bits 2:1 are forced to 0, and bit 0 is forced to 1. If IC_ENABLE[0] has been set to 0, bits 2:1 is only be valid as soon as bit 0 is read as '0'. Note: When IC_ENABLE[0] has been set to 0, a delay occurs for bit 0 to be read as 0 because disabling the DW_apb_i2c depends on I2C bus activities.
type RegisterIcenablestatusType uint32

func (r *RegisterIcenablestatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcenablestatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcenablestatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcenablestatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcenablestatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcenablestatusFieldIc_enEnumType bool

const (
	// RegisterIcenablestatusFieldIcenEnumDisabled I2C disabled
	RegisterIcenablestatusFieldIcenEnumDisabled RegisterIcenablestatusFieldIc_enEnumType = false

	// RegisterIcenablestatusFieldIcenEnumEnabled I2C enabled
	RegisterIcenablestatusFieldIcenEnumEnabled RegisterIcenablestatusFieldIc_enEnumType = true

	RegisterIcenablestatusFieldIcenShift = 0
	RegisterIcenablestatusFieldIcenMask  = 0x1
)

// GetIcen ic_en Status. This bit always reflects the value driven on the output port ic_en. - When read as 1, DW_apb_i2c is deemed to be in an enabled state. - When read as 0, DW_apb_i2c is deemed completely inactive. Note: The CPU can safely read this bit anytime. When this bit is read as 0, the CPU can safely read SLV_RX_DATA_LOST (bit 2) and SLV_DISABLED_WHILE_BUSY (bit 1). Reset value: 0x0
func (r *RegisterIcenablestatusType) GetIcen() RegisterIcenablestatusFieldIc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenablestatusFieldIcenMask) != 0
}

type RegisterIcenablestatusFieldSlv_disabled_while_busyEnumType bool

const (
	// RegisterIcenablestatusFieldSlvdisabledwhilebusyEnumInactive Slave is disabled when it is idle
	RegisterIcenablestatusFieldSlvdisabledwhilebusyEnumInactive RegisterIcenablestatusFieldSlv_disabled_while_busyEnumType = false

	// RegisterIcenablestatusFieldSlvdisabledwhilebusyEnumActive Slave is disabled when it is active
	RegisterIcenablestatusFieldSlvdisabledwhilebusyEnumActive RegisterIcenablestatusFieldSlv_disabled_while_busyEnumType = true

	RegisterIcenablestatusFieldSlvdisabledwhilebusyShift = 1
	RegisterIcenablestatusFieldSlvdisabledwhilebusyMask  = 0x2
)

// GetSlvdisabledwhilebusy Slave Disabled While Busy (Transmit, Receive). This bit indicates if a potential or active Slave operation has been aborted due to the setting bit 0 of the IC_ENABLE register from 1 to 0. This bit is set when the CPU writes a 0 to the IC_ENABLE register while: (a) DW_apb_i2c is receiving the address byte of the Slave-Transmitter operation from a remote master; OR, (b) address and data bytes of the Slave-Receiver operation from a remote master. When read as 1, DW_apb_i2c is deemed to have forced a NACK during any part of an I2C transfer, irrespective of whether the I2C address matches the slave address set in DW_apb_i2c (IC_SAR register) OR if the transfer is completed before IC_ENABLE is set to 0 but has not taken effect. Note: If the remote I2C master terminates the transfer with a STOP condition before the DW_apb_i2c has a chance to NACK a transfer, and IC_ENABLE[0] has been set to 0, then this bit will also be set to 1. When read as 0, DW_apb_i2c is deemed to have been disabled when there is master activity, or when the I2C bus is idle. Note: The CPU can safely read this bit when IC_EN (bit 0) is read as 0. Reset value: 0x0
func (r *RegisterIcenablestatusType) GetSlvdisabledwhilebusy() RegisterIcenablestatusFieldSlv_disabled_while_busyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenablestatusFieldSlvdisabledwhilebusyMask) != 0
}

type RegisterIcenablestatusFieldSlv_rx_data_lostEnumType bool

const (
	// RegisterIcenablestatusFieldSlvrxdatalostEnumInactive Slave RX Data is not lost
	RegisterIcenablestatusFieldSlvrxdatalostEnumInactive RegisterIcenablestatusFieldSlv_rx_data_lostEnumType = false

	// RegisterIcenablestatusFieldSlvrxdatalostEnumActive Slave RX Data is lost
	RegisterIcenablestatusFieldSlvrxdatalostEnumActive RegisterIcenablestatusFieldSlv_rx_data_lostEnumType = true

	RegisterIcenablestatusFieldSlvrxdatalostShift = 2
	RegisterIcenablestatusFieldSlvrxdatalostMask  = 0x4
)

// GetSlvrxdatalost Slave Received Data Lost. This bit indicates if a Slave-Receiver operation has been aborted with at least one data byte received from an I2C transfer due to the setting bit 0 of IC_ENABLE from 1 to 0. When read as 1, DW_apb_i2c is deemed to have been actively engaged in an aborted I2C transfer (with matching address) and the data phase of the I2C transfer has been entered, even though a data byte has been responded with a NACK. Note: If the remote I2C master terminates the transfer with a STOP condition before the DW_apb_i2c has a chance to NACK a transfer, and IC_ENABLE[0] has been set to 0, then this bit is also set to 1. When read as 0, DW_apb_i2c is deemed to have been disabled without being actively involved in the data phase of a Slave-Receiver transfer. Note: The CPU can safely read this bit when IC_EN (bit 0) is read as 0. Reset value: 0x0
func (r *RegisterIcenablestatusType) GetSlvrxdatalost() RegisterIcenablestatusFieldSlv_rx_data_lostEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcenablestatusFieldSlvrxdatalostMask) != 0
}

// RegisterIcfsspklenType I2C SS, FS or FM+ spike suppression limit This register is used to store the duration, measured in ic_clk cycles, of the longest spike that is filtered out by the spike suppression logic when the component is operating in SS, FS or FM+ modes. The relevant I2C requirement is tSP (table 4) as detailed in the I2C Bus Specification. This register must be programmed with a minimum value of 1.
type RegisterIcfsspklenType uint32

func (r *RegisterIcfsspklenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcfsspklenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcfsspklenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcfsspklenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcfsspklenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcfsspklenFieldIcfsspklenShift = 0
	RegisterIcfsspklenFieldIcfsspklenMask  = 0xff
)

// GetIcfsspklen This register must be set before any I2C bus transaction can take place to ensure stable operation. This register sets the duration, measured in ic_clk cycles, of the longest spike in the SCL or SDA lines that will be filtered out by the spike suppression logic. This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 1; hardware prevents values less than this being written, and if attempted results in 1 being set. or more information, refer to 'Spike Suppression'.
func (r *RegisterIcfsspklenType) GetIcfsspklen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcfsspklenFieldIcfsspklenMask) >> RegisterIcfsspklenFieldIcfsspklenShift)
}

// SetIcfsspklen This register must be set before any I2C bus transaction can take place to ensure stable operation. This register sets the duration, measured in ic_clk cycles, of the longest spike in the SCL or SDA lines that will be filtered out by the spike suppression logic. This register can be written only when the I2C interface is disabled which corresponds to the IC_ENABLE[0] register being set to 0. Writes at other times have no effect. The minimum valid value is 1; hardware prevents values less than this being written, and if attempted results in 1 being set. or more information, refer to 'Spike Suppression'.
func (r *RegisterIcfsspklenType) SetIcfsspklen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcfsspklenFieldIcfsspklenMask)|(uint32(value)<<RegisterIcfsspklenFieldIcfsspklenShift))
}

// RegisterIcclrrestartdetType Clear RESTART_DET Interrupt Register
type RegisterIcclrrestartdetType uint32

func (r *RegisterIcclrrestartdetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcclrrestartdetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcclrrestartdetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcclrrestartdetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcclrrestartdetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcclrrestartdetFieldClrrestartdetShift = 0
	RegisterIcclrrestartdetFieldClrrestartdetMask  = 0x1
)

// GetClrrestartdet Read this register to clear the RESTART_DET interrupt (bit 12) of IC_RAW_INTR_STAT register. Reset value: 0x0
func (r *RegisterIcclrrestartdetType) GetClrrestartdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcclrrestartdetFieldClrrestartdetMask) != 0
}

// RegisterIccompparam1Type Component Parameter Register 1 Note This register is not implemented and therefore reads as 0. If it was implemented it would be a constant read-only register that contains encoded information about the component's parameter settings. Fields shown below are the settings for those parameters
type RegisterIccompparam1Type uint32

func (r *RegisterIccompparam1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIccompparam1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIccompparam1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIccompparam1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIccompparam1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIccompparam1FieldApbdatawidthShift = 0
	RegisterIccompparam1FieldApbdatawidthMask  = 0x3
)

// GetApbdatawidth APB data bus width is 32 bits
func (r *RegisterIccompparam1Type) GetApbdatawidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldApbdatawidthMask) >> RegisterIccompparam1FieldApbdatawidthShift)
}

const (
	RegisterIccompparam1FieldMaxspeedmodeShift = 2
	RegisterIccompparam1FieldMaxspeedmodeMask  = 0xc
)

// GetMaxspeedmode MAX SPEED MODE = FAST MODE
func (r *RegisterIccompparam1Type) GetMaxspeedmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldMaxspeedmodeMask) >> RegisterIccompparam1FieldMaxspeedmodeShift)
}

const (
	RegisterIccompparam1FieldHccountvaluesShift = 4
	RegisterIccompparam1FieldHccountvaluesMask  = 0x10
)

// GetHccountvalues Programmable count values for each mode.
func (r *RegisterIccompparam1Type) GetHccountvalues() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldHccountvaluesMask) != 0
}

const (
	RegisterIccompparam1FieldIntrioShift = 5
	RegisterIccompparam1FieldIntrioMask  = 0x20
)

// GetIntrio COMBINED Interrupt outputs
func (r *RegisterIccompparam1Type) GetIntrio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldIntrioMask) != 0
}

const (
	RegisterIccompparam1FieldHasdmaShift = 6
	RegisterIccompparam1FieldHasdmaMask  = 0x40
)

// GetHasdma DMA handshaking signals are enabled
func (r *RegisterIccompparam1Type) GetHasdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldHasdmaMask) != 0
}

const (
	RegisterIccompparam1FieldAddencodedparamsShift = 7
	RegisterIccompparam1FieldAddencodedparamsMask  = 0x80
)

// GetAddencodedparams Encoded parameters not visible
func (r *RegisterIccompparam1Type) GetAddencodedparams() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldAddencodedparamsMask) != 0
}

const (
	RegisterIccompparam1FieldRxbufferdepthShift = 8
	RegisterIccompparam1FieldRxbufferdepthMask  = 0xff00
)

// GetRxbufferdepth RX Buffer Depth = 16
func (r *RegisterIccompparam1Type) GetRxbufferdepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldRxbufferdepthMask) >> RegisterIccompparam1FieldRxbufferdepthShift)
}

const (
	RegisterIccompparam1FieldTxbufferdepthShift = 16
	RegisterIccompparam1FieldTxbufferdepthMask  = 0xff0000
)

// GetTxbufferdepth TX Buffer Depth = 16
func (r *RegisterIccompparam1Type) GetTxbufferdepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIccompparam1FieldTxbufferdepthMask) >> RegisterIccompparam1FieldTxbufferdepthShift)
}

// RegisterIccompversionType I2C Component Version Register
type RegisterIccompversionType uint32

func (r *RegisterIccompversionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIccompversionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIccompversionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIccompversionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIccompversionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIccompversionFieldIccompversionShift = 0
	RegisterIccompversionFieldIccompversionMask  = 0xffffffff
)

func (r *RegisterIccompversionType) GetIccompversion() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIccompversionFieldIccompversionMask) >> RegisterIccompversionFieldIccompversionShift)
}

// RegisterIccomptypeType I2C Component Type Register
type RegisterIccomptypeType uint32

func (r *RegisterIccomptypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIccomptypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIccomptypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIccomptypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIccomptypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIccomptypeFieldIccomptypeShift = 0
	RegisterIccomptypeFieldIccomptypeMask  = 0xffffffff
)

// GetIccomptype Designware Component Type number = 0x44_57_01_40. This assigned unique hex value is constant and is derived from the two ASCII letters 'DW' followed by a 16-bit unsigned number.
func (r *RegisterIccomptypeType) GetIccomptype() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIccomptypeFieldIccomptypeMask) >> RegisterIccomptypeFieldIccomptypeShift)
}
