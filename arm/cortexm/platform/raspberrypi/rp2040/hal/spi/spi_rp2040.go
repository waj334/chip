//go:build rp2040

// Package spi drives the RP2040 PL022 SPI controllers (SPI0, SPI1) in host mode.
package spi

import (
	"io"
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/spi0"
	corehal "pkg.si-go.dev/chip/core/hal"
)

// Mode selects the SPI clock polarity (CPOL) and phase (CPHA).
type Mode uint8

const (
	Mode0 Mode = 0 // CPOL=0, CPHA=0
	Mode1 Mode = 1 // CPOL=0, CPHA=1
	Mode2 Mode = 2 // CPOL=1, CPHA=0
	Mode3 Mode = 3 // CPOL=1, CPHA=1
)

// Config configures an SPI instance in host mode. Zero values default to
// 1 MHz, Mode0, 8-bit frames.
//
// CS is driven as a GPIO by Select/Deselect. The PL022 hardware chip select
// pulses between every frame in Motorola mode with CPHA=0, which most devices
// do not tolerate, so it is never routed to the SPI function.
type Config struct {
	SCK pin.Pin
	SDO pin.Pin // TX
	SDI pin.Pin // RX
	CS  pin.Pin

	BaudHz        uint32
	Mode          Mode
	CharacterSize uint8 // 4..8
}

type _spi struct {
	index   uint8
	enabled bool
	cs      pin.Pin
	mutex   sync.Mutex
}

var (
	spiInstances = [2]_spi{{index: 0, cs: pin.NoPin}, {index: 1, cs: pin.NoPin}}
	SPI0         = &spiInstances[0]
	SPI1         = &spiInstances[1]
)

var _ io.ReadWriter = (*_spi)(nil)

const (
	cr0SPO      = spi0.RegisterSspcr0FieldSpoMask
	cr0SPH      = spi0.RegisterSspcr0FieldSphMask
	cr0SCRShift = spi0.RegisterSspcr0FieldScrShift
	cr0DSSShift = spi0.RegisterSspcr0FieldDssShift

	cr1SSE = spi0.RegisterSspcr1FieldSseMask

	srTNF = spi0.RegisterSspsrFieldTnfMask
	srRNE = spi0.RegisterSspsrFieldRneMask
	srBSY = spi0.RegisterSspsrFieldBsyMask

	fifoDepth = 8
)

// Pin roles within an SPI function group (GPIO n: SPI (n>>3)&1, role n&3).
const (
	roleRX  = 0
	roleCS  = 1
	roleSCK = 2
	roleTX  = 3
)

func (s *_spi) resetMask() uint32 {
	if s.index == 1 {
		return rp2040.ResetBitSPI1
	}
	return rp2040.ResetBitSPI0
}

// pinOK reports whether p is unused (NoPin) or GPIO n with SPI (n>>3)&1 in role n&3.
func (s *_spi) pinOK(p pin.Pin, role uint8) bool {
	return p == pin.NoPin || (p < pin.NumPins && uint8((p>>3)&1) == s.index && uint8(p&3) == role)
}

// clockDivisors finds the PL022 prescale (even, 2..254) and SCR (0..255)
// giving the highest SCK frequency not above baud: f = clk / (cpsr * (scr+1)).
func clockDivisors(clk, baud uint32) (cpsr, scr uint32, ok bool) {
	if baud == 0 || baud > clk/2 {
		return 0, 0, false
	}
	for cpsr = 2; cpsr <= 254; cpsr += 2 {
		if uint64(clk) < uint64(cpsr+2)*256*uint64(baud) {
			break
		}
	}
	if cpsr > 254 {
		return 0, 0, false
	}
	for scr = 256; scr > 1; scr-- {
		if clk/(cpsr*(scr-1)) > baud {
			break
		}
	}
	return cpsr, scr - 1, true
}

// Configure resets the SPI block, routes its pins and applies cfg.
func (s *_spi) Configure(cfg Config) error {
	if cfg.BaudHz == 0 {
		cfg.BaudHz = 1_000_000
	}
	if cfg.CharacterSize == 0 {
		cfg.CharacterSize = 8
	}
	if cfg.CharacterSize < 4 || cfg.CharacterSize > 8 || cfg.Mode > Mode3 {
		return corehal.ErrInvalidConfig
	}
	if cfg.SCK == pin.NoPin || !s.pinOK(cfg.SCK, roleSCK) || !s.pinOK(cfg.SDO, roleTX) ||
		!s.pinOK(cfg.SDI, roleRX) || (cfg.CS != pin.NoPin && cfg.CS >= pin.NumPins) {
		return corehal.ErrInvalidPinout
	}
	cpsr, scr, ok := clockDivisors(rp2040.PeriFrequencyHz, cfg.BaudHz)
	if !ok {
		return corehal.ErrInvalidConfig
	}

	s.mutex.Lock()
	rp2040.ResetPeripheral(s.resetMask())
	r := spi0.Instances[s.index]

	cr0 := (scr << cr0SCRShift) | (uint32(cfg.CharacterSize-1) << cr0DSSShift)
	if cfg.Mode&2 != 0 {
		cr0 |= cr0SPO
	}
	if cfg.Mode&1 != 0 {
		cr0 |= cr0SPH
	}
	r.Sspcpsr.Store(cpsr)
	r.Sspcr0.Store(cr0)
	r.Sspcr1.Store(cr1SSE)

	cfg.SCK.SetFunction(pin.FuncSPI)
	if cfg.SDO != pin.NoPin {
		cfg.SDO.SetFunction(pin.FuncSPI)
	}
	if cfg.SDI != pin.NoPin {
		cfg.SDI.SetFunction(pin.FuncSPI)
	}
	s.cs = cfg.CS
	if s.cs != pin.NoPin {
		s.cs.High()
		s.cs.SetMode(pin.Output)
	}
	s.enabled = true
	s.mutex.Unlock()
	return nil
}

// transfer clocks max(len(rx), len(tx)) frames, sending tx (0 once exhausted)
// and storing received frames into rx. It keeps at most fifoDepth frames in
// flight so the RX FIFO can never overflow.
func (s *_spi) transfer(rx, tx []byte) {
	r := spi0.Instances[s.index]
	n := len(rx)
	if len(tx) > n {
		n = len(tx)
	}

	// Discard anything left in the RX FIFO.
	for r.Sspsr.Load()&srRNE != 0 {
		_ = r.Sspdr.Load()
	}

	sent, recv := 0, 0
	for recv < n {
		progressed := false
		for sent < n && sent-recv < fifoDepth && r.Sspsr.Load()&srTNF != 0 {
			var b byte
			if sent < len(tx) {
				b = tx[sent]
			}
			r.Sspdr.Store(uint32(b))
			sent++
			progressed = true
		}
		for recv < sent && r.Sspsr.Load()&srRNE != 0 {
			b := byte(r.Sspdr.Load())
			if recv < len(rx) {
				rx[recv] = b
			}
			recv++
			progressed = true
		}
		if !progressed {
			runtime.Gosched()
		}
	}
	for r.Sspsr.Load()&srBSY != 0 {
	}
}

// Read clocks out zeros and fills p with the received frames.
func (s *_spi) Read(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(p, nil)
	s.mutex.Unlock()
	return len(p), nil
}

// Write sends p and discards the received frames.
func (s *_spi) Write(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(nil, p)
	s.mutex.Unlock()
	return len(p), nil
}

// Transact performs a full-duplex transfer of max(len(rx), len(tx)) frames.
func (s *_spi) Transact(rx []byte, tx []byte) error {
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(rx, tx)
	s.mutex.Unlock()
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
