//go:build riscv && rv32 && rv32imc && esp32c3

package rmt

import (
	"unsafe"
	"volatile"
)

var (
	Rmt = (*_rmt)(unsafe.Pointer(uintptr(0x60016000)))
)

type _rmt struct {
	Chdata        [4]RegisterChdataType
	Chtxconf0     [2]RegisterChtxconf0Type
	Chrxconf0     [2]RegisterChrxconf0Type
	_             [8]byte
	Chtxstatus    [2]RegisterChtxstatusType
	Chrxstatus    [2]RegisterChrxstatusType
	Intraw        RegisterIntrawType
	Intst         RegisterIntstType
	Intena        RegisterIntenaType
	Intclr        RegisterIntclrType
	Chcarrierduty [2]RegisterChcarrierdutyType
	Chrxcarrierrm [2]RegisterChrxcarrierrmType
	Chtxlim       [2]RegisterChtxlimType
	Chrxlim       [2]RegisterChrxlimType
	Sysconf       RegisterSysconfType
	Txsim         RegisterTxsimType
	Refcntrst     RegisterRefcntrstType
	_             [88]byte
	Date          RegisterDateType
}

func (p *_rmt) Chrxconf1() *RegisterChrxconf1Type {
	return (*RegisterChrxconf1Type)(unsafe.Add(unsafe.Pointer(p), 0x1c))
}

// RegisterChdataType RMT_CH%sDATA_REG.
type RegisterChdataType uint32

func (r *RegisterChdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChdataFieldDataShift = 0
	RegisterChdataFieldDataMask  = 0xffffffff
)

// GetData Reserved.
func (r *RegisterChdataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdataFieldDataMask) >> RegisterChdataFieldDataShift)
}

// SetData Reserved.
func (r *RegisterChdataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChdataFieldDataMask)|(uint32(value)<<RegisterChdataFieldDataShift))
}

// RegisterChtxconf0Type RMT_CH%sCONF%s_REG.
type RegisterChtxconf0Type uint32

func (r *RegisterChtxconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChtxconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChtxconf0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChtxconf0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)&^mask)
}

func (r *RegisterChtxconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChtxconf0FieldTxstartShift = 0
	RegisterChtxconf0FieldTxstartMask  = 0x1
)

// SetTxstart reg_tx_start_ch0.
//
// SetTxstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetTxstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldTxstartMask)
}

const (
	RegisterChtxconf0FieldMemrdrstShift = 1
	RegisterChtxconf0FieldMemrdrstMask  = 0x2
)

// SetMemrdrst reg_mem_rd_rst_ch0.
//
// SetMemrdrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetMemrdrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldMemrdrstMask)
}

const (
	RegisterChtxconf0FieldApbmemrstShift = 2
	RegisterChtxconf0FieldApbmemrstMask  = 0x4
)

// SetApbmemrst reg_apb_mem_rst_ch0.
//
// SetApbmemrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetApbmemrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldApbmemrstMask)
}

const (
	RegisterChtxconf0FieldTxcontimodeShift = 3
	RegisterChtxconf0FieldTxcontimodeMask  = 0x8
)

// GetTxcontimode reg_tx_conti_mode_ch0.
func (r *RegisterChtxconf0Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldTxcontimodeMask) != 0
}

// SetTxcontimode reg_tx_conti_mode_ch0.
func (r *RegisterChtxconf0Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff70)|RegisterChtxconf0FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff70)&^RegisterChtxconf0FieldTxcontimodeMask)
	}
}

const (
	RegisterChtxconf0FieldMemtxwrapenShift = 4
	RegisterChtxconf0FieldMemtxwrapenMask  = 0x10
)

// GetMemtxwrapen reg_mem_tx_wrap_en_ch0.
func (r *RegisterChtxconf0Type) GetMemtxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldMemtxwrapenMask) != 0
}

// SetMemtxwrapen reg_mem_tx_wrap_en_ch0.
func (r *RegisterChtxconf0Type) SetMemtxwrapen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff68)|RegisterChtxconf0FieldMemtxwrapenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff68)&^RegisterChtxconf0FieldMemtxwrapenMask)
	}
}

const (
	RegisterChtxconf0FieldIdleoutlvShift = 5
	RegisterChtxconf0FieldIdleoutlvMask  = 0x20
)

// GetIdleoutlv reg_idle_out_lv_ch0.
func (r *RegisterChtxconf0Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldIdleoutlvMask) != 0
}

// SetIdleoutlv reg_idle_out_lv_ch0.
func (r *RegisterChtxconf0Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff58)|RegisterChtxconf0FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff58)&^RegisterChtxconf0FieldIdleoutlvMask)
	}
}

const (
	RegisterChtxconf0FieldIdleoutenShift = 6
	RegisterChtxconf0FieldIdleoutenMask  = 0x40
)

// GetIdleouten reg_idle_out_en_ch0.
func (r *RegisterChtxconf0Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldIdleoutenMask) != 0
}

// SetIdleouten reg_idle_out_en_ch0.
func (r *RegisterChtxconf0Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff38)|RegisterChtxconf0FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff38)&^RegisterChtxconf0FieldIdleoutenMask)
	}
}

const (
	RegisterChtxconf0FieldTxstopShift = 7
	RegisterChtxconf0FieldTxstopMask  = 0x80
)

// GetTxstop reg_tx_stop_ch0.
func (r *RegisterChtxconf0Type) GetTxstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldTxstopMask) != 0
}

