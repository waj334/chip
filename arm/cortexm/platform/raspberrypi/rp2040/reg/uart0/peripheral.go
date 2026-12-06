//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package uart0

import (
	"unsafe"
	"volatile"
)

var (
	Uart0 = (*_uart0)(unsafe.Pointer(uintptr(0x40034000)))
	Uart1 = (*_uart0)(unsafe.Pointer(uintptr(0x40038000)))

	Instances = [2]*_uart0{
		Uart0,
		Uart1,
	}
)

type _uart0 struct {
	Uartdr        RegisterUartdrType
	Uartrsr       RegisterUartrsrType
	_             [16]byte
	Uartfr        RegisterUartfrType
	_             [4]byte
	Uartilpr      RegisterUartilprType
	Uartibrd      RegisterUartibrdType
	Uartfbrd      RegisterUartfbrdType
	Uartlcrh      RegisterUartlcrhType
	Uartcr        RegisterUartcrType
	Uartifls      RegisterUartiflsType
	Uartimsc      RegisterUartimscType
	Uartris       RegisterUartrisType
	Uartmis       RegisterUartmisType
	Uarticr       RegisterUarticrType
	Uartdmacr     RegisterUartdmacrType
	_             [3988]byte
	Uartperiphid0 RegisterUartperiphid0Type
	Uartperiphid1 RegisterUartperiphid1Type
	Uartperiphid2 RegisterUartperiphid2Type
	Uartperiphid3 RegisterUartperiphid3Type
	Uartpcellid0  RegisterUartpcellid0Type
	Uartpcellid1  RegisterUartpcellid1Type
	Uartpcellid2  RegisterUartpcellid2Type
	Uartpcellid3  RegisterUartpcellid3Type
}

// RegisterUartdrType Data Register, UARTDR
type RegisterUartdrType uint32

func (r *RegisterUartdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartdrFieldDataShift = 0
	RegisterUartdrFieldDataMask  = 0xff
)

// GetData Receive (read) data character. Transmit (write) data character.
func (r *RegisterUartdrType) GetData() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartdrFieldDataMask) >> RegisterUartdrFieldDataShift)
}

// SetData Receive (read) data character. Transmit (write) data character.
func (r *RegisterUartdrType) SetData(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartdrFieldDataMask)|(uint32(value)<<RegisterUartdrFieldDataShift))
}

const (
	RegisterUartdrFieldFeShift = 8
	RegisterUartdrFieldFeMask  = 0x100
)

// GetFe Framing error. When set to 1, it indicates that the received character did not have a valid stop bit (a valid stop bit is 1). In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartdrType) GetFe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdrFieldFeMask) != 0
}

const (
	RegisterUartdrFieldPeShift = 9
	RegisterUartdrFieldPeMask  = 0x200
)

// GetPe Parity error. When set to 1, it indicates that the parity of the received data character does not match the parity that the EPS and SPS bits in the Line Control Register, UARTLCR_H. In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartdrType) GetPe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdrFieldPeMask) != 0
}

const (
	RegisterUartdrFieldBeShift = 10
	RegisterUartdrFieldBeMask  = 0x400
)

// GetBe Break error. This bit is set to 1 if a break condition was detected, indicating that the received data input was held LOW for longer than a full-word transmission time (defined as start, data, parity and stop bits). In FIFO mode, this error is associated with the character at the top of the FIFO. When a break occurs, only one 0 character is loaded into the FIFO. The next character is only enabled after the receive data input goes to a 1 (marking state), and the next valid start bit is received.
func (r *RegisterUartdrType) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdrFieldBeMask) != 0
}

const (
	RegisterUartdrFieldOeShift = 11
	RegisterUartdrFieldOeMask  = 0x800
)

// GetOe Overrun error. This bit is set to 1 if data is received and the receive FIFO is already full. This is cleared to 0 once there is an empty space in the FIFO and a new character can be written to it.
func (r *RegisterUartdrType) GetOe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdrFieldOeMask) != 0
}

// RegisterUartrsrType Receive Status Register/Error Clear Register, UARTRSR/UARTECR
type RegisterUartrsrType uint32

func (r *RegisterUartrsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartrsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartrsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartrsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartrsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartrsrFieldFeShift = 0
	RegisterUartrsrFieldFeMask  = 0x1
)

// GetFe Framing error. When set to 1, it indicates that the received character did not have a valid stop bit (a valid stop bit is 1). This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartrsrType) GetFe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrsrFieldFeMask) != 0
}

// SetFe Framing error. When set to 1, it indicates that the received character did not have a valid stop bit (a valid stop bit is 1). This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartrsrType) SetFe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartrsrFieldFeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartrsrFieldFeMask)
	}
}

const (
	RegisterUartrsrFieldPeShift = 1
	RegisterUartrsrFieldPeMask  = 0x2
)

// GetPe Parity error. When set to 1, it indicates that the parity of the received data character does not match the parity that the EPS and SPS bits in the Line Control Register, UARTLCR_H. This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartrsrType) GetPe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrsrFieldPeMask) != 0
}

// SetPe Parity error. When set to 1, it indicates that the parity of the received data character does not match the parity that the EPS and SPS bits in the Line Control Register, UARTLCR_H. This bit is cleared to 0 by a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO.
func (r *RegisterUartrsrType) SetPe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartrsrFieldPeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartrsrFieldPeMask)
	}
}

const (
	RegisterUartrsrFieldBeShift = 2
	RegisterUartrsrFieldBeMask  = 0x4
)

// GetBe Break error. This bit is set to 1 if a break condition was detected, indicating that the received data input was held LOW for longer than a full-word transmission time (defined as start, data, parity, and stop bits). This bit is cleared to 0 after a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO. When a break occurs, only one 0 character is loaded into the FIFO. The next character is only enabled after the receive data input goes to a 1 (marking state) and the next valid start bit is received.
func (r *RegisterUartrsrType) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrsrFieldBeMask) != 0
}

// SetBe Break error. This bit is set to 1 if a break condition was detected, indicating that the received data input was held LOW for longer than a full-word transmission time (defined as start, data, parity, and stop bits). This bit is cleared to 0 after a write to UARTECR. In FIFO mode, this error is associated with the character at the top of the FIFO. When a break occurs, only one 0 character is loaded into the FIFO. The next character is only enabled after the receive data input goes to a 1 (marking state) and the next valid start bit is received.
func (r *RegisterUartrsrType) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartrsrFieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartrsrFieldBeMask)
	}
}

const (
	RegisterUartrsrFieldOeShift = 3
	RegisterUartrsrFieldOeMask  = 0x8
)

// GetOe Overrun error. This bit is set to 1 if data is received and the FIFO is already full. This bit is cleared to 0 by a write to UARTECR. The FIFO contents remain valid because no more data is written when the FIFO is full, only the contents of the shift register are overwritten. The CPU must now read the data, to empty the FIFO.
func (r *RegisterUartrsrType) GetOe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrsrFieldOeMask) != 0
}

// SetOe Overrun error. This bit is set to 1 if data is received and the FIFO is already full. This bit is cleared to 0 by a write to UARTECR. The FIFO contents remain valid because no more data is written when the FIFO is full, only the contents of the shift register are overwritten. The CPU must now read the data, to empty the FIFO.
func (r *RegisterUartrsrType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartrsrFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartrsrFieldOeMask)
	}
}

// RegisterUartfrType Flag Register, UARTFR
type RegisterUartfrType uint32

func (r *RegisterUartfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartfrFieldCtsShift = 0
	RegisterUartfrFieldCtsMask  = 0x1
)

