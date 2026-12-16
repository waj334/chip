//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package spdif

import (
	"unsafe"
	"volatile"
)

var (
	Spdif = (*_spdif)(unsafe.Pointer(uintptr(0x40380000)))
)

type _spdif struct {
	Scr    RegisterScrType
	Srcd   RegisterSrcdType
	Srpc   RegisterSrpcType
	Sie    RegisterSieType
	Sic    RegisterSicType
	Srl    RegisterSrlType
	Srr    RegisterSrrType
	Srcsh  RegisterSrcshType
	Srcsl  RegisterSrcslType
	Sru    RegisterSruType
	Srq    RegisterSrqType
	Stl    RegisterStlType
	Str    RegisterStrType
	Stcsch RegisterStcschType
	Stcscl RegisterStcsclType
	_      [8]byte
	Srfm   RegisterSrfmType
	_      [8]byte
	Stc    RegisterStcType
}

func (p *_spdif) Sis() *RegisterSisType {
	return (*RegisterSisType)(unsafe.Add(unsafe.Pointer(p), 0x10))
}

// RegisterScrType SPDIF Configuration Register
type RegisterScrType uint32

func (r *RegisterScrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterScrFieldUsrc_selEnumType uint8

const (
	// RegisterScrFieldUsrcselEnumUsrc_sel_0 No embedded U channel
	RegisterScrFieldUsrcselEnumUsrc_sel_0 RegisterScrFieldUsrc_selEnumType = 0x0

	// RegisterScrFieldUsrcselEnumUsrc_sel_1 U channel from SPDIF receive block (CD mode)
	RegisterScrFieldUsrcselEnumUsrc_sel_1 RegisterScrFieldUsrc_selEnumType = 0x1

	// RegisterScrFieldUsrcselEnumUsrc_sel_3 U channel from on chip transmitter
	RegisterScrFieldUsrcselEnumUsrc_sel_3 RegisterScrFieldUsrc_selEnumType = 0x3

	RegisterScrFieldUsrcselShift = 0
	RegisterScrFieldUsrcselMask  = 0x3
)

// GetUsrcsel no description available
func (r *RegisterScrType) GetUsrcsel() RegisterScrFieldUsrc_selEnumType {
	return RegisterScrFieldUsrc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldUsrcselMask) >> RegisterScrFieldUsrcselShift)
}

// SetUsrcsel no description available
func (r *RegisterScrType) SetUsrcsel(value RegisterScrFieldUsrc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldUsrcselMask)|(uint32(value)<<RegisterScrFieldUsrcselShift))
}

type RegisterScrFieldTxselEnumType uint8

const (
	// RegisterScrFieldTxselEnumTxsel_0 Off and output 0
	RegisterScrFieldTxselEnumTxsel_0 RegisterScrFieldTxselEnumType = 0x0

	// RegisterScrFieldTxselEnumTxsel_1 Feed-through SPDIFIN
	RegisterScrFieldTxselEnumTxsel_1 RegisterScrFieldTxselEnumType = 0x1

	// RegisterScrFieldTxselEnumTxsel_5 Tx Normal operation
	RegisterScrFieldTxselEnumTxsel_5 RegisterScrFieldTxselEnumType = 0x5

	RegisterScrFieldTxselShift = 2
	RegisterScrFieldTxselMask  = 0x1c
)

// GetTxsel no description available
func (r *RegisterScrType) GetTxsel() RegisterScrFieldTxselEnumType {
	return RegisterScrFieldTxselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldTxselMask) >> RegisterScrFieldTxselShift)
}

// SetTxsel no description available
func (r *RegisterScrType) SetTxsel(value RegisterScrFieldTxselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldTxselMask)|(uint32(value)<<RegisterScrFieldTxselShift))
}

type RegisterScrFieldValctrlEnumType bool

const (
	// RegisterScrFieldValctrlEnumValctrl_0 Outgoing Validity always set
	RegisterScrFieldValctrlEnumValctrl_0 RegisterScrFieldValctrlEnumType = false

	// RegisterScrFieldValctrlEnumValctrl_1 Outgoing Validity always clear
	RegisterScrFieldValctrlEnumValctrl_1 RegisterScrFieldValctrlEnumType = true

	RegisterScrFieldValctrlShift = 5
	RegisterScrFieldValctrlMask  = 0x20
)

// GetValctrl no description available
func (r *RegisterScrType) GetValctrl() RegisterScrFieldValctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldValctrlMask) != 0
}

// SetValctrl no description available
func (r *RegisterScrType) SetValctrl(value RegisterScrFieldValctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldValctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldValctrlMask)
	}
}

const (
	RegisterScrFieldDmatxenShift = 8
	RegisterScrFieldDmatxenMask  = 0x100
)

// GetDmatxen DMA Transmit Request Enable (Tx FIFO empty)
func (r *RegisterScrType) GetDmatxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldDmatxenMask) != 0
}

// SetDmatxen DMA Transmit Request Enable (Tx FIFO empty)
func (r *RegisterScrType) SetDmatxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldDmatxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldDmatxenMask)
	}
}

const (
	RegisterScrFieldDmarxenShift = 9
	RegisterScrFieldDmarxenMask  = 0x200
)

// GetDmarxen DMA Receive Request Enable (RX FIFO full)
func (r *RegisterScrType) GetDmarxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldDmarxenMask) != 0
}

// SetDmarxen DMA Receive Request Enable (RX FIFO full)
func (r *RegisterScrType) SetDmarxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldDmarxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldDmarxenMask)
	}
}

type RegisterScrFieldTxfifo_ctrlEnumType uint8

const (
	// RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_0 Send out digital zero on SPDIF Tx
	RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_0 RegisterScrFieldTxfifo_ctrlEnumType = 0x0

	// RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_1 Tx Normal operation
	RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_1 RegisterScrFieldTxfifo_ctrlEnumType = 0x1

	// RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_2 Reset to 1 sample remaining
	RegisterScrFieldTxfifoctrlEnumTxfifo_ctrl_2 RegisterScrFieldTxfifo_ctrlEnumType = 0x2

	RegisterScrFieldTxfifoctrlShift = 10
	RegisterScrFieldTxfifoctrlMask  = 0xc00
)

// GetTxfifoctrl no description available
func (r *RegisterScrType) GetTxfifoctrl() RegisterScrFieldTxfifo_ctrlEnumType {
	return RegisterScrFieldTxfifo_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldTxfifoctrlMask) >> RegisterScrFieldTxfifoctrlShift)
}