// SetTxstop reg_tx_stop_ch0.
//
// SetTxstop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetTxstop() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldTxstopMask)
}

const (
	RegisterChtxconf0FieldDivcntShift = 8
	RegisterChtxconf0FieldDivcntMask  = 0xff00
)

// GetDivcnt reg_div_cnt_ch0.
func (r *RegisterChtxconf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldDivcntMask) >> RegisterChtxconf0FieldDivcntShift)
}

// SetDivcnt reg_div_cnt_ch0.
func (r *RegisterChtxconf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x770078)|(uint32(value)<<RegisterChtxconf0FieldDivcntShift))
}

const (
	RegisterChtxconf0FieldMemsizeShift = 16
	RegisterChtxconf0FieldMemsizeMask  = 0x70000
)

// GetMemsize reg_mem_size_ch0.
func (r *RegisterChtxconf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldMemsizeMask) >> RegisterChtxconf0FieldMemsizeShift)
}

// SetMemsize reg_mem_size_ch0.
func (r *RegisterChtxconf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x70ff78)|(uint32(value)<<RegisterChtxconf0FieldMemsizeShift))
}

const (
	RegisterChtxconf0FieldCarriereffenShift = 20
	RegisterChtxconf0FieldCarriereffenMask  = 0x100000
)

// GetCarriereffen reg_carrier_eff_en_ch0.
func (r *RegisterChtxconf0Type) GetCarriereffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarriereffenMask) != 0
}

// SetCarriereffen reg_carrier_eff_en_ch0.
func (r *RegisterChtxconf0Type) SetCarriereffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x67ff78)|RegisterChtxconf0FieldCarriereffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x67ff78)&^RegisterChtxconf0FieldCarriereffenMask)
	}
}

const (
	RegisterChtxconf0FieldCarrierenShift = 21
	RegisterChtxconf0FieldCarrierenMask  = 0x200000
)

// GetCarrieren reg_carrier_en_ch0.
func (r *RegisterChtxconf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarrierenMask) != 0
}

// SetCarrieren reg_carrier_en_ch0.
func (r *RegisterChtxconf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x57ff78)|RegisterChtxconf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x57ff78)&^RegisterChtxconf0FieldCarrierenMask)
	}
}

const (
	RegisterChtxconf0FieldCarrieroutlvShift = 22
	RegisterChtxconf0FieldCarrieroutlvMask  = 0x400000
)

// GetCarrieroutlv reg_carrier_out_lv_ch0.
func (r *RegisterChtxconf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv reg_carrier_out_lv_ch0.
func (r *RegisterChtxconf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff78)|RegisterChtxconf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x37ff78)&^RegisterChtxconf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterChtxconf0FieldAfiforstShift = 23
	RegisterChtxconf0FieldAfiforstMask  = 0x800000
)

// SetAfiforst reg_afifo_rst_ch0.
//
// SetAfiforst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetAfiforst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldAfiforstMask)
}

const (
	RegisterChtxconf0FieldConfupdateShift = 24
	RegisterChtxconf0FieldConfupdateMask  = 0x1000000
)

// SetConfupdate reg_reg_conf_update_ch0.
//
// SetConfupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetConfupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77ff78)|RegisterChtxconf0FieldConfupdateMask)
}

// RegisterChrxconf0Type RMT_CH2CONF0_REG.
type RegisterChrxconf0Type uint32

func (r *RegisterChrxconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChrxconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChrxconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChrxconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChrxconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChrxconf0FieldDivcntShift = 0
	RegisterChrxconf0FieldDivcntMask  = 0xff
)

// GetDivcnt reg_div_cnt_ch2.
func (r *RegisterChrxconf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldDivcntMask) >> RegisterChrxconf0FieldDivcntShift)
}

// SetDivcnt reg_div_cnt_ch2.
func (r *RegisterChrxconf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldDivcntMask)|(uint32(value)<<RegisterChrxconf0FieldDivcntShift))
}

const (
	RegisterChrxconf0FieldIdlethresShift = 8
	RegisterChrxconf0FieldIdlethresMask  = 0x7fff00
)

// GetIdlethres reg_idle_thres_ch2.
func (r *RegisterChrxconf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldIdlethresMask) >> RegisterChrxconf0FieldIdlethresShift)
}

// SetIdlethres reg_idle_thres_ch2.
func (r *RegisterChrxconf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldIdlethresMask)|(uint32(value)<<RegisterChrxconf0FieldIdlethresShift))
}

const (
	RegisterChrxconf0FieldMemsizeShift = 23
	RegisterChrxconf0FieldMemsizeMask  = 0x3800000
)

// GetMemsize reg_mem_size_ch2.
func (r *RegisterChrxconf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldMemsizeMask) >> RegisterChrxconf0FieldMemsizeShift)
}

// SetMemsize reg_mem_size_ch2.
func (r *RegisterChrxconf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldMemsizeMask)|(uint32(value)<<RegisterChrxconf0FieldMemsizeShift))
}

const (
	RegisterChrxconf0FieldCarrierenShift = 28
	RegisterChrxconf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren reg_carrier_en_ch2.
func (r *RegisterChrxconf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldCarrierenMask) != 0
}

// SetCarrieren reg_carrier_en_ch2.
func (r *RegisterChrxconf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChrxconf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldCarrierenMask)
	}
}

