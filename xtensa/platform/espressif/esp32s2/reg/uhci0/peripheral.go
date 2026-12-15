//go:build xtensa && lx7 && esp32s2

package uhci0

import (
	"unsafe"
	"volatile"
)

var (
	Uhci0 = (*_uhci0)(unsafe.Pointer(uintptr(0x3f414000)))
)

type _uhci0 struct {
	Conf0               RegisterConf0Type
	Intraw              RegisterIntrawType
	Intst               RegisterIntstType
	Intena              RegisterIntenaType
	Intclr              RegisterIntclrType
	Dmaoutstatus        RegisterDmaoutstatusType
	Dmaoutpush          RegisterDmaoutpushType
	Dmainstatus         RegisterDmainstatusType
	Dmainpop            RegisterDmainpopType
	Dmaoutlink          RegisterDmaoutlinkType
	Dmainlink           RegisterDmainlinkType
	Conf1               RegisterConf1Type
	State0              RegisterState0Type
	State1              RegisterState1Type
	Dmaouteofdesaddr    RegisterDmaouteofdesaddrType
	Dmainsuceofdesaddr  RegisterDmainsuceofdesaddrType
	Dmainerreofdesaddr  RegisterDmainerreofdesaddrType
	Dmaouteofbfrdesaddr RegisterDmaouteofbfrdesaddrType
	Ahbtest             RegisterAhbtestType
	Dmaindscr           RegisterDmaindscrType
	Dmaindscrbf0        RegisterDmaindscrbf0Type
	_                   [4]byte
	Dmaoutdscr          RegisterDmaoutdscrType
	Dmaoutdscrbf0       RegisterDmaoutdscrbf0Type
	_                   [4]byte
	Escapeconf          RegisterEscapeconfType
	Hungconf            RegisterHungconfType
	_                   [4]byte
	Rxhead              RegisterRxheadType
	Quicksent           RegisterQuicksentType
	Q0word0             RegisterQ0word0Type
	Q0word1             RegisterQ0word1Type
	Q1word0             RegisterQ1word0Type
	Q1word1             RegisterQ1word1Type
	Q2word0             RegisterQ2word0Type
	Q2word1             RegisterQ2word1Type
	Q3word0             RegisterQ3word0Type
	Q3word1             RegisterQ3word1Type
	Q4word0             RegisterQ4word0Type
	Q4word1             RegisterQ4word1Type
	Q5word0             RegisterQ5word0Type
	Q5word1             RegisterQ5word1Type
	Q6word0             RegisterQ6word0Type
	Q6word1             RegisterQ6word1Type
	Escconf0            RegisterEscconf0Type
	Escconf1            RegisterEscconf1Type
	Escconf2            RegisterEscconf2Type
	Escconf3            RegisterEscconf3Type
	Pktthres            RegisterPktthresType
	_                   [56]byte
	Date                RegisterDateType
}

// RegisterConf0Type UHCI configuration register
type RegisterConf0Type uint32

func (r *RegisterConf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf0FieldInrstShift = 0
	RegisterConf0FieldInrstMask  = 0x1
)

// GetInrst Set this bit to reset in DMA FSM.
func (r *RegisterConf0Type) GetInrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldInrstMask) != 0
}

// SetInrst Set this bit to reset in DMA FSM.
func (r *RegisterConf0Type) SetInrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldInrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldInrstMask)
	}
}

const (
	RegisterConf0FieldOutrstShift = 1
	RegisterConf0FieldOutrstMask  = 0x2
)

// GetOutrst Set this bit to reset out DMA FSM.
func (r *RegisterConf0Type) GetOutrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOutrstMask) != 0
}

// SetOutrst Set this bit to reset out DMA FSM.
func (r *RegisterConf0Type) SetOutrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOutrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOutrstMask)
	}
}

const (
	RegisterConf0FieldAhbmfiforstShift = 2
	RegisterConf0FieldAhbmfiforstMask  = 0x4
)

// GetAhbmfiforst Set this bit to reset AHB interface cmdFIFO of DMA.
func (r *RegisterConf0Type) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldAhbmfiforstMask) != 0
}

// SetAhbmfiforst Set this bit to reset AHB interface cmdFIFO of DMA.
func (r *RegisterConf0Type) SetAhbmfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldAhbmfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldAhbmfiforstMask)
	}
}

const (
	RegisterConf0FieldAhbmrstShift = 3
	RegisterConf0FieldAhbmrstMask  = 0x8
)

// GetAhbmrst Set this bit to reset AHB interface of DMA.
func (r *RegisterConf0Type) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldAhbmrstMask) != 0
}

// SetAhbmrst Set this bit to reset AHB interface of DMA.
func (r *RegisterConf0Type) SetAhbmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldAhbmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldAhbmrstMask)
	}
}

const (
	RegisterConf0FieldInlooptestShift = 4
	RegisterConf0FieldInlooptestMask  = 0x10
)

// GetInlooptest Reserved.
func (r *RegisterConf0Type) GetInlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldInlooptestMask) != 0
}

// SetInlooptest Reserved.
func (r *RegisterConf0Type) SetInlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldInlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldInlooptestMask)
	}
}

const (
	RegisterConf0FieldOutlooptestShift = 5
	RegisterConf0FieldOutlooptestMask  = 0x20
)

// GetOutlooptest Reserved.
func (r *RegisterConf0Type) GetOutlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOutlooptestMask) != 0
}

// SetOutlooptest Reserved.
func (r *RegisterConf0Type) SetOutlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOutlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOutlooptestMask)
	}
}

const (
	RegisterConf0FieldOutautowrbackShift = 6
	RegisterConf0FieldOutautowrbackMask  = 0x40
)

// GetOutautowrback Set this bit to enable automatic outlink writeback when all the data in TX FIFO has been transmitted.
func (r *RegisterConf0Type) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOutautowrbackMask) != 0
}

// SetOutautowrback Set this bit to enable automatic outlink writeback when all the data in TX FIFO has been transmitted.
func (r *RegisterConf0Type) SetOutautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOutautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOutautowrbackMask)
	}
}

const (
	RegisterConf0FieldOutnorestartclrShift = 7
	RegisterConf0FieldOutnorestartclrMask  = 0x80
)

// GetOutnorestartclr Reserved.
func (r *RegisterConf0Type) GetOutnorestartclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOutnorestartclrMask) != 0
}

// SetOutnorestartclr Reserved.
func (r *RegisterConf0Type) SetOutnorestartclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOutnorestartclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOutnorestartclrMask)
	}
}

const (
	RegisterConf0FieldOuteofmodeShift = 8
	RegisterConf0FieldOuteofmodeMask  = 0x100
)

// GetOuteofmode This register is used to specify the generation mode of UHCI_OUT_EOF_INT interrupt. 1: When DMA has popped all data from FIFO. 0: When AHB has pushed all data to FIFO.
func (r *RegisterConf0Type) GetOuteofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOuteofmodeMask) != 0
}

// SetOuteofmode This register is used to specify the generation mode of UHCI_OUT_EOF_INT interrupt. 1: When DMA has popped all data from FIFO. 0: When AHB has pushed all data to FIFO.
func (r *RegisterConf0Type) SetOuteofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOuteofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOuteofmodeMask)
	}
}

const (
	RegisterConf0FieldUart0ceShift = 9
	RegisterConf0FieldUart0ceMask  = 0x200
)

// GetUart0ce Set this bit to link up UHCI and UART0.
func (r *RegisterConf0Type) GetUart0ce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUart0ceMask) != 0
}

// SetUart0ce Set this bit to link up UHCI and UART0.
func (r *RegisterConf0Type) SetUart0ce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUart0ceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUart0ceMask)
	}
}

const (
	RegisterConf0FieldUart1ceShift = 10
	RegisterConf0FieldUart1ceMask  = 0x400
)

// GetUart1ce Set this bit to link up UHCI and UART1.
func (r *RegisterConf0Type) GetUart1ce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUart1ceMask) != 0
}

// SetUart1ce Set this bit to link up UHCI and UART1.
func (r *RegisterConf0Type) SetUart1ce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUart1ceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUart1ceMask)
	}
}

const (
	RegisterConf0FieldOutdscrburstenShift = 12
	RegisterConf0FieldOutdscrburstenMask  = 0x1000
)

// GetOutdscrbursten This register is used to specify DMA transmit descriptor transfer mode. 1: burst mode. 0: byte mode.
func (r *RegisterConf0Type) GetOutdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldOutdscrburstenMask) != 0
}

// SetOutdscrbursten This register is used to specify DMA transmit descriptor transfer mode. 1: burst mode. 0: byte mode.
func (r *RegisterConf0Type) SetOutdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldOutdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldOutdscrburstenMask)
	}
}

const (
	RegisterConf0FieldIndscrburstenShift = 13
	RegisterConf0FieldIndscrburstenMask  = 0x2000
)

// GetIndscrbursten This register is used to specify DMA receive descriptor transfer mode. 1: burst mode. 0: byte mode.
func (r *RegisterConf0Type) GetIndscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIndscrburstenMask) != 0
}

// SetIndscrbursten This register is used to specify DMA receive descriptor transfer mode. 1: burst mode. 0: byte mode.
func (r *RegisterConf0Type) SetIndscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIndscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIndscrburstenMask)
	}
}

const (
	RegisterConf0FieldMemtransenShift = 15
	RegisterConf0FieldMemtransenMask  = 0x8000
)

// GetMemtransen 1: UHCI transmitted data would be write back into DMA INFIFO.
func (r *RegisterConf0Type) GetMemtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldMemtransenMask) != 0
}

// SetMemtransen 1: UHCI transmitted data would be write back into DMA INFIFO.
func (r *RegisterConf0Type) SetMemtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldMemtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldMemtransenMask)
	}
}

const (
	RegisterConf0FieldSeperenShift = 16
	RegisterConf0FieldSeperenMask  = 0x10000
)

// GetSeperen Set this bit to separate the data frame using a special character.
func (r *RegisterConf0Type) GetSeperen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSeperenMask) != 0
}

// SetSeperen Set this bit to separate the data frame using a special character.
func (r *RegisterConf0Type) SetSeperen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSeperenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSeperenMask)
	}
}

const (
	RegisterConf0FieldHeadenShift = 17
	RegisterConf0FieldHeadenMask  = 0x20000
)

// GetHeaden Set this bit to encode the data packet with a formatting header.
func (r *RegisterConf0Type) GetHeaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldHeadenMask) != 0
}

// SetHeaden Set this bit to encode the data packet with a formatting header.
func (r *RegisterConf0Type) SetHeaden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldHeadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldHeadenMask)
	}
}

const (
	RegisterConf0FieldCrcrecenShift = 18
	RegisterConf0FieldCrcrecenMask  = 0x40000
)

// GetCrcrecen Set this bit to enable UHCI to receive the 16 bit CRC.
func (r *RegisterConf0Type) GetCrcrecen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldCrcrecenMask) != 0
}

// SetCrcrecen Set this bit to enable UHCI to receive the 16 bit CRC.
func (r *RegisterConf0Type) SetCrcrecen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldCrcrecenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldCrcrecenMask)
	}
}

const (
	RegisterConf0FieldUartidleeofenShift = 19
	RegisterConf0FieldUartidleeofenMask  = 0x80000
)

// GetUartidleeofen If this bit is set to 1, UHCI will end the payload receiving process when UART has been in idle state.
func (r *RegisterConf0Type) GetUartidleeofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUartidleeofenMask) != 0
}

// SetUartidleeofen If this bit is set to 1, UHCI will end the payload receiving process when UART has been in idle state.
func (r *RegisterConf0Type) SetUartidleeofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUartidleeofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUartidleeofenMask)
	}
}