// SetTxfifoctrl no description available
func (r *RegisterScrType) SetTxfifoctrl(value RegisterScrFieldTxfifo_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldTxfifoctrlMask)|(uint32(value)<<RegisterScrFieldTxfifoctrlShift))
}

const (
	RegisterScrFieldSoftresetShift = 12
	RegisterScrFieldSoftresetMask  = 0x1000
)

// GetSoftreset When write 1 to this bit, it will cause SPDIF software reset
func (r *RegisterScrType) GetSoftreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSoftresetMask) != 0
}

// SetSoftreset When write 1 to this bit, it will cause SPDIF software reset
func (r *RegisterScrType) SetSoftreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSoftresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSoftresetMask)
	}
}

const (
	RegisterScrFieldLowpowerShift = 13
	RegisterScrFieldLowpowerMask  = 0x2000
)

// GetLowpower When write 1 to this bit, it will cause SPDIF enter low-power mode
func (r *RegisterScrType) GetLowpower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldLowpowerMask) != 0
}

// SetLowpower When write 1 to this bit, it will cause SPDIF enter low-power mode
func (r *RegisterScrType) SetLowpower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldLowpowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldLowpowerMask)
	}
}

type RegisterScrFieldTxfifoempty_selEnumType uint8

const (
	// RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_0 Empty interrupt if 0 sample in Tx left and right FIFOs
	RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_0 RegisterScrFieldTxfifoempty_selEnumType = 0x0

	// RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_1 Empty interrupt if at most 4 sample in Tx left and right FIFOs
	RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_1 RegisterScrFieldTxfifoempty_selEnumType = 0x1

	// RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_2 Empty interrupt if at most 8 sample in Tx left and right FIFOs
	RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_2 RegisterScrFieldTxfifoempty_selEnumType = 0x2

	// RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_3 Empty interrupt if at most 12 sample in Tx left and right FIFOs
	RegisterScrFieldTxfifoemptyselEnumTxfifoempty_sel_3 RegisterScrFieldTxfifoempty_selEnumType = 0x3

	RegisterScrFieldTxfifoemptyselShift = 15
	RegisterScrFieldTxfifoemptyselMask  = 0x18000
)

// GetTxfifoemptysel no description available
func (r *RegisterScrType) GetTxfifoemptysel() RegisterScrFieldTxfifoempty_selEnumType {
	return RegisterScrFieldTxfifoempty_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldTxfifoemptyselMask) >> RegisterScrFieldTxfifoemptyselShift)
}

// SetTxfifoemptysel no description available
func (r *RegisterScrType) SetTxfifoemptysel(value RegisterScrFieldTxfifoempty_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldTxfifoemptyselMask)|(uint32(value)<<RegisterScrFieldTxfifoemptyselShift))
}

type RegisterScrFieldTxautosyncEnumType bool

const (
	// RegisterScrFieldTxautosyncEnumTxautosync_0 Tx FIFO auto sync off
	RegisterScrFieldTxautosyncEnumTxautosync_0 RegisterScrFieldTxautosyncEnumType = false

	// RegisterScrFieldTxautosyncEnumTxautosync_1 Tx FIFO auto sync on
	RegisterScrFieldTxautosyncEnumTxautosync_1 RegisterScrFieldTxautosyncEnumType = true

	RegisterScrFieldTxautosyncShift = 17
	RegisterScrFieldTxautosyncMask  = 0x20000
)

// GetTxautosync no description available
func (r *RegisterScrType) GetTxautosync() RegisterScrFieldTxautosyncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldTxautosyncMask) != 0
}

// SetTxautosync no description available
func (r *RegisterScrType) SetTxautosync(value RegisterScrFieldTxautosyncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldTxautosyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldTxautosyncMask)
	}
}

type RegisterScrFieldRxautosyncEnumType bool

const (
	// RegisterScrFieldRxautosyncEnumRxautosync_0 Rx FIFO auto sync off
	RegisterScrFieldRxautosyncEnumRxautosync_0 RegisterScrFieldRxautosyncEnumType = false

	// RegisterScrFieldRxautosyncEnumRxautosync_1 RxFIFO auto sync on
	RegisterScrFieldRxautosyncEnumRxautosync_1 RegisterScrFieldRxautosyncEnumType = true

	RegisterScrFieldRxautosyncShift = 18
	RegisterScrFieldRxautosyncMask  = 0x40000
)

// GetRxautosync no description available
func (r *RegisterScrType) GetRxautosync() RegisterScrFieldRxautosyncEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRxautosyncMask) != 0
}

// SetRxautosync no description available
func (r *RegisterScrType) SetRxautosync(value RegisterScrFieldRxautosyncEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRxautosyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRxautosyncMask)
	}
}

type RegisterScrFieldRxfifofull_selEnumType uint8

const (
	// RegisterScrFieldRxfifofullselEnumRxfifofull_sel_0 Full interrupt if at least 1 sample in Rx left and right FIFOs
	RegisterScrFieldRxfifofullselEnumRxfifofull_sel_0 RegisterScrFieldRxfifofull_selEnumType = 0x0

	// RegisterScrFieldRxfifofullselEnumRxfifofull_sel_1 Full interrupt if at least 4 sample in Rx left and right FIFOs
	RegisterScrFieldRxfifofullselEnumRxfifofull_sel_1 RegisterScrFieldRxfifofull_selEnumType = 0x1

	// RegisterScrFieldRxfifofullselEnumRxfifofull_sel_2 Full interrupt if at least 8 sample in Rx left and right FIFOs
	RegisterScrFieldRxfifofullselEnumRxfifofull_sel_2 RegisterScrFieldRxfifofull_selEnumType = 0x2

	// RegisterScrFieldRxfifofullselEnumRxfifofull_sel_3 Full interrupt if at least 16 sample in Rx left and right FIFO
	RegisterScrFieldRxfifofullselEnumRxfifofull_sel_3 RegisterScrFieldRxfifofull_selEnumType = 0x3

	RegisterScrFieldRxfifofullselShift = 19
	RegisterScrFieldRxfifofullselMask  = 0x180000
)

// GetRxfifofullsel no description available
func (r *RegisterScrType) GetRxfifofullsel() RegisterScrFieldRxfifofull_selEnumType {
	return RegisterScrFieldRxfifofull_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRxfifofullselMask) >> RegisterScrFieldRxfifofullselShift)
}

// SetRxfifofullsel no description available
func (r *RegisterScrType) SetRxfifofullsel(value RegisterScrFieldRxfifofull_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRxfifofullselMask)|(uint32(value)<<RegisterScrFieldRxfifofullselShift))
}