const (
	RegisterChrxconf0FieldCarrieroutlvShift = 29
	RegisterChrxconf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv reg_carrier_out_lv_ch2.
func (r *RegisterChrxconf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv reg_carrier_out_lv_ch2.
func (r *RegisterChrxconf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChrxconf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldCarrieroutlvMask)
	}
}

// RegisterChrxconf1Type RMT_CH2CONF1_REG.
type RegisterChrxconf1Type uint32

func (r *RegisterChrxconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChrxconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChrxconf1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChrxconf1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)&^mask)
}

func (r *RegisterChrxconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChrxconf1FieldRxenShift = 0
	RegisterChrxconf1FieldRxenMask  = 0x1
)

// GetRxen reg_rx_en_ch2.
func (r *RegisterChrxconf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxenMask) != 0
}

// SetRxen reg_rx_en_ch2.
func (r *RegisterChrxconf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff0)|RegisterChrxconf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff0)&^RegisterChrxconf1FieldRxenMask)
	}
}

const (
	RegisterChrxconf1FieldMemwrrstShift = 1
	RegisterChrxconf1FieldMemwrrstMask  = 0x2
)

// SetMemwrrst reg_mem_wr_rst_ch2.
//
// SetMemwrrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetMemwrrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldMemwrrstMask)
}

const (
	RegisterChrxconf1FieldApbmemrstShift = 2
	RegisterChrxconf1FieldApbmemrstMask  = 0x4
)

// SetApbmemrst reg_apb_mem_rst_ch2.
//
// SetApbmemrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetApbmemrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldApbmemrstMask)
}

const (
	RegisterChrxconf1FieldMemownerShift = 3
	RegisterChrxconf1FieldMemownerMask  = 0x8
)

// GetMemowner reg_mem_owner_ch2.
func (r *RegisterChrxconf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldMemownerMask) != 0
}

// SetMemowner reg_mem_owner_ch2.
//
// SetMemowner sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetMemowner() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldMemownerMask)
}

const (
	RegisterChrxconf1FieldRxfilterenShift = 4
	RegisterChrxconf1FieldRxfilterenMask  = 0x10
)

// GetRxfilteren reg_rx_filter_en_ch2.
func (r *RegisterChrxconf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxfilterenMask) != 0
}

// SetRxfilteren reg_rx_filter_en_ch2.
func (r *RegisterChrxconf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fe1)|RegisterChrxconf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fe1)&^RegisterChrxconf1FieldRxfilterenMask)
	}
}

const (
	RegisterChrxconf1FieldRxfilterthresShift = 5
	RegisterChrxconf1FieldRxfilterthresMask  = 0x1fe0
)

// GetRxfilterthres reg_rx_filter_thres_ch2.
func (r *RegisterChrxconf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxfilterthresMask) >> RegisterChrxconf1FieldRxfilterthresShift)
}

// SetRxfilterthres reg_rx_filter_thres_ch2.
func (r *RegisterChrxconf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2011)|(uint32(value)<<RegisterChrxconf1FieldRxfilterthresShift))
}

const (
	RegisterChrxconf1FieldMemrxwrapenShift = 13
	RegisterChrxconf1FieldMemrxwrapenMask  = 0x2000
)

// GetMemrxwrapen reg_mem_rx_wrap_en_ch2.
func (r *RegisterChrxconf1Type) GetMemrxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldMemrxwrapenMask) != 0
}

// SetMemrxwrapen reg_mem_rx_wrap_en_ch2.
func (r *RegisterChrxconf1Type) SetMemrxwrapen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff1)|RegisterChrxconf1FieldMemrxwrapenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff1)&^RegisterChrxconf1FieldMemrxwrapenMask)
	}
}

const (
	RegisterChrxconf1FieldAfiforstShift = 14
	RegisterChrxconf1FieldAfiforstMask  = 0x4000
)

// SetAfiforst reg_afifo_rst_ch2.
//
// SetAfiforst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetAfiforst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldAfiforstMask)
}

const (
	RegisterChrxconf1FieldConfupdateShift = 15
	RegisterChrxconf1FieldConfupdateMask  = 0x8000
)

// SetConfupdate reg_conf_update_ch2.
//
// SetConfupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetConfupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldConfupdateMask)
}

// RegisterChtxstatusType RMT_CH%sSTATUS_REG.
type RegisterChtxstatusType uint32

func (r *RegisterChtxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChtxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChtxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChtxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChtxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChtxstatusFieldMemraddrexShift = 0
	RegisterChtxstatusFieldMemraddrexMask  = 0x1ff
)

// GetMemraddrex reg_mem_raddr_ex_ch0.
func (r *RegisterChtxstatusType) GetMemraddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldMemraddrexMask) >> RegisterChtxstatusFieldMemraddrexShift)
}

const (
	RegisterChtxstatusFieldStateShift = 9
	RegisterChtxstatusFieldStateMask  = 0xe00
)

// GetState reg_state_ch0.
func (r *RegisterChtxstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldStateMask) >> RegisterChtxstatusFieldStateShift)
}

const (
	RegisterChtxstatusFieldApbmemwaddrShift = 12
	RegisterChtxstatusFieldApbmemwaddrMask  = 0x1ff000
)

// GetApbmemwaddr reg_apb_mem_waddr_ch0.
func (r *RegisterChtxstatusType) GetApbmemwaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemwaddrMask) >> RegisterChtxstatusFieldApbmemwaddrShift)
}

const (
	RegisterChtxstatusFieldApbmemrderrShift = 21
	RegisterChtxstatusFieldApbmemrderrMask  = 0x200000
)