// GetCts Clear to send. This bit is the complement of the UART clear to send, nUARTCTS, modem status input. That is, the bit is 1 when nUARTCTS is LOW.
func (r *RegisterUartfrType) GetCts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldCtsMask) != 0
}

const (
	RegisterUartfrFieldDsrShift = 1
	RegisterUartfrFieldDsrMask  = 0x2
)

// GetDsr Data set ready. This bit is the complement of the UART data set ready, nUARTDSR, modem status input. That is, the bit is 1 when nUARTDSR is LOW.
func (r *RegisterUartfrType) GetDsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldDsrMask) != 0
}

const (
	RegisterUartfrFieldDcdShift = 2
	RegisterUartfrFieldDcdMask  = 0x4
)

// GetDcd Data carrier detect. This bit is the complement of the UART data carrier detect, nUARTDCD, modem status input. That is, the bit is 1 when nUARTDCD is LOW.
func (r *RegisterUartfrType) GetDcd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldDcdMask) != 0
}

const (
	RegisterUartfrFieldBusyShift = 3
	RegisterUartfrFieldBusyMask  = 0x8
)

// GetBusy UART busy. If this bit is set to 1, the UART is busy transmitting data. This bit remains set until the complete byte, including all the stop bits, has been sent from the shift register. This bit is set as soon as the transmit FIFO becomes non-empty, regardless of whether the UART is enabled or not.
func (r *RegisterUartfrType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldBusyMask) != 0
}

const (
	RegisterUartfrFieldRxfeShift = 4
	RegisterUartfrFieldRxfeMask  = 0x10
)

// GetRxfe Receive FIFO empty. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the receive holding register is empty. If the FIFO is enabled, the RXFE bit is set when the receive FIFO is empty.
func (r *RegisterUartfrType) GetRxfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldRxfeMask) != 0
}

const (
	RegisterUartfrFieldTxffShift = 5
	RegisterUartfrFieldTxffMask  = 0x20
)

// GetTxff Transmit FIFO full. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the transmit holding register is full. If the FIFO is enabled, the TXFF bit is set when the transmit FIFO is full.
func (r *RegisterUartfrType) GetTxff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldTxffMask) != 0
}

const (
	RegisterUartfrFieldRxffShift = 6
	RegisterUartfrFieldRxffMask  = 0x40
)

// GetRxff Receive FIFO full. The meaning of this bit depends on the state of the FEN bit in the UARTLCR_H Register. If the FIFO is disabled, this bit is set when the receive holding register is full. If the FIFO is enabled, the RXFF bit is set when the receive FIFO is full.
func (r *RegisterUartfrType) GetRxff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldRxffMask) != 0
}

const (
	RegisterUartfrFieldTxfeShift = 7
	RegisterUartfrFieldTxfeMask  = 0x80
)

// GetTxfe Transmit FIFO empty. The meaning of this bit depends on the state of the FEN bit in the Line Control Register, UARTLCR_H. If the FIFO is disabled, this bit is set when the transmit holding register is empty. If the FIFO is enabled, the TXFE bit is set when the transmit FIFO is empty. This bit does not indicate if there is data in the transmit shift register.
func (r *RegisterUartfrType) GetTxfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldTxfeMask) != 0
}

const (
	RegisterUartfrFieldRiShift = 8
	RegisterUartfrFieldRiMask  = 0x100
)

// GetRi Ring indicator. This bit is the complement of the UART ring indicator, nUARTRI, modem status input. That is, the bit is 1 when nUARTRI is LOW.
func (r *RegisterUartfrType) GetRi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartfrFieldRiMask) != 0
}

// RegisterUartilprType IrDA Low-Power Counter Register, UARTILPR
type RegisterUartilprType uint32

func (r *RegisterUartilprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartilprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartilprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartilprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartilprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartilprFieldIlpdvsrShift = 0
	RegisterUartilprFieldIlpdvsrMask  = 0xff
)

// GetIlpdvsr 8-bit low-power divisor value. These bits are cleared to 0 at reset.
func (r *RegisterUartilprType) GetIlpdvsr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartilprFieldIlpdvsrMask) >> RegisterUartilprFieldIlpdvsrShift)
}

// SetIlpdvsr 8-bit low-power divisor value. These bits are cleared to 0 at reset.
func (r *RegisterUartilprType) SetIlpdvsr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartilprFieldIlpdvsrMask)|(uint32(value)<<RegisterUartilprFieldIlpdvsrShift))
}

// RegisterUartibrdType Integer Baud Rate Register, UARTIBRD
type RegisterUartibrdType uint32

func (r *RegisterUartibrdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartibrdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartibrdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartibrdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartibrdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartibrdFieldBauddivintShift = 0
	RegisterUartibrdFieldBauddivintMask  = 0xffff
)

// GetBauddivint The integer baud rate divisor. These bits are cleared to 0 on reset.
func (r *RegisterUartibrdType) GetBauddivint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUartibrdFieldBauddivintMask) >> RegisterUartibrdFieldBauddivintShift)
}

// SetBauddivint The integer baud rate divisor. These bits are cleared to 0 on reset.
func (r *RegisterUartibrdType) SetBauddivint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartibrdFieldBauddivintMask)|(uint32(value)<<RegisterUartibrdFieldBauddivintShift))
}

// RegisterUartfbrdType Fractional Baud Rate Register, UARTFBRD
type RegisterUartfbrdType uint32

func (r *RegisterUartfbrdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartfbrdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartfbrdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartfbrdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartfbrdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartfbrdFieldBauddivfracShift = 0
	RegisterUartfbrdFieldBauddivfracMask  = 0x3f
)

// GetBauddivfrac The fractional baud rate divisor. These bits are cleared to 0 on reset.
func (r *RegisterUartfbrdType) GetBauddivfrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartfbrdFieldBauddivfracMask) >> RegisterUartfbrdFieldBauddivfracShift)
}

// SetBauddivfrac The fractional baud rate divisor. These bits are cleared to 0 on reset.
func (r *RegisterUartfbrdType) SetBauddivfrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartfbrdFieldBauddivfracMask)|(uint32(value)<<RegisterUartfbrdFieldBauddivfracShift))
}

// RegisterUartlcrhType Line Control Register, UARTLCR_H
type RegisterUartlcrhType uint32

func (r *RegisterUartlcrhType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartlcrhType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartlcrhType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartlcrhType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartlcrhType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartlcrhFieldBrkShift = 0
	RegisterUartlcrhFieldBrkMask  = 0x1
)

// GetBrk Send break. If this bit is set to 1, a low-level is continually output on the UARTTXD output, after completing transmission of the current character. For the proper execution of the break command, the software must set this bit for at least two complete frames. For normal use, this bit must be cleared to 0.
func (r *RegisterUartlcrhType) GetBrk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldBrkMask) != 0
}

// SetBrk Send break. If this bit is set to 1, a low-level is continually output on the UARTTXD output, after completing transmission of the current character. For the proper execution of the break command, the software must set this bit for at least two complete frames. For normal use, this bit must be cleared to 0.
func (r *RegisterUartlcrhType) SetBrk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldBrkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldBrkMask)
	}
}

const (
	RegisterUartlcrhFieldPenShift = 1
	RegisterUartlcrhFieldPenMask  = 0x2
)

// GetPen Parity enable: 0 = parity is disabled and no parity bit added to the data frame 1 = parity checking and generation is enabled.
func (r *RegisterUartlcrhType) GetPen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldPenMask) != 0
}

