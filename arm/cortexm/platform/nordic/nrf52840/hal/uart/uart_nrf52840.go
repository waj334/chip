//go:build nrf52840

// Package uart drives the nRF52840 EasyDMA UART controllers (UARTE0, UARTE1).
package uart

import (
	"runtime"
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/uarte0"
	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/ringbuffer"

	coreuart "pkg.si-go.dev/chip/core/hal/uart"
)

// Parity selects the UART parity mode.
type Parity uint8

const (
	ParityNone Parity = iota
	ParityEven
)

// Config configures a UARTE instance. Zero values default to 115200 8N1.
type Config struct {
	TX  pin.Pin
	RX  pin.Pin
	RTS pin.Pin
	CTS pin.Pin

	Baud        uint32
	NumStopBits uint8 // 1 or 2
	Parity      Parity
	FlowControl bool
}

// UARTE is an nRF52840 EasyDMA UART (UARTE0, UARTE1).
type UARTE struct {
	index   uint8
	enabled bool
	rxMutex sync.Mutex
	txMutex sync.Mutex

	rxDMABuf [2][1]byte
	rxSlot   uint8
	rxRing   ringbuffer.RingBuffer
	rxStore  [256]byte

	txBuf [64]byte
}

var (
	uartInstances = [2]UARTE{{index: 0}, {index: 1}}
	UARTE0        = &uartInstances[0]
	UARTE1        = &uartInstances[1]
)

var _ coreuart.UART = (*UARTE)(nil)

const (
	uarteEnableVal  uint32 = 8
	uarteDisableVal uint32 = 0

	// INTENSET / INTENCLR bit masks.
	intenEndRx     uint32 = 1 << 4
	intenError     uint32 = 1 << 9
	intenRxStarted uint32 = 1 << 19

	// SHORTS bit masks.
	shortEndRxStartRx uint32 = 1 << 5
)

func baudRegisterValue(baud uint32) uint32 {
	switch {
	case baud == 0:
		return 0x01D60000 // 115200
	case baud <= 1200:
		return 0x0004F000
	case baud <= 2400:
		return 0x0009D000
	case baud <= 4800:
		return 0x0013B000
	case baud <= 9600:
		return 0x00275000
	case baud <= 14400:
		return 0x003AF000
	case baud <= 19200:
		return 0x004EA000
	case baud <= 28800:
		return 0x0075C000
	case baud <= 38400:
		return 0x009D0000
	case baud <= 57600:
		return 0x00EB0000
	case baud <= 76800:
		return 0x013A9000
	case baud <= 115200:
		return 0x01D60000
	case baud <= 230400:
		return 0x03B00000
	case baud <= 250000:
		return 0x04000000
	case baud <= 460800:
		return 0x07400000
	case baud <= 921600:
		return 0x0F000000
	default:
		return 0x10000000 // 1Mbaud
	}
}

func (u *UARTE) irq() cortexm.Interrupt {
	if u.index == 1 {
		return nrf52840.IrqUarte1
	}
	return nrf52840.IrqUarte0Uart0
}

