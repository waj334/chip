//go:build xtensa && lx7 && esp32s2

package rmt

import (
	"unsafe"
	"volatile"
)

var (
	Rmt = (*_rmt)(unsafe.Pointer(uintptr(0x3f416000)))
)

type _rmt struct {
	Chdata        [4]RegisterChdataType
	Chconf0       [4]RegisterChconf0Type
	_             [16]byte
	Chstatus      [4]RegisterChstatusType
	Chaddr        [4]RegisterChaddrType
	Intraw        RegisterIntrawType
	Intst         RegisterIntstType
	Intena        RegisterIntenaType
	Intclr        RegisterIntclrType
	Chcarrierduty [4]RegisterChcarrierdutyType
	Chtxlim       [4]RegisterChtxlimType
	Apbconf       RegisterApbconfType
	Txsim         RegisterTxsimType
	Refcntrst     RegisterRefcntrstType
	Chrxcarrierrm [4]RegisterChrxcarrierrmType
	_             [96]byte
	Date          RegisterDateType
}

func (p *_rmt) Chconf1() *RegisterChconf1Type {
	return (*RegisterChconf1Type)(unsafe.Add(unsafe.Pointer(p), 0x14))
}

// RegisterChdataType The read and write data register for CHANNEL%s by apb fifo access.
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

// GetData The read and write data register for CHANNEL%s by apb fifo access.
func (r *RegisterChdataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdataFieldDataMask) >> RegisterChdataFieldDataShift)
}

// SetData The read and write data register for CHANNEL%s by apb fifo access.
func (r *RegisterChdataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChdataFieldDataMask)|(uint32(value)<<RegisterChdataFieldDataShift))
}

// RegisterChconf0Type Channel %s configure register 0
type RegisterChconf0Type uint32

func (r *RegisterChconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChconf0FieldDivcntShift = 0
	RegisterChconf0FieldDivcntMask  = 0xff
)

// GetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChconf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldDivcntMask) >> RegisterChconf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChconf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldDivcntMask)|(uint32(value)<<RegisterChconf0FieldDivcntShift))
}

const (
	RegisterChconf0FieldIdlethresShift = 8
	RegisterChconf0FieldIdlethresMask  = 0xffff00
)

// GetIdlethres When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.
func (r *RegisterChconf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldIdlethresMask) >> RegisterChconf0FieldIdlethresShift)
}

// SetIdlethres When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.
func (r *RegisterChconf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldIdlethresMask)|(uint32(value)<<RegisterChconf0FieldIdlethresShift))
}

const (
	RegisterChconf0FieldMemsizeShift = 24
	RegisterChconf0FieldMemsizeMask  = 0x7000000
)

// GetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChconf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldMemsizeMask) >> RegisterChconf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChconf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldMemsizeMask)|(uint32(value)<<RegisterChconf0FieldMemsizeShift))
}

const (
	RegisterChconf0FieldCarriereffenShift = 27
	RegisterChconf0FieldCarriereffenMask  = 0x8000000
)

// GetCarriereffen 1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.
func (r *RegisterChconf0Type) GetCarriereffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldCarriereffenMask) != 0
}

// SetCarriereffen 1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.
func (r *RegisterChconf0Type) SetCarriereffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldCarriereffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldCarriereffenMask)
	}
}

const (
	RegisterChconf0FieldCarrierenShift = 28
	RegisterChconf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
func (r *RegisterChconf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
func (r *RegisterChconf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldCarrierenMask)
	}
}

const (
	RegisterChconf0FieldCarrieroutlvShift = 29
	RegisterChconf0FieldCarrieroutlvMask  = 0x20000000
)

// GetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChconf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChconf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldCarrieroutlvMask)
	}
}

// RegisterChconf1Type Channel %s configure register 1
type RegisterChconf1Type uint32

func (r *RegisterChconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChconf1FieldTxstartShift = 0
	RegisterChconf1FieldTxstartMask  = 0x1
)

// GetTxstart Set this bit to start sending data on CHANNEL%s.
func (r *RegisterChconf1Type) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldTxstartMask) != 0
}

// SetTxstart Set this bit to start sending data on CHANNEL%s.
func (r *RegisterChconf1Type) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldTxstartMask)
	}
}

const (
	RegisterChconf1FieldRxenShift = 1
	RegisterChconf1FieldRxenMask  = 0x2
)

