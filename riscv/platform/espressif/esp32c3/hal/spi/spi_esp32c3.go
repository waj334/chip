//go:build esp32c3

// Package spi drives the ESP32-C3 general-purpose SPI controller (SPI2,
// also called FSPI) as a full-duplex master. SCK, SDO, SDI and CS reach any
// pin through the GPIO matrix. Transfers go through the controller's
// 64-byte buffer; CS is a GPIO driven by Select and Deselect, so a
// transaction may span several transfers.
package spi

import (
	"io"
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"
)

// Mode is the SPI clock mode (CPOL<<1 | CPHA).
type Mode uint8

const (
	Mode0 Mode = iota // CPOL 0, CPHA 0
	Mode1             // CPOL 0, CPHA 1
	Mode2             // CPOL 1, CPHA 0
	Mode3             // CPOL 1, CPHA 1
)

// Config configures the controller. Zero BaudHz means 1 MHz; SDI or CS of
// pin.NoPin leaves them unused.
type Config struct {
	SCK pin.Pin
	SDO pin.Pin // MOSI
	SDI pin.Pin // MISO
	CS  pin.Pin

	BaudHz   uint32
	Mode     Mode
	LSBFirst bool
}

type _spi struct {
	mutex   sync.Mutex
	cs      pin.Pin
	baud    uint32
	enabled bool
}

// SPI2 is the general-purpose SPI controller.
var SPI2 = &_spi{cs: pin.NoPin}

var _ io.ReadWriter = SPI2

