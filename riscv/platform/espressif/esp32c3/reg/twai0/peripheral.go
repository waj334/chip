//go:build riscv && rv32 && rv32imc && esp32c3

package twai0

import (
	"unsafe"
	"volatile"
)

var (
	Twai0 = (*_twai0)(unsafe.Pointer(uintptr(0x6002b000)))
)

type _twai0 struct {
	Mode            RegisterModeType
	Cmd             RegisterCmdType
	Status          RegisterStatusType
	Intraw          RegisterIntrawType
	Intena          RegisterIntenaType
	_               [4]byte
	Bustiming0      RegisterBustiming0Type
	Bustiming1      RegisterBustiming1Type
	_               [12]byte
	Arblostcap      RegisterArblostcapType
	Errcodecap      RegisterErrcodecapType
	Errwarninglimit RegisterErrwarninglimitType
	Rxerrcnt        RegisterRxerrcntType
	Txerrcnt        RegisterTxerrcntType
	Data0           RegisterData0Type
	Data1           RegisterData1Type
	Data2           RegisterData2Type
	Data3           RegisterData3Type
	Data4           RegisterData4Type
	Data5           RegisterData5Type
	Data6           RegisterData6Type
	Data7           RegisterData7Type
	Data8           RegisterData8Type
	Data9           RegisterData9Type
	Data10          RegisterData10Type
	Data11          RegisterData11Type
	Data12          RegisterData12Type
	Rxmessagecnt    RegisterRxmessagecntType
	_               [4]byte
	Clockdivider    RegisterClockdividerType
}

// RegisterModeType Mode Register
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModeFieldResetmodeShift = 0
	RegisterModeFieldResetmodeMask  = 0x1
)

// GetResetmode This bit is used to configure the operating mode of the TWAI Controller. 1: Reset mode; 0: Operating mode.
func (r *RegisterModeType) GetResetmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldResetmodeMask) != 0
}

// SetResetmode This bit is used to configure the operating mode of the TWAI Controller. 1: Reset mode; 0: Operating mode.
func (r *RegisterModeType) SetResetmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldResetmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldResetmodeMask)
	}
}

const (
	RegisterModeFieldListenonlymodeShift = 1
	RegisterModeFieldListenonlymodeMask  = 0x2
)

// GetListenonlymode 1: Listen only mode. In this mode the nodes will only receive messages from the bus, without generating the acknowledge signal nor updating the RX error counter.
func (r *RegisterModeType) GetListenonlymode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldListenonlymodeMask) != 0
}

// SetListenonlymode 1: Listen only mode. In this mode the nodes will only receive messages from the bus, without generating the acknowledge signal nor updating the RX error counter.
func (r *RegisterModeType) SetListenonlymode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldListenonlymodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldListenonlymodeMask)
	}
}

const (
	RegisterModeFieldSelftestmodeShift = 2
	RegisterModeFieldSelftestmodeMask  = 0x4
)

// GetSelftestmode 1: Self test mode. In this mode the TX nodes can perform a successful transmission without receiving the acknowledge signal. This mode is often used to test a single node with the self reception request command.
func (r *RegisterModeType) GetSelftestmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldSelftestmodeMask) != 0
}

// SetSelftestmode 1: Self test mode. In this mode the TX nodes can perform a successful transmission without receiving the acknowledge signal. This mode is often used to test a single node with the self reception request command.
func (r *RegisterModeType) SetSelftestmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldSelftestmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldSelftestmodeMask)
	}
}

const (
	RegisterModeFieldRxfiltermodeShift = 3
	RegisterModeFieldRxfiltermodeMask  = 0x8
)

// GetRxfiltermode This bit is used to configure the filter mode. 0: Dual filter mode; 1: Single filter mode.
func (r *RegisterModeType) GetRxfiltermode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldRxfiltermodeMask) != 0
}

// SetRxfiltermode This bit is used to configure the filter mode. 0: Dual filter mode; 1: Single filter mode.
func (r *RegisterModeType) SetRxfiltermode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldRxfiltermodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldRxfiltermodeMask)
	}
}

// RegisterCmdType Command Register
type RegisterCmdType uint32

func (r *RegisterCmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCmdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCmdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdFieldTxreqShift = 0
	RegisterCmdFieldTxreqMask  = 0x1
)

