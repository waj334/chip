//go:build xtensa && lx7 && esp32s2

package i2s0

import (
	"unsafe"
	"volatile"
)

var (
	I2s0 = (*_i2s0)(unsafe.Pointer(uintptr(0x3f40f000)))
)

type _i2s0 struct {
	_                [8]byte
	Conf             RegisterConfType
	Intraw           RegisterIntrawType
	Intst            RegisterIntstType
	Intena           RegisterIntenaType
	Intclr           RegisterIntclrType
	Timing           RegisterTimingType
	Fifoconf         RegisterFifoconfType
	Rxeofnum         RegisterRxeofnumType
	Confsigledata    RegisterConfsigledataType
	Confchan         RegisterConfchanType
	Outlink          RegisterOutlinkType
	Inlink           RegisterInlinkType
	Outeofdesaddr    RegisterOuteofdesaddrType
	Ineofdesaddr     RegisterIneofdesaddrType
	Outeofbfrdesaddr RegisterOuteofbfrdesaddrType
	_                [4]byte
	Inlinkdscr       RegisterInlinkdscrType
	Inlinkdscrbf0    RegisterInlinkdscrbf0Type
	Inlinkdscrbf1    RegisterInlinkdscrbf1Type
	Outlinkdscr      RegisterOutlinkdscrType
	Outlinkdscrbf0   RegisterOutlinkdscrbf0Type
	Outlinkdscrbf1   RegisterOutlinkdscrbf1Type
	Lcconf           RegisterLcconfType
	Outfifopush      RegisterOutfifopushType
	Infifopop        RegisterInfifopopType
	Lcstate0         RegisterLcstate0Type
	Lcstate1         RegisterLcstate1Type
	Lchungconf       RegisterLchungconfType
	_                [40]byte
	Conf1            RegisterConf1Type
	Pdconf           RegisterPdconfType
	Conf2            RegisterConf2Type
	Clkmconf         RegisterClkmconfType
	Samplerateconf   RegisterSamplerateconfType
	_                [8]byte
	State            RegisterStateType
	_                [60]byte
	Date             RegisterDateType
}

// RegisterConfType I2S configuration register
type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldTxresetShift = 0
	RegisterConfFieldTxresetMask  = 0x1
)

// SetTxreset Set this bit to reset transmitter.
func (r *RegisterConfType) SetTxreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxresetMask)
	}
}

const (
	RegisterConfFieldRxresetShift = 1
	RegisterConfFieldRxresetMask  = 0x2
)

// SetRxreset Set this bit to reset receiver.
func (r *RegisterConfType) SetRxreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxresetMask)
	}
}

const (
	RegisterConfFieldTxfiforesetShift = 2
	RegisterConfFieldTxfiforesetMask  = 0x4
)

// SetTxfiforeset Set this bit to reset TX FIFO.
func (r *RegisterConfType) SetTxfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxfiforesetMask)
	}
}

const (
	RegisterConfFieldRxfiforesetShift = 3
	RegisterConfFieldRxfiforesetMask  = 0x8
)

// SetRxfiforeset Set this bit to reset RX FIFO.
func (r *RegisterConfType) SetRxfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxfiforesetMask)
	}
}

const (
	RegisterConfFieldTxstartShift = 4
	RegisterConfFieldTxstartMask  = 0x10
)

// GetTxstart Set this bit to start transmitting data.
func (r *RegisterConfType) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxstartMask) != 0
}

// SetTxstart Set this bit to start transmitting data.
func (r *RegisterConfType) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxstartMask)
	}
}

const (
	RegisterConfFieldRxstartShift = 5
	RegisterConfFieldRxstartMask  = 0x20
)

// GetRxstart Set this bit to start receiving data.
func (r *RegisterConfType) GetRxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxstartMask) != 0
}

// SetRxstart Set this bit to start receiving data.
func (r *RegisterConfType) SetRxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxstartMask)
	}
}

const (
	RegisterConfFieldTxslavemodShift = 6
	RegisterConfFieldTxslavemodMask  = 0x40
)

// GetTxslavemod Set this bit to enable slave transmitter mode.
func (r *RegisterConfType) GetTxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxslavemodMask) != 0
}

// SetTxslavemod Set this bit to enable slave transmitter mode.
func (r *RegisterConfType) SetTxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxslavemodMask)
	}
}

const (
	RegisterConfFieldRxslavemodShift = 7
	RegisterConfFieldRxslavemodMask  = 0x80
)

// GetRxslavemod Set this bit to enable slave receiver mode.
func (r *RegisterConfType) GetRxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxslavemodMask) != 0
}

// SetRxslavemod Set this bit to enable slave receiver mode.
func (r *RegisterConfType) SetRxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxslavemodMask)
	}
}

const (
	RegisterConfFieldTxrightfirstShift = 8
	RegisterConfFieldTxrightfirstMask  = 0x100
)

// GetTxrightfirst Set this bit to transmit right channel data first.
func (r *RegisterConfType) GetTxrightfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxrightfirstMask) != 0
}

// SetTxrightfirst Set this bit to transmit right channel data first.
func (r *RegisterConfType) SetTxrightfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxrightfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxrightfirstMask)
	}
}

const (
	RegisterConfFieldRxrightfirstShift = 9
	RegisterConfFieldRxrightfirstMask  = 0x200
)

// GetRxrightfirst Set this bit to receive right channel data first.
func (r *RegisterConfType) GetRxrightfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxrightfirstMask) != 0
}

// SetRxrightfirst Set this bit to receive right channel data first.
func (r *RegisterConfType) SetRxrightfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxrightfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxrightfirstMask)
	}
}

const (
	RegisterConfFieldTxmsbshiftShift = 10
	RegisterConfFieldTxmsbshiftMask  = 0x400
)

// GetTxmsbshift Set this bit to enable transmitter in Phillips standard mode.
func (r *RegisterConfType) GetTxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmsbshiftMask) != 0
}

// SetTxmsbshift Set this bit to enable transmitter in Phillips standard mode.
func (r *RegisterConfType) SetTxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmsbshiftMask)
	}
}

const (
	RegisterConfFieldRxmsbshiftShift = 11
	RegisterConfFieldRxmsbshiftMask  = 0x800
)

// GetRxmsbshift Set this bit to enable receiver in Phillips standard mode.
func (r *RegisterConfType) GetRxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmsbshiftMask) != 0
}

// SetRxmsbshift Set this bit to enable receiver in Phillips standard mode.
func (r *RegisterConfType) SetRxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmsbshiftMask)
	}
}

const (
	RegisterConfFieldTxshortsyncShift = 12
	RegisterConfFieldTxshortsyncMask  = 0x1000
)

// GetTxshortsync Set this bit to enable transmitter in PCM standard mode.
func (r *RegisterConfType) GetTxshortsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxshortsyncMask) != 0
}

// SetTxshortsync Set this bit to enable transmitter in PCM standard mode.
func (r *RegisterConfType) SetTxshortsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxshortsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxshortsyncMask)
	}
}

const (
	RegisterConfFieldRxshortsyncShift = 13
	RegisterConfFieldRxshortsyncMask  = 0x2000
)

// GetRxshortsync Set this bit to enable receiver in PCM standard mode.
func (r *RegisterConfType) GetRxshortsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxshortsyncMask) != 0
}

// SetRxshortsync Set this bit to enable receiver in PCM standard mode.
func (r *RegisterConfType) SetRxshortsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxshortsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxshortsyncMask)
	}
}

const (
	RegisterConfFieldTxmonoShift = 14
	RegisterConfFieldTxmonoMask  = 0x4000
)

// GetTxmono Set this bit to enable transmitter in mono mode.
func (r *RegisterConfType) GetTxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmonoMask) != 0
}

// SetTxmono Set this bit to enable transmitter in mono mode.
func (r *RegisterConfType) SetTxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmonoMask)
	}
}

const (
	RegisterConfFieldRxmonoShift = 15
	RegisterConfFieldRxmonoMask  = 0x8000
)

// GetRxmono Set this bit to enable receiver in mono mode.
func (r *RegisterConfType) GetRxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmonoMask) != 0
}

// SetRxmono Set this bit to enable receiver in mono mode.
func (r *RegisterConfType) SetRxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmonoMask)
	}
}

const (
	RegisterConfFieldTxmsbrightShift = 16
	RegisterConfFieldTxmsbrightMask  = 0x10000
)

// GetTxmsbright Set this bit to place right channel data at the MSB in TX FIFO.
func (r *RegisterConfType) GetTxmsbright() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmsbrightMask) != 0
}

// SetTxmsbright Set this bit to place right channel data at the MSB in TX FIFO.
func (r *RegisterConfType) SetTxmsbright(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmsbrightMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmsbrightMask)
	}
}

const (
	RegisterConfFieldRxmsbrightShift = 17
	RegisterConfFieldRxmsbrightMask  = 0x20000
)

// GetRxmsbright Set this bit to place right channel data at the MSB in RX FIFO.
func (r *RegisterConfType) GetRxmsbright() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmsbrightMask) != 0
}

// SetRxmsbright Set this bit to place right channel data at the MSB in RX FIFO.
func (r *RegisterConfType) SetRxmsbright(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmsbrightMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmsbrightMask)
	}
}

const (
	RegisterConfFieldTxlsbfirstdmaShift = 18
	RegisterConfFieldTxlsbfirstdmaMask  = 0x40000
)

// GetTxlsbfirstdma 1:the data in DMA/APB transform from low bits. 0:the data from DMA/APB transform from high bits.
func (r *RegisterConfType) GetTxlsbfirstdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxlsbfirstdmaMask) != 0
}

// SetTxlsbfirstdma 1:the data in DMA/APB transform from low bits. 0:the data from DMA/APB transform from high bits.
func (r *RegisterConfType) SetTxlsbfirstdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxlsbfirstdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxlsbfirstdmaMask)
	}
}

const (
	RegisterConfFieldRxlsbfirstdmaShift = 19
	RegisterConfFieldRxlsbfirstdmaMask  = 0x80000
)

// GetRxlsbfirstdma 1:the data in DMA/APB transform from low bits. 0:the data from DMA/APB transform from high bits.
func (r *RegisterConfType) GetRxlsbfirstdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxlsbfirstdmaMask) != 0
}

// SetRxlsbfirstdma 1:the data in DMA/APB transform from low bits. 0:the data from DMA/APB transform from high bits.
func (r *RegisterConfType) SetRxlsbfirstdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxlsbfirstdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxlsbfirstdmaMask)
	}
}

const (
	RegisterConfFieldSigloopbackShift = 20
	RegisterConfFieldSigloopbackMask  = 0x100000
)

// GetSigloopback Enable signal loopback mode with transmitter module and receiver module sharing the same WS and BCK signals.
func (r *RegisterConfType) GetSigloopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldSigloopbackMask) != 0
}

// SetSigloopback Enable signal loopback mode with transmitter module and receiver module sharing the same WS and BCK signals.
func (r *RegisterConfType) SetSigloopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldSigloopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldSigloopbackMask)
	}
}

const (
	RegisterConfFieldTxfiforesetstShift = 21
	RegisterConfFieldTxfiforesetstMask  = 0x200000
)

// GetTxfiforesetst I2S TX FIFO reset status. 1: I2S_TX_FIFO_RESET is not completed. 0: I2S_TX_FIFO_RESET is completed.
func (r *RegisterConfType) GetTxfiforesetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxfiforesetstMask) != 0
}

const (
	RegisterConfFieldRxfiforesetstShift = 22
	RegisterConfFieldRxfiforesetstMask  = 0x400000
)

// GetRxfiforesetst I2S RX FIFO reset status. 1: I2S_RX_FIFO_RESET is not completed. 0: I2S_RX_FIFO_RESET is completed.
func (r *RegisterConfType) GetRxfiforesetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxfiforesetstMask) != 0
}

const (
	RegisterConfFieldTxresetstShift = 23
	RegisterConfFieldTxresetstMask  = 0x800000
)

// GetTxresetst I2S TX reset status. 1: I2S_TX_RESET is not completed. 0: I2S_TX_RESET is completed.
func (r *RegisterConfType) GetTxresetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxresetstMask) != 0
}

const (
	RegisterConfFieldTxdmaequalShift = 24
	RegisterConfFieldTxdmaequalMask  = 0x1000000
)

// GetTxdmaequal 1: Data in left channel is equal to data in right channel. 0: Data in left channel is not equal to data in right channel.
func (r *RegisterConfType) GetTxdmaequal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxdmaequalMask) != 0
}