type RegisterScrFieldRxfifo_rstEnumType bool

const (
	// RegisterScrFieldRxfiforstEnumRxfifo_rst_0 Normal operation
	RegisterScrFieldRxfiforstEnumRxfifo_rst_0 RegisterScrFieldRxfifo_rstEnumType = false

	// RegisterScrFieldRxfiforstEnumRxfifo_rst_1 Reset register to 1 sample remaining
	RegisterScrFieldRxfiforstEnumRxfifo_rst_1 RegisterScrFieldRxfifo_rstEnumType = true

	RegisterScrFieldRxfiforstShift = 21
	RegisterScrFieldRxfiforstMask  = 0x200000
)

// GetRxfiforst no description available
func (r *RegisterScrType) GetRxfiforst() RegisterScrFieldRxfifo_rstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRxfiforstMask) != 0
}

// SetRxfiforst no description available
func (r *RegisterScrType) SetRxfiforst(value RegisterScrFieldRxfifo_rstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRxfiforstMask)
	}
}

type RegisterScrFieldRxfifo_off_onEnumType bool

const (
	// RegisterScrFieldRxfifooffonEnumRxfifo_off_on_0 SPDIF Rx FIFO is on
	RegisterScrFieldRxfifooffonEnumRxfifo_off_on_0 RegisterScrFieldRxfifo_off_onEnumType = false

	// RegisterScrFieldRxfifooffonEnumRxfifo_off_on_1 SPDIF Rx FIFO is off. Does not accept data from interface
	RegisterScrFieldRxfifooffonEnumRxfifo_off_on_1 RegisterScrFieldRxfifo_off_onEnumType = true

	RegisterScrFieldRxfifooffonShift = 22
	RegisterScrFieldRxfifooffonMask  = 0x400000
)

// GetRxfifooffon no description available
func (r *RegisterScrType) GetRxfifooffon() RegisterScrFieldRxfifo_off_onEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRxfifooffonMask) != 0
}

// SetRxfifooffon no description available
func (r *RegisterScrType) SetRxfifooffon(value RegisterScrFieldRxfifo_off_onEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRxfifooffonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRxfifooffonMask)
	}
}

type RegisterScrFieldRxfifo_ctrlEnumType bool

const (
	// RegisterScrFieldRxfifoctrlEnumRxfifo_ctrl_0 Normal operation
	RegisterScrFieldRxfifoctrlEnumRxfifo_ctrl_0 RegisterScrFieldRxfifo_ctrlEnumType = false

	// RegisterScrFieldRxfifoctrlEnumRxfifo_ctrl_1 Always read zero from Rx data register
	RegisterScrFieldRxfifoctrlEnumRxfifo_ctrl_1 RegisterScrFieldRxfifo_ctrlEnumType = true

	RegisterScrFieldRxfifoctrlShift = 23
	RegisterScrFieldRxfifoctrlMask  = 0x800000
)

// GetRxfifoctrl no description available
func (r *RegisterScrType) GetRxfifoctrl() RegisterScrFieldRxfifo_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldRxfifoctrlMask) != 0
}

// SetRxfifoctrl no description available
func (r *RegisterScrType) SetRxfifoctrl(value RegisterScrFieldRxfifo_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldRxfifoctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldRxfifoctrlMask)
	}
}

// RegisterSrcdType CDText Control Register
type RegisterSrcdType uint32

func (r *RegisterSrcdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrcdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrcdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrcdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSrcdFieldUsyncmodeEnumType bool

const (
	// RegisterSrcdFieldUsyncmodeEnumUsyncmode_0 Non-CD data
	RegisterSrcdFieldUsyncmodeEnumUsyncmode_0 RegisterSrcdFieldUsyncmodeEnumType = false

	// RegisterSrcdFieldUsyncmodeEnumUsyncmode_1 CD user channel subcode
	RegisterSrcdFieldUsyncmodeEnumUsyncmode_1 RegisterSrcdFieldUsyncmodeEnumType = true

	RegisterSrcdFieldUsyncmodeShift = 1
	RegisterSrcdFieldUsyncmodeMask  = 0x2
)

// GetUsyncmode no description available
func (r *RegisterSrcdType) GetUsyncmode() RegisterSrcdFieldUsyncmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrcdFieldUsyncmodeMask) != 0
}

// SetUsyncmode no description available
func (r *RegisterSrcdType) SetUsyncmode(value RegisterSrcdFieldUsyncmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSrcdFieldUsyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSrcdFieldUsyncmodeMask)
	}
}

// RegisterSrpcType PhaseConfig Register
type RegisterSrpcType uint32

func (r *RegisterSrpcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrpcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrpcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrpcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrpcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSrpcFieldGainselEnumType uint8

const (
	// RegisterSrpcFieldGainselEnumGainsel_0 24*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_0 RegisterSrpcFieldGainselEnumType = 0x0

	// RegisterSrpcFieldGainselEnumGainsel_1 16*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_1 RegisterSrpcFieldGainselEnumType = 0x1

	// RegisterSrpcFieldGainselEnumGainsel_2 12*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_2 RegisterSrpcFieldGainselEnumType = 0x2

	// RegisterSrpcFieldGainselEnumGainsel_3 8*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_3 RegisterSrpcFieldGainselEnumType = 0x3

	// RegisterSrpcFieldGainselEnumGainsel_4 6*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_4 RegisterSrpcFieldGainselEnumType = 0x4

	// RegisterSrpcFieldGainselEnumGainsel_5 4*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_5 RegisterSrpcFieldGainselEnumType = 0x5

	// RegisterSrpcFieldGainselEnumGainsel_6 3*(2**10)
	RegisterSrpcFieldGainselEnumGainsel_6 RegisterSrpcFieldGainselEnumType = 0x6

	RegisterSrpcFieldGainselShift = 3
	RegisterSrpcFieldGainselMask  = 0x38
)

// GetGainsel Gain selection:
func (r *RegisterSrpcType) GetGainsel() RegisterSrpcFieldGainselEnumType {
	return RegisterSrpcFieldGainselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSrpcFieldGainselMask) >> RegisterSrpcFieldGainselShift)
}

// SetGainsel Gain selection:
func (r *RegisterSrpcType) SetGainsel(value RegisterSrpcFieldGainselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrpcFieldGainselMask)|(uint32(value)<<RegisterSrpcFieldGainselShift))
}