// SetPen Parity enable: 0 = parity is disabled and no parity bit added to the data frame 1 = parity checking and generation is enabled.
func (r *RegisterUartlcrhType) SetPen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldPenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldPenMask)
	}
}

const (
	RegisterUartlcrhFieldEpsShift = 2
	RegisterUartlcrhFieldEpsMask  = 0x4
)

// GetEps Even parity select. Controls the type of parity the UART uses during transmission and reception: 0 = odd parity. The UART generates or checks for an odd number of 1s in the data and parity bits. 1 = even parity. The UART generates or checks for an even number of 1s in the data and parity bits. This bit has no effect when the PEN bit disables parity checking and generation.
func (r *RegisterUartlcrhType) GetEps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldEpsMask) != 0
}

// SetEps Even parity select. Controls the type of parity the UART uses during transmission and reception: 0 = odd parity. The UART generates or checks for an odd number of 1s in the data and parity bits. 1 = even parity. The UART generates or checks for an even number of 1s in the data and parity bits. This bit has no effect when the PEN bit disables parity checking and generation.
func (r *RegisterUartlcrhType) SetEps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldEpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldEpsMask)
	}
}

const (
	RegisterUartlcrhFieldStp2Shift = 3
	RegisterUartlcrhFieldStp2Mask  = 0x8
)

// GetStp2 Two stop bits select. If this bit is set to 1, two stop bits are transmitted at the end of the frame. The receive logic does not check for two stop bits being received.
func (r *RegisterUartlcrhType) GetStp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldStp2Mask) != 0
}

// SetStp2 Two stop bits select. If this bit is set to 1, two stop bits are transmitted at the end of the frame. The receive logic does not check for two stop bits being received.
func (r *RegisterUartlcrhType) SetStp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldStp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldStp2Mask)
	}
}

const (
	RegisterUartlcrhFieldFenShift = 4
	RegisterUartlcrhFieldFenMask  = 0x10
)

// GetFen Enable FIFOs: 0 = FIFOs are disabled (character mode) that is, the FIFOs become 1-byte-deep holding registers 1 = transmit and receive FIFO buffers are enabled (FIFO mode).
func (r *RegisterUartlcrhType) GetFen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldFenMask) != 0
}

// SetFen Enable FIFOs: 0 = FIFOs are disabled (character mode) that is, the FIFOs become 1-byte-deep holding registers 1 = transmit and receive FIFO buffers are enabled (FIFO mode).
func (r *RegisterUartlcrhType) SetFen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldFenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldFenMask)
	}
}

const (
	RegisterUartlcrhFieldWlenShift = 5
	RegisterUartlcrhFieldWlenMask  = 0x60
)

// GetWlen Word length. These bits indicate the number of data bits transmitted or received in a frame as follows: b11 = 8 bits b10 = 7 bits b01 = 6 bits b00 = 5 bits.
func (r *RegisterUartlcrhType) GetWlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldWlenMask) >> RegisterUartlcrhFieldWlenShift)
}

// SetWlen Word length. These bits indicate the number of data bits transmitted or received in a frame as follows: b11 = 8 bits b10 = 7 bits b01 = 6 bits b00 = 5 bits.
func (r *RegisterUartlcrhType) SetWlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldWlenMask)|(uint32(value)<<RegisterUartlcrhFieldWlenShift))
}

const (
	RegisterUartlcrhFieldSpsShift = 7
	RegisterUartlcrhFieldSpsMask  = 0x80
)

// GetSps Stick parity select. 0 = stick parity is disabled 1 = either: * if the EPS bit is 0 then the parity bit is transmitted and checked as a 1 * if the EPS bit is 1 then the parity bit is transmitted and checked as a 0. This bit has no effect when the PEN bit disables parity checking and generation.
func (r *RegisterUartlcrhType) GetSps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartlcrhFieldSpsMask) != 0
}

// SetSps Stick parity select. 0 = stick parity is disabled 1 = either: * if the EPS bit is 0 then the parity bit is transmitted and checked as a 1 * if the EPS bit is 1 then the parity bit is transmitted and checked as a 0. This bit has no effect when the PEN bit disables parity checking and generation.
func (r *RegisterUartlcrhType) SetSps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartlcrhFieldSpsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartlcrhFieldSpsMask)
	}
}

// RegisterUartcrType Control Register, UARTCR
type RegisterUartcrType uint32

func (r *RegisterUartcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartcrFieldUartenShift = 0
	RegisterUartcrFieldUartenMask  = 0x1
)

// GetUarten UART enable: 0 = UART is disabled. If the UART is disabled in the middle of transmission or reception, it completes the current character before stopping. 1 = the UART is enabled. Data transmission and reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit.
func (r *RegisterUartcrType) GetUarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldUartenMask) != 0
}

// SetUarten UART enable: 0 = UART is disabled. If the UART is disabled in the middle of transmission or reception, it completes the current character before stopping. 1 = the UART is enabled. Data transmission and reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit.
func (r *RegisterUartcrType) SetUarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldUartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldUartenMask)
	}
}

const (
	RegisterUartcrFieldSirenShift = 1
	RegisterUartcrFieldSirenMask  = 0x2
)

// GetSiren SIR enable: 0 = IrDA SIR ENDEC is disabled. nSIROUT remains LOW (no light pulse generated), and signal transitions on SIRIN have no effect. 1 = IrDA SIR ENDEC is enabled. Data is transmitted and received on nSIROUT and SIRIN. UARTTXD remains HIGH, in the marking state. Signal transitions on UARTRXD or modem status inputs have no effect. This bit has no effect if the UARTEN bit disables the UART.
func (r *RegisterUartcrType) GetSiren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldSirenMask) != 0
}

// SetSiren SIR enable: 0 = IrDA SIR ENDEC is disabled. nSIROUT remains LOW (no light pulse generated), and signal transitions on SIRIN have no effect. 1 = IrDA SIR ENDEC is enabled. Data is transmitted and received on nSIROUT and SIRIN. UARTTXD remains HIGH, in the marking state. Signal transitions on UARTRXD or modem status inputs have no effect. This bit has no effect if the UARTEN bit disables the UART.
func (r *RegisterUartcrType) SetSiren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldSirenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldSirenMask)
	}
}

const (
	RegisterUartcrFieldSirlpShift = 2
	RegisterUartcrFieldSirlpMask  = 0x4
)

// GetSirlp SIR low-power IrDA mode. This bit selects the IrDA encoding mode. If this bit is cleared to 0, low-level bits are transmitted as an active high pulse with a width of 3 / 16th of the bit period. If this bit is set to 1, low-level bits are transmitted with a pulse width that is 3 times the period of the IrLPBaud16 input signal, regardless of the selected bit rate. Setting this bit uses less power, but might reduce transmission distances.
func (r *RegisterUartcrType) GetSirlp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldSirlpMask) != 0
}

// SetSirlp SIR low-power IrDA mode. This bit selects the IrDA encoding mode. If this bit is cleared to 0, low-level bits are transmitted as an active high pulse with a width of 3 / 16th of the bit period. If this bit is set to 1, low-level bits are transmitted with a pulse width that is 3 times the period of the IrLPBaud16 input signal, regardless of the selected bit rate. Setting this bit uses less power, but might reduce transmission distances.
func (r *RegisterUartcrType) SetSirlp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldSirlpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldSirlpMask)
	}
}