// SetTxdmaequal 1: Data in left channel is equal to data in right channel. 0: Data in left channel is not equal to data in right channel.
func (r *RegisterConfType) SetTxdmaequal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxdmaequalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxdmaequalMask)
	}
}

const (
	RegisterConfFieldRxdmaequalShift = 25
	RegisterConfFieldRxdmaequalMask  = 0x2000000
)

// GetRxdmaequal 1: Data in left channel is equal to data in right channel. 0: Data in left channel is not equal to data in right channel.
func (r *RegisterConfType) GetRxdmaequal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxdmaequalMask) != 0
}

// SetRxdmaequal 1: Data in left channel is equal to data in right channel. 0: Data in left channel is not equal to data in right channel.
func (r *RegisterConfType) SetRxdmaequal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxdmaequalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxdmaequalMask)
	}
}

const (
	RegisterConfFieldPrereqenShift = 26
	RegisterConfFieldPrereqenMask  = 0x4000000
)

// GetPrereqen Set this bit to enable I2S to prepare data earlier.
func (r *RegisterConfType) GetPrereqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldPrereqenMask) != 0
}

// SetPrereqen Set this bit to enable I2S to prepare data earlier.
func (r *RegisterConfType) SetPrereqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldPrereqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldPrereqenMask)
	}
}

const (
	RegisterConfFieldTxbigendianShift = 27
	RegisterConfFieldTxbigendianMask  = 0x8000000
)

// GetTxbigendian I2S TX byte endianness.
func (r *RegisterConfType) GetTxbigendian() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxbigendianMask) != 0
}

// SetTxbigendian I2S TX byte endianness.
func (r *RegisterConfType) SetTxbigendian(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxbigendianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxbigendianMask)
	}
}

const (
	RegisterConfFieldRxbigendianShift = 28
	RegisterConfFieldRxbigendianMask  = 0x10000000
)

// GetRxbigendian I2S RX byte endianness.
func (r *RegisterConfType) GetRxbigendian() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxbigendianMask) != 0
}

// SetRxbigendian I2S RX byte endianness.
func (r *RegisterConfType) SetRxbigendian(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxbigendianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxbigendianMask)
	}
}

const (
	RegisterConfFieldRxresetstShift = 29
	RegisterConfFieldRxresetstMask  = 0x20000000
)

// GetRxresetst I2S RX reset status. 1: I2S_RX_RESET is not completed. 0: I2S_RX_RESET is completed.
func (r *RegisterConfType) GetRxresetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxresetstMask) != 0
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
	RegisterIntrawFieldRxtakedataintrawShift = 0
	RegisterIntrawFieldRxtakedataintrawMask  = 0x1
)

// GetRxtakedataintraw The raw interrupt status bit for I2S_RX_TAKE_DATA_INT interrupt.
func (r *RegisterIntrawType) GetRxtakedataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxtakedataintrawMask) != 0
}

const (
	RegisterIntrawFieldTxputdataintrawShift = 1
	RegisterIntrawFieldTxputdataintrawMask  = 0x2
)

// GetTxputdataintraw The raw interrupt status bit for I2S_TX_PUT_DATA_INT interrupt.
func (r *RegisterIntrawType) GetTxputdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxputdataintrawMask) != 0
}

const (
	RegisterIntrawFieldRxwfullintrawShift = 2
	RegisterIntrawFieldRxwfullintrawMask  = 0x4
)

// GetRxwfullintraw The raw interrupt status bit for I2S_RX_WFULL_INT interrupt.
func (r *RegisterIntrawType) GetRxwfullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxwfullintrawMask) != 0
}

const (
	RegisterIntrawFieldRxremptyintrawShift = 3
	RegisterIntrawFieldRxremptyintrawMask  = 0x8
)

// GetRxremptyintraw The raw interrupt status bit for I2S_RX_REMPTY_INT interrupt.
func (r *RegisterIntrawType) GetRxremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldTxwfullintrawShift = 4
	RegisterIntrawFieldTxwfullintrawMask  = 0x10
)

// GetTxwfullintraw The raw interrupt status bit for I2S_TX_WFULL_INT interrupt.
func (r *RegisterIntrawType) GetTxwfullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxwfullintrawMask) != 0
}

const (
	RegisterIntrawFieldTxremptyintrawShift = 5
	RegisterIntrawFieldTxremptyintrawMask  = 0x20
)

// GetTxremptyintraw The raw interrupt status bit for I2S_TX_REMPTY_INT interrupt.
func (r *RegisterIntrawType) GetTxremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldRxhungintrawShift = 6
	RegisterIntrawFieldRxhungintrawMask  = 0x40
)

// GetRxhungintraw The raw interrupt status bit for I2S_RX_HUNG_INT interrupt.
func (r *RegisterIntrawType) GetRxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldTxhungintrawShift = 7
	RegisterIntrawFieldTxhungintrawMask  = 0x80
)

// GetTxhungintraw The raw interrupt status bit for I2S_TX_HUNG_INT interrupt.
func (r *RegisterIntrawType) GetTxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldIndoneintrawShift = 8
	RegisterIntrawFieldIndoneintrawMask  = 0x100
)

// GetIndoneintraw The raw interrupt status bit for I2S_IN_DONE_INT interrupt.
func (r *RegisterIntrawType) GetIndoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndoneintrawMask) != 0
}

const (
	RegisterIntrawFieldInsuceofintrawShift = 9
	RegisterIntrawFieldInsuceofintrawMask  = 0x200
)

// GetInsuceofintraw The raw interrupt status bit for I2S_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntrawType) GetInsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInsuceofintrawMask) != 0
}

const (
	RegisterIntrawFieldInerreofintrawShift = 10
	RegisterIntrawFieldInerreofintrawMask  = 0x400
)

// GetInerreofintraw Reserved.
func (r *RegisterIntrawType) GetInerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInerreofintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdoneintrawShift = 11
	RegisterIntrawFieldOutdoneintrawMask  = 0x800
)

// GetOutdoneintraw The raw interrupt status bit for I2S_OUT_DONE_INT interrupt.
func (r *RegisterIntrawType) GetOutdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldOuteofintrawShift = 12
	RegisterIntrawFieldOuteofintrawMask  = 0x1000
)

// GetOuteofintraw The raw interrupt status bit for I2S_OUT_EOF_INT interrupt.
func (r *RegisterIntrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuteofintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscrerrintrawShift = 13
	RegisterIntrawFieldIndscrerrintrawMask  = 0x2000
)

// GetIndscrerrintraw The raw interrupt status bit for I2S_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntrawType) GetIndscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdscrerrintrawShift = 14
	RegisterIntrawFieldOutdscrerrintrawMask  = 0x4000
)

// GetOutdscrerrintraw The raw interrupt status bit for I2S_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntrawType) GetOutdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscremptyintrawShift = 15
	RegisterIntrawFieldIndscremptyintrawMask  = 0x8000
)

// GetIndscremptyintraw The raw interrupt status bit for I2S_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntrawType) GetIndscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldOuttotaleofintrawShift = 16
	RegisterIntrawFieldOuttotaleofintrawMask  = 0x10000
)

// GetOuttotaleofintraw The raw interrupt status bit for I2S_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntrawType) GetOuttotaleofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuttotaleofintrawMask) != 0
}

const (
	RegisterIntrawFieldVsyncintrawShift = 17
	RegisterIntrawFieldVsyncintrawMask  = 0x20000
)

// GetVsyncintraw The raw interrupt status bit for I2S_V_SYNC_INT interrupt.
func (r *RegisterIntrawType) GetVsyncintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldVsyncintrawMask) != 0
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
	RegisterIntstFieldRxtakedataintstShift = 0
	RegisterIntstFieldRxtakedataintstMask  = 0x1
)

// GetRxtakedataintst The masked interrupt status bit for I2S_RX_TAKE_DATA_INT interrupt.
func (r *RegisterIntstType) GetRxtakedataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxtakedataintstMask) != 0
}

const (
	RegisterIntstFieldTxputdataintstShift = 1
	RegisterIntstFieldTxputdataintstMask  = 0x2
)

// GetTxputdataintst The masked interrupt status bit for I2S_TX_PUT_DATA_INT interrupt.
func (r *RegisterIntstType) GetTxputdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxputdataintstMask) != 0
}

const (
	RegisterIntstFieldRxwfullintstShift = 2
	RegisterIntstFieldRxwfullintstMask  = 0x4
)

// GetRxwfullintst The masked interrupt status bit for I2S_RX_WFULL_INT interrupt.
func (r *RegisterIntstType) GetRxwfullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxwfullintstMask) != 0
}

const (
	RegisterIntstFieldRxremptyintstShift = 3
	RegisterIntstFieldRxremptyintstMask  = 0x8
)

// GetRxremptyintst The masked interrupt status bit for I2S_RX_REMPTY_INT interrupt.
func (r *RegisterIntstType) GetRxremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxremptyintstMask) != 0
}

const (
	RegisterIntstFieldTxwfullintstShift = 4
	RegisterIntstFieldTxwfullintstMask  = 0x10
)

// GetTxwfullintst The masked interrupt status bit for I2S_TX_WFULL_INT interrupt.
func (r *RegisterIntstType) GetTxwfullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxwfullintstMask) != 0
}

const (
	RegisterIntstFieldTxremptyintstShift = 5
	RegisterIntstFieldTxremptyintstMask  = 0x20
)

// GetTxremptyintst The masked interrupt status bit for I2S_TX_REMPTY_INT interrupt.
func (r *RegisterIntstType) GetTxremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxremptyintstMask) != 0
}

const (
	RegisterIntstFieldRxhungintstShift = 6
	RegisterIntstFieldRxhungintstMask  = 0x40
)

// GetRxhungintst The masked interrupt status bit for I2S_RX_HUNG_INT interrupt.
func (r *RegisterIntstType) GetRxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxhungintstMask) != 0
}

const (
	RegisterIntstFieldTxhungintstShift = 7
	RegisterIntstFieldTxhungintstMask  = 0x80
)

// GetTxhungintst The masked interrupt status bit for I2S_TX_HUNG_INT interrupt.
func (r *RegisterIntstType) GetTxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxhungintstMask) != 0
}

const (
	RegisterIntstFieldIndoneintstShift = 8
	RegisterIntstFieldIndoneintstMask  = 0x100
)

// GetIndoneintst The masked interrupt status bit for I2S_IN_DONE_INT interrupt.
func (r *RegisterIntstType) GetIndoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndoneintstMask) != 0
}

const (
	RegisterIntstFieldInsuceofintstShift = 9
	RegisterIntstFieldInsuceofintstMask  = 0x200
)

// GetInsuceofintst The masked interrupt status bit for I2S_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntstType) GetInsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInsuceofintstMask) != 0
}

const (
	RegisterIntstFieldInerreofintstShift = 10
	RegisterIntstFieldInerreofintstMask  = 0x400
)

// GetInerreofintst Reserved.
func (r *RegisterIntstType) GetInerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInerreofintstMask) != 0
}

const (
	RegisterIntstFieldOutdoneintstShift = 11
	RegisterIntstFieldOutdoneintstMask  = 0x800
)

// GetOutdoneintst The masked interrupt status bit for I2S_OUT_DONE_INT interrupt.
func (r *RegisterIntstType) GetOutdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdoneintstMask) != 0
}

const (
	RegisterIntstFieldOuteofintstShift = 12
	RegisterIntstFieldOuteofintstMask  = 0x1000
)

// GetOuteofintst The masked interrupt status bit for I2S_OUT_EOF_INT interrupt.
func (r *RegisterIntstType) GetOuteofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuteofintstMask) != 0
}

const (
	RegisterIntstFieldIndscrerrintstShift = 13
	RegisterIntstFieldIndscrerrintstMask  = 0x2000
)

// GetIndscrerrintst The masked interrupt status bit for I2S_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntstType) GetIndscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscrerrintstMask) != 0
}

const (
	RegisterIntstFieldOutdscrerrintstShift = 14
	RegisterIntstFieldOutdscrerrintstMask  = 0x4000
)

// GetOutdscrerrintst The masked interrupt status bit for I2S_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntstType) GetOutdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdscrerrintstMask) != 0
}

const (
	RegisterIntstFieldIndscremptyintstShift = 15
	RegisterIntstFieldIndscremptyintstMask  = 0x8000
)

// GetIndscremptyintst The masked interrupt status bit for I2S_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntstType) GetIndscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscremptyintstMask) != 0
}

