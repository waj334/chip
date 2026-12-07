//go:build stm32h7x7

package uart

import (
	"runtime"
	"sync"
	"time"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/rcc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/usart"
	"pkg.si-go.dev/chip/core/ringbuffer"

	coreuart "pkg.si-go.dev/chip/core/hal/uart"
)

var _ coreuart.UART = USART1

type _error int

const (
	USART1 USART = 0
	USART2 USART = 1
	USART3 USART = 2
	UART4  USART = 3
	UART5  USART = 4
	USART6 USART = 5
	UART7  USART = 6
	UART8  USART = 7

	errTimeout     _error = -1
	defaultTimeout        = 100 * time.Millisecond
)

func (e _error) Error() string {
	switch e {
	case 0:
		return "uart: no error"
	case errTimeout:
		return "uart: timeout"
	default:
		return "uart: unknown error"
	}
}

// Per-instance driver state lives in static arrays because USART is a value
// handle. rxRings extend the 16-byte hardware FIFO; Read and Buffered drain
// the FIFO into them so Buffered can report an exact count.
var (
	txMutex  [8]sync.Mutex
	rxMutex  [8]sync.Mutex
	rxRings  [8]ringbuffer.RingBuffer
	rxStores [8][128]byte
)

// USART identifies one STM32H7x7 USART/UART instance (USART1..3, UART4/5,
// USART6, UART7/8). It implements core/hal/uart.UART.
type USART uint8

type Config struct {
	Enable          bool
	ReceiveEnabled  bool
	TransmitEnabled bool
	CharacterSize   uint8
	Baud            uint32
	TX              pin.Pin
	RX              pin.Pin
	CTS             pin.Pin
	RTS             pin.Pin
	CK              pin.Pin
	NumStopBits     uint8
}

const (
	_TX = iota + 1
	_RX
	_CTS
	_RTS
	_CK
)