const (
	base = 0x6002_4000

	regCmd     = 0x00
	regCtrl    = 0x08
	regClock   = 0x0C
	regUser    = 0x10
	regUser1   = 0x14
	regUser2   = 0x18
	regMsDlen  = 0x1C
	regMisc    = 0x20
	regDmaConf = 0x30
	regW0      = 0x98
	regSlave   = 0xE0
	regClkGate = 0xE8

	cmdUpdate = 1 << 23
	cmdUsr    = 1 << 24

	ctrlRdLSB = 1 << 25
	ctrlWrLSB = 1 << 26

	userDoutDin   = 1 << 0
	userCSHold    = 1 << 6
	userCSSetup   = 1 << 7
	userCkOutEdge = 1 << 9
	userMOSI      = 1 << 27
	userMISO      = 1 << 28

	miscCSDisAll   = 0x3F
	miscCkIdleEdge = 1 << 29

	dmaRxAFIFORst  = 1 << 29
	dmaBufAFIFORst = 1 << 30
	dmaAFIFORst    = 1 << 31

	clkEqSysclk = 1 << 31

	gateClkEn     = 1 << 0
	gateMstActive = 1 << 1
	gateMstSelPLL = 1 << 2

	bufferBytes = 64

	sourceHz = esp32c3.PLLAPBFrequency
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

// clockRegister computes CLOCK for the closest rate at or below baud:
// sourceHz / ((pre+1) * (n+1)), pre 0..15, n 1..63.
func clockRegister(baud uint32) (uint32, uint32) {
	if baud >= sourceHz {
		return clkEqSysclk, sourceHz
	}
	bestReg, bestHz := uint32(0), uint32(0)
	for pre := uint32(0); pre < 16; pre++ {
		n := (sourceHz/(pre+1) + baud - 1) / baud // round the divider up
		if n < 2 {
			n = 2
		}
		if n > 64 {
			continue
		}
		hz := sourceHz / ((pre + 1) * n)
		if hz <= baud && hz > bestHz {
			l := n - 1
			h := n/2 - 1
			bestReg = pre<<18 | l<<12 | h<<6 | l
			bestHz = hz
		}
	}
	return bestReg, bestHz
}

// Configure sets up the controller and connects its pins.
func (s *_spi) Configure(cfg Config) error {
	if cfg.SCK == pin.NoPin || cfg.SDO == pin.NoPin || cfg.Mode > Mode3 {
		return corehal.ErrInvalidPinout
	}
	if cfg.BaudHz == 0 {
		cfg.BaudHz = 1_000_000
	}
	clock, hz := clockRegister(cfg.BaudHz)
	if hz == 0 {
		return corehal.ErrInvalidConfig
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()

	esp32c3.PeriphSPI2.Reset()
	store(regClkGate, gateClkEn|gateMstActive|gateMstSelPLL)
	store(regSlave, 0) // master
	store(regClock, clock)
	s.baud = hz

	user := uint32(userDoutDin | userMOSI | userMISO)
	misc := uint32(miscCSDisAll)
	switch cfg.Mode {
	case Mode1:
		user |= userCkOutEdge
	case Mode2:
		misc |= miscCkIdleEdge
		user |= userCkOutEdge
	case Mode3:
		misc |= miscCkIdleEdge
	}
	store(regUser, user)
	store(regUser1, 0)
	store(regUser2, 0)
	store(regMisc, misc)
	ctrl := uint32(0)
	if cfg.LSBFirst {
		ctrl = ctrlRdLSB | ctrlWrLSB
	}
	store(regCtrl, ctrl)
	store(regDmaConf, dmaRxAFIFORst|dmaBufAFIFORst|dmaAFIFORst)
	store(regDmaConf, 0)
	store(regCmd, cmdUpdate)
	for load(regCmd)&cmdUpdate != 0 {
	}

	if cfg.Mode >= Mode2 {
		cfg.SCK.High()
	} else {
		cfg.SCK.Low()
	}
	cfg.SCK.SetOutputMode(pin.PushPull)
	cfg.SDO.SetOutputMode(pin.PushPull)
	cfg.SCK.ConnectOutput(pin.SigFSPICLK, false)
	cfg.SDO.ConnectOutput(pin.SigFSPID, false)
	if cfg.SDI != pin.NoPin {
		cfg.SDI.ConnectInput(pin.SigFSPIQ, false)
	}
	s.cs = cfg.CS
	if s.cs != pin.NoPin {
		s.cs.SetOutputMode(pin.PushPull)
		s.cs.High()
		s.cs.SetMode(pin.Output)
	}
	s.enabled = true
	return nil
}

// Baud returns the actual SCK rate.
func (s *_spi) Baud() uint32 { return s.baud }

// transfer exchanges up to bufferBytes bytes.
func transfer(rx, tx []byte, n int) {
	for i := 0; i < n; i += 4 {
		var w uint32
		for j := 0; j < 4 && i+j < n; j++ {
			b := byte(0)
			if tx != nil {
				b = tx[i+j]
			}
			w |= uint32(b) << (8 * j)
		}
		store(regW0+uintptr(i), w)
	}
	store(regMsDlen, uint32(n*8-1))
	store(regCmd, cmdUpdate)
	for load(regCmd)&cmdUpdate != 0 {
	}
	store(regCmd, cmdUsr)
	for load(regCmd)&cmdUsr != 0 {
	}
	if rx != nil {
		for i := 0; i < n; i += 4 {
			w := load(regW0 + uintptr(i))
			for j := 0; j < 4 && i+j < n; j++ {
				rx[i+j] = byte(w >> (8 * j))
			}
		}
	}
}

func (s *_spi) exchange(rx, tx []byte, n int) {
	for off := 0; off < n; off += bufferBytes {
		m := n - off
		if m > bufferBytes {
			m = bufferBytes
		}
		var r, t []byte
		if rx != nil {
			r = rx[off : off+m]
		}
		if tx != nil {
			t = tx[off : off+m]
		}
		transfer(r, t, m)
	}
}

// Read clocks out zeros and returns what the device sends.
func (s *_spi) Read(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrNotReady
	}
	s.mutex.Lock()
	s.exchange(p, nil, len(p))
	s.mutex.Unlock()
	return len(p), nil
}

// Write sends p, discarding what comes back.
func (s *_spi) Write(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrNotReady
	}
	s.mutex.Lock()
	s.exchange(nil, p, len(p))
	s.mutex.Unlock()
	return len(p), nil
}

// Transact sends tx and receives into rx at the same time. The shorter
// slice is padded (zeros sent) or truncated (bytes dropped).
func (s *_spi) Transact(rx []byte, tx []byte) error {
	if !s.enabled {
		return corehal.ErrNotReady
	}
	n := len(rx)
	if len(tx) > n {
		n = len(tx)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for off := 0; off < n; off += bufferBytes {
		m := n - off
		if m > bufferBytes {
			m = bufferBytes
		}
		var t, r [bufferBytes]byte
		if off < len(tx) {
			copy(t[:], tx[off:])
		}
		transfer(r[:m], t[:m], m)
		if off < len(rx) {
			copy(rx[off:], r[:m])
		}
	}
	return nil
}

// Select drives CS low.
func (s *_spi) Select() {
	if s.cs != pin.NoPin {
		s.cs.Low()
	}
}

// Deselect drives CS high.
func (s *_spi) Deselect() {
	if s.cs != pin.NoPin {
		s.cs.High()
	}
}
