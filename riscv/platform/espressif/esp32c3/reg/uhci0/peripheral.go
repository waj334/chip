//go:build riscv && rv32 && rv32imc && esp32c3

package uhci0

import (
	"unsafe"
	"volatile"
)

var (
	Uhci0 = (*_uhci0)(unsafe.Pointer(uintptr(0x60014000)))
	Uhci1 = (*_uhci0)(unsafe.Pointer(uintptr(0x6000c000)))
)

type _uhci0 struct {
	Conf0      RegisterConf0Type
	Intraw     RegisterIntrawType
	Intst      RegisterIntstType
	Intena     RegisterIntenaType
	Intclr     RegisterIntclrType
	Conf1      RegisterConf1Type
	State0     RegisterState0Type
	State1     RegisterState1Type
	Escapeconf RegisterEscapeconfType
	Hungconf   RegisterHungconfType
	Acknum     RegisterAcknumType
	Rxhead     RegisterRxheadType
	Quicksent  RegisterQuicksentType
	Regq0word0 RegisterRegq0word0Type
	Regq0word1 RegisterRegq0word1Type
	Regq1word0 RegisterRegq1word0Type
	Regq1word1 RegisterRegq1word1Type
	Regq2word0 RegisterRegq2word0Type
	Regq2word1 RegisterRegq2word1Type
	Regq3word0 RegisterRegq3word0Type
	Regq3word1 RegisterRegq3word1Type
	Regq4word0 RegisterRegq4word0Type
	Regq4word1 RegisterRegq4word1Type
	Regq5word0 RegisterRegq5word0Type
	Regq5word1 RegisterRegq5word1Type
	Regq6word0 RegisterRegq6word0Type
	Regq6word1 RegisterRegq6word1Type
	Escconf0   RegisterEscconf0Type
	Escconf1   RegisterEscconf1Type
	Escconf2   RegisterEscconf2Type
	Escconf3   RegisterEscconf3Type
	Pktthres   RegisterPktthresType
	Date       RegisterDateType
}

// RegisterConf0Type a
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
	RegisterConf0FieldTxrstShift = 0
	RegisterConf0FieldTxrstMask  = 0x1
)

// GetTxrst Write 1, then write 0 to this bit to reset decode state machine.
func (r *RegisterConf0Type) GetTxrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTxrstMask) != 0
}

// SetTxrst Write 1, then write 0 to this bit to reset decode state machine.
func (r *RegisterConf0Type) SetTxrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTxrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTxrstMask)
	}
}

const (
	RegisterConf0FieldRxrstShift = 1
	RegisterConf0FieldRxrstMask  = 0x2
)

// GetRxrst Write 1, then write 0 to this bit to reset encode state machine.
func (r *RegisterConf0Type) GetRxrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldRxrstMask) != 0
}

// SetRxrst Write 1, then write 0 to this bit to reset encode state machine.
func (r *RegisterConf0Type) SetRxrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldRxrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldRxrstMask)
	}
}

const (
	RegisterConf0FieldUart0ceShift = 2
	RegisterConf0FieldUart0ceMask  = 0x4
)

// GetUart0ce Set this bit to link up HCI and UART0.
func (r *RegisterConf0Type) GetUart0ce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUart0ceMask) != 0
}

// SetUart0ce Set this bit to link up HCI and UART0.
func (r *RegisterConf0Type) SetUart0ce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUart0ceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUart0ceMask)
	}
}

const (
	RegisterConf0FieldUart1ceShift = 3
	RegisterConf0FieldUart1ceMask  = 0x8
)

// GetUart1ce Set this bit to link up HCI and UART1.
func (r *RegisterConf0Type) GetUart1ce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUart1ceMask) != 0
}

// SetUart1ce Set this bit to link up HCI and UART1.
func (r *RegisterConf0Type) SetUart1ce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUart1ceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUart1ceMask)
	}
}

const (
	RegisterConf0FieldSeperenShift = 5
	RegisterConf0FieldSeperenMask  = 0x20
)

// GetSeperen Set this bit to separate the data frame using a special char.
func (r *RegisterConf0Type) GetSeperen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSeperenMask) != 0
}

// SetSeperen Set this bit to separate the data frame using a special char.
func (r *RegisterConf0Type) SetSeperen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSeperenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSeperenMask)
	}
}

const (
	RegisterConf0FieldHeadenShift = 6
	RegisterConf0FieldHeadenMask  = 0x40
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
	RegisterConf0FieldCrcrecenShift = 7
	RegisterConf0FieldCrcrecenMask  = 0x80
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
	RegisterConf0FieldUartidleeofenShift = 8
	RegisterConf0FieldUartidleeofenMask  = 0x100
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
	RegisterConf0FieldLeneofenShift = 9
	RegisterConf0FieldLeneofenMask  = 0x200
)

// GetLeneofen If this bit is set to 1, UHCI decoder receiving payload data is end when the receiving byte count has reached the specified value. The value is payload length indicated by UHCI packet header when UHCI_HEAD_EN is 1 or the value is configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder receiving payload data is end when 0xc0 is received.
func (r *RegisterConf0Type) GetLeneofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldLeneofenMask) != 0
}

// SetLeneofen If this bit is set to 1, UHCI decoder receiving payload data is end when the receiving byte count has reached the specified value. The value is payload length indicated by UHCI packet header when UHCI_HEAD_EN is 1 or the value is configuration value when UHCI_HEAD_EN is 0. If this bit is set to 0, UHCI decoder receiving payload data is end when 0xc0 is received.
func (r *RegisterConf0Type) SetLeneofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldLeneofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldLeneofenMask)
	}
}

const (
	RegisterConf0FieldEncodecrcenShift = 10
	RegisterConf0FieldEncodecrcenMask  = 0x400
)

// GetEncodecrcen Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to end of the payload.
func (r *RegisterConf0Type) GetEncodecrcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldEncodecrcenMask) != 0
}