const (
	RegisterConf0FieldLeneofenShift = 20
	RegisterConf0FieldLeneofenMask  = 0x100000
)

// GetLeneofen If this bit is set to 1, UHCI decoder stops receiving payload data when the number of received data bytes has reached the specified value. The value is payload length indicated by UCHI packet header when UHCI_HEAD_EN is 1 or the value is a configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder stops receiving payload data upon receiving 0xC0.
func (r *RegisterConf0Type) GetLeneofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldLeneofenMask) != 0
}

// SetLeneofen If this bit is set to 1, UHCI decoder stops receiving payload data when the number of received data bytes has reached the specified value. The value is payload length indicated by UCHI packet header when UHCI_HEAD_EN is 1 or the value is a configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder stops receiving payload data upon receiving 0xC0.
func (r *RegisterConf0Type) SetLeneofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldLeneofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldLeneofenMask)
	}
}

const (
	RegisterConf0FieldEncodecrcenShift = 21
	RegisterConf0FieldEncodecrcenMask  = 0x200000
)

// GetEncodecrcen Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to the end of the payload.
func (r *RegisterConf0Type) GetEncodecrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldEncodecrcenMask) != 0
}

// SetEncodecrcen Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to the end of the payload.
func (r *RegisterConf0Type) SetEncodecrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldEncodecrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldEncodecrcenMask)
	}
}

const (
	RegisterConf0FieldClkenShift = 22
	RegisterConf0FieldClkenMask  = 0x400000
)

// GetClken 1: Force clock on for registers. 0: Support clock only when application writes registers.
func (r *RegisterConf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldClkenMask) != 0
}

// SetClken 1: Force clock on for registers. 0: Support clock only when application writes registers.
func (r *RegisterConf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldClkenMask)
	}
}

const (
	RegisterConf0FieldUartrxbrkeofenShift = 23
	RegisterConf0FieldUartrxbrkeofenMask  = 0x800000
)

// GetUartrxbrkeofen If this bit is set to 1, UHCI stops receiving payload data when a NULL frame is received by UART.
func (r *RegisterConf0Type) GetUartrxbrkeofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUartrxbrkeofenMask) != 0
}

// SetUartrxbrkeofen If this bit is set to 1, UHCI stops receiving payload data when a NULL frame is received by UART.
func (r *RegisterConf0Type) SetUartrxbrkeofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUartrxbrkeofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUartrxbrkeofenMask)
	}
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
	RegisterIntrawFieldRxstartintrawShift = 0
	RegisterIntrawFieldRxstartintrawMask  = 0x1
)

// GetRxstartintraw This is the interrupt raw bit for UHCI_RX_START_INT interrupt. The interrupt is triggered when a separator has been sent.
func (r *RegisterIntrawType) GetRxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxstartintrawMask) != 0
}

const (
	RegisterIntrawFieldTxstartintrawShift = 1
	RegisterIntrawFieldTxstartintrawMask  = 0x2
)

// GetTxstartintraw This is the interrupt raw bit for UHCI_TX_START_INT interrupt. The interrupt is triggered when DMA detects a separator.
func (r *RegisterIntrawType) GetTxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxstartintrawMask) != 0
}

const (
	RegisterIntrawFieldRxhungintrawShift = 2
	RegisterIntrawFieldRxhungintrawMask  = 0x4
)

// GetRxhungintraw This is the interrupt raw bit for UHCI_RX_HUNG_INT interrupt. The interrupt is triggered when DMA takes more time to receive data than the configure value.
func (r *RegisterIntrawType) GetRxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldTxhungintrawShift = 3
	RegisterIntrawFieldTxhungintrawMask  = 0x8
)

// GetTxhungintraw This is the interrupt raw bit for UHCI_TX_HUNG_INT interrupt. The interrupt is triggered when DMA takes more time to read data from RAM than the configured value.
func (r *RegisterIntrawType) GetTxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldIndoneintrawShift = 4
	RegisterIntrawFieldIndoneintrawMask  = 0x10
)

// GetIndoneintraw This is the interrupt raw bit for UHCI_IN_DONE_INT interrupt. The interrupt is triggered when an receive descriptor is completed.
func (r *RegisterIntrawType) GetIndoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndoneintrawMask) != 0
}

const (
	RegisterIntrawFieldInsuceofintrawShift = 5
	RegisterIntrawFieldInsuceofintrawMask  = 0x20
)

// GetInsuceofintraw This is the interrupt raw bit for UHCI_IN_SUC_EOF_INT interrupt. The interrupt is triggered when a data packet has been received successfully.
func (r *RegisterIntrawType) GetInsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInsuceofintrawMask) != 0
}

const (
	RegisterIntrawFieldInerreofintrawShift = 6
	RegisterIntrawFieldInerreofintrawMask  = 0x40
)

// GetInerreofintraw This is the interrupt raw bit for UHCI_IN_ERR_EOF_INT interrupt. The interrupt is triggered when there are some errors in EOF in the receive descriptor.
func (r *RegisterIntrawType) GetInerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInerreofintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdoneintrawShift = 7
	RegisterIntrawFieldOutdoneintrawMask  = 0x80
)

// GetOutdoneintraw This is the interrupt raw bit for UHCI_OUT_DONE_INT interrupt. The interrupt is triggered when an transmit descriptor is completed.
func (r *RegisterIntrawType) GetOutdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldOuteofintrawShift = 8
	RegisterIntrawFieldOuteofintrawMask  = 0x100
)

// GetOuteofintraw This is the interrupt raw bit for UHCI_OUT_EOF_INT interrupt. The interrupt is triggered when the current descriptor's EOF bit is 1.
func (r *RegisterIntrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuteofintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscrerrintrawShift = 9
	RegisterIntrawFieldIndscrerrintrawMask  = 0x200
)

// GetIndscrerrintraw This is the interrupt raw bit for UHCI_IN_DSCR_ERR_INT interrupt. The interrupt is triggered when there are some errors in the receive descriptor.
func (r *RegisterIntrawType) GetIndscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdscrerrintrawShift = 10
	RegisterIntrawFieldOutdscrerrintrawMask  = 0x400
)

// GetOutdscrerrintraw This is the interrupt raw bit for UHCI_OUT_DSCR_ERR_INT interrupt. The interrupt is triggered when there are some errors in the transmit descriptor.
func (r *RegisterIntrawType) GetOutdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscremptyintrawShift = 11
	RegisterIntrawFieldIndscremptyintrawMask  = 0x800
)

// GetIndscremptyintraw This is the interrupt raw bit for UHCI_IN_DSCR_EMPTY_INT interrupt. The interrupt is triggered when there are not enough inlinks for DMA.
func (r *RegisterIntrawType) GetIndscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldOutlinkeoferrintrawShift = 12
	RegisterIntrawFieldOutlinkeoferrintrawMask  = 0x1000
)

// GetOutlinkeoferrintraw This is the interrupt raw bit for UHCI_OUTLINK_EOF_ERR_INT interrupt. The interrupt is triggered when there are some errors in EOF in the transmit descriptor.
func (r *RegisterIntrawType) GetOutlinkeoferrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutlinkeoferrintrawMask) != 0
}

const (
	RegisterIntrawFieldOuttotaleofintrawShift = 13
	RegisterIntrawFieldOuttotaleofintrawMask  = 0x2000
)

// GetOuttotaleofintraw This is the interrupt raw bit for UHCI_OUT_TOTAL_EOF_INT interrupt. The interrupt is triggered when all data in the last buffer address has been sent out.
func (r *RegisterIntrawType) GetOuttotaleofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuttotaleofintrawMask) != 0
}

const (
	RegisterIntrawFieldSendsregqintrawShift = 14
	RegisterIntrawFieldSendsregqintrawMask  = 0x4000
)

// GetSendsregqintraw This is the interrupt raw bit for UHCI_SEND_S_REG_Q_INT interrupt. The interrupt is triggered when DMA has sent out a short packet using single_send mode.
func (r *RegisterIntrawType) GetSendsregqintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSendsregqintrawMask) != 0
}

const (
	RegisterIntrawFieldSendaregqintrawShift = 15
	RegisterIntrawFieldSendaregqintrawMask  = 0x8000
)

// GetSendaregqintraw This is the interrupt raw bit for UHCI_SEND_A_REG_Q_INT interrupt. The interrupt is triggered when DMA has sent out a short packet using always_send mode.
func (r *RegisterIntrawType) GetSendaregqintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSendaregqintrawMask) != 0
}

const (
	RegisterIntrawFieldDmainfifofullwmintrawShift = 16
	RegisterIntrawFieldDmainfifofullwmintrawMask  = 0x10000
)

// GetDmainfifofullwmintraw This is the interrupt raw bit for UHCI_DMA_INFIFO_FULL_WM_INT interrupt. The interrupt is triggered when the number of data bytes in DMA RX FIFO has reached the configured threshold value.
func (r *RegisterIntrawType) GetDmainfifofullwmintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDmainfifofullwmintrawMask) != 0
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
	RegisterIntstFieldRxstartintstShift = 0
	RegisterIntstFieldRxstartintstMask  = 0x1
)

// GetRxstartintst This is the masked interrupt bit for UHCI_RX_START_INT interrupt when UHCI_RX_START_INT_ENA is set to 1.
func (r *RegisterIntstType) GetRxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxstartintstMask) != 0
}

const (
	RegisterIntstFieldTxstartintstShift = 1
	RegisterIntstFieldTxstartintstMask  = 0x2
)

// GetTxstartintst This is the masked interrupt bit for UHCI_TX_START_INT interrupt when UHCI_TX_START_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxstartintstMask) != 0
}

const (
	RegisterIntstFieldRxhungintstShift = 2
	RegisterIntstFieldRxhungintstMask  = 0x4
)

// GetRxhungintst This is the masked interrupt bit for UHCI_RX_HUNG_INT interrupt when UHCI_RX_HUNG_INT_ENA is set to 1.
func (r *RegisterIntstType) GetRxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxhungintstMask) != 0
}

const (
	RegisterIntstFieldTxhungintstShift = 3
	RegisterIntstFieldTxhungintstMask  = 0x8
)

// GetTxhungintst This is the masked interrupt bit for UHCI_TX_HUNG_INT interrupt when UHCI_TX_HUNG_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxhungintstMask) != 0
}

const (
	RegisterIntstFieldIndoneintstShift = 4
	RegisterIntstFieldIndoneintstMask  = 0x10
)

// GetIndoneintst This is the masked interrupt bit for UHCI_IN_DONE_INT interrupt when UHCI_IN_DONE_INT_ENA is set to 1.
func (r *RegisterIntstType) GetIndoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndoneintstMask) != 0
}

const (
	RegisterIntstFieldInsuceofintstShift = 5
	RegisterIntstFieldInsuceofintstMask  = 0x20
)

// GetInsuceofintst This is the masked interrupt bit for UHCI_IN_SUC_EOF_INT interrupt when UHCI_IN_SUC_EOF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetInsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInsuceofintstMask) != 0
}

const (
	RegisterIntstFieldInerreofintstShift = 6
	RegisterIntstFieldInerreofintstMask  = 0x40
)

// GetInerreofintst This is the masked interrupt bit for UHCI_IN_ERR_EOF_INT interrupt when UHCI_IN_ERR_EOF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetInerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInerreofintstMask) != 0
}

const (
	RegisterIntstFieldOutdoneintstShift = 7
	RegisterIntstFieldOutdoneintstMask  = 0x80
)

// GetOutdoneintst This is the masked interrupt bit for UHCI_OUT_DONE_INT interrupt when UHCI_OUT_DONE_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOutdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdoneintstMask) != 0
}

