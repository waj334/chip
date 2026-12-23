//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package rmt

import (
	"unsafe"
	"volatile"
)

var (
	Rmt = (*_rmt)(unsafe.Pointer(uintptr(0x3ff56000)))
)

type _rmt struct {
	Chdata        [8]RegisterChdataType
	Ch0conf0      RegisterCh0conf0Type
	Ch0conf1      RegisterCh0conf1Type
	Ch1conf0      RegisterCh1conf0Type
	Ch1conf1      RegisterCh1conf1Type
	Ch2conf0      RegisterCh2conf0Type
	Ch2conf1      RegisterCh2conf1Type
	Ch3conf0      RegisterCh3conf0Type
	Ch3conf1      RegisterCh3conf1Type
	Ch4conf0      RegisterCh4conf0Type
	Ch4conf1      RegisterCh4conf1Type
	Ch5conf0      RegisterCh5conf0Type
	Ch5conf1      RegisterCh5conf1Type
	Ch6conf0      RegisterCh6conf0Type
	Ch6conf1      RegisterCh6conf1Type
	Ch7conf0      RegisterCh7conf0Type
	Ch7conf1      RegisterCh7conf1Type
	Chstatus      [8]RegisterChstatusType
	Chaddr        [8]RegisterChaddrType
	Intraw        RegisterIntrawType
	Intst         RegisterIntstType
	Intena        RegisterIntenaType
	Intclr        RegisterIntclrType
	Chcarrierduty [8]RegisterChcarrierdutyType
	Chtxlim       [8]RegisterChtxlimType
	Apbconf       RegisterApbconfType
	_             [8]byte
	Date          RegisterDateType
}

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

type RegisterCh0conf0Type uint32

func (r *RegisterCh0conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0conf0FieldDivcntShift = 0
	RegisterCh0conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh0conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldDivcntMask) >> RegisterCh0conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh0conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldDivcntMask)|(uint32(value)<<RegisterCh0conf0FieldDivcntShift))
}

const (
	RegisterCh0conf0FieldIdlethresShift = 8
	RegisterCh0conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh0conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldIdlethresMask) >> RegisterCh0conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh0conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh0conf0FieldIdlethresShift))
}

const (
	RegisterCh0conf0FieldMemsizeShift = 24
	RegisterCh0conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh0conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldMemsizeMask) >> RegisterCh0conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh0conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh0conf0FieldMemsizeShift))
}

const (
	RegisterCh0conf0FieldCarrierenShift = 28
	RegisterCh0conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh0conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh0conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh0conf0FieldCarrieroutlvShift = 29
	RegisterCh0conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh0conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh0conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh0conf0FieldMempdShift = 30
	RegisterCh0conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh0conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh0conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldMempdMask)
	}
}

const (
	RegisterCh0conf0FieldClkenShift = 31
	RegisterCh0conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh0conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh0conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf0FieldClkenMask)
	}
}

type RegisterCh0conf1Type uint32

func (r *RegisterCh0conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0conf1FieldTxstartShift = 0
	RegisterCh0conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh0conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh0conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldTxstartMask)
	}
}

const (
	RegisterCh0conf1FieldRxenShift = 1
	RegisterCh0conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh0conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh0conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldRxenMask)
	}
}

const (
	RegisterCh0conf1FieldMemwrrstShift = 2
	RegisterCh0conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh0conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh0conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh0conf1FieldMemrdrstShift = 3
	RegisterCh0conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh0conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh0conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh0conf1FieldApbmemrstShift = 4
	RegisterCh0conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh0conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh0conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh0conf1FieldMemownerShift = 5
	RegisterCh0conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh0conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh0conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldMemownerMask)
	}
}

const (
	RegisterCh0conf1FieldTxcontimodeShift = 6
	RegisterCh0conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh0conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh0conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh0conf1FieldRxfilterenShift = 7
	RegisterCh0conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh0conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh0conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh0conf1FieldRxfilterthresShift = 8
	RegisterCh0conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh0conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldRxfilterthresMask) >> RegisterCh0conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh0conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh0conf1FieldRxfilterthresShift))
}

const (
	RegisterCh0conf1FieldRefcntrstShift = 16
	RegisterCh0conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh0conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh0conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh0conf1FieldRefalwaysonShift = 17
	RegisterCh0conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh0conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh0conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh0conf1FieldIdleoutlvShift = 18
	RegisterCh0conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh0conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh0conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh0conf1FieldIdleoutenShift = 19
	RegisterCh0conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh0conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh0conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0conf1FieldIdleoutenMask)
	}
}

type RegisterCh1conf0Type uint32

func (r *RegisterCh1conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1conf0FieldDivcntShift = 0
	RegisterCh1conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh1conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldDivcntMask) >> RegisterCh1conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh1conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldDivcntMask)|(uint32(value)<<RegisterCh1conf0FieldDivcntShift))
}

const (
	RegisterCh1conf0FieldIdlethresShift = 8
	RegisterCh1conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh1conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldIdlethresMask) >> RegisterCh1conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh1conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh1conf0FieldIdlethresShift))
}