// SetEncodecrcen Set this bit to enable data integrity checking by appending a 16 bit CCITT-CRC to end of the payload.
func (r *RegisterConf0Type) SetEncodecrcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldEncodecrcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldEncodecrcenMask)
	}
}

const (
	RegisterConf0FieldClkenShift = 11
	RegisterConf0FieldClkenMask  = 0x800
)

// GetClken 1'b1: Force clock on for register. 1'b0: Support clock only when application writes registers.
func (r *RegisterConf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldClkenMask) != 0
}

// SetClken 1'b1: Force clock on for register. 1'b0: Support clock only when application writes registers.
func (r *RegisterConf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldClkenMask)
	}
}

const (
	RegisterConf0FieldUartrxbrkeofenShift = 12
	RegisterConf0FieldUartrxbrkeofenMask  = 0x1000
)

// GetUartrxbrkeofen If this bit is set to 1, UHCI will end payload receive process when NULL frame is received by UART.
func (r *RegisterConf0Type) GetUartrxbrkeofen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldUartrxbrkeofenMask) != 0
}

// SetUartrxbrkeofen If this bit is set to 1, UHCI will end payload receive process when NULL frame is received by UART.
func (r *RegisterConf0Type) SetUartrxbrkeofen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldUartrxbrkeofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldUartrxbrkeofenMask)
	}
}

// RegisterIntrawType a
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldRxstartintrawShift = 0
	RegisterIntrawFieldRxstartintrawMask  = 0x1
)

// GetRxstartintraw a
func (r *RegisterIntrawType) GetRxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxstartintrawMask) != 0
}

// ClearRxstartintraw a
//
// ClearRxstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxstartintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)|RegisterIntrawFieldRxstartintrawMask)
}

const (
	RegisterIntrawFieldTxstartintrawShift = 1
	RegisterIntrawFieldTxstartintrawMask  = 0x2
)

// GetTxstartintraw a
func (r *RegisterIntrawType) GetTxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxstartintrawMask) != 0
}

// ClearTxstartintraw a
//
// ClearTxstartintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxstartintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)|RegisterIntrawFieldTxstartintrawMask)
}

const (
	RegisterIntrawFieldRxhungintrawShift = 2
	RegisterIntrawFieldRxhungintrawMask  = 0x4
)

// GetRxhungintraw a
func (r *RegisterIntrawType) GetRxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxhungintrawMask) != 0
}

// ClearRxhungintraw a
//
// ClearRxhungintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxhungintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)|RegisterIntrawFieldRxhungintrawMask)
}

const (
	RegisterIntrawFieldTxhungintrawShift = 3
	RegisterIntrawFieldTxhungintrawMask  = 0x8
)

// GetTxhungintraw a
func (r *RegisterIntrawType) GetTxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxhungintrawMask) != 0
}

// ClearTxhungintraw a
//
// ClearTxhungintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxhungintraw() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1f0)|RegisterIntrawFieldTxhungintrawMask)
}

const (
	RegisterIntrawFieldSendsregqintrawShift = 4
	RegisterIntrawFieldSendsregqintrawMask  = 0x10
)

// GetSendsregqintraw a
func (r *RegisterIntrawType) GetSendsregqintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSendsregqintrawMask) != 0
}

// SetSendsregqintraw a
func (r *RegisterIntrawType) SetSendsregqintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e0)|RegisterIntrawFieldSendsregqintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e0)&^RegisterIntrawFieldSendsregqintrawMask)
	}
}

const (
	RegisterIntrawFieldSendaregqintrawShift = 5
	RegisterIntrawFieldSendaregqintrawMask  = 0x20
)

// GetSendaregqintraw a
func (r *RegisterIntrawType) GetSendaregqintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSendaregqintrawMask) != 0
}

// SetSendaregqintraw a
func (r *RegisterIntrawType) SetSendaregqintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1d0)|RegisterIntrawFieldSendaregqintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1d0)&^RegisterIntrawFieldSendaregqintrawMask)
	}
}

const (
	RegisterIntrawFieldOuteofintrawShift = 6
	RegisterIntrawFieldOuteofintrawMask  = 0x40
)

// GetOuteofintraw This is the interrupt raw bit. Triggered when there are some errors in EOF in the
func (r *RegisterIntrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuteofintrawMask) != 0
}

// SetOuteofintraw This is the interrupt raw bit. Triggered when there are some errors in EOF in the
func (r *RegisterIntrawType) SetOuteofintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b0)|RegisterIntrawFieldOuteofintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b0)&^RegisterIntrawFieldOuteofintrawMask)
	}
}

const (
	RegisterIntrawFieldAppctrl0intrawShift = 7
	RegisterIntrawFieldAppctrl0intrawMask  = 0x80
)

// GetAppctrl0intraw Soft control int raw bit.
func (r *RegisterIntrawType) GetAppctrl0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAppctrl0intrawMask) != 0
}

// SetAppctrl0intraw Soft control int raw bit.
func (r *RegisterIntrawType) SetAppctrl0intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x170)|RegisterIntrawFieldAppctrl0intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x170)&^RegisterIntrawFieldAppctrl0intrawMask)
	}
}

const (
	RegisterIntrawFieldAppctrl1intrawShift = 8
	RegisterIntrawFieldAppctrl1intrawMask  = 0x100
)

// GetAppctrl1intraw Soft control int raw bit.
func (r *RegisterIntrawType) GetAppctrl1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAppctrl1intrawMask) != 0
}

// SetAppctrl1intraw Soft control int raw bit.
func (r *RegisterIntrawType) SetAppctrl1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)|RegisterIntrawFieldAppctrl1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)&^RegisterIntrawFieldAppctrl1intrawMask)
	}
}

// RegisterIntstType a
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

// GetRxstartintst a
func (r *RegisterIntstType) GetRxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxstartintstMask) != 0
}

const (
	RegisterIntstFieldTxstartintstShift = 1
	RegisterIntstFieldTxstartintstMask  = 0x2
)