// SetTxreq Set the bit to 1 to allow the driving nodes start transmission.
//
// SetTxreq sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetTxreq() {
	volatile.StoreUint32((*uint32)(r), RegisterCmdFieldTxreqMask)
}

const (
	RegisterCmdFieldAborttxShift = 1
	RegisterCmdFieldAborttxMask  = 0x2
)

// SetAborttx Set the bit to 1 to cancel a pending transmission request.
//
// SetAborttx sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetAborttx() {
	volatile.StoreUint32((*uint32)(r), RegisterCmdFieldAborttxMask)
}

const (
	RegisterCmdFieldReleasebufShift = 2
	RegisterCmdFieldReleasebufMask  = 0x4
)

// SetReleasebuf Set the bit to 1 to release the RX buffer.
//
// SetReleasebuf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetReleasebuf() {
	volatile.StoreUint32((*uint32)(r), RegisterCmdFieldReleasebufMask)
}

const (
	RegisterCmdFieldClroverrunShift = 3
	RegisterCmdFieldClroverrunMask  = 0x8
)

// ClearClroverrun Set the bit to 1 to clear the data overrun status bit.
//
// ClearClroverrun clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) ClearClroverrun() {
	volatile.StoreUint32((*uint32)(r), RegisterCmdFieldClroverrunMask)
}

const (
	RegisterCmdFieldSelfrxreqShift = 4
	RegisterCmdFieldSelfrxreqMask  = 0x10
)

// SetSelfrxreq Self reception request command. Set the bit to 1 to allow a message be transmitted and received simultaneously.
//
// SetSelfrxreq sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetSelfrxreq() {
	volatile.StoreUint32((*uint32)(r), RegisterCmdFieldSelfrxreqMask)
}

// RegisterStatusType Status register
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldRxbufstShift = 0
	RegisterStatusFieldRxbufstMask  = 0x1
)

// GetRxbufst 1: The data in the RX buffer is not empty, with at least one received data packet.
func (r *RegisterStatusType) GetRxbufst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRxbufstMask) != 0
}

const (
	RegisterStatusFieldOverrunstShift = 1
	RegisterStatusFieldOverrunstMask  = 0x2
)

// GetOverrunst 1: The RX FIFO is full and data overrun has occurred.
func (r *RegisterStatusType) GetOverrunst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOverrunstMask) != 0
}

const (
	RegisterStatusFieldTxbufstShift = 2
	RegisterStatusFieldTxbufstMask  = 0x4
)

// GetTxbufst 1: The TX buffer is empty, the CPU may write a message into it.
func (r *RegisterStatusType) GetTxbufst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTxbufstMask) != 0
}

const (
	RegisterStatusFieldTxcompleteShift = 3
	RegisterStatusFieldTxcompleteMask  = 0x8
)

// GetTxcomplete 1: The TWAI controller has successfully received a packet from the bus.
func (r *RegisterStatusType) GetTxcomplete() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTxcompleteMask) != 0
}

const (
	RegisterStatusFieldRxstShift = 4
	RegisterStatusFieldRxstMask  = 0x10
)

// GetRxst 1: The TWAI Controller is receiving a message from the bus.
func (r *RegisterStatusType) GetRxst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRxstMask) != 0
}

const (
	RegisterStatusFieldTxstShift = 5
	RegisterStatusFieldTxstMask  = 0x20
)

// GetTxst 1: The TWAI Controller is transmitting a message to the bus.
func (r *RegisterStatusType) GetTxst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTxstMask) != 0
}

const (
	RegisterStatusFieldErrstShift = 6
	RegisterStatusFieldErrstMask  = 0x40
)

// GetErrst 1: At least one of the RX/TX error counter has reached or exceeded the value set in register TWAI_ERR_WARNING_LIMIT_REG.
func (r *RegisterStatusType) GetErrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldErrstMask) != 0
}

const (
	RegisterStatusFieldBusoffstShift = 7
	RegisterStatusFieldBusoffstMask  = 0x80
)

// GetBusoffst 1: In bus-off status, the TWAI Controller is no longer involved in bus activities.
func (r *RegisterStatusType) GetBusoffst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBusoffstMask) != 0
}

const (
	RegisterStatusFieldMissstShift = 8
	RegisterStatusFieldMissstMask  = 0x100
)

// GetMissst This bit reflects whether the data packet in the RX FIFO is complete. 1: The current packet is missing; 0: The current packet is complete
func (r *RegisterStatusType) GetMissst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldMissstMask) != 0
}

