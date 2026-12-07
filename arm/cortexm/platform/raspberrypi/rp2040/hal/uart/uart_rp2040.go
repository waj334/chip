//go:build rp2040

// Package uart drives the RP2040 PL011 UARTs (UART0, UART1).
package uart

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/uart0"
	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/ringbuffer"

	coreuart "pkg.si-go.dev/chip/core/hal/uart"
)

// Parity selects the UART parity mode.
type Parity uint8

const (
	ParityNone Parity = iota
	ParityEven
	ParityOdd
)

// Config configures a UART instance. Zero values default to 115200 8N1.
type Config struct {
	TX pin.Pin
	RX pin.Pin

	Baud          uint32
	CharacterSize uint8 // 5..8
	NumStopBits   uint8 // 1 or 2
	Parity        Parity
}

// UART is an RP2040 PL011 UART (UART0, UART1).
type UART struct {
	index   uint8
	enabled bool
	rxMutex sync.Mutex
	txMutex sync.Mutex

	// rxRing extends the 32-byte hardware FIFO. Read and Buffered drain the
	// FIFO into it, so Buffered can report an exact count (the PL011 only
	// exposes an empty flag).
	rxRing  ringbuffer.RingBuffer
	rxStore [256]byte
}

var (
	uartInstances = [2]UART{{index: 0}, {index: 1}}
	UART0         = &uartInstances[0]
	UART1         = &uartInstances[1]
)

var _ coreuart.UART = (*UART)(nil)

// PL011 register bits.
const (
	frTXFF = uart0.RegisterUartfrFieldTxffMask
	frRXFE = uart0.RegisterUartfrFieldRxfeMask
	frBUSY = uart0.RegisterUartfrFieldBusyMask

	crUARTEN = uart0.RegisterUartcrFieldUartenMask
	crTXE    = uart0.RegisterUartcrFieldTxeMask
	crRXE    = uart0.RegisterUartcrFieldRxeMask

	lcrPEN  = uart0.RegisterUartlcrhFieldPenMask
	lcrEPS  = uart0.RegisterUartlcrhFieldEpsMask
	lcrSTP2 = uart0.RegisterUartlcrhFieldStp2Mask
	lcrFEN  = uart0.RegisterUartlcrhFieldFenMask

	lcrWLENShift = uart0.RegisterUartlcrhFieldWlenShift
)

func (u *UART) resetMask() uint32 {
	if u.index == 1 {
		return rp2040.ResetBitUART1
	}
	return rp2040.ResetBitUART0
}

// uartForPin reports which UART a GPIO's UART function belongs to and its
// role within the 4-pin group (0=TX, 1=RX, 2=CTS, 3=RTS).
func uartForPin(p pin.Pin) (index uint8, role uint8) {
	return uint8(((uint32(p) + 4) >> 3) & 1), uint8(p & 3)
}

// pinOK reports whether p is unused (NoPin) or a UART pin of this instance in role.
func (u *UART) pinOK(p pin.Pin, role uint8) bool {
	if p == pin.NoPin {
		return true
	}
	idx, r := uartForPin(p)
	return p < pin.NumPins && idx == u.index && r == role
}

// Configure resets the UART, routes its pins, and applies cfg.
func (u *UART) Configure(cfg Config) error {
	if cfg.Baud == 0 {
		cfg.Baud = 115_200
	}
	if cfg.CharacterSize == 0 {
		cfg.CharacterSize = 8
	}
	if cfg.CharacterSize < 5 || cfg.CharacterSize > 8 {
		return corehal.ErrInvalidConfig
	}
	if cfg.NumStopBits == 0 {
		cfg.NumStopBits = 1
	}
	if !u.pinOK(cfg.TX, 0) || !u.pinOK(cfg.RX, 1) {
		return corehal.ErrInvalidPinout
	}

	rp2040.ResetPeripheral(u.resetMask())
	r := uart0.Instances[u.index]

	setDivisors(u.index, cfg.Baud)
	u.rxRing = ringbuffer.FromBytes(u.rxStore[:])

	// LCR_H write latches the baud divisors.
	lcr := (uint32(cfg.CharacterSize-5) << lcrWLENShift) | lcrFEN
	if cfg.NumStopBits == 2 {
		lcr |= lcrSTP2
	}
	switch cfg.Parity {
	case ParityEven:
		lcr |= lcrPEN | lcrEPS
	case ParityOdd:
		lcr |= lcrPEN
	}
	r.Uartlcrh.Store(lcr)

	cr := uint32(crUARTEN)
	if cfg.TX != pin.NoPin {
		cr |= crTXE
		cfg.TX.SetFunction(pin.FuncUART)
	}
	if cfg.RX != pin.NoPin {
		cr |= crRXE
		cfg.RX.SetPullMode(pin.PullUp)
		cfg.RX.SetFunction(pin.FuncUART)
	}
	r.Uartcr.Store(cr)
	u.enabled = true
	return nil
}