// GetTxstartintst a
func (r *RegisterIntstType) GetTxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxstartintstMask) != 0
}

const (
	RegisterIntstFieldRxhungintstShift = 2
	RegisterIntstFieldRxhungintstMask  = 0x4
)

// GetRxhungintst a
func (r *RegisterIntstType) GetRxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxhungintstMask) != 0
}

const (
	RegisterIntstFieldTxhungintstShift = 3
	RegisterIntstFieldTxhungintstMask  = 0x8
)

// GetTxhungintst a
func (r *RegisterIntstType) GetTxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxhungintstMask) != 0
}

const (
	RegisterIntstFieldSendsregqintstShift = 4
	RegisterIntstFieldSendsregqintstMask  = 0x10
)

// GetSendsregqintst a
func (r *RegisterIntstType) GetSendsregqintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSendsregqintstMask) != 0
}

const (
	RegisterIntstFieldSendaregqintstShift = 5
	RegisterIntstFieldSendaregqintstMask  = 0x20
)

// GetSendaregqintst a
func (r *RegisterIntstType) GetSendaregqintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSendaregqintstMask) != 0
}

const (
	RegisterIntstFieldOutlinkeoferrintstShift = 6
	RegisterIntstFieldOutlinkeoferrintstMask  = 0x40
)

// GetOutlinkeoferrintst a
func (r *RegisterIntstType) GetOutlinkeoferrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutlinkeoferrintstMask) != 0
}

const (
	RegisterIntstFieldAppctrl0intstShift = 7
	RegisterIntstFieldAppctrl0intstMask  = 0x80
)

// GetAppctrl0intst a
func (r *RegisterIntstType) GetAppctrl0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAppctrl0intstMask) != 0
}

const (
	RegisterIntstFieldAppctrl1intstShift = 8
	RegisterIntstFieldAppctrl1intstMask  = 0x100
)

// GetAppctrl1intst a
func (r *RegisterIntstType) GetAppctrl1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAppctrl1intstMask) != 0
}

// RegisterIntenaType a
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

// GetRxstartintena a
func (r *RegisterIntenaType) GetRxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxstartintenaMask) != 0
}

// SetRxstartintena a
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

// GetTxstartintena a
func (r *RegisterIntenaType) GetTxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxstartintenaMask) != 0
}

// SetTxstartintena a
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

// GetRxhungintena a
func (r *RegisterIntenaType) GetRxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxhungintenaMask) != 0
}

// SetRxhungintena a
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

// GetTxhungintena a
func (r *RegisterIntenaType) GetTxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxhungintenaMask) != 0
}

// SetTxhungintena a
func (r *RegisterIntenaType) SetTxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldSendsregqintenaShift = 4
	RegisterIntenaFieldSendsregqintenaMask  = 0x10
)

// GetSendsregqintena a
func (r *RegisterIntenaType) GetSendsregqintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSendsregqintenaMask) != 0
}

// SetSendsregqintena a
func (r *RegisterIntenaType) SetSendsregqintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSendsregqintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSendsregqintenaMask)
	}
}

const (
	RegisterIntenaFieldSendaregqintenaShift = 5
	RegisterIntenaFieldSendaregqintenaMask  = 0x20
)

// GetSendaregqintena a
func (r *RegisterIntenaType) GetSendaregqintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSendaregqintenaMask) != 0
}

// SetSendaregqintena a
func (r *RegisterIntenaType) SetSendaregqintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSendaregqintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSendaregqintenaMask)
	}
}

const (
	RegisterIntenaFieldOutlinkeoferrintenaShift = 6
	RegisterIntenaFieldOutlinkeoferrintenaMask  = 0x40
)

// GetOutlinkeoferrintena a
func (r *RegisterIntenaType) GetOutlinkeoferrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutlinkeoferrintenaMask) != 0
}

// SetOutlinkeoferrintena a
func (r *RegisterIntenaType) SetOutlinkeoferrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutlinkeoferrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutlinkeoferrintenaMask)
	}
}

const (
	RegisterIntenaFieldAppctrl0intenaShift = 7
	RegisterIntenaFieldAppctrl0intenaMask  = 0x80
)

// GetAppctrl0intena a
func (r *RegisterIntenaType) GetAppctrl0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAppctrl0intenaMask) != 0
}

// SetAppctrl0intena a
func (r *RegisterIntenaType) SetAppctrl0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAppctrl0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAppctrl0intenaMask)
	}
}

const (
	RegisterIntenaFieldAppctrl1intenaShift = 8
	RegisterIntenaFieldAppctrl1intenaMask  = 0x100
)

// GetAppctrl1intena a
func (r *RegisterIntenaType) GetAppctrl1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAppctrl1intenaMask) != 0
}

// SetAppctrl1intena a
func (r *RegisterIntenaType) SetAppctrl1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAppctrl1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAppctrl1intenaMask)
	}
}

// RegisterIntclrType a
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
	RegisterIntclrFieldRxstartintclrShift = 0
	RegisterIntclrFieldRxstartintclrMask  = 0x1
)

// ClearRxstartintclr a
//
// ClearRxstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxstartintclrMask)
}

const (
	RegisterIntclrFieldTxstartintclrShift = 1
	RegisterIntclrFieldTxstartintclrMask  = 0x2
)

// ClearTxstartintclr a
//
// ClearTxstartintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxstartintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxstartintclrMask)
}

const (
	RegisterIntclrFieldRxhungintclrShift = 2
	RegisterIntclrFieldRxhungintclrMask  = 0x4
)

// ClearRxhungintclr a
//
// ClearRxhungintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxhungintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxhungintclrMask)
}

const (
	RegisterIntclrFieldTxhungintclrShift = 3
	RegisterIntclrFieldTxhungintclrMask  = 0x8
)

// ClearTxhungintclr a
//
// ClearTxhungintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxhungintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxhungintclrMask)
}

const (
	RegisterIntclrFieldSendsregqintclrShift = 4
	RegisterIntclrFieldSendsregqintclrMask  = 0x10
)