// Configure initializes the UARTE peripheral and starts background EasyDMA RX
// when an RX pin is specified. Pass pin.NoPin for unused pins.
func (u *UARTE) Configure(cfg Config) error {
	if !cfg.TX.Valid() && !cfg.RX.Valid() {
		return corehal.ErrInvalidPinout
	}

	u.txMutex.Lock()
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	defer u.txMutex.Unlock()

	u.irq().Disable()
	r := uarte0.Instances[u.index]
	r.Intenclr.Store(0xFFFFFFFF)
	r.Shorts.Store(0)
	if u.enabled {
		r.Tasksstoprx.Store(1)
		r.Tasksstoptx.Store(1)
		nrf52840.DelayMicros(50)
	}
	r.Enable.Store(uarteDisableVal)

	if cfg.TX.Valid() {
		cfg.TX.High()
		cfg.TX.SetMode(pin.Output)
	}
	if cfg.RX.Valid() {
		cfg.RX.SetPullMode(pin.PullUp)
		cfg.RX.SetMode(pin.Input)
	}
	if cfg.FlowControl && cfg.RTS.Valid() {
		cfg.RTS.High()
		cfg.RTS.SetMode(pin.Output)
	}
	if cfg.FlowControl && cfg.CTS.Valid() {
		cfg.CTS.SetPullMode(pin.PullUp)
		cfg.CTS.SetMode(pin.Input)
	}

	r.Psel.Txd.Store(cfg.TX.PSEL())
	r.Psel.Rxd.Store(cfg.RX.PSEL())
	if cfg.FlowControl {
		r.Psel.Rts.Store(cfg.RTS.PSEL())
		r.Psel.Cts.Store(cfg.CTS.PSEL())
	} else {
		r.Psel.Rts.Store(pin.NoPin.PSEL())
		r.Psel.Cts.Store(pin.NoPin.PSEL())
	}

	var modeCfg uint32
	if cfg.FlowControl {
		modeCfg |= 1 << 0 // HWFC
	}
	if cfg.Parity == ParityEven {
		modeCfg |= 7 << 1 // PARITY = Included (even)
	}
	if cfg.NumStopBits == 2 {
		modeCfg |= 1 << 4 // STOP = Two
	}
	r.Config.Store(modeCfg)
	r.Baudrate.Store(baudRegisterValue(cfg.Baud))

	u.rxRing = ringbuffer.FromBytes(u.rxStore[:])
	r.Enable.Store(uarteEnableVal)
	u.enabled = true

	if cfg.RX.Valid() {
		u.rxSlot = 0
		r.Eventsrxstarted.Store(0)
		r.Eventsendrx.Store(0)
		r.Eventserror.Store(0)
		r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.rxDMABuf[0][0]))))
		r.Rxd.Maxcnt.Store(1)
		// ENDRX_STARTRX automatically restarts reception into the shadow pointer
		// loaded upon RXSTARTED, providing gapless EasyDMA ping-pong RX.
		r.Shorts.Store(shortEndRxStartRx)
		r.Tasksstartrx.Store(1)
		start := nrf52840.Micros()
		for r.Eventsrxstarted.Load() == 0 && nrf52840.Micros()-start < 1_000 {
		}
		r.Eventsrxstarted.Store(0)
		// Preload slot 1 as the shadow pointer for when slot 0 completes.
		r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.rxDMABuf[1][0]))))
		r.Rxd.Maxcnt.Store(1)

		r.Intenset.Store(intenRxStarted | intenEndRx | intenError)
		u.irq().SetPriority(0x80)
		u.irq().Enable()
	}
	return nil
}

func (u *UARTE) handleIRQ() {
	r := uarte0.Instances[u.index]
	// Process ENDRX before RXSTARTED because ENDRX_STARTRX asserts both when a
	// byte finishes and the next DMA transfer immediately starts.
	if r.Eventsendrx.Load() != 0 {
		r.Eventsendrx.Store(0)
		if r.Rxd.Amount.Load() > 0 {
			_ = u.rxRing.WriteByte(u.rxDMABuf[u.rxSlot][0])
		}
		u.rxSlot = (u.rxSlot + 1) & 1
	}
	if r.Eventsrxstarted.Load() != 0 {
		r.Eventsrxstarted.Store(0)
		next := (u.rxSlot + 1) & 1
		r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.rxDMABuf[next][0]))))
		r.Rxd.Maxcnt.Store(1)
	}
	if r.Eventserror.Load() != 0 {
		r.Eventserror.Store(0)
		r.Errorsrc.Store(r.Errorsrc.Load())
	}
}

//sigo:interrupt uarte0Handler Uarte0Uart0Handler
func uarte0Handler() {
	UARTE0.handleIRQ()
}

//sigo:interrupt uarte1Handler Uarte1Handler
func uarte1Handler() {
	UARTE1.handleIRQ()
}

