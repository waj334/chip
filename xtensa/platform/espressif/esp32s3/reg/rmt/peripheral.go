//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package rmt

import (
	"unsafe"
	"volatile"
)

var (
	Rmt = (*_rmt)(unsafe.Pointer(uintptr(0x60016000)))
)

type _rmt struct {
	Chdata        [8]RegisterChdataType
	Chtxconf0     [4]RegisterChtxconf0Type
	Chrxconf0     [4]RegisterChrxconf0Type
	_             [16]byte
	Chtxstatus    [4]RegisterChtxstatusType
	Chrxstatus    [4]RegisterChrxstatusType
	Intraw        RegisterIntrawType
	Intst         RegisterIntstType
	Intena        RegisterIntenaType
	Intclr        RegisterIntclrType
	Chcarrierduty [4]RegisterChcarrierdutyType
	Chrxcarrierrm [4]RegisterChrxcarrierrmType
	Chtxlim       [4]RegisterChtxlimType
	Chrxlim       [4]RegisterChrxlimType
	Sysconf       RegisterSysconfType
	Txsim         RegisterTxsimType
	Refcntrst     RegisterRefcntrstType
	Date          RegisterDateType
}

func (p *_rmt) Chrxconf1() *RegisterChrxconf1Type {
	return (*RegisterChrxconf1Type)(unsafe.Add(unsafe.Pointer(p), 0x34))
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

// GetData Read and write data for channel %s via APB FIFO.
func (r *RegisterChdataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdataFieldDataMask) >> RegisterChdataFieldDataShift)
}

// SetData Read and write data for channel %s via APB FIFO.
func (r *RegisterChdataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChdataFieldDataMask)|(uint32(value)<<RegisterChdataFieldDataShift))
}

// RegisterChtxconf0Type Channel %s configure register 0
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChtxconf0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)&^mask)
}

func (r *RegisterChtxconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChtxconf0FieldTxstartShift = 0
	RegisterChtxconf0FieldTxstartMask  = 0x1
)

// SetTxstart Set this bit to start sending data on CHANNEL%s.
//
// SetTxstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetTxstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldTxstartMask)
}

const (
	RegisterChtxconf0FieldMemrdrstShift = 1
	RegisterChtxconf0FieldMemrdrstMask  = 0x2
)

// SetMemrdrst Set this bit to reset read ram address for CHANNEL%s by accessing transmitter.
//
// SetMemrdrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetMemrdrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldMemrdrstMask)
}

const (
	RegisterChtxconf0FieldApbmemrstShift = 2
	RegisterChtxconf0FieldApbmemrstMask  = 0x4
)

// SetApbmemrst Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.
//
// SetApbmemrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetApbmemrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldApbmemrstMask)
}

const (
	RegisterChtxconf0FieldTxcontimodeShift = 3
	RegisterChtxconf0FieldTxcontimodeMask  = 0x8
)

// GetTxcontimode Set this bit to restart transmission from the first data to the last data in CHANNEL%s.
func (r *RegisterChtxconf0Type) GetTxcontimode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldTxcontimodeMask) != 0
}

// SetTxcontimode Set this bit to restart transmission from the first data to the last data in CHANNEL%s.
func (r *RegisterChtxconf0Type) SetTxcontimode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff70)|RegisterChtxconf0FieldTxcontimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff70)&^RegisterChtxconf0FieldTxcontimodeMask)
	}
}

const (
	RegisterChtxconf0FieldMemtxwrapenShift = 4
	RegisterChtxconf0FieldMemtxwrapenMask  = 0x10
)

// GetMemtxwrapen This is the channel %s enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.
func (r *RegisterChtxconf0Type) GetMemtxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldMemtxwrapenMask) != 0
}

// SetMemtxwrapen This is the channel %s enable bit for wraparound mode: it will resume sending at the start when the data to be sent is more than its memory size.
func (r *RegisterChtxconf0Type) SetMemtxwrapen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff68)|RegisterChtxconf0FieldMemtxwrapenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff68)&^RegisterChtxconf0FieldMemtxwrapenMask)
	}
}

const (
	RegisterChtxconf0FieldIdleoutlvShift = 5
	RegisterChtxconf0FieldIdleoutlvMask  = 0x20
)

// GetIdleoutlv This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.
func (r *RegisterChtxconf0Type) GetIdleoutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldIdleoutlvMask) != 0
}

// SetIdleoutlv This bit configures the level of output signal in CHANNEL%s when the latter is in IDLE state.
func (r *RegisterChtxconf0Type) SetIdleoutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff58)|RegisterChtxconf0FieldIdleoutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff58)&^RegisterChtxconf0FieldIdleoutlvMask)
	}
}

const (
	RegisterChtxconf0FieldIdleoutenShift = 6
	RegisterChtxconf0FieldIdleoutenMask  = 0x40
)