const (
	RegisterUartcrFieldLbeShift = 7
	RegisterUartcrFieldLbeMask  = 0x80
)

// GetLbe Loopback enable. If this bit is set to 1 and the SIREN bit is set to 1 and the SIRTEST bit in the Test Control Register, UARTTCR is set to 1, then the nSIROUT path is inverted, and fed through to the SIRIN path. The SIRTEST bit in the test register must be set to 1 to override the normal half-duplex SIR operation. This must be the requirement for accessing the test registers during normal operation, and SIRTEST must be cleared to 0 when loopback testing is finished. This feature reduces the amount of external coupling required during system test. If this bit is set to 1, and the SIRTEST bit is set to 0, the UARTTXD path is fed through to the UARTRXD path. In either SIR mode or UART mode, when this bit is set, the modem outputs are also fed through to the modem inputs. This bit is cleared to 0 on reset, to disable loopback.
func (r *RegisterUartcrType) GetLbe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldLbeMask) != 0
}

// SetLbe Loopback enable. If this bit is set to 1 and the SIREN bit is set to 1 and the SIRTEST bit in the Test Control Register, UARTTCR is set to 1, then the nSIROUT path is inverted, and fed through to the SIRIN path. The SIRTEST bit in the test register must be set to 1 to override the normal half-duplex SIR operation. This must be the requirement for accessing the test registers during normal operation, and SIRTEST must be cleared to 0 when loopback testing is finished. This feature reduces the amount of external coupling required during system test. If this bit is set to 1, and the SIRTEST bit is set to 0, the UARTTXD path is fed through to the UARTRXD path. In either SIR mode or UART mode, when this bit is set, the modem outputs are also fed through to the modem inputs. This bit is cleared to 0 on reset, to disable loopback.
func (r *RegisterUartcrType) SetLbe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldLbeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldLbeMask)
	}
}

const (
	RegisterUartcrFieldTxeShift = 8
	RegisterUartcrFieldTxeMask  = 0x100
)

// GetTxe Transmit enable. If this bit is set to 1, the transmit section of the UART is enabled. Data transmission occurs for either UART signals, or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of transmission, it completes the current character before stopping.
func (r *RegisterUartcrType) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldTxeMask) != 0
}

// SetTxe Transmit enable. If this bit is set to 1, the transmit section of the UART is enabled. Data transmission occurs for either UART signals, or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of transmission, it completes the current character before stopping.
func (r *RegisterUartcrType) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldTxeMask)
	}
}

const (
	RegisterUartcrFieldRxeShift = 9
	RegisterUartcrFieldRxeMask  = 0x200
)

// GetRxe Receive enable. If this bit is set to 1, the receive section of the UART is enabled. Data reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of reception, it completes the current character before stopping.
func (r *RegisterUartcrType) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldRxeMask) != 0
}

// SetRxe Receive enable. If this bit is set to 1, the receive section of the UART is enabled. Data reception occurs for either UART signals or SIR signals depending on the setting of the SIREN bit. When the UART is disabled in the middle of reception, it completes the current character before stopping.
func (r *RegisterUartcrType) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldRxeMask)
	}
}

const (
	RegisterUartcrFieldDtrShift = 10
	RegisterUartcrFieldDtrMask  = 0x400
)

// GetDtr Data transmit ready. This bit is the complement of the UART data transmit ready, nUARTDTR, modem status output. That is, when the bit is programmed to a 1 then nUARTDTR is LOW.
func (r *RegisterUartcrType) GetDtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldDtrMask) != 0
}

// SetDtr Data transmit ready. This bit is the complement of the UART data transmit ready, nUARTDTR, modem status output. That is, when the bit is programmed to a 1 then nUARTDTR is LOW.
func (r *RegisterUartcrType) SetDtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldDtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldDtrMask)
	}
}

const (
	RegisterUartcrFieldRtsShift = 11
	RegisterUartcrFieldRtsMask  = 0x800
)

// GetRts Request to send. This bit is the complement of the UART request to send, nUARTRTS, modem status output. That is, when the bit is programmed to a 1 then nUARTRTS is LOW.
func (r *RegisterUartcrType) GetRts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldRtsMask) != 0
}

// SetRts Request to send. This bit is the complement of the UART request to send, nUARTRTS, modem status output. That is, when the bit is programmed to a 1 then nUARTRTS is LOW.
func (r *RegisterUartcrType) SetRts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldRtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldRtsMask)
	}
}

const (
	RegisterUartcrFieldOut1Shift = 12
	RegisterUartcrFieldOut1Mask  = 0x1000
)

// GetOut1 This bit is the complement of the UART Out1 (nUARTOut1) modem status output. That is, when the bit is programmed to a 1 the output is 0. For DTE this can be used as Data Carrier Detect (DCD).
func (r *RegisterUartcrType) GetOut1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldOut1Mask) != 0
}

// SetOut1 This bit is the complement of the UART Out1 (nUARTOut1) modem status output. That is, when the bit is programmed to a 1 the output is 0. For DTE this can be used as Data Carrier Detect (DCD).
func (r *RegisterUartcrType) SetOut1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldOut1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldOut1Mask)
	}
}

const (
	RegisterUartcrFieldOut2Shift = 13
	RegisterUartcrFieldOut2Mask  = 0x2000
)

// GetOut2 This bit is the complement of the UART Out2 (nUARTOut2) modem status output. That is, when the bit is programmed to a 1, the output is 0. For DTE this can be used as Ring Indicator (RI).
func (r *RegisterUartcrType) GetOut2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldOut2Mask) != 0
}

// SetOut2 This bit is the complement of the UART Out2 (nUARTOut2) modem status output. That is, when the bit is programmed to a 1, the output is 0. For DTE this can be used as Ring Indicator (RI).
func (r *RegisterUartcrType) SetOut2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldOut2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldOut2Mask)
	}
}

const (
	RegisterUartcrFieldRtsenShift = 14
	RegisterUartcrFieldRtsenMask  = 0x4000
)

// GetRtsen RTS hardware flow control enable. If this bit is set to 1, RTS hardware flow control is enabled. Data is only requested when there is space in the receive FIFO for it to be received.
func (r *RegisterUartcrType) GetRtsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldRtsenMask) != 0
}

// SetRtsen RTS hardware flow control enable. If this bit is set to 1, RTS hardware flow control is enabled. Data is only requested when there is space in the receive FIFO for it to be received.
func (r *RegisterUartcrType) SetRtsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldRtsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldRtsenMask)
	}
}

const (
	RegisterUartcrFieldCtsenShift = 15
	RegisterUartcrFieldCtsenMask  = 0x8000
)

// GetCtsen CTS hardware flow control enable. If this bit is set to 1, CTS hardware flow control is enabled. Data is only transmitted when the nUARTCTS signal is asserted.
func (r *RegisterUartcrType) GetCtsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartcrFieldCtsenMask) != 0
}

// SetCtsen CTS hardware flow control enable. If this bit is set to 1, CTS hardware flow control is enabled. Data is only transmitted when the nUARTCTS signal is asserted.
func (r *RegisterUartcrType) SetCtsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartcrFieldCtsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartcrFieldCtsenMask)
	}
}

// RegisterUartiflsType Interrupt FIFO Level Select Register, UARTIFLS
type RegisterUartiflsType uint32

func (r *RegisterUartiflsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartiflsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartiflsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartiflsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartiflsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartiflsFieldTxiflselShift = 0
	RegisterUartiflsFieldTxiflselMask  = 0x7
)