// GetApbmemrderr reg_apb_mem_rd_err_ch0.
func (r *RegisterChtxstatusType) GetApbmemrderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemrderrMask) != 0
}

const (
	RegisterChtxstatusFieldMememptyShift = 22
	RegisterChtxstatusFieldMememptyMask  = 0x400000
)

// GetMemempty reg_mem_empty_ch0.
func (r *RegisterChtxstatusType) GetMemempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldMememptyMask) != 0
}

const (
	RegisterChtxstatusFieldApbmemwrerrShift = 23
	RegisterChtxstatusFieldApbmemwrerrMask  = 0x800000
)

// GetApbmemwrerr reg_apb_mem_wr_err_ch0.
func (r *RegisterChtxstatusType) GetApbmemwrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemwrerrMask) != 0
}

const (
	RegisterChtxstatusFieldApbmemraddrShift = 24
	RegisterChtxstatusFieldApbmemraddrMask  = 0xff000000
)

// GetApbmemraddr reg_apb_mem_raddr_ch0.
func (r *RegisterChtxstatusType) GetApbmemraddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemraddrMask) >> RegisterChtxstatusFieldApbmemraddrShift)
}

// RegisterChrxstatusType RMT_CH2STATUS_REG.
type RegisterChrxstatusType uint32

func (r *RegisterChrxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChrxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChrxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChrxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChrxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChrxstatusFieldMemwaddrexShift = 0
	RegisterChrxstatusFieldMemwaddrexMask  = 0x1ff
)

// GetMemwaddrex reg_mem_waddr_ex_ch2.
func (r *RegisterChrxstatusType) GetMemwaddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemwaddrexMask) >> RegisterChrxstatusFieldMemwaddrexShift)
}

const (
	RegisterChrxstatusFieldApbmemraddrShift = 12
	RegisterChrxstatusFieldApbmemraddrMask  = 0x1ff000
)

// GetApbmemraddr reg_apb_mem_raddr_ch2.
func (r *RegisterChrxstatusType) GetApbmemraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldApbmemraddrMask) >> RegisterChrxstatusFieldApbmemraddrShift)
}

const (
	RegisterChrxstatusFieldStateShift = 22
	RegisterChrxstatusFieldStateMask  = 0x1c00000
)

// GetState reg_state_ch2.
func (r *RegisterChrxstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldStateMask) >> RegisterChrxstatusFieldStateShift)
}

const (
	RegisterChrxstatusFieldMemownererrShift = 25
	RegisterChrxstatusFieldMemownererrMask  = 0x2000000
)

// GetMemownererr reg_mem_owner_err_ch2.
func (r *RegisterChrxstatusType) GetMemownererr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemownererrMask) != 0
}

const (
	RegisterChrxstatusFieldMemfullShift = 26
	RegisterChrxstatusFieldMemfullMask  = 0x4000000
)

// GetMemfull reg_mem_full_ch2.
func (r *RegisterChrxstatusType) GetMemfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemfullMask) != 0
}

const (
	RegisterChrxstatusFieldApbmemrderrShift = 27
	RegisterChrxstatusFieldApbmemrderrMask  = 0x8000000
)

// GetApbmemrderr reg_apb_mem_rd_err_ch2.
func (r *RegisterChrxstatusType) GetApbmemrderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldApbmemrderrMask) != 0
}

// RegisterIntrawType RMT_INT_RAW_REG.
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
	RegisterIntrawFieldChtxendShift = 0
	RegisterIntrawFieldChtxendMask  = 0x1
)

// GetChtxend reg_ch%s_tx_end_int_raw.
func (r *RegisterIntrawType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxendMask) != 0
}

// SetChtxend reg_ch%s_tx_end_int_raw.
func (r *RegisterIntrawType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxendMask)
	}
}

const (
	RegisterIntrawFieldChrxendShift = 2
	RegisterIntrawFieldChrxendMask  = 0x4
)

// GetChrxend reg_ch2_rx_end_int_raw.
func (r *RegisterIntrawType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxendMask) != 0
}

// SetChrxend reg_ch2_rx_end_int_raw.
func (r *RegisterIntrawType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxendMask)
	}
}

const (
	RegisterIntrawFieldChtxerrShift = 4
	RegisterIntrawFieldChtxerrMask  = 0x10
)

// GetChtxerr reg_ch%s_err_int_raw.
func (r *RegisterIntrawType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxerrMask) != 0
}

// SetChtxerr reg_ch%s_err_int_raw.
func (r *RegisterIntrawType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxerrMask)
	}
}

const (
	RegisterIntrawFieldChrxerrShift = 6
	RegisterIntrawFieldChrxerrMask  = 0x40
)

// GetChrxerr reg_ch2_err_int_raw.
func (r *RegisterIntrawType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxerrMask) != 0
}

// SetChrxerr reg_ch2_err_int_raw.
func (r *RegisterIntrawType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxerrMask)
	}
}

const (
	RegisterIntrawFieldChtxthreventShift = 8
	RegisterIntrawFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent reg_ch%s_tx_thr_event_int_raw.
func (r *RegisterIntrawType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxthreventMask) != 0
}

// SetChtxthrevent reg_ch%s_tx_thr_event_int_raw.
func (r *RegisterIntrawType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxthreventMask)
	}
}

const (
	RegisterIntrawFieldChrxthreventShift = 10
	RegisterIntrawFieldChrxthreventMask  = 0x400
)