// SetSendsregqintclr a
func (r *RegisterIntclrType) SetSendsregqintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSendsregqintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldSendaregqintclrShift = 5
	RegisterIntclrFieldSendaregqintclrMask  = 0x20
)

// SetSendaregqintclr a
func (r *RegisterIntclrType) SetSendaregqintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldSendaregqintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIntclrFieldOutlinkeoferrintclrShift = 6
	RegisterIntclrFieldOutlinkeoferrintclrMask  = 0x40
)

// ClearOutlinkeoferrintclr a
//
// ClearOutlinkeoferrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearOutlinkeoferrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldOutlinkeoferrintclrMask)
}

const (
	RegisterIntclrFieldAppctrl0intclrShift = 7
	RegisterIntclrFieldAppctrl0intclrMask  = 0x80
)

// ClearAppctrl0intclr a
//
// ClearAppctrl0intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearAppctrl0intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldAppctrl0intclrMask)
}

const (
	RegisterIntclrFieldAppctrl1intclrShift = 8
	RegisterIntclrFieldAppctrl1intclrMask  = 0x100
)

// ClearAppctrl1intclr a
//
// ClearAppctrl1intclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearAppctrl1intclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldAppctrl1intclrMask)
}

// RegisterConf1Type a
type RegisterConf1Type uint32

func (r *RegisterConf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterConf1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbf)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterConf1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbf)&^mask)
}

func (r *RegisterConf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf1FieldChecksumenShift = 0
	RegisterConf1FieldChecksumenMask  = 0x1
)

// GetChecksumen a
func (r *RegisterConf1Type) GetChecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldChecksumenMask) != 0
}

// SetChecksumen a
func (r *RegisterConf1Type) SetChecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbe)|RegisterConf1FieldChecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbe)&^RegisterConf1FieldChecksumenMask)
	}
}

const (
	RegisterConf1FieldCheckseqenShift = 1
	RegisterConf1FieldCheckseqenMask  = 0x2
)

// GetCheckseqen a
func (r *RegisterConf1Type) GetCheckseqen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCheckseqenMask) != 0
}

// SetCheckseqen a
func (r *RegisterConf1Type) SetCheckseqen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbd)|RegisterConf1FieldCheckseqenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbd)&^RegisterConf1FieldCheckseqenMask)
	}
}

const (
	RegisterConf1FieldCrcdisableShift = 2
	RegisterConf1FieldCrcdisableMask  = 0x4
)

// GetCrcdisable a
func (r *RegisterConf1Type) GetCrcdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCrcdisableMask) != 0
}

// SetCrcdisable a
func (r *RegisterConf1Type) SetCrcdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbb)|RegisterConf1FieldCrcdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbb)&^RegisterConf1FieldCrcdisableMask)
	}
}

const (
	RegisterConf1FieldSaveheadShift = 3
	RegisterConf1FieldSaveheadMask  = 0x8
)

// GetSavehead a
func (r *RegisterConf1Type) GetSavehead() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSaveheadMask) != 0
}

// SetSavehead a
func (r *RegisterConf1Type) SetSavehead(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb7)|RegisterConf1FieldSaveheadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xb7)&^RegisterConf1FieldSaveheadMask)
	}
}

const (
	RegisterConf1FieldTxchecksumreShift = 4
	RegisterConf1FieldTxchecksumreMask  = 0x10
)

// GetTxchecksumre a
func (r *RegisterConf1Type) GetTxchecksumre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxchecksumreMask) != 0
}

// SetTxchecksumre a
func (r *RegisterConf1Type) SetTxchecksumre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xaf)|RegisterConf1FieldTxchecksumreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xaf)&^RegisterConf1FieldTxchecksumreMask)
	}
}

const (
	RegisterConf1FieldTxacknumreShift = 5
	RegisterConf1FieldTxacknumreMask  = 0x20
)

// GetTxacknumre a
func (r *RegisterConf1Type) GetTxacknumre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxacknumreMask) != 0
}

// SetTxacknumre a
func (r *RegisterConf1Type) SetTxacknumre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9f)|RegisterConf1FieldTxacknumreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9f)&^RegisterConf1FieldTxacknumreMask)
	}
}

const (
	RegisterConf1FieldWaitswstartShift = 7
	RegisterConf1FieldWaitswstartMask  = 0x80
)

// GetWaitswstart a
func (r *RegisterConf1Type) GetWaitswstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldWaitswstartMask) != 0
}

// SetWaitswstart a
func (r *RegisterConf1Type) SetWaitswstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)|RegisterConf1FieldWaitswstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f)&^RegisterConf1FieldWaitswstartMask)
	}
}

const (
	RegisterConf1FieldSwstartShift = 8
	RegisterConf1FieldSwstartMask  = 0x100
)

// GetSwstart a
func (r *RegisterConf1Type) GetSwstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSwstartMask) != 0
}

// SetSwstart a
//
// SetSwstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterConf1Type) SetSwstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbf)|RegisterConf1FieldSwstartMask)
}

// RegisterState0Type a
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
	RegisterState0FieldRxerrcauseShift = 0
	RegisterState0FieldRxerrcauseMask  = 0x7
)

// GetRxerrcause a
func (r *RegisterState0Type) GetRxerrcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldRxerrcauseMask) >> RegisterState0FieldRxerrcauseShift)
}

const (
	RegisterState0FieldDecodestateShift = 3
	RegisterState0FieldDecodestateMask  = 0x38
)

// GetDecodestate a
func (r *RegisterState0Type) GetDecodestate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldDecodestateMask) >> RegisterState0FieldDecodestateShift)
}

// RegisterState1Type a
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
	RegisterState1FieldEncodestateShift = 0
	RegisterState1FieldEncodestateMask  = 0x7
)

// GetEncodestate a
func (r *RegisterState1Type) GetEncodestate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterState1FieldEncodestateMask) >> RegisterState1FieldEncodestateShift)
}

// RegisterEscapeconfType a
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