const (
	RegisterSrpcFieldLockShift = 6
	RegisterSrpcFieldLockMask  = 0x40
)

// GetLock LOCK bit to show that the internal DPLL is locked, read only
func (r *RegisterSrpcType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrpcFieldLockMask) != 0
}

type RegisterSrpcFieldClksrc_selEnumType uint8

const (
	// RegisterSrpcFieldClksrcselEnumClksrc_sel_0 if (DPLL Locked) SPDIF_RxClk else REF_CLK_32K (XTALOSC)
	RegisterSrpcFieldClksrcselEnumClksrc_sel_0 RegisterSrpcFieldClksrc_selEnumType = 0x0

	// RegisterSrpcFieldClksrcselEnumClksrc_sel_1 if (DPLL Locked) SPDIF_RxClk else tx_clk (SPDIF0_CLK_ROOT)
	RegisterSrpcFieldClksrcselEnumClksrc_sel_1 RegisterSrpcFieldClksrc_selEnumType = 0x1

	// RegisterSrpcFieldClksrcselEnumClksrc_sel_3 if (DPLL Locked) SPDIF_RxClk else SPDIF_EXT_CLK
	RegisterSrpcFieldClksrcselEnumClksrc_sel_3 RegisterSrpcFieldClksrc_selEnumType = 0x3

	// RegisterSrpcFieldClksrcselEnumClksrc_sel_5 REF_CLK_32K (XTALOSC)
	RegisterSrpcFieldClksrcselEnumClksrc_sel_5 RegisterSrpcFieldClksrc_selEnumType = 0x5

	// RegisterSrpcFieldClksrcselEnumClksrc_sel_6 tx_clk (SPDIF0_CLK_ROOT)
	RegisterSrpcFieldClksrcselEnumClksrc_sel_6 RegisterSrpcFieldClksrc_selEnumType = 0x6

	// RegisterSrpcFieldClksrcselEnumClksrc_sel_8 SPDIF_EXT_CLK
	RegisterSrpcFieldClksrcselEnumClksrc_sel_8 RegisterSrpcFieldClksrc_selEnumType = 0x8

	RegisterSrpcFieldClksrcselShift = 7
	RegisterSrpcFieldClksrcselMask  = 0x780
)

// GetClksrcsel Clock source selection, all other settings not shown are reserved:
func (r *RegisterSrpcType) GetClksrcsel() RegisterSrpcFieldClksrc_selEnumType {
	return RegisterSrpcFieldClksrc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSrpcFieldClksrcselMask) >> RegisterSrpcFieldClksrcselShift)
}

// SetClksrcsel Clock source selection, all other settings not shown are reserved:
func (r *RegisterSrpcType) SetClksrcsel(value RegisterSrpcFieldClksrc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrpcFieldClksrcselMask)|(uint32(value)<<RegisterSrpcFieldClksrcselShift))
}

// RegisterSieType InterruptEn Register
type RegisterSieType uint32

func (r *RegisterSieType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSieType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSieType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSieType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSieType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSieFieldRxfifofulShift = 0
	RegisterSieFieldRxfifofulMask  = 0x1
)

// GetRxfifoful SPDIF Rx FIFO full, can't be cleared with reg. IntClear. To clear it, read from Rx FIFO.
func (r *RegisterSieType) GetRxfifoful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldRxfifofulMask) != 0
}

// SetRxfifoful SPDIF Rx FIFO full, can't be cleared with reg. IntClear. To clear it, read from Rx FIFO.
func (r *RegisterSieType) SetRxfifoful(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldRxfifofulMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldRxfifofulMask)
	}
}

const (
	RegisterSieFieldTxemShift = 1
	RegisterSieFieldTxemMask  = 0x2
)

// GetTxem SPDIF Tx FIFO empty, can't be cleared with reg. IntClear. To clear it, write toTx FIFO.
func (r *RegisterSieType) GetTxem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldTxemMask) != 0
}

// SetTxem SPDIF Tx FIFO empty, can't be cleared with reg. IntClear. To clear it, write toTx FIFO.
func (r *RegisterSieType) SetTxem(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldTxemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldTxemMask)
	}
}

const (
	RegisterSieFieldLocklossShift = 2
	RegisterSieFieldLocklossMask  = 0x4
)

// GetLockloss SPDIF receiver loss of lock
func (r *RegisterSieType) GetLockloss() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldLocklossMask) != 0
}

// SetLockloss SPDIF receiver loss of lock
func (r *RegisterSieType) SetLockloss(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldLocklossMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldLocklossMask)
	}
}

const (
	RegisterSieFieldRxfiforesynShift = 3
	RegisterSieFieldRxfiforesynMask  = 0x8
)

// GetRxfiforesyn Rx FIFO resync
func (r *RegisterSieType) GetRxfiforesyn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldRxfiforesynMask) != 0
}

// SetRxfiforesyn Rx FIFO resync
func (r *RegisterSieType) SetRxfiforesyn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldRxfiforesynMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldRxfiforesynMask)
	}
}

const (
	RegisterSieFieldRxfifounovShift = 4
	RegisterSieFieldRxfifounovMask  = 0x10
)

// GetRxfifounov Rx FIFO underrun/overrun
func (r *RegisterSieType) GetRxfifounov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldRxfifounovMask) != 0
}

// SetRxfifounov Rx FIFO underrun/overrun
func (r *RegisterSieType) SetRxfifounov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldRxfifounovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldRxfifounovMask)
	}
}

const (
	RegisterSieFieldUqerrShift = 5
	RegisterSieFieldUqerrMask  = 0x20
)

// GetUqerr U/Q Channel framing error
func (r *RegisterSieType) GetUqerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldUqerrMask) != 0
}

// SetUqerr U/Q Channel framing error
func (r *RegisterSieType) SetUqerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldUqerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldUqerrMask)
	}
}

const (
	RegisterSieFieldUqsyncShift = 6
	RegisterSieFieldUqsyncMask  = 0x40
)

// GetUqsync U/Q Channel sync found
func (r *RegisterSieType) GetUqsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldUqsyncMask) != 0
}

// SetUqsync U/Q Channel sync found
func (r *RegisterSieType) SetUqsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldUqsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldUqsyncMask)
	}
}

const (
	RegisterSieFieldQrxovShift = 7
	RegisterSieFieldQrxovMask  = 0x80
)

// GetQrxov Q Channel receive register overrun
func (r *RegisterSieType) GetQrxov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldQrxovMask) != 0
}

