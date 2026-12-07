//go:build rp2040

// Package spi drives the RP2040 PL022 SPI controllers (SPI0, SPI1) in host mode.
package spi

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/spi0"
	corehal "pkg.si-go.dev/chip/core/hal"

	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

// Mode selects the clock polarity (CPOL) and phase (CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0 // CPOL=0, CPHA=0
	Mode1 = corespi.Mode1 // CPOL=0, CPHA=1
	Mode2 = corespi.Mode2 // CPOL=1, CPHA=0
	Mode3 = corespi.Mode3 // CPOL=1, CPHA=1
)

// Config configures an SPI instance in host mode. Zero values default to
// 1 MHz, Mode0, 8-bit frames.
//
// Chip select belongs to the device driver (see core/hal/spi). The PL022
// hardware chip select pulses between every frame in Motorola mode with
// CPHA=0, which most devices do not tolerate, so it is never used.
type Config struct {
	SCK pin.Pin
	SDO pin.Pin // TX
	SDI pin.Pin // RX

	BaudHz        uint32
	Mode          Mode
	CharacterSize uint8 // 4..8
}

// SPI is an RP2040 PL022 SPI controller (SPI0, SPI1).
type SPI struct {
	index   uint8
	enabled bool
	mutex   sync.Mutex
}

var (
	spiInstances = [2]SPI{{index: 0}, {index: 1}}
	SPI0         = &spiInstances[0]
	SPI1         = &spiInstances[1]
)

var _ corespi.SPI = (*SPI)(nil)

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

func (s *SPI) resetMask() uint32 {
	if s.index == 1 {
		return rp2040.ResetBitSPI1
	}
	return rp2040.ResetBitSPI0
}

// pinOK reports whether p is unused (NoPin) or GPIO n with SPI (n>>3)&1 in role n&3.
func (s *SPI) pinOK(p pin.Pin, role uint8) bool {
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
func (s *SPI) Configure(cfg Config) error {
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
		!s.pinOK(cfg.SDI, roleRX) {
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
	if cfg.Mode.CPOL() {
		cr0 |= cr0SPO
	}
	if cfg.Mode.CPHA() {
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
	s.enabled = true
	s.mutex.Unlock()
	return nil
}

// transfer clocks max(len(rx), len(tx)) frames, sending tx (0 once exhausted)
// and storing received frames into rx. It keeps at most fifoDepth frames in
// flight so the RX FIFO can never overflow.
func (s *SPI) transfer(rx, tx []byte) {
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
func (s *SPI) Read(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(p, nil)
	s.mutex.Unlock()
	return len(p), nil
}

// Write sends p and discards the received frames.
func (s *SPI) Write(p []byte) (int, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(nil, p)
	s.mutex.Unlock()
	return len(p), nil
}

// Transfer implements core/hal/spi.SPI.
func (s *SPI) Transfer(tx, rx []byte) error {
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(rx, tx)
	s.mutex.Unlock()
	return nil
}

// SetMode changes the clock polarity and phase.
func (s *SPI) SetMode(mode Mode) error {
	if mode > Mode3 {
		return corehal.ErrInvalidParameter
	}
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	r := spi0.Instances[s.index]
	cr0 := r.Sspcr0.Load() &^ (cr0SPO | cr0SPH)
	if mode.CPOL() {
		cr0 |= cr0SPO
	}
	if mode.CPHA() {
		cr0 |= cr0SPH
	}
	r.Sspcr1.Store(0)
	r.Sspcr0.Store(cr0)
	r.Sspcr1.Store(cr1SSE)
	s.mutex.Unlock()
	return nil
}

// SetFrequency sets SCK to the highest rate not above hz and returns it.
func (s *SPI) SetFrequency(hz uint32) (uint32, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	clk := uint32(rp2040.PeriFrequencyHz)
	cpsr, scr, ok := clockDivisors(clk, hz)
	if !ok {
		return 0, corehal.ErrInvalidParameter
	}
	s.mutex.Lock()
	r := spi0.Instances[s.index]
	r.Sspcr1.Store(0)
	r.Sspcpsr.Store(cpsr)
	r.Sspcr0.Store(r.Sspcr0.Load()&^(0xFF<<cr0SCRShift) | scr<<cr0SCRShift)
	r.Sspcr1.Store(cr1SSE)
	s.mutex.Unlock()
	return clk / (cpsr * (scr + 1)), nil
}