// GetTxc0escen a
func (r *RegisterEscapeconfType) GetTxc0escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTxc0escenMask) != 0
}

// SetTxc0escen a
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

// GetTxdbescen a
func (r *RegisterEscapeconfType) GetTxdbescen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTxdbescenMask) != 0
}

// SetTxdbescen a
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

// GetTx11escen a
func (r *RegisterEscapeconfType) GetTx11escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTx11escenMask) != 0
}

// SetTx11escen a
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

// GetTx13escen a
func (r *RegisterEscapeconfType) GetTx13escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldTx13escenMask) != 0
}

// SetTx13escen a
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

// GetRxc0escen a
func (r *RegisterEscapeconfType) GetRxc0escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRxc0escenMask) != 0
}

// SetRxc0escen a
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

// GetRxdbescen a
func (r *RegisterEscapeconfType) GetRxdbescen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRxdbescenMask) != 0
}

// SetRxdbescen a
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

// GetRx11escen a
func (r *RegisterEscapeconfType) GetRx11escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRx11escenMask) != 0
}

// SetRx11escen a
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

// GetRx13escen a
func (r *RegisterEscapeconfType) GetRx13escen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscapeconfFieldRx13escenMask) != 0
}

// SetRx13escen a
func (r *RegisterEscapeconfType) SetRx13escen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscapeconfFieldRx13escenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscapeconfFieldRx13escenMask)
	}
}

// RegisterHungconfType a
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

// GetTxfifotimeout a
func (r *RegisterHungconfType) GetTxfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutMask) >> RegisterHungconfFieldTxfifotimeoutShift)
}

// SetTxfifotimeout a
func (r *RegisterHungconfType) SetTxfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldTxfifotimeoutMask)|(uint32(value)<<RegisterHungconfFieldTxfifotimeoutShift))
}

const (
	RegisterHungconfFieldTxfifotimeoutshiftShift = 8
	RegisterHungconfFieldTxfifotimeoutshiftMask  = 0x700
)

// GetTxfifotimeoutshift a
func (r *RegisterHungconfType) GetTxfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutshiftMask) >> RegisterHungconfFieldTxfifotimeoutshiftShift)
}

// SetTxfifotimeoutshift a
func (r *RegisterHungconfType) SetTxfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldTxfifotimeoutshiftMask)|(uint32(value)<<RegisterHungconfFieldTxfifotimeoutshiftShift))
}

const (
	RegisterHungconfFieldTxfifotimeoutenaShift = 11
	RegisterHungconfFieldTxfifotimeoutenaMask  = 0x800
)

// GetTxfifotimeoutena a
func (r *RegisterHungconfType) GetTxfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldTxfifotimeoutenaMask) != 0
}

// SetTxfifotimeoutena a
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

// GetRxfifotimeout a
func (r *RegisterHungconfType) GetRxfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutMask) >> RegisterHungconfFieldRxfifotimeoutShift)
}

// SetRxfifotimeout a
func (r *RegisterHungconfType) SetRxfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutMask)|(uint32(value)<<RegisterHungconfFieldRxfifotimeoutShift))
}

const (
	RegisterHungconfFieldRxfifotimeoutshiftShift = 20
	RegisterHungconfFieldRxfifotimeoutshiftMask  = 0x700000
)

// GetRxfifotimeoutshift a
func (r *RegisterHungconfType) GetRxfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutshiftMask) >> RegisterHungconfFieldRxfifotimeoutshiftShift)
}

// SetRxfifotimeoutshift a
func (r *RegisterHungconfType) SetRxfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutshiftMask)|(uint32(value)<<RegisterHungconfFieldRxfifotimeoutshiftShift))
}

const (
	RegisterHungconfFieldRxfifotimeoutenaShift = 23
	RegisterHungconfFieldRxfifotimeoutenaMask  = 0x800000
)

// GetRxfifotimeoutena a
func (r *RegisterHungconfType) GetRxfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHungconfFieldRxfifotimeoutenaMask) != 0
}

// SetRxfifotimeoutena a
func (r *RegisterHungconfType) SetRxfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHungconfFieldRxfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHungconfFieldRxfifotimeoutenaMask)
	}
}

// RegisterAcknumType a
type RegisterAcknumType uint32

func (r *RegisterAcknumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcknumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterAcknumType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterAcknumType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7)&^mask)
}

func (r *RegisterAcknumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAcknumFieldAcknumShift = 0
	RegisterAcknumFieldAcknumMask  = 0x7
)

// GetAcknum a
func (r *RegisterAcknumType) GetAcknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAcknumFieldAcknumMask) >> RegisterAcknumFieldAcknumShift)
}

// SetAcknum a
func (r *RegisterAcknumType) SetAcknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterAcknumFieldAcknumShift))
}

const (
	RegisterAcknumFieldLoadShift = 3
	RegisterAcknumFieldLoadMask  = 0x8
)

// SetLoad a
//
// SetLoad sets the field, leaving the other action fields of the register as they are.
func (r *RegisterAcknumType) SetLoad() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7)|RegisterAcknumFieldLoadMask)
}

// RegisterRxheadType a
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

// GetRxhead a
func (r *RegisterRxheadType) GetRxhead() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxheadFieldRxheadMask) >> RegisterRxheadFieldRxheadShift)
}

// RegisterQuicksentType a
type RegisterQuicksentType uint32

func (r *RegisterQuicksentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuicksentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterQuicksentType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterQuicksentType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7)&^mask)
}

func (r *RegisterQuicksentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuicksentFieldSinglesendnumShift = 0
	RegisterQuicksentFieldSinglesendnumMask  = 0x7
)

// GetSinglesendnum a
func (r *RegisterQuicksentType) GetSinglesendnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldSinglesendnumMask) >> RegisterQuicksentFieldSinglesendnumShift)
}

// SetSinglesendnum a
func (r *RegisterQuicksentType) SetSinglesendnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)|(uint32(value)<<RegisterQuicksentFieldSinglesendnumShift))
}