const (
	RegisterCh1conf0FieldMemsizeShift = 24
	RegisterCh1conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh1conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldMemsizeMask) >> RegisterCh1conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh1conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh1conf0FieldMemsizeShift))
}

const (
	RegisterCh1conf0FieldCarrierenShift = 28
	RegisterCh1conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh1conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh1conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh1conf0FieldCarrieroutlvShift = 29
	RegisterCh1conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh1conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh1conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh1conf0FieldMempdShift = 30
	RegisterCh1conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh1conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh1conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldMempdMask)
	}
}

const (
	RegisterCh1conf0FieldClkenShift = 31
	RegisterCh1conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh1conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh1conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf0FieldClkenMask)
	}
}

type RegisterCh1conf1Type uint32

func (r *RegisterCh1conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1conf1FieldTxstartShift = 0
	RegisterCh1conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh1conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh1conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldTxstartMask)
	}
}

const (
	RegisterCh1conf1FieldRxenShift = 1
	RegisterCh1conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh1conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh1conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldRxenMask)
	}
}

const (
	RegisterCh1conf1FieldMemwrrstShift = 2
	RegisterCh1conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh1conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh1conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh1conf1FieldMemrdrstShift = 3
	RegisterCh1conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh1conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh1conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh1conf1FieldApbmemrstShift = 4
	RegisterCh1conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh1conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh1conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh1conf1FieldMemownerShift = 5
	RegisterCh1conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh1conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh1conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldMemownerMask)
	}
}

const (
	RegisterCh1conf1FieldTxcontimodeShift = 6
	RegisterCh1conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh1conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh1conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh1conf1FieldRxfilterenShift = 7
	RegisterCh1conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh1conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh1conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh1conf1FieldRxfilterthresShift = 8
	RegisterCh1conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh1conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldRxfilterthresMask) >> RegisterCh1conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh1conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh1conf1FieldRxfilterthresShift))
}

const (
	RegisterCh1conf1FieldRefcntrstShift = 16
	RegisterCh1conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh1conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh1conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh1conf1FieldRefalwaysonShift = 17
	RegisterCh1conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh1conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh1conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh1conf1FieldIdleoutlvShift = 18
	RegisterCh1conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh1conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh1conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh1conf1FieldIdleoutenShift = 19
	RegisterCh1conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh1conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh1conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1conf1FieldIdleoutenMask)
	}
}

type RegisterCh2conf0Type uint32

func (r *RegisterCh2conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2conf0FieldDivcntShift = 0
	RegisterCh2conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh2conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldDivcntMask) >> RegisterCh2conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh2conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldDivcntMask)|(uint32(value)<<RegisterCh2conf0FieldDivcntShift))
}

const (
	RegisterCh2conf0FieldIdlethresShift = 8
	RegisterCh2conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh2conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldIdlethresMask) >> RegisterCh2conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh2conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh2conf0FieldIdlethresShift))
}

const (
	RegisterCh2conf0FieldMemsizeShift = 24
	RegisterCh2conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh2conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldMemsizeMask) >> RegisterCh2conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh2conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh2conf0FieldMemsizeShift))
}

const (
	RegisterCh2conf0FieldCarrierenShift = 28
	RegisterCh2conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh2conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh2conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh2conf0FieldCarrieroutlvShift = 29
	RegisterCh2conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh2conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh2conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh2conf0FieldMempdShift = 30
	RegisterCh2conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh2conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh2conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldMempdMask)
	}
}

const (
	RegisterCh2conf0FieldClkenShift = 31
	RegisterCh2conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh2conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh2conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf0FieldClkenMask)
	}
}

type RegisterCh2conf1Type uint32

func (r *RegisterCh2conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2conf1FieldTxstartShift = 0
	RegisterCh2conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh2conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh2conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldTxstartMask)
	}
}

const (
	RegisterCh2conf1FieldRxenShift = 1
	RegisterCh2conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh2conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh2conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldRxenMask)
	}
}

const (
	RegisterCh2conf1FieldMemwrrstShift = 2
	RegisterCh2conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh2conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh2conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh2conf1FieldMemrdrstShift = 3
	RegisterCh2conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh2conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh2conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh2conf1FieldApbmemrstShift = 4
	RegisterCh2conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh2conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh2conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh2conf1FieldMemownerShift = 5
	RegisterCh2conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh2conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh2conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldMemownerMask)
	}
}

const (
	RegisterCh2conf1FieldTxcontimodeShift = 6
	RegisterCh2conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh2conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh2conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh2conf1FieldRxfilterenShift = 7
	RegisterCh2conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh2conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh2conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh2conf1FieldRxfilterthresShift = 8
	RegisterCh2conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh2conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldRxfilterthresMask) >> RegisterCh2conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh2conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh2conf1FieldRxfilterthresShift))
}

const (
	RegisterCh2conf1FieldRefcntrstShift = 16
	RegisterCh2conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh2conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh2conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh2conf1FieldRefalwaysonShift = 17
	RegisterCh2conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh2conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh2conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh2conf1FieldIdleoutlvShift = 18
	RegisterCh2conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh2conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh2conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh2conf1FieldIdleoutenShift = 19
	RegisterCh2conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh2conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh2conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2conf1FieldIdleoutenMask)
	}
}