// GetTxiflsel Transmit interrupt FIFO level select. The trigger points for the transmit interrupt are as follows: b000 = Transmit FIFO becomes <= 1 / 8 full b001 = Transmit FIFO becomes <= 1 / 4 full b010 = Transmit FIFO becomes <= 1 / 2 full b011 = Transmit FIFO becomes <= 3 / 4 full b100 = Transmit FIFO becomes <= 7 / 8 full b101-b111 = reserved.
func (r *RegisterUartiflsType) GetTxiflsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartiflsFieldTxiflselMask) >> RegisterUartiflsFieldTxiflselShift)
}

// SetTxiflsel Transmit interrupt FIFO level select. The trigger points for the transmit interrupt are as follows: b000 = Transmit FIFO becomes <= 1 / 8 full b001 = Transmit FIFO becomes <= 1 / 4 full b010 = Transmit FIFO becomes <= 1 / 2 full b011 = Transmit FIFO becomes <= 3 / 4 full b100 = Transmit FIFO becomes <= 7 / 8 full b101-b111 = reserved.
func (r *RegisterUartiflsType) SetTxiflsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartiflsFieldTxiflselMask)|(uint32(value)<<RegisterUartiflsFieldTxiflselShift))
}

const (
	RegisterUartiflsFieldRxiflselShift = 3
	RegisterUartiflsFieldRxiflselMask  = 0x38
)

// GetRxiflsel Receive interrupt FIFO level select. The trigger points for the receive interrupt are as follows: b000 = Receive FIFO becomes >= 1 / 8 full b001 = Receive FIFO becomes >= 1 / 4 full b010 = Receive FIFO becomes >= 1 / 2 full b011 = Receive FIFO becomes >= 3 / 4 full b100 = Receive FIFO becomes >= 7 / 8 full b101-b111 = reserved.
func (r *RegisterUartiflsType) GetRxiflsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartiflsFieldRxiflselMask) >> RegisterUartiflsFieldRxiflselShift)
}

// SetRxiflsel Receive interrupt FIFO level select. The trigger points for the receive interrupt are as follows: b000 = Receive FIFO becomes >= 1 / 8 full b001 = Receive FIFO becomes >= 1 / 4 full b010 = Receive FIFO becomes >= 1 / 2 full b011 = Receive FIFO becomes >= 3 / 4 full b100 = Receive FIFO becomes >= 7 / 8 full b101-b111 = reserved.
func (r *RegisterUartiflsType) SetRxiflsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartiflsFieldRxiflselMask)|(uint32(value)<<RegisterUartiflsFieldRxiflselShift))
}

// RegisterUartimscType Interrupt Mask Set/Clear Register, UARTIMSC
type RegisterUartimscType uint32

func (r *RegisterUartimscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartimscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartimscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartimscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartimscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartimscFieldRimimShift = 0
	RegisterUartimscFieldRimimMask  = 0x1
)

// GetRimim nUARTRI modem interrupt mask. A read returns the current mask for the UARTRIINTR interrupt. On a write of 1, the mask of the UARTRIINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetRimim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldRimimMask) != 0
}

// SetRimim nUARTRI modem interrupt mask. A read returns the current mask for the UARTRIINTR interrupt. On a write of 1, the mask of the UARTRIINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetRimim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldRimimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldRimimMask)
	}
}

const (
	RegisterUartimscFieldCtsmimShift = 1
	RegisterUartimscFieldCtsmimMask  = 0x2
)

// GetCtsmim nUARTCTS modem interrupt mask. A read returns the current mask for the UARTCTSINTR interrupt. On a write of 1, the mask of the UARTCTSINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetCtsmim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldCtsmimMask) != 0
}

// SetCtsmim nUARTCTS modem interrupt mask. A read returns the current mask for the UARTCTSINTR interrupt. On a write of 1, the mask of the UARTCTSINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetCtsmim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldCtsmimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldCtsmimMask)
	}
}

const (
	RegisterUartimscFieldDcdmimShift = 2
	RegisterUartimscFieldDcdmimMask  = 0x4
)

// GetDcdmim nUARTDCD modem interrupt mask. A read returns the current mask for the UARTDCDINTR interrupt. On a write of 1, the mask of the UARTDCDINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetDcdmim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldDcdmimMask) != 0
}

// SetDcdmim nUARTDCD modem interrupt mask. A read returns the current mask for the UARTDCDINTR interrupt. On a write of 1, the mask of the UARTDCDINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetDcdmim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldDcdmimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldDcdmimMask)
	}
}

const (
	RegisterUartimscFieldDsrmimShift = 3
	RegisterUartimscFieldDsrmimMask  = 0x8
)

// GetDsrmim nUARTDSR modem interrupt mask. A read returns the current mask for the UARTDSRINTR interrupt. On a write of 1, the mask of the UARTDSRINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetDsrmim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldDsrmimMask) != 0
}

// SetDsrmim nUARTDSR modem interrupt mask. A read returns the current mask for the UARTDSRINTR interrupt. On a write of 1, the mask of the UARTDSRINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetDsrmim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldDsrmimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldDsrmimMask)
	}
}

const (
	RegisterUartimscFieldRximShift = 4
	RegisterUartimscFieldRximMask  = 0x10
)

// GetRxim Receive interrupt mask. A read returns the current mask for the UARTRXINTR interrupt. On a write of 1, the mask of the UARTRXINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetRxim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldRximMask) != 0
}

// SetRxim Receive interrupt mask. A read returns the current mask for the UARTRXINTR interrupt. On a write of 1, the mask of the UARTRXINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetRxim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldRximMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldRximMask)
	}
}

const (
	RegisterUartimscFieldTximShift = 5
	RegisterUartimscFieldTximMask  = 0x20
)

// GetTxim Transmit interrupt mask. A read returns the current mask for the UARTTXINTR interrupt. On a write of 1, the mask of the UARTTXINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetTxim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldTximMask) != 0
}

// SetTxim Transmit interrupt mask. A read returns the current mask for the UARTTXINTR interrupt. On a write of 1, the mask of the UARTTXINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetTxim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldTximMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldTximMask)
	}
}

const (
	RegisterUartimscFieldRtimShift = 6
	RegisterUartimscFieldRtimMask  = 0x40
)

// GetRtim Receive timeout interrupt mask. A read returns the current mask for the UARTRTINTR interrupt. On a write of 1, the mask of the UARTRTINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetRtim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldRtimMask) != 0
}

// SetRtim Receive timeout interrupt mask. A read returns the current mask for the UARTRTINTR interrupt. On a write of 1, the mask of the UARTRTINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetRtim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldRtimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldRtimMask)
	}
}

const (
	RegisterUartimscFieldFeimShift = 7
	RegisterUartimscFieldFeimMask  = 0x80
)

// GetFeim Framing error interrupt mask. A read returns the current mask for the UARTFEINTR interrupt. On a write of 1, the mask of the UARTFEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetFeim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldFeimMask) != 0
}

// SetFeim Framing error interrupt mask. A read returns the current mask for the UARTFEINTR interrupt. On a write of 1, the mask of the UARTFEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetFeim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldFeimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldFeimMask)
	}
}

const (
	RegisterUartimscFieldPeimShift = 8
	RegisterUartimscFieldPeimMask  = 0x100
)

// GetPeim Parity error interrupt mask. A read returns the current mask for the UARTPEINTR interrupt. On a write of 1, the mask of the UARTPEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetPeim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldPeimMask) != 0
}

