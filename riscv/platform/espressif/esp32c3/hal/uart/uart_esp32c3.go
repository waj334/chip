//go:build esp32c3

// Package uart drives the ESP32-C3 UARTs (UART0, UART1). TX and RX reach
// any pin through the GPIO matrix. Received bytes are buffered from the
// UART interrupt, so the 128-byte hardware FIFO cannot overflow between
// reads.
//
// UART0 is also the console the ROM, the bootloader and esp32c3.Console
// use (GPIO21 TX, GPIO20 RX).
package uart

import (
	"runtime"
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"
	"pkg.si-go.dev/chip/riscv/rv32"

	coreuart "pkg.si-go.dev/chip/core/hal/uart"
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

// UART is an ESP32-C3 UART controller (UART0, UART1).
type UART struct {
	base    uintptr
	periph  esp32c3.Peripheral
	irq     rv32.Interrupt
	txSig   pin.Signal
	rxSig   pin.Signal
	index   uint8
	enabled bool
	txMutex sync.Mutex
	rxMutex sync.Mutex

	rxBuf        [rxBufferSize]byte
	rxHead       uint16 // written by the interrupt handler
	rxTail       uint16
	rxOverflowed bool
}

var (
	instances = [2]UART{
		{base: 0x6000_0000, periph: esp32c3.PeriphUART0, irq: esp32c3.IrqUart0, txSig: pin.SigU0TXD, rxSig: pin.SigU0RXD, index: 0},
		{base: 0x6001_0000, periph: esp32c3.PeriphUART1, irq: esp32c3.IrqUart1, txSig: pin.SigU1TXD, rxSig: pin.SigU1RXD, index: 1},
	}
	UART0 = &instances[0]
	UART1 = &instances[1]
)

var _ coreuart.UART = (*UART)(nil)

// Register offsets and bits.
const (
	regFIFO    = 0x00
	regIntRaw  = 0x04
	regIntSt   = 0x08
	regIntEna  = 0x0C
	regIntClr  = 0x10
	regClkDiv  = 0x14
	regStatus  = 0x1C
	regConf0   = 0x20
	regConf1   = 0x24
	regMemConf = 0x60
	regClkConf = 0x78
	regID      = 0x80

	intRxFIFOFull = 1 << 0
	intRxFIFOOvf  = 1 << 4
	intRxFIFOTout = 1 << 8

	statusRxCntMask  = 0x3FF
	statusTxCntShift = 16
	statusTxCntMask  = 0x3FF << statusTxCntShift

	conf0Parity      = 1 << 0
	conf0ParityEn    = 1 << 1
	conf0BitNumShift = 2
	conf0StopShift   = 4
	conf0FormatMask  = conf0Parity | conf0ParityEn | 3<<conf0BitNumShift | 3<<conf0StopShift

	conf1RxFullThrShift = 0
	conf1RxToutEn       = 1 << 21

	memRxToutThrShift = 16
	memRxToutThrMask  = 0x3FF << memRxToutThrShift

	clkSclkSelXTAL = 3 << 20
	clkSclkEn      = 1 << 22
	clkTxSclkEn    = 1 << 24
	clkRxSclkEn    = 1 << 25

	idRegUpdate = 1 << 31

	fifoDepth = 128
)

func (u *UART) reg(off uintptr) *uint32 { return (*uint32)(unsafe.Pointer(u.base + off)) }
func (u *UART) load(off uintptr) uint32 { return volatile.LoadUint32(u.reg(off)) }
func (u *UART) store(off uintptr, v uint32) {
	volatile.StoreUint32(u.reg(off), v)
}

// sync latches configuration into the UART core clock domain.
func (u *UART) sync() {
	for u.load(regID)&idRegUpdate != 0 {
	}
	u.store(regID, u.load(regID)|idRegUpdate)
	for u.load(regID)&idRegUpdate != 0 {
	}
}

// Configure sets up the UART and connects its pins.
func (u *UART) Configure(cfg Config) error {
	if cfg.Baud == 0 {
		cfg.Baud = 115200
	}
	if cfg.CharacterSize == 0 {
		cfg.CharacterSize = 8
	}
	if cfg.NumStopBits == 0 {
		cfg.NumStopBits = 1
	}
	if cfg.CharacterSize < 5 || cfg.CharacterSize > 8 || cfg.NumStopBits > 2 || cfg.Parity > ParityOdd {
		return corehal.ErrInvalidConfig
	}
	// The divider is 12.4 fixed point and must be at least 1.
	div := (uint64(esp32c3.XTALFrequency)*16 + uint64(cfg.Baud)/2) / uint64(cfg.Baud)
	if div < 16 || div >= 1<<16 {
		return corehal.ErrInvalidConfig
	}

	u.irq.Disable()
	if !u.periph.Enabled() {
		u.periph.Enable()
	}
	esp32c3.PeriphUARTMem.Enable()

	// Let the console UART drain before changing its format.
	for u.load(regStatus)&statusTxCntMask != 0 {
	}

	u.store(regClkConf, clkSclkSelXTAL|clkSclkEn|clkTxSclkEn|clkRxSclkEn)
	u.store(regClkDiv, uint32(div>>4)|uint32(div&15)<<20)

	conf0 := u.load(regConf0) &^ conf0FormatMask
	conf0 |= uint32(cfg.CharacterSize-5) << conf0BitNumShift
	if cfg.NumStopBits == 2 {
		conf0 |= 3 << conf0StopShift
	} else {
		conf0 |= 1 << conf0StopShift
	}
	switch cfg.Parity {
	case ParityEven:
		conf0 |= conf0ParityEn
	case ParityOdd:
		conf0 |= conf0ParityEn | conf0Parity
	}
	u.store(regConf0, conf0)

	// Interrupt when the FIFO holds 64 bytes, or after 10 idle character
	// times with data waiting.
	u.store(regConf1, 64<<conf1RxFullThrShift|conf1RxToutEn)
	u.store(regMemConf, u.load(regMemConf)&^memRxToutThrMask|10<<memRxToutThrShift)
	u.sync()

	if cfg.TX != pin.NoPin {
		cfg.TX.High() // idle level while the matrix switches over
		cfg.TX.ConnectOutput(u.txSig, false)
	}
	if cfg.RX != pin.NoPin {
		cfg.RX.SetPullMode(pin.PullUp)
		cfg.RX.ConnectInput(u.rxSig, false)
	}

	// Drop anything received before now. (RXFIFO_RST does not work on
	// the ESP32-C3: drain by reading.)
	for u.load(regStatus)&statusRxCntMask != 0 {
		u.load(regFIFO)
	}
	u.rxHead, u.rxTail, u.rxOverflowed = 0, 0, false
	u.store(regIntClr, 0xFFFFFFFF)
	u.store(regIntEna, intRxFIFOFull|intRxFIFOTout|intRxFIFOOvf)
	u.enabled = true
	u.irq.Enable()
	return nil
}

// drainFIFO moves received bytes into the ring buffer. Interrupts are
// masked by the caller.
func (u *UART) drainFIFO() {
	for n := u.load(regStatus) & statusRxCntMask; n > 0; n-- {
		c := byte(u.load(regFIFO))
		next := (u.rxHead + 1) % rxBufferSize
		if next == u.rxTail {
			u.rxOverflowed = true
			continue
		}
		u.rxBuf[u.rxHead] = c
		u.rxHead = next
	}
}

func (u *UART) handle() {
	st := u.load(regIntSt)
	u.drainFIFO()
	if st&intRxFIFOOvf != 0 {
		u.rxOverflowed = true
	}
	u.store(regIntClr, st)
}

//sigo:interrupt uart0Handler Uart0Handler
func uart0Handler() { UART0.handle() }

//sigo:interrupt uart1Handler Uart1Handler
func uart1Handler() { UART1.handle() }

// Buffered returns the number of received bytes waiting to be read.
func (u *UART) Buffered() int {
	state := rv32.DisableInterrupts()
	u.drainFIFO()
	n := (int(u.rxHead) - int(u.rxTail) + rxBufferSize) % rxBufferSize
	rv32.EnableInterrupts(state)
	return n
}

// Overflowed reports, and clears, whether received bytes were lost.
func (u *UART) Overflowed() bool {
	state := rv32.DisableInterrupts()
	o := u.rxOverflowed
	u.rxOverflowed = false
	rv32.EnableInterrupts(state)
	return o
}

// Read returns at least one received byte, waiting (and yielding to other
// goroutines) until one arrives.
func (u *UART) Read(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrNotReady
	}
	if len(p) == 0 {
		return 0, nil
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	for u.Buffered() == 0 {
		runtime.Gosched()
	}
	state := rv32.DisableInterrupts()
	n := 0
	for n < len(p) && u.rxTail != u.rxHead {
		p[n] = u.rxBuf[u.rxTail]
		u.rxTail = (u.rxTail + 1) % rxBufferSize
		n++
	}
	rv32.EnableInterrupts(state)
	return n, nil
}

func (u *UART) writeByte(c byte) {
	for (u.load(regStatus)&statusTxCntMask)>>statusTxCntShift >= fifoDepth-1 {
		runtime.Gosched()
	}
	u.store(regFIFO, uint32(c))
}

func (u *UART) Write(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrNotReady
	}
	u.txMutex.Lock()
	for _, c := range p {
		u.writeByte(c)
	}
	u.txMutex.Unlock()
	return len(p), nil
}

func (u *UART) WriteString(s string) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrNotReady
	}
	u.txMutex.Lock()
	for i := 0; i < len(s); i++ {
		u.writeByte(s[i])
	}
	u.txMutex.Unlock()
	return len(s), nil
}

// Flush waits until the TX FIFO is empty and the last character has left
// the shift register.
func (u *UART) Flush() error {
	for u.load(regStatus)&statusTxCntMask != 0 {
		runtime.Gosched()
	}
	const fsmStatus = 0x6C
	for (u.load(fsmStatus)>>4)&0xF != 0 { // ST_UTX_OUT idle
	}
	return nil
}

// SetBaudRate changes the baud rate after draining the transmitter.
func (u *UART) SetBaudRate(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	// The divider is 12.4 fixed point and must be at least 1.
	div := (uint64(esp32c3.XTALFrequency)*16 + uint64(hz)/2) / uint64(hz)
	if div < 16 || div >= 1<<16 {
		return corehal.ErrInvalidParameter
	}
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	if err := u.Flush(); err != nil {
		return err
	}
	u.store(regClkDiv, uint32(div>>4)|uint32(div&15)<<20)
	u.sync()
	return nil
}