const (
	RegisterIntstFieldOuteofintstShift = 8
	RegisterIntstFieldOuteofintstMask  = 0x100
)

// GetOuteofintst This is the masked interrupt bit for UHCI_OUT_EOF_INT interrupt when UHCI_OUT_EOF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOuteofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuteofintstMask) != 0
}

const (
	RegisterIntstFieldIndscrerrintstShift = 9
	RegisterIntstFieldIndscrerrintstMask  = 0x200
)

// GetIndscrerrintst This is the masked interrupt bit for UHCI_IN_DSCR_ERR_INT interrupt when UHCI_IN_DSCR_ERR_INT is set to 1.
func (r *RegisterIntstType) GetIndscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscrerrintstMask) != 0
}

const (
	RegisterIntstFieldOutdscrerrintstShift = 10
	RegisterIntstFieldOutdscrerrintstMask  = 0x400
)

// GetOutdscrerrintst This is the masked interrupt bit for UHCI_OUT_DSCR_ERR_INT interrupt when UHCI_OUT_DSCR_ERR_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOutdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdscrerrintstMask) != 0
}

const (
	RegisterIntstFieldIndscremptyintstShift = 11
	RegisterIntstFieldIndscremptyintstMask  = 0x800
)

// GetIndscremptyintst This is the masked interrupt bit for UHCI_IN_DSCR_EMPTY_INT interrupt when UHCI_IN_DSCR_EMPTY_INT_ENA is set to 1.
func (r *RegisterIntstType) GetIndscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscremptyintstMask) != 0
}

const (
	RegisterIntstFieldOutlinkeoferrintstShift = 12
	RegisterIntstFieldOutlinkeoferrintstMask  = 0x1000
)

// GetOutlinkeoferrintst This is the masked interrupt bit for UHCI_OUTLINK_EOF_ERR_INT interrupt when UHCI_OUTLINK_EOF_ERR_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOutlinkeoferrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutlinkeoferrintstMask) != 0
}

const (
	RegisterIntstFieldOuttotaleofintstShift = 13
	RegisterIntstFieldOuttotaleofintstMask  = 0x2000
)

// GetOuttotaleofintst This is the masked interrupt bit for UHCI_OUT_TOTAL_EOF_INT interrupt when UHCI_OUT_TOTAL_EOF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOuttotaleofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuttotaleofintstMask) != 0
}

const (
	RegisterIntstFieldSendsregqintstShift = 14
	RegisterIntstFieldSendsregqintstMask  = 0x4000
)

// GetSendsregqintst This is the masked interrupt bit for UHCI_SEND_S_REG_Q_INT interrupt when UHCI_SEND_S_REG_Q_INT_ENA is set to 1.
func (r *RegisterIntstType) GetSendsregqintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSendsregqintstMask) != 0
}

const (
	RegisterIntstFieldSendaregqintstShift = 15
	RegisterIntstFieldSendaregqintstMask  = 0x8000
)

// GetSendaregqintst This is the masked interrupt bit for UHCI_SEND_A_REG_Q_INT interrupt when UHCI_SEND_A_REG_Q_INT_ENA is set to 1.
func (r *RegisterIntstType) GetSendaregqintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSendaregqintstMask) != 0
}

const (
	RegisterIntstFieldDmainfifofullwmintstShift = 16
	RegisterIntstFieldDmainfifofullwmintstMask  = 0x10000
)

// GetDmainfifofullwmintst This is the masked interrupt bit for UHCI_DMA_INFIFO_FULL_WM_INT INTERRUPT when UHCI_DMA_INFIFO_FULL_WM_INT_ENA is set to 1.
func (r *RegisterIntstType) GetDmainfifofullwmintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDmainfifofullwmintstMask) != 0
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
	RegisterIntenaFieldRxstartintenaShift = 0
	RegisterIntenaFieldRxstartintenaMask  = 0x1
)

// GetRxstartintena This is the interrupt enable bit for UHCI_RX_START_INT interrupt.
func (r *RegisterIntenaType) GetRxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxstartintenaMask) != 0
}

// SetRxstartintena This is the interrupt enable bit for UHCI_RX_START_INT interrupt.
func (r *RegisterIntenaType) SetRxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxstartintenaMask)
	}
}

const (
	RegisterIntenaFieldTxstartintenaShift = 1
	RegisterIntenaFieldTxstartintenaMask  = 0x2
)

// GetTxstartintena This is the interrupt enable bit for UHCI_TX_START_INT interrupt.
func (r *RegisterIntenaType) GetTxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxstartintenaMask) != 0
}

// SetTxstartintena This is the interrupt enable bit for UHCI_TX_START_INT interrupt.
func (r *RegisterIntenaType) SetTxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxstartintenaMask)
	}
}

const (
	RegisterIntenaFieldRxhungintenaShift = 2
	RegisterIntenaFieldRxhungintenaMask  = 0x4
)

// GetRxhungintena This is the interrupt enable bit for UHCI_RX_HUNG_INT interrupt.
func (r *RegisterIntenaType) GetRxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxhungintenaMask) != 0
}

// SetRxhungintena This is the interrupt enable bit for UHCI_RX_HUNG_INT interrupt.
func (r *RegisterIntenaType) SetRxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldTxhungintenaShift = 3
	RegisterIntenaFieldTxhungintenaMask  = 0x8
)

// GetTxhungintena This is the interrupt enable bit for UHCI_TX_HUNG_INT interrupt.
func (r *RegisterIntenaType) GetTxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxhungintenaMask) != 0
}

// SetTxhungintena This is the interrupt enable bit for UHCI_TX_HUNG_INT interrupt.
func (r *RegisterIntenaType) SetTxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldIndoneintenaShift = 4
	RegisterIntenaFieldIndoneintenaMask  = 0x10
)

// GetIndoneintena This is the interrupt enable bit for UHCI_IN_DONE_INT interrupt.
func (r *RegisterIntenaType) GetIndoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndoneintenaMask) != 0
}

// SetIndoneintena This is the interrupt enable bit for UHCI_IN_DONE_INT interrupt.
func (r *RegisterIntenaType) SetIndoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndoneintenaMask)
	}
}

const (
	RegisterIntenaFieldInsuceofintenaShift = 5
	RegisterIntenaFieldInsuceofintenaMask  = 0x20
)

// GetInsuceofintena This is the interrupt enable bit for UHCI_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntenaType) GetInsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInsuceofintenaMask) != 0
}

// SetInsuceofintena This is the interrupt enable bit for UHCI_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntenaType) SetInsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInsuceofintenaMask)
	}
}

const (
	RegisterIntenaFieldInerreofintenaShift = 6
	RegisterIntenaFieldInerreofintenaMask  = 0x40
)

// GetInerreofintena This is the interrupt enable bit for UHCI_IN_ERR_EOF_INT interrupt.
func (r *RegisterIntenaType) GetInerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInerreofintenaMask) != 0
}

// SetInerreofintena This is the interrupt enable bit for UHCI_IN_ERR_EOF_INT interrupt.
func (r *RegisterIntenaType) SetInerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInerreofintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdoneintenaShift = 7
	RegisterIntenaFieldOutdoneintenaMask  = 0x80
)

// GetOutdoneintena This is the interrupt enable bit for UHCI_OUT_DONE_INT interrupt.
func (r *RegisterIntenaType) GetOutdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdoneintenaMask) != 0
}

// SetOutdoneintena This is the interrupt enable bit for UHCI_OUT_DONE_INT interrupt.
func (r *RegisterIntenaType) SetOutdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldOuteofintenaShift = 8
	RegisterIntenaFieldOuteofintenaMask  = 0x100
)

// GetOuteofintena This is the interrupt enable bit for UHCI_OUT_EOF_INT interrupt.
func (r *RegisterIntenaType) GetOuteofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuteofintenaMask) != 0
}

// SetOuteofintena This is the interrupt enable bit for UHCI_OUT_EOF_INT interrupt.
func (r *RegisterIntenaType) SetOuteofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuteofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuteofintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscrerrintenaShift = 9
	RegisterIntenaFieldIndscrerrintenaMask  = 0x200
)

// GetIndscrerrintena This is the interrupt enable bit for UHCI_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) GetIndscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscrerrintenaMask) != 0
}

// SetIndscrerrintena This is the interrupt enable bit for UHCI_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) SetIndscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdscrerrintenaShift = 10
	RegisterIntenaFieldOutdscrerrintenaMask  = 0x400
)

// GetOutdscrerrintena This is the interrupt enable bit for UHCI_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) GetOutdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdscrerrintenaMask) != 0
}

// SetOutdscrerrintena This is the interrupt enable bit for UHCI_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntenaType) SetOutdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscremptyintenaShift = 11
	RegisterIntenaFieldIndscremptyintenaMask  = 0x800
)

// GetIndscremptyintena This is the interrupt enable bit for UHCI_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntenaType) GetIndscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscremptyintenaMask) != 0
}

// SetIndscremptyintena This is the interrupt enable bit for UHCI_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntenaType) SetIndscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldOutlinkeoferrintenaShift = 12
	RegisterIntenaFieldOutlinkeoferrintenaMask  = 0x1000
)

// GetOutlinkeoferrintena This is the interrupt enable bit for UHCI_OUTLINK_EOF_ERR_INT interrupt.
func (r *RegisterIntenaType) GetOutlinkeoferrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutlinkeoferrintenaMask) != 0
}

// SetOutlinkeoferrintena This is the interrupt enable bit for UHCI_OUTLINK_EOF_ERR_INT interrupt.
func (r *RegisterIntenaType) SetOutlinkeoferrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutlinkeoferrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutlinkeoferrintenaMask)
	}
}

const (
	RegisterIntenaFieldOuttotaleofintenaShift = 13
	RegisterIntenaFieldOuttotaleofintenaMask  = 0x2000
)

// GetOuttotaleofintena This is the interrupt enable bit for UHCI_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntenaType) GetOuttotaleofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuttotaleofintenaMask) != 0
}

// SetOuttotaleofintena This is the interrupt enable bit for UHCI_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntenaType) SetOuttotaleofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuttotaleofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuttotaleofintenaMask)
	}
}

const (
	RegisterIntenaFieldSendsregqintenaShift = 14
	RegisterIntenaFieldSendsregqintenaMask  = 0x4000
)

// GetSendsregqintena This is the interrupt enable bit for UHCI_SEND_S_REG_Q_INT interrupt.
func (r *RegisterIntenaType) GetSendsregqintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSendsregqintenaMask) != 0
}

// SetSendsregqintena This is the interrupt enable bit for UHCI_SEND_S_REG_Q_INT interrupt.
func (r *RegisterIntenaType) SetSendsregqintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSendsregqintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSendsregqintenaMask)
	}
}

const (
	RegisterIntenaFieldSendaregqintenaShift = 15
	RegisterIntenaFieldSendaregqintenaMask  = 0x8000
)

// GetSendaregqintena This is the interrupt enable bit for UHCI_SEND_A_REG_Q_INT interrupt.
func (r *RegisterIntenaType) GetSendaregqintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSendaregqintenaMask) != 0
}

// SetSendaregqintena This is the interrupt enable bit for UHCI_SEND_A_REG_Q_INT interrupt.
func (r *RegisterIntenaType) SetSendaregqintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSendaregqintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSendaregqintenaMask)
	}
}

const (
	RegisterIntenaFieldDmainfifofullwmintenaShift = 16
	RegisterIntenaFieldDmainfifofullwmintenaMask  = 0x10000
)

// GetDmainfifofullwmintena This is the interrupt enable bit for UHCI_DMA_INFIFO_FULL_WM_INT interrupt.
func (r *RegisterIntenaType) GetDmainfifofullwmintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDmainfifofullwmintenaMask) != 0
}

