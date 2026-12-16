//go:build imxrt1062

// Package uart drives the NXP i.MX RT1062 Low-Power UARTs (LPUART1..LPUART8)
// from the 24 MHz crystal oscillator clock root.
package uart

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/lpuart1"
	corehal "pkg.si-go.dev/chip/core/hal"
	coreuart "pkg.si-go.dev/chip/core/hal/uart"
	"pkg.si-go.dev/chip/core/ringbuffer"
)

// Parity selects the UART parity mode.
type Parity uint8

const (
	ParityNone Parity = iota
	ParityEven
	ParityOdd
)

// Config configures an LPUART instance. Zero values default to 115200 8N1.
type Config struct {
	TX     pin.Pin
	RX     pin.Pin
	RXBuf  []byte // Optional custom RX ring buffer (defaults to internal 256-byte buffer)
	Baud   uint32
	Stop   uint8 // 1 or 2 stop bits
	Parity Parity
}

// UART is an i.MX RT1062 LPUART peripheral (LPUART1..LPUART8).
type UART struct {
	index      uint8
	irq        cortexm.Interrupt
	configured bool
	rxMutex    sync.Mutex
	txMutex    sync.Mutex
	rxBuf      ringbuffer.RingBuffer
	defaultRX  [256]byte
}

var (
	LPUART1 = &UART{index: 0, irq: imxrt1062.IrqLpuart1}
	LPUART2 = &UART{index: 1, irq: imxrt1062.IrqLpuart2}
	LPUART3 = &UART{index: 2, irq: imxrt1062.IrqLpuart3}
	LPUART4 = &UART{index: 3, irq: imxrt1062.IrqLpuart4}
	LPUART5 = &UART{index: 4, irq: imxrt1062.IrqLpuart5}
	LPUART6 = &UART{index: 5, irq: imxrt1062.IrqLpuart6}
	LPUART7 = &UART{index: 6, irq: imxrt1062.IrqLpuart7}
	LPUART8 = &UART{index: 7, irq: imxrt1062.IrqLpuart8}
)

var instances = [8]*UART{LPUART1, LPUART2, LPUART3, LPUART4, LPUART5, LPUART6, LPUART7, LPUART8}

var _ coreuart.UART = (*UART)(nil)

const (
	ctrlRE   uint32 = 1 << 18
	ctrlTE   uint32 = 1 << 19
	ctrlILIE uint32 = 1 << 20
	ctrlRIE  uint32 = 1 << 21
	ctrlTCIE uint32 = 1 << 22
	ctrlTIE  uint32 = 1 << 23
	ctrlPE   uint32 = 1 << 1
	ctrlPT   uint32 = 1 << 0
	ctrlM    uint32 = 1 << 4

	statOR   uint32 = 1 << 19
	statNF   uint32 = 1 << 18
	statFE   uint32 = 1 << 17
	statPF   uint32 = 1 << 16
	statIDLE uint32 = 1 << 20
	statRDRF uint32 = 1 << 21
	statTC   uint32 = 1 << 22
	statTDRE uint32 = 1 << 23

	fifoRXFE    uint32 = 1 << 3
	fifoTXFE    uint32 = 1 << 7
	fifoRXFLUSH uint32 = 1 << 14
	fifoTXFLUSH uint32 = 1 << 15
)

func ungateClock(index uint8) {
	switch index {
	case 0: // LPUART1: CCGR5 CG12
		ccm.Ccm.Ccgr5.StoreBits(3 << 24)
	case 1: // LPUART2: CCGR0 CG14
		ccm.Ccm.Ccgr0.StoreBits(3 << 28)
	case 2: // LPUART3: CCGR0 CG6
		ccm.Ccm.Ccgr0.StoreBits(3 << 12)
	case 3: // LPUART4: CCGR1 CG12
		ccm.Ccm.Ccgr1.StoreBits(3 << 24)
	case 4: // LPUART5: CCGR3 CG1
		ccm.Ccm.Ccgr3.StoreBits(3 << 2)
	case 5: // LPUART6: CCGR3 CG3
		ccm.Ccm.Ccgr3.StoreBits(3 << 6)
	case 6: // LPUART7: CCGR5 CG13
		ccm.Ccm.Ccgr5.StoreBits(3 << 26)
	case 7: // LPUART8: CCGR6 CG7
		ccm.Ccm.Ccgr6.StoreBits(3 << 14)
	}
}