type RegisterCh3conf0Type uint32

func (r *RegisterCh3conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3conf0FieldDivcntShift = 0
	RegisterCh3conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh3conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldDivcntMask) >> RegisterCh3conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh3conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldDivcntMask)|(uint32(value)<<RegisterCh3conf0FieldDivcntShift))
}

const (
	RegisterCh3conf0FieldIdlethresShift = 8
	RegisterCh3conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh3conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldIdlethresMask) >> RegisterCh3conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh3conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh3conf0FieldIdlethresShift))
}

const (
	RegisterCh3conf0FieldMemsizeShift = 24
	RegisterCh3conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh3conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldMemsizeMask) >> RegisterCh3conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh3conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh3conf0FieldMemsizeShift))
}

const (
	RegisterCh3conf0FieldCarrierenShift = 28
	RegisterCh3conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh3conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh3conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh3conf0FieldCarrieroutlvShift = 29
	RegisterCh3conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh3conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh3conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh3conf0FieldMempdShift = 30
	RegisterCh3conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh3conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh3conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldMempdMask)
	}
}

const (
	RegisterCh3conf0FieldClkenShift = 31
	RegisterCh3conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh3conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh3conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf0FieldClkenMask)
	}
}

type RegisterCh3conf1Type uint32

func (r *RegisterCh3conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3conf1FieldTxstartShift = 0
	RegisterCh3conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh3conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh3conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldTxstartMask)
	}
}

const (
	RegisterCh3conf1FieldRxenShift = 1
	RegisterCh3conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh3conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh3conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldRxenMask)
	}
}

const (
	RegisterCh3conf1FieldMemwrrstShift = 2
	RegisterCh3conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh3conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh3conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh3conf1FieldMemrdrstShift = 3
	RegisterCh3conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh3conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh3conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh3conf1FieldApbmemrstShift = 4
	RegisterCh3conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh3conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh3conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh3conf1FieldMemownerShift = 5
	RegisterCh3conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh3conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh3conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldMemownerMask)
	}
}

const (
	RegisterCh3conf1FieldTxcontimodeShift = 6
	RegisterCh3conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh3conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh3conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh3conf1FieldRxfilterenShift = 7
	RegisterCh3conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh3conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh3conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh3conf1FieldRxfilterthresShift = 8
	RegisterCh3conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh3conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldRxfilterthresMask) >> RegisterCh3conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh3conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh3conf1FieldRxfilterthresShift))
}

const (
	RegisterCh3conf1FieldRefcntrstShift = 16
	RegisterCh3conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh3conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh3conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh3conf1FieldRefalwaysonShift = 17
	RegisterCh3conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh3conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh3conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh3conf1FieldIdleoutlvShift = 18
	RegisterCh3conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh3conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh3conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh3conf1FieldIdleoutenShift = 19
	RegisterCh3conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh3conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh3conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3conf1FieldIdleoutenMask)
	}
}

type RegisterCh4conf0Type uint32

func (r *RegisterCh4conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4conf0FieldDivcntShift = 0
	RegisterCh4conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh4conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldDivcntMask) >> RegisterCh4conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh4conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldDivcntMask)|(uint32(value)<<RegisterCh4conf0FieldDivcntShift))
}

const (
	RegisterCh4conf0FieldIdlethresShift = 8
	RegisterCh4conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh4conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldIdlethresMask) >> RegisterCh4conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh4conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh4conf0FieldIdlethresShift))
}

const (
	RegisterCh4conf0FieldMemsizeShift = 24
	RegisterCh4conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh4conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldMemsizeMask) >> RegisterCh4conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh4conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh4conf0FieldMemsizeShift))
}

const (
	RegisterCh4conf0FieldCarrierenShift = 28
	RegisterCh4conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh4conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh4conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh4conf0FieldCarrieroutlvShift = 29
	RegisterCh4conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh4conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh4conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh4conf0FieldMempdShift = 30
	RegisterCh4conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh4conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh4conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldMempdMask)
	}
}

const (
	RegisterCh4conf0FieldClkenShift = 31
	RegisterCh4conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh4conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh4conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf0FieldClkenMask)
	}
}

type RegisterCh4conf1Type uint32

func (r *RegisterCh4conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4conf1FieldTxstartShift = 0
	RegisterCh4conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh4conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh4conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldTxstartMask)
	}
}

const (
	RegisterCh4conf1FieldRxenShift = 1
	RegisterCh4conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh4conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh4conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldRxenMask)
	}
}

const (
	RegisterCh4conf1FieldMemwrrstShift = 2
	RegisterCh4conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh4conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh4conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh4conf1FieldMemrdrstShift = 3
	RegisterCh4conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh4conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh4conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh4conf1FieldApbmemrstShift = 4
	RegisterCh4conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh4conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh4conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh4conf1FieldMemownerShift = 5
	RegisterCh4conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh4conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh4conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldMemownerMask)
	}
}