// RegisterIntrawType Interrupt Register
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
	RegisterIntrawFieldRxintstShift = 0
	RegisterIntrawFieldRxintstMask  = 0x1
)

// GetRxintst Receive interrupt. If this bit is set to 1, it indicates there are messages to be handled in the RX FIFO.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetRxintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxintstMask) != 0
}

const (
	RegisterIntrawFieldTxintstShift = 1
	RegisterIntrawFieldTxintstMask  = 0x2
)

// GetTxintst Transmit interrupt. If this bit is set to 1, it indicates the message transmitting mis- sion is finished and a new transmission is able to execute.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetTxintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxintstMask) != 0
}

const (
	RegisterIntrawFieldErrwarnintstShift = 2
	RegisterIntrawFieldErrwarnintstMask  = 0x4
)

// GetErrwarnintst Error warning interrupt. If this bit is set to 1, it indicates the error status signal and the bus-off status signal of Status register have changed (e.g., switched from 0 to 1 or from 1 to 0).
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetErrwarnintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldErrwarnintstMask) != 0
}

const (
	RegisterIntrawFieldOverrunintstShift = 3
	RegisterIntrawFieldOverrunintstMask  = 0x8
)

// GetOverrunintst Data overrun interrupt. If this bit is set to 1, it indicates a data overrun interrupt is generated in the RX FIFO.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetOverrunintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOverrunintstMask) != 0
}

const (
	RegisterIntrawFieldErrpassiveintstShift = 5
	RegisterIntrawFieldErrpassiveintstMask  = 0x20
)

// GetErrpassiveintst Error passive interrupt. If this bit is set to 1, it indicates the TWAI Controller is switched between error active status and error passive status due to the change of error counters.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetErrpassiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldErrpassiveintstMask) != 0
}

const (
	RegisterIntrawFieldArblostintstShift = 6
	RegisterIntrawFieldArblostintstMask  = 0x40
)

// GetArblostintst Arbitration lost interrupt. If this bit is set to 1, it indicates an arbitration lost interrupt is generated.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetArblostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldArblostintstMask) != 0
}

const (
	RegisterIntrawFieldBuserrintstShift = 7
	RegisterIntrawFieldBuserrintstMask  = 0x80
)

// GetBuserrintst Error interrupt. If this bit is set to 1, it indicates an error is detected on the bus.
//
// Reading the register clears Rxintst, Txintst, Errwarnintst, Overrunintst, Errpassiveintst, Arblostintst, Buserrintst.
func (r *RegisterIntrawType) GetBuserrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBuserrintstMask) != 0
}

// RegisterIntenaType Interrupt Enable Register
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
	RegisterIntenaFieldRxintenaShift = 0
	RegisterIntenaFieldRxintenaMask  = 0x1
)

// GetRxintena Set this bit to 1 to enable receive interrupt.
func (r *RegisterIntenaType) GetRxintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxintenaMask) != 0
}

// SetRxintena Set this bit to 1 to enable receive interrupt.
func (r *RegisterIntenaType) SetRxintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxintenaMask)
	}
}

const (
	RegisterIntenaFieldTxintenaShift = 1
	RegisterIntenaFieldTxintenaMask  = 0x2
)

// GetTxintena Set this bit to 1 to enable transmit interrupt.
func (r *RegisterIntenaType) GetTxintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxintenaMask) != 0
}

// SetTxintena Set this bit to 1 to enable transmit interrupt.
func (r *RegisterIntenaType) SetTxintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxintenaMask)
	}
}

const (
	RegisterIntenaFieldErrwarnintenaShift = 2
	RegisterIntenaFieldErrwarnintenaMask  = 0x4
)

// GetErrwarnintena Set this bit to 1 to enable error warning interrupt.
func (r *RegisterIntenaType) GetErrwarnintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldErrwarnintenaMask) != 0
}

// SetErrwarnintena Set this bit to 1 to enable error warning interrupt.
func (r *RegisterIntenaType) SetErrwarnintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldErrwarnintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldErrwarnintenaMask)
	}
}

const (
	RegisterIntenaFieldOverrunintenaShift = 3
	RegisterIntenaFieldOverrunintenaMask  = 0x8
)

// GetOverrunintena Set this bit to 1 to enable data overrun interrupt.
func (r *RegisterIntenaType) GetOverrunintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOverrunintenaMask) != 0
}