const (
	RegisterIntstFieldOuttotaleofintstShift = 16
	RegisterIntstFieldOuttotaleofintstMask  = 0x10000
)

// GetOuttotaleofintst The masked interrupt status bit for I2S_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntstType) GetOuttotaleofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuttotaleofintstMask) != 0
}

const (
	RegisterIntstFieldVsyncintstShift = 17
	RegisterIntstFieldVsyncintstMask  = 0x20000
)

// GetVsyncintst The masked interrupt status bit for I2S_V_SYNC_INT interrupt.
func (r *RegisterIntstType) GetVsyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldVsyncintstMask) != 0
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
	RegisterIntenaFieldRxtakedataintenaShift = 0
	RegisterIntenaFieldRxtakedataintenaMask  = 0x1
)

// GetRxtakedataintena The interrupt enable bit for I2S_RX_TAKE_DATA_INT interrupt.
func (r *RegisterIntenaType) GetRxtakedataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxtakedataintenaMask) != 0
}

// SetRxtakedataintena The interrupt enable bit for I2S_RX_TAKE_DATA_INT interrupt.
func (r *RegisterIntenaType) SetRxtakedataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxtakedataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxtakedataintenaMask)
	}
}

const (
	RegisterIntenaFieldTxputdataintenaShift = 1
	RegisterIntenaFieldTxputdataintenaMask  = 0x2
)

// GetTxputdataintena The interrupt enable bit for I2S_TX_PUT_DATA_INT interrupt.
func (r *RegisterIntenaType) GetTxputdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxputdataintenaMask) != 0
}

// SetTxputdataintena The interrupt enable bit for I2S_TX_PUT_DATA_INT interrupt.
func (r *RegisterIntenaType) SetTxputdataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxputdataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxputdataintenaMask)
	}
}

const (
	RegisterIntenaFieldRxwfullintenaShift = 2
	RegisterIntenaFieldRxwfullintenaMask  = 0x4
)

// GetRxwfullintena The interrupt enable bit for I2S_RX_WFULL_INT interrupt.
func (r *RegisterIntenaType) GetRxwfullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxwfullintenaMask) != 0
}

// SetRxwfullintena The interrupt enable bit for I2S_RX_WFULL_INT interrupt.
func (r *RegisterIntenaType) SetRxwfullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxwfullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxwfullintenaMask)
	}
}

const (
	RegisterIntenaFieldRxremptyintenaShift = 3
	RegisterIntenaFieldRxremptyintenaMask  = 0x8
)

// GetRxremptyintena The interrupt enable bit for I2S_RX_REMPTY_INT interrupt.
func (r *RegisterIntenaType) GetRxremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxremptyintenaMask) != 0
}

// SetRxremptyintena The interrupt enable bit for I2S_RX_REMPTY_INT interrupt.
func (r *RegisterIntenaType) SetRxremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldTxwfullintenaShift = 4
	RegisterIntenaFieldTxwfullintenaMask  = 0x10
)

// GetTxwfullintena The interrupt enable bit for I2S_TX_WFULL_INT interrupt.
func (r *RegisterIntenaType) GetTxwfullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxwfullintenaMask) != 0
}

// SetTxwfullintena The interrupt enable bit for I2S_TX_WFULL_INT interrupt.
func (r *RegisterIntenaType) SetTxwfullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxwfullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxwfullintenaMask)
	}
}

const (
	RegisterIntenaFieldTxremptyintenaShift = 5
	RegisterIntenaFieldTxremptyintenaMask  = 0x20
)

// GetTxremptyintena The interrupt enable bit for I2S_TX_REMPTY_INT interrupt.
func (r *RegisterIntenaType) GetTxremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxremptyintenaMask) != 0
}

// SetTxremptyintena The interrupt enable bit for I2S_TX_REMPTY_INT interrupt.
func (r *RegisterIntenaType) SetTxremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldRxhungintenaShift = 6
	RegisterIntenaFieldRxhungintenaMask  = 0x40
)

// GetRxhungintena The interrupt enable bit for I2S_RX_HUNG_INT interrupt.
func (r *RegisterIntenaType) GetRxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxhungintenaMask) != 0
}

// SetRxhungintena The interrupt enable bit for I2S_RX_HUNG_INT interrupt.
func (r *RegisterIntenaType) SetRxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldTxhungintenaShift = 7
	RegisterIntenaFieldTxhungintenaMask  = 0x80
)

// GetTxhungintena The interrupt enable bit for I2S_TX_HUNG_INT interrupt.
func (r *RegisterIntenaType) GetTxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxhungintenaMask) != 0
}

// SetTxhungintena The interrupt enable bit for I2S_TX_HUNG_INT interrupt.
func (r *RegisterIntenaType) SetTxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldIndoneintenaShift = 8
	RegisterIntenaFieldIndoneintenaMask  = 0x100
)

// GetIndoneintena The interrupt enable bit for I2S_IN_DONE_INT interrupt.
func (r *RegisterIntenaType) GetIndoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndoneintenaMask) != 0
}

// SetIndoneintena The interrupt enable bit for I2S_IN_DONE_INT interrupt.
func (r *RegisterIntenaType) SetIndoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndoneintenaMask)
	}
}

const (
	RegisterIntenaFieldInsuceofintenaShift = 9
	RegisterIntenaFieldInsuceofintenaMask  = 0x200
)

// GetInsuceofintena The interrupt enable bit for I2S_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntenaType) GetInsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInsuceofintenaMask) != 0
}

// SetInsuceofintena The interrupt enable bit for I2S_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntenaType) SetInsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInsuceofintenaMask)
	}
}

const (
	RegisterIntenaFieldInerreofintenaShift = 10
	RegisterIntenaFieldInerreofintenaMask  = 0x400
)

// GetInerreofintena Reserved.
func (r *RegisterIntenaType) GetInerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInerreofintenaMask) != 0
}

// SetInerreofintena Reserved.
func (r *RegisterIntenaType) SetInerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInerreofintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdoneintenaShift = 11
	RegisterIntenaFieldOutdoneintenaMask  = 0x800
)

// GetOutdoneintena The interrupt enable bit for I2S_OUT_DONE_INT interrupt.
func (r *RegisterIntenaType) GetOutdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdoneintenaMask) != 0
}

// SetOutdoneintena The interrupt enable bit for I2S_OUT_DONE_INT interrupt.
func (r *RegisterIntenaType) SetOutdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldOuteofintenaShift = 12
	RegisterIntenaFieldOuteofintenaMask  = 0x1000
)

// GetOuteofintena The interrupt enable bit for I2S_OUT_EOF_INT interrupt.
func (r *RegisterIntenaType) GetOuteofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuteofintenaMask) != 0
}

// SetOuteofintena The interrupt enable bit for I2S_OUT_EOF_INT interrupt.
func (r *RegisterIntenaType) SetOuteofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuteofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuteofintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscrerrintenaShift = 13
	RegisterIntenaFieldIndscrerrintenaMask  = 0x2000
)

// GetIndscrerrintena The interrupt enable bit for I2S_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) GetIndscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscrerrintenaMask) != 0
}

// SetIndscrerrintena The interrupt enable bit for I2S_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) SetIndscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdscrerrintenaShift = 14
	RegisterIntenaFieldOutdscrerrintenaMask  = 0x4000
)

// GetOutdscrerrintena The interrupt enable bit for I2S_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) GetOutdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdscrerrintenaMask) != 0
}

// SetOutdscrerrintena The interrupt enable bit for I2S_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) SetOutdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscremptyintenaShift = 15
	RegisterIntenaFieldIndscremptyintenaMask  = 0x8000
)

// GetIndscremptyintena The interrupt enable bit for I2S_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntenaType) GetIndscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscremptyintenaMask) != 0
}

// SetIndscremptyintena The interrupt enable bit for I2S_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntenaType) SetIndscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldOuttotaleofintenaShift = 16
	RegisterIntenaFieldOuttotaleofintenaMask  = 0x10000
)

// GetOuttotaleofintena The interrupt enable bit for I2S_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntenaType) GetOuttotaleofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuttotaleofintenaMask) != 0
}

// SetOuttotaleofintena The interrupt enable bit for I2S_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntenaType) SetOuttotaleofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuttotaleofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuttotaleofintenaMask)
	}
}

const (
	RegisterIntenaFieldVsyncintenaShift = 17
	RegisterIntenaFieldVsyncintenaMask  = 0x20000
)

// GetVsyncintena The interrupt enable bit for I2S_V_SYNC_INT interrupt.
func (r *RegisterIntenaType) GetVsyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldVsyncintenaMask) != 0
}

// SetVsyncintena The interrupt enable bit for I2S_V_SYNC_INT interrupt.
func (r *RegisterIntenaType) SetVsyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldVsyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldVsyncintenaMask)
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
	RegisterIntclrFieldTakedataintclrShift = 0
	RegisterIntclrFieldTakedataintclrMask  = 0x1
)

// SetTakedataintclr Set this bit to clear I2S_RX_TAKE_DATA_INT interrupt.
func (r *RegisterIntclrType) SetTakedataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTakedataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTakedataintclrMask)
	}
}

const (
	RegisterIntclrFieldPutdataintclrShift = 1
	RegisterIntclrFieldPutdataintclrMask  = 0x2
)

// SetPutdataintclr Set this bit to clear I2S_TX_PUT_DATA_INT interrupt.
func (r *RegisterIntclrType) SetPutdataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPutdataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPutdataintclrMask)
	}
}

const (
	RegisterIntclrFieldRxwfullintclrShift = 2
	RegisterIntclrFieldRxwfullintclrMask  = 0x4
)

// SetRxwfullintclr Set this bit to clear I2S_RX_WFULL_INT interrupt.
func (r *RegisterIntclrType) SetRxwfullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxwfullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxwfullintclrMask)
	}
}

const (
	RegisterIntclrFieldRxremptyintclrShift = 3
	RegisterIntclrFieldRxremptyintclrMask  = 0x8
)

// SetRxremptyintclr Set this bit to clear I2S_RX_REMPTY_INT interrupt.
func (r *RegisterIntclrType) SetRxremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldTxwfullintclrShift = 4
	RegisterIntclrFieldTxwfullintclrMask  = 0x10
)

// SetTxwfullintclr Set this bit to clear I2S_TX_WFULL_INT interrupt.
func (r *RegisterIntclrType) SetTxwfullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxwfullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxwfullintclrMask)
	}
}

const (
	RegisterIntclrFieldTxremptyintclrShift = 5
	RegisterIntclrFieldTxremptyintclrMask  = 0x20
)

// SetTxremptyintclr Set this bit to clear I2S_TX_REMPTY_INT interrupt.
func (r *RegisterIntclrType) SetTxremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldRxhungintclrShift = 6
	RegisterIntclrFieldRxhungintclrMask  = 0x40
)

// SetRxhungintclr Set this bit to clear I2S_RX_HUNG_INT interrupt.
func (r *RegisterIntclrType) SetRxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldTxhungintclrShift = 7
	RegisterIntclrFieldTxhungintclrMask  = 0x80
)

// SetTxhungintclr Set this bit to clear I2S_TX_HUNG_INT interrupt.
func (r *RegisterIntclrType) SetTxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldIndoneintclrShift = 8
	RegisterIntclrFieldIndoneintclrMask  = 0x100
)

// SetIndoneintclr Set this bit to clear I2S_IN_DONE_INT interrupt.
func (r *RegisterIntclrType) SetIndoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndoneintclrMask)
	}
}

const (
	RegisterIntclrFieldInsuceofintclrShift = 9
	RegisterIntclrFieldInsuceofintclrMask  = 0x200
)

// SetInsuceofintclr Set this bit to clear I2S_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntclrType) SetInsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInsuceofintclrMask)
	}
}

const (
	RegisterIntclrFieldInerreofintclrShift = 10
	RegisterIntclrFieldInerreofintclrMask  = 0x400
)

// SetInerreofintclr Reserved.
func (r *RegisterIntclrType) SetInerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInerreofintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdoneintclrShift = 11
	RegisterIntclrFieldOutdoneintclrMask  = 0x800
)

// SetOutdoneintclr Set this bit to clear I2S_OUT_DONE_INT interrupt.
func (r *RegisterIntclrType) SetOutdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldOuteofintclrShift = 12
	RegisterIntclrFieldOuteofintclrMask  = 0x1000
)