// Read implements core/hal/uart.UART. It waits (yielding to other goroutines)
// until at least one byte has been received, then returns what is buffered.
func (u *UART) Read(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	if len(p) == 0 {
		return 0, nil
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	for {
		u.drainRX()
		if n := u.rxRing.Read(p); n > 0 {
			return n, nil
		}
		runtime.Gosched()
	}
}

// Buffered returns the number of received bytes waiting to be read.
func (u *UART) Buffered() int {
	if !u.enabled {
		return 0
	}
	u.rxMutex.Lock()
	u.drainRX()
	n := u.rxRing.Len()
	u.rxMutex.Unlock()
	return n
}

// drainRX moves bytes from the hardware RX FIFO into rxRing. The caller holds
// rxMutex. Bytes that do not fit stay in the FIFO.
func (u *UART) drainRX() {
	r := uart0.Instances[u.index]
	for u.rxRing.Free() > 0 && r.Uartfr.Load()&frRXFE == 0 {
		u.rxRing.WriteByte(byte(r.Uartdr.Load()))
	}
}

// Write blocks until every byte of p has been queued in the TX FIFO.
func (u *UART) Write(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	u.txMutex.Lock()
	r := uart0.Instances[u.index]
	for _, b := range p {
		for r.Uartfr.Load()&frTXFF != 0 {
			runtime.Gosched()
		}
		r.Uartdr.Store(uint32(b))
	}
	u.txMutex.Unlock()
	return len(p), nil
}

func (u *UART) WriteString(s string) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidState
	}
	u.txMutex.Lock()
	r := uart0.Instances[u.index]
	for i := 0; i < len(s); i++ {
		for r.Uartfr.Load()&frTXFF != 0 {
			runtime.Gosched()
		}
		r.Uartdr.Store(uint32(s[i]))
	}
	u.txMutex.Unlock()
	return len(s), nil
}

// Flush waits until the transmitter has shifted out every queued byte.
func (u *UART) Flush() error {
	if !u.enabled {
		return corehal.ErrInvalidState
	}
	r := uart0.Instances[u.index]
	for r.Uartfr.Load()&frBUSY != 0 {
		runtime.Gosched()
	}
	return nil
}

// SetBaudRate changes the baud rate after draining the transmitter.
func (u *UART) SetBaudRate(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if err := u.Flush(); err != nil {
		return err
	}
	r := uart0.Instances[u.index]
	setDivisors(u.index, hz)
	// The divisors latch on the next LCR_H write.
	r.Uartlcrh.Store(r.Uartlcrh.Load())
	return nil
}

// setDivisors programs IBRD/FBRD for baud. The divisor is in 1/64ths:
// div = 8 * clk / baud, IBRD = div >> 7, FBRD = round(frac).
func setDivisors(index uint8, baud uint32) {
	r := uart0.Instances[index]
	div := (8 * uint64(rp2040.PeriFrequencyHz)) / uint64(baud)
	ibrd := uint32(div >> 7)
	fbrd := uint32(((div & 0x7F) + 1) / 2)
	switch {
	case ibrd == 0:
		ibrd, fbrd = 1, 0
	case ibrd >= 0xFFFF:
		ibrd, fbrd = 0xFFFF, 0
	}
	r.Uartibrd.Store(ibrd)
	r.Uartfbrd.Store(fbrd)
}