// GetIdleouten This is the output enable-control bit for CHANNEL%s in IDLE state.
func (r *RegisterChtxconf0Type) GetIdleouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldIdleoutenMask) != 0
}

// SetIdleouten This is the output enable-control bit for CHANNEL%s in IDLE state.
func (r *RegisterChtxconf0Type) SetIdleouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff38)|RegisterChtxconf0FieldIdleoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff38)&^RegisterChtxconf0FieldIdleoutenMask)
	}
}

const (
	RegisterChtxconf0FieldTxstopShift = 7
	RegisterChtxconf0FieldTxstopMask  = 0x80
)

// GetTxstop Set this bit to stop the transmitter of CHANNEL%s sending data out.
func (r *RegisterChtxconf0Type) GetTxstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldTxstopMask) != 0
}

// SetTxstop Set this bit to stop the transmitter of CHANNEL%s sending data out.
//
// SetTxstop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetTxstop() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldTxstopMask)
}

const (
	RegisterChtxconf0FieldDivcntShift = 8
	RegisterChtxconf0FieldDivcntMask  = 0xff00
)

// GetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChtxconf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldDivcntMask) >> RegisterChtxconf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChtxconf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f0078)|(uint32(value)<<RegisterChtxconf0FieldDivcntShift))
}

const (
	RegisterChtxconf0FieldMemsizeShift = 16
	RegisterChtxconf0FieldMemsizeMask  = 0xf0000
)

// GetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChtxconf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldMemsizeMask) >> RegisterChtxconf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChtxconf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x70ff78)|(uint32(value)<<RegisterChtxconf0FieldMemsizeShift))
}

const (
	RegisterChtxconf0FieldCarriereffenShift = 20
	RegisterChtxconf0FieldCarriereffenMask  = 0x100000
)

// GetCarriereffen 1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.
func (r *RegisterChtxconf0Type) GetCarriereffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarriereffenMask) != 0
}

// SetCarriereffen 1: Add carrier modulation on the output signal only at the send data state for CHANNEL%s. 0: Add carrier modulation on the output signal at all state for CHANNEL%s. Only valid when RMT_CARRIER_EN_CH%s is 1.
func (r *RegisterChtxconf0Type) SetCarriereffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6fff78)|RegisterChtxconf0FieldCarriereffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6fff78)&^RegisterChtxconf0FieldCarriereffenMask)
	}
}

const (
	RegisterChtxconf0FieldCarrierenShift = 21
	RegisterChtxconf0FieldCarrierenMask  = 0x200000
)

// GetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
func (r *RegisterChtxconf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
func (r *RegisterChtxconf0Type) SetCarrieren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5fff78)|RegisterChtxconf0FieldCarrierenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5fff78)&^RegisterChtxconf0FieldCarrierenMask)
	}
}

const (
	RegisterChtxconf0FieldCarrieroutlvShift = 22
	RegisterChtxconf0FieldCarrieroutlvMask  = 0x400000
)

// GetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChtxconf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxconf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChtxconf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fff78)|RegisterChtxconf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fff78)&^RegisterChtxconf0FieldCarrieroutlvMask)
	}
}

const (
	RegisterChtxconf0FieldAfiforstShift = 23
	RegisterChtxconf0FieldAfiforstMask  = 0x800000
)

// SetAfiforst Reserved
//
// SetAfiforst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetAfiforst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldAfiforstMask)
}

const (
	RegisterChtxconf0FieldConfupdateShift = 24
	RegisterChtxconf0FieldConfupdateMask  = 0x1000000
)

// SetConfupdate synchronization bit for CHANNEL%s
//
// SetConfupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxconf0Type) SetConfupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fff78)|RegisterChtxconf0FieldConfupdateMask)
}

// RegisterChrxconf0Type Channel %s configure register 0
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

// GetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChrxconf0Type) GetDivcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldDivcntMask) >> RegisterChrxconf0FieldDivcntShift)
}

// SetDivcnt This register is used to configure the divider for clock of CHANNEL%s.
func (r *RegisterChrxconf0Type) SetDivcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldDivcntMask)|(uint32(value)<<RegisterChrxconf0FieldDivcntShift))
}

const (
	RegisterChrxconf0FieldIdlethresShift = 8
	RegisterChrxconf0FieldIdlethresMask  = 0x7fff00
)

// GetIdlethres When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.
func (r *RegisterChrxconf0Type) GetIdlethres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldIdlethresMask) >> RegisterChrxconf0FieldIdlethresShift)
}

// SetIdlethres When no edge is detected on the input signal and continuous clock cycles is longer than this register value, received process is finished.
func (r *RegisterChrxconf0Type) SetIdlethres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldIdlethresMask)|(uint32(value)<<RegisterChrxconf0FieldIdlethresShift))
}