// SetOuteofintclr Set this bit to clear I2S_OUT_EOF_INT interrupt.
func (r *RegisterIntclrType) SetOuteofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuteofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuteofintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscrerrintclrShift = 13
	RegisterIntclrFieldIndscrerrintclrMask  = 0x2000
)

// SetIndscrerrintclr Set this bit to clear I2S_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntclrType) SetIndscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdscrerrintclrShift = 14
	RegisterIntclrFieldOutdscrerrintclrMask  = 0x4000
)

// SetOutdscrerrintclr Set this bit to clear I2S_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntclrType) SetOutdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscremptyintclrShift = 15
	RegisterIntclrFieldIndscremptyintclrMask  = 0x8000
)

// SetIndscremptyintclr Set this bit to clear I2S_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntclrType) SetIndscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldOuttotaleofintclrShift = 16
	RegisterIntclrFieldOuttotaleofintclrMask  = 0x10000
)

// SetOuttotaleofintclr Set this bit to clear I2S_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntclrType) SetOuttotaleofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuttotaleofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuttotaleofintclrMask)
	}
}

const (
	RegisterIntclrFieldVsyncintclrShift = 17
	RegisterIntclrFieldVsyncintclrMask  = 0x20000
)

// SetVsyncintclr Set this bit to clear I2S_V_SYNC_INT interrupt.
func (r *RegisterIntclrType) SetVsyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldVsyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldVsyncintclrMask)
	}
}

// RegisterTimingType I2S timing register
type RegisterTimingType uint32

func (r *RegisterTimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimingFieldTxbckindelayShift = 0
	RegisterTimingFieldTxbckindelayMask  = 0x3
)

// GetTxbckindelay Number of delay cycles for BCK signal into the transmitter based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetTxbckindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckindelayMask) >> RegisterTimingFieldTxbckindelayShift)
}

// SetTxbckindelay Number of delay cycles for BCK signal into the transmitter based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetTxbckindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckindelayMask)|(uint32(value)<<RegisterTimingFieldTxbckindelayShift))
}

const (
	RegisterTimingFieldTxwsindelayShift = 2
	RegisterTimingFieldTxwsindelayMask  = 0xc
)

// GetTxwsindelay Number of delay cycles for WS signal into the transmitter based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetTxwsindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxwsindelayMask) >> RegisterTimingFieldTxwsindelayShift)
}

// SetTxwsindelay Number of delay cycles for WS signal into the transmitter based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetTxwsindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxwsindelayMask)|(uint32(value)<<RegisterTimingFieldTxwsindelayShift))
}

const (
	RegisterTimingFieldRxbckindelayShift = 4
	RegisterTimingFieldRxbckindelayMask  = 0x30
)

// GetRxbckindelay Number of delay cycles for BCK signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetRxbckindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxbckindelayMask) >> RegisterTimingFieldRxbckindelayShift)
}

// SetRxbckindelay Number of delay cycles for BCK signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetRxbckindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxbckindelayMask)|(uint32(value)<<RegisterTimingFieldRxbckindelayShift))
}

const (
	RegisterTimingFieldRxwsindelayShift = 6
	RegisterTimingFieldRxwsindelayMask  = 0xc0
)

// GetRxwsindelay Number of delay cycles for WS signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetRxwsindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxwsindelayMask) >> RegisterTimingFieldRxwsindelayShift)
}

// SetRxwsindelay Number of delay cycles for WS signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetRxwsindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxwsindelayMask)|(uint32(value)<<RegisterTimingFieldRxwsindelayShift))
}

const (
	RegisterTimingFieldRxsdindelayShift = 8
	RegisterTimingFieldRxsdindelayMask  = 0x300
)

// GetRxsdindelay Number of delay cycles for SD signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetRxsdindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxsdindelayMask) >> RegisterTimingFieldRxsdindelayShift)
}

// SetRxsdindelay Number of delay cycles for SD signal into the receiver based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetRxsdindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxsdindelayMask)|(uint32(value)<<RegisterTimingFieldRxsdindelayShift))
}

const (
	RegisterTimingFieldTxbckoutdelayShift = 10
	RegisterTimingFieldTxbckoutdelayMask  = 0xc00
)

// GetTxbckoutdelay Number of delay cycles for BCK signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) GetTxbckoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckoutdelayMask) >> RegisterTimingFieldTxbckoutdelayShift)
}

// SetTxbckoutdelay Number of delay cycles for BCK signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) SetTxbckoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxbckoutdelayShift))
}

const (
	RegisterTimingFieldTxwsoutdelayShift = 12
	RegisterTimingFieldTxwsoutdelayMask  = 0x3000
)

// GetTxwsoutdelay Number of delay cycles for WS signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) GetTxwsoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxwsoutdelayMask) >> RegisterTimingFieldTxwsoutdelayShift)
}

// SetTxwsoutdelay Number of delay cycles for WS signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) SetTxwsoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxwsoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxwsoutdelayShift))
}

const (
	RegisterTimingFieldTxsdoutdelayShift = 14
	RegisterTimingFieldTxsdoutdelayMask  = 0xc000
)

// GetTxsdoutdelay Number of delay cycles for SD signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) GetTxsdoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxsdoutdelayMask) >> RegisterTimingFieldTxsdoutdelayShift)
}

// SetTxsdoutdelay Number of delay cycles for SD signal out of the transmitter based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) SetTxsdoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxsdoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxsdoutdelayShift))
}

const (
	RegisterTimingFieldRxwsoutdelayShift = 16
	RegisterTimingFieldRxwsoutdelayMask  = 0x30000
)

// GetRxwsoutdelay Number of delay cycles for WS signal out of the receiver based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) GetRxwsoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxwsoutdelayMask) >> RegisterTimingFieldRxwsoutdelayShift)
}

// SetRxwsoutdelay Number of delay cycles for WS signal out of the receiver based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) SetRxwsoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxwsoutdelayMask)|(uint32(value)<<RegisterTimingFieldRxwsoutdelayShift))
}

const (
	RegisterTimingFieldRxbckoutdelayShift = 18
	RegisterTimingFieldRxbckoutdelayMask  = 0xc0000
)

// GetRxbckoutdelay Number of delay cycles for BCK signal out of the receiver based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) GetRxbckoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxbckoutdelayMask) >> RegisterTimingFieldRxbckoutdelayShift)
}

// SetRxbckoutdelay Number of delay cycles for BCK signal out of the receiver based on I2S0_CLK. 0: delayed by 0 cycle. 1: delayed by 1 cycle. 2: delayed by 2 cycles. 3: delayed by 3 cycles.
func (r *RegisterTimingType) SetRxbckoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxbckoutdelayMask)|(uint32(value)<<RegisterTimingFieldRxbckoutdelayShift))
}

const (
	RegisterTimingFieldTxdsyncswShift = 20
	RegisterTimingFieldTxdsyncswMask  = 0x100000
)

// GetTxdsyncsw Set this bit to synchronize signals into the transmitter by two flip-flop synchronizer. 0: the signals will be firstly clocked by rising clock edge , then clocked by falling clock edge. 1: the signals will be firstly clocked by falling clock edge, then clocked by rising clock edge.
func (r *RegisterTimingType) GetTxdsyncsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxdsyncswMask) != 0
}

// SetTxdsyncsw Set this bit to synchronize signals into the transmitter by two flip-flop synchronizer. 0: the signals will be firstly clocked by rising clock edge , then clocked by falling clock edge. 1: the signals will be firstly clocked by falling clock edge, then clocked by rising clock edge.
func (r *RegisterTimingType) SetTxdsyncsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldTxdsyncswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxdsyncswMask)
	}
}

const (
	RegisterTimingFieldRxdsyncswShift = 21
	RegisterTimingFieldRxdsyncswMask  = 0x200000
)

// GetRxdsyncsw Set this bit to synchronize signals into the receiver by two flip-flop synchronizer. 0: the signals will be clocked by rising clock edge firstly, then clocked by falling clock edge. 1: the signals will be clocked by falling clock edge firstly, then clocked by rising clock edge.
func (r *RegisterTimingType) GetRxdsyncsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxdsyncswMask) != 0
}

// SetRxdsyncsw Set this bit to synchronize signals into the receiver by two flip-flop synchronizer. 0: the signals will be clocked by rising clock edge firstly, then clocked by falling clock edge. 1: the signals will be clocked by falling clock edge firstly, then clocked by rising clock edge.
func (r *RegisterTimingType) SetRxdsyncsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldRxdsyncswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxdsyncswMask)
	}
}

const (
	RegisterTimingFieldDataenabledelayShift = 22
	RegisterTimingFieldDataenabledelayMask  = 0xc00000
)

// GetDataenabledelay Number of delay cycles for data valid flag based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) GetDataenabledelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldDataenabledelayMask) >> RegisterTimingFieldDataenabledelayShift)
}

// SetDataenabledelay Number of delay cycles for data valid flag based on I2S0_CLK. 0: delayed by 1.5 cycles. 1: delayed by 2.5 cycles. 2: delayed by 3.5 cycles. 3: delayed by 4.5 cycles.
func (r *RegisterTimingType) SetDataenabledelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldDataenabledelayMask)|(uint32(value)<<RegisterTimingFieldDataenabledelayShift))
}

const (
	RegisterTimingFieldTxbckininvShift = 24
	RegisterTimingFieldTxbckininvMask  = 0x1000000
)

// GetTxbckininv Set this bit to invert BCK signal input to the slave transmitter.
func (r *RegisterTimingType) GetTxbckininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckininvMask) != 0
}

// SetTxbckininv Set this bit to invert BCK signal input to the slave transmitter.
func (r *RegisterTimingType) SetTxbckininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldTxbckininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckininvMask)
	}
}

// RegisterFifoconfType I2S FIFO configuration register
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
	RegisterFifoconfFieldRxdatanumShift = 0
	RegisterFifoconfFieldRxdatanumMask  = 0x3f
)

// GetRxdatanum I2S_RX_TAKE_DATA_INT is triggered when the left and right channel data number in RX FIFO is larger than the value of I2S_RX_DATA_NUM[5:0]. (RX FIFO is almost full threshold.)
func (r *RegisterFifoconfType) GetRxdatanum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxdatanumMask) >> RegisterFifoconfFieldRxdatanumShift)
}

// SetRxdatanum I2S_RX_TAKE_DATA_INT is triggered when the left and right channel data number in RX FIFO is larger than the value of I2S_RX_DATA_NUM[5:0]. (RX FIFO is almost full threshold.)
func (r *RegisterFifoconfType) SetRxdatanum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxdatanumMask)|(uint32(value)<<RegisterFifoconfFieldRxdatanumShift))
}

const (
	RegisterFifoconfFieldTxdatanumShift = 6
	RegisterFifoconfFieldTxdatanumMask  = 0xfc0
)

// GetTxdatanum I2S_TX_PUT_DATA_INT is triggered when the left and right channel data number in TX FIFO is smaller than the value of I2S_TX_DATA_NUM[5:0]. (TX FIFO is almost empty threshold.)
func (r *RegisterFifoconfType) GetTxdatanum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxdatanumMask) >> RegisterFifoconfFieldTxdatanumShift)
}

// SetTxdatanum I2S_TX_PUT_DATA_INT is triggered when the left and right channel data number in TX FIFO is smaller than the value of I2S_TX_DATA_NUM[5:0]. (TX FIFO is almost empty threshold.)
func (r *RegisterFifoconfType) SetTxdatanum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxdatanumMask)|(uint32(value)<<RegisterFifoconfFieldTxdatanumShift))
}

const (
	RegisterFifoconfFieldDscrenShift = 12
	RegisterFifoconfFieldDscrenMask  = 0x1000
)

// GetDscren Set this bit to enable I2S DMA mode.
func (r *RegisterFifoconfType) GetDscren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldDscrenMask) != 0
}

// SetDscren Set this bit to enable I2S DMA mode.
func (r *RegisterFifoconfType) SetDscren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldDscrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldDscrenMask)
	}
}

const (
	RegisterFifoconfFieldTxfifomodShift = 13
	RegisterFifoconfFieldTxfifomodMask  = 0xe000
)

// GetTxfifomod Transmitter FIFO mode configuration bits
func (r *RegisterFifoconfType) GetTxfifomod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifomodMask) >> RegisterFifoconfFieldTxfifomodShift)
}