// GetChrxthrevent reg_ch2_rx_thr_event_int_raw.
func (r *RegisterIntrawType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxthreventMask) != 0
}

// SetChrxthrevent reg_ch2_rx_thr_event_int_raw.
func (r *RegisterIntrawType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxthreventMask)
	}
}

const (
	RegisterIntrawFieldChtxloopShift = 12
	RegisterIntrawFieldChtxloopMask  = 0x1000
)

// GetChtxloop reg_ch%s_tx_loop_int_raw.
func (r *RegisterIntrawType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxloopMask) != 0
}

// SetChtxloop reg_ch%s_tx_loop_int_raw.
func (r *RegisterIntrawType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxloopMask)
	}
}

// RegisterIntstType RMT_INT_ST_REG.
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
	RegisterIntstFieldChtxendShift = 0
	RegisterIntstFieldChtxendMask  = 0x1
)

// GetChtxend reg_ch%s_tx_end_int_st.
func (r *RegisterIntstType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxendMask) != 0
}

const (
	RegisterIntstFieldChrxendShift = 2
	RegisterIntstFieldChrxendMask  = 0x4
)

// GetChrxend reg_ch2_rx_end_int_st.
func (r *RegisterIntstType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxendMask) != 0
}

const (
	RegisterIntstFieldChtxerrShift = 4
	RegisterIntstFieldChtxerrMask  = 0x10
)

// GetChtxerr reg_ch%s_err_int_st.
func (r *RegisterIntstType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxerrMask) != 0
}

const (
	RegisterIntstFieldChrxerrShift = 6
	RegisterIntstFieldChrxerrMask  = 0x40
)

// GetChrxerr reg_ch2_err_int_st.
func (r *RegisterIntstType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxerrMask) != 0
}

const (
	RegisterIntstFieldChtxthreventShift = 8
	RegisterIntstFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent reg_ch%s_tx_thr_event_int_st.
func (r *RegisterIntstType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxthreventMask) != 0
}

const (
	RegisterIntstFieldChrxthreventShift = 10
	RegisterIntstFieldChrxthreventMask  = 0x400
)

// GetChrxthrevent reg_ch2_rx_thr_event_int_st.
func (r *RegisterIntstType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxthreventMask) != 0
}

const (
	RegisterIntstFieldChtxloopShift = 12
	RegisterIntstFieldChtxloopMask  = 0x1000
)

// GetChtxloop reg_ch%s_tx_loop_int_st.
func (r *RegisterIntstType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxloopMask) != 0
}

// RegisterIntenaType RMT_INT_ENA_REG.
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
	RegisterIntenaFieldChtxendShift = 0
	RegisterIntenaFieldChtxendMask  = 0x1
)

// GetChtxend reg_ch%s_tx_end_int_ena.
func (r *RegisterIntenaType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxendMask) != 0
}

// SetChtxend reg_ch%s_tx_end_int_ena.
func (r *RegisterIntenaType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxendMask)
	}
}

const (
	RegisterIntenaFieldChrxendShift = 2
	RegisterIntenaFieldChrxendMask  = 0x4
)

// GetChrxend reg_ch2_rx_end_int_ena.
func (r *RegisterIntenaType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxendMask) != 0
}

// SetChrxend reg_ch2_rx_end_int_ena.
func (r *RegisterIntenaType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxendMask)
	}
}

const (
	RegisterIntenaFieldChtxerrShift = 4
	RegisterIntenaFieldChtxerrMask  = 0x10
)

// GetChtxerr reg_ch%s_err_int_ena.
func (r *RegisterIntenaType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxerrMask) != 0
}

// SetChtxerr reg_ch%s_err_int_ena.
func (r *RegisterIntenaType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxerrMask)
	}
}

const (
	RegisterIntenaFieldChrxerrShift = 6
	RegisterIntenaFieldChrxerrMask  = 0x40
)

// GetChrxerr reg_ch2_err_int_ena.
func (r *RegisterIntenaType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxerrMask) != 0
}

// SetChrxerr reg_ch2_err_int_ena.
func (r *RegisterIntenaType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxerrMask)
	}
}

const (
	RegisterIntenaFieldChtxthreventShift = 8
	RegisterIntenaFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent reg_ch%s_tx_thr_event_int_ena.
func (r *RegisterIntenaType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxthreventMask) != 0
}

// SetChtxthrevent reg_ch%s_tx_thr_event_int_ena.
func (r *RegisterIntenaType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxthreventMask)
	}
}

const (
	RegisterIntenaFieldChrxthreventShift = 10
	RegisterIntenaFieldChrxthreventMask  = 0x400
)

// GetChrxthrevent reg_ch2_rx_thr_event_int_ena.
func (r *RegisterIntenaType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxthreventMask) != 0
}

// SetChrxthrevent reg_ch2_rx_thr_event_int_ena.
func (r *RegisterIntenaType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxthreventMask)
	}
}

const (
	RegisterIntenaFieldChtxloopShift = 12
	RegisterIntenaFieldChtxloopMask  = 0x1000
)

// GetChtxloop reg_ch%s_tx_loop_int_ena.
func (r *RegisterIntenaType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxloopMask) != 0
}

// SetChtxloop reg_ch%s_tx_loop_int_ena.
func (r *RegisterIntenaType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxloopMask)
	}
}

// RegisterIntclrType RMT_INT_CLR_REG.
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
	RegisterIntclrFieldChtxendShift = 0
	RegisterIntclrFieldChtxendMask  = 0x1
)