// SetOverrunintena Set this bit to 1 to enable data overrun interrupt.
func (r *RegisterIntenaType) SetOverrunintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOverrunintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOverrunintenaMask)
	}
}

const (
	RegisterIntenaFieldErrpassiveintenaShift = 5
	RegisterIntenaFieldErrpassiveintenaMask  = 0x20
)

// GetErrpassiveintena Set this bit to 1 to enable error passive interrupt.
func (r *RegisterIntenaType) GetErrpassiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldErrpassiveintenaMask) != 0
}

// SetErrpassiveintena Set this bit to 1 to enable error passive interrupt.
func (r *RegisterIntenaType) SetErrpassiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldErrpassiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldErrpassiveintenaMask)
	}
}

const (
	RegisterIntenaFieldArblostintenaShift = 6
	RegisterIntenaFieldArblostintenaMask  = 0x40
)

// GetArblostintena Set this bit to 1 to enable arbitration lost interrupt.
func (r *RegisterIntenaType) GetArblostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldArblostintenaMask) != 0
}

// SetArblostintena Set this bit to 1 to enable arbitration lost interrupt.
func (r *RegisterIntenaType) SetArblostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldArblostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldArblostintenaMask)
	}
}

const (
	RegisterIntenaFieldBuserrintenaShift = 7
	RegisterIntenaFieldBuserrintenaMask  = 0x80
)

// GetBuserrintena Set this bit to 1 to enable error interrupt.
func (r *RegisterIntenaType) GetBuserrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBuserrintenaMask) != 0
}

// SetBuserrintena Set this bit to 1 to enable error interrupt.
func (r *RegisterIntenaType) SetBuserrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldBuserrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldBuserrintenaMask)
	}
}

// RegisterBustiming0Type Bus Timing Register 0
type RegisterBustiming0Type uint32

func (r *RegisterBustiming0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBustiming0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBustiming0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBustiming0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBustiming0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBustiming0FieldBaudprescShift = 0
	RegisterBustiming0FieldBaudprescMask  = 0x3fff
)

// GetBaudpresc Baud Rate Prescaler, determines the frequency dividing ratio.
func (r *RegisterBustiming0Type) GetBaudpresc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBustiming0FieldBaudprescMask) >> RegisterBustiming0FieldBaudprescShift)
}

// SetBaudpresc Baud Rate Prescaler, determines the frequency dividing ratio.
func (r *RegisterBustiming0Type) SetBaudpresc(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBustiming0FieldBaudprescMask)|(uint32(value)<<RegisterBustiming0FieldBaudprescShift))
}

const (
	RegisterBustiming0FieldSyncjumpwidthShift = 14
	RegisterBustiming0FieldSyncjumpwidthMask  = 0xc000
)

// GetSyncjumpwidth Synchronization Jump Width (SJW), 1 \verb+~+ 14 Tq wide.
func (r *RegisterBustiming0Type) GetSyncjumpwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBustiming0FieldSyncjumpwidthMask) >> RegisterBustiming0FieldSyncjumpwidthShift)
}

// SetSyncjumpwidth Synchronization Jump Width (SJW), 1 \verb+~+ 14 Tq wide.
func (r *RegisterBustiming0Type) SetSyncjumpwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBustiming0FieldSyncjumpwidthMask)|(uint32(value)<<RegisterBustiming0FieldSyncjumpwidthShift))
}

// RegisterBustiming1Type Bus Timing Register 1
type RegisterBustiming1Type uint32

func (r *RegisterBustiming1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBustiming1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBustiming1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBustiming1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBustiming1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBustiming1FieldTimeseg1Shift = 0
	RegisterBustiming1FieldTimeseg1Mask  = 0xf
)

// GetTimeseg1 The width of PBS1.
func (r *RegisterBustiming1Type) GetTimeseg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBustiming1FieldTimeseg1Mask) >> RegisterBustiming1FieldTimeseg1Shift)
}

// SetTimeseg1 The width of PBS1.
func (r *RegisterBustiming1Type) SetTimeseg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBustiming1FieldTimeseg1Mask)|(uint32(value)<<RegisterBustiming1FieldTimeseg1Shift))
}

const (
	RegisterBustiming1FieldTimeseg2Shift = 4
	RegisterBustiming1FieldTimeseg2Mask  = 0x70
)