const (
	RegisterChrxconf0FieldMemsizeShift = 24
	RegisterChrxconf0FieldMemsizeMask  = 0xf000000
)

// GetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChrxconf0Type) GetMemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldMemsizeMask) >> RegisterChrxconf0FieldMemsizeShift)
}

// SetMemsize This register is used to configure the maximum size of memory allocated to CHANNEL%s.
func (r *RegisterChrxconf0Type) SetMemsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldMemsizeMask)|(uint32(value)<<RegisterChrxconf0FieldMemsizeShift))
}

const (
	RegisterChrxconf0FieldCarrierenShift = 28
	RegisterChrxconf0FieldCarrierenMask  = 0x10000000
)

// GetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
func (r *RegisterChrxconf0Type) GetCarrieren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldCarrierenMask) != 0
}

// SetCarrieren This is the carrier modulation enable-control bit for CHANNEL%s. 1: Add carrier modulation in the output signal. 0: No carrier modulation in sig_out.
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

// GetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChrxconf0Type) GetCarrieroutlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf0FieldCarrieroutlvMask) != 0
}

// SetCarrieroutlv This bit is used to configure the position of carrier wave for CHANNEL%s. 1'h0: add carrier wave on low level. 1'h1: add carrier wave on high level.
func (r *RegisterChrxconf0Type) SetCarrieroutlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChrxconf0FieldCarrieroutlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChrxconf0FieldCarrieroutlvMask)
	}
}

// RegisterChrxconf1Type Channel %s configure register 1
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

// GetRxen Set this bit to enable receiver to receive data on CHANNEL%s.
func (r *RegisterChrxconf1Type) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxenMask) != 0
}

// SetRxen Set this bit to enable receiver to receive data on CHANNEL%s.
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

// SetMemwrrst Set this bit to reset write ram address for CHANNEL%s by accessing receiver.
//
// SetMemwrrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetMemwrrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldMemwrrstMask)
}

const (
	RegisterChrxconf1FieldApbmemrstShift = 2
	RegisterChrxconf1FieldApbmemrstMask  = 0x4
)

// SetApbmemrst Set this bit to reset W/R ram address for CHANNEL%s by accessing apb fifo.
//
// SetApbmemrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetApbmemrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldApbmemrstMask)
}

const (
	RegisterChrxconf1FieldMemownerShift = 3
	RegisterChrxconf1FieldMemownerMask  = 0x8
)

// GetMemowner This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: APB bus is using the ram.
func (r *RegisterChrxconf1Type) GetMemowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldMemownerMask) != 0
}

// SetMemowner This register marks the ownership of CHANNEL%s's ram block. 1'h1: Receiver is using the ram. 1'h0: APB bus is using the ram.
//
// SetMemowner sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetMemowner() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldMemownerMask)
}

const (
	RegisterChrxconf1FieldRxfilterenShift = 4
	RegisterChrxconf1FieldRxfilterenMask  = 0x10
)

// GetRxfilteren This is the receive filter's enable bit for CHANNEL%s.
func (r *RegisterChrxconf1Type) GetRxfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxfilterenMask) != 0
}

// SetRxfilteren This is the receive filter's enable bit for CHANNEL%s.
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

// GetRxfilterthres Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).
func (r *RegisterChrxconf1Type) GetRxfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldRxfilterthresMask) >> RegisterChrxconf1FieldRxfilterthresShift)
}

// SetRxfilterthres Ignores the input pulse when its width is smaller than this register value in APB clock periods (in receive mode).
func (r *RegisterChrxconf1Type) SetRxfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2011)|(uint32(value)<<RegisterChrxconf1FieldRxfilterthresShift))
}

const (
	RegisterChrxconf1FieldMemrxwrapenShift = 13
	RegisterChrxconf1FieldMemrxwrapenMask  = 0x2000
)

// GetMemrxwrapen This is the channel %s enable bit for wraparound mode: it will resume receiving at the start when the data to be received is more than its memory size.
func (r *RegisterChrxconf1Type) GetMemrxwrapen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxconf1FieldMemrxwrapenMask) != 0
}

// SetMemrxwrapen This is the channel %s enable bit for wraparound mode: it will resume receiving at the start when the data to be received is more than its memory size.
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

// SetAfiforst Reserved
//
// SetAfiforst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetAfiforst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldAfiforstMask)
}

const (
	RegisterChrxconf1FieldConfupdateShift = 15
	RegisterChrxconf1FieldConfupdateMask  = 0x8000
)

// SetConfupdate synchronization bit for CHANNEL%s
//
// SetConfupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChrxconf1Type) SetConfupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ff1)|RegisterChrxconf1FieldConfupdateMask)
}