// SetTxfifomod Transmitter FIFO mode configuration bits
func (r *RegisterFifoconfType) SetTxfifomod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifomodMask)|(uint32(value)<<RegisterFifoconfFieldTxfifomodShift))
}

const (
	RegisterFifoconfFieldRxfifomodShift = 16
	RegisterFifoconfFieldRxfifomodMask  = 0x70000
)

// GetRxfifomod Receiver FIFO mode configuration bits
func (r *RegisterFifoconfType) GetRxfifomod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifomodMask) >> RegisterFifoconfFieldRxfifomodShift)
}

// SetRxfifomod Receiver FIFO mode configuration bits
func (r *RegisterFifoconfType) SetRxfifomod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifomodMask)|(uint32(value)<<RegisterFifoconfFieldRxfifomodShift))
}

const (
	RegisterFifoconfFieldTxfifomodforceenShift = 19
	RegisterFifoconfFieldTxfifomodforceenMask  = 0x80000
)

// GetTxfifomodforceen The bit should always be set to 1
func (r *RegisterFifoconfType) GetTxfifomodforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifomodforceenMask) != 0
}

// SetTxfifomodforceen The bit should always be set to 1
func (r *RegisterFifoconfType) SetTxfifomodforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldTxfifomodforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifomodforceenMask)
	}
}

const (
	RegisterFifoconfFieldRxfifomodforceenShift = 20
	RegisterFifoconfFieldRxfifomodforceenMask  = 0x100000
)

// GetRxfifomodforceen The bit should always be set to 1
func (r *RegisterFifoconfType) GetRxfifomodforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifomodforceenMask) != 0
}

// SetRxfifomodforceen The bit should always be set to 1
func (r *RegisterFifoconfType) SetRxfifomodforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldRxfifomodforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifomodforceenMask)
	}
}

const (
	RegisterFifoconfFieldRxfifosyncShift = 21
	RegisterFifoconfFieldRxfifosyncMask  = 0x200000
)

// GetRxfifosync force write back rx data to memory
func (r *RegisterFifoconfType) GetRxfifosync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifosyncMask) != 0
}

// SetRxfifosync force write back rx data to memory
func (r *RegisterFifoconfType) SetRxfifosync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldRxfifosyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifosyncMask)
	}
}

const (
	RegisterFifoconfFieldRx24msbenShift = 22
	RegisterFifoconfFieldRx24msbenMask  = 0x400000
)

// GetRx24msben Only useful in rx 24bit mode. 1: the high 24 bits are effective in i2s fifo 0: the low 24 bits are effective in i2s fifo
func (r *RegisterFifoconfType) GetRx24msben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRx24msbenMask) != 0
}

// SetRx24msben Only useful in rx 24bit mode. 1: the high 24 bits are effective in i2s fifo 0: the low 24 bits are effective in i2s fifo
func (r *RegisterFifoconfType) SetRx24msben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldRx24msbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRx24msbenMask)
	}
}

const (
	RegisterFifoconfFieldTx24msbenShift = 23
	RegisterFifoconfFieldTx24msbenMask  = 0x800000
)

// GetTx24msben Only useful in tx 24bit mode. 1: the high 24 bits are effective in i2s fifo 0: the low 24 bits are effective in i2s fifo
func (r *RegisterFifoconfType) GetTx24msben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTx24msbenMask) != 0
}

// SetTx24msben Only useful in tx 24bit mode. 1: the high 24 bits are effective in i2s fifo 0: the low 24 bits are effective in i2s fifo
func (r *RegisterFifoconfType) SetTx24msben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldTx24msbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTx24msbenMask)
	}
}

// RegisterRxeofnumType I2S DMA RX EOF data length
type RegisterRxeofnumType uint32

func (r *RegisterRxeofnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxeofnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxeofnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxeofnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxeofnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxeofnumFieldRxeofnumShift = 0
	RegisterRxeofnumFieldRxeofnumMask  = 0xffffffff
)

// GetRxeofnum The length of data to be received. It will trigger I2S_IN_SUC_EOF_INT.
func (r *RegisterRxeofnumType) GetRxeofnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxeofnumFieldRxeofnumMask) >> RegisterRxeofnumFieldRxeofnumShift)
}

// SetRxeofnum The length of data to be received. It will trigger I2S_IN_SUC_EOF_INT.
func (r *RegisterRxeofnumType) SetRxeofnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxeofnumFieldRxeofnumMask)|(uint32(value)<<RegisterRxeofnumFieldRxeofnumShift))
}

// RegisterConfsigledataType Constant single channel data
type RegisterConfsigledataType uint32

func (r *RegisterConfsigledataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfsigledataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfsigledataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfsigledataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfsigledataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfsigledataFieldSigledataShift = 0
	RegisterConfsigledataFieldSigledataMask  = 0xffffffff
)

// GetSigledata The right channel or left channel transmits constant value stored in this register according to I2S_TX_CHAN_MOD and I2S_TX_MSB_RIGHT.
func (r *RegisterConfsigledataType) GetSigledata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterConfsigledataFieldSigledataMask) >> RegisterConfsigledataFieldSigledataShift)
}

// SetSigledata The right channel or left channel transmits constant value stored in this register according to I2S_TX_CHAN_MOD and I2S_TX_MSB_RIGHT.
func (r *RegisterConfsigledataType) SetSigledata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfsigledataFieldSigledataMask)|(uint32(value)<<RegisterConfsigledataFieldSigledataShift))
}

// RegisterConfchanType I2S channel configuration register
type RegisterConfchanType uint32

func (r *RegisterConfchanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfchanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfchanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfchanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfchanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfchanFieldTxchanmodShift = 0
	RegisterConfchanFieldTxchanmodMask  = 0x7
)

// GetTxchanmod I2S transmitter channel mode configuration bits.
func (r *RegisterConfchanType) GetTxchanmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfchanFieldTxchanmodMask) >> RegisterConfchanFieldTxchanmodShift)
}

// SetTxchanmod I2S transmitter channel mode configuration bits.
func (r *RegisterConfchanType) SetTxchanmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfchanFieldTxchanmodMask)|(uint32(value)<<RegisterConfchanFieldTxchanmodShift))
}

const (
	RegisterConfchanFieldRxchanmodShift = 3
	RegisterConfchanFieldRxchanmodMask  = 0x18
)

// GetRxchanmod I2S receiver channel mode configuration bits.
func (r *RegisterConfchanType) GetRxchanmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfchanFieldRxchanmodMask) >> RegisterConfchanFieldRxchanmodShift)
}

// SetRxchanmod I2S receiver channel mode configuration bits.
func (r *RegisterConfchanType) SetRxchanmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfchanFieldRxchanmodMask)|(uint32(value)<<RegisterConfchanFieldRxchanmodShift))
}

// RegisterOutlinkType I2S DMA TX configuration register
type RegisterOutlinkType uint32

func (r *RegisterOutlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkFieldOutlinkaddrShift = 0
	RegisterOutlinkFieldOutlinkaddrMask  = 0xfffff
)

// GetOutlinkaddr The address of first outlink descriptor.
func (r *RegisterOutlinkType) GetOutlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkaddrMask) >> RegisterOutlinkFieldOutlinkaddrShift)
}

// SetOutlinkaddr The address of first outlink descriptor.
func (r *RegisterOutlinkType) SetOutlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkaddrMask)|(uint32(value)<<RegisterOutlinkFieldOutlinkaddrShift))
}

const (
	RegisterOutlinkFieldOutlinkstopShift = 28
	RegisterOutlinkFieldOutlinkstopMask  = 0x10000000
)

// GetOutlinkstop Set this bit to stop outlink descriptor.
func (r *RegisterOutlinkType) GetOutlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkstopMask) != 0
}

// SetOutlinkstop Set this bit to stop outlink descriptor.
func (r *RegisterOutlinkType) SetOutlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkstopMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkstartShift = 29
	RegisterOutlinkFieldOutlinkstartMask  = 0x20000000
)

// GetOutlinkstart Set this bit to start outlink descriptor.
func (r *RegisterOutlinkType) GetOutlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkstartMask) != 0
}

// SetOutlinkstart Set this bit to start outlink descriptor.
func (r *RegisterOutlinkType) SetOutlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkstartMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkrestartShift = 30
	RegisterOutlinkFieldOutlinkrestartMask  = 0x40000000
)

// GetOutlinkrestart Set this bit to restart outlink descriptor.
func (r *RegisterOutlinkType) GetOutlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkrestartMask) != 0
}

// SetOutlinkrestart Set this bit to restart outlink descriptor.
func (r *RegisterOutlinkType) SetOutlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkrestartMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkparkShift = 31
	RegisterOutlinkFieldOutlinkparkMask  = 0x80000000
)

func (r *RegisterOutlinkType) GetOutlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkparkMask) != 0
}

// RegisterInlinkType I2S DMA RX configuration register
type RegisterInlinkType uint32

func (r *RegisterInlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkFieldInlinkaddrShift = 0
	RegisterInlinkFieldInlinkaddrMask  = 0xfffff
)

// GetInlinkaddr The address of first inlink descriptor.
func (r *RegisterInlinkType) GetInlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkaddrMask) >> RegisterInlinkFieldInlinkaddrShift)
}

// SetInlinkaddr The address of first inlink descriptor.
func (r *RegisterInlinkType) SetInlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkaddrMask)|(uint32(value)<<RegisterInlinkFieldInlinkaddrShift))
}

const (
	RegisterInlinkFieldInlinkstopShift = 28
	RegisterInlinkFieldInlinkstopMask  = 0x10000000
)

// GetInlinkstop Set this bit to stop inlink descriptor.
func (r *RegisterInlinkType) GetInlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkstopMask) != 0
}

// SetInlinkstop Set this bit to stop inlink descriptor.
func (r *RegisterInlinkType) SetInlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkstopMask)
	}
}

const (
	RegisterInlinkFieldInlinkstartShift = 29
	RegisterInlinkFieldInlinkstartMask  = 0x20000000
)

// GetInlinkstart Set this bit to start inlink descriptor.
func (r *RegisterInlinkType) GetInlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkstartMask) != 0
}

// SetInlinkstart Set this bit to start inlink descriptor.
func (r *RegisterInlinkType) SetInlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkstartMask)
	}
}

const (
	RegisterInlinkFieldInlinkrestartShift = 30
	RegisterInlinkFieldInlinkrestartMask  = 0x40000000
)

// GetInlinkrestart Set this bit to restart inlink descriptor.
func (r *RegisterInlinkType) GetInlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkrestartMask) != 0
}

// SetInlinkrestart Set this bit to restart inlink descriptor.
func (r *RegisterInlinkType) SetInlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkrestartMask)
	}
}

const (
	RegisterInlinkFieldInlinkparkShift = 31
	RegisterInlinkFieldInlinkparkMask  = 0x80000000
)

func (r *RegisterInlinkType) GetInlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkparkMask) != 0
}

// RegisterOuteofdesaddrType Address of outlink descriptor that produces EOF
type RegisterOuteofdesaddrType uint32

func (r *RegisterOuteofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofdesaddrFieldOuteofdesaddrShift = 0
	RegisterOuteofdesaddrFieldOuteofdesaddrMask  = 0xffffffff
)

// GetOuteofdesaddr The address of outlink descriptor that produces EOF.
func (r *RegisterOuteofdesaddrType) GetOuteofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofdesaddrFieldOuteofdesaddrMask) >> RegisterOuteofdesaddrFieldOuteofdesaddrShift)
}

// RegisterIneofdesaddrType Address of inlink descriptor that produces EOF
type RegisterIneofdesaddrType uint32

func (r *RegisterIneofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIneofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIneofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIneofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIneofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIneofdesaddrFieldInsuceofdesaddrShift = 0
	RegisterIneofdesaddrFieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr The address of inlink descriptor that produces EOF.
func (r *RegisterIneofdesaddrType) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIneofdesaddrFieldInsuceofdesaddrMask) >> RegisterIneofdesaddrFieldInsuceofdesaddrShift)
}

// RegisterOuteofbfrdesaddrType Address of buffer relative to the outlink descriptor that produces EOF
type RegisterOuteofbfrdesaddrType uint32

func (r *RegisterOuteofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr The address of buffer relative to the outlink descriptor that produces EOF.
func (r *RegisterOuteofbfrdesaddrType) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrShift)
}

// RegisterInlinkdscrType Address of current inlink descriptor
type RegisterInlinkdscrType uint32