// GetTimeseg2 The width of PBS2.
func (r *RegisterBustiming1Type) GetTimeseg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBustiming1FieldTimeseg2Mask) >> RegisterBustiming1FieldTimeseg2Shift)
}

// SetTimeseg2 The width of PBS2.
func (r *RegisterBustiming1Type) SetTimeseg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBustiming1FieldTimeseg2Mask)|(uint32(value)<<RegisterBustiming1FieldTimeseg2Shift))
}

const (
	RegisterBustiming1FieldTimesampShift = 7
	RegisterBustiming1FieldTimesampMask  = 0x80
)

// GetTimesamp The number of sample points. 0: the bus is sampled once; 1: the bus is sampled three times
func (r *RegisterBustiming1Type) GetTimesamp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBustiming1FieldTimesampMask) != 0
}

// SetTimesamp The number of sample points. 0: the bus is sampled once; 1: the bus is sampled three times
func (r *RegisterBustiming1Type) SetTimesamp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBustiming1FieldTimesampMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBustiming1FieldTimesampMask)
	}
}

// RegisterArblostcapType Arbitration Lost Capture Register
type RegisterArblostcapType uint32

func (r *RegisterArblostcapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArblostcapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArblostcapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArblostcapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArblostcapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterArblostcapFieldArblostcapShift = 0
	RegisterArblostcapFieldArblostcapMask  = 0x1f
)

// GetArblostcap This register contains information about the bit position of lost arbitration.
func (r *RegisterArblostcapType) GetArblostcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArblostcapFieldArblostcapMask) >> RegisterArblostcapFieldArblostcapShift)
}

// RegisterErrcodecapType Error Code Capture Register
type RegisterErrcodecapType uint32

func (r *RegisterErrcodecapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErrcodecapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErrcodecapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErrcodecapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErrcodecapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErrcodecapFieldEccsegmentShift = 0
	RegisterErrcodecapFieldEccsegmentMask  = 0x1f
)

// GetEccsegment This register contains information about the location of errors, see Table 181 for details.
func (r *RegisterErrcodecapType) GetEccsegment() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterErrcodecapFieldEccsegmentMask) >> RegisterErrcodecapFieldEccsegmentShift)
}

const (
	RegisterErrcodecapFieldEccdirectionShift = 5
	RegisterErrcodecapFieldEccdirectionMask  = 0x20
)

// GetEccdirection This register contains information about transmission direction of the node when error occurs. 1: Error occurs when receiving a message; 0: Error occurs when transmitting a message
func (r *RegisterErrcodecapType) GetEccdirection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterErrcodecapFieldEccdirectionMask) != 0
}

const (
	RegisterErrcodecapFieldEcctypeShift = 6
	RegisterErrcodecapFieldEcctypeMask  = 0xc0
)

// GetEcctype This register contains information about error types: 00: bit error; 01: form error; 10: stuff error; 11: other type of error
func (r *RegisterErrcodecapType) GetEcctype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterErrcodecapFieldEcctypeMask) >> RegisterErrcodecapFieldEcctypeShift)
}

// RegisterErrwarninglimitType Error Warning Limit Register
type RegisterErrwarninglimitType uint32

func (r *RegisterErrwarninglimitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErrwarninglimitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErrwarninglimitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErrwarninglimitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErrwarninglimitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErrwarninglimitFieldErrwarninglimitShift = 0
	RegisterErrwarninglimitFieldErrwarninglimitMask  = 0xff
)

// GetErrwarninglimit Error warning threshold. In the case when any of a error counter value exceeds the threshold, or all the error counter values are below the threshold, an error warning interrupt will be triggered (given the enable signal is valid).
func (r *RegisterErrwarninglimitType) GetErrwarninglimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterErrwarninglimitFieldErrwarninglimitMask) >> RegisterErrwarninglimitFieldErrwarninglimitShift)
}

// SetErrwarninglimit Error warning threshold. In the case when any of a error counter value exceeds the threshold, or all the error counter values are below the threshold, an error warning interrupt will be triggered (given the enable signal is valid).
func (r *RegisterErrwarninglimitType) SetErrwarninglimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErrwarninglimitFieldErrwarninglimitMask)|(uint32(value)<<RegisterErrwarninglimitFieldErrwarninglimitShift))
}