const (
	RegisterCh4conf1FieldTxcontimodeShift = 6
	RegisterCh4conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh4conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh4conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh4conf1FieldRxfilterenShift = 7
	RegisterCh4conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh4conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh4conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh4conf1FieldRxfilterthresShift = 8
	RegisterCh4conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh4conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldRxfilterthresMask) >> RegisterCh4conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh4conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh4conf1FieldRxfilterthresShift))
}

const (
	RegisterCh4conf1FieldRefcntrstShift = 16
	RegisterCh4conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh4conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh4conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh4conf1FieldRefalwaysonShift = 17
	RegisterCh4conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh4conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh4conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh4conf1FieldIdleoutlvShift = 18
	RegisterCh4conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh4conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh4conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh4conf1FieldIdleoutenShift = 19
	RegisterCh4conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh4conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh4conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh4conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh4conf1FieldIdleoutenMask)
	}
}

type RegisterCh5conf0Type uint32

func (r *RegisterCh5conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5conf0FieldDivcntShift = 0
	RegisterCh5conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh5conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldDivcntMask) >> RegisterCh5conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh5conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldDivcntMask)|(uint32(value)<<RegisterCh5conf0FieldDivcntShift))
}

const (
	RegisterCh5conf0FieldIdlethresShift = 8
	RegisterCh5conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh5conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldIdlethresMask) >> RegisterCh5conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh5conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh5conf0FieldIdlethresShift))
}

const (
	RegisterCh5conf0FieldMemsizeShift = 24
	RegisterCh5conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh5conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldMemsizeMask) >> RegisterCh5conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh5conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh5conf0FieldMemsizeShift))
}

const (
	RegisterCh5conf0FieldCarrierenShift = 28
	RegisterCh5conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh5conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh5conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh5conf0FieldCarrieroutlvShift = 29
	RegisterCh5conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh5conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh5conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh5conf0FieldMempdShift = 30
	RegisterCh5conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh5conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh5conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldMempdMask)
	}
}

const (
	RegisterCh5conf0FieldClkenShift = 31
	RegisterCh5conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh5conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh5conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf0FieldClkenMask)
	}
}

type RegisterCh5conf1Type uint32

func (r *RegisterCh5conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5conf1FieldTxstartShift = 0
	RegisterCh5conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh5conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh5conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldTxstartMask)
	}
}

const (
	RegisterCh5conf1FieldRxenShift = 1
	RegisterCh5conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh5conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh5conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldRxenMask)
	}
}

const (
	RegisterCh5conf1FieldMemwrrstShift = 2
	RegisterCh5conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh5conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh5conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh5conf1FieldMemrdrstShift = 3
	RegisterCh5conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh5conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh5conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh5conf1FieldApbmemrstShift = 4
	RegisterCh5conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh5conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh5conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh5conf1FieldMemownerShift = 5
	RegisterCh5conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh5conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh5conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldMemownerMask)
	}
}

const (
	RegisterCh5conf1FieldTxcontimodeShift = 6
	RegisterCh5conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh5conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh5conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh5conf1FieldRxfilterenShift = 7
	RegisterCh5conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh5conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh5conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh5conf1FieldRxfilterthresShift = 8
	RegisterCh5conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh5conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldRxfilterthresMask) >> RegisterCh5conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh5conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh5conf1FieldRxfilterthresShift))
}

const (
	RegisterCh5conf1FieldRefcntrstShift = 16
	RegisterCh5conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh5conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh5conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh5conf1FieldRefalwaysonShift = 17
	RegisterCh5conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh5conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh5conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh5conf1FieldIdleoutlvShift = 18
	RegisterCh5conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh5conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh5conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh5conf1FieldIdleoutenShift = 19
	RegisterCh5conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh5conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh5conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh5conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh5conf1FieldIdleoutenMask)
	}
}

type RegisterCh6conf0Type uint32

func (r *RegisterCh6conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6conf0FieldDivcntShift = 0
	RegisterCh6conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh6conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldDivcntMask) >> RegisterCh6conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh6conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldDivcntMask)|(uint32(value)<<RegisterCh6conf0FieldDivcntShift))
}

const (
	RegisterCh6conf0FieldIdlethresShift = 8
	RegisterCh6conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh6conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldIdlethresMask) >> RegisterCh6conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh6conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh6conf0FieldIdlethresShift))
}

const (
	RegisterCh6conf0FieldMemsizeShift = 24
	RegisterCh6conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh6conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldMemsizeMask) >> RegisterCh6conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh6conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh6conf0FieldMemsizeShift))
}

const (
	RegisterCh6conf0FieldCarrierenShift = 28
	RegisterCh6conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh6conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh6conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh6conf0FieldCarrieroutlvShift = 29
	RegisterCh6conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh6conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh6conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh6conf0FieldMempdShift = 30
	RegisterCh6conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh6conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh6conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldMempdMask)
	}
}

const (
	RegisterCh6conf0FieldClkenShift = 31
	RegisterCh6conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh6conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh6conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf0FieldClkenMask)
	}
}

type RegisterCh6conf1Type uint32

func (r *RegisterCh6conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6conf1FieldTxstartShift = 0
	RegisterCh6conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh6conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh6conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldTxstartMask)
	}
}