// RegisterChtxstatusType Channel %s status register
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
	RegisterChtxstatusFieldMemraddrexMask  = 0x3ff
)

// GetMemraddrex This register records the memory address offset when transmitter of CHANNEL%s is using the RAM.
func (r *RegisterChtxstatusType) GetMemraddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldMemraddrexMask) >> RegisterChtxstatusFieldMemraddrexShift)
}

const (
	RegisterChtxstatusFieldApbmemwaddrShift = 11
	RegisterChtxstatusFieldApbmemwaddrMask  = 0x1ff800
)

// GetApbmemwaddr This register records the memory address offset when writes RAM over APB bus.
func (r *RegisterChtxstatusType) GetApbmemwaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemwaddrMask) >> RegisterChtxstatusFieldApbmemwaddrShift)
}

const (
	RegisterChtxstatusFieldStateShift = 22
	RegisterChtxstatusFieldStateMask  = 0x1c00000
)

// GetState This register records the FSM status of CHANNEL%s.
func (r *RegisterChtxstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldStateMask) >> RegisterChtxstatusFieldStateShift)
}

const (
	RegisterChtxstatusFieldMememptyShift = 25
	RegisterChtxstatusFieldMememptyMask  = 0x2000000
)

// GetMemempty This status bit will be set when the data to be set is more than memory size and the wraparound mode is disabled.
func (r *RegisterChtxstatusType) GetMemempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldMememptyMask) != 0
}

const (
	RegisterChtxstatusFieldApbmemwrerrShift = 26
	RegisterChtxstatusFieldApbmemwrerrMask  = 0x4000000
)

// GetApbmemwrerr This status bit will be set if the offset address out of memory size when writes via APB bus.
func (r *RegisterChtxstatusType) GetApbmemwrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxstatusFieldApbmemwrerrMask) != 0
}

// RegisterChrxstatusType Channel %s status register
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
	RegisterChrxstatusFieldMemwaddrexMask  = 0x3ff
)

// GetMemwaddrex This register records the memory address offset when receiver of CHANNEL%s is using the RAM.
func (r *RegisterChrxstatusType) GetMemwaddrex() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemwaddrexMask) >> RegisterChrxstatusFieldMemwaddrexShift)
}

const (
	RegisterChrxstatusFieldApbmemraddrShift = 11
	RegisterChrxstatusFieldApbmemraddrMask  = 0x1ff800
)

// GetApbmemraddr This register records the memory address offset when reads RAM over APB bus.
func (r *RegisterChrxstatusType) GetApbmemraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldApbmemraddrMask) >> RegisterChrxstatusFieldApbmemraddrShift)
}

const (
	RegisterChrxstatusFieldStateShift = 22
	RegisterChrxstatusFieldStateMask  = 0x1c00000
)

// GetState This register records the FSM status of CHANNEL%s.
func (r *RegisterChrxstatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldStateMask) >> RegisterChrxstatusFieldStateShift)
}

const (
	RegisterChrxstatusFieldMemownererrShift = 25
	RegisterChrxstatusFieldMemownererrMask  = 0x2000000
)

// GetMemownererr This status bit will be set when the ownership of memory block is wrong.
func (r *RegisterChrxstatusType) GetMemownererr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemownererrMask) != 0
}

const (
	RegisterChrxstatusFieldMemfullShift = 26
	RegisterChrxstatusFieldMemfullMask  = 0x4000000
)

// GetMemfull This status bit will be set if the receiver receives more data than the memory size.
func (r *RegisterChrxstatusType) GetMemfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldMemfullMask) != 0
}

const (
	RegisterChrxstatusFieldApbmemrderrShift = 27
	RegisterChrxstatusFieldApbmemrderrMask  = 0x8000000
)

// GetApbmemrderr This status bit will be set if the offset address out of memory size when reads via APB bus.
func (r *RegisterChrxstatusType) GetApbmemrderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChrxstatusFieldApbmemrderrMask) != 0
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

// SetChtxend The interrupt raw bit for CHANNEL%s. Triggered when transmission done.
func (r *RegisterIntrawType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxendMask)
	}
}

const (
	RegisterIntrawFieldChtxerrShift = 4
	RegisterIntrawFieldChtxerrMask  = 0x10
)

// GetChtxerr The interrupt raw bit for CHANNEL%s. Triggered when error occurs.
func (r *RegisterIntrawType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxerrMask) != 0
}

// SetChtxerr The interrupt raw bit for CHANNEL%s. Triggered when error occurs.
func (r *RegisterIntrawType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxerrMask)
	}
}

const (
	RegisterIntrawFieldChtxthreventShift = 8
	RegisterIntrawFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent The interrupt raw bit for CHANNEL%s. Triggered when transmitter sent more data than configured value.
func (r *RegisterIntrawType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxthreventMask) != 0
}