// SetQrxov Q Channel receive register overrun
func (r *RegisterSieType) SetQrxov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldQrxovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldQrxovMask)
	}
}

const (
	RegisterSieFieldQrxfulShift = 8
	RegisterSieFieldQrxfulMask  = 0x100
)

// GetQrxful Q Channel receive register full, can't be cleared with reg
func (r *RegisterSieType) GetQrxful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldQrxfulMask) != 0
}

// SetQrxful Q Channel receive register full, can't be cleared with reg
func (r *RegisterSieType) SetQrxful(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldQrxfulMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldQrxfulMask)
	}
}

const (
	RegisterSieFieldUrxovShift = 9
	RegisterSieFieldUrxovMask  = 0x200
)

// GetUrxov U Channel receive register overrun
func (r *RegisterSieType) GetUrxov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldUrxovMask) != 0
}

// SetUrxov U Channel receive register overrun
func (r *RegisterSieType) SetUrxov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldUrxovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldUrxovMask)
	}
}

const (
	RegisterSieFieldUrxfulShift = 10
	RegisterSieFieldUrxfulMask  = 0x400
)

// GetUrxful U Channel receive register full, can't be cleared with reg
func (r *RegisterSieType) GetUrxful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldUrxfulMask) != 0
}

// SetUrxful U Channel receive register full, can't be cleared with reg
func (r *RegisterSieType) SetUrxful(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldUrxfulMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldUrxfulMask)
	}
}

const (
	RegisterSieFieldBiterrShift = 14
	RegisterSieFieldBiterrMask  = 0x4000
)

// GetBiterr SPDIF receiver found parity bit error
func (r *RegisterSieType) GetBiterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldBiterrMask) != 0
}

// SetBiterr SPDIF receiver found parity bit error
func (r *RegisterSieType) SetBiterr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldBiterrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldBiterrMask)
	}
}

const (
	RegisterSieFieldSymerrShift = 15
	RegisterSieFieldSymerrMask  = 0x8000
)

// GetSymerr SPDIF receiver found illegal symbol
func (r *RegisterSieType) GetSymerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldSymerrMask) != 0
}

// SetSymerr SPDIF receiver found illegal symbol
func (r *RegisterSieType) SetSymerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldSymerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldSymerrMask)
	}
}

const (
	RegisterSieFieldValnogoodShift = 16
	RegisterSieFieldValnogoodMask  = 0x10000
)

// GetValnogood SPDIF validity flag no good
func (r *RegisterSieType) GetValnogood() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldValnogoodMask) != 0
}

// SetValnogood SPDIF validity flag no good
func (r *RegisterSieType) SetValnogood(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldValnogoodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldValnogoodMask)
	}
}

const (
	RegisterSieFieldCnewShift = 17
	RegisterSieFieldCnewMask  = 0x20000
)

// GetCnew SPDIF receive change in value of control channel
func (r *RegisterSieType) GetCnew() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldCnewMask) != 0
}

// SetCnew SPDIF receive change in value of control channel
func (r *RegisterSieType) SetCnew(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldCnewMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldCnewMask)
	}
}

const (
	RegisterSieFieldTxresynShift = 18
	RegisterSieFieldTxresynMask  = 0x40000
)

// GetTxresyn SPDIF Tx FIFO resync
func (r *RegisterSieType) GetTxresyn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldTxresynMask) != 0
}

// SetTxresyn SPDIF Tx FIFO resync
func (r *RegisterSieType) SetTxresyn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldTxresynMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldTxresynMask)
	}
}

const (
	RegisterSieFieldTxunovShift = 19
	RegisterSieFieldTxunovMask  = 0x80000
)

// GetTxunov SPDIF Tx FIFO under/overrun
func (r *RegisterSieType) GetTxunov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldTxunovMask) != 0
}

// SetTxunov SPDIF Tx FIFO under/overrun
func (r *RegisterSieType) SetTxunov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldTxunovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldTxunovMask)
	}
}

const (
	RegisterSieFieldLockShift = 20
	RegisterSieFieldLockMask  = 0x100000
)

// GetLock SPDIF receiver's DPLL is locked
func (r *RegisterSieType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSieFieldLockMask) != 0
}

// SetLock SPDIF receiver's DPLL is locked
func (r *RegisterSieType) SetLock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSieFieldLockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSieFieldLockMask)
	}
}

// RegisterSicType InterruptClear Register
type RegisterSicType uint32

func (r *RegisterSicType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSicType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSicType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSicType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSicType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSicFieldLocklossShift = 2
	RegisterSicFieldLocklossMask  = 0x4
)

// SetLockloss SPDIF receiver loss of lock
func (r *RegisterSicType) SetLockloss(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldLocklossMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldLocklossMask)
	}
}

const (
	RegisterSicFieldRxfiforesynShift = 3
	RegisterSicFieldRxfiforesynMask  = 0x8
)

// SetRxfiforesyn Rx FIFO resync
func (r *RegisterSicType) SetRxfiforesyn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldRxfiforesynMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldRxfiforesynMask)
	}
}

const (
	RegisterSicFieldRxfifounovShift = 4
	RegisterSicFieldRxfifounovMask  = 0x10
)

// SetRxfifounov Rx FIFO underrun/overrun
func (r *RegisterSicType) SetRxfifounov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldRxfifounovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldRxfifounovMask)
	}
}

const (
	RegisterSicFieldUqerrShift = 5
	RegisterSicFieldUqerrMask  = 0x20
)

// SetUqerr U/Q Channel framing error
func (r *RegisterSicType) SetUqerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldUqerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldUqerrMask)
	}
}

const (
	RegisterSicFieldUqsyncShift = 6
	RegisterSicFieldUqsyncMask  = 0x40
)

// SetUqsync U/Q Channel sync found
func (r *RegisterSicType) SetUqsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldUqsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldUqsyncMask)
	}
}

const (
	RegisterSicFieldQrxovShift = 7
	RegisterSicFieldQrxovMask  = 0x80
)

// SetQrxov Q Channel receive register overrun
func (r *RegisterSicType) SetQrxov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldQrxovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldQrxovMask)
	}
}

const (
	RegisterSicFieldUrxovShift = 9
	RegisterSicFieldUrxovMask  = 0x200
)

// SetUrxov U Channel receive register overrun
func (r *RegisterSicType) SetUrxov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldUrxovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldUrxovMask)
	}
}

const (
	RegisterSicFieldBiterrShift = 14
	RegisterSicFieldBiterrMask  = 0x4000
)