// GetRxen Set this bit to enable receiver to receive data on CHANNEL%s.
func (r *RegisterChconf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enable receiver to receive data on CHANNEL%s.
func (r *RegisterChconf1Type) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldRxenMask)
	}
}

const (
	RegisterChconf1FieldMemwrrstShift = 2
	RegisterChconf1FieldMemwrrstMask  = 0x4
)

// SetMemwrrst Set this bit to reset write ram address for CHANNEL%s by accessing receiver.
func (r *RegisterChconf1Type) SetMemwrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldMemwrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldMemwrrstMask)
	}
}

const (
	RegisterChconf1FieldMemrdrstShift = 3
	RegisterChconf1FieldMemrdrstMask  = 0x8
)

// SetMemrdrst Set this bit to reset read ram address for CHANNEL%s by accessing transmitter.
func (r *RegisterChconf1Type) SetMemrdrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldMemrdrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldMemrdrstMask)
	}
}

const (
	RegisterChconf1FieldApbmemrstShift = 4
	RegisterChconf1FieldApbmemrstMask  = 0x10
)

// SetApbmemrst Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.
func (r *RegisterChconf1Type) SetApbmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldApbmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldApbmemrstMask)
	}
}

const (
	RegisterChconf1FieldMemownerShift = 5
	RegisterChconf1FieldMemownerMask  = 0x20
)

// GetMemowner This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: Transmitter is using the ram.
func (r *RegisterChconf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldMemownerMask) != 0
}

// SetMemowner This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: Transmitter is using the ram.
func (r *RegisterChconf1Type) SetMemowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldMemownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldMemownerMask)
	}
}

const (
	RegisterChconf1FieldTxcontimodeShift = 6
	RegisterChconf1FieldTxcontimodeMask  = 0x40
)

// GetTxcontimode Set this bit to restart transmission from the first data to the last data in CHANNEL%s.
func (r *RegisterChconf1Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to restart transmission from the first data to the last data in CHANNEL%s.
func (r *RegisterChconf1Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldTxcontimodeMask)
	}
}

const (
	RegisterChconf1FieldRxfilterenShift = 7
	RegisterChconf1FieldRxfilterenMask  = 0x80
)

// GetRxfilteren This is the receive filter's enable bit for CHANNEL%s.
func (r *RegisterChconf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter's enable bit for CHANNEL%s.
func (r *RegisterChconf1Type) SetRxfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldRxfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldRxfilterenMask)
	}
}

const (
	RegisterChconf1FieldRxfilterthresShift = 8
	RegisterChconf1FieldRxfilterthresMask  = 0xff00
)

// GetRxfilterthres Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).
func (r *RegisterChconf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldRxfilterthresMask) >> RegisterChconf1FieldRxfilterthresShift)
}

// SetRxfilterthres Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).
func (r *RegisterChconf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldRxfilterthresMask)|(uint32(value)<<RegisterChconf1FieldRxfilterthresShift))
}

const (
	RegisterChconf1FieldChkrxcarrierenShift = 16
	RegisterChconf1FieldChkrxcarrierenMask  = 0x10000
)

// GetChkrxcarrieren Set this bit to enable memory loop read mode when carrier modulation is enabled for channel %s.
func (r *RegisterChconf1Type) GetChkrxcarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldChkrxcarrierenMask) != 0
}

// SetChkrxcarrieren Set this bit to enable memory loop read mode when carrier modulation is enabled for channel %s.
func (r *RegisterChconf1Type) SetChkrxcarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldChkrxcarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldChkrxcarrierenMask)
	}
}

const (
	RegisterChconf1FieldRefalwaysonShift = 17
	RegisterChconf1FieldRefalwaysonMask  = 0x20000
)

// GetRefalwayson This bit is used to select the base clock for CHANNEL%s. 1'h1: clk_apb 1'h0:clk_ref
func (r *RegisterChconf1Type) GetRefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldRefalwaysonMask) != 0
}

// SetRefalwayson This bit is used to select the base clock for CHANNEL%s. 1'h1: clk_apb 1'h0:clk_ref
func (r *RegisterChconf1Type) SetRefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldRefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldRefalwaysonMask)
	}
}

const (
	RegisterChconf1FieldIdleoutlvShift = 18
	RegisterChconf1FieldIdleoutlvMask  = 0x40000
)