// SetPeim Parity error interrupt mask. A read returns the current mask for the UARTPEINTR interrupt. On a write of 1, the mask of the UARTPEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetPeim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldPeimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldPeimMask)
	}
}

const (
	RegisterUartimscFieldBeimShift = 9
	RegisterUartimscFieldBeimMask  = 0x200
)

// GetBeim Break error interrupt mask. A read returns the current mask for the UARTBEINTR interrupt. On a write of 1, the mask of the UARTBEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetBeim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldBeimMask) != 0
}

// SetBeim Break error interrupt mask. A read returns the current mask for the UARTBEINTR interrupt. On a write of 1, the mask of the UARTBEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetBeim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldBeimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldBeimMask)
	}
}

const (
	RegisterUartimscFieldOeimShift = 10
	RegisterUartimscFieldOeimMask  = 0x400
)

// GetOeim Overrun error interrupt mask. A read returns the current mask for the UARTOEINTR interrupt. On a write of 1, the mask of the UARTOEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) GetOeim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartimscFieldOeimMask) != 0
}

// SetOeim Overrun error interrupt mask. A read returns the current mask for the UARTOEINTR interrupt. On a write of 1, the mask of the UARTOEINTR interrupt is set. A write of 0 clears the mask.
func (r *RegisterUartimscType) SetOeim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartimscFieldOeimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartimscFieldOeimMask)
	}
}

// RegisterUartrisType Raw Interrupt Status Register, UARTRIS
type RegisterUartrisType uint32

func (r *RegisterUartrisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartrisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartrisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartrisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartrisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartrisFieldRirmisShift = 0
	RegisterUartrisFieldRirmisMask  = 0x1
)

// GetRirmis nUARTRI modem interrupt status. Returns the raw interrupt state of the UARTRIINTR interrupt.
func (r *RegisterUartrisType) GetRirmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldRirmisMask) != 0
}

const (
	RegisterUartrisFieldCtsrmisShift = 1
	RegisterUartrisFieldCtsrmisMask  = 0x2
)

// GetCtsrmis nUARTCTS modem interrupt status. Returns the raw interrupt state of the UARTCTSINTR interrupt.
func (r *RegisterUartrisType) GetCtsrmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldCtsrmisMask) != 0
}

const (
	RegisterUartrisFieldDcdrmisShift = 2
	RegisterUartrisFieldDcdrmisMask  = 0x4
)

// GetDcdrmis nUARTDCD modem interrupt status. Returns the raw interrupt state of the UARTDCDINTR interrupt.
func (r *RegisterUartrisType) GetDcdrmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldDcdrmisMask) != 0
}

const (
	RegisterUartrisFieldDsrrmisShift = 3
	RegisterUartrisFieldDsrrmisMask  = 0x8
)

// GetDsrrmis nUARTDSR modem interrupt status. Returns the raw interrupt state of the UARTDSRINTR interrupt.
func (r *RegisterUartrisType) GetDsrrmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldDsrrmisMask) != 0
}

const (
	RegisterUartrisFieldRxrisShift = 4
	RegisterUartrisFieldRxrisMask  = 0x10
)

// GetRxris Receive interrupt status. Returns the raw interrupt state of the UARTRXINTR interrupt.
func (r *RegisterUartrisType) GetRxris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldRxrisMask) != 0
}

const (
	RegisterUartrisFieldTxrisShift = 5
	RegisterUartrisFieldTxrisMask  = 0x20
)

// GetTxris Transmit interrupt status. Returns the raw interrupt state of the UARTTXINTR interrupt.
func (r *RegisterUartrisType) GetTxris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldTxrisMask) != 0
}

const (
	RegisterUartrisFieldRtrisShift = 6
	RegisterUartrisFieldRtrisMask  = 0x40
)

// GetRtris Receive timeout interrupt status. Returns the raw interrupt state of the UARTRTINTR interrupt. a
func (r *RegisterUartrisType) GetRtris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldRtrisMask) != 0
}

const (
	RegisterUartrisFieldFerisShift = 7
	RegisterUartrisFieldFerisMask  = 0x80
)

// GetFeris Framing error interrupt status. Returns the raw interrupt state of the UARTFEINTR interrupt.
func (r *RegisterUartrisType) GetFeris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldFerisMask) != 0
}

const (
	RegisterUartrisFieldPerisShift = 8
	RegisterUartrisFieldPerisMask  = 0x100
)

// GetPeris Parity error interrupt status. Returns the raw interrupt state of the UARTPEINTR interrupt.
func (r *RegisterUartrisType) GetPeris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldPerisMask) != 0
}

const (
	RegisterUartrisFieldBerisShift = 9
	RegisterUartrisFieldBerisMask  = 0x200
)

// GetBeris Break error interrupt status. Returns the raw interrupt state of the UARTBEINTR interrupt.
func (r *RegisterUartrisType) GetBeris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldBerisMask) != 0
}

const (
	RegisterUartrisFieldOerisShift = 10
	RegisterUartrisFieldOerisMask  = 0x400
)

// GetOeris Overrun error interrupt status. Returns the raw interrupt state of the UARTOEINTR interrupt.
func (r *RegisterUartrisType) GetOeris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartrisFieldOerisMask) != 0
}

// RegisterUartmisType Masked Interrupt Status Register, UARTMIS
type RegisterUartmisType uint32

func (r *RegisterUartmisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartmisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartmisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartmisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartmisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartmisFieldRimmisShift = 0
	RegisterUartmisFieldRimmisMask  = 0x1
)

// GetRimmis nUARTRI modem masked interrupt status. Returns the masked interrupt state of the UARTRIINTR interrupt.
func (r *RegisterUartmisType) GetRimmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldRimmisMask) != 0
}

const (
	RegisterUartmisFieldCtsmmisShift = 1
	RegisterUartmisFieldCtsmmisMask  = 0x2
)

// GetCtsmmis nUARTCTS modem masked interrupt status. Returns the masked interrupt state of the UARTCTSINTR interrupt.
func (r *RegisterUartmisType) GetCtsmmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldCtsmmisMask) != 0
}

const (
	RegisterUartmisFieldDcdmmisShift = 2
	RegisterUartmisFieldDcdmmisMask  = 0x4
)

// GetDcdmmis nUARTDCD modem masked interrupt status. Returns the masked interrupt state of the UARTDCDINTR interrupt.
func (r *RegisterUartmisType) GetDcdmmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldDcdmmisMask) != 0
}

const (
	RegisterUartmisFieldDsrmmisShift = 3
	RegisterUartmisFieldDsrmmisMask  = 0x8
)

// GetDsrmmis nUARTDSR modem masked interrupt status. Returns the masked interrupt state of the UARTDSRINTR interrupt.
func (r *RegisterUartmisType) GetDsrmmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldDsrmmisMask) != 0
}

const (
	RegisterUartmisFieldRxmisShift = 4
	RegisterUartmisFieldRxmisMask  = 0x10
)

// GetRxmis Receive masked interrupt status. Returns the masked interrupt state of the UARTRXINTR interrupt.
func (r *RegisterUartmisType) GetRxmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldRxmisMask) != 0
}

const (
	RegisterUartmisFieldTxmisShift = 5
	RegisterUartmisFieldTxmisMask  = 0x20
)

// GetTxmis Transmit masked interrupt status. Returns the masked interrupt state of the UARTTXINTR interrupt.
func (r *RegisterUartmisType) GetTxmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldTxmisMask) != 0
}