// SetDmainfifofullwmintena This is the interrupt enable bit for UHCI_DMA_INFIFO_FULL_WM_INT interrupt.
func (r *RegisterIntenaType) SetDmainfifofullwmintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDmainfifofullwmintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDmainfifofullwmintenaMask)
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
	RegisterIntclrFieldRxstartintclrShift = 0
	RegisterIntclrFieldRxstartintclrMask  = 0x1
)

// SetRxstartintclr Set this bit to clear UHCI_RX_START_INT interrupt.
func (r *RegisterIntclrType) SetRxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxstartintclrMask)
	}
}

const (
	RegisterIntclrFieldTxstartintclrShift = 1
	RegisterIntclrFieldTxstartintclrMask  = 0x2
)

// SetTxstartintclr Set this bit to clear UHCI_TX_START_INT interrupt.
func (r *RegisterIntclrType) SetTxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxstartintclrMask)
	}
}

const (
	RegisterIntclrFieldRxhungintclrShift = 2
	RegisterIntclrFieldRxhungintclrMask  = 0x4
)

// SetRxhungintclr Set this bit to clear UHCI_RX_HUNG_INT interrupt.
func (r *RegisterIntclrType) SetRxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldTxhungintclrShift = 3
	RegisterIntclrFieldTxhungintclrMask  = 0x8
)

// SetTxhungintclr Set this bit to clear UHCI_TX_HUNG_INT interrupt.
func (r *RegisterIntclrType) SetTxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldIndoneintclrShift = 4
	RegisterIntclrFieldIndoneintclrMask  = 0x10
)

// SetIndoneintclr Set this bit to clear UHCI_IN_DONE_INT interrupt.
func (r *RegisterIntclrType) SetIndoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndoneintclrMask)
	}
}

const (
	RegisterIntclrFieldInsuceofintclrShift = 5
	RegisterIntclrFieldInsuceofintclrMask  = 0x20
)

// SetInsuceofintclr Set this bit to clear UHCI_IN_SUC_EOF_INT interrupt.
func (r *RegisterIntclrType) SetInsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInsuceofintclrMask)
	}
}

const (
	RegisterIntclrFieldInerreofintclrShift = 6
	RegisterIntclrFieldInerreofintclrMask  = 0x40
)

// SetInerreofintclr Set this bit to clear UHCI_IN_ERR_EOF_INT interrupt.
func (r *RegisterIntclrType) SetInerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInerreofintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdoneintclrShift = 7
	RegisterIntclrFieldOutdoneintclrMask  = 0x80
)

// SetOutdoneintclr Set this bit to clear UHCI_OUT_DONE_INT interrupt.
func (r *RegisterIntclrType) SetOutdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldOuteofintclrShift = 8
	RegisterIntclrFieldOuteofintclrMask  = 0x100
)

// SetOuteofintclr Set this bit to clear UHCI_OUT_EOF_INT interrupt.
func (r *RegisterIntclrType) SetOuteofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuteofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuteofintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscrerrintclrShift = 9
	RegisterIntclrFieldIndscrerrintclrMask  = 0x200
)

// SetIndscrerrintclr Set this bit to clear UHCI_IN_DSCR_ERR_INT interrupt.
func (r *RegisterIntclrType) SetIndscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdscrerrintclrShift = 10
	RegisterIntclrFieldOutdscrerrintclrMask  = 0x400
)

// SetOutdscrerrintclr Set this bit to clear UHCI_OUT_DSCR_ERR_INT interrupt.
func (r *RegisterIntclrType) SetOutdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscremptyintclrShift = 11
	RegisterIntclrFieldIndscremptyintclrMask  = 0x800
)

// SetIndscremptyintclr Set this bit to clear UHCI_IN_DSCR_EMPTY_INT interrupt.
func (r *RegisterIntclrType) SetIndscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldOutlinkeoferrintclrShift = 12
	RegisterIntclrFieldOutlinkeoferrintclrMask  = 0x1000
)

// SetOutlinkeoferrintclr Set this bit to clear UHCI_OUTLINK_EOF_ERR_INT interrupt.
func (r *RegisterIntclrType) SetOutlinkeoferrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutlinkeoferrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutlinkeoferrintclrMask)
	}
}

const (
	RegisterIntclrFieldOuttotaleofintclrShift = 13
	RegisterIntclrFieldOuttotaleofintclrMask  = 0x2000
)

// SetOuttotaleofintclr Set this bit to clear UHCI_OUT_TOTAL_EOF_INT interrupt.
func (r *RegisterIntclrType) SetOuttotaleofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuttotaleofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuttotaleofintclrMask)
	}
}

const (
	RegisterIntclrFieldSendsregqintclrShift = 14
	RegisterIntclrFieldSendsregqintclrMask  = 0x4000
)

// SetSendsregqintclr Set this bit to clear UHCI_SEND_S_REG_Q_INT interrupt.
func (r *RegisterIntclrType) SetSendsregqintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSendsregqintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSendsregqintclrMask)
	}
}

const (
	RegisterIntclrFieldSendaregqintclrShift = 15
	RegisterIntclrFieldSendaregqintclrMask  = 0x8000
)

// SetSendaregqintclr Set this bit to clear UHCI_SEND_A_REG_Q_INT interrupt.
func (r *RegisterIntclrType) SetSendaregqintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSendaregqintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSendaregqintclrMask)
	}
}

const (
	RegisterIntclrFieldDmainfifofullwmintclrShift = 16
	RegisterIntclrFieldDmainfifofullwmintclrMask  = 0x10000
)

// SetDmainfifofullwmintclr Set this bit to clear UHCI_DMA_INFIFO_FULL_WM_INT interrupt.
func (r *RegisterIntclrType) SetDmainfifofullwmintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDmainfifofullwmintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDmainfifofullwmintclrMask)
	}
}

// RegisterDmaoutstatusType DMA data-output status register
type RegisterDmaoutstatusType uint32

func (r *RegisterDmaoutstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutstatusFieldOutfullShift = 0
	RegisterDmaoutstatusFieldOutfullMask  = 0x1
)

// GetOutfull 1: DMA TX FIFO is full.
func (r *RegisterDmaoutstatusType) GetOutfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldOutfullMask) != 0
}

const (
	RegisterDmaoutstatusFieldOutemptyShift = 1
	RegisterDmaoutstatusFieldOutemptyMask  = 0x2
)

// GetOutempty 1: DMA TX FIFO is empty.
func (r *RegisterDmaoutstatusType) GetOutempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutstatusFieldOutemptyMask) != 0
}

// RegisterDmaoutpushType Push control register of TX FIFO
type RegisterDmaoutpushType uint32

func (r *RegisterDmaoutpushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutpushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutpushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutpushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutpushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutpushFieldOutfifowdataShift = 0
	RegisterDmaoutpushFieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata This is the data that need to be pushed into TX FIFO.
func (r *RegisterDmaoutpushType) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutpushFieldOutfifowdataMask) >> RegisterDmaoutpushFieldOutfifowdataShift)
}

// SetOutfifowdata This is the data that need to be pushed into TX FIFO.
func (r *RegisterDmaoutpushType) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutpushFieldOutfifowdataMask)|(uint32(value)<<RegisterDmaoutpushFieldOutfifowdataShift))
}

const (
	RegisterDmaoutpushFieldOutfifopushShift = 16
	RegisterDmaoutpushFieldOutfifopushMask  = 0x10000
)

// GetOutfifopush Set this bit to push data into TX FIFO.
func (r *RegisterDmaoutpushType) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutpushFieldOutfifopushMask) != 0
}

// SetOutfifopush Set this bit to push data into TX FIFO.
func (r *RegisterDmaoutpushType) SetOutfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutpushFieldOutfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutpushFieldOutfifopushMask)
	}
}

// RegisterDmainstatusType UHCI data-input status register
type RegisterDmainstatusType uint32

func (r *RegisterDmainstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainstatusFieldInfullShift = 0
	RegisterDmainstatusFieldInfullMask  = 0x1
)

// GetInfull Data-input FIFO full signal.
func (r *RegisterDmainstatusType) GetInfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldInfullMask) != 0
}

const (
	RegisterDmainstatusFieldInemptyShift = 1
	RegisterDmainstatusFieldInemptyMask  = 0x2
)

// GetInempty Data-input FIFO empty signal.
func (r *RegisterDmainstatusType) GetInempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldInemptyMask) != 0
}

const (
	RegisterDmainstatusFieldRxerrcauseShift = 4
	RegisterDmainstatusFieldRxerrcauseMask  = 0x70
)

// GetRxerrcause This register indicates the error type when DMA has received a packet with error. 3'b001: Checksum error in the HCI packet; 3'b010: Sequence number error in the HCI packet; 3'b011: CRC bit error in the HCI packet; 3'b100: 0xC0 is found but the received HCI packet is not end; 3'b101: 0xC0 is not found when the HCI packet has been received; 3'b110: CRC check error.
func (r *RegisterDmainstatusType) GetRxerrcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainstatusFieldRxerrcauseMask) >> RegisterDmainstatusFieldRxerrcauseShift)
}

// RegisterDmainpopType Pop control register of RX FIFO
type RegisterDmainpopType uint32

func (r *RegisterDmainpopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainpopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainpopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainpopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainpopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainpopFieldInfifordataShift = 0
	RegisterDmainpopFieldInfifordataMask  = 0xfff
)

// GetInfifordata This register stores the data popping from RX FIFO.
func (r *RegisterDmainpopType) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmainpopFieldInfifordataMask) >> RegisterDmainpopFieldInfifordataShift)
}

const (
	RegisterDmainpopFieldInfifopopShift = 16
	RegisterDmainpopFieldInfifopopMask  = 0x10000
)

// GetInfifopop Set this bit to pop data from RX FIFO.
func (r *RegisterDmainpopType) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainpopFieldInfifopopMask) != 0
}

// SetInfifopop Set this bit to pop data from RX FIFO.
func (r *RegisterDmainpopType) SetInfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainpopFieldInfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainpopFieldInfifopopMask)
	}
}

// RegisterDmaoutlinkType Link descriptor address and control
type RegisterDmaoutlinkType uint32

func (r *RegisterDmaoutlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutlinkFieldOutlinkaddrShift = 0
	RegisterDmaoutlinkFieldOutlinkaddrMask  = 0xfffff
)

// GetOutlinkaddr This register is used to specify the least significant 20 bits of the first transmit descriptor's address.
func (r *RegisterDmaoutlinkType) GetOutlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkaddrMask) >> RegisterDmaoutlinkFieldOutlinkaddrShift)
}

// SetOutlinkaddr This register is used to specify the least significant 20 bits of the first transmit descriptor's address.
func (r *RegisterDmaoutlinkType) SetOutlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkaddrMask)|(uint32(value)<<RegisterDmaoutlinkFieldOutlinkaddrShift))
}

const (
	RegisterDmaoutlinkFieldOutlinkstopShift = 28
	RegisterDmaoutlinkFieldOutlinkstopMask  = 0x10000000
)

// GetOutlinkstop Set this bit to stop dealing with the transmit descriptor.
func (r *RegisterDmaoutlinkType) GetOutlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkstopMask) != 0
}

// SetOutlinkstop Set this bit to stop dealing with the transmit descriptor.
func (r *RegisterDmaoutlinkType) SetOutlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkstopMask)
	}
}

const (
	RegisterDmaoutlinkFieldOutlinkstartShift = 29
	RegisterDmaoutlinkFieldOutlinkstartMask  = 0x20000000
)