// SetChtxend reg_ch%s_tx_end_int_clr.
func (r *RegisterIntclrType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxendMask)
	}
}

const (
	RegisterIntclrFieldChrxendShift = 2
	RegisterIntclrFieldChrxendMask  = 0x4
)

// SetChrxend reg_ch2_rx_end_int_clr.
func (r *RegisterIntclrType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxendMask)
	}
}

const (
	RegisterIntclrFieldChtxerrShift = 4
	RegisterIntclrFieldChtxerrMask  = 0x10
)

// SetChtxerr reg_ch%s_err_int_clr.
func (r *RegisterIntclrType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxerrMask)
	}
}

const (
	RegisterIntclrFieldChrxerrShift = 6
	RegisterIntclrFieldChrxerrMask  = 0x40
)

// SetChrxerr reg_ch2_err_int_clr.
func (r *RegisterIntclrType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxerrMask)
	}
}

const (
	RegisterIntclrFieldChtxthreventShift = 8
	RegisterIntclrFieldChtxthreventMask  = 0x100
)

// SetChtxthrevent reg_ch%s_tx_thr_event_int_clr.
func (r *RegisterIntclrType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxthreventMask)
	}
}

const (
	RegisterIntclrFieldChrxthreventShift = 10
	RegisterIntclrFieldChrxthreventMask  = 0x400
)

// SetChrxthrevent reg_ch2_rx_thr_event_int_clr.
func (r *RegisterIntclrType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxthreventMask)
	}
}

const (
	RegisterIntclrFieldChtxloopShift = 12
	RegisterIntclrFieldChtxloopMask  = 0x1000
)

// SetChtxloop reg_ch%s_tx_loop_int_clr.
func (r *RegisterIntclrType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxloopMask)
	}
}

// RegisterChcarrierdutyType RMT_CH%sCARRIER_DUTY_REG.
type RegisterChcarrierdutyType uint32

func (r *RegisterChcarrierdutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChcarrierdutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChcarrierdutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChcarrierdutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChcarrierdutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChcarrierdutyFieldCarrierlowShift = 0
	RegisterChcarrierdutyFieldCarrierlowMask  = 0xffff
)

// GetCarrierlow reg_carrier_low_ch0.
func (r *RegisterChcarrierdutyType) GetCarrierlow() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierlowMask) >> RegisterChcarrierdutyFieldCarrierlowShift)
}

// SetCarrierlow reg_carrier_low_ch0.
func (r *RegisterChcarrierdutyType) SetCarrierlow(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierlowMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierlowShift))
}

const (
	RegisterChcarrierdutyFieldCarrierhighShift = 16
	RegisterChcarrierdutyFieldCarrierhighMask  = 0xffff0000
)

// GetCarrierhigh reg_carrier_high_ch0.
func (r *RegisterChcarrierdutyType) GetCarrierhigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierhighMask) >> RegisterChcarrierdutyFieldCarrierhighShift)
}

// SetCarrierhigh reg_carrier_high_ch0.
func (r *RegisterChcarrierdutyType) SetCarrierhigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierhighMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierhighShift))
}

// RegisterChrxcarrierrmType RMT_CH2_RX_CARRIER_RM_REG.
type RegisterChrxcarrierrmType uint32

func (r *RegisterChrxcarrierrmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChrxcarrierrmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChrxcarrierrmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChrxcarrierrmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChrxcarrierrmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChrxcarrierrmFieldCarrierlowthresShift = 0
	RegisterChrxcarrierrmFieldCarrierlowthresMask  = 0xffff
)

// GetCarrierlowthres reg_carrier_low_thres_ch2.
func (r *RegisterChrxcarrierrmType) GetCarrierlowthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxcarrierrmFieldCarrierlowthresMask) >> RegisterChrxcarrierrmFieldCarrierlowthresShift)
}

// SetCarrierlowthres reg_carrier_low_thres_ch2.
func (r *RegisterChrxcarrierrmType) SetCarrierlowthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxcarrierrmFieldCarrierlowthresMask)|(uint32(value)<<RegisterChrxcarrierrmFieldCarrierlowthresShift))
}

const (
	RegisterChrxcarrierrmFieldCarrierhighthresShift = 16
	RegisterChrxcarrierrmFieldCarrierhighthresMask  = 0xffff0000
)

// GetCarrierhighthres reg_carrier_high_thres_ch2.
func (r *RegisterChrxcarrierrmType) GetCarrierhighthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxcarrierrmFieldCarrierhighthresMask) >> RegisterChrxcarrierrmFieldCarrierhighthresShift)
}

// SetCarrierhighthres reg_carrier_high_thres_ch2.
func (r *RegisterChrxcarrierrmType) SetCarrierhighthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxcarrierrmFieldCarrierhighthresMask)|(uint32(value)<<RegisterChrxcarrierrmFieldCarrierhighthresShift))
}

// RegisterChtxlimType RMT_CH%s_TX_LIM_REG.
type RegisterChtxlimType uint32

func (r *RegisterChtxlimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChtxlimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChtxlimType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChtxlimType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)&^mask)
}

func (r *RegisterChtxlimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChtxlimFieldTxlimShift = 0
	RegisterChtxlimFieldTxlimMask  = 0x1ff
)

// GetTxlim reg_rmt_tx_lim_ch0.
func (r *RegisterChtxlimType) GetTxlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxlimMask) >> RegisterChtxlimFieldTxlimShift)
}