const (
	RegisterUartmisFieldRtmisShift = 6
	RegisterUartmisFieldRtmisMask  = 0x40
)

// GetRtmis Receive timeout masked interrupt status. Returns the masked interrupt state of the UARTRTINTR interrupt.
func (r *RegisterUartmisType) GetRtmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldRtmisMask) != 0
}

const (
	RegisterUartmisFieldFemisShift = 7
	RegisterUartmisFieldFemisMask  = 0x80
)

// GetFemis Framing error masked interrupt status. Returns the masked interrupt state of the UARTFEINTR interrupt.
func (r *RegisterUartmisType) GetFemis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldFemisMask) != 0
}

const (
	RegisterUartmisFieldPemisShift = 8
	RegisterUartmisFieldPemisMask  = 0x100
)

// GetPemis Parity error masked interrupt status. Returns the masked interrupt state of the UARTPEINTR interrupt.
func (r *RegisterUartmisType) GetPemis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldPemisMask) != 0
}

const (
	RegisterUartmisFieldBemisShift = 9
	RegisterUartmisFieldBemisMask  = 0x200
)

// GetBemis Break error masked interrupt status. Returns the masked interrupt state of the UARTBEINTR interrupt.
func (r *RegisterUartmisType) GetBemis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldBemisMask) != 0
}

const (
	RegisterUartmisFieldOemisShift = 10
	RegisterUartmisFieldOemisMask  = 0x400
)

// GetOemis Overrun error masked interrupt status. Returns the masked interrupt state of the UARTOEINTR interrupt.
func (r *RegisterUartmisType) GetOemis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartmisFieldOemisMask) != 0
}

// RegisterUarticrType Interrupt Clear Register, UARTICR
type RegisterUarticrType uint32

func (r *RegisterUarticrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUarticrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUarticrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUarticrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUarticrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUarticrFieldRimicShift = 0
	RegisterUarticrFieldRimicMask  = 0x1
)

// GetRimic nUARTRI modem interrupt clear. Clears the UARTRIINTR interrupt.
func (r *RegisterUarticrType) GetRimic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldRimicMask) != 0
}

// SetRimic nUARTRI modem interrupt clear. Clears the UARTRIINTR interrupt.
func (r *RegisterUarticrType) SetRimic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldRimicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldRimicMask)
	}
}

const (
	RegisterUarticrFieldCtsmicShift = 1
	RegisterUarticrFieldCtsmicMask  = 0x2
)

// GetCtsmic nUARTCTS modem interrupt clear. Clears the UARTCTSINTR interrupt.
func (r *RegisterUarticrType) GetCtsmic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldCtsmicMask) != 0
}

// SetCtsmic nUARTCTS modem interrupt clear. Clears the UARTCTSINTR interrupt.
func (r *RegisterUarticrType) SetCtsmic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldCtsmicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldCtsmicMask)
	}
}

const (
	RegisterUarticrFieldDcdmicShift = 2
	RegisterUarticrFieldDcdmicMask  = 0x4
)

// GetDcdmic nUARTDCD modem interrupt clear. Clears the UARTDCDINTR interrupt.
func (r *RegisterUarticrType) GetDcdmic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldDcdmicMask) != 0
}

// SetDcdmic nUARTDCD modem interrupt clear. Clears the UARTDCDINTR interrupt.
func (r *RegisterUarticrType) SetDcdmic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldDcdmicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldDcdmicMask)
	}
}

const (
	RegisterUarticrFieldDsrmicShift = 3
	RegisterUarticrFieldDsrmicMask  = 0x8
)

// GetDsrmic nUARTDSR modem interrupt clear. Clears the UARTDSRINTR interrupt.
func (r *RegisterUarticrType) GetDsrmic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldDsrmicMask) != 0
}

// SetDsrmic nUARTDSR modem interrupt clear. Clears the UARTDSRINTR interrupt.
func (r *RegisterUarticrType) SetDsrmic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldDsrmicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldDsrmicMask)
	}
}

const (
	RegisterUarticrFieldRxicShift = 4
	RegisterUarticrFieldRxicMask  = 0x10
)

// GetRxic Receive interrupt clear. Clears the UARTRXINTR interrupt.
func (r *RegisterUarticrType) GetRxic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldRxicMask) != 0
}

// SetRxic Receive interrupt clear. Clears the UARTRXINTR interrupt.
func (r *RegisterUarticrType) SetRxic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldRxicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldRxicMask)
	}
}

const (
	RegisterUarticrFieldTxicShift = 5
	RegisterUarticrFieldTxicMask  = 0x20
)

// GetTxic Transmit interrupt clear. Clears the UARTTXINTR interrupt.
func (r *RegisterUarticrType) GetTxic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldTxicMask) != 0
}

// SetTxic Transmit interrupt clear. Clears the UARTTXINTR interrupt.
func (r *RegisterUarticrType) SetTxic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldTxicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldTxicMask)
	}
}

const (
	RegisterUarticrFieldRticShift = 6
	RegisterUarticrFieldRticMask  = 0x40
)

// GetRtic Receive timeout interrupt clear. Clears the UARTRTINTR interrupt.
func (r *RegisterUarticrType) GetRtic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldRticMask) != 0
}

// SetRtic Receive timeout interrupt clear. Clears the UARTRTINTR interrupt.
func (r *RegisterUarticrType) SetRtic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldRticMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldRticMask)
	}
}

const (
	RegisterUarticrFieldFeicShift = 7
	RegisterUarticrFieldFeicMask  = 0x80
)

// GetFeic Framing error interrupt clear. Clears the UARTFEINTR interrupt.
func (r *RegisterUarticrType) GetFeic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldFeicMask) != 0
}

// SetFeic Framing error interrupt clear. Clears the UARTFEINTR interrupt.
func (r *RegisterUarticrType) SetFeic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldFeicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldFeicMask)
	}
}

const (
	RegisterUarticrFieldPeicShift = 8
	RegisterUarticrFieldPeicMask  = 0x100
)

// GetPeic Parity error interrupt clear. Clears the UARTPEINTR interrupt.
func (r *RegisterUarticrType) GetPeic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldPeicMask) != 0
}

// SetPeic Parity error interrupt clear. Clears the UARTPEINTR interrupt.
func (r *RegisterUarticrType) SetPeic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldPeicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldPeicMask)
	}
}

const (
	RegisterUarticrFieldBeicShift = 9
	RegisterUarticrFieldBeicMask  = 0x200
)

// GetBeic Break error interrupt clear. Clears the UARTBEINTR interrupt.
func (r *RegisterUarticrType) GetBeic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldBeicMask) != 0
}

// SetBeic Break error interrupt clear. Clears the UARTBEINTR interrupt.
func (r *RegisterUarticrType) SetBeic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldBeicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldBeicMask)
	}
}

const (
	RegisterUarticrFieldOeicShift = 10
	RegisterUarticrFieldOeicMask  = 0x400
)

// GetOeic Overrun error interrupt clear. Clears the UARTOEINTR interrupt.
func (r *RegisterUarticrType) GetOeic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUarticrFieldOeicMask) != 0
}

// SetOeic Overrun error interrupt clear. Clears the UARTOEINTR interrupt.
func (r *RegisterUarticrType) SetOeic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUarticrFieldOeicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUarticrFieldOeicMask)
	}
}

// RegisterUartdmacrType DMA Control Register, UARTDMACR
type RegisterUartdmacrType uint32