// GetOutlinkstart Set this bit to start a new transmit descriptor.
func (r *RegisterDmaoutlinkType) GetOutlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkstartMask) != 0
}

// SetOutlinkstart Set this bit to start a new transmit descriptor.
func (r *RegisterDmaoutlinkType) SetOutlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkstartMask)
	}
}

const (
	RegisterDmaoutlinkFieldOutlinkrestartShift = 30
	RegisterDmaoutlinkFieldOutlinkrestartMask  = 0x40000000
)

// GetOutlinkrestart Set this bit to restart the transmit descriptor from the last address.
func (r *RegisterDmaoutlinkType) GetOutlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkrestartMask) != 0
}

// SetOutlinkrestart Set this bit to restart the transmit descriptor from the last address.
func (r *RegisterDmaoutlinkType) SetOutlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaoutlinkFieldOutlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutlinkFieldOutlinkrestartMask)
	}
}

const (
	RegisterDmaoutlinkFieldOutlinkparkShift = 31
	RegisterDmaoutlinkFieldOutlinkparkMask  = 0x80000000
)

// GetOutlinkpark 1: the transmit descriptor's FSM is in idle state. 0: the transmit descriptor's FSM is working.
func (r *RegisterDmaoutlinkType) GetOutlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutlinkFieldOutlinkparkMask) != 0
}

// RegisterDmainlinkType Link descriptor address and control
type RegisterDmainlinkType uint32

func (r *RegisterDmainlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainlinkFieldInlinkaddrShift = 0
	RegisterDmainlinkFieldInlinkaddrMask  = 0xfffff
)

// GetInlinkaddr This register is used to specify the least significant 20 bits of the first receive descriptor's address.
func (r *RegisterDmainlinkType) GetInlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkaddrMask) >> RegisterDmainlinkFieldInlinkaddrShift)
}

// SetInlinkaddr This register is used to specify the least significant 20 bits of the first receive descriptor's address.
func (r *RegisterDmainlinkType) SetInlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkaddrMask)|(uint32(value)<<RegisterDmainlinkFieldInlinkaddrShift))
}

const (
	RegisterDmainlinkFieldInlinkautoretShift = 20
	RegisterDmainlinkFieldInlinkautoretMask  = 0x100000
)

// GetInlinkautoret This is the enable bit to return to current receive descriptor's address, when there are some errors in current packet.
func (r *RegisterDmainlinkType) GetInlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkautoretMask) != 0
}

// SetInlinkautoret This is the enable bit to return to current receive descriptor's address, when there are some errors in current packet.
func (r *RegisterDmainlinkType) SetInlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkautoretMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkstopShift = 28
	RegisterDmainlinkFieldInlinkstopMask  = 0x10000000
)

// GetInlinkstop Set this bit to stop dealing with the receive descriptors.
func (r *RegisterDmainlinkType) GetInlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkstopMask) != 0
}

// SetInlinkstop Set this bit to stop dealing with the receive descriptors.
func (r *RegisterDmainlinkType) SetInlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkstopMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkstartShift = 29
	RegisterDmainlinkFieldInlinkstartMask  = 0x20000000
)

// GetInlinkstart Set this bit to start dealing with the receive descriptors.
func (r *RegisterDmainlinkType) GetInlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkstartMask) != 0
}

// SetInlinkstart Set this bit to start dealing with the receive descriptors.
func (r *RegisterDmainlinkType) SetInlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkstartMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkrestartShift = 30
	RegisterDmainlinkFieldInlinkrestartMask  = 0x40000000
)

// GetInlinkrestart Set this bit to restart new receive descriptors.
func (r *RegisterDmainlinkType) GetInlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkrestartMask) != 0
}

// SetInlinkrestart Set this bit to restart new receive descriptors.
func (r *RegisterDmainlinkType) SetInlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmainlinkFieldInlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmainlinkFieldInlinkrestartMask)
	}
}

const (
	RegisterDmainlinkFieldInlinkparkShift = 31
	RegisterDmainlinkFieldInlinkparkMask  = 0x80000000
)

// GetInlinkpark 1: the receive descriptor's FSM is in idle state. 0: the receive descriptor's FSM is working.
func (r *RegisterDmainlinkType) GetInlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmainlinkFieldInlinkparkMask) != 0
}

// RegisterConf1Type UHCI configuration register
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
	RegisterConf1FieldChecksumenShift = 0
	RegisterConf1FieldChecksumenMask  = 0x1
)

// GetChecksumen This is the enable bit to check header checksum when UHCI receives a data packet.
func (r *RegisterConf1Type) GetChecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldChecksumenMask) != 0
}

// SetChecksumen This is the enable bit to check header checksum when UHCI receives a data packet.
func (r *RegisterConf1Type) SetChecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldChecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldChecksumenMask)
	}
}

const (
	RegisterConf1FieldCheckseqenShift = 1
	RegisterConf1FieldCheckseqenMask  = 0x2
)

// GetCheckseqen This is the enable bit to check sequence number when UHCI receives a data packet.
func (r *RegisterConf1Type) GetCheckseqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCheckseqenMask) != 0
}

// SetCheckseqen This is the enable bit to check sequence number when UHCI receives a data packet.
func (r *RegisterConf1Type) SetCheckseqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldCheckseqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldCheckseqenMask)
	}
}

const (
	RegisterConf1FieldCrcdisableShift = 2
	RegisterConf1FieldCrcdisableMask  = 0x4
)

// GetCrcdisable Set this bit to support CRC calculation. Data Integrity check present bit in UHCI packet frame should be 1.
func (r *RegisterConf1Type) GetCrcdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCrcdisableMask) != 0
}

// SetCrcdisable Set this bit to support CRC calculation. Data Integrity check present bit in UHCI packet frame should be 1.
func (r *RegisterConf1Type) SetCrcdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldCrcdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldCrcdisableMask)
	}
}

const (
	RegisterConf1FieldSaveheadShift = 3
	RegisterConf1FieldSaveheadMask  = 0x8
)

// GetSavehead Set this bit to save the packet header when UHCI receives a data packet.
func (r *RegisterConf1Type) GetSavehead() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSaveheadMask) != 0
}

// SetSavehead Set this bit to save the packet header when UHCI receives a data packet.
func (r *RegisterConf1Type) SetSavehead(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSaveheadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSaveheadMask)
	}
}

const (
	RegisterConf1FieldTxchecksumreShift = 4
	RegisterConf1FieldTxchecksumreMask  = 0x10
)

// GetTxchecksumre Set this bit to encode the data packet with a checksum.
func (r *RegisterConf1Type) GetTxchecksumre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxchecksumreMask) != 0
}

// SetTxchecksumre Set this bit to encode the data packet with a checksum.
func (r *RegisterConf1Type) SetTxchecksumre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxchecksumreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxchecksumreMask)
	}
}

const (
	RegisterConf1FieldTxacknumreShift = 5
	RegisterConf1FieldTxacknumreMask  = 0x20
)

// GetTxacknumre Set this bit to encode the data packet with an acknowledgement when a reliable packet is to be transmit.
func (r *RegisterConf1Type) GetTxacknumre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxacknumreMask) != 0
}

// SetTxacknumre Set this bit to encode the data packet with an acknowledgement when a reliable packet is to be transmit.
func (r *RegisterConf1Type) SetTxacknumre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxacknumreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxacknumreMask)
	}
}

const (
	RegisterConf1FieldCheckownerShift = 6
	RegisterConf1FieldCheckownerMask  = 0x40
)

// GetCheckowner 1: Check the link list descriptor when link list owner is DMA controller; 0: Always check link list descriptor.
func (r *RegisterConf1Type) GetCheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCheckownerMask) != 0
}

// SetCheckowner 1: Check the link list descriptor when link list owner is DMA controller; 0: Always check link list descriptor.
func (r *RegisterConf1Type) SetCheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldCheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldCheckownerMask)
	}
}

const (
	RegisterConf1FieldWaitswstartShift = 7
	RegisterConf1FieldWaitswstartMask  = 0x80
)

// GetWaitswstart The UHCI encoder will jump to ST_SW_WAIT status if this register is set to 1.
func (r *RegisterConf1Type) GetWaitswstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldWaitswstartMask) != 0
}

// SetWaitswstart The UHCI encoder will jump to ST_SW_WAIT status if this register is set to 1.
func (r *RegisterConf1Type) SetWaitswstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldWaitswstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldWaitswstartMask)
	}
}

const (
	RegisterConf1FieldSwstartShift = 8
	RegisterConf1FieldSwstartMask  = 0x100
)

// GetSwstart If current UHCI_ENCODE_STATE is ST_SW_WAIT, the UHCI will start to send data packet out when this bit is set to 1.
func (r *RegisterConf1Type) GetSwstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSwstartMask) != 0
}

// SetSwstart If current UHCI_ENCODE_STATE is ST_SW_WAIT, the UHCI will start to send data packet out when this bit is set to 1.
func (r *RegisterConf1Type) SetSwstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSwstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSwstartMask)
	}
}

const (
	RegisterConf1FieldDmainfifofullthrsShift = 9
	RegisterConf1FieldDmainfifofullthrsMask  = 0x1ffe00
)

// GetDmainfifofullthrs This field is used to generate the UHCI_DMA_INFIFO_FULL_WM_INT interrupt when the counter value of DMA RX FIFO exceeds the value of the register.
func (r *RegisterConf1Type) GetDmainfifofullthrs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldDmainfifofullthrsMask) >> RegisterConf1FieldDmainfifofullthrsShift)
}

// SetDmainfifofullthrs This field is used to generate the UHCI_DMA_INFIFO_FULL_WM_INT interrupt when the counter value of DMA RX FIFO exceeds the value of the register.
func (r *RegisterConf1Type) SetDmainfifofullthrs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldDmainfifofullthrsMask)|(uint32(value)<<RegisterConf1FieldDmainfifofullthrsShift))
}

// RegisterState0Type UHCI decoder status register
type RegisterState0Type uint32

func (r *RegisterState0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterState0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterState0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterState0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterState0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterState0FieldInlinkdscraddrShift = 0
	RegisterState0FieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr This register stores the current receive descriptor's address.
func (r *RegisterState0Type) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldInlinkdscraddrMask) >> RegisterState0FieldInlinkdscraddrShift)
}

const (
	RegisterState0FieldIndscrstateShift = 18
	RegisterState0FieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate Reserved.
func (r *RegisterState0Type) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldIndscrstateMask) >> RegisterState0FieldIndscrstateShift)
}

const (
	RegisterState0FieldInstateShift = 20
	RegisterState0FieldInstateMask  = 0x700000
)

// GetInstate Reserved.
func (r *RegisterState0Type) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldInstateMask) >> RegisterState0FieldInstateShift)
}

const (
	RegisterState0FieldInfifocntdebugShift = 23
	RegisterState0FieldInfifocntdebugMask  = 0xf800000
)

// GetInfifocntdebug This register stores the number of data bytes in RX FIFO.
func (r *RegisterState0Type) GetInfifocntdebug() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldInfifocntdebugMask) >> RegisterState0FieldInfifocntdebugShift)
}

const (
	RegisterState0FieldDecodestateShift = 28
	RegisterState0FieldDecodestateMask  = 0x70000000
)

// GetDecodestate UHCI decoder status.
func (r *RegisterState0Type) GetDecodestate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldDecodestateMask) >> RegisterState0FieldDecodestateShift)
}

// RegisterState1Type UHCI encoder status register
type RegisterState1Type uint32

func (r *RegisterState1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterState1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterState1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterState1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterState1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterState1FieldOutlinkdscraddrShift = 0
	RegisterState1FieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr This register stores the current transmit descriptor's address.
func (r *RegisterState1Type) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldOutlinkdscraddrMask) >> RegisterState1FieldOutlinkdscraddrShift)
}