func altFunction(p pin.Pin, t int, instance USART) (mode corepin.Mode, err error) {
	tt := 0
	switch instance {
	case USART1:
		switch p {
		case pin.PA8:
			tt, mode = _CK, pin.Alt7
		case pin.PA9:
			tt, mode = _TX, pin.Alt7
		case pin.PA10:
			tt, mode = _RX, pin.Alt7
		case pin.PA11:
			tt, mode = _CTS, pin.Alt7
		case pin.PA12:
			tt, mode = _RTS, pin.Alt7
		case pin.PB6:
			tt, mode = _TX, pin.Alt7
		case pin.PB7:
			tt, mode = _RX, pin.Alt7
		case pin.PB14:
			tt, mode = _TX, pin.Alt4
		case pin.PB15:
			tt, mode = _RX, pin.Alt4
		}
	case USART2:
		switch p {
		case pin.PA0:
			tt, mode = _CTS, pin.Alt7
		case pin.PA1:
			tt, mode = _RTS, pin.Alt7
		case pin.PA2:
			tt, mode = _TX, pin.Alt7
		case pin.PA3:
			tt, mode = _RX, pin.Alt7
		case pin.PA4:
			tt, mode = _CK, pin.Alt7
		case pin.PD3:
			tt, mode = _CTS, pin.Alt7
		case pin.PD4:
			tt, mode = _RTS, pin.Alt7
		case pin.PD5:
			tt, mode = _TX, pin.Alt7
		case pin.PD6:
			tt, mode = _RX, pin.Alt7
		case pin.PD7:
			tt, mode = _CK, pin.Alt7
		}
	case USART3:
		switch p {
		case pin.PB10:
			tt, mode = _TX, pin.Alt7
		case pin.PB11:
			tt, mode = _RX, pin.Alt7
		case pin.PB12:
			tt, mode = _CK, pin.Alt7
		case pin.PB13:
			tt, mode = _CTS, pin.Alt7
		case pin.PB14:
			tt, mode = _RTS, pin.Alt7
		case pin.PC10:
			tt, mode = _TX, pin.Alt7
		case pin.PC11:
			tt, mode = _RX, pin.Alt7
		case pin.PC12:
			tt, mode = _CK, pin.Alt7
		case pin.PD8:
			tt, mode = _TX, pin.Alt7
		case pin.PD9:
			tt, mode = _RX, pin.Alt7
		case pin.PD10:
			tt, mode = _CK, pin.Alt7
		case pin.PD11:
			tt, mode = _CTS, pin.Alt7
		case pin.PD12:
			tt, mode = _RTS, pin.Alt7
		}
	case UART4:
		switch p {
		case pin.PA0:
			tt, mode = _TX, pin.Alt8
		case pin.PA1:
			tt, mode = _RX, pin.Alt8
		case pin.PA11:
			tt, mode = _RX, pin.Alt6
		case pin.PA12:
			tt, mode = _TX, pin.Alt6
		case pin.PA14:
			tt, mode = _RTS, pin.Alt8
		case pin.PB0:
			tt, mode = _CTS, pin.Alt8
		case pin.PB8:
			tt, mode = _RX, pin.Alt8
		case pin.PB9:
			tt, mode = _TX, pin.Alt8
		case pin.PB14:
			tt, mode = _RTS, pin.Alt8
		case pin.PB15:
			tt, mode = _CTS, pin.Alt8
		case pin.PC10:
			tt, mode = _TX, pin.Alt8
		case pin.PC11:
			tt, mode = _RX, pin.Alt8
		case pin.PD0:
			tt, mode = _RX, pin.Alt8
		case pin.PD1:
			tt, mode = _TX, pin.Alt8
		case pin.PH13:
			tt, mode = _TX, pin.Alt8
		case pin.PI9:
			tt, mode = _RX, pin.Alt8
		}
	case UART5:
		switch p {
		case pin.PB5:
			tt, mode = _RX, pin.Alt14
		case pin.PB6:
			tt, mode = _TX, pin.Alt14
		case pin.PB12:
			tt, mode = _RX, pin.Alt14
		case pin.PB13:
			tt, mode = _TX, pin.Alt14
		case pin.PC8:
			tt, mode = _RTS, pin.Alt8
		case pin.PC9:
			tt, mode = _CTS, pin.Alt8
		case pin.PC12:
			tt, mode = _TX, pin.Alt8
		case pin.PD2:
			tt, mode = _RX, pin.Alt8
		}
	case USART6:
		switch p {
		case pin.PC6:
			tt, mode = _TX, pin.Alt7
		case pin.PC7:
			tt, mode = _RX, pin.Alt7
		case pin.PC8:
			tt, mode = _CK, pin.Alt7
		case pin.PG7:
			tt, mode = _CK, pin.Alt7
		case pin.PG8:
			tt, mode = _RTS, pin.Alt7
		case pin.PG9:
			tt, mode = _RX, pin.Alt7
		case pin.PG12:
			tt, mode = _RTS, pin.Alt7
		case pin.PG13:
			tt, mode = _CTS, pin.Alt7
		case pin.PG14:
			tt, mode = _TX, pin.Alt7
		case pin.PG15:
			tt, mode = _CTS, pin.Alt7
		}
	case UART7:
		switch p {
		case pin.PA8:
			tt, mode = _RX, pin.Alt11
		case pin.PA15:
			tt, mode = _TX, pin.Alt11
		case pin.PB3:
			tt, mode = _RX, pin.Alt11
		case pin.PB4:
			tt, mode = _TX, pin.Alt11
		case pin.PE7:
			tt, mode = _RX, pin.Alt7
		case pin.PE8:
			tt, mode = _TX, pin.Alt7
		case pin.PE9:
			tt, mode = _RTS, pin.Alt7
		case pin.PE10:
			tt, mode = _CTS, pin.Alt7
		case pin.PF6:
			tt, mode = _RX, pin.Alt7
		case pin.PF7:
			tt, mode = _TX, pin.Alt7
		case pin.PF8:
			tt, mode = _RTS, pin.Alt7
		case pin.PF9:
			tt, mode = _CTS, pin.Alt7
		}
	case UART8:
		switch p {
		case pin.PD14:
			tt, mode = _CTS, pin.Alt8
		case pin.PD15:
			tt, mode = _RTS, pin.Alt8
		case pin.PE0:
			tt, mode = _RX, pin.Alt8
		case pin.PE1:
			tt, mode = _TX, pin.Alt8
		}
	}

	if mode == 0 || tt != t {
		err = corehal.ErrInvalidPinout
	}
	return
}