const (
	RegisterCh6conf1FieldRxenShift = 1
	RegisterCh6conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh6conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh6conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldRxenMask)
	}
}

const (
	RegisterCh6conf1FieldMemwrrstShift = 2
	RegisterCh6conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh6conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh6conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh6conf1FieldMemrdrstShift = 3
	RegisterCh6conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh6conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh6conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh6conf1FieldApbmemrstShift = 4
	RegisterCh6conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh6conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh6conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh6conf1FieldMemownerShift = 5
	RegisterCh6conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh6conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh6conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldMemownerMask)
	}
}

const (
	RegisterCh6conf1FieldTxcontimodeShift = 6
	RegisterCh6conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh6conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh6conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh6conf1FieldRxfilterenShift = 7
	RegisterCh6conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh6conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh6conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh6conf1FieldRxfilterthresShift = 8
	RegisterCh6conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh6conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldRxfilterthresMask) >> RegisterCh6conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh6conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh6conf1FieldRxfilterthresShift))
}

const (
	RegisterCh6conf1FieldRefcntrstShift = 16
	RegisterCh6conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh6conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh6conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh6conf1FieldRefalwaysonShift = 17
	RegisterCh6conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh6conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh6conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh6conf1FieldIdleoutlvShift = 18
	RegisterCh6conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh6conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh6conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh6conf1FieldIdleoutenShift = 19
	RegisterCh6conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh6conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh6conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh6conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh6conf1FieldIdleoutenMask)
	}
}

type RegisterCh7conf0Type uint32

func (r *RegisterCh7conf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7conf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7conf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7conf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7conf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7conf0FieldDivcntShift = 0
	RegisterCh7conf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh7conf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldDivcntMask) >> RegisterCh7conf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the frequency divider's factor in channel0.
func (r *RegisterCh7conf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldDivcntMask)|(uint32(value)<<RegisterCh7conf0FieldDivcntShift))
}

const (
	RegisterCh7conf0FieldIdlethresShift = 8
	RegisterCh7conf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh7conf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldIdlethresMask) >> RegisterCh7conf0FieldIdlethresShift)
}

// SetIdlethres In receive mode when no edge is detected on the input signal for longer than reg_idle_thres_ch0 then the receive process is done.
func (r *RegisterCh7conf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldIdlethresMask)|(uint32(value)<<RegisterCh7conf0FieldIdlethresShift))
}

const (
	RegisterCh7conf0FieldMemsizeShift = 24
	RegisterCh7conf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh7conf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldMemsizeMask) >> RegisterCh7conf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the the amount of memory blocks allocated to channel0.
func (r *RegisterCh7conf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldMemsizeMask)|(uint32(value)<<RegisterCh7conf0FieldMemsizeShift))
}

const (
	RegisterCh7conf0FieldCarrierenShift = 28
	RegisterCh7conf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh7conf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable control bit for channel0.
func (r *RegisterCh7conf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldCarrierenMask)
	}
}

const (
	RegisterCh7conf0FieldCarrieroutlvShift = 29
	RegisterCh7conf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh7conf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the way carrier wave is modulated for channel0.1'b1:transmit on low output level 1'b0:transmit on high output level.
func (r *RegisterCh7conf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterCh7conf0FieldMempdShift = 30
	RegisterCh7conf0FieldMempdMask  = 0x40000000
)

// GetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh7conf0Type) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldMempdMask) != 0
}

// SetMempd This bit is used to reduce power consumed by mem. 1:mem is in low power state.
func (r *RegisterCh7conf0Type) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf0FieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldMempdMask)
	}
}

const (
	RegisterCh7conf0FieldClkenShift = 31
	RegisterCh7conf0FieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh7conf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf0FieldClkenMask) != 0
}

// SetClken This bit is used to control clock.when software config RMT internal registers it controls the register clock.
func (r *RegisterCh7conf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf0FieldClkenMask)
	}
}

type RegisterCh7conf1Type uint32

func (r *RegisterCh7conf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7conf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7conf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7conf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7conf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7conf1FieldTxstartShift = 0
	RegisterCh7conf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh7conf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data for channel0.
func (r *RegisterCh7conf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldTxstartMask)
	}
}

const (
	RegisterCh7conf1FieldRxenShift = 1
	RegisterCh7conf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh7conf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enbale receving data for channel0.
func (r *RegisterCh7conf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldRxenMask)
	}
}

const (
	RegisterCh7conf1FieldMemwrrstShift = 2
	RegisterCh7conf1FieldMemwrrstMask  = 0x4
)

// GetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh7conf1Type) GetMemwrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldMemwrrstMask) != 0
}

// SetMemwrrst Set this bit to reset write ram address for channel0 by receiver access.
func (r *RegisterCh7conf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldMemwrrstMask)
	}
}

const (
	RegisterCh7conf1FieldMemrdrstShift = 3
	RegisterCh7conf1FieldMemrdrstMask  = 0x8
)

// GetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh7conf1Type) GetMemrdrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldMemrdrstMask) != 0
}

// SetMemrdrst Set this bit to reset read ram address for channel0 by transmitter access.
func (r *RegisterCh7conf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldMemrdrstMask)
	}
}