const (
	RegisterState1FieldOutdscrstateShift = 18
	RegisterState1FieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate Reserved.
func (r *RegisterState1Type) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldOutdscrstateMask) >> RegisterState1FieldOutdscrstateShift)
}

const (
	RegisterState1FieldOutstateShift = 20
	RegisterState1FieldOutstateMask  = 0x700000
)

// GetOutstate Reserved.
func (r *RegisterState1Type) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldOutstateMask) >> RegisterState1FieldOutstateShift)
}

const (
	RegisterState1FieldOutfifocntShift = 23
	RegisterState1FieldOutfifocntMask  = 0xf800000
)

// GetOutfifocnt This register stores the number of data bytes in TX FIFO.
func (r *RegisterState1Type) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldOutfifocntMask) >> RegisterState1FieldOutfifocntShift)
}

const (
	RegisterState1FieldEncodestateShift = 28
	RegisterState1FieldEncodestateMask  = 0x70000000
)

// GetEncodestate UHCI encoder status.
func (r *RegisterState1Type) GetEncodestate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldEncodestateMask) >> RegisterState1FieldEncodestateShift)
}

// RegisterDmaouteofdesaddrType Outlink descriptor address when EOF occurs
type RegisterDmaouteofdesaddrType uint32

func (r *RegisterDmaouteofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaouteofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaouteofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaouteofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaouteofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaouteofdesaddrFieldOuteofdesaddrShift = 0
	RegisterDmaouteofdesaddrFieldOuteofdesaddrMask  = 0xffffffff
)

// GetOuteofdesaddr This register stores the address of the transmit descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterDmaouteofdesaddrType) GetOuteofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaouteofdesaddrFieldOuteofdesaddrMask) >> RegisterDmaouteofdesaddrFieldOuteofdesaddrShift)
}

// RegisterDmainsuceofdesaddrType Inlink descriptor address when EOF occurs
type RegisterDmainsuceofdesaddrType uint32

func (r *RegisterDmainsuceofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainsuceofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainsuceofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainsuceofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainsuceofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainsuceofdesaddrFieldInsuceofdesaddrShift = 0
	RegisterDmainsuceofdesaddrFieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr This register stores the address of the receive descriptor when received successful EOF.
func (r *RegisterDmainsuceofdesaddrType) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmainsuceofdesaddrFieldInsuceofdesaddrMask) >> RegisterDmainsuceofdesaddrFieldInsuceofdesaddrShift)
}

// RegisterDmainerreofdesaddrType Inlink descriptor address when errors occur
type RegisterDmainerreofdesaddrType uint32

func (r *RegisterDmainerreofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainerreofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainerreofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainerreofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainerreofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainerreofdesaddrFieldInerreofdesaddrShift = 0
	RegisterDmainerreofdesaddrFieldInerreofdesaddrMask  = 0xffffffff
)

// GetInerreofdesaddr This register stores the address of the receive descriptor when there are some errors in this descriptor.
func (r *RegisterDmainerreofdesaddrType) GetInerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmainerreofdesaddrFieldInerreofdesaddrMask) >> RegisterDmainerreofdesaddrFieldInerreofdesaddrShift)
}

// RegisterDmaouteofbfrdesaddrType Outlink descriptor address before the last transmit descriptor
type RegisterDmaouteofbfrdesaddrType uint32

func (r *RegisterDmaouteofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaouteofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaouteofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaouteofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaouteofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaouteofbfrdesaddrFieldOuteofbfrdesaddrShift = 0
	RegisterDmaouteofbfrdesaddrFieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr This register stores the address of the transmit descriptor before the last transmit descriptor.
func (r *RegisterDmaouteofbfrdesaddrType) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaouteofbfrdesaddrFieldOuteofbfrdesaddrMask) >> RegisterDmaouteofbfrdesaddrFieldOuteofbfrdesaddrShift)
}

// RegisterAhbtestType AHB test register
type RegisterAhbtestType uint32

func (r *RegisterAhbtestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbtestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbtestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbtestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbtestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbtestFieldAhbtestmodeShift = 0
	RegisterAhbtestFieldAhbtestmodeMask  = 0x7
)

// GetAhbtestmode Reserved.
func (r *RegisterAhbtestType) GetAhbtestmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestmodeMask) >> RegisterAhbtestFieldAhbtestmodeShift)
}

// SetAhbtestmode Reserved.
func (r *RegisterAhbtestType) SetAhbtestmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestmodeMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestmodeShift))
}

const (
	RegisterAhbtestFieldAhbtestaddrShift = 4
	RegisterAhbtestFieldAhbtestaddrMask  = 0x30
)

// GetAhbtestaddr Reserved.
func (r *RegisterAhbtestType) GetAhbtestaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestaddrMask) >> RegisterAhbtestFieldAhbtestaddrShift)
}

// SetAhbtestaddr Reserved.
func (r *RegisterAhbtestType) SetAhbtestaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestaddrMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestaddrShift))
}

// RegisterDmaindscrType The third word of the next receive descriptor
type RegisterDmaindscrType uint32

func (r *RegisterDmaindscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaindscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaindscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaindscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaindscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaindscrFieldInlinkdscrShift = 0
	RegisterDmaindscrFieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr This register stores the third word of the next receive descriptor.
func (r *RegisterDmaindscrType) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaindscrFieldInlinkdscrMask) >> RegisterDmaindscrFieldInlinkdscrShift)
}

// RegisterDmaindscrbf0Type The third word of current receive descriptor
type RegisterDmaindscrbf0Type uint32

func (r *RegisterDmaindscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaindscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaindscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaindscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaindscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaindscrbf0FieldInlinkdscrbf0Shift = 0
	RegisterDmaindscrbf0FieldInlinkdscrbf0Mask  = 0xffffffff
)

// GetInlinkdscrbf0 This register stores the third word of the current receive descriptor.
func (r *RegisterDmaindscrbf0Type) GetInlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaindscrbf0FieldInlinkdscrbf0Mask) >> RegisterDmaindscrbf0FieldInlinkdscrbf0Shift)
}

// RegisterDmaoutdscrType The third word of the next transmit descriptor
type RegisterDmaoutdscrType uint32

func (r *RegisterDmaoutdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutdscrFieldOutlinkdscrShift = 0
	RegisterDmaoutdscrFieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr This register stores the third word of the next transmit descriptor.
func (r *RegisterDmaoutdscrType) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutdscrFieldOutlinkdscrMask) >> RegisterDmaoutdscrFieldOutlinkdscrShift)
}

// RegisterDmaoutdscrbf0Type The third word of current transmit descriptor
type RegisterDmaoutdscrbf0Type uint32

func (r *RegisterDmaoutdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutdscrbf0FieldOutlinkdscrbf0Shift = 0
	RegisterDmaoutdscrbf0FieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 This register stores the third word of the current transmit descriptor.
func (r *RegisterDmaoutdscrbf0Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutdscrbf0FieldOutlinkdscrbf0Mask) >> RegisterDmaoutdscrbf0FieldOutlinkdscrbf0Shift)
}

// RegisterEscapeconfType Escape character configuration
type RegisterEscapeconfType uint32

func (r *RegisterEscapeconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscapeconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscapeconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscapeconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscapeconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscapeconfFieldTxc0escenShift = 0
	RegisterEscapeconfFieldTxc0escenMask  = 0x1
)

// GetTxc0escen Set this bit to decode character 0xC0 when DMA receives data.
func (r *RegisterEscapeconfType) GetTxc0escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTxc0escenMask) != 0
}

// SetTxc0escen Set this bit to decode character 0xC0 when DMA receives data.
func (r *RegisterEscapeconfType) SetTxc0escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldTxc0escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldTxc0escenMask)
	}
}

const (
	RegisterEscapeconfFieldTxdbescenShift = 1
	RegisterEscapeconfFieldTxdbescenMask  = 0x2
)

// GetTxdbescen Set this bit to decode character 0xDB when DMA receives data.
func (r *RegisterEscapeconfType) GetTxdbescen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTxdbescenMask) != 0
}

// SetTxdbescen Set this bit to decode character 0xDB when DMA receives data.
func (r *RegisterEscapeconfType) SetTxdbescen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldTxdbescenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldTxdbescenMask)
	}
}

const (
	RegisterEscapeconfFieldTx11escenShift = 2
	RegisterEscapeconfFieldTx11escenMask  = 0x4
)

// GetTx11escen Set this bit to decode flow control character 0x11 when DMA receives data.
func (r *RegisterEscapeconfType) GetTx11escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTx11escenMask) != 0
}

// SetTx11escen Set this bit to decode flow control character 0x11 when DMA receives data.
func (r *RegisterEscapeconfType) SetTx11escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldTx11escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldTx11escenMask)
	}
}

const (
	RegisterEscapeconfFieldTx13escenShift = 3
	RegisterEscapeconfFieldTx13escenMask  = 0x8
)

// GetTx13escen Set this bit to decode flow control character 0x13 when DMA receives data.
func (r *RegisterEscapeconfType) GetTx13escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTx13escenMask) != 0
}

// SetTx13escen Set this bit to decode flow control character 0x13 when DMA receives data.
func (r *RegisterEscapeconfType) SetTx13escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldTx13escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldTx13escenMask)
	}
}

const (
	RegisterEscapeconfFieldRxc0escenShift = 4
	RegisterEscapeconfFieldRxc0escenMask  = 0x10
)

// GetRxc0escen Set this bit to replace 0xC0 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) GetRxc0escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRxc0escenMask) != 0
}

// SetRxc0escen Set this bit to replace 0xC0 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) SetRxc0escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldRxc0escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldRxc0escenMask)
	}
}

const (
	RegisterEscapeconfFieldRxdbescenShift = 5
	RegisterEscapeconfFieldRxdbescenMask  = 0x20
)

// GetRxdbescen Set this bit to replace 0xDB by special characters when DMA sends data.
func (r *RegisterEscapeconfType) GetRxdbescen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRxdbescenMask) != 0
}

// SetRxdbescen Set this bit to replace 0xDB by special characters when DMA sends data.
func (r *RegisterEscapeconfType) SetRxdbescen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldRxdbescenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldRxdbescenMask)
	}
}

const (
	RegisterEscapeconfFieldRx11escenShift = 6
	RegisterEscapeconfFieldRx11escenMask  = 0x40
)

// GetRx11escen Set this bit to replace flow control character 0x11 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) GetRx11escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRx11escenMask) != 0
}

// SetRx11escen Set this bit to replace flow control character 0x11 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) SetRx11escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldRx11escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldRx11escenMask)
	}
}

const (
	RegisterEscapeconfFieldRx13escenShift = 7
	RegisterEscapeconfFieldRx13escenMask  = 0x80
)

// GetRx13escen Set this bit to replace flow control character 0x13 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) GetRx13escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRx13escenMask) != 0
}

// SetRx13escen Set this bit to replace flow control character 0x13 by special characters when DMA sends data.
func (r *RegisterEscapeconfType) SetRx13escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldRx13escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldRx13escenMask)
	}
}

// RegisterHungconfType Timeout configuration
type RegisterHungconfType uint32

func (r *RegisterHungconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHungconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHungconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHungconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHungconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHungconfFieldTxfifotimeoutShift = 0
	RegisterHungconfFieldTxfifotimeoutMask  = 0xff
)