func (r *RegisterInlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrFieldInlinkdscrShift = 0
	RegisterInlinkdscrFieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr The address of current inlink descriptor.
func (r *RegisterInlinkdscrType) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrFieldInlinkdscrMask) >> RegisterInlinkdscrFieldInlinkdscrShift)
}

// RegisterInlinkdscrbf0Type Address of next inlink descriptor
type RegisterInlinkdscrbf0Type uint32

func (r *RegisterInlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf0FieldInlinkdscrbf0Shift = 0
	RegisterInlinkdscrbf0FieldInlinkdscrbf0Mask  = 0xffffffff
)

// GetInlinkdscrbf0 The address of next inlink descriptor.
func (r *RegisterInlinkdscrbf0Type) GetInlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf0FieldInlinkdscrbf0Mask) >> RegisterInlinkdscrbf0FieldInlinkdscrbf0Shift)
}

// RegisterInlinkdscrbf1Type Address of next inlink data buffer
type RegisterInlinkdscrbf1Type uint32

func (r *RegisterInlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf1FieldInlinkdscrbf1Shift = 0
	RegisterInlinkdscrbf1FieldInlinkdscrbf1Mask  = 0xffffffff
)

// GetInlinkdscrbf1 The address of next inlink data buffer.
func (r *RegisterInlinkdscrbf1Type) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf1FieldInlinkdscrbf1Mask) >> RegisterInlinkdscrbf1FieldInlinkdscrbf1Shift)
}

// RegisterOutlinkdscrType Address of current outlink descriptor
type RegisterOutlinkdscrType uint32

func (r *RegisterOutlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrFieldOutlinkdscrShift = 0
	RegisterOutlinkdscrFieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr The address of current outlink descriptor.
func (r *RegisterOutlinkdscrType) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrFieldOutlinkdscrMask) >> RegisterOutlinkdscrFieldOutlinkdscrShift)
}

// RegisterOutlinkdscrbf0Type Address of next outlink descriptor
type RegisterOutlinkdscrbf0Type uint32

func (r *RegisterOutlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Shift = 0
	RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 The address of next outlink descriptor.
func (r *RegisterOutlinkdscrbf0Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Mask) >> RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Shift)
}

// RegisterOutlinkdscrbf1Type Address of next outlink data buffer
type RegisterOutlinkdscrbf1Type uint32

func (r *RegisterOutlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Shift = 0
	RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Mask  = 0xffffffff
)

// GetOutlinkdscrbf1 The address of next outlink data buffer.
func (r *RegisterOutlinkdscrbf1Type) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Mask) >> RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Shift)
}

// RegisterLcconfType I2S DMA configuration register
type RegisterLcconfType uint32

func (r *RegisterLcconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcconfFieldInrstShift = 0
	RegisterLcconfFieldInrstMask  = 0x1
)

// GetInrst Set this bit to reset in-DMA FSM. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) GetInrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldInrstMask) != 0
}

// SetInrst Set this bit to reset in-DMA FSM. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) SetInrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldInrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldInrstMask)
	}
}

const (
	RegisterLcconfFieldOutrstShift = 1
	RegisterLcconfFieldOutrstMask  = 0x2
)

// GetOutrst Set this bit to reset out-DMA FSM. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) GetOutrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutrstMask) != 0
}

// SetOutrst Set this bit to reset out-DMA FSM. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) SetOutrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutrstMask)
	}
}

const (
	RegisterLcconfFieldAhbmfiforstShift = 2
	RegisterLcconfFieldAhbmfiforstMask  = 0x4
)

// GetAhbmfiforst Set this bit to reset AHB interface cmdFIFO of DMA. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldAhbmfiforstMask) != 0
}

// SetAhbmfiforst Set this bit to reset AHB interface cmdFIFO of DMA. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) SetAhbmfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldAhbmfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldAhbmfiforstMask)
	}
}

const (
	RegisterLcconfFieldAhbmrstShift = 3
	RegisterLcconfFieldAhbmrstMask  = 0x8
)

// GetAhbmrst Set this bit to reset AHB interface of DMA. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldAhbmrstMask) != 0
}

// SetAhbmrst Set this bit to reset AHB interface of DMA. Set this bit before the DMA configuration.
func (r *RegisterLcconfType) SetAhbmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldAhbmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldAhbmrstMask)
	}
}

const (
	RegisterLcconfFieldOutlooptestShift = 4
	RegisterLcconfFieldOutlooptestMask  = 0x10
)

// GetOutlooptest Set this bit to loop test inlink.
func (r *RegisterLcconfType) GetOutlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutlooptestMask) != 0
}

// SetOutlooptest Set this bit to loop test inlink.
func (r *RegisterLcconfType) SetOutlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutlooptestMask)
	}
}

const (
	RegisterLcconfFieldInlooptestShift = 5
	RegisterLcconfFieldInlooptestMask  = 0x20
)

// GetInlooptest Set this bit to loop test outlink.
func (r *RegisterLcconfType) GetInlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldInlooptestMask) != 0
}

// SetInlooptest Set this bit to loop test outlink.
func (r *RegisterLcconfType) SetInlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldInlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldInlooptestMask)
	}
}

const (
	RegisterLcconfFieldOutautowrbackShift = 6
	RegisterLcconfFieldOutautowrbackMask  = 0x40
)

// GetOutautowrback Set this bit to enable outlink-written-back automatically when out buffer is transmitted done.
func (r *RegisterLcconfType) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutautowrbackMask) != 0
}

// SetOutautowrback Set this bit to enable outlink-written-back automatically when out buffer is transmitted done.
func (r *RegisterLcconfType) SetOutautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutautowrbackMask)
	}
}

const (
	RegisterLcconfFieldOutnorestartclrShift = 7
	RegisterLcconfFieldOutnorestartclrMask  = 0x80
)

// GetOutnorestartclr Reserved.
func (r *RegisterLcconfType) GetOutnorestartclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutnorestartclrMask) != 0
}

// SetOutnorestartclr Reserved.
func (r *RegisterLcconfType) SetOutnorestartclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutnorestartclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutnorestartclrMask)
	}
}

const (
	RegisterLcconfFieldOuteofmodeShift = 8
	RegisterLcconfFieldOuteofmodeMask  = 0x100
)

// GetOuteofmode DMA out EOF flag generation mode. 1: When DMA has popped all data from the FIFO. 0: When AHB has pushed all data to the FIFO.
func (r *RegisterLcconfType) GetOuteofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOuteofmodeMask) != 0
}

// SetOuteofmode DMA out EOF flag generation mode. 1: When DMA has popped all data from the FIFO. 0: When AHB has pushed all data to the FIFO.
func (r *RegisterLcconfType) SetOuteofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOuteofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOuteofmodeMask)
	}
}

const (
	RegisterLcconfFieldOutdscrburstenShift = 9
	RegisterLcconfFieldOutdscrburstenMask  = 0x200
)

// GetOutdscrbursten DMA outlink descriptor transfer mode configuration bit. 1: Prepare outlink descriptor with burst mode. 0: Prepare outlink descriptor with byte mode.
func (r *RegisterLcconfType) GetOutdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutdscrburstenMask) != 0
}

// SetOutdscrbursten DMA outlink descriptor transfer mode configuration bit. 1: Prepare outlink descriptor with burst mode. 0: Prepare outlink descriptor with byte mode.
func (r *RegisterLcconfType) SetOutdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutdscrburstenMask)
	}
}

const (
	RegisterLcconfFieldIndscrburstenShift = 10
	RegisterLcconfFieldIndscrburstenMask  = 0x400
)

// GetIndscrbursten DMA inlink descriptor transfer mode configuration bit. 1: Prepare inlink descriptor with burst mode. 0: Prepare inlink descriptor with byte mode.
func (r *RegisterLcconfType) GetIndscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldIndscrburstenMask) != 0
}

// SetIndscrbursten DMA inlink descriptor transfer mode configuration bit. 1: Prepare inlink descriptor with burst mode. 0: Prepare inlink descriptor with byte mode.
func (r *RegisterLcconfType) SetIndscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldIndscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldIndscrburstenMask)
	}
}

const (
	RegisterLcconfFieldOutdataburstenShift = 11
	RegisterLcconfFieldOutdataburstenMask  = 0x800
)

// GetOutdatabursten Transmitter data transfer mode configuration bit. 1: Prepare out data with burst mode. 0: Prepare out data with byte mode.
func (r *RegisterLcconfType) GetOutdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutdataburstenMask) != 0
}

// SetOutdatabursten Transmitter data transfer mode configuration bit. 1: Prepare out data with burst mode. 0: Prepare out data with byte mode.
func (r *RegisterLcconfType) SetOutdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutdataburstenMask)
	}
}

const (
	RegisterLcconfFieldCheckownerShift = 12
	RegisterLcconfFieldCheckownerMask  = 0x1000
)

// GetCheckowner Set this bit to enable check owner bit by hardware.
func (r *RegisterLcconfType) GetCheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldCheckownerMask) != 0
}

// SetCheckowner Set this bit to enable check owner bit by hardware.
func (r *RegisterLcconfType) SetCheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldCheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldCheckownerMask)
	}
}

const (
	RegisterLcconfFieldMemtransenShift = 13
	RegisterLcconfFieldMemtransenMask  = 0x2000
)

// GetMemtransen Reserved.
func (r *RegisterLcconfType) GetMemtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldMemtransenMask) != 0
}

// SetMemtransen Reserved.
func (r *RegisterLcconfType) SetMemtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldMemtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldMemtransenMask)
	}
}

const (
	RegisterLcconfFieldExtmembksizeShift = 14
	RegisterLcconfFieldExtmembksizeMask  = 0xc000
)

// GetExtmembksize DMA access external memory block size. 0: 16 bytes. 1: 32 bytes. 2: 64 bytes. 3: reserved.
func (r *RegisterLcconfType) GetExtmembksize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldExtmembksizeMask) >> RegisterLcconfFieldExtmembksizeShift)
}

// SetExtmembksize DMA access external memory block size. 0: 16 bytes. 1: 32 bytes. 2: 64 bytes. 3: reserved.
func (r *RegisterLcconfType) SetExtmembksize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldExtmembksizeMask)|(uint32(value)<<RegisterLcconfFieldExtmembksizeShift))
}

// RegisterOutfifopushType APB out FIFO mode register
type RegisterOutfifopushType uint32

func (r *RegisterOutfifopushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifopushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifopushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifopushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifopushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifopushFieldOutfifowdataShift = 0
	RegisterOutfifopushFieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata APB out FIFO write data.
func (r *RegisterOutfifopushType) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifopushFieldOutfifowdataMask) >> RegisterOutfifopushFieldOutfifowdataShift)
}

// SetOutfifowdata APB out FIFO write data.
func (r *RegisterOutfifopushType) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutfifopushFieldOutfifowdataMask)|(uint32(value)<<RegisterOutfifopushFieldOutfifowdataShift))
}

const (
	RegisterOutfifopushFieldOutfifopushShift = 16
	RegisterOutfifopushFieldOutfifopushMask  = 0x10000
)

// GetOutfifopush APB out FIFO push.
func (r *RegisterOutfifopushType) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifopushFieldOutfifopushMask) != 0
}

// SetOutfifopush APB out FIFO push.
func (r *RegisterOutfifopushType) SetOutfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutfifopushFieldOutfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutfifopushFieldOutfifopushMask)
	}
}

// RegisterInfifopopType APB in FIFO mode register
type RegisterInfifopopType uint32

func (r *RegisterInfifopopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifopopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifopopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifopopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifopopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifopopFieldInfifordataShift = 0
	RegisterInfifopopFieldInfifordataMask  = 0xfff
)

// GetInfifordata APB in FIFO read data.
func (r *RegisterInfifopopType) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInfifopopFieldInfifordataMask) >> RegisterInfifopopFieldInfifordataShift)
}

const (
	RegisterInfifopopFieldInfifopopShift = 16
	RegisterInfifopopFieldInfifopopMask  = 0x10000
)

// GetInfifopop APB in FIFO pop.
func (r *RegisterInfifopopType) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifopopFieldInfifopopMask) != 0
}

// SetInfifopop APB in FIFO pop.
func (r *RegisterInfifopopType) SetInfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInfifopopFieldInfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInfifopopFieldInfifopopMask)
	}
}

// RegisterLcstate0Type I2S DMA TX status
type RegisterLcstate0Type uint32