// RegisterRxerrcntType Receive Error Counter Register
type RegisterRxerrcntType uint32

func (r *RegisterRxerrcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxerrcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxerrcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxerrcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxerrcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxerrcntFieldRxerrcntShift = 0
	RegisterRxerrcntFieldRxerrcntMask  = 0xff
)

// GetRxerrcnt The RX error counter register, reflects value changes under reception status.
func (r *RegisterRxerrcntType) GetRxerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxerrcntFieldRxerrcntMask) >> RegisterRxerrcntFieldRxerrcntShift)
}

// SetRxerrcnt The RX error counter register, reflects value changes under reception status.
func (r *RegisterRxerrcntType) SetRxerrcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxerrcntFieldRxerrcntMask)|(uint32(value)<<RegisterRxerrcntFieldRxerrcntShift))
}

// RegisterTxerrcntType Transmit Error Counter Register
type RegisterTxerrcntType uint32

func (r *RegisterTxerrcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxerrcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxerrcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxerrcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxerrcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxerrcntFieldTxerrcntShift = 0
	RegisterTxerrcntFieldTxerrcntMask  = 0xff
)

// GetTxerrcnt The TX error counter register, reflects value changes under transmission status.
func (r *RegisterTxerrcntType) GetTxerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxerrcntFieldTxerrcntMask) >> RegisterTxerrcntFieldTxerrcntShift)
}

// SetTxerrcnt The TX error counter register, reflects value changes under transmission status.
func (r *RegisterTxerrcntType) SetTxerrcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxerrcntFieldTxerrcntMask)|(uint32(value)<<RegisterTxerrcntFieldTxerrcntShift))
}

// RegisterData0Type Data register 0
type RegisterData0Type uint32

func (r *RegisterData0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData0FieldTxbyte0Shift = 0
	RegisterData0FieldTxbyte0Mask  = 0xff
)

// GetTxbyte0 In reset mode, it is acceptance code register 0 with R/W Permission. In operation mode, it stores the 0th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData0Type) GetTxbyte0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData0FieldTxbyte0Mask) >> RegisterData0FieldTxbyte0Shift)
}

// SetTxbyte0 In reset mode, it is acceptance code register 0 with R/W Permission. In operation mode, it stores the 0th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData0Type) SetTxbyte0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData0FieldTxbyte0Mask)|(uint32(value)<<RegisterData0FieldTxbyte0Shift))
}

// RegisterData1Type Data register 1
type RegisterData1Type uint32

func (r *RegisterData1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData1FieldTxbyte1Shift = 0
	RegisterData1FieldTxbyte1Mask  = 0xff
)

// GetTxbyte1 In reset mode, it is acceptance code register 1 with R/W Permission. In operation mode, it stores the 1st byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData1Type) GetTxbyte1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData1FieldTxbyte1Mask) >> RegisterData1FieldTxbyte1Shift)
}

// SetTxbyte1 In reset mode, it is acceptance code register 1 with R/W Permission. In operation mode, it stores the 1st byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData1Type) SetTxbyte1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData1FieldTxbyte1Mask)|(uint32(value)<<RegisterData1FieldTxbyte1Shift))
}

// RegisterData2Type Data register 2
type RegisterData2Type uint32

func (r *RegisterData2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData2FieldTxbyte2Shift = 0
	RegisterData2FieldTxbyte2Mask  = 0xff
)

// GetTxbyte2 In reset mode, it is acceptance code register 2 with R/W Permission. In operation mode, it stores the 2nd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData2Type) GetTxbyte2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData2FieldTxbyte2Mask) >> RegisterData2FieldTxbyte2Shift)
}

// SetTxbyte2 In reset mode, it is acceptance code register 2 with R/W Permission. In operation mode, it stores the 2nd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData2Type) SetTxbyte2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData2FieldTxbyte2Mask)|(uint32(value)<<RegisterData2FieldTxbyte2Shift))
}

// RegisterData3Type Data register 3
type RegisterData3Type uint32

func (r *RegisterData3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData3FieldTxbyte3Shift = 0
	RegisterData3FieldTxbyte3Mask  = 0xff
)

// GetTxbyte3 In reset mode, it is acceptance code register 3 with R/W Permission. In operation mode, it stores the 3rd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData3Type) GetTxbyte3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData3FieldTxbyte3Mask) >> RegisterData3FieldTxbyte3Shift)
}