// GetIdleoutlv This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.
func (r *RegisterChconf1Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.
func (r *RegisterChconf1Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldIdleoutlvMask)
	}
}

const (
	RegisterChconf1FieldIdleoutenShift = 19
	RegisterChconf1FieldIdleoutenMask  = 0x80000
)

// GetIdleouten This is the output enable-control bit for CHANNEL%s in IDLE state.
func (r *RegisterChconf1Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable-control bit for CHANNEL%s in IDLE state.
func (r *RegisterChconf1Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldIdleoutenMask)
	}
}

const (
	RegisterChconf1FieldTxstopShift = 20
	RegisterChconf1FieldTxstopMask  = 0x100000
)

// GetTxstop Set this bit to stop the transmitter of CHANNEL%s sending data out.
func (r *RegisterChconf1Type) GetTxstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldTxstopMask) != 0
}

// SetTxstop Set this bit to stop the transmitter of CHANNEL%s sending data out.
func (r *RegisterChconf1Type) SetTxstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldTxstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldTxstopMask)
	}
}

// RegisterChstatusType Channel %s status register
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
	RegisterChstatusFieldMemwaddrexShift = 0
	RegisterChstatusFieldMemwaddrexMask  = 0x1ff
)

// GetMemwaddrex This register records the memory address offset when receiver of CHANNEL%s is using the RAM.
func (r *RegisterChstatusType) GetMemwaddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemwaddrexMask) >> RegisterChstatusFieldMemwaddrexShift)
}

const (
	RegisterChstatusFieldMemraddrexShift = 10
	RegisterChstatusFieldMemraddrexMask  = 0x7fc00
)

// GetMemraddrex This register records the memory address offset when transmitter of CHANNEL%s is using the RAM.
func (r *RegisterChstatusType) GetMemraddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemraddrexMask) >> RegisterChstatusFieldMemraddrexShift)
}

const (
	RegisterChstatusFieldStateShift = 20
	RegisterChstatusFieldStateMask  = 0x700000
)

// GetState This register records the FSM status of CHANNEL%s.
func (r *RegisterChstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldStateMask) >> RegisterChstatusFieldStateShift)
}

const (
	RegisterChstatusFieldMemownererrShift = 23
	RegisterChstatusFieldMemownererrMask  = 0x800000
)

// GetMemownererr This status bit will be set when the ownership of memory block is wrong.
func (r *RegisterChstatusType) GetMemownererr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemownererrMask) != 0
}

const (
	RegisterChstatusFieldMemfullShift = 24
	RegisterChstatusFieldMemfullMask  = 0x1000000
)

// GetMemfull This status bit will be set if the receiver receives more data than the memory size.
func (r *RegisterChstatusType) GetMemfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMemfullMask) != 0
}

const (
	RegisterChstatusFieldMememptyShift = 25
	RegisterChstatusFieldMememptyMask  = 0x2000000
)

// GetMemempty This status bit will be set when the data to be set is more than memory size and the wraparound mode is disabled.
func (r *RegisterChstatusType) GetMemempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldMememptyMask) != 0
}

const (
	RegisterChstatusFieldApbmemwrerrShift = 26
	RegisterChstatusFieldApbmemwrerrMask  = 0x4000000
)

// GetApbmemwrerr This status bit will be set if the offset address out of memory size when writes via APB bus.
func (r *RegisterChstatusType) GetApbmemwrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldApbmemwrerrMask) != 0
}

const (
	RegisterChstatusFieldApbmemrderrShift = 27
	RegisterChstatusFieldApbmemrderrMask  = 0x8000000
)

// GetApbmemrderr This status bit will be set if the offset address out of memory size when reads via APB bus.
func (r *RegisterChstatusType) GetApbmemrderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChstatusFieldApbmemrderrMask) != 0
}

// RegisterChaddrType Channel %s address register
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
	RegisterChaddrFieldApbmemwaddrShift = 0
	RegisterChaddrFieldApbmemwaddrMask  = 0x1ff
)

// GetApbmemwaddr This register records the memory address offset when writes RAM over APB bus.
func (r *RegisterChaddrType) GetApbmemwaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChaddrFieldApbmemwaddrMask) >> RegisterChaddrFieldApbmemwaddrShift)
}