func configureUARTPin(inst uint8, p pin.Pin, isTX bool) error {
	if !p.Valid() {
		return nil
	}
	for i := range lpuartPinMuxes {
		m := &lpuartPinMuxes[i]
		if m.p == p && m.inst == inst && m.isTX == isTX {
			// Hysteresis + 47k pull-up + medium speed + DSE=6 so idle RX/TX stay high.
			p.SetPadControl(pin.PadHYS | pin.PadPKE | pin.PadPUE | pin.PadPUS47KUp | (2 << pin.PadSpeedShift) | (6 << pin.PadDSEShift))
			p.SetAltMux(m.alt, false)
			pin.SelectDaisy(m.daisyOff, m.daisyVal)
			return nil
		}
	}
	return corehal.ErrInvalidPinout
}

// Configure initializes the LPUART peripheral, pin muxes, hardware FIFOs, and
// interrupt-driven RX ring buffer.
func (u *UART) Configure(cfg Config) error {
	if !cfg.TX.Valid() && !cfg.RX.Valid() {
		return corehal.ErrInvalidPinout
	}
	if err := configureUARTPin(u.index, cfg.TX, true); err != nil {
		return err
	}
	if err := configureUARTPin(u.index, cfg.RX, false); err != nil {
		return err
	}

	baud := cfg.Baud
	if baud == 0 {
		baud = 115_200
	}

	ungateClock(u.index)
	hw := lpuart1.Instances[u.index]

	u.irq.Disable()
	// Software reset LPUART.
	hw.Global.Store(1 << 1)
	hw.Global.Store(0)

	rxSlice := cfg.RXBuf
	if len(rxSlice) == 0 {
		rxSlice = u.defaultRX[:]
	}
	u.rxBuf = ringbuffer.FromBytes(rxSlice)

	baudReg, err := computeBaudReg(imxrt1062.UARTClockFrequencyHz, baud, cfg.Stop == 2)
	if err != nil {
		return err
	}
	hw.Baud.Store(baudReg)

	// Enable TX & RX hardware FIFOs; RX watermark = 1, TX watermark = 0.
	hw.Water.Store(1 << 16)
	hw.Fifo.Store(fifoRXFE | fifoTXFE | fifoRXFLUSH | fifoTXFLUSH)
	hw.Stat.Store(statOR | statNF | statFE | statPF | statIDLE)

	var ctrl uint32
	if cfg.Parity != ParityNone {
		// LPUART counts the parity bit in M (9-bit frame = 8 data + 1 parity).
		ctrl |= ctrlPE | ctrlM
		if cfg.Parity == ParityOdd {
			ctrl |= ctrlPT
		}
	}
	if cfg.TX.Valid() {
		ctrl |= ctrlTE
	}
	if cfg.RX.Valid() {
		ctrl |= ctrlRE | ctrlRIE | ctrlILIE
	}
	hw.Ctrl.Store(ctrl)

	if cfg.RX.Valid() {
		u.irq.SetPriority(0x80)
		u.irq.Enable()
	}
	u.configured = true
	return nil
}

func computeBaudReg(srcHz, baud uint32, twoStop bool) (uint32, error) {
	if baud == 0 || baud > srcHz/4 {
		return 0, corehal.ErrInvalidParameter
	}
	var (
		bestOSR uint32 = 16
		bestSBR uint32 = 1
		bestErr uint32 = 0xFFFF_FFFF
	)
	for osr := uint32(4); osr <= 32; osr++ {
		sbr := (srcHz + (baud*osr)/2) / (baud * osr)
		if sbr == 0 || sbr > 0x1FFF {
			continue
		}
		actual := srcHz / (osr * sbr)
		var diff uint32
		if actual >= baud {
			diff = actual - baud
		} else {
			diff = baud - actual
		}
		if diff <= bestErr {
			bestErr = diff
			bestOSR = osr
			bestSBR = sbr
		}
	}
	reg := ((bestOSR - 1) << 24) | (bestSBR & 0x1FFF)
	if bestOSR <= 7 {
		reg |= 1 << 17 // BOTHEDGE required for OSR 4..7
	}
	if twoStop {
		reg |= 1 << 13 // SBNS
	}
	return reg, nil
}