// SetTxbyte3 In reset mode, it is acceptance code register 3 with R/W Permission. In operation mode, it stores the 3rd byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData3Type) SetTxbyte3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData3FieldTxbyte3Mask)|(uint32(value)<<RegisterData3FieldTxbyte3Shift))
}

// RegisterData4Type Data register 4
type RegisterData4Type uint32

func (r *RegisterData4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData4FieldTxbyte4Shift = 0
	RegisterData4FieldTxbyte4Mask  = 0xff
)

// GetTxbyte4 In reset mode, it is acceptance code register 4 with R/W Permission. In operation mode, it stores the 4th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData4Type) GetTxbyte4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData4FieldTxbyte4Mask) >> RegisterData4FieldTxbyte4Shift)
}

// SetTxbyte4 In reset mode, it is acceptance code register 4 with R/W Permission. In operation mode, it stores the 4th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData4Type) SetTxbyte4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData4FieldTxbyte4Mask)|(uint32(value)<<RegisterData4FieldTxbyte4Shift))
}

// RegisterData5Type Data register 5
type RegisterData5Type uint32

func (r *RegisterData5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData5FieldTxbyte5Shift = 0
	RegisterData5FieldTxbyte5Mask  = 0xff
)

// GetTxbyte5 In reset mode, it is acceptance code register 5 with R/W Permission. In operation mode, it stores the 5th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData5Type) GetTxbyte5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData5FieldTxbyte5Mask) >> RegisterData5FieldTxbyte5Shift)
}

// SetTxbyte5 In reset mode, it is acceptance code register 5 with R/W Permission. In operation mode, it stores the 5th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData5Type) SetTxbyte5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData5FieldTxbyte5Mask)|(uint32(value)<<RegisterData5FieldTxbyte5Shift))
}

// RegisterData6Type Data register 6
type RegisterData6Type uint32

func (r *RegisterData6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData6FieldTxbyte6Shift = 0
	RegisterData6FieldTxbyte6Mask  = 0xff
)

// GetTxbyte6 In reset mode, it is acceptance code register 6 with R/W Permission. In operation mode, it stores the 6th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData6Type) GetTxbyte6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData6FieldTxbyte6Mask) >> RegisterData6FieldTxbyte6Shift)
}

// SetTxbyte6 In reset mode, it is acceptance code register 6 with R/W Permission. In operation mode, it stores the 6th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData6Type) SetTxbyte6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData6FieldTxbyte6Mask)|(uint32(value)<<RegisterData6FieldTxbyte6Shift))
}

// RegisterData7Type Data register 7
type RegisterData7Type uint32

func (r *RegisterData7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData7FieldTxbyte7Shift = 0
	RegisterData7FieldTxbyte7Mask  = 0xff
)

// GetTxbyte7 In reset mode, it is acceptance code register 7 with R/W Permission. In operation mode, it stores the 7th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData7Type) GetTxbyte7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData7FieldTxbyte7Mask) >> RegisterData7FieldTxbyte7Shift)
}

// SetTxbyte7 In reset mode, it is acceptance code register 7 with R/W Permission. In operation mode, it stores the 7th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData7Type) SetTxbyte7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData7FieldTxbyte7Mask)|(uint32(value)<<RegisterData7FieldTxbyte7Shift))
}

// RegisterData8Type Data register 8
type RegisterData8Type uint32

func (r *RegisterData8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData8FieldTxbyte8Shift = 0
	RegisterData8FieldTxbyte8Mask  = 0xff
)

// GetTxbyte8 In operation mode, it stores the 8th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData8Type) GetTxbyte8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData8FieldTxbyte8Mask) >> RegisterData8FieldTxbyte8Shift)
}

// SetTxbyte8 In operation mode, it stores the 8th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData8Type) SetTxbyte8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData8FieldTxbyte8Mask)|(uint32(value)<<RegisterData8FieldTxbyte8Shift))
}

// RegisterData9Type Data register 9
type RegisterData9Type uint32

func (r *RegisterData9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData9FieldTxbyte9Shift = 0
	RegisterData9FieldTxbyte9Mask  = 0xff
)

// GetTxbyte9 In operation mode, it stores the 9th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData9Type) GetTxbyte9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData9FieldTxbyte9Mask) >> RegisterData9FieldTxbyte9Shift)
}