const (
	RegisterChaddrFieldApbmemraddrShift = 10
	RegisterChaddrFieldApbmemraddrMask  = 0x7fc00
)

// GetApbmemraddr This register records the memory address offset when reads RAM over APB bus.
func (r *RegisterChaddrType) GetApbmemraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChaddrFieldApbmemraddrMask) >> RegisterChaddrFieldApbmemraddrShift)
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
	RegisterIntrawFieldChtxendShift = 0
	RegisterIntrawFieldChtxendMask  = 0x1
)

// GetChtxend The interrupt raw bit for CHANNEL%s. Triggered when transmission done.
func (r *RegisterIntrawType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxendMask) != 0
}

const (
	RegisterIntrawFieldChrxendShift = 1
	RegisterIntrawFieldChrxendMask  = 0x2
)

// GetChrxend The interrupt raw bit for CHANNEL%s. Triggered when reception done.
func (r *RegisterIntrawType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxendMask) != 0
}

const (
	RegisterIntrawFieldCherrShift = 2
	RegisterIntrawFieldCherrMask  = 0x4
)

// GetCherr The interrupt raw bit for CHANNEL%s. Triggered when error occurs.
func (r *RegisterIntrawType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCherrMask) != 0
}

const (
	RegisterIntrawFieldChtxthreventShift = 12
	RegisterIntrawFieldChtxthreventMask  = 0x1000
)

// GetChtxthrevent The interrupt raw bit for CHANNEL%s. Triggered when transmitter sent more data than configured value.
func (r *RegisterIntrawType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxthreventMask) != 0
}

const (
	RegisterIntrawFieldChtxloopShift = 16
	RegisterIntrawFieldChtxloopMask  = 0x10000
)

// GetChtxloop The interrupt raw bit for CHANNEL%s. Triggered when the loop count reaches the configured threshold value.
func (r *RegisterIntrawType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxloopMask) != 0
}

// RegisterIntstType Masked interrupt status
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

// GetChtxend The masked interrupt status bit for CH%s_TX_END_INT.
func (r *RegisterIntstType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxendMask) != 0
}

const (
	RegisterIntstFieldChrxendShift = 1
	RegisterIntstFieldChrxendMask  = 0x2
)

// GetChrxend The masked interrupt status bit for CH%s_RX_END_INT.
func (r *RegisterIntstType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxendMask) != 0
}

const (
	RegisterIntstFieldCherrShift = 2
	RegisterIntstFieldCherrMask  = 0x4
)

// GetCherr The masked interrupt status bit for CH%s_ERR_INT.
func (r *RegisterIntstType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCherrMask) != 0
}

const (
	RegisterIntstFieldChtxthreventShift = 12
	RegisterIntstFieldChtxthreventMask  = 0x1000
)

// GetChtxthrevent The masked interrupt status bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntstType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxthreventMask) != 0
}

const (
	RegisterIntstFieldChtxloopShift = 16
	RegisterIntstFieldChtxloopMask  = 0x10000
)

// GetChtxloop The masked interrupt status bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntstType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxloopMask) != 0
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
	RegisterIntenaFieldChtxendShift = 0
	RegisterIntenaFieldChtxendMask  = 0x1
)

// GetChtxend The interrupt enabled bit for CH%s_TX_END_INT.
func (r *RegisterIntenaType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxendMask) != 0
}

// SetChtxend The interrupt enabled bit for CH%s_TX_END_INT.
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

// GetChrxend The interrupt enabled bit for CH%s_RX_END_INT.
func (r *RegisterIntenaType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxendMask) != 0
}

// SetChrxend The interrupt enabled bit for CH%s_RX_END_INT.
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

// GetCherr The interrupt enabled bit for CH%s_ERR_INT.
func (r *RegisterIntenaType) GetCherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCherrMask) != 0
}

// SetCherr The interrupt enabled bit for CH%s_ERR_INT.
func (r *RegisterIntenaType) SetCherr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCherrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCherrMask)
	}
}

const (
	RegisterIntenaFieldChtxthreventShift = 12
	RegisterIntenaFieldChtxthreventMask  = 0x1000
)

// GetChtxthrevent The interrupt enabled bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntenaType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxthreventMask) != 0
}

// SetChtxthrevent The interrupt enabled bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntenaType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxthreventMask)
	}
}

const (
	RegisterIntenaFieldChtxloopShift = 16
	RegisterIntenaFieldChtxloopMask  = 0x10000
)