func (u USART) Configure(cfg Config) error {
	p := usart.Instances[u]

	// Disable the peripheral first.
	p.Cr1.SetUe(false)
	for p.Cr1.GetUe() {
	}

	var altTX, altRX, altCTS, altRTS, altCK corepin.Mode
	var err error

	if cfg.TX != 0 {
		altTX, err = altFunction(cfg.TX, _TX, u)
		if err != nil {
			return err
		}
	}

	if cfg.RX != 0 {
		altRX, err = altFunction(cfg.RX, _RX, u)
		if err != nil {
			return err
		}
	}

	if cfg.CTS != 0 {
		altCTS, err = altFunction(cfg.CTS, _CTS, u)
		if err != nil {
			return err
		}
	}

	if cfg.RTS != 0 {
		altRTS, err = altFunction(cfg.RX, _RTS, u)
		if err != nil {
			return err
		}
	}

	if cfg.CK != 0 {
		altCK, err = altFunction(cfg.CK, _CK, u)
		if err != nil {
			return err
		}
	}

	// Enable/disable the respective USART peripheral clock.
	switch u {
	case 0:
		rcc.Rcc.Apb2enr.SetUsart1en(cfg.Enable)
	case 1:
		rcc.Rcc.Apb1lenr.SetUsart2en(cfg.Enable)
	case 2:
		rcc.Rcc.Apb1lenr.SetUsart3en(cfg.Enable)
	case 3:
		rcc.Rcc.Apb1lenr.SetUart4en(cfg.Enable)
	case 4:
		rcc.Rcc.Apb1lenr.SetUart5en(cfg.Enable)
	case 5:
		rcc.Rcc.Apb2enr.SetUsart6en(cfg.Enable)
	case 6:
		rcc.Rcc.Apb1lenr.SetUsart7en(cfg.Enable)
	case 7:
		rcc.Rcc.Apb1lenr.SetUsart8en(cfg.Enable)
	}

	if !cfg.Enable {
		return nil
	}

	// Configure the GPIO pins.
	cfg.TX.SetMode(pin.AltFunction | altTX)
	cfg.RX.SetMode(pin.AltFunction | altRX)
	cfg.CTS.SetMode(pin.AltFunction | altCTS)
	cfg.RTS.SetMode(pin.AltFunction | altRTS)
	cfg.CK.SetMode(pin.AltFunction | altCK)

	// Set word length.
	switch cfg.CharacterSize {
	case 7:
		p.Cr1.SetM0(false)
		p.Cr1.SetM1(true)
	case 8:
		p.Cr1.SetM0(false)
		p.Cr1.SetM1(false)
	case 9:
		p.Cr1.SetM0(true)
		p.Cr1.SetM1(false)
	}

	// Set the baud rate.
	volatile.StoreUint32((*uint32)(&p.Brr), u.divisor(cfg.Baud))
	rxRings[u] = ringbuffer.FromBytes(rxStores[u][:])

	// Set the number of stop bits.
	p.Cr2.SetStop(cfg.NumStopBits)

	// Enable/disable the transmitter and receiver.
	p.Cr1.SetTe(cfg.TransmitEnabled)
	p.Cr1.SetRe(cfg.ReceiveEnabled)

	// Enable the FIFO.
	p.Cr1.SetFifoen(true)

	// Enable the USART.
	p.Cr1.SetUe(true)
	for !p.Cr1.GetUe() {
	}

	return nil
}

// Read implements core/hal/uart.UART. It waits (yielding to other goroutines)
// until at least one byte has been received, then returns what is buffered.
func (u USART) Read(s []byte) (n int, err error) {
	if len(s) == 0 {
		return 0, nil
	}
	if rxRings[u].Cap() == 0 {
		return 0, corehal.ErrInvalidState
	}
	rxMutex[u].Lock()
	defer rxMutex[u].Unlock()
	for {
		u.drainRX()
		if n = rxRings[u].Read(s); n > 0 {
			return n, nil
		}
		runtime.Gosched()
	}
}

