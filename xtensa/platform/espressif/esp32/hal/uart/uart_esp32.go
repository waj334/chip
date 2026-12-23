//go:build esp32

// Package uart drives the ESP32 UARTs (UART0, UART1, UART2). TX and RX reach
// any pin through the GPIO matrix. Received bytes are buffered from the UART
// interrupt, so the 128-byte hardware FIFO cannot overflow between reads.
package uart

import (
	"runtime"
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	coreuart "pkg.si-go.dev/chip/core/hal/uart"
	"pkg.si-go.dev/chip/xtensa/lx"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

// Parity selects the UART parity mode.
type Parity uint8

const (
	ParityNone Parity = iota
	ParityEven
	ParityOdd
)

// Config configures a UART. Zero values default to 115200 8N1; a TX or RX
// of pin.NoPin leaves that direction unconnected.
type Config struct {
	TX pin.Pin
	RX pin.Pin

	Baud          uint32
	CharacterSize uint8 // 5..8
	NumStopBits   uint8 // 1 or 2
	Parity        Parity
}

const rxBufferSize = 256

// UART is an ESP32 UART controller (UART0, UART1, UART2).
type UART struct {
	base    uintptr
	fifo    uintptr // AHB alias of the FIFO register
	periph  esp32.Peripheral
	irq     lx.Interrupt
	txSig   pin.Signal
	rxSig   pin.Signal
	index   uint8
	enabled bool
	txMutex sync.Mutex
	rxMutex sync.Mutex

	rxBuf        [rxBufferSize]byte
	rxHead       uint16
	rxTail       uint16
	rxOverflowed bool
}

var (
	instances = [3]UART{
		{base: 0x3FF4_0000, fifo: 0x6000_0000, periph: esp32.PeriphUART0, irq: esp32.IrqUart0, txSig: pin.SigU0TXD, rxSig: pin.SigU0RXD, index: 0},
		{base: 0x3FF5_0000, fifo: 0x6001_0000, periph: esp32.PeriphUART1, irq: esp32.IrqUart1, txSig: pin.SigU1TXD, rxSig: pin.SigU1RXD, index: 1},
		{base: 0x3FF6_E000, fifo: 0x6002_E000, periph: esp32.PeriphUART2, irq: esp32.IrqUart2, txSig: pin.SigU2TXD, rxSig: pin.SigU2RXD, index: 2},
	}
	UART0 = &instances[0]
	UART1 = &instances[1]
	UART2 = &instances[2]
)

var _ coreuart.UART = (*UART)(nil)

const (
	regFIFO   = 0x00
	regIntRaw = 0x04
	regIntSt  = 0x08
	regIntEna = 0x0C
	regIntClr = 0x10
	regClkDiv = 0x14
	regStatus = 0x1C
	regConf0  = 0x20
	regConf1  = 0x24

	intRxFIFOFull = 1 << 0
	intRxFIFOOvf  = 1 << 4
	intRxFIFOTout = 1 << 8

	statusRxCntMask  = 0xFF
	statusTxCntShift = 16
	statusTxCntMask  = 0xFF << statusTxCntShift

	conf0Parity      = 1 << 0
	conf0ParityEn    = 1 << 1
	conf0BitNumShift = 2
	conf0StopShift   = 4
	conf0FormatMask  = conf0Parity | conf0ParityEn | 3<<conf0BitNumShift | 3<<conf0StopShift
	conf0RxFIFORst   = 1 << 17
	conf0TxFIFORst   = 1 << 18
	conf0TickRefOn   = 1 << 27 // clock from APB, not REF_TICK

	conf1RxFullThrShift = 0
	conf1RxToutThrShift = 24
	conf1RxToutEn       = 1 << 31

	fifoDepth = 128
)

func (u *UART) reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(u.base + off)) }
func (u *UART) load(off uintptr) uint32     { return volatile.LoadUint32(u.reg(off)) }
func (u *UART) store(off uintptr, v uint32) { volatile.StoreUint32(u.reg(off), v) }

func (u *UART) setBaud(baud uint32) error {
	if baud == 0 {
		return corehal.ErrInvalidParameter
	}
	// CLKDIV = (APB << 4) / baud: bits [19:0] integer, [23:20] 1/16ths.
	scaled := (uint64(esp32.APBFrequency)<<4 + uint64(baud)/2) / uint64(baud)
	integer := scaled >> 4
	frag := scaled & 0xF
	if integer == 0 || integer > 0xFFFFF {
		return corehal.ErrInvalidParameter
	}
	u.store(regClkDiv, uint32(integer)|uint32(frag)<<20)
	return nil
}