func (u *UARTE) Write(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidConfig
	}
	if len(p) == 0 {
		return 0, nil
	}

	u.txMutex.Lock()
	defer u.txMutex.Unlock()

	r := uarte0.Instances[u.index]
	written := 0
	for written < len(p) {
		chunk := len(p) - written
		if chunk > len(u.txBuf) {
			chunk = len(u.txBuf)
		}
		// Copy through u.txBuf in Data RAM so Flash/rodata slices work safely with EasyDMA.
		copy(u.txBuf[:chunk], p[written:written+chunk])
		r.Eventsendtx.Store(0)
		r.Eventstxstopped.Store(0)
		r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.txBuf[0]))))
		r.Txd.Maxcnt.Store(uint32(chunk))
		cortexm.DSB()
		r.Tasksstarttx.Store(1)

		start := nrf52840.Micros()
		for r.Eventsendtx.Load() == 0 {
			if nrf52840.Micros()-start > 200 {
				runtime.Gosched()
			}
			if nrf52840.Micros()-start > 1_000_000 {
				r.Tasksstoptx.Store(1)
				return written, corehal.ErrTimeout
			}
		}
		r.Eventsendtx.Store(0)
		written += chunk
	}
	return written, nil
}

func (u *UARTE) WriteString(s string) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidConfig
	}
	if len(s) == 0 {
		return 0, nil
	}

	u.txMutex.Lock()
	defer u.txMutex.Unlock()

	r := uarte0.Instances[u.index]
	written := 0
	for written < len(s) {
		chunk := len(s) - written
		if chunk > len(u.txBuf) {
			chunk = len(u.txBuf)
		}
		copy(u.txBuf[:chunk], s[written:written+chunk])
		r.Eventsendtx.Store(0)
		r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&u.txBuf[0]))))
		r.Txd.Maxcnt.Store(uint32(chunk))
		cortexm.DSB()
		r.Tasksstarttx.Store(1)

		start := nrf52840.Micros()
		for r.Eventsendtx.Load() == 0 {
			if nrf52840.Micros()-start > 200 {
				runtime.Gosched()
			}
			if nrf52840.Micros()-start > 1_000_000 {
				r.Tasksstoptx.Store(1)
				return written, corehal.ErrTimeout
			}
		}
		r.Eventsendtx.Store(0)
		written += chunk
	}
	return written, nil
}

// Flush waits for any Write in progress to finish. Write itself returns only
// after EasyDMA has handed the last byte to the transmitter, and the UARTE
// completes the byte in its shift register before honoring STOPTX.
func (u *UARTE) Flush() error {
	if !u.enabled {
		return corehal.ErrInvalidConfig
	}
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	r := uarte0.Instances[u.index]
	r.Eventstxstopped.Store(0)
	r.Tasksstoptx.Store(1)
	start := nrf52840.Micros()
	for r.Eventstxstopped.Load() == 0 {
		if nrf52840.Micros()-start > 10_000 {
			return corehal.ErrTimeout
		}
		runtime.Gosched()
	}
	r.Eventstxstopped.Store(0)
	return nil
}

// SetBaudRate changes the baud rate after draining the transmitter. Rates
// between the UARTE's fixed divisors round up to the next supported rate.
func (u *UARTE) SetBaudRate(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	if err := u.Flush(); err != nil {
		return err
	}
	u.txMutex.Lock()
	defer u.txMutex.Unlock()
	uarte0.Instances[u.index].Baudrate.Store(baudRegisterValue(hz))
	return nil
}

// Buffered returns the number of unread bytes waiting in the RX ring buffer.
func (u *UARTE) Buffered() int {
	return u.rxRing.Len()
}

// ReadByte returns the next received byte or (0, false) if none is available.
func (u *UARTE) ReadByte() (byte, bool) {
	return u.rxRing.ReadByte()
}

// Read implements core/hal/uart.UART. It waits (yielding to other goroutines)
// until at least one byte has been received, then returns what is buffered.
func (u *UARTE) Read(p []byte) (int, error) {
	if !u.enabled {
		return 0, corehal.ErrInvalidConfig
	}
	if len(p) == 0 {
		return 0, nil
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()

	for {
		b, ok := u.rxRing.ReadByte()
		if ok {
			p[0] = b
			n := 1
			for n < len(p) {
				nb, more := u.rxRing.ReadByte()
				if !more {
					break
				}
				p[n] = nb
				n++
			}
			return n, nil
		}
		runtime.Gosched()
	}
}