const (
	RegisterQuicksentFieldSinglesendenShift = 3
	RegisterQuicksentFieldSinglesendenMask  = 0x8
)

// GetSinglesenden a
func (r *RegisterQuicksentType) GetSinglesenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldSinglesendenMask) != 0
}

// SetSinglesenden a
//
// SetSinglesenden sets the field, leaving the other action fields of the register as they are.
func (r *RegisterQuicksentType) SetSinglesenden() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf7)|RegisterQuicksentFieldSinglesendenMask)
}

const (
	RegisterQuicksentFieldAlwayssendnumShift = 4
	RegisterQuicksentFieldAlwayssendnumMask  = 0x70
)

// GetAlwayssendnum a
func (r *RegisterQuicksentType) GetAlwayssendnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldAlwayssendnumMask) >> RegisterQuicksentFieldAlwayssendnumShift)
}

// SetAlwayssendnum a
func (r *RegisterQuicksentType) SetAlwayssendnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x87)|(uint32(value)<<RegisterQuicksentFieldAlwayssendnumShift))
}

const (
	RegisterQuicksentFieldAlwayssendenShift = 7
	RegisterQuicksentFieldAlwayssendenMask  = 0x80
)

// GetAlwayssenden a
func (r *RegisterQuicksentType) GetAlwayssenden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuicksentFieldAlwayssendenMask) != 0
}

// SetAlwayssenden a
func (r *RegisterQuicksentType) SetAlwayssenden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77)|RegisterQuicksentFieldAlwayssendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77)&^RegisterQuicksentFieldAlwayssendenMask)
	}
}

// RegisterRegq0word0Type a
type RegisterRegq0word0Type uint32

func (r *RegisterRegq0word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq0word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq0word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq0word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq0word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq0word0FieldSendq0word0Shift = 0
	RegisterRegq0word0FieldSendq0word0Mask  = 0xffffffff
)

// GetSendq0word0 a
func (r *RegisterRegq0word0Type) GetSendq0word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq0word0FieldSendq0word0Mask) >> RegisterRegq0word0FieldSendq0word0Shift)
}

// SetSendq0word0 a
func (r *RegisterRegq0word0Type) SetSendq0word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq0word0FieldSendq0word0Mask)|(uint32(value)<<RegisterRegq0word0FieldSendq0word0Shift))
}

// RegisterRegq0word1Type a
type RegisterRegq0word1Type uint32

func (r *RegisterRegq0word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq0word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq0word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq0word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq0word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq0word1FieldSendq0word1Shift = 0
	RegisterRegq0word1FieldSendq0word1Mask  = 0xffffffff
)

// GetSendq0word1 a
func (r *RegisterRegq0word1Type) GetSendq0word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq0word1FieldSendq0word1Mask) >> RegisterRegq0word1FieldSendq0word1Shift)
}

// SetSendq0word1 a
func (r *RegisterRegq0word1Type) SetSendq0word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq0word1FieldSendq0word1Mask)|(uint32(value)<<RegisterRegq0word1FieldSendq0word1Shift))
}

// RegisterRegq1word0Type a
type RegisterRegq1word0Type uint32

func (r *RegisterRegq1word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq1word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq1word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq1word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq1word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq1word0FieldSendq1word0Shift = 0
	RegisterRegq1word0FieldSendq1word0Mask  = 0xffffffff
)

// GetSendq1word0 a
func (r *RegisterRegq1word0Type) GetSendq1word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq1word0FieldSendq1word0Mask) >> RegisterRegq1word0FieldSendq1word0Shift)
}

// SetSendq1word0 a
func (r *RegisterRegq1word0Type) SetSendq1word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq1word0FieldSendq1word0Mask)|(uint32(value)<<RegisterRegq1word0FieldSendq1word0Shift))
}

// RegisterRegq1word1Type a
type RegisterRegq1word1Type uint32

func (r *RegisterRegq1word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq1word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq1word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq1word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq1word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq1word1FieldSendq1word1Shift = 0
	RegisterRegq1word1FieldSendq1word1Mask  = 0xffffffff
)

// GetSendq1word1 a
func (r *RegisterRegq1word1Type) GetSendq1word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq1word1FieldSendq1word1Mask) >> RegisterRegq1word1FieldSendq1word1Shift)
}

// SetSendq1word1 a
func (r *RegisterRegq1word1Type) SetSendq1word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq1word1FieldSendq1word1Mask)|(uint32(value)<<RegisterRegq1word1FieldSendq1word1Shift))
}

// RegisterRegq2word0Type a
type RegisterRegq2word0Type uint32

func (r *RegisterRegq2word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq2word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq2word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq2word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq2word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq2word0FieldSendq2word0Shift = 0
	RegisterRegq2word0FieldSendq2word0Mask  = 0xffffffff
)

// GetSendq2word0 a
func (r *RegisterRegq2word0Type) GetSendq2word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq2word0FieldSendq2word0Mask) >> RegisterRegq2word0FieldSendq2word0Shift)
}

// SetSendq2word0 a
func (r *RegisterRegq2word0Type) SetSendq2word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq2word0FieldSendq2word0Mask)|(uint32(value)<<RegisterRegq2word0FieldSendq2word0Shift))
}

// RegisterRegq2word1Type a
type RegisterRegq2word1Type uint32

func (r *RegisterRegq2word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq2word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq2word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq2word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq2word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq2word1FieldSendq2word1Shift = 0
	RegisterRegq2word1FieldSendq2word1Mask  = 0xffffffff
)

// GetSendq2word1 a
func (r *RegisterRegq2word1Type) GetSendq2word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq2word1FieldSendq2word1Mask) >> RegisterRegq2word1FieldSendq2word1Shift)
}

// SetSendq2word1 a
func (r *RegisterRegq2word1Type) SetSendq2word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq2word1FieldSendq2word1Mask)|(uint32(value)<<RegisterRegq2word1FieldSendq2word1Shift))
}

// RegisterRegq3word0Type a
type RegisterRegq3word0Type uint32