// SetBaudRate updates the UART line rate after draining the transmitter.
func (u *UART) SetBaudRate(hz uint32) error {
	if !u.configured {
		return corehal.ErrInvalidState
	}
	_ = u.Flush()
	hw := lpuart1.Instances[u.index]
	twoStop := (hw.Baud.Load() & (1 << 13)) != 0
	baudReg, err := computeBaudReg(imxrt1062.UARTClockFrequencyHz, hz, twoStop)
	if err != nil {
		return err
	}
	u.txMutex.Lock()
	ctrl := hw.Ctrl.Load()
	hw.Ctrl.Store(ctrl &^ (ctrlTE | ctrlRE))
	hw.Baud.Store(baudReg)
	hw.Ctrl.Store(ctrl)
	u.txMutex.Unlock()
	return nil
}

// Buffered returns the number of received bytes waiting in the ring buffer.
func (u *UART) Buffered() int {
	return u.rxBuf.Len()
}

// Read waits until at least one byte has been received and copies buffered
// bytes into p.
func (u *UART) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if !u.configured {
		return 0, corehal.ErrInvalidState
	}
	u.rxMutex.Lock()
	defer u.rxMutex.Unlock()
	for {
		state := cortexm.DisableInterrupts()
		u.drainRXHardware()
		cortexm.EnableInterrupts(state)
		if n := u.rxBuf.Read(p); n > 0 {
			return n, nil
		}
		runtime.Gosched()
	}
}

// Write transmits p over LPUART.
func (u *UART) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if !u.configured {
		return 0, corehal.ErrInvalidState
	}
	hw := lpuart1.Instances[u.index]
	u.txMutex.Lock()
	for i := 0; i < len(p); i++ {
		for hw.Stat.Load()&statTDRE == 0 {
			runtime.Gosched()
		}
		hw.Data.Store(uint32(p[i]))
	}
	u.txMutex.Unlock()
	return len(p), nil
}

// WriteString transmits s over LPUART without allocating a byte slice.
func (u *UART) WriteString(s string) (int, error) {
	if len(s) == 0 {
		return 0, nil
	}
	if !u.configured {
		return 0, corehal.ErrInvalidState
	}
	hw := lpuart1.Instances[u.index]
	u.txMutex.Lock()
	for i := 0; i < len(s); i++ {
		for hw.Stat.Load()&statTDRE == 0 {
			runtime.Gosched()
		}
		hw.Data.Store(uint32(s[i]))
	}
	u.txMutex.Unlock()
	return len(s), nil
}

// Flush waits until both the TX FIFO and shift register have completely drained.
func (u *UART) Flush() error {
	if !u.configured {
		return nil
	}
	hw := lpuart1.Instances[u.index]
	for hw.Stat.Load()&statTC == 0 {
		runtime.Gosched()
	}
	return nil
}

func (u *UART) drainRXHardware() {
	hw := lpuart1.Instances[u.index]
	for ((hw.Water.Load() >> 24) & 0x7) > 0 {
		u.rxBuf.WriteByte(byte(hw.Data.Load()))
	}
}

func (u *UART) handleIRQ() {
	hw := lpuart1.Instances[u.index]
	u.drainRXHardware()
	stat := hw.Stat.Load()
	if clear := stat & (statOR | statNF | statFE | statPF | statIDLE); clear != 0 {
		hw.Stat.Store(clear)
	}
}

//sigo:interrupt lpuart1Handler Lpuart1Handler
func lpuart1Handler() { LPUART1.handleIRQ() }

//sigo:interrupt lpuart2Handler Lpuart2Handler
func lpuart2Handler() { LPUART2.handleIRQ() }

//sigo:interrupt lpuart3Handler Lpuart3Handler
func lpuart3Handler() { LPUART3.handleIRQ() }

//sigo:interrupt lpuart4Handler Lpuart4Handler
func lpuart4Handler() { LPUART4.handleIRQ() }

//sigo:interrupt lpuart5Handler Lpuart5Handler
func lpuart5Handler() { LPUART5.handleIRQ() }

//sigo:interrupt lpuart6Handler Lpuart6Handler
func lpuart6Handler() { LPUART6.handleIRQ() }

//sigo:interrupt lpuart7Handler Lpuart7Handler
func lpuart7Handler() { LPUART7.handleIRQ() }

//sigo:interrupt lpuart8Handler Lpuart8Handler
func lpuart8Handler() { LPUART8.handleIRQ() }