// GetTxfifotimeout This register stores the timeout value. UHCI produce the UHCI_TX_HUNG_INT interrupt when DMA takes more time to receive data.
func (r *RegisterHungconfType) GetTxfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutMask) >> RegisterHungconfFieldTxfifotimeoutShift)
}

// SetTxfifotimeout This register stores the timeout value. UHCI produce the UHCI_TX_HUNG_INT interrupt when DMA takes more time to receive data.
func (r *RegisterHungconfType) SetTxfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldTxfifotimeoutMask)|(uint32(value)<<RegisterHungconfFieldTxfifotimeoutShift))
}

const (
	RegisterHungconfFieldTxfifotimeoutshiftShift = 8
	RegisterHungconfFieldTxfifotimeoutshiftMask  = 0x700
)

// GetTxfifotimeoutshift This register is used to configure the maximum tick count.
func (r *RegisterHungconfType) GetTxfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutshiftMask) >> RegisterHungconfFieldTxfifotimeoutshiftShift)
}

// SetTxfifotimeoutshift This register is used to configure the maximum tick count.
func (r *RegisterHungconfType) SetTxfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldTxfifotimeoutshiftMask)|(uint32(value)<<RegisterHungconfFieldTxfifotimeoutshiftShift))
}

const (
	RegisterHungconfFieldTxfifotimeoutenaShift = 11
	RegisterHungconfFieldTxfifotimeoutenaMask  = 0x800
)

// GetTxfifotimeoutena This is the enable bit for TX FIFO receive timeout.
func (r *RegisterHungconfType) GetTxfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutenaMask) != 0
}

// SetTxfifotimeoutena This is the enable bit for TX FIFO receive timeout.
func (r *RegisterHungconfType) SetTxfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHungconfFieldTxfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldTxfifotimeoutenaMask)
	}
}

const (
	RegisterHungconfFieldRxfifotimeoutShift = 12
	RegisterHungconfFieldRxfifotimeoutMask  = 0xff000
)

// GetRxfifotimeout This register stores the timeout value. UHCI produce the UHCI_RX_HUNG_INT interrupt when DMA takes more time to read data from RAM.
func (r *RegisterHungconfType) GetRxfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutMask) >> RegisterHungconfFieldRxfifotimeoutShift)
}

// SetRxfifotimeout This register stores the timeout value. UHCI produce the UHCI_RX_HUNG_INT interrupt when DMA takes more time to read data from RAM.
func (r *RegisterHungconfType) SetRxfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutMask)|(uint32(value)<<RegisterHungconfFieldRxfifotimeoutShift))
}

const (
	RegisterHungconfFieldRxfifotimeoutshiftShift = 20
	RegisterHungconfFieldRxfifotimeoutshiftMask  = 0x700000
)

// GetRxfifotimeoutshift This register is used to configure the maximum tick count.
func (r *RegisterHungconfType) GetRxfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutshiftMask) >> RegisterHungconfFieldRxfifotimeoutshiftShift)
}

// SetRxfifotimeoutshift This register is used to configure the maximum tick count.
func (r *RegisterHungconfType) SetRxfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutshiftMask)|(uint32(value)<<RegisterHungconfFieldRxfifotimeoutshiftShift))
}

const (
	RegisterHungconfFieldRxfifotimeoutenaShift = 23
	RegisterHungconfFieldRxfifotimeoutenaMask  = 0x800000
)

// GetRxfifotimeoutena This is the enable bit for DMA send timeout.
func (r *RegisterHungconfType) GetRxfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutenaMask) != 0
}

// SetRxfifotimeoutena This is the enable bit for DMA send timeout.
func (r *RegisterHungconfType) SetRxfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHungconfFieldRxfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutenaMask)
	}
}

// RegisterRxheadType UHCI packet header register
type RegisterRxheadType uint32

func (r *RegisterRxheadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxheadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxheadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxheadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxheadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxheadFieldRxheadShift = 0
	RegisterRxheadFieldRxheadMask  = 0xffffffff
)

// GetRxhead This register stores the header of the current received packet.
func (r *RegisterRxheadType) GetRxhead() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxheadFieldRxheadMask) >> RegisterRxheadFieldRxheadShift)
}

// RegisterQuicksentType UHCI quick_sent configuration register
type RegisterQuicksentType uint32

func (r *RegisterQuicksentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuicksentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQuicksentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQuicksentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQuicksentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuicksentFieldSinglesendnumShift = 0
	RegisterQuicksentFieldSinglesendnumMask  = 0x7
)

// GetSinglesendnum This register is used to specify the single_send mode.
func (r *RegisterQuicksentType) GetSinglesendnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldSinglesendnumMask) >> RegisterQuicksentFieldSinglesendnumShift)
}

// SetSinglesendnum This register is used to specify the single_send mode.
func (r *RegisterQuicksentType) SetSinglesendnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQuicksentFieldSinglesendnumMask)|(uint32(value)<<RegisterQuicksentFieldSinglesendnumShift))
}

const (
	RegisterQuicksentFieldSinglesendenShift = 3
	RegisterQuicksentFieldSinglesendenMask  = 0x8
)

// GetSinglesenden Set this bit to enable single_send mode to send short packets.
func (r *RegisterQuicksentType) GetSinglesenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldSinglesendenMask) != 0
}

// SetSinglesenden Set this bit to enable single_send mode to send short packets.
func (r *RegisterQuicksentType) SetSinglesenden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterQuicksentFieldSinglesendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterQuicksentFieldSinglesendenMask)
	}
}

const (
	RegisterQuicksentFieldAlwayssendnumShift = 4
	RegisterQuicksentFieldAlwayssendnumMask  = 0x70
)

// GetAlwayssendnum This register is used to specify the always_send mode.
func (r *RegisterQuicksentType) GetAlwayssendnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldAlwayssendnumMask) >> RegisterQuicksentFieldAlwayssendnumShift)
}

// SetAlwayssendnum This register is used to specify the always_send mode.
func (r *RegisterQuicksentType) SetAlwayssendnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQuicksentFieldAlwayssendnumMask)|(uint32(value)<<RegisterQuicksentFieldAlwayssendnumShift))
}

const (
	RegisterQuicksentFieldAlwayssendenShift = 7
	RegisterQuicksentFieldAlwayssendenMask  = 0x80
)

// GetAlwayssenden Set this bit to enable always_send mode to send short packets.
func (r *RegisterQuicksentType) GetAlwayssenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldAlwayssendenMask) != 0
}

// SetAlwayssenden Set this bit to enable always_send mode to send short packets.
func (r *RegisterQuicksentType) SetAlwayssenden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterQuicksentFieldAlwayssendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterQuicksentFieldAlwayssendenMask)
	}
}

// RegisterQ0word0Type Q0_WORD0 quick_sent register
type RegisterQ0word0Type uint32

func (r *RegisterQ0word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ0word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ0word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ0word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ0word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ0word0FieldSendq0word0Shift = 0
	RegisterQ0word0FieldSendq0word0Mask  = 0xffffffff
)

// GetSendq0word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ0word0Type) GetSendq0word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ0word0FieldSendq0word0Mask) >> RegisterQ0word0FieldSendq0word0Shift)
}

// SetSendq0word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ0word0Type) SetSendq0word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ0word0FieldSendq0word0Mask)|(uint32(value)<<RegisterQ0word0FieldSendq0word0Shift))
}

// RegisterQ0word1Type Q0_WORD1 quick_sent register
type RegisterQ0word1Type uint32

func (r *RegisterQ0word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ0word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ0word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ0word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ0word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ0word1FieldSendq0word1Shift = 0
	RegisterQ0word1FieldSendq0word1Mask  = 0xffffffff
)

// GetSendq0word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ0word1Type) GetSendq0word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ0word1FieldSendq0word1Mask) >> RegisterQ0word1FieldSendq0word1Shift)
}

// SetSendq0word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ0word1Type) SetSendq0word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ0word1FieldSendq0word1Mask)|(uint32(value)<<RegisterQ0word1FieldSendq0word1Shift))
}

// RegisterQ1word0Type Q1_WORD0 quick_sent register
type RegisterQ1word0Type uint32

func (r *RegisterQ1word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ1word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ1word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ1word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ1word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ1word0FieldSendq1word0Shift = 0
	RegisterQ1word0FieldSendq1word0Mask  = 0xffffffff
)

// GetSendq1word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ1word0Type) GetSendq1word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ1word0FieldSendq1word0Mask) >> RegisterQ1word0FieldSendq1word0Shift)
}

// SetSendq1word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ1word0Type) SetSendq1word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ1word0FieldSendq1word0Mask)|(uint32(value)<<RegisterQ1word0FieldSendq1word0Shift))
}

// RegisterQ1word1Type Q1_WORD1 quick_sent register
type RegisterQ1word1Type uint32

func (r *RegisterQ1word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ1word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ1word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ1word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ1word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ1word1FieldSendq1word1Shift = 0
	RegisterQ1word1FieldSendq1word1Mask  = 0xffffffff
)

// GetSendq1word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ1word1Type) GetSendq1word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ1word1FieldSendq1word1Mask) >> RegisterQ1word1FieldSendq1word1Shift)
}

// SetSendq1word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ1word1Type) SetSendq1word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ1word1FieldSendq1word1Mask)|(uint32(value)<<RegisterQ1word1FieldSendq1word1Shift))
}

// RegisterQ2word0Type Q2_WORD0 quick_sent register
type RegisterQ2word0Type uint32

func (r *RegisterQ2word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ2word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ2word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ2word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ2word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ2word0FieldSendq2word0Shift = 0
	RegisterQ2word0FieldSendq2word0Mask  = 0xffffffff
)

// GetSendq2word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ2word0Type) GetSendq2word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ2word0FieldSendq2word0Mask) >> RegisterQ2word0FieldSendq2word0Shift)
}

// SetSendq2word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ2word0Type) SetSendq2word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ2word0FieldSendq2word0Mask)|(uint32(value)<<RegisterQ2word0FieldSendq2word0Shift))
}

// RegisterQ2word1Type Q2_WORD1 quick_sent register
type RegisterQ2word1Type uint32

func (r *RegisterQ2word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ2word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ2word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ2word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ2word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ2word1FieldSendq2word1Shift = 0
	RegisterQ2word1FieldSendq2word1Mask  = 0xffffffff
)

// GetSendq2word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ2word1Type) GetSendq2word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ2word1FieldSendq2word1Mask) >> RegisterQ2word1FieldSendq2word1Shift)
}

// SetSendq2word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ2word1Type) SetSendq2word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ2word1FieldSendq2word1Mask)|(uint32(value)<<RegisterQ2word1FieldSendq2word1Shift))
}

// RegisterQ3word0Type Q3_WORD0 quick_sent register
type RegisterQ3word0Type uint32

func (r *RegisterQ3word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ3word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ3word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ3word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ3word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ3word0FieldSendq3word0Shift = 0
	RegisterQ3word0FieldSendq3word0Mask  = 0xffffffff
)

// GetSendq3word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ3word0Type) GetSendq3word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ3word0FieldSendq3word0Mask) >> RegisterQ3word0FieldSendq3word0Shift)
}

// SetSendq3word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ3word0Type) SetSendq3word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ3word0FieldSendq3word0Mask)|(uint32(value)<<RegisterQ3word0FieldSendq3word0Shift))
}

// RegisterQ3word1Type Q3_WORD1 quick_sent register
type RegisterQ3word1Type uint32

func (r *RegisterQ3word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ3word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ3word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ3word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ3word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ3word1FieldSendq3word1Shift = 0
	RegisterQ3word1FieldSendq3word1Mask  = 0xffffffff
)

// GetSendq3word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ3word1Type) GetSendq3word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ3word1FieldSendq3word1Mask) >> RegisterQ3word1FieldSendq3word1Shift)
}

// SetSendq3word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ3word1Type) SetSendq3word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ3word1FieldSendq3word1Mask)|(uint32(value)<<RegisterQ3word1FieldSendq3word1Shift))
}