// SetChtxthrevent The interrupt raw bit for CHANNEL%s. Triggered when transmitter sent more data than configured value.
func (r *RegisterIntrawType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxthreventMask)
	}
}

const (
	RegisterIntrawFieldChtxloopShift = 12
	RegisterIntrawFieldChtxloopMask  = 0x1000
)

// GetChtxloop The interrupt raw bit for CHANNEL%s. Triggered when the loop count reaches the configured threshold value.
func (r *RegisterIntrawType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChtxloopMask) != 0
}

// SetChtxloop The interrupt raw bit for CHANNEL%s. Triggered when the loop count reaches the configured threshold value.
func (r *RegisterIntrawType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChtxloopMask)
	}
}

const (
	RegisterIntrawFieldChrxendShift = 16
	RegisterIntrawFieldChrxendMask  = 0x10000
)

// GetChrxend The interrupt raw bit for CHANNEL4. Triggered when reception done.
func (r *RegisterIntrawType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxendMask) != 0
}

// SetChrxend The interrupt raw bit for CHANNEL4. Triggered when reception done.
func (r *RegisterIntrawType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxendMask)
	}
}

const (
	RegisterIntrawFieldChrxerrShift = 20
	RegisterIntrawFieldChrxerrMask  = 0x100000
)

// GetChrxerr The interrupt raw bit for CHANNEL4. Triggered when error occurs.
func (r *RegisterIntrawType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxerrMask) != 0
}

// SetChrxerr The interrupt raw bit for CHANNEL4. Triggered when error occurs.
func (r *RegisterIntrawType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxerrMask)
	}
}

const (
	RegisterIntrawFieldChrxthreventShift = 24
	RegisterIntrawFieldChrxthreventMask  = 0x1000000
)

// GetChrxthrevent The interrupt raw bit for CHANNEL4. Triggered when receiver receive more data than configured value.
func (r *RegisterIntrawType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldChrxthreventMask) != 0
}

// SetChrxthrevent The interrupt raw bit for CHANNEL4. Triggered when receiver receive more data than configured value.
func (r *RegisterIntrawType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldChrxthreventMask)
	}
}

const (
	RegisterIntrawFieldTxch3dmaaccessfailShift = 28
	RegisterIntrawFieldTxch3dmaaccessfailMask  = 0x10000000
)

// GetTxch3dmaaccessfail The interrupt raw bit for CHANNEL3. Triggered when dma accessing CHANNEL3 fails.
func (r *RegisterIntrawType) GetTxch3dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxch3dmaaccessfailMask) != 0
}

// SetTxch3dmaaccessfail The interrupt raw bit for CHANNEL3. Triggered when dma accessing CHANNEL3 fails.
func (r *RegisterIntrawType) SetTxch3dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTxch3dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTxch3dmaaccessfailMask)
	}
}

const (
	RegisterIntrawFieldRxch7dmaaccessfailShift = 29
	RegisterIntrawFieldRxch7dmaaccessfailMask  = 0x20000000
)

// GetRxch7dmaaccessfail The interrupt raw bit for CHANNEL7. Triggered when dma accessing CHANNEL7 fails.
func (r *RegisterIntrawType) GetRxch7dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxch7dmaaccessfailMask) != 0
}

// SetRxch7dmaaccessfail The interrupt raw bit for CHANNEL7. Triggered when dma accessing CHANNEL7 fails.
func (r *RegisterIntrawType) SetRxch7dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldRxch7dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldRxch7dmaaccessfailMask)
	}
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
	RegisterIntstFieldChtxerrShift = 4
	RegisterIntstFieldChtxerrMask  = 0x10
)

// GetChtxerr The masked interrupt status bit for CH%s_ERR_INT.
func (r *RegisterIntstType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxerrMask) != 0
}

const (
	RegisterIntstFieldChtxthreventShift = 8
	RegisterIntstFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent The masked interrupt status bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntstType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxthreventMask) != 0
}

const (
	RegisterIntstFieldChtxloopShift = 12
	RegisterIntstFieldChtxloopMask  = 0x1000
)

// GetChtxloop The masked interrupt status bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntstType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChtxloopMask) != 0
}

const (
	RegisterIntstFieldChrxendShift = 16
	RegisterIntstFieldChrxendMask  = 0x10000
)

// GetChrxend The masked interrupt status bit for CH4_RX_END_INT.
func (r *RegisterIntstType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxendMask) != 0
}

const (
	RegisterIntstFieldChrxerrShift = 20
	RegisterIntstFieldChrxerrMask  = 0x100000
)

// GetChrxerr The masked interrupt status bit for CH4_ERR_INT.
func (r *RegisterIntstType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxerrMask) != 0
}