const (
	RegisterCh7conf1FieldApbmemrstShift = 4
	RegisterCh7conf1FieldApbmemrstMask  = 0x10
)

// GetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh7conf1Type) GetApbmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldApbmemrstMask) != 0
}

// SetApbmemrst Set this bit to reset W/R ram address for channel0 by apb fifo access
func (r *RegisterCh7conf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldApbmemrstMask)
	}
}

const (
	RegisterCh7conf1FieldMemownerShift = 5
	RegisterCh7conf1FieldMemownerMask  = 0x20
)

// GetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh7conf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldMemownerMask) != 0
}

// SetMemowner This is the mark of channel0's ram usage right.1'b1：receiver uses the ram 0：transmitter uses the ram
func (r *RegisterCh7conf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldMemownerMask)
	}
}

const (
	RegisterCh7conf1FieldTxcontimodeShift = 6
	RegisterCh7conf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh7conf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to continue sending from the first data to the last data in channel0 again and again.
func (r *RegisterCh7conf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldTxcontimodeMask)
	}
}

const (
	RegisterCh7conf1FieldRxfilterenShift = 7
	RegisterCh7conf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh7conf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter enable bit for channel0.
func (r *RegisterCh7conf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldRxfilterenMask)
	}
}

const (
	RegisterCh7conf1FieldRxfilterthresShift = 8
	RegisterCh7conf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh7conf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldRxfilterthresMask) >> RegisterCh7conf1FieldRxfilterthresShift)
}

// SetRxfilterthres in receive mode channel0 ignore input pulse when the pulse width is smaller then this value.
func (r *RegisterCh7conf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldRxfilterthresMask)|(uint32(value)<<RegisterCh7conf1FieldRxfilterthresShift))
}

const (
	RegisterCh7conf1FieldRefcntrstShift = 16
	RegisterCh7conf1FieldRefcntrstMask  = 0x10000
)

// GetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh7conf1Type) GetRefcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldRefcntrstMask) != 0
}

// SetRefcntrst This bit is used to reset divider in channel0.
func (r *RegisterCh7conf1Type) SetRefcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldRefcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldRefcntrstMask)
	}
}

const (
	RegisterCh7conf1FieldRefalwaysonShift = 17
	RegisterCh7conf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh7conf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select base clock. 1'b1:clk_apb 1'b0:clk_ref
func (r *RegisterCh7conf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldRefalwaysonMask)
	}
}

const (
	RegisterCh7conf1FieldIdleoutlvShift = 18
	RegisterCh7conf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh7conf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the output signal's level for channel0 in IDLE state.
func (r *RegisterCh7conf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldIdleoutlvMask)
	}
}

const (
	RegisterCh7conf1FieldIdleoutenShift = 19
	RegisterCh7conf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh7conf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7conf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable control bit for channel0 in IDLE state.
func (r *RegisterCh7conf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh7conf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh7conf1FieldIdleoutenMask)
	}
}

type RegisterChstatusType uint32

func (r *RegisterChstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChstatusFieldStatusShift = 0
	RegisterChstatusFieldStatusMask  = 0xffffffff
)

// GetStatus The status for channel0
func (r *RegisterChstatusType) GetStatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldStatusMask) >> RegisterChstatusFieldStatusShift)
}

const (
	RegisterChstatusFieldMemwaddrexShift = 0
	RegisterChstatusFieldMemwaddrexMask  = 0x3ff
)

// GetMemwaddrex The current memory read address of channel0.
func (r *RegisterChstatusType) GetMemwaddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemwaddrexMask) >> RegisterChstatusFieldMemwaddrexShift)
}

const (
	RegisterChstatusFieldMemraddrexShift = 12
	RegisterChstatusFieldMemraddrexMask  = 0x3ff000
)

// GetMemraddrex The current memory write address of channel0.
func (r *RegisterChstatusType) GetMemraddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemraddrexMask) >> RegisterChstatusFieldMemraddrexShift)
}

const (
	RegisterChstatusFieldStateShift = 24
	RegisterChstatusFieldStateMask  = 0x7000000
)

// GetState The channel0 state machine status register.3'h0 : idle, 3'h1 : send, 3'h2 : read memory, 3'h3 : receive, 3'h4 : wait.
func (r *RegisterChstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldStateMask) >> RegisterChstatusFieldStateShift)
}

const (
	RegisterChstatusFieldMemownererrShift = 27
	RegisterChstatusFieldMemownererrMask  = 0x8000000
)

// GetMemownererr When channel0 is configured for receive mode, this bit will turn to high level if rmt_mem_owner register is not set to 1.
func (r *RegisterChstatusType) GetMemownererr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemownererrMask) != 0
}

const (
	RegisterChstatusFieldMemfullShift = 28
	RegisterChstatusFieldMemfullMask  = 0x10000000
)

// GetMemfull The memory full status bit for channel0 turns to high level when mem_waddr_ex is greater than or equal to the configuration range.
func (r *RegisterChstatusType) GetMemfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemfullMask) != 0
}