func (r *RegisterUartdmacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartdmacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartdmacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartdmacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartdmacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartdmacrFieldRxdmaeShift = 0
	RegisterUartdmacrFieldRxdmaeMask  = 0x1
)

// GetRxdmae Receive DMA enable. If this bit is set to 1, DMA for the receive FIFO is enabled.
func (r *RegisterUartdmacrType) GetRxdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdmacrFieldRxdmaeMask) != 0
}

// SetRxdmae Receive DMA enable. If this bit is set to 1, DMA for the receive FIFO is enabled.
func (r *RegisterUartdmacrType) SetRxdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartdmacrFieldRxdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartdmacrFieldRxdmaeMask)
	}
}

const (
	RegisterUartdmacrFieldTxdmaeShift = 1
	RegisterUartdmacrFieldTxdmaeMask  = 0x2
)

// GetTxdmae Transmit DMA enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.
func (r *RegisterUartdmacrType) GetTxdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdmacrFieldTxdmaeMask) != 0
}

// SetTxdmae Transmit DMA enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.
func (r *RegisterUartdmacrType) SetTxdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartdmacrFieldTxdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartdmacrFieldTxdmaeMask)
	}
}

const (
	RegisterUartdmacrFieldDmaonerrShift = 2
	RegisterUartdmacrFieldDmaonerrMask  = 0x4
)

// GetDmaonerr DMA on error. If this bit is set to 1, the DMA receive request outputs, UARTRXDMASREQ or UARTRXDMABREQ, are disabled when the UART error interrupt is asserted.
func (r *RegisterUartdmacrType) GetDmaonerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUartdmacrFieldDmaonerrMask) != 0
}

// SetDmaonerr DMA on error. If this bit is set to 1, the DMA receive request outputs, UARTRXDMASREQ or UARTRXDMABREQ, are disabled when the UART error interrupt is asserted.
func (r *RegisterUartdmacrType) SetDmaonerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUartdmacrFieldDmaonerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUartdmacrFieldDmaonerrMask)
	}
}

// RegisterUartperiphid0Type UARTPeriphID0 Register
type RegisterUartperiphid0Type uint32

func (r *RegisterUartperiphid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartperiphid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartperiphid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartperiphid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartperiphid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartperiphid0FieldPartnumber0Shift = 0
	RegisterUartperiphid0FieldPartnumber0Mask  = 0xff
)

// GetPartnumber0 These bits read back as 0x11
func (r *RegisterUartperiphid0Type) GetPartnumber0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid0FieldPartnumber0Mask) >> RegisterUartperiphid0FieldPartnumber0Shift)
}

// RegisterUartperiphid1Type UARTPeriphID1 Register
type RegisterUartperiphid1Type uint32

func (r *RegisterUartperiphid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartperiphid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartperiphid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartperiphid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartperiphid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartperiphid1FieldPartnumber1Shift = 0
	RegisterUartperiphid1FieldPartnumber1Mask  = 0xf
)

// GetPartnumber1 These bits read back as 0x0
func (r *RegisterUartperiphid1Type) GetPartnumber1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid1FieldPartnumber1Mask) >> RegisterUartperiphid1FieldPartnumber1Shift)
}

const (
	RegisterUartperiphid1FieldDesigner0Shift = 4
	RegisterUartperiphid1FieldDesigner0Mask  = 0xf0
)

// GetDesigner0 These bits read back as 0x1
func (r *RegisterUartperiphid1Type) GetDesigner0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid1FieldDesigner0Mask) >> RegisterUartperiphid1FieldDesigner0Shift)
}

// RegisterUartperiphid2Type UARTPeriphID2 Register
type RegisterUartperiphid2Type uint32

func (r *RegisterUartperiphid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartperiphid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartperiphid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartperiphid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartperiphid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartperiphid2FieldDesigner1Shift = 0
	RegisterUartperiphid2FieldDesigner1Mask  = 0xf
)

// GetDesigner1 These bits read back as 0x4
func (r *RegisterUartperiphid2Type) GetDesigner1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid2FieldDesigner1Mask) >> RegisterUartperiphid2FieldDesigner1Shift)
}

const (
	RegisterUartperiphid2FieldRevisionShift = 4
	RegisterUartperiphid2FieldRevisionMask  = 0xf0
)

// GetRevision This field depends on the revision of the UART: r1p0 0x0 r1p1 0x1 r1p3 0x2 r1p4 0x2 r1p5 0x3
func (r *RegisterUartperiphid2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid2FieldRevisionMask) >> RegisterUartperiphid2FieldRevisionShift)
}

// RegisterUartperiphid3Type UARTPeriphID3 Register
type RegisterUartperiphid3Type uint32

func (r *RegisterUartperiphid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartperiphid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartperiphid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartperiphid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartperiphid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartperiphid3FieldConfigurationShift = 0
	RegisterUartperiphid3FieldConfigurationMask  = 0xff
)

// GetConfiguration These bits read back as 0x00
func (r *RegisterUartperiphid3Type) GetConfiguration() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartperiphid3FieldConfigurationMask) >> RegisterUartperiphid3FieldConfigurationShift)
}

// RegisterUartpcellid0Type UARTPCellID0 Register
type RegisterUartpcellid0Type uint32

func (r *RegisterUartpcellid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartpcellid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartpcellid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartpcellid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartpcellid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartpcellid0FieldUartpcellid0Shift = 0
	RegisterUartpcellid0FieldUartpcellid0Mask  = 0xff
)

// GetUartpcellid0 These bits read back as 0x0D
func (r *RegisterUartpcellid0Type) GetUartpcellid0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartpcellid0FieldUartpcellid0Mask) >> RegisterUartpcellid0FieldUartpcellid0Shift)
}

// RegisterUartpcellid1Type UARTPCellID1 Register
type RegisterUartpcellid1Type uint32

func (r *RegisterUartpcellid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartpcellid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartpcellid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartpcellid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartpcellid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartpcellid1FieldUartpcellid1Shift = 0
	RegisterUartpcellid1FieldUartpcellid1Mask  = 0xff
)

// GetUartpcellid1 These bits read back as 0xF0
func (r *RegisterUartpcellid1Type) GetUartpcellid1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartpcellid1FieldUartpcellid1Mask) >> RegisterUartpcellid1FieldUartpcellid1Shift)
}

// RegisterUartpcellid2Type UARTPCellID2 Register
type RegisterUartpcellid2Type uint32

func (r *RegisterUartpcellid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartpcellid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartpcellid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartpcellid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartpcellid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartpcellid2FieldUartpcellid2Shift = 0
	RegisterUartpcellid2FieldUartpcellid2Mask  = 0xff
)

// GetUartpcellid2 These bits read back as 0x05
func (r *RegisterUartpcellid2Type) GetUartpcellid2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartpcellid2FieldUartpcellid2Mask) >> RegisterUartpcellid2FieldUartpcellid2Shift)
}

// RegisterUartpcellid3Type UARTPCellID3 Register
type RegisterUartpcellid3Type uint32

func (r *RegisterUartpcellid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartpcellid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartpcellid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartpcellid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartpcellid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartpcellid3FieldUartpcellid3Shift = 0
	RegisterUartpcellid3FieldUartpcellid3Mask  = 0xff
)

// GetUartpcellid3 These bits read back as 0xB1
func (r *RegisterUartpcellid3Type) GetUartpcellid3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartpcellid3FieldUartpcellid3Mask) >> RegisterUartpcellid3FieldUartpcellid3Shift)
}