const (
	RegisterIntstFieldChrxthreventShift = 24
	RegisterIntstFieldChrxthreventMask  = 0x1000000
)

// GetChrxthrevent The masked interrupt status bit for CH4_RX_THR_EVENT_INT.
func (r *RegisterIntstType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldChrxthreventMask) != 0
}

const (
	RegisterIntstFieldTxch3dmaaccessfailShift = 28
	RegisterIntstFieldTxch3dmaaccessfailMask  = 0x10000000
)

// GetTxch3dmaaccessfail The masked interrupt status bit for CH3_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntstType) GetTxch3dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxch3dmaaccessfailMask) != 0
}

const (
	RegisterIntstFieldRxch7dmaaccessfailShift = 29
	RegisterIntstFieldRxch7dmaaccessfailMask  = 0x20000000
)

// GetRxch7dmaaccessfail The masked interrupt status bit for CH7_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntstType) GetRxch7dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxch7dmaaccessfailMask) != 0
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

// GetChtxend The interrupt enable bit for CH%s_TX_END_INT.
func (r *RegisterIntenaType) GetChtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxendMask) != 0
}

// SetChtxend The interrupt enable bit for CH%s_TX_END_INT.
func (r *RegisterIntenaType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxendMask)
	}
}

const (
	RegisterIntenaFieldChtxerrShift = 4
	RegisterIntenaFieldChtxerrMask  = 0x10
)

// GetChtxerr The interrupt enable bit for CH%s_ERR_INT.
func (r *RegisterIntenaType) GetChtxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxerrMask) != 0
}

// SetChtxerr The interrupt enable bit for CH%s_ERR_INT.
func (r *RegisterIntenaType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxerrMask)
	}
}

const (
	RegisterIntenaFieldChtxthreventShift = 8
	RegisterIntenaFieldChtxthreventMask  = 0x100
)

// GetChtxthrevent The interrupt enable bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntenaType) GetChtxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxthreventMask) != 0
}

// SetChtxthrevent The interrupt enable bit for CH%s_TX_THR_EVENT_INT.
func (r *RegisterIntenaType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxthreventMask)
	}
}

const (
	RegisterIntenaFieldChtxloopShift = 12
	RegisterIntenaFieldChtxloopMask  = 0x1000
)

// GetChtxloop The interrupt enable bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntenaType) GetChtxloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChtxloopMask) != 0
}

// SetChtxloop The interrupt enable bit for CH%s_TX_LOOP_INT.
func (r *RegisterIntenaType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChtxloopMask)
	}
}

const (
	RegisterIntenaFieldChrxendShift = 16
	RegisterIntenaFieldChrxendMask  = 0x10000
)

// GetChrxend The interrupt enable bit for CH4_RX_END_INT.
func (r *RegisterIntenaType) GetChrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxendMask) != 0
}

// SetChrxend The interrupt enable bit for CH4_RX_END_INT.
func (r *RegisterIntenaType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxendMask)
	}
}

const (
	RegisterIntenaFieldChrxerrShift = 20
	RegisterIntenaFieldChrxerrMask  = 0x100000
)

// GetChrxerr The interrupt enable bit for CH4_ERR_INT.
func (r *RegisterIntenaType) GetChrxerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxerrMask) != 0
}

// SetChrxerr The interrupt enable bit for CH4_ERR_INT.
func (r *RegisterIntenaType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxerrMask)
	}
}

const (
	RegisterIntenaFieldChrxthreventShift = 24
	RegisterIntenaFieldChrxthreventMask  = 0x1000000
)

// GetChrxthrevent The interrupt enable bit for CH4_RX_THR_EVENT_INT.
func (r *RegisterIntenaType) GetChrxthrevent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldChrxthreventMask) != 0
}

// SetChrxthrevent The interrupt enable bit for CH4_RX_THR_EVENT_INT.
func (r *RegisterIntenaType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldChrxthreventMask)
	}
}

const (
	RegisterIntenaFieldTxch3dmaaccessfailShift = 28
	RegisterIntenaFieldTxch3dmaaccessfailMask  = 0x10000000
)

// GetTxch3dmaaccessfail The interrupt enable bit for CH3_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntenaType) GetTxch3dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxch3dmaaccessfailMask) != 0
}

// SetTxch3dmaaccessfail The interrupt enable bit for CH3_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntenaType) SetTxch3dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxch3dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxch3dmaaccessfailMask)
	}
}

const (
	RegisterIntenaFieldRxch7dmaaccessfailShift = 29
	RegisterIntenaFieldRxch7dmaaccessfailMask  = 0x20000000
)

// GetRxch7dmaaccessfail The interrupt enable bit for CH7_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntenaType) GetRxch7dmaaccessfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxch7dmaaccessfailMask) != 0
}