const (
	RegisterChstatusFieldMememptyShift = 29
	RegisterChstatusFieldMememptyMask  = 0x20000000
)

// GetMemempty The memory empty status bit for channel0. in acyclic mode, this bit turns to high level when mem_raddr_ex is greater than or equal to the configured range.
func (r *RegisterChstatusType) GetMemempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMememptyMask) != 0
}

const (
	RegisterChstatusFieldApbmemwrerrShift = 30
	RegisterChstatusFieldApbmemwrerrMask  = 0x40000000
)

// GetApbmemwrerr The apb write memory status bit for channel0 turns to high level when the apb write address exceeds the configuration range.
func (r *RegisterChstatusType) GetApbmemwrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldApbmemwrerrMask) != 0
}

const (
	RegisterChstatusFieldApbmemrderrShift = 31
	RegisterChstatusFieldApbmemrderrMask  = 0x80000000
)

// GetApbmemrderr The apb read memory status bit for channel0 turns to high level when the apb read address exceeds the configuration range.
func (r *RegisterChstatusType) GetApbmemrderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldApbmemrderrMask) != 0
}

type RegisterChaddrType uint32

func (r *RegisterChaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChaddrFieldApbmemaddrShift = 0
	RegisterChaddrFieldApbmemaddrMask  = 0xffffffff
)

// GetApbmemaddr The ram relative address in channel0 by apb fifo access
func (r *RegisterChaddrType) GetApbmemaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChaddrFieldApbmemaddrMask) >> RegisterChaddrFieldApbmemaddrShift)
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
	RegisterIntrawFieldChtxendShift = 0
	RegisterIntrawFieldChtxendMask  = 0x1
)

// GetChtxend The interrupt raw bit for channel %s turns to high level when the transmit process is done.
func (r *RegisterIntrawType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxendMask) != 0
}

const (
	RegisterIntrawFieldChrxendShift = 1
	RegisterIntrawFieldChrxendMask  = 0x2
)

// GetChrxend The interrupt raw bit for channel %s turns to high level when the receive process is done.
func (r *RegisterIntrawType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxendMask) != 0
}

const (
	RegisterIntrawFieldCherrShift = 2
	RegisterIntrawFieldCherrMask  = 0x4
)

// GetCherr The interrupt raw bit for channel %s turns to high level when channle %s detects some errors.
func (r *RegisterIntrawType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCherrMask) != 0
}

const (
	RegisterIntrawFieldChtxthreventShift = 24
	RegisterIntrawFieldChtxthreventMask  = 0x1000000
)

// GetChtxthrevent The interrupt raw bit for channel %s turns to high level when transmitter in channle%s have send datas more than reg_rmt_tx_lim_ch%s after detecting this interrupt software can updata the old datas with new datas.
func (r *RegisterIntrawType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxthreventMask) != 0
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

const (
	RegisterIntstFieldChtxendShift = 0
	RegisterIntstFieldChtxendMask  = 0x1
)

// GetChtxend The interrupt state bit for channel %s's mt_ch%s_tx_end_int_raw when mt_ch%s_tx_end_int_ena is set to %s.
func (r *RegisterIntstType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxendMask) != 0
}

const (
	RegisterIntstFieldChrxendShift = 1
	RegisterIntstFieldChrxendMask  = 0x2
)

// GetChrxend The interrupt state bit for channel %s's rmt_ch%s_rx_end_int_raw when rmt_ch%s_rx_end_int_ena is set to %s.
func (r *RegisterIntstType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxendMask) != 0
}

const (
	RegisterIntstFieldCherrShift = 2
	RegisterIntstFieldCherrMask  = 0x4
)

// GetCherr The interrupt state bit for channel %s's rmt_ch%s_err_int_raw when rmt_ch%s_err_int_ena is set to %s.
func (r *RegisterIntstType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCherrMask) != 0
}

const (
	RegisterIntstFieldChtxthreventShift = 24
	RegisterIntstFieldChtxthreventMask  = 0x1000000
)

// GetChtxthrevent The interrupt state bit for channel %s's rmt_ch%s_tx_thr_event_int_raw when mt_ch%s_tx_thr_event_int_ena is set to 1.
func (r *RegisterIntstType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxthreventMask) != 0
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
	RegisterIntenaFieldChtxendShift = 0
	RegisterIntenaFieldChtxendMask  = 0x1
)

// GetChtxend Set this bit to enable rmt_ch%s_tx_end_int_st.
func (r *RegisterIntenaType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxendMask) != 0
}

// SetChtxend Set this bit to enable rmt_ch%s_tx_end_int_st.
func (r *RegisterIntenaType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxendMask)
	}
}

const (
	RegisterIntenaFieldChrxendShift = 1
	RegisterIntenaFieldChrxendMask  = 0x2
)

// GetChrxend Set this bit to enable rmt_ch%s_rx_end_int_st.
func (r *RegisterIntenaType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxendMask) != 0
}

// SetChrxend Set this bit to enable rmt_ch%s_rx_end_int_st.
func (r *RegisterIntenaType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxendMask)
	}
}

const (
	RegisterIntenaFieldCherrShift = 2
	RegisterIntenaFieldCherrMask  = 0x4
)