// SetBiterr SPDIF receiver found parity bit error
func (r *RegisterSicType) SetBiterr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldBiterrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldBiterrMask)
	}
}

const (
	RegisterSicFieldSymerrShift = 15
	RegisterSicFieldSymerrMask  = 0x8000
)

// SetSymerr SPDIF receiver found illegal symbol
func (r *RegisterSicType) SetSymerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldSymerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldSymerrMask)
	}
}

const (
	RegisterSicFieldValnogoodShift = 16
	RegisterSicFieldValnogoodMask  = 0x10000
)

// SetValnogood SPDIF validity flag no good
func (r *RegisterSicType) SetValnogood(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldValnogoodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldValnogoodMask)
	}
}

const (
	RegisterSicFieldCnewShift = 17
	RegisterSicFieldCnewMask  = 0x20000
)

// SetCnew SPDIF receive change in value of control channel
func (r *RegisterSicType) SetCnew(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldCnewMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldCnewMask)
	}
}

const (
	RegisterSicFieldTxresynShift = 18
	RegisterSicFieldTxresynMask  = 0x40000
)

// SetTxresyn SPDIF Tx FIFO resync
func (r *RegisterSicType) SetTxresyn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldTxresynMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldTxresynMask)
	}
}

const (
	RegisterSicFieldTxunovShift = 19
	RegisterSicFieldTxunovMask  = 0x80000
)

// SetTxunov SPDIF Tx FIFO under/overrun
func (r *RegisterSicType) SetTxunov(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldTxunovMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldTxunovMask)
	}
}

const (
	RegisterSicFieldLockShift = 20
	RegisterSicFieldLockMask  = 0x100000
)

// SetLock SPDIF receiver's DPLL is locked
func (r *RegisterSicType) SetLock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSicFieldLockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSicFieldLockMask)
	}
}

// RegisterSisType InterruptStat Register
type RegisterSisType uint32

func (r *RegisterSisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSisFieldRxfifofulShift = 0
	RegisterSisFieldRxfifofulMask  = 0x1
)

// GetRxfifoful SPDIF Rx FIFO full, can't be cleared with reg. IntClear. To clear it, read from Rx FIFO.
func (r *RegisterSisType) GetRxfifoful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldRxfifofulMask) != 0
}

const (
	RegisterSisFieldTxemShift = 1
	RegisterSisFieldTxemMask  = 0x2
)

// GetTxem SPDIF Tx FIFO empty, can't be cleared with reg. IntClear. To clear it, write toTx FIFO.
func (r *RegisterSisType) GetTxem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldTxemMask) != 0
}

const (
	RegisterSisFieldLocklossShift = 2
	RegisterSisFieldLocklossMask  = 0x4
)

// GetLockloss SPDIF receiver loss of lock
func (r *RegisterSisType) GetLockloss() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldLocklossMask) != 0
}

const (
	RegisterSisFieldRxfiforesynShift = 3
	RegisterSisFieldRxfiforesynMask  = 0x8
)

// GetRxfiforesyn Rx FIFO resync
func (r *RegisterSisType) GetRxfiforesyn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldRxfiforesynMask) != 0
}

const (
	RegisterSisFieldRxfifounovShift = 4
	RegisterSisFieldRxfifounovMask  = 0x10
)

// GetRxfifounov Rx FIFO underrun/overrun
func (r *RegisterSisType) GetRxfifounov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldRxfifounovMask) != 0
}

const (
	RegisterSisFieldUqerrShift = 5
	RegisterSisFieldUqerrMask  = 0x20
)

// GetUqerr U/Q Channel framing error
func (r *RegisterSisType) GetUqerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldUqerrMask) != 0
}

const (
	RegisterSisFieldUqsyncShift = 6
	RegisterSisFieldUqsyncMask  = 0x40
)

// GetUqsync U/Q Channel sync found
func (r *RegisterSisType) GetUqsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldUqsyncMask) != 0
}

const (
	RegisterSisFieldQrxovShift = 7
	RegisterSisFieldQrxovMask  = 0x80
)

// GetQrxov Q Channel receive register overrun
func (r *RegisterSisType) GetQrxov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldQrxovMask) != 0
}

const (
	RegisterSisFieldQrxfulShift = 8
	RegisterSisFieldQrxfulMask  = 0x100
)

// GetQrxful Q Channel receive register full, can't be cleared with reg
func (r *RegisterSisType) GetQrxful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldQrxfulMask) != 0
}

const (
	RegisterSisFieldUrxovShift = 9
	RegisterSisFieldUrxovMask  = 0x200
)

// GetUrxov U Channel receive register overrun
func (r *RegisterSisType) GetUrxov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldUrxovMask) != 0
}

const (
	RegisterSisFieldUrxfulShift = 10
	RegisterSisFieldUrxfulMask  = 0x400
)

// GetUrxful U Channel receive register full, can't be cleared with reg
func (r *RegisterSisType) GetUrxful() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldUrxfulMask) != 0
}

const (
	RegisterSisFieldBiterrShift = 14
	RegisterSisFieldBiterrMask  = 0x4000
)

// GetBiterr SPDIF receiver found parity bit error
func (r *RegisterSisType) GetBiterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldBiterrMask) != 0
}

const (
	RegisterSisFieldSymerrShift = 15
	RegisterSisFieldSymerrMask  = 0x8000
)

// GetSymerr SPDIF receiver found illegal symbol
func (r *RegisterSisType) GetSymerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldSymerrMask) != 0
}

const (
	RegisterSisFieldValnogoodShift = 16
	RegisterSisFieldValnogoodMask  = 0x10000
)

// GetValnogood SPDIF validity flag no good
func (r *RegisterSisType) GetValnogood() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldValnogoodMask) != 0
}

const (
	RegisterSisFieldCnewShift = 17
	RegisterSisFieldCnewMask  = 0x20000
)

// GetCnew SPDIF receive change in value of control channel
func (r *RegisterSisType) GetCnew() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldCnewMask) != 0
}

const (
	RegisterSisFieldTxresynShift = 18
	RegisterSisFieldTxresynMask  = 0x40000
)

// GetTxresyn SPDIF Tx FIFO resync
func (r *RegisterSisType) GetTxresyn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldTxresynMask) != 0
}

const (
	RegisterSisFieldTxunovShift = 19
	RegisterSisFieldTxunovMask  = 0x80000
)