// SetRxch7dmaaccessfail The interrupt enable bit for CH7_DMA_ACCESS_FAIL_INT.
func (r *RegisterIntenaType) SetRxch7dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxch7dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxch7dmaaccessfailMask)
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

// SetChtxend Set this bit to clear theCH%s_TX_END_INT interrupt.
func (r *RegisterIntclrType) SetChtxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxendMask)
	}
}

const (
	RegisterIntclrFieldChtxerrShift = 4
	RegisterIntclrFieldChtxerrMask  = 0x10
)

// SetChtxerr Set this bit to clear theCH%s_ERR_INT interrupt.
func (r *RegisterIntclrType) SetChtxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxerrMask)
	}
}

const (
	RegisterIntclrFieldChtxthreventShift = 8
	RegisterIntclrFieldChtxthreventMask  = 0x100
)

// SetChtxthrevent Set this bit to clear theCH%s_TX_THR_EVENT_INT interrupt.
func (r *RegisterIntclrType) SetChtxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxthreventMask)
	}
}

const (
	RegisterIntclrFieldChtxloopShift = 12
	RegisterIntclrFieldChtxloopMask  = 0x1000
)

// SetChtxloop Set this bit to clear theCH%s_TX_LOOP_INT interrupt.
func (r *RegisterIntclrType) SetChtxloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChtxloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChtxloopMask)
	}
}

const (
	RegisterIntclrFieldChrxendShift = 16
	RegisterIntclrFieldChrxendMask  = 0x10000
)

// SetChrxend Set this bit to clear theCH4_RX_END_INT interrupt.
func (r *RegisterIntclrType) SetChrxend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxendMask)
	}
}

const (
	RegisterIntclrFieldChrxerrShift = 20
	RegisterIntclrFieldChrxerrMask  = 0x100000
)

// SetChrxerr Set this bit to clear theCH4_ERR_INT interrupt.
func (r *RegisterIntclrType) SetChrxerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxerrMask)
	}
}

const (
	RegisterIntclrFieldChrxthreventShift = 24
	RegisterIntclrFieldChrxthreventMask  = 0x1000000
)

// SetChrxthrevent Set this bit to clear theCH4_RX_THR_EVENT_INT interrupt.
func (r *RegisterIntclrType) SetChrxthrevent(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldChrxthreventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldChrxthreventMask)
	}
}

const (
	RegisterIntclrFieldTxch3dmaaccessfailShift = 28
	RegisterIntclrFieldTxch3dmaaccessfailMask  = 0x10000000
)

// SetTxch3dmaaccessfail Set this bit to clear the CH3_DMA_ACCESS_FAIL_INT interrupt.
func (r *RegisterIntclrType) SetTxch3dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxch3dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxch3dmaaccessfailMask)
	}
}

const (
	RegisterIntclrFieldRxch7dmaaccessfailShift = 29
	RegisterIntclrFieldRxch7dmaaccessfailMask  = 0x20000000
)

// SetRxch7dmaaccessfail Set this bit to clear the CH7_DMA_ACCESS_FAIL_INT interrupt.
func (r *RegisterIntclrType) SetRxch7dmaaccessfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxch7dmaaccessfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxch7dmaaccessfailMask)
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

// RegisterChtxlimType Channel %s Tx event configuration register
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2fffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChtxlimType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2fffff)&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2ffe00)|(uint32(value)<<RegisterChtxlimFieldTxlimShift))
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2801ff)|(uint32(value)<<RegisterChtxlimFieldTxloopnumShift))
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
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x27ffff)|RegisterChtxlimFieldTxloopcntenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x27ffff)&^RegisterChtxlimFieldTxloopcntenMask)
	}
}

const (
	RegisterChtxlimFieldLoopcountresetShift = 20
	RegisterChtxlimFieldLoopcountresetMask  = 0x100000
)

// SetLoopcountreset This register is used to reset the loop count when tx_conti_mode is valid.
//
// SetLoopcountreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterChtxlimType) SetLoopcountreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2fffff)|RegisterChtxlimFieldLoopcountresetMask)
}

const (
	RegisterChtxlimFieldLoopstopenShift = 21
	RegisterChtxlimFieldLoopstopenMask  = 0x200000
)

// GetLoopstopen This bit is used to enable the loop send stop function after the loop counter counts to loop number for CHANNEL%s.
func (r *RegisterChtxlimType) GetLoopstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChtxlimFieldLoopstopenMask) != 0
}

// SetLoopstopen This bit is used to enable the loop send stop function after the loop counter counts to loop number for CHANNEL%s.
func (r *RegisterChtxlimType) SetLoopstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterChtxlimFieldLoopstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)&^RegisterChtxlimFieldLoopstopenMask)
	}
}

// RegisterChrxlimType Channel %s Rx event configuration register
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