func (r *RegisterRegq3word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq3word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq3word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq3word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq3word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq3word0FieldSendq3word0Shift = 0
	RegisterRegq3word0FieldSendq3word0Mask  = 0xffffffff
)

// GetSendq3word0 a
func (r *RegisterRegq3word0Type) GetSendq3word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq3word0FieldSendq3word0Mask) >> RegisterRegq3word0FieldSendq3word0Shift)
}

// SetSendq3word0 a
func (r *RegisterRegq3word0Type) SetSendq3word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq3word0FieldSendq3word0Mask)|(uint32(value)<<RegisterRegq3word0FieldSendq3word0Shift))
}

// RegisterRegq3word1Type a
type RegisterRegq3word1Type uint32

func (r *RegisterRegq3word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq3word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq3word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq3word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq3word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq3word1FieldSendq3word1Shift = 0
	RegisterRegq3word1FieldSendq3word1Mask  = 0xffffffff
)

// GetSendq3word1 a
func (r *RegisterRegq3word1Type) GetSendq3word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq3word1FieldSendq3word1Mask) >> RegisterRegq3word1FieldSendq3word1Shift)
}

// SetSendq3word1 a
func (r *RegisterRegq3word1Type) SetSendq3word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq3word1FieldSendq3word1Mask)|(uint32(value)<<RegisterRegq3word1FieldSendq3word1Shift))
}

// RegisterRegq4word0Type a
type RegisterRegq4word0Type uint32

func (r *RegisterRegq4word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq4word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq4word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq4word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq4word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq4word0FieldSendq4word0Shift = 0
	RegisterRegq4word0FieldSendq4word0Mask  = 0xffffffff
)

// GetSendq4word0 a
func (r *RegisterRegq4word0Type) GetSendq4word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq4word0FieldSendq4word0Mask) >> RegisterRegq4word0FieldSendq4word0Shift)
}

// SetSendq4word0 a
func (r *RegisterRegq4word0Type) SetSendq4word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq4word0FieldSendq4word0Mask)|(uint32(value)<<RegisterRegq4word0FieldSendq4word0Shift))
}

// RegisterRegq4word1Type a
type RegisterRegq4word1Type uint32

func (r *RegisterRegq4word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq4word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq4word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq4word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq4word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq4word1FieldSendq4word1Shift = 0
	RegisterRegq4word1FieldSendq4word1Mask  = 0xffffffff
)

// GetSendq4word1 a
func (r *RegisterRegq4word1Type) GetSendq4word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq4word1FieldSendq4word1Mask) >> RegisterRegq4word1FieldSendq4word1Shift)
}

// SetSendq4word1 a
func (r *RegisterRegq4word1Type) SetSendq4word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq4word1FieldSendq4word1Mask)|(uint32(value)<<RegisterRegq4word1FieldSendq4word1Shift))
}

// RegisterRegq5word0Type a
type RegisterRegq5word0Type uint32

func (r *RegisterRegq5word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq5word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq5word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq5word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq5word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq5word0FieldSendq5word0Shift = 0
	RegisterRegq5word0FieldSendq5word0Mask  = 0xffffffff
)

// GetSendq5word0 a
func (r *RegisterRegq5word0Type) GetSendq5word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq5word0FieldSendq5word0Mask) >> RegisterRegq5word0FieldSendq5word0Shift)
}

// SetSendq5word0 a
func (r *RegisterRegq5word0Type) SetSendq5word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq5word0FieldSendq5word0Mask)|(uint32(value)<<RegisterRegq5word0FieldSendq5word0Shift))
}

// RegisterRegq5word1Type a
type RegisterRegq5word1Type uint32

func (r *RegisterRegq5word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq5word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq5word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq5word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq5word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq5word1FieldSendq5word1Shift = 0
	RegisterRegq5word1FieldSendq5word1Mask  = 0xffffffff
)

// GetSendq5word1 a
func (r *RegisterRegq5word1Type) GetSendq5word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq5word1FieldSendq5word1Mask) >> RegisterRegq5word1FieldSendq5word1Shift)
}

// SetSendq5word1 a
func (r *RegisterRegq5word1Type) SetSendq5word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq5word1FieldSendq5word1Mask)|(uint32(value)<<RegisterRegq5word1FieldSendq5word1Shift))
}

// RegisterRegq6word0Type a
type RegisterRegq6word0Type uint32

func (r *RegisterRegq6word0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq6word0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq6word0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq6word0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq6word0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq6word0FieldSendq6word0Shift = 0
	RegisterRegq6word0FieldSendq6word0Mask  = 0xffffffff
)

// GetSendq6word0 a
func (r *RegisterRegq6word0Type) GetSendq6word0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq6word0FieldSendq6word0Mask) >> RegisterRegq6word0FieldSendq6word0Shift)
}

// SetSendq6word0 a
func (r *RegisterRegq6word0Type) SetSendq6word0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq6word0FieldSendq6word0Mask)|(uint32(value)<<RegisterRegq6word0FieldSendq6word0Shift))
}

// RegisterRegq6word1Type a
type RegisterRegq6word1Type uint32

func (r *RegisterRegq6word1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegq6word1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegq6word1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegq6word1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegq6word1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegq6word1FieldSendq6word1Shift = 0
	RegisterRegq6word1FieldSendq6word1Mask  = 0xffffffff
)

// GetSendq6word1 a
func (r *RegisterRegq6word1Type) GetSendq6word1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegq6word1FieldSendq6word1Mask) >> RegisterRegq6word1FieldSendq6word1Shift)
}

// SetSendq6word1 a
func (r *RegisterRegq6word1Type) SetSendq6word1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegq6word1FieldSendq6word1Mask)|(uint32(value)<<RegisterRegq6word1FieldSendq6word1Shift))
}

// RegisterEscconf0Type a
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

// GetSeperchar a
func (r *RegisterEscconf0Type) GetSeperchar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSepercharMask) >> RegisterEscconf0FieldSepercharShift)
}