// GetTxunov SPDIF Tx FIFO under/overrun
func (r *RegisterSisType) GetTxunov() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldTxunovMask) != 0
}

const (
	RegisterSisFieldLockShift = 20
	RegisterSisFieldLockMask  = 0x100000
)

// GetLock SPDIF receiver's DPLL is locked
func (r *RegisterSisType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSisFieldLockMask) != 0
}

// RegisterSrlType SPDIFRxLeft Register
type RegisterSrlType uint32

func (r *RegisterSrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrlFieldRxdataleftShift = 0
	RegisterSrlFieldRxdataleftMask  = 0xffffff
)

// GetRxdataleft Processor receive SPDIF data left
func (r *RegisterSrlType) GetRxdataleft() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrlFieldRxdataleftMask) >> RegisterSrlFieldRxdataleftShift)
}

// RegisterSrrType SPDIFRxRight Register
type RegisterSrrType uint32

func (r *RegisterSrrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrrFieldRxdatarightShift = 0
	RegisterSrrFieldRxdatarightMask  = 0xffffff
)

// GetRxdataright Processor receive SPDIF data right
func (r *RegisterSrrType) GetRxdataright() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrrFieldRxdatarightMask) >> RegisterSrrFieldRxdatarightShift)
}

// RegisterSrcshType SPDIFRxCChannel_h Register
type RegisterSrcshType uint32

func (r *RegisterSrcshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrcshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrcshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrcshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrcshFieldRxcchannelhShift = 0
	RegisterSrcshFieldRxcchannelhMask  = 0xffffff
)

// GetRxcchannelh SPDIF receive C channel register, contains first 24 bits of C channel without interpretation
func (r *RegisterSrcshType) GetRxcchannelh() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrcshFieldRxcchannelhMask) >> RegisterSrcshFieldRxcchannelhShift)
}

// RegisterSrcslType SPDIFRxCChannel_l Register
type RegisterSrcslType uint32

func (r *RegisterSrcslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrcslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrcslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrcslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrcslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrcslFieldRxcchannellShift = 0
	RegisterSrcslFieldRxcchannellMask  = 0xffffff
)

// GetRxcchannell SPDIF receive C channel register, contains next 24 bits of C channel without interpretation
func (r *RegisterSrcslType) GetRxcchannell() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrcslFieldRxcchannellMask) >> RegisterSrcslFieldRxcchannellShift)
}

// RegisterSruType UchannelRx Register
type RegisterSruType uint32

func (r *RegisterSruType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSruType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSruType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSruType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSruType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSruFieldRxuchannelShift = 0
	RegisterSruFieldRxuchannelMask  = 0xffffff
)

// GetRxuchannel SPDIF receive U channel register, contains next 3 U channel bytes
func (r *RegisterSruType) GetRxuchannel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSruFieldRxuchannelMask) >> RegisterSruFieldRxuchannelShift)
}

// RegisterSrqType QchannelRx Register
type RegisterSrqType uint32

func (r *RegisterSrqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrqFieldRxqchannelShift = 0
	RegisterSrqFieldRxqchannelMask  = 0xffffff
)

// GetRxqchannel SPDIF receive Q channel register, contains next 3 Q channel bytes
func (r *RegisterSrqType) GetRxqchannel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrqFieldRxqchannelMask) >> RegisterSrqFieldRxqchannelShift)
}

// RegisterStlType SPDIFTxLeft Register
type RegisterStlType uint32

func (r *RegisterStlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStlFieldTxdataleftShift = 0
	RegisterStlFieldTxdataleftMask  = 0xffffff
)

// SetTxdataleft SPDIF transmit left channel data. It is write-only, and always returns zeros when read
func (r *RegisterStlType) SetTxdataleft(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStlFieldTxdataleftMask)|(uint32(value)<<RegisterStlFieldTxdataleftShift))
}

// RegisterStrType SPDIFTxRight Register
type RegisterStrType uint32

func (r *RegisterStrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStrFieldTxdatarightShift = 0
	RegisterStrFieldTxdatarightMask  = 0xffffff
)

// SetTxdataright SPDIF transmit right channel data. It is write-only, and always returns zeros when read
func (r *RegisterStrType) SetTxdataright(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStrFieldTxdatarightMask)|(uint32(value)<<RegisterStrFieldTxdatarightShift))
}

// RegisterStcschType SPDIFTxCChannelCons_h Register
type RegisterStcschType uint32

func (r *RegisterStcschType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStcschType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStcschType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStcschType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStcschType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStcschFieldTxcchannelconshShift = 0
	RegisterStcschFieldTxcchannelconshMask  = 0xffffff
)

// GetTxcchannelconsh SPDIF transmit Cons
func (r *RegisterStcschType) GetTxcchannelconsh() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStcschFieldTxcchannelconshMask) >> RegisterStcschFieldTxcchannelconshShift)
}

// SetTxcchannelconsh SPDIF transmit Cons
func (r *RegisterStcschType) SetTxcchannelconsh(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStcschFieldTxcchannelconshMask)|(uint32(value)<<RegisterStcschFieldTxcchannelconshShift))
}

// RegisterStcsclType SPDIFTxCChannelCons_l Register
type RegisterStcsclType uint32

func (r *RegisterStcsclType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStcsclType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStcsclType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStcsclType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStcsclType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStcsclFieldTxcchannelconslShift = 0
	RegisterStcsclFieldTxcchannelconslMask  = 0xffffff
)

// GetTxcchannelconsl SPDIF transmit Cons
func (r *RegisterStcsclType) GetTxcchannelconsl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStcsclFieldTxcchannelconslMask) >> RegisterStcsclFieldTxcchannelconslShift)
}

// SetTxcchannelconsl SPDIF transmit Cons
func (r *RegisterStcsclType) SetTxcchannelconsl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStcsclFieldTxcchannelconslMask)|(uint32(value)<<RegisterStcsclFieldTxcchannelconslShift))
}

// RegisterSrfmType FreqMeas Register
type RegisterSrfmType uint32

func (r *RegisterSrfmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrfmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrfmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrfmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrfmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrfmFieldFreqmeasShift = 0
	RegisterSrfmFieldFreqmeasMask  = 0xffffff
)

// GetFreqmeas Frequency measurement data
func (r *RegisterSrfmType) GetFreqmeas() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrfmFieldFreqmeasMask) >> RegisterSrfmFieldFreqmeasShift)
}

// RegisterStcType SPDIFTxClk Register
type RegisterStcType uint32

