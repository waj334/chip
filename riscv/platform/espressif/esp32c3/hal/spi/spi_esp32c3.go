//go:build esp32c3

// Package spi drives the ESP32-C3 general-purpose SPI controller (SPI2,
// also called FSPI) as a full-duplex master. SCK, SDO, SDI and CS reach any
// pin through the GPIO matrix. Transfers go through the controller's
// 64-byte buffer. Chip select belongs to the device driver (see
// core/hal/spi), so a transaction may span several transfers.
package spi

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"

	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

// Mode is the SPI clock mode (CPOL<<1 | CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0 // CPOL 0, CPHA 0
	Mode1 = corespi.Mode1 // CPOL 0, CPHA 1
	Mode2 = corespi.Mode2 // CPOL 1, CPHA 0
	Mode3 = corespi.Mode3 // CPOL 1, CPHA 1
)

// Config configures the controller. Zero BaudHz means 1 MHz; an SDI of
// pin.NoPin leaves it unused.
type Config struct {
	SCK pin.Pin
	SDO pin.Pin // MOSI
	SDI pin.Pin // MISO

	BaudHz   uint32
	Mode     Mode
	LSBFirst bool
}

// GPSPI is the ESP32-C3 general-purpose SPI controller (GP-SPI2).
type GPSPI struct {
	mutex   sync.Mutex
	baud    uint32
	enabled bool
}

var (
	spi2Instance = GPSPI{}

	// SPI2 is the general-purpose SPI controller (GP-SPI2).
	SPI2 = &spi2Instance
)

var _ corespi.SPI = (*GPSPI)(nil)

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
func (s *GPSPI) Configure(cfg Config) error {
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

	user, misc := modeBits(cfg.Mode)
	store(regUser, userDoutDin|userMOSI|userMISO|user)
	store(regUser1, 0)
	store(regUser2, 0)
	store(regMisc, miscCSDisAll|misc)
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

	if cfg.Mode.CPOL() {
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
	s.enabled = true
	return nil
}

// modeBits returns the USER and MISC bits selecting mode. The controller's
// output edge is inverted together with the idle level, so CPHA=0 in the
// idle-high modes needs CK_OUT_EDGE as well.
func modeBits(mode Mode) (user, misc uint32) {
	if mode.CPOL() {
		misc |= miscCkIdleEdge
	}
	if mode.CPOL() != mode.CPHA() {
		user |= userCkOutEdge
	}
	return user, misc
}

// SetMode changes the clock polarity and phase.
func (s *GPSPI) SetMode(mode Mode) error {
	if mode > Mode3 {
		return corehal.ErrInvalidParameter
	}
	if !s.enabled {
		return corehal.ErrNotReady
	}
	user, misc := modeBits(mode)
	s.mutex.Lock()
	store(regUser, load(regUser)&^userCkOutEdge|user)
	store(regMisc, load(regMisc)&^miscCkIdleEdge|misc)
	store(regCmd, cmdUpdate)
	for load(regCmd)&cmdUpdate != 0 {
	}
	s.mutex.Unlock()
	return nil
}

// SetFrequency sets SCK to the fastest rate not above hz and returns it.
func (s *GPSPI) SetFrequency(hz uint32) (uint32, error) {
	if !s.enabled {
		return 0, corehal.ErrNotReady
	}
	if hz == 0 {
		return 0, corehal.ErrInvalidParameter
	}
	clock, actual := clockRegister(hz)
	if actual == 0 {
		return 0, corehal.ErrInvalidParameter
	}
	s.mutex.Lock()
	store(regClock, clock)
	store(regCmd, cmdUpdate)
	for load(regCmd)&cmdUpdate != 0 {
	}
	s.baud = actual
	s.mutex.Unlock()
	return actual, nil
}

// Baud returns the actual SCK rate.
func (s *GPSPI) Baud() uint32 { return s.baud }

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

func (s *GPSPI) exchange(rx, tx []byte, n int) {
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
func (s *GPSPI) Read(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrNotReady
	}
	s.mutex.Lock()
	s.exchange(p, nil, len(p))
	s.mutex.Unlock()
	return len(p), nil
}

// Write sends p, discarding what comes back.
func (s *GPSPI) Write(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrNotReady
	}
	s.mutex.Lock()
	s.exchange(nil, p, len(p))
	s.mutex.Unlock()
	return len(p), nil
}

// Transfer implements core/hal/spi.SPI. The shorter slice is padded (zeros
// sent) or truncated (bytes dropped).
func (s *GPSPI) Transfer(tx, rx []byte) error {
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