func (r *RegisterLcstate0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcstate0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcstate0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcstate0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcstate0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcstate0FieldOutlinkdscraddrShift = 0
	RegisterLcstate0FieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr I2S DMA out descriptor address.
func (r *RegisterLcstate0Type) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutlinkdscraddrMask) >> RegisterLcstate0FieldOutlinkdscraddrShift)
}

const (
	RegisterLcstate0FieldOutdscrstateShift = 18
	RegisterLcstate0FieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate I2S DMA out descriptor state.
func (r *RegisterLcstate0Type) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutdscrstateMask) >> RegisterLcstate0FieldOutdscrstateShift)
}

const (
	RegisterLcstate0FieldOutstateShift = 20
	RegisterLcstate0FieldOutstateMask  = 0x700000
)

// GetOutstate I2S DMA out data state.
func (r *RegisterLcstate0Type) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutstateMask) >> RegisterLcstate0FieldOutstateShift)
}

const (
	RegisterLcstate0FieldOutfifocntShift = 23
	RegisterLcstate0FieldOutfifocntMask  = 0x3f800000
)

// GetOutfifocnt The remains of I2S DMA outfifo data.
func (r *RegisterLcstate0Type) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutfifocntMask) >> RegisterLcstate0FieldOutfifocntShift)
}

const (
	RegisterLcstate0FieldOutfullShift = 30
	RegisterLcstate0FieldOutfullMask  = 0x40000000
)

// GetOutfull I2S DMA outfifo is full.
func (r *RegisterLcstate0Type) GetOutfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutfullMask) != 0
}

const (
	RegisterLcstate0FieldOutemptyShift = 31
	RegisterLcstate0FieldOutemptyMask  = 0x80000000
)

// GetOutempty I2S DMA outfifo is empty.
func (r *RegisterLcstate0Type) GetOutempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldOutemptyMask) != 0
}

// RegisterLcstate1Type I2S DMA RX status
type RegisterLcstate1Type uint32

func (r *RegisterLcstate1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcstate1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcstate1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcstate1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcstate1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcstate1FieldInlinkdscraddrShift = 0
	RegisterLcstate1FieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr I2S DMA in descriptor address.
func (r *RegisterLcstate1Type) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldInlinkdscraddrMask) >> RegisterLcstate1FieldInlinkdscraddrShift)
}

const (
	RegisterLcstate1FieldIndscrstateShift = 18
	RegisterLcstate1FieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate I2S DMA in descriptor state.
func (r *RegisterLcstate1Type) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldIndscrstateMask) >> RegisterLcstate1FieldIndscrstateShift)
}

const (
	RegisterLcstate1FieldInstateShift = 20
	RegisterLcstate1FieldInstateMask  = 0x700000
)

// GetInstate I2S DMA in data state.
func (r *RegisterLcstate1Type) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldInstateMask) >> RegisterLcstate1FieldInstateShift)
}

const (
	RegisterLcstate1FieldInfifocntdebugShift = 23
	RegisterLcstate1FieldInfifocntdebugMask  = 0x3f800000
)

// GetInfifocntdebug The remains of I2S DMA infifo data.
func (r *RegisterLcstate1Type) GetInfifocntdebug() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldInfifocntdebugMask) >> RegisterLcstate1FieldInfifocntdebugShift)
}

const (
	RegisterLcstate1FieldInfullShift = 30
	RegisterLcstate1FieldInfullMask  = 0x40000000
)

// GetInfull I2S DMA infifo is full.
func (r *RegisterLcstate1Type) GetInfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldInfullMask) != 0
}

const (
	RegisterLcstate1FieldInemptyShift = 31
	RegisterLcstate1FieldInemptyMask  = 0x80000000
)

// GetInempty I2S DMA infifo is empty.
func (r *RegisterLcstate1Type) GetInempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldInemptyMask) != 0
}

// RegisterLchungconfType I2S Hung configuration register
type RegisterLchungconfType uint32

func (r *RegisterLchungconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLchungconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLchungconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLchungconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLchungconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLchungconfFieldLcfifotimeoutShift = 0
	RegisterLchungconfFieldLcfifotimeoutMask  = 0xff
)

// GetLcfifotimeout I2S_TX_HUNG_INT interrupt or I2S_RX_HUNG_INT interrupt will be triggered when FIFO hung counter is equal to this value.
func (r *RegisterLchungconfType) GetLcfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutMask) >> RegisterLchungconfFieldLcfifotimeoutShift)
}

// SetLcfifotimeout I2S_TX_HUNG_INT interrupt or I2S_RX_HUNG_INT interrupt will be triggered when FIFO hung counter is equal to this value.
func (r *RegisterLchungconfType) SetLcfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutshiftShift = 8
	RegisterLchungconfFieldLcfifotimeoutshiftMask  = 0x700
)

// GetLcfifotimeoutshift The bits are used to set the tick counter threshold. The tick counter is clocked by APB_CLK. The tick counter threshold is 88000/2^I2S_LC_FIFO_TIMEOUT_SHIFT. The tick counter is reset when it reaches the threshold.
func (r *RegisterLchungconfType) GetLcfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutshiftMask) >> RegisterLchungconfFieldLcfifotimeoutshiftShift)
}

// SetLcfifotimeoutshift The bits are used to set the tick counter threshold. The tick counter is clocked by APB_CLK. The tick counter threshold is 88000/2^I2S_LC_FIFO_TIMEOUT_SHIFT. The tick counter is reset when it reaches the threshold.
func (r *RegisterLchungconfType) SetLcfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutshiftMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutshiftShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutenaShift = 11
	RegisterLchungconfFieldLcfifotimeoutenaMask  = 0x800
)

// GetLcfifotimeoutena The enable bit for FIFO timeout.
func (r *RegisterLchungconfType) GetLcfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutenaMask) != 0
}

// SetLcfifotimeoutena The enable bit for FIFO timeout.
func (r *RegisterLchungconfType) SetLcfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLchungconfFieldLcfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutenaMask)
	}
}

// RegisterConf1Type I2S configuration register 1
type RegisterConf1Type uint32

func (r *RegisterConf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf1FieldTxpcmconfShift = 0
	RegisterConf1FieldTxpcmconfMask  = 0x7
)

// GetTxpcmconf Compress/Decompress module configuration bits. 0: decompress transmitted data 1:compress transmitted data
func (r *RegisterConf1Type) GetTxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxpcmconfMask) >> RegisterConf1FieldTxpcmconfShift)
}

// SetTxpcmconf Compress/Decompress module configuration bits. 0: decompress transmitted data 1:compress transmitted data
func (r *RegisterConf1Type) SetTxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxpcmconfMask)|(uint32(value)<<RegisterConf1FieldTxpcmconfShift))
}

const (
	RegisterConf1FieldTxpcmbypassShift = 3
	RegisterConf1FieldTxpcmbypassMask  = 0x8
)

// GetTxpcmbypass Set this bit to bypass Compress/Decompress module for transmitted data.
func (r *RegisterConf1Type) GetTxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxpcmbypassMask) != 0
}

// SetTxpcmbypass Set this bit to bypass Compress/Decompress module for transmitted data.
func (r *RegisterConf1Type) SetTxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxpcmbypassMask)
	}
}

const (
	RegisterConf1FieldRxpcmconfShift = 4
	RegisterConf1FieldRxpcmconfMask  = 0x70
)

// GetRxpcmconf Compress/Decompress module configuration bits. 0: decompress received data 1:compress received data
func (r *RegisterConf1Type) GetRxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxpcmconfMask) >> RegisterConf1FieldRxpcmconfShift)
}

// SetRxpcmconf Compress/Decompress module configuration bits. 0: decompress received data 1:compress received data
func (r *RegisterConf1Type) SetRxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxpcmconfMask)|(uint32(value)<<RegisterConf1FieldRxpcmconfShift))
}

const (
	RegisterConf1FieldRxpcmbypassShift = 7
	RegisterConf1FieldRxpcmbypassMask  = 0x80
)

// GetRxpcmbypass Set this bit to bypass Compress/Decompress module for received data.
func (r *RegisterConf1Type) GetRxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxpcmbypassMask) != 0
}

// SetRxpcmbypass Set this bit to bypass Compress/Decompress module for received data.
func (r *RegisterConf1Type) SetRxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldRxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxpcmbypassMask)
	}
}

const (
	RegisterConf1FieldTxstopenShift = 8
	RegisterConf1FieldTxstopenMask  = 0x100
)

// GetTxstopen Set this bit to stop the output of BCK signal and WS signal when TX FIFO is empty.
func (r *RegisterConf1Type) GetTxstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxstopenMask) != 0
}

// SetTxstopen Set this bit to stop the output of BCK signal and WS signal when TX FIFO is empty.
func (r *RegisterConf1Type) SetTxstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxstopenMask)
	}
}

const (
	RegisterConf1FieldTxzerosrmenShift = 9
	RegisterConf1FieldTxzerosrmenMask  = 0x200
)

// GetTxzerosrmen Reserved.
func (r *RegisterConf1Type) GetTxzerosrmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxzerosrmenMask) != 0
}

// SetTxzerosrmen Reserved.
func (r *RegisterConf1Type) SetTxzerosrmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxzerosrmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxzerosrmenMask)
	}
}

// RegisterPdconfType I2S power-down configuration register
type RegisterPdconfType uint32

func (r *RegisterPdconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdconfFieldFifoforcepdShift = 0
	RegisterPdconfFieldFifoforcepdMask  = 0x1
)

// GetFifoforcepd Force FIFO power-down.
func (r *RegisterPdconfType) GetFifoforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldFifoforcepdMask) != 0
}

// SetFifoforcepd Force FIFO power-down.
func (r *RegisterPdconfType) SetFifoforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldFifoforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldFifoforcepdMask)
	}
}

const (
	RegisterPdconfFieldFifoforcepuShift = 1
	RegisterPdconfFieldFifoforcepuMask  = 0x2
)

// GetFifoforcepu Force FIFO power-up.
func (r *RegisterPdconfType) GetFifoforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldFifoforcepuMask) != 0
}

// SetFifoforcepu Force FIFO power-up.
func (r *RegisterPdconfType) SetFifoforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldFifoforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldFifoforcepuMask)
	}
}

const (
	RegisterPdconfFieldPlcmemforcepdShift = 2
	RegisterPdconfFieldPlcmemforcepdMask  = 0x4
)

// GetPlcmemforcepd Force I2S memory power-down.
func (r *RegisterPdconfType) GetPlcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldPlcmemforcepdMask) != 0
}

// SetPlcmemforcepd Force I2S memory power-down.
func (r *RegisterPdconfType) SetPlcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldPlcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldPlcmemforcepdMask)
	}
}

const (
	RegisterPdconfFieldPlcmemforcepuShift = 3
	RegisterPdconfFieldPlcmemforcepuMask  = 0x8
)

// GetPlcmemforcepu Force I2S memory power-up.
func (r *RegisterPdconfType) GetPlcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldPlcmemforcepuMask) != 0
}

// SetPlcmemforcepu Force I2S memory power-up.
func (r *RegisterPdconfType) SetPlcmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldPlcmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldPlcmemforcepuMask)
	}
}

const (
	RegisterPdconfFieldDmaramforcepdShift = 4
	RegisterPdconfFieldDmaramforcepdMask  = 0x10
)

// GetDmaramforcepd Force DMA FIFO power-down.
func (r *RegisterPdconfType) GetDmaramforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramforcepdMask) != 0
}

// SetDmaramforcepd Force DMA FIFO power-down.
func (r *RegisterPdconfType) SetDmaramforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramforcepdMask)
	}
}

const (
	RegisterPdconfFieldDmaramforcepuShift = 5
	RegisterPdconfFieldDmaramforcepuMask  = 0x20
)

// GetDmaramforcepu Force DMA FIFO power-up.
func (r *RegisterPdconfType) GetDmaramforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramforcepuMask) != 0
}

// SetDmaramforcepu Force DMA FIFO power-up.
func (r *RegisterPdconfType) SetDmaramforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramforcepuMask)
	}
}

const (
	RegisterPdconfFieldDmaramclkfoShift = 6
	RegisterPdconfFieldDmaramclkfoMask  = 0x40
)

// GetDmaramclkfo Set this bit to force on DMA RAM clock.
func (r *RegisterPdconfType) GetDmaramclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramclkfoMask) != 0
}