// SetTxbyte9 In operation mode, it stores the 9th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData9Type) SetTxbyte9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData9FieldTxbyte9Mask)|(uint32(value)<<RegisterData9FieldTxbyte9Shift))
}

// RegisterData10Type Data register 10
type RegisterData10Type uint32

func (r *RegisterData10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData10FieldTxbyte10Shift = 0
	RegisterData10FieldTxbyte10Mask  = 0xff
)

// GetTxbyte10 In operation mode, it stores the 10th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData10Type) GetTxbyte10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData10FieldTxbyte10Mask) >> RegisterData10FieldTxbyte10Shift)
}

// SetTxbyte10 In operation mode, it stores the 10th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData10Type) SetTxbyte10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData10FieldTxbyte10Mask)|(uint32(value)<<RegisterData10FieldTxbyte10Shift))
}

// RegisterData11Type Data register 11
type RegisterData11Type uint32

func (r *RegisterData11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData11FieldTxbyte11Shift = 0
	RegisterData11FieldTxbyte11Mask  = 0xff
)

// GetTxbyte11 In operation mode, it stores the 11th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData11Type) GetTxbyte11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData11FieldTxbyte11Mask) >> RegisterData11FieldTxbyte11Shift)
}

// SetTxbyte11 In operation mode, it stores the 11th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData11Type) SetTxbyte11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData11FieldTxbyte11Mask)|(uint32(value)<<RegisterData11FieldTxbyte11Shift))
}

// RegisterData12Type Data register 12
type RegisterData12Type uint32

func (r *RegisterData12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterData12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterData12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterData12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterData12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterData12FieldTxbyte12Shift = 0
	RegisterData12FieldTxbyte12Mask  = 0xff
)

// GetTxbyte12 In operation mode, it stores the 12th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData12Type) GetTxbyte12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterData12FieldTxbyte12Mask) >> RegisterData12FieldTxbyte12Shift)
}

// SetTxbyte12 In operation mode, it stores the 12th byte of the data to be transmitted or received. In operation mode, writing writes to the transmit buffer while reading reads from the receive buffer.
func (r *RegisterData12Type) SetTxbyte12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterData12FieldTxbyte12Mask)|(uint32(value)<<RegisterData12FieldTxbyte12Shift))
}

// RegisterRxmessagecntType Receive Message Counter Register
type RegisterRxmessagecntType uint32

func (r *RegisterRxmessagecntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxmessagecntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxmessagecntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxmessagecntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxmessagecntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxmessagecntFieldRxmessagecounterShift = 0
	RegisterRxmessagecntFieldRxmessagecounterMask  = 0x7f
)

// GetRxmessagecounter This register reflects the number of messages available within the RX FIFO.
func (r *RegisterRxmessagecntType) GetRxmessagecounter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxmessagecntFieldRxmessagecounterMask) >> RegisterRxmessagecntFieldRxmessagecounterShift)
}

// RegisterClockdividerType Clock Divider register
type RegisterClockdividerType uint32

func (r *RegisterClockdividerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockdividerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockdividerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockdividerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockdividerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockdividerFieldCdShift = 0
	RegisterClockdividerFieldCdMask  = 0xff
)

// GetCd These bits are used to configure frequency dividing coefficients of the external CLKOUT pin.
func (r *RegisterClockdividerType) GetCd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClockdividerFieldCdMask) >> RegisterClockdividerFieldCdShift)
}

// SetCd These bits are used to configure frequency dividing coefficients of the external CLKOUT pin.
func (r *RegisterClockdividerType) SetCd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClockdividerFieldCdMask)|(uint32(value)<<RegisterClockdividerFieldCdShift))
}

const (
	RegisterClockdividerFieldClockoffShift = 8
	RegisterClockdividerFieldClockoffMask  = 0x100
)

// GetClockoff This bit can be configured under reset mode. 1: Disable the external CLKOUT pin; 0: Enable the external CLKOUT pin
func (r *RegisterClockdividerType) GetClockoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockdividerFieldClockoffMask) != 0
}

// SetClockoff This bit can be configured under reset mode. 1: Disable the external CLKOUT pin; 0: Enable the external CLKOUT pin
func (r *RegisterClockdividerType) SetClockoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockdividerFieldClockoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockdividerFieldClockoffMask)
	}
}