// Configure sets up the UART, connects TX and RX through the GPIO matrix,
// and enables the receive interrupt.
func (u *UART) Configure(cfg Config) error {
	if cfg.Baud == 0 {
		cfg.Baud = 115200
	}
	if cfg.CharacterSize == 0 {
		cfg.CharacterSize = 8
	}
	if cfg.CharacterSize < 5 || cfg.CharacterSize > 8 {
		return corehal.ErrInvalidParameter
	}
	if cfg.NumStopBits == 0 {
		cfg.NumStopBits = 1
	}
	if cfg.NumStopBits != 1 && cfg.NumStopBits != 2 {
		return corehal.ErrInvalidParameter
	}

	u.txMutex.Lock()
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	defer u.txMutex.Unlock()

	esp32.PeriphUARTMem.Enable()
	u.periph.Enable()

	u.store(regIntEna, 0)
	u.store(regIntClr, 0xFFFF_FFFF)

	if err := u.setBaud(cfg.Baud); err != nil {
		return err
	}

	var fmtBits uint32
	fmtBits |= uint32(cfg.CharacterSize-5) << conf0BitNumShift
	if cfg.NumStopBits == 2 {
		fmtBits |= 3 << conf0StopShift // 2 stop bits
	} else {
		fmtBits |= 1 << conf0StopShift // 1 stop bit
	}
	switch cfg.Parity {
	case ParityEven:
		fmtBits |= conf0ParityEn
	case ParityOdd:
		fmtBits |= conf0ParityEn | conf0Parity
	}
	c0 := (u.load(regConf0) &^ conf0FormatMask) | fmtBits | conf0TickRefOn
	// Per ESP32 hardware errata (ESP-IDF uart_ll_rxfifo_rst / uart_ll_txfifo_rst),
	// RXFIFO_RST is unreliable on ESP32 and TXFIFO_RST on UART1/2 affects the
	// sibling controller; reset TX FIFO only on UART0 and drain RX FIFO via APB.
	if u.index == 0 {
		u.store(regConf0, c0|conf0TxFIFORst)
	}
	u.store(regConf0, c0)
	for u.load(regStatus)&statusRxCntMask != 0 {
		_ = u.load(regFIFO)
	}

	// Interrupt on 16 received bytes or 2 character times of idle.
	u.store(regConf1, 16<<conf1RxFullThrShift|2<<conf1RxToutThrShift|conf1RxToutEn)

	state := esp32.Lock()
	u.rxHead = 0
	u.rxTail = 0
	u.rxOverflowed = false
	esp32.Unlock(state)

	if cfg.TX != pin.NoPin {
		cfg.TX.ConnectOutput(u.txSig, false)
	}
	if cfg.RX != pin.NoPin {
		cfg.RX.ConnectInput(u.rxSig, false)
	}

	u.store(regIntClr, 0xFFFF_FFFF)
	u.store(regIntEna, intRxFIFOFull|intRxFIFOTout|intRxFIFOOvf)
	u.irq.Enable()
	u.enabled = true
	return nil
}

// SetBaudRate updates the UART baud rate.
func (u *UART) SetBaudRate(hz uint32) error {
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if !u.enabled {
		return corehal.ErrInvalidState
	}
	return u.setBaud(hz)
}

func (u *UART) writeByte(b byte) {
	for (u.load(regStatus)&statusTxCntMask)>>statusTxCntShift >= fifoDepth-1 {
		runtime.Gosched()
	}
	volatile.StoreUint32((*uint32)(unsafe.Pointer(u.fifo)), uint32(b))
}

func (u *UART) Write(p []byte) (int, error) {
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	for _, b := range p {
		u.writeByte(b)
	}
	return len(p), nil
}

func (u *UART) WriteString(s string) (int, error) {
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	for i := 0; i < len(s); i++ {
		u.writeByte(s[i])
	}
	return len(s), nil
}

// Flush waits until the TX FIFO drains and the transmitter finishes.
func (u *UART) Flush() error {
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if !u.enabled {
		return corehal.ErrInvalidState
	}
	for u.load(regStatus)&statusTxCntMask != 0 {
		runtime.Gosched()
	}
	return nil
}

// Buffered returns the number of unread bytes waiting in the RX ring buffer.
func (u *UART) Buffered() int {
	state := esp32.Lock()
	n := int((u.rxHead - u.rxTail) & (rxBufferSize - 1))
	esp32.Unlock(state)
	return n
}

// Read blocks (yielding) until at least one byte arrives, then reads up to
// len(p) available bytes.
func (u *UART) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	for {
		state := esp32.Lock()
		n := 0
		for n < len(p) && u.rxTail != u.rxHead {
			p[n] = u.rxBuf[u.rxTail]
			u.rxTail = (u.rxTail + 1) & (rxBufferSize - 1)
			n++
		}
		esp32.Unlock(state)
		if n > 0 {
			return n, nil
		}
		runtime.Gosched()
	}
}

func (u *UART) handleIRQ() {
	st := u.load(regIntSt)
	if st == 0 {
		return
	}
	state := esp32.Lock()
	for u.load(regStatus)&statusRxCntMask != 0 {
		// On ESP32, RX FIFO reads must use the APB address (UART_FIFO_REG),
		// while TX FIFO writes use the AHB alias (UART_FIFO_AHB_REG).
		b := byte(u.load(regFIFO))
		next := (u.rxHead + 1) & (rxBufferSize - 1)
		if next == u.rxTail {
			u.rxOverflowed = true
		} else {
			u.rxBuf[u.rxHead] = b
			u.rxHead = next
		}
	}
	esp32.Unlock(state)
	u.store(regIntClr, st)
}

//sigo:interrupt uart0Handler Uart0Handler
func uart0Handler() { UART0.handleIRQ() }

//sigo:interrupt uart1Handler Uart1Handler
func uart1Handler() { UART1.handleIRQ() }

//sigo:interrupt uart2Handler Uart2Handler
func uart2Handler() { UART2.handleIRQ() }