// Buffered returns the number of received bytes waiting to be read.
func (u USART) Buffered() int {
	if rxRings[u].Cap() == 0 {
		return 0
	}
	rxMutex[u].Lock()
	u.drainRX()
	n := rxRings[u].Len()
	rxMutex[u].Unlock()
	return n
}

// drainRX moves bytes from the hardware RX FIFO into the ring. The caller
// holds rxMutex[u]. Bytes that do not fit stay in the FIFO.
func (u USART) drainRX() {
	p := usart.Instances[u]
	ring := &rxRings[u]
	for ring.Free() > 0 && p.Isr.GetRxne() {
		ring.WriteByte(byte(p.Rdr.GetRdr()))
	}
}

// Flush waits until the last written byte has left the shift register.
// Write and WriteString already wait for this, so Flush only waits for a
// concurrent write to finish.
func (u USART) Flush() error {
	txMutex[u].Lock()
	defer txMutex[u].Unlock()
	return u.waitTC()
}

func (u USART) waitTC() error {
	p := usart.Instances[u]
	if !p.Cr1.GetTe() {
		return nil
	}
	deadline := time.Now().Add(defaultTimeout)
	for !p.Isr.GetTc() {
		if time.Now().After(deadline) {
			return errTimeout
		}
		runtime.Gosched()
	}
	return nil
}

// SetBaudRate changes the baud rate after draining the transmitter.
func (u USART) SetBaudRate(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	txMutex[u].Lock()
	defer txMutex[u].Unlock()
	if err := u.waitTC(); err != nil {
		return err
	}
	p := usart.Instances[u]
	p.Cr1.SetUe(false)
	volatile.StoreUint32((*uint32)(&p.Brr), u.divisor(hz))
	p.Cr1.SetUe(true)
	for !p.Cr1.GetUe() {
	}
	return nil
}

// divisor returns the BRR value for baud with 16x oversampling.
func (u USART) divisor(baud uint32) uint32 {
	var sourceClockHz uint64
	switch u {
	case USART1, USART6:
		sourceClockHz = hal.Usart16SourceFrequencyHz
	default:
		sourceClockHz = hal.Usart234578SourceFrequencyHz
	}
	return uint32(sourceClockHz / uint64(baud))
}

func (u USART) Write(s []byte) (n int, err error) {
	mutex := &txMutex[u]
	mutex.Lock()

	p := usart.Instances[u]
	remaining := len(s)

	if remaining == 0 {
		mutex.Unlock()
		return 0, nil
	}

	for remaining > 0 {
		// Fill the FIFO while TXE is set.
		for remaining > 0 && p.Isr.GetTxe() {
			// Write the next character into TDR.
			p.Tdr.SetTdr(uint16(s[n]) & 0x1FF)
			n++
			remaining--
		}
		if remaining > 0 {
			runtime.Gosched()
		}
	}

	// Wait for the TC flag.
	deadline := time.Now().Add(defaultTimeout)
	for !p.Isr.GetTc() {
		if time.Now().After(deadline) {
			mutex.Unlock()
			return n, errTimeout
		}
		runtime.Gosched()
	}

	mutex.Unlock()
	return n, nil
}

func (u USART) WriteString(s string) (n int, err error) {
	mutex := &txMutex[u]
	mutex.Lock()

	p := usart.Instances[u]
	remaining := len(s)

	if remaining == 0 {
		mutex.Unlock()
		return 0, nil
	}

	for remaining > 0 {
		// Fill the FIFO while TXE is set.
		for remaining > 0 && p.Isr.GetTxe() {
			// Write the next character into TDR.
			p.Tdr.SetTdr(uint16(s[n]) & 0x1FF)
			n++
			remaining--
		}
		if remaining > 0 {
			runtime.Gosched()
		}
	}

	// Wait for the TC flag.
	deadline := time.Now().Add(defaultTimeout)
	for !p.Isr.GetTc() {
		if time.Now().After(deadline) {
			mutex.Unlock()
			return n, errTimeout
		}
		runtime.Gosched()
	}

	mutex.Unlock()
	return n, nil
}