// SetDmaramclkfo Set this bit to force on DMA RAM clock.
func (r *RegisterPdconfType) SetDmaramclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramclkfoMask)
	}
}

// RegisterConf2Type I2S configuration register 2
type RegisterConf2Type uint32

func (r *RegisterConf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf2FieldCameraenShift = 0
	RegisterConf2FieldCameraenMask  = 0x1
)

// GetCameraen Set this bit to enable camera mode.
func (r *RegisterConf2Type) GetCameraen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldCameraenMask) != 0
}

// SetCameraen Set this bit to enable camera mode.
func (r *RegisterConf2Type) SetCameraen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldCameraenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldCameraenMask)
	}
}

const (
	RegisterConf2FieldLcdtxwrx2enShift = 1
	RegisterConf2FieldLcdtxwrx2enMask  = 0x2
)

// GetLcdtxwrx2en LCD WR double for one datum.
func (r *RegisterConf2Type) GetLcdtxwrx2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdtxwrx2enMask) != 0
}

// SetLcdtxwrx2en LCD WR double for one datum.
func (r *RegisterConf2Type) SetLcdtxwrx2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdtxwrx2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdtxwrx2enMask)
	}
}

const (
	RegisterConf2FieldLcdtxsdx2enShift = 2
	RegisterConf2FieldLcdtxsdx2enMask  = 0x4
)

// GetLcdtxsdx2en Set this bit to duplicate data pairs (Frame Form 2) in LCD mode.
func (r *RegisterConf2Type) GetLcdtxsdx2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdtxsdx2enMask) != 0
}

// SetLcdtxsdx2en Set this bit to duplicate data pairs (Frame Form 2) in LCD mode.
func (r *RegisterConf2Type) SetLcdtxsdx2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdtxsdx2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdtxsdx2enMask)
	}
}

const (
	RegisterConf2FieldDataenabletestenShift = 3
	RegisterConf2FieldDataenabletestenMask  = 0x8
)

// GetDataenabletesten for debug camera mode enable
func (r *RegisterConf2Type) GetDataenabletesten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldDataenabletestenMask) != 0
}

// SetDataenabletesten for debug camera mode enable
func (r *RegisterConf2Type) SetDataenabletesten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldDataenabletestenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldDataenabletestenMask)
	}
}

const (
	RegisterConf2FieldDataenableShift = 4
	RegisterConf2FieldDataenableMask  = 0x10
)

// GetDataenable for debug camera mode enable
func (r *RegisterConf2Type) GetDataenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldDataenableMask) != 0
}

// SetDataenable for debug camera mode enable
func (r *RegisterConf2Type) SetDataenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldDataenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldDataenableMask)
	}
}

const (
	RegisterConf2FieldLcdenShift = 5
	RegisterConf2FieldLcdenMask  = 0x20
)

// GetLcden Set this bit to enable LCD mode.
func (r *RegisterConf2Type) GetLcden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdenMask) != 0
}

// SetLcden Set this bit to enable LCD mode.
func (r *RegisterConf2Type) SetLcden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdenMask)
	}
}

const (
	RegisterConf2FieldExtadcstartenShift = 6
	RegisterConf2FieldExtadcstartenMask  = 0x40
)

// GetExtadcstarten Set this bit to enable the function that ADC mode is triggered by external signal.
func (r *RegisterConf2Type) GetExtadcstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldExtadcstartenMask) != 0
}

// SetExtadcstarten Set this bit to enable the function that ADC mode is triggered by external signal.
func (r *RegisterConf2Type) SetExtadcstarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldExtadcstartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldExtadcstartenMask)
	}
}

const (
	RegisterConf2FieldIntervalidenShift = 7
	RegisterConf2FieldIntervalidenMask  = 0x80
)

// GetIntervaliden Set this bit to enable camera VGA reducing-resolution mode: only receive two consecutive cycle data in four consecutive clocks.
func (r *RegisterConf2Type) GetIntervaliden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldIntervalidenMask) != 0
}

// SetIntervaliden Set this bit to enable camera VGA reducing-resolution mode: only receive two consecutive cycle data in four consecutive clocks.
func (r *RegisterConf2Type) SetIntervaliden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldIntervalidenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldIntervalidenMask)
	}
}

const (
	RegisterConf2FieldCamsyncfiforesetShift = 8
	RegisterConf2FieldCamsyncfiforesetMask  = 0x100
)

// GetCamsyncfiforeset Set this bit to reset FIFO in camera mode.
func (r *RegisterConf2Type) GetCamsyncfiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldCamsyncfiforesetMask) != 0
}

// SetCamsyncfiforeset Set this bit to reset FIFO in camera mode.
func (r *RegisterConf2Type) SetCamsyncfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldCamsyncfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldCamsyncfiforesetMask)
	}
}

const (
	RegisterConf2FieldCamclkloopbackShift = 9
	RegisterConf2FieldCamclkloopbackMask  = 0x200
)

// GetCamclkloopback Set this bit to loopback PCLK from I2S0I_WS_out.
func (r *RegisterConf2Type) GetCamclkloopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldCamclkloopbackMask) != 0
}

// SetCamclkloopback Set this bit to loopback PCLK from I2S0I_WS_out.
func (r *RegisterConf2Type) SetCamclkloopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldCamclkloopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldCamclkloopbackMask)
	}
}

const (
	RegisterConf2FieldVsyncfilterenShift = 10
	RegisterConf2FieldVsyncfilterenMask  = 0x400
)

// GetVsyncfilteren Set this bit to enable I2S VSYNC filter function.
func (r *RegisterConf2Type) GetVsyncfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldVsyncfilterenMask) != 0
}

// SetVsyncfilteren Set this bit to enable I2S VSYNC filter function.
func (r *RegisterConf2Type) SetVsyncfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldVsyncfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldVsyncfilterenMask)
	}
}

const (
	RegisterConf2FieldVsyncfilterthresShift = 11
	RegisterConf2FieldVsyncfilterthresMask  = 0x3800
)

// GetVsyncfilterthres Configure the I2S VSYNC filter threshold value.
func (r *RegisterConf2Type) GetVsyncfilterthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldVsyncfilterthresMask) >> RegisterConf2FieldVsyncfilterthresShift)
}

// SetVsyncfilterthres Configure the I2S VSYNC filter threshold value.
func (r *RegisterConf2Type) SetVsyncfilterthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldVsyncfilterthresMask)|(uint32(value)<<RegisterConf2FieldVsyncfilterthresShift))
}

// RegisterClkmconfType I2S module clock configuration register
type RegisterClkmconfType uint32

func (r *RegisterClkmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkmconfFieldClkmdivnumShift = 0
	RegisterClkmconfFieldClkmdivnumMask  = 0xff
)

// GetClkmdivnum Integral I2S clock divider value.
func (r *RegisterClkmconfType) GetClkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivnumMask) >> RegisterClkmconfFieldClkmdivnumShift)
}

// SetClkmdivnum Integral I2S clock divider value.
func (r *RegisterClkmconfType) SetClkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivnumMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivnumShift))
}

const (
	RegisterClkmconfFieldClkmdivbShift = 8
	RegisterClkmconfFieldClkmdivbMask  = 0x3f00
)

// GetClkmdivb Fractional clock divider numerator value.
func (r *RegisterClkmconfType) GetClkmdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivbMask) >> RegisterClkmconfFieldClkmdivbShift)
}

// SetClkmdivb Fractional clock divider numerator value.
func (r *RegisterClkmconfType) SetClkmdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivbMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivbShift))
}

const (
	RegisterClkmconfFieldClkmdivaShift = 14
	RegisterClkmconfFieldClkmdivaMask  = 0xfc000
)

// GetClkmdiva Fractional clock divider denominator value.
func (r *RegisterClkmconfType) GetClkmdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivaMask) >> RegisterClkmconfFieldClkmdivaShift)
}

// SetClkmdiva Fractional clock divider denominator value.
func (r *RegisterClkmconfType) SetClkmdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivaMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivaShift))
}

const (
	RegisterClkmconfFieldClkenShift = 20
	RegisterClkmconfFieldClkenMask  = 0x100000
)

// GetClken Set this bit to enable clock gate.
func (r *RegisterClkmconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkenMask) != 0
}

// SetClken Set this bit to enable clock gate.
func (r *RegisterClkmconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkmconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkenMask)
	}
}

const (
	RegisterClkmconfFieldClkselShift = 21
	RegisterClkmconfFieldClkselMask  = 0x600000
)

// GetClksel Set this bit to select I2S module clock source. 0: No clock. 1: APLL_CLK. 2: PLL_160M_CLK. 3: No clock.
func (r *RegisterClkmconfType) GetClksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkselMask) >> RegisterClkmconfFieldClkselShift)
}

// SetClksel Set this bit to select I2S module clock source. 0: No clock. 1: APLL_CLK. 2: PLL_160M_CLK. 3: No clock.
func (r *RegisterClkmconfType) SetClksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkselMask)|(uint32(value)<<RegisterClkmconfFieldClkselShift))
}

// RegisterSamplerateconfType I2S sample rate register
type RegisterSamplerateconfType uint32

func (r *RegisterSamplerateconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamplerateconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamplerateconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamplerateconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamplerateconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamplerateconfFieldTxbckdivnumShift = 0
	RegisterSamplerateconfFieldTxbckdivnumMask  = 0x3f
)

// GetTxbckdivnum Bit clock configuration bits in transmitter mode.
func (r *RegisterSamplerateconfType) GetTxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldTxbckdivnumMask) >> RegisterSamplerateconfFieldTxbckdivnumShift)
}

// SetTxbckdivnum Bit clock configuration bits in transmitter mode.
func (r *RegisterSamplerateconfType) SetTxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldTxbckdivnumMask)|(uint32(value)<<RegisterSamplerateconfFieldTxbckdivnumShift))
}

const (
	RegisterSamplerateconfFieldRxbckdivnumShift = 6
	RegisterSamplerateconfFieldRxbckdivnumMask  = 0xfc0
)

// GetRxbckdivnum Bit clock configuration bits in receiver mode.
func (r *RegisterSamplerateconfType) GetRxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldRxbckdivnumMask) >> RegisterSamplerateconfFieldRxbckdivnumShift)
}

// SetRxbckdivnum Bit clock configuration bits in receiver mode.
func (r *RegisterSamplerateconfType) SetRxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldRxbckdivnumMask)|(uint32(value)<<RegisterSamplerateconfFieldRxbckdivnumShift))
}

const (
	RegisterSamplerateconfFieldTxbitsmodShift = 12
	RegisterSamplerateconfFieldTxbitsmodMask  = 0x3f000
)

// GetTxbitsmod Set the bits to configure bit length of I2S transmitter channel, the value of which can only be 8, 16, 24 and 32.
func (r *RegisterSamplerateconfType) GetTxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldTxbitsmodMask) >> RegisterSamplerateconfFieldTxbitsmodShift)
}

// SetTxbitsmod Set the bits to configure bit length of I2S transmitter channel, the value of which can only be 8, 16, 24 and 32.
func (r *RegisterSamplerateconfType) SetTxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldTxbitsmodMask)|(uint32(value)<<RegisterSamplerateconfFieldTxbitsmodShift))
}

const (
	RegisterSamplerateconfFieldRxbitsmodShift = 18
	RegisterSamplerateconfFieldRxbitsmodMask  = 0xfc0000
)

// GetRxbitsmod Set the bits to configure bit length of I2S receiver channel, the value of which can only be 8, 16, 24 and 32.
func (r *RegisterSamplerateconfType) GetRxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldRxbitsmodMask) >> RegisterSamplerateconfFieldRxbitsmodShift)
}

// SetRxbitsmod Set the bits to configure bit length of I2S receiver channel, the value of which can only be 8, 16, 24 and 32.
func (r *RegisterSamplerateconfType) SetRxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldRxbitsmodMask)|(uint32(value)<<RegisterSamplerateconfFieldRxbitsmodShift))
}

// RegisterStateType I2S TX status register
type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStateFieldTxidleShift = 0
	RegisterStateFieldTxidleMask  = 0x1
)

// GetTxidle 1: I2S TX is in idle state. 0: I2S TX is at work.
func (r *RegisterStateType) GetTxidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldTxidleMask) != 0
}

// RegisterDateType Version control register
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

// GetDate Version control register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