func (r *RegisterStcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStcFieldTxclk_dfEnumType uint8

const (
	// RegisterStcFieldTxclkdfEnumTxclk_df_0 divider factor is 1
	RegisterStcFieldTxclkdfEnumTxclk_df_0 RegisterStcFieldTxclk_dfEnumType = 0x0

	// RegisterStcFieldTxclkdfEnumTxclk_df_1 divider factor is 2
	RegisterStcFieldTxclkdfEnumTxclk_df_1 RegisterStcFieldTxclk_dfEnumType = 0x1

	// RegisterStcFieldTxclkdfEnumTxclk_df_127 divider factor is 128
	RegisterStcFieldTxclkdfEnumTxclk_df_127 RegisterStcFieldTxclk_dfEnumType = 0x7f

	RegisterStcFieldTxclkdfShift = 0
	RegisterStcFieldTxclkdfMask  = 0x7f
)

// GetTxclkdf Divider factor (1-128)
func (r *RegisterStcType) GetTxclkdf() RegisterStcFieldTxclk_dfEnumType {
	return RegisterStcFieldTxclk_dfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStcFieldTxclkdfMask) >> RegisterStcFieldTxclkdfShift)
}

// SetTxclkdf Divider factor (1-128)
func (r *RegisterStcType) SetTxclkdf(value RegisterStcFieldTxclk_dfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStcFieldTxclkdfMask)|(uint32(value)<<RegisterStcFieldTxclkdfShift))
}

type RegisterStcFieldTx_all_clk_enEnumType bool

const (
	// RegisterStcFieldTxallclkenEnumTx_all_clk_en_0 disable transfer clock.
	RegisterStcFieldTxallclkenEnumTx_all_clk_en_0 RegisterStcFieldTx_all_clk_enEnumType = false

	// RegisterStcFieldTxallclkenEnumTx_all_clk_en_1 enable transfer clock.
	RegisterStcFieldTxallclkenEnumTx_all_clk_en_1 RegisterStcFieldTx_all_clk_enEnumType = true

	RegisterStcFieldTxallclkenShift = 7
	RegisterStcFieldTxallclkenMask  = 0x80
)

// GetTxallclken Spdif transfer clock enable. When data is going to be transfered, this bit should be set to1.
func (r *RegisterStcType) GetTxallclken() RegisterStcFieldTx_all_clk_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStcFieldTxallclkenMask) != 0
}

// SetTxallclken Spdif transfer clock enable. When data is going to be transfered, this bit should be set to1.
func (r *RegisterStcType) SetTxallclken(value RegisterStcFieldTx_all_clk_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStcFieldTxallclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStcFieldTxallclkenMask)
	}
}

type RegisterStcFieldTxclk_sourceEnumType uint8

const (
	// RegisterStcFieldTxclksourceEnumTxclk_source_0 XTALOSC input (XTALOSC clock)
	RegisterStcFieldTxclksourceEnumTxclk_source_0 RegisterStcFieldTxclk_sourceEnumType = 0x0

	// RegisterStcFieldTxclksourceEnumTxclk_source_1 tx_clk input (from SPDIF0_CLK_ROOT. See CCM.)
	RegisterStcFieldTxclksourceEnumTxclk_source_1 RegisterStcFieldTxclk_sourceEnumType = 0x1

	// RegisterStcFieldTxclksourceEnumTxclk_source_2 tx_clk1 (from SAI1)
	RegisterStcFieldTxclksourceEnumTxclk_source_2 RegisterStcFieldTxclk_sourceEnumType = 0x2

	// RegisterStcFieldTxclksourceEnumTxclk_source_3 tx_clk2 SPDIF_EXT_CLK, from pads
	RegisterStcFieldTxclksourceEnumTxclk_source_3 RegisterStcFieldTxclk_sourceEnumType = 0x3

	// RegisterStcFieldTxclksourceEnumTxclk_source_4 tx_clk3 (from SAI2)
	RegisterStcFieldTxclksourceEnumTxclk_source_4 RegisterStcFieldTxclk_sourceEnumType = 0x4

	// RegisterStcFieldTxclksourceEnumTxclk_source_5 ipg_clk input (frequency divided)
	RegisterStcFieldTxclksourceEnumTxclk_source_5 RegisterStcFieldTxclk_sourceEnumType = 0x5

	// RegisterStcFieldTxclksourceEnumTxclk_source_6 tx_clk4 (from SAI3)
	RegisterStcFieldTxclksourceEnumTxclk_source_6 RegisterStcFieldTxclk_sourceEnumType = 0x6

	RegisterStcFieldTxclksourceShift = 8
	RegisterStcFieldTxclksourceMask  = 0x700
)

// GetTxclksource no description available
func (r *RegisterStcType) GetTxclksource() RegisterStcFieldTxclk_sourceEnumType {
	return RegisterStcFieldTxclk_sourceEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStcFieldTxclksourceMask) >> RegisterStcFieldTxclksourceShift)
}

// SetTxclksource no description available
func (r *RegisterStcType) SetTxclksource(value RegisterStcFieldTxclk_sourceEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStcFieldTxclksourceMask)|(uint32(value)<<RegisterStcFieldTxclksourceShift))
}

type RegisterStcFieldSysclk_dfEnumType uint16

const (
	// RegisterStcFieldSysclkdfEnumSysclk_df_0 no clock signal
	RegisterStcFieldSysclkdfEnumSysclk_df_0 RegisterStcFieldSysclk_dfEnumType = 0x0

	// RegisterStcFieldSysclkdfEnumSysclk_df_1 divider factor is 2
	RegisterStcFieldSysclkdfEnumSysclk_df_1 RegisterStcFieldSysclk_dfEnumType = 0x1

	// RegisterStcFieldSysclkdfEnumSysclk_df_511 divider factor is 512
	RegisterStcFieldSysclkdfEnumSysclk_df_511 RegisterStcFieldSysclk_dfEnumType = 0x1ff

	RegisterStcFieldSysclkdfShift = 11
	RegisterStcFieldSysclkdfMask  = 0xff800
)

// GetSysclkdf system clock divider factor, 2~512.
func (r *RegisterStcType) GetSysclkdf() RegisterStcFieldSysclk_dfEnumType {
	return RegisterStcFieldSysclk_dfEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStcFieldSysclkdfMask) >> RegisterStcFieldSysclkdfShift)
}

// SetSysclkdf system clock divider factor, 2~512.
func (r *RegisterStcType) SetSysclkdf(value RegisterStcFieldSysclk_dfEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStcFieldSysclkdfMask)|(uint32(value)<<RegisterStcFieldSysclkdfShift))
}