// GetChtxloop The interrupt enabled bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntenaType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxloopMask) != 0
}

// SetChtxloop The interrupt enabled bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntenaType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxloopMask)
	}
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
	RegisterIntclrFieldChtxendShift = 0
	RegisterIntclrFieldChtxendMask  = 0x1
)

// SetChtxend Set this bit to clear the CH%s_TX_END_INT interrupt.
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

// SetChrxend Set this bit to clear the CH%s_RX_END_INT interrupt.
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

// SetCherr Set this bit to clear the CH%s_ERR_INT interrupt.
func (r *RegisterIntclrType) SetCherr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCherrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCherrMask)
	}
}

const (
	RegisterIntclrFieldChtxthreventShift = 12
	RegisterIntclrFieldChtxthreventMask  = 0x1000
)

// SetChtxthrevent Set this bit to clear the CH%s_TX_THR_EVENT_INT interrupt.
func (r *RegisterIntclrType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxthreventMask)
	}
}

const (
	RegisterIntclrFieldChtxloopShift = 16
	RegisterIntclrFieldChtxloopMask  = 0x10000
)

// SetChtxloop Set this bit to clear the CH%s_TX_LOOP_INT interrupt.
func (r *RegisterIntclrType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxloopMask)
	}
}

// RegisterChcarrierdutyType Channel %s duty cycle configuration register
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

// GetCarrierlow This register is used to configure carrier wave 's low level clock period for CHANNEL%s.
func (r *RegisterChcarrierdutyType) GetCarrierlow() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierlowMask) >> RegisterChcarrierdutyFieldCarrierlowShift)
}

// SetCarrierlow This register is used to configure carrier wave 's low level clock period for CHANNEL%s.
func (r *RegisterChcarrierdutyType) SetCarrierlow(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierlowMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierlowShift))
}

const (
	RegisterChcarrierdutyFieldCarrierhighShift = 16
	RegisterChcarrierdutyFieldCarrierhighMask  = 0xffff0000
)

// GetCarrierhigh This register is used to configure carrier wave 's high level clock period for CHANNEL%s.
func (r *RegisterChcarrierdutyType) GetCarrierhigh() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChcarrierdutyFieldCarrierhighMask) >> RegisterChcarrierdutyFieldCarrierhighShift)
}

// SetCarrierhigh This register is used to configure carrier wave 's high level clock period for CHANNEL%s.
func (r *RegisterChcarrierdutyType) SetCarrierhigh(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChcarrierdutyFieldCarrierhighMask)|(uint32(value)<<RegisterChcarrierdutyFieldCarrierhighShift))
}

// RegisterChtxlimType Channel %s Tx event configuration register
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

// GetTxlim This register is used to configure the maximum entries that CHANNEL%s can send out.
func (r *RegisterChtxlimType) GetTxlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxlimMask) >> RegisterChtxlimFieldTxlimShift)
}

// SetTxlim This register is used to configure the maximum entries that CHANNEL%s can send out.
func (r *RegisterChtxlimType) SetTxlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChtxlimFieldTxlimMask)|(uint32(value)<<RegisterChtxlimFieldTxlimShift))
}

const (
	RegisterChtxlimFieldTxloopnumShift = 9
	RegisterChtxlimFieldTxloopnumMask  = 0x7fe00
)

// GetTxloopnum This register is used to configure the maximum loop count when tx_conti_mode is valid.
func (r *RegisterChtxlimType) GetTxloopnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxloopnumMask) >> RegisterChtxlimFieldTxloopnumShift)
}

// SetTxloopnum This register is used to configure the maximum loop count when tx_conti_mode is valid.
func (r *RegisterChtxlimType) SetTxloopnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChtxlimFieldTxloopnumMask)|(uint32(value)<<RegisterChtxlimFieldTxloopnumShift))
}

const (
	RegisterChtxlimFieldTxloopcntenShift = 19
	RegisterChtxlimFieldTxloopcntenMask  = 0x80000
)

// GetTxloopcnten This register is the enabled bit for loop count.
func (r *RegisterChtxlimType) GetTxloopcnten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldTxloopcntenMask) != 0
}

// SetTxloopcnten This register is the enabled bit for loop count.
func (r *RegisterChtxlimType) SetTxloopcnten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChtxlimFieldTxloopcntenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChtxlimFieldTxloopcntenMask)
	}
}