// SetTxlim reg_rmt_tx_lim_ch0.
func (r *RegisterChtxlimType) SetTxlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffe00)|(uint32(value)<<RegisterChtxlimFieldTxlimShift))
}

const (
	RegisterChtxlimFieldTxloopnumShift = 9
	RegisterChtxlimFieldTxloopnumMask  = 0x7fe00
)

// GetTxloopnum reg_rmt_tx_loop_num_ch0.
func (r *RegisterChtxlimType) GetTxloopnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxloopnumMask) >> RegisterChtxlimFieldTxloopnumShift)
}

// SetTxloopnum reg_rmt_tx_loop_num_ch0.
func (r *RegisterChtxlimType) SetTxloopnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x801ff)|(uint32(value)<<RegisterChtxlimFieldTxloopnumShift))
}

const (
	RegisterChtxlimFieldTxloopcntenShift = 19
	RegisterChtxlimFieldTxloopcntenMask  = 0x80000
)

// GetTxloopcnten reg_rmt_tx_loop_cnt_en_ch0.
func (r *RegisterChtxlimType) GetTxloopcnten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxloopcntenMask) != 0
}

// SetTxloopcnten reg_rmt_tx_loop_cnt_en_ch0.
func (r *RegisterChtxlimType) SetTxloopcnten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffff)|RegisterChtxlimFieldTxloopcntenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffff)&^RegisterChtxlimFieldTxloopcntenMask)
	}
}

const (
	RegisterChtxlimFieldLoopcountresetShift = 20
	RegisterChtxlimFieldLoopcountresetMask  = 0x100000
)

// SetLoopcountreset reg_loop_count_reset_ch0.
//
// SetLoopcountreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxlimType) SetLoopcountreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterChtxlimFieldLoopcountresetMask)
}

// RegisterChrxlimType RMT_CH2_RX_LIM_REG.
type RegisterChrxlimType uint32

func (r *RegisterChrxlimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChrxlimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChrxlimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChrxlimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChrxlimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChrxlimFieldRxlimShift = 0
	RegisterChrxlimFieldRxlimMask  = 0x1ff
)

// GetRxlim reg_rmt_rx_lim_ch2.
func (r *RegisterChrxlimType) GetRxlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxlimFieldRxlimMask) >> RegisterChrxlimFieldRxlimShift)
}

// SetRxlim reg_rmt_rx_lim_ch2.
func (r *RegisterChrxlimType) SetRxlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxlimFieldRxlimMask)|(uint32(value)<<RegisterChrxlimFieldRxlimShift))
}

// RegisterSysconfType RMT_SYS_CONF_REG.
type RegisterSysconfType uint32

func (r *RegisterSysconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysconfFieldApbfifomaskShift = 0
	RegisterSysconfFieldApbfifomaskMask  = 0x1
)

// GetApbfifomask reg_apb_fifo_mask.
func (r *RegisterSysconfType) GetApbfifomask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldApbfifomaskMask) != 0
}

// SetApbfifomask reg_apb_fifo_mask.
func (r *RegisterSysconfType) SetApbfifomask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldApbfifomaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldApbfifomaskMask)
	}
}

const (
	RegisterSysconfFieldMemclkforceonShift = 1
	RegisterSysconfFieldMemclkforceonMask  = 0x2
)

// GetMemclkforceon reg_mem_clk_force_on.
func (r *RegisterSysconfType) GetMemclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemclkforceonMask) != 0
}

// SetMemclkforceon reg_mem_clk_force_on.
func (r *RegisterSysconfType) SetMemclkforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldMemclkforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldMemclkforceonMask)
	}
}

const (
	RegisterSysconfFieldMemforcepdShift = 2
	RegisterSysconfFieldMemforcepdMask  = 0x4
)

// GetMemforcepd reg_rmt_mem_force_pd.
func (r *RegisterSysconfType) GetMemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemforcepdMask) != 0
}

// SetMemforcepd reg_rmt_mem_force_pd.
func (r *RegisterSysconfType) SetMemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldMemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldMemforcepdMask)
	}
}

const (
	RegisterSysconfFieldMemforcepuShift = 3
	RegisterSysconfFieldMemforcepuMask  = 0x8
)

// GetMemforcepu reg_rmt_mem_force_pu.
func (r *RegisterSysconfType) GetMemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemforcepuMask) != 0
}

// SetMemforcepu reg_rmt_mem_force_pu.
func (r *RegisterSysconfType) SetMemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldMemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldMemforcepuMask)
	}
}

const (
	RegisterSysconfFieldSclkdivnumShift = 4
	RegisterSysconfFieldSclkdivnumMask  = 0xff0
)

// GetSclkdivnum reg_rmt_sclk_div_num.
func (r *RegisterSysconfType) GetSclkdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivnumMask) >> RegisterSysconfFieldSclkdivnumShift)
}

// SetSclkdivnum reg_rmt_sclk_div_num.
func (r *RegisterSysconfType) SetSclkdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivnumMask)|(uint32(value)<<RegisterSysconfFieldSclkdivnumShift))
}

const (
	RegisterSysconfFieldSclkdivaShift = 12
	RegisterSysconfFieldSclkdivaMask  = 0x3f000
)

// GetSclkdiva reg_rmt_sclk_div_a.
func (r *RegisterSysconfType) GetSclkdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivaMask) >> RegisterSysconfFieldSclkdivaShift)
}