// SetSeperchar a
func (r *RegisterEscconf0Type) SetSeperchar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSepercharMask)|(uint32(value)<<RegisterEscconf0FieldSepercharShift))
}

const (
	RegisterEscconf0FieldSeperescchar0Shift = 8
	RegisterEscconf0FieldSeperescchar0Mask  = 0xff00
)

// GetSeperescchar0 a
func (r *RegisterEscconf0Type) GetSeperescchar0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSeperescchar0Mask) >> RegisterEscconf0FieldSeperescchar0Shift)
}

// SetSeperescchar0 a
func (r *RegisterEscconf0Type) SetSeperescchar0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSeperescchar0Mask)|(uint32(value)<<RegisterEscconf0FieldSeperescchar0Shift))
}

const (
	RegisterEscconf0FieldSeperescchar1Shift = 16
	RegisterEscconf0FieldSeperescchar1Mask  = 0xff0000
)

// GetSeperescchar1 a
func (r *RegisterEscconf0Type) GetSeperescchar1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf0FieldSeperescchar1Mask) >> RegisterEscconf0FieldSeperescchar1Shift)
}

// SetSeperescchar1 a
func (r *RegisterEscconf0Type) SetSeperescchar1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf0FieldSeperescchar1Mask)|(uint32(value)<<RegisterEscconf0FieldSeperescchar1Shift))
}

// RegisterEscconf1Type a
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

// GetEscseq0 a
func (r *RegisterEscconf1Type) GetEscseq0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0Mask) >> RegisterEscconf1FieldEscseq0Shift)
}

// SetEscseq0 a
func (r *RegisterEscconf1Type) SetEscseq0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0Shift))
}

const (
	RegisterEscconf1FieldEscseq0char0Shift = 8
	RegisterEscconf1FieldEscseq0char0Mask  = 0xff00
)

// GetEscseq0char0 a
func (r *RegisterEscconf1Type) GetEscseq0char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0char0Mask) >> RegisterEscconf1FieldEscseq0char0Shift)
}

// SetEscseq0char0 a
func (r *RegisterEscconf1Type) SetEscseq0char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0char0Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0char0Shift))
}

const (
	RegisterEscconf1FieldEscseq0char1Shift = 16
	RegisterEscconf1FieldEscseq0char1Mask  = 0xff0000
)

// GetEscseq0char1 a
func (r *RegisterEscconf1Type) GetEscseq0char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf1FieldEscseq0char1Mask) >> RegisterEscconf1FieldEscseq0char1Shift)
}

// SetEscseq0char1 a
func (r *RegisterEscconf1Type) SetEscseq0char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf1FieldEscseq0char1Mask)|(uint32(value)<<RegisterEscconf1FieldEscseq0char1Shift))
}

// RegisterEscconf2Type a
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

// GetEscseq1 a
func (r *RegisterEscconf2Type) GetEscseq1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1Mask) >> RegisterEscconf2FieldEscseq1Shift)
}

// SetEscseq1 a
func (r *RegisterEscconf2Type) SetEscseq1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1Shift))
}

const (
	RegisterEscconf2FieldEscseq1char0Shift = 8
	RegisterEscconf2FieldEscseq1char0Mask  = 0xff00
)

// GetEscseq1char0 a
func (r *RegisterEscconf2Type) GetEscseq1char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1char0Mask) >> RegisterEscconf2FieldEscseq1char0Shift)
}

// SetEscseq1char0 a
func (r *RegisterEscconf2Type) SetEscseq1char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1char0Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1char0Shift))
}

const (
	RegisterEscconf2FieldEscseq1char1Shift = 16
	RegisterEscconf2FieldEscseq1char1Mask  = 0xff0000
)

// GetEscseq1char1 a
func (r *RegisterEscconf2Type) GetEscseq1char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf2FieldEscseq1char1Mask) >> RegisterEscconf2FieldEscseq1char1Shift)
}

// SetEscseq1char1 a
func (r *RegisterEscconf2Type) SetEscseq1char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf2FieldEscseq1char1Mask)|(uint32(value)<<RegisterEscconf2FieldEscseq1char1Shift))
}

// RegisterEscconf3Type a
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

// GetEscseq2 a
func (r *RegisterEscconf3Type) GetEscseq2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2Mask) >> RegisterEscconf3FieldEscseq2Shift)
}

// SetEscseq2 a
func (r *RegisterEscconf3Type) SetEscseq2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2Shift))
}

const (
	RegisterEscconf3FieldEscseq2char0Shift = 8
	RegisterEscconf3FieldEscseq2char0Mask  = 0xff00
)

// GetEscseq2char0 a
func (r *RegisterEscconf3Type) GetEscseq2char0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2char0Mask) >> RegisterEscconf3FieldEscseq2char0Shift)
}

// SetEscseq2char0 a
func (r *RegisterEscconf3Type) SetEscseq2char0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2char0Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2char0Shift))
}

const (
	RegisterEscconf3FieldEscseq2char1Shift = 16
	RegisterEscconf3FieldEscseq2char1Mask  = 0xff0000
)

// GetEscseq2char1 a
func (r *RegisterEscconf3Type) GetEscseq2char1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscconf3FieldEscseq2char1Mask) >> RegisterEscconf3FieldEscseq2char1Shift)
}

// SetEscseq2char1 a
func (r *RegisterEscconf3Type) SetEscseq2char1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscconf3FieldEscseq2char1Mask)|(uint32(value)<<RegisterEscconf3FieldEscseq2char1Shift))
}

// RegisterPktthresType a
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

// GetPktthrs a
func (r *RegisterPktthresType) GetPktthrs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPktthresFieldPktthrsMask) >> RegisterPktthresFieldPktthrsShift)
}

// SetPktthrs a
func (r *RegisterPktthresType) SetPktthrs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPktthresFieldPktthrsMask)|(uint32(value)<<RegisterPktthresFieldPktthrsShift))
}

// RegisterDateType a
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

// GetDate a
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate a
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