// GetCherr Set this bit to enable rmt_ch%s_err_int_st.
func (r *RegisterIntenaType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCherrMask) != 0
}

// SetCherr Set this bit to enable rmt_ch%s_err_int_st.
func (r *RegisterIntenaType) SetCherr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCherrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCherrMask)
	}
}

const (
	RegisterIntenaFieldChtxthreventShift = 24
	RegisterIntenaFieldChtxthreventMask  = 0x1000000
)

// GetChtxthrevent Set this bit to enable rmt_ch%s_tx_thr_event_int_st.
func (r *RegisterIntenaType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxthreventMask) != 0
}

// SetChtxthrevent Set this bit to enable rmt_ch%s_tx_thr_event_int_st.
func (r *RegisterIntenaType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxthreventMask)
	}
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
	RegisterIntclrFieldChtxendShift = 0
	RegisterIntclrFieldChtxendMask  = 0x1
)

// SetChtxend Set this bit to clear the rmt_ch%s_rx_end_int_raw..
func (r *RegisterIntclrType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxendMask)
	}
}

const (
	RegisterIntclrFieldChrxendShift = 1
	RegisterIntclrFieldChrxendMask  = 0x2
)

// SetChrxend Set this bit to clear the rmt_ch%s_tx_end_int_raw.
func (r *RegisterIntclrType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxendMask)
	}
}

const (
	RegisterIntclrFieldCherrShift = 2
	RegisterIntclrFieldCherrMask  = 0x4
)

// SetCherr Set this bit to clear the rmt_ch%s_err_int_raw.
func (r *RegisterIntclrType) SetCherr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCherrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCherrMask)
	}
}

const (
	RegisterIntclrFieldChtxthreventShift = 24
	RegisterIntclrFieldChtxthreventMask  = 0x1000000
)

// SetChtxthrevent Set this bit to clear the rmt_ch%s_tx_thr_event_int_raw interrupt.
func (r *RegisterIntclrType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxthreventMask)
	}
}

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

// GetCarrierlow This register is used to configure carrier wave's low level value for channel0.
func (r *RegisterChcarrierdutyType) GetCarrierlow() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierlowMask) >> RegisterChcarrierdutyFieldCarrierlowShift)
}

// SetCarrierlow This register is used to configure carrier wave's low level value for channel0.
func (r *RegisterChcarrierdutyType) SetCarrierlow(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierlowMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierlowShift))
}

const (
	RegisterChcarrierdutyFieldCarrierhighShift = 16
	RegisterChcarrierdutyFieldCarrierhighMask  = 0xffff0000
)

// GetCarrierhigh This register is used to configure carrier wave's high level value for channel0.
func (r *RegisterChcarrierdutyType) GetCarrierhigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierhighMask) >> RegisterChcarrierdutyFieldCarrierhighShift)
}

// SetCarrierhigh This register is used to configure carrier wave's high level value for channel0.
func (r *RegisterChcarrierdutyType) SetCarrierhigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierhighMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierhighShift))
}

type RegisterChtxlimType uint32

func (r *RegisterChtxlimType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChtxlimType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChtxlimType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChtxlimType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChtxlimType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChtxlimFieldTxlimShift = 0
	RegisterChtxlimFieldTxlimMask  = 0x1ff
)

// GetTxlim When channel0 sends more than reg_rmt_tx_lim_ch0 datas then channel0 produce the relative interrupt.
func (r *RegisterChtxlimType) GetTxlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxlimMask) >> RegisterChtxlimFieldTxlimShift)
}

// SetTxlim When channel0 sends more than reg_rmt_tx_lim_ch0 datas then channel0 produce the relative interrupt.
func (r *RegisterChtxlimType) SetTxlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChtxlimFieldTxlimMask)|(uint32(value)<<RegisterChtxlimFieldTxlimShift))
}

type RegisterApbconfType uint32

func (r *RegisterApbconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbconfFieldApbfifomaskShift = 0
	RegisterApbconfFieldApbfifomaskMask  = 0x1
)

// GetApbfifomask Set this bit to disable apb fifo access
func (r *RegisterApbconfType) GetApbfifomask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldApbfifomaskMask) != 0
}

// SetApbfifomask Set this bit to disable apb fifo access
func (r *RegisterApbconfType) SetApbfifomask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldApbfifomaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldApbfifomaskMask)
	}
}

const (
	RegisterApbconfFieldMemtxwrapenShift = 1
	RegisterApbconfFieldMemtxwrapenMask  = 0x2
)

// GetMemtxwrapen when datas need to be send is more than channel's mem can store then set this bit to enable reusage of mem this bit is used together with reg_rmt_tx_lim_chn.
func (r *RegisterApbconfType) GetMemtxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldMemtxwrapenMask) != 0
}

// SetMemtxwrapen when datas need to be send is more than channel's mem can store then set this bit to enable reusage of mem this bit is used together with reg_rmt_tx_lim_chn.
func (r *RegisterApbconfType) SetMemtxwrapen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldMemtxwrapenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldMemtxwrapenMask)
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

// GetDate This is the version register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the version register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