// GetRxlim This register is used to configure the maximum entries that CHANNEL%s can receive.
func (r *RegisterChrxlimType) GetRxlim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChrxlimFieldRxlimMask) >> RegisterChrxlimFieldRxlimShift)
}

// SetRxlim This register is used to configure the maximum entries that CHANNEL%s can receive.
func (r *RegisterChrxlimType) SetRxlim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChrxlimFieldRxlimMask)|(uint32(value)<<RegisterChrxlimFieldRxlimShift))
}

// RegisterSysconfType RMT apb configuration register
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

// GetApbfifomask 1'h1: access memory directly. 1'h0: access memory by FIFO.
func (r *RegisterSysconfType) GetApbfifomask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldApbfifomaskMask) != 0
}

// SetApbfifomask 1'h1: access memory directly. 1'h0: access memory by FIFO.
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

// GetMemclkforceon Set this bit to enable the clock for RMT memory.
func (r *RegisterSysconfType) GetMemclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemclkforceonMask) != 0
}

// SetMemclkforceon Set this bit to enable the clock for RMT memory.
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

// GetMemforcepd Set this bit to power down RMT memory.
func (r *RegisterSysconfType) GetMemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemforcepdMask) != 0
}

// SetMemforcepd Set this bit to power down RMT memory.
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

// GetMemforcepu 1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.
func (r *RegisterSysconfType) GetMemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldMemforcepuMask) != 0
}

// SetMemforcepu 1: Disable RMT memory light sleep power down function. 0: Power down RMT memory when RMT is in light sleep mode.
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

// GetSclkdivnum the integral part of the fractional divisor
func (r *RegisterSysconfType) GetSclkdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivnumMask) >> RegisterSysconfFieldSclkdivnumShift)
}

// SetSclkdivnum the integral part of the fractional divisor
func (r *RegisterSysconfType) SetSclkdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivnumMask)|(uint32(value)<<RegisterSysconfFieldSclkdivnumShift))
}

const (
	RegisterSysconfFieldSclkdivaShift = 12
	RegisterSysconfFieldSclkdivaMask  = 0x3f000
)

// GetSclkdiva the numerator of the fractional part of the fractional divisor
func (r *RegisterSysconfType) GetSclkdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivaMask) >> RegisterSysconfFieldSclkdivaShift)
}

// SetSclkdiva the numerator of the fractional part of the fractional divisor
func (r *RegisterSysconfType) SetSclkdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivaMask)|(uint32(value)<<RegisterSysconfFieldSclkdivaShift))
}

const (
	RegisterSysconfFieldSclkdivbShift = 18
	RegisterSysconfFieldSclkdivbMask  = 0xfc0000
)

// GetSclkdivb the denominator of the fractional part of the fractional divisor
func (r *RegisterSysconfType) GetSclkdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkdivbMask) >> RegisterSysconfFieldSclkdivbShift)
}

// SetSclkdivb the denominator of the fractional part of the fractional divisor
func (r *RegisterSysconfType) SetSclkdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkdivbMask)|(uint32(value)<<RegisterSysconfFieldSclkdivbShift))
}

const (
	RegisterSysconfFieldSclkselShift = 24
	RegisterSysconfFieldSclkselMask  = 0x3000000
)

// GetSclksel choose the clock source of rmt_sclk. 1:CLK_80Mhz;2:CLK_8MHz; 2:XTAL
func (r *RegisterSysconfType) GetSclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkselMask) >> RegisterSysconfFieldSclkselShift)
}

// SetSclksel choose the clock source of rmt_sclk. 1:CLK_80Mhz;2:CLK_8MHz; 2:XTAL
func (r *RegisterSysconfType) SetSclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldSclkselMask)|(uint32(value)<<RegisterSysconfFieldSclkselShift))
}

const (
	RegisterSysconfFieldSclkactiveShift = 26
	RegisterSysconfFieldSclkactiveMask  = 0x4000000
)

// GetSclkactive rmt_sclk switch
func (r *RegisterSysconfType) GetSclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldSclkactiveMask) != 0
}

// SetSclkactive rmt_sclk switch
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

// GetClken RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers
func (r *RegisterSysconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysconfFieldClkenMask) != 0
}

// SetClken RMT register clock gate enable signal. 1: Power up the drive clock of registers. 0: Power down the drive clock of registers
func (r *RegisterSysconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysconfFieldClkenMask)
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
	RegisterRefcntrstFieldChShift = 0
	RegisterRefcntrstFieldChMask  = 0x1
)

// SetCh This register is used to reset the clock divider of CHANNEL%s.
//
// SetCh sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRefcntrstType) SetCh() {
	volatile.StoreUint32((*uint32)(r), RegisterRefcntrstFieldChMask)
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
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate This is the version register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the version register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