// SetSclkdiva reg_rmt_sclk_div_a.
func (r *RegisterSysconfType) SetSclkdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivaMask)|(uint32(value)<<RegisterSysconfFieldSclkdivaShift))
}

const (
	RegisterSysconfFieldSclkdivbShift = 18
	RegisterSysconfFieldSclkdivbMask  = 0xfc0000
)

// GetSclkdivb reg_rmt_sclk_div_b.
func (r *RegisterSysconfType) GetSclkdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivbMask) >> RegisterSysconfFieldSclkdivbShift)
}

// SetSclkdivb reg_rmt_sclk_div_b.
func (r *RegisterSysconfType) SetSclkdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivbMask)|(uint32(value)<<RegisterSysconfFieldSclkdivbShift))
}

const (
	RegisterSysconfFieldSclkselShift = 24
	RegisterSysconfFieldSclkselMask  = 0x3000000
)

// GetSclksel reg_rmt_sclk_sel.
func (r *RegisterSysconfType) GetSclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkselMask) >> RegisterSysconfFieldSclkselShift)
}

// SetSclksel reg_rmt_sclk_sel.
func (r *RegisterSysconfType) SetSclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkselMask)|(uint32(value)<<RegisterSysconfFieldSclkselShift))
}

const (
	RegisterSysconfFieldSclkactiveShift = 26
	RegisterSysconfFieldSclkactiveMask  = 0x4000000
)

// GetSclkactive reg_rmt_sclk_active.
func (r *RegisterSysconfType) GetSclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkactiveMask) != 0
}

// SetSclkactive reg_rmt_sclk_active.
func (r *RegisterSysconfType) SetSclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldSclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkactiveMask)
	}
}

const (
	RegisterSysconfFieldClkenShift = 31
	RegisterSysconfFieldClkenMask  = 0x80000000
)

// GetClken reg_clk_en.
func (r *RegisterSysconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldClkenMask) != 0
}

// SetClken reg_clk_en.
func (r *RegisterSysconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldClkenMask)
	}
}

// RegisterTxsimType RMT_TX_SIM_REG.
type RegisterTxsimType uint32

func (r *RegisterTxsimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxsimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxsimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxsimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxsimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxsimFieldTxsimch0Shift = 0
	RegisterTxsimFieldTxsimch0Mask  = 0x1
)

// GetTxsimch0 reg_rmt_tx_sim_ch0.
func (r *RegisterTxsimType) GetTxsimch0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldTxsimch0Mask) != 0
}

// SetTxsimch0 reg_rmt_tx_sim_ch0.
func (r *RegisterTxsimType) SetTxsimch0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldTxsimch0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldTxsimch0Mask)
	}
}

const (
	RegisterTxsimFieldTxsimch1Shift = 1
	RegisterTxsimFieldTxsimch1Mask  = 0x2
)

// GetTxsimch1 reg_rmt_tx_sim_ch1.
func (r *RegisterTxsimType) GetTxsimch1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldTxsimch1Mask) != 0
}

// SetTxsimch1 reg_rmt_tx_sim_ch1.
func (r *RegisterTxsimType) SetTxsimch1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldTxsimch1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldTxsimch1Mask)
	}
}

const (
	RegisterTxsimFieldTxsimenShift = 2
	RegisterTxsimFieldTxsimenMask  = 0x4
)

// GetTxsimen reg_rmt_tx_sim_en.
func (r *RegisterTxsimType) GetTxsimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldTxsimenMask) != 0
}

// SetTxsimen reg_rmt_tx_sim_en.
func (r *RegisterTxsimType) SetTxsimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldTxsimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldTxsimenMask)
	}
}

// RegisterRefcntrstType RMT_REF_CNT_RST_REG.
type RegisterRefcntrstType uint32

func (r *RegisterRefcntrstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRefcntrstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterRefcntrstType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterRefcntrstType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterRefcntrstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRefcntrstFieldCh0Shift = 0
	RegisterRefcntrstFieldCh0Mask  = 0x1
)

// SetCh0 reg_ref_cnt_rst_ch0.
//
// SetCh0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRefcntrstType) SetCh0() {
	volatile.StoreUint32((*uint32)(r), RegisterRefcntrstFieldCh0Mask)
}

const (
	RegisterRefcntrstFieldCh1Shift = 1
	RegisterRefcntrstFieldCh1Mask  = 0x2
)

// SetCh1 reg_ref_cnt_rst_ch1.
//
// SetCh1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRefcntrstType) SetCh1() {
	volatile.StoreUint32((*uint32)(r), RegisterRefcntrstFieldCh1Mask)
}

const (
	RegisterRefcntrstFieldCh2Shift = 2
	RegisterRefcntrstFieldCh2Mask  = 0x4
)

// SetCh2 reg_ref_cnt_rst_ch2.
//
// SetCh2 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRefcntrstType) SetCh2() {
	volatile.StoreUint32((*uint32)(r), RegisterRefcntrstFieldCh2Mask)
}

const (
	RegisterRefcntrstFieldCh3Shift = 3
	RegisterRefcntrstFieldCh3Mask  = 0x8
)

// SetCh3 reg_ref_cnt_rst_ch3.
//
// SetCh3 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRefcntrstType) SetCh3() {
	volatile.StoreUint32((*uint32)(r), RegisterRefcntrstFieldCh3Mask)
}

// RegisterDateType RMT_DATE_REG.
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

// GetDate reg_rmt_date.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate reg_rmt_date.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