const (
	RegisterChtxlimFieldLoopcountresetShift = 20
	RegisterChtxlimFieldLoopcountresetMask  = 0x100000
)

// SetLoopcountreset This register is used to reset the loop count when tx_conti_mode is valid.
func (r *RegisterChtxlimType) SetLoopcountreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChtxlimFieldLoopcountresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChtxlimFieldLoopcountresetMask)
	}
}

// RegisterApbconfType RMT apb configuration register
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

// GetApbfifomask 1'h1: access memory directly. 1'h0: access memory by FIFO.
func (r *RegisterApbconfType) GetApbfifomask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldApbfifomaskMask) != 0
}

// SetApbfifomask 1'h1: access memory directly. 1'h0: access memory by FIFO.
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

// GetMemtxwrapen This is the enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.
func (r *RegisterApbconfType) GetMemtxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldMemtxwrapenMask) != 0
}

// SetMemtxwrapen This is the enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.
func (r *RegisterApbconfType) SetMemtxwrapen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldMemtxwrapenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldMemtxwrapenMask)
	}
}

const (
	RegisterApbconfFieldMemclkforceonShift = 2
	RegisterApbconfFieldMemclkforceonMask  = 0x4
)

// GetMemclkforceon Set this bit to enable the clock for RMT memory.
func (r *RegisterApbconfType) GetMemclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldMemclkforceonMask) != 0
}

// SetMemclkforceon Set this bit to enable the clock for RMT memory.
func (r *RegisterApbconfType) SetMemclkforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldMemclkforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldMemclkforceonMask)
	}
}

const (
	RegisterApbconfFieldMemforcepdShift = 3
	RegisterApbconfFieldMemforcepdMask  = 0x8
)

// GetMemforcepd Set this bit to power down RMT memory.
func (r *RegisterApbconfType) GetMemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldMemforcepdMask) != 0
}

// SetMemforcepd Set this bit to power down RMT memory.
func (r *RegisterApbconfType) SetMemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldMemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldMemforcepdMask)
	}
}

const (
	RegisterApbconfFieldMemforcepuShift = 4
	RegisterApbconfFieldMemforcepuMask  = 0x10
)

// GetMemforcepu 1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.
func (r *RegisterApbconfType) GetMemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldMemforcepuMask) != 0
}

// SetMemforcepu 1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.
func (r *RegisterApbconfType) SetMemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldMemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldMemforcepuMask)
	}
}

const (
	RegisterApbconfFieldClkenShift = 31
	RegisterApbconfFieldClkenMask  = 0x80000000
)

// GetClken RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers
func (r *RegisterApbconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbconfFieldClkenMask) != 0
}

// SetClken RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers
func (r *RegisterApbconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbconfFieldClkenMask)
	}
}

// RegisterTxsimType RMT TX synchronous register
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
	RegisterTxsimFieldCh0Shift = 0
	RegisterTxsimFieldCh0Mask  = 0x1
)

// GetCh0 Set this bit to enable CHANNEL0 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldCh0Mask) != 0
}

// SetCh0 Set this bit to enable CHANNEL0 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldCh0Mask)
	}
}

const (
	RegisterTxsimFieldCh1Shift = 1
	RegisterTxsimFieldCh1Mask  = 0x2
)

// GetCh1 Set this bit to enable CHANNEL1 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldCh1Mask) != 0
}

// SetCh1 Set this bit to enable CHANNEL1 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldCh1Mask)
	}
}

const (
	RegisterTxsimFieldCh2Shift = 2
	RegisterTxsimFieldCh2Mask  = 0x4
)

// GetCh2 Set this bit to enable CHANNEL2 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldCh2Mask) != 0
}

// SetCh2 Set this bit to enable CHANNEL2 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldCh2Mask)
	}
}

const (
	RegisterTxsimFieldCh3Shift = 3
	RegisterTxsimFieldCh3Mask  = 0x8
)

// GetCh3 Set this bit to enable CHANNEL3 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldCh3Mask) != 0
}

// SetCh3 Set this bit to enable CHANNEL3 to start sending data synchronously with other enabled channels.
func (r *RegisterTxsimType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldCh3Mask)
	}
}