// RegisterQ4word0Type Q4_WORD0 quick_sent register
type RegisterQ4word0Type uint32

func (r *RegisterQ4word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ4word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ4word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ4word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ4word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ4word0FieldSendq4word0Shift = 0
	RegisterQ4word0FieldSendq4word0Mask  = 0xffffffff
)

// GetSendq4word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ4word0Type) GetSendq4word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ4word0FieldSendq4word0Mask) >> RegisterQ4word0FieldSendq4word0Shift)
}

// SetSendq4word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ4word0Type) SetSendq4word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ4word0FieldSendq4word0Mask)|(uint32(value)<<RegisterQ4word0FieldSendq4word0Shift))
}

// RegisterQ4word1Type Q4_WORD1 quick_sent register
type RegisterQ4word1Type uint32

func (r *RegisterQ4word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ4word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ4word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ4word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ4word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ4word1FieldSendq4word1Shift = 0
	RegisterQ4word1FieldSendq4word1Mask  = 0xffffffff
)

// GetSendq4word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ4word1Type) GetSendq4word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ4word1FieldSendq4word1Mask) >> RegisterQ4word1FieldSendq4word1Shift)
}

// SetSendq4word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ4word1Type) SetSendq4word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ4word1FieldSendq4word1Mask)|(uint32(value)<<RegisterQ4word1FieldSendq4word1Shift))
}

// RegisterQ5word0Type Q5_WORD0 quick_sent register
type RegisterQ5word0Type uint32

func (r *RegisterQ5word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ5word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ5word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ5word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ5word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ5word0FieldSendq5word0Shift = 0
	RegisterQ5word0FieldSendq5word0Mask  = 0xffffffff
)

// GetSendq5word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ5word0Type) GetSendq5word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ5word0FieldSendq5word0Mask) >> RegisterQ5word0FieldSendq5word0Shift)
}

// SetSendq5word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ5word0Type) SetSendq5word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ5word0FieldSendq5word0Mask)|(uint32(value)<<RegisterQ5word0FieldSendq5word0Shift))
}

// RegisterQ5word1Type Q5_WORD1 quick_sent register
type RegisterQ5word1Type uint32

func (r *RegisterQ5word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ5word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ5word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ5word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ5word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ5word1FieldSendq5word1Shift = 0
	RegisterQ5word1FieldSendq5word1Mask  = 0xffffffff
)

// GetSendq5word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ5word1Type) GetSendq5word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ5word1FieldSendq5word1Mask) >> RegisterQ5word1FieldSendq5word1Shift)
}

// SetSendq5word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ5word1Type) SetSendq5word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ5word1FieldSendq5word1Mask)|(uint32(value)<<RegisterQ5word1FieldSendq5word1Shift))
}

// RegisterQ6word0Type Q6_WORD0 quick_sent register
type RegisterQ6word0Type uint32

func (r *RegisterQ6word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ6word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ6word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ6word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ6word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ6word0FieldSendq6word0Shift = 0
	RegisterQ6word0FieldSendq6word0Mask  = 0xffffffff
)

// GetSendq6word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ6word0Type) GetSendq6word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ6word0FieldSendq6word0Mask) >> RegisterQ6word0FieldSendq6word0Shift)
}

// SetSendq6word0 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ6word0Type) SetSendq6word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ6word0FieldSendq6word0Mask)|(uint32(value)<<RegisterQ6word0FieldSendq6word0Shift))
}

// RegisterQ6word1Type Q6_WORD1 quick_sent register
type RegisterQ6word1Type uint32

func (r *RegisterQ6word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQ6word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQ6word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQ6word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQ6word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQ6word1FieldSendq6word1Shift = 0
	RegisterQ6word1FieldSendq6word1Mask  = 0xffffffff
)

// GetSendq6word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ6word1Type) GetSendq6word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterQ6word1FieldSendq6word1Mask) >> RegisterQ6word1FieldSendq6word1Shift)
}

// SetSendq6word1 This register is used as a quick_sent register when mode is specified by UHCI_ALWAYS_SEND_NUM or UHCI_SINGLE_SEND_NUM.
func (r *RegisterQ6word1Type) SetSendq6word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterQ6word1FieldSendq6word1Mask)|(uint32(value)<<RegisterQ6word1FieldSendq6word1Shift))
}

// RegisterEscconf0Type Escape sequence configuration register 0
type RegisterEscconf0Type uint32

func (r *RegisterEscconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscconf0FieldSepercharShift = 0
	RegisterEscconf0FieldSepercharMask  = 0xff
)

// GetSeperchar This register is used to define separators to encode data packets. The default value is 0xC0.
func (r *RegisterEscconf0Type) GetSeperchar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSepercharMask) >> RegisterEscconf0FieldSepercharShift)
}

// SetSeperchar This register is used to define separators to encode data packets. The default value is 0xC0.
func (r *RegisterEscconf0Type) SetSeperchar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSepercharMask)|(uint32(value)<<RegisterEscconf0FieldSepercharShift))
}

const (
	RegisterEscconf0FieldSeperescchar0Shift = 8
	RegisterEscconf0FieldSeperescchar0Mask  = 0xff00
)

// GetSeperescchar0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf0Type) GetSeperescchar0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSeperescchar0Mask) >> RegisterEscconf0FieldSeperescchar0Shift)
}

// SetSeperescchar0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf0Type) SetSeperescchar0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSeperescchar0Mask)|(uint32(value)<<RegisterEscconf0FieldSeperescchar0Shift))
}

const (
	RegisterEscconf0FieldSeperescchar1Shift = 16
	RegisterEscconf0FieldSeperescchar1Mask  = 0xff0000
)

// GetSeperescchar1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDC.
func (r *RegisterEscconf0Type) GetSeperescchar1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSeperescchar1Mask) >> RegisterEscconf0FieldSeperescchar1Shift)
}

// SetSeperescchar1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDC.
func (r *RegisterEscconf0Type) SetSeperescchar1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSeperescchar1Mask)|(uint32(value)<<RegisterEscconf0FieldSeperescchar1Shift))
}

// RegisterEscconf1Type Escape sequence configuration register 1
type RegisterEscconf1Type uint32

func (r *RegisterEscconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscconf1FieldEscseq0Shift = 0
	RegisterEscconf1FieldEscseq0Mask  = 0xff
)

// GetEscseq0 This register is used to define a character that need to be encoded. The default value is 0xDB that used as the first character of SLIP escape sequence.
func (r *RegisterEscconf1Type) GetEscseq0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0Mask) >> RegisterEscconf1FieldEscseq0Shift)
}

// SetEscseq0 This register is used to define a character that need to be encoded. The default value is 0xDB that used as the first character of SLIP escape sequence.
func (r *RegisterEscconf1Type) SetEscseq0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0Shift))
}

const (
	RegisterEscconf1FieldEscseq0char0Shift = 8
	RegisterEscconf1FieldEscseq0char0Mask  = 0xff00
)

// GetEscseq0char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf1Type) GetEscseq0char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0char0Mask) >> RegisterEscconf1FieldEscseq0char0Shift)
}

// SetEscseq0char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf1Type) SetEscseq0char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0char0Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0char0Shift))
}

const (
	RegisterEscconf1FieldEscseq0char1Shift = 16
	RegisterEscconf1FieldEscseq0char1Mask  = 0xff0000
)

// GetEscseq0char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDD.
func (r *RegisterEscconf1Type) GetEscseq0char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0char1Mask) >> RegisterEscconf1FieldEscseq0char1Shift)
}

// SetEscseq0char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDD.
func (r *RegisterEscconf1Type) SetEscseq0char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0char1Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0char1Shift))
}

// RegisterEscconf2Type Escape sequence configuration register 2
type RegisterEscconf2Type uint32

func (r *RegisterEscconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscconf2FieldEscseq1Shift = 0
	RegisterEscconf2FieldEscseq1Mask  = 0xff
)

// GetEscseq1 This register is used to define a character that need to be encoded. The default value is 0x11 that used as a flow control character.
func (r *RegisterEscconf2Type) GetEscseq1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1Mask) >> RegisterEscconf2FieldEscseq1Shift)
}

// SetEscseq1 This register is used to define a character that need to be encoded. The default value is 0x11 that used as a flow control character.
func (r *RegisterEscconf2Type) SetEscseq1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1Shift))
}

const (
	RegisterEscconf2FieldEscseq1char0Shift = 8
	RegisterEscconf2FieldEscseq1char0Mask  = 0xff00
)

// GetEscseq1char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf2Type) GetEscseq1char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1char0Mask) >> RegisterEscconf2FieldEscseq1char0Shift)
}

// SetEscseq1char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf2Type) SetEscseq1char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1char0Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1char0Shift))
}

const (
	RegisterEscconf2FieldEscseq1char1Shift = 16
	RegisterEscconf2FieldEscseq1char1Mask  = 0xff0000
)

// GetEscseq1char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDE.
func (r *RegisterEscconf2Type) GetEscseq1char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1char1Mask) >> RegisterEscconf2FieldEscseq1char1Shift)
}

// SetEscseq1char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDE.
func (r *RegisterEscconf2Type) SetEscseq1char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1char1Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1char1Shift))
}

// RegisterEscconf3Type Escape sequence configuration register 3
type RegisterEscconf3Type uint32

func (r *RegisterEscconf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscconf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscconf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscconf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscconf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscconf3FieldEscseq2Shift = 0
	RegisterEscconf3FieldEscseq2Mask  = 0xff
)

// GetEscseq2 This register is used to define a character that need to be decoded. The default value is 0x13 that used as a flow control character.
func (r *RegisterEscconf3Type) GetEscseq2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2Mask) >> RegisterEscconf3FieldEscseq2Shift)
}

// SetEscseq2 This register is used to define a character that need to be decoded. The default value is 0x13 that used as a flow control character.
func (r *RegisterEscconf3Type) SetEscseq2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2Shift))
}

const (
	RegisterEscconf3FieldEscseq2char0Shift = 8
	RegisterEscconf3FieldEscseq2char0Mask  = 0xff00
)

// GetEscseq2char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf3Type) GetEscseq2char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2char0Mask) >> RegisterEscconf3FieldEscseq2char0Shift)
}

// SetEscseq2char0 This register is used to define the first character of SLIP escape sequence. The default value is 0xDB.
func (r *RegisterEscconf3Type) SetEscseq2char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2char0Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2char0Shift))
}

const (
	RegisterEscconf3FieldEscseq2char1Shift = 16
	RegisterEscconf3FieldEscseq2char1Mask  = 0xff0000
)

// GetEscseq2char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDF.
func (r *RegisterEscconf3Type) GetEscseq2char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2char1Mask) >> RegisterEscconf3FieldEscseq2char1Shift)
}

// SetEscseq2char1 This register is used to define the second character of SLIP escape sequence. The default value is 0xDF.
func (r *RegisterEscconf3Type) SetEscseq2char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2char1Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2char1Shift))
}

// RegisterPktthresType Configure register for packet length
type RegisterPktthresType uint32

func (r *RegisterPktthresType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPktthresType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPktthresType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPktthresType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPktthresType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPktthresFieldPktthrsShift = 0
	RegisterPktthresFieldPktthrsMask  = 0x1fff
)

// GetPktthrs This register is used to configure the maximum value of the packet length when UHCI_HEAD_EN is 0.
func (r *RegisterPktthresType) GetPktthrs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPktthresFieldPktthrsMask) >> RegisterPktthresFieldPktthrsShift)
}

// SetPktthrs This register is used to configure the maximum value of the packet length when UHCI_HEAD_EN is 0.
func (r *RegisterPktthresType) SetPktthrs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPktthresFieldPktthrsMask)|(uint32(value)<<RegisterPktthresFieldPktthrsShift))
}

// RegisterDateType UHCI version control register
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

// GetDate This is the version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