const (
	RegisterTxsimFieldEnShift = 4
	RegisterTxsimFieldEnMask  = 0x10
)

// GetEn This register is used to enable multiple of channels to start sending data synchronously.
func (r *RegisterTxsimType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxsimFieldEnMask) != 0
}

// SetEn This register is used to enable multiple of channels to start sending data synchronously.
func (r *RegisterTxsimType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxsimFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxsimFieldEnMask)
	}
}

// RegisterRefcntrstType RMT clock divider reset register
type RegisterRefcntrstType uint32

func (r *RegisterRefcntrstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRefcntrstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRefcntrstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRefcntrstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRefcntrstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRefcntrstFieldCh0Shift = 0
	RegisterRefcntrstFieldCh0Mask  = 0x1
)

// GetCh0 This register is used to reset the clock divider of CHANNEL0.
func (r *RegisterRefcntrstType) GetCh0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRefcntrstFieldCh0Mask) != 0
}

// SetCh0 This register is used to reset the clock divider of CHANNEL0.
func (r *RegisterRefcntrstType) SetCh0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRefcntrstFieldCh0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRefcntrstFieldCh0Mask)
	}
}

const (
	RegisterRefcntrstFieldCh1Shift = 1
	RegisterRefcntrstFieldCh1Mask  = 0x2
)

// GetCh1 This register is used to reset the clock divider of CHANNEL1.
func (r *RegisterRefcntrstType) GetCh1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRefcntrstFieldCh1Mask) != 0
}

// SetCh1 This register is used to reset the clock divider of CHANNEL1.
func (r *RegisterRefcntrstType) SetCh1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRefcntrstFieldCh1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRefcntrstFieldCh1Mask)
	}
}

const (
	RegisterRefcntrstFieldCh2Shift = 2
	RegisterRefcntrstFieldCh2Mask  = 0x4
)

// GetCh2 This register is used to reset the clock divider of CHANNEL2.
func (r *RegisterRefcntrstType) GetCh2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRefcntrstFieldCh2Mask) != 0
}

// SetCh2 This register is used to reset the clock divider of CHANNEL2.
func (r *RegisterRefcntrstType) SetCh2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRefcntrstFieldCh2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRefcntrstFieldCh2Mask)
	}
}

const (
	RegisterRefcntrstFieldCh3Shift = 3
	RegisterRefcntrstFieldCh3Mask  = 0x8
)

// GetCh3 This register is used to reset the clock divider of CHANNEL3.
func (r *RegisterRefcntrstType) GetCh3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRefcntrstFieldCh3Mask) != 0
}

// SetCh3 This register is used to reset the clock divider of CHANNEL3.
func (r *RegisterRefcntrstType) SetCh3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRefcntrstFieldCh3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRefcntrstFieldCh3Mask)
	}
}

// RegisterChrxcarrierrmType Channel %s carrier remove register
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

// GetCarrierlowthres The low level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_LOW_THRES_CH%s + 1) for channel %s.
func (r *RegisterChrxcarrierrmType) GetCarrierlowthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxcarrierrmFieldCarrierlowthresMask) >> RegisterChrxcarrierrmFieldCarrierlowthresShift)
}

// SetCarrierlowthres The low level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_LOW_THRES_CH%s + 1) for channel %s.
func (r *RegisterChrxcarrierrmType) SetCarrierlowthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxcarrierrmFieldCarrierlowthresMask)|(uint32(value)<<RegisterChrxcarrierrmFieldCarrierlowthresShift))
}

const (
	RegisterChrxcarrierrmFieldCarrierhighthresShift = 16
	RegisterChrxcarrierrmFieldCarrierhighthresMask  = 0xffff0000
)

// GetCarrierhighthres The high level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_HIGH_THRES_CH%s + 1) for channel %s.
func (r *RegisterChrxcarrierrmType) GetCarrierhighthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxcarrierrmFieldCarrierhighthresMask) >> RegisterChrxcarrierrmFieldCarrierhighthresShift)
}

// SetCarrierhighthres The high level period in a carrier modulation mode is (REG_RMT_REG_CARRIER_HIGH_THRES_CH%s + 1) for channel %s.
func (r *RegisterChrxcarrierrmType) SetCarrierhighthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxcarrierrmFieldCarrierhighthresMask)|(uint32(value)<<RegisterChrxcarrierrmFieldCarrierhighthresShift))
}

// RegisterDateType RMT version register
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
