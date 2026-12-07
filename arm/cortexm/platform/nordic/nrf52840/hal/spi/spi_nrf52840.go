//go:build nrf52840

// Package spi drives the nRF52840 EasyDMA SPI master controllers (SPIM0..SPIM3).
// SPIM0..SPIM2 operate up to 8 MHz; SPIM3 operates up to 32 MHz.
package spi

import (
	"runtime"
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/spim0"
	corehal "pkg.si-go.dev/chip/core/hal"

	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

// Mode selects the SPI clock polarity (CPOL) and phase (CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0 // CPOL=0, CPHA=0
	Mode1 = corespi.Mode1 // CPOL=0, CPHA=1
	Mode2 = corespi.Mode2 // CPOL=1, CPHA=0
	Mode3 = corespi.Mode3 // CPOL=1, CPHA=1
)

// Config configures an SPIM controller in host mode. Zero values default to
// 1 MHz, Mode0, MSB-first. Chip select belongs to the device driver (see
// core/hal/spi).
type Config struct {
	SCK pin.Pin
	SDO pin.Pin // MOSI
	SDI pin.Pin // MISO

	BaudHz   uint32
	Mode     Mode
	LSBFirst bool
}

// SPIM is an nRF52840 EasyDMA SPI master (SPIM0..SPIM3).
type SPIM struct {
	index   uint8
	enabled bool
	sck     pin.Pin
	lsb     bool
	mutex   sync.Mutex
	txStage [255]byte
}

var (
	spiInstances = [4]SPIM{
		{index: 0},
		{index: 1},
		{index: 2},
		{index: 3},
	}
	SPIM0 = &spiInstances[0]
	SPIM1 = &spiInstances[1]
	SPIM2 = &spiInstances[2]
	SPIM3 = &spiInstances[3]
)

var _ corespi.SPI = (*SPIM)(nil)

const (
	spimEnableVal  uint32 = 7
	spimDisableVal uint32 = 0
)

// spiFrequencies lists the SPIM FREQUENCY presets, fastest first. The two
// fastest are only available on SPIM3.
var spiFrequencies = [...]struct{ hz, reg uint32 }{
	{32_000_000, 0x14000000}, // M32
	{16_000_000, 0x0A000000}, // M16
	{8_000_000, 0x80000000},  // M8
	{4_000_000, 0x40000000},  // M4
	{2_000_000, 0x20000000},  // M2
	{1_000_000, 0x10000000},  // M1
	{500_000, 0x08000000},    // K500
	{250_000, 0x04000000},    // K250
	{125_000, 0x02000000},    // K125
}

// spiFrequency returns the fastest preset not above hz (the slowest preset
// when hz is below every preset).
func spiFrequency(index uint8, hz uint32) (actual, reg uint32) {
	for i, f := range spiFrequencies {
		if i < 2 && index != 3 {
			continue
		}
		if f.hz <= hz {
			return f.hz, f.reg
		}
	}
	last := spiFrequencies[len(spiFrequencies)-1]
	return last.hz, last.reg
}

// configBits encodes mode and bit order for the CONFIG register.
func configBits(mode Mode, lsbFirst bool) uint32 {
	var bits uint32
	if lsbFirst {
		bits |= 1 << 0
	}
	if mode.CPHA() {
		bits |= 1 << 1 // CPHA = Trailing
	}
	if mode.CPOL() {
		bits |= 1 << 2 // CPOL = ActiveLow
	}
	return bits
}

func (s *SPIM) Configure(cfg Config) error {
	if !cfg.SCK.Valid() || (!cfg.SDO.Valid() && !cfg.SDI.Valid()) {
		return corehal.ErrInvalidPinout
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	r := spim0.Instances[s.index]
	r.Enable.Store(spimDisableVal)
	r.Intenclr.Store(0xFFFFFFFF)
	r.Shorts.Store(0)

	// Idle SCK level must match CPOL before enabling SPIM (Nordic PS 6.23.2).
	if cfg.Mode > Mode3 {
		return corehal.ErrInvalidConfig
	}
	if cfg.BaudHz == 0 {
		cfg.BaudHz = 1_000_000
	}
	if cfg.Mode.CPOL() {
		cfg.SCK.High()
	} else {
		cfg.SCK.Low()
	}
	cfg.SCK.SetSpeedMode(pin.SpeedHigh)
	cfg.SCK.SetMode(pin.Output)

	if cfg.SDO.Valid() {
		cfg.SDO.Low()
		cfg.SDO.SetSpeedMode(pin.SpeedHigh)
		cfg.SDO.SetMode(pin.Output)
	}
	if cfg.SDI.Valid() {
		cfg.SDI.SetPullMode(pin.PullNone)
		cfg.SDI.SetMode(pin.Input)
	}
	s.sck = cfg.SCK
	s.lsb = cfg.LSBFirst

	r.Psel.Sck.Store(cfg.SCK.PSEL())
	r.Psel.Mosi.Store(cfg.SDO.PSEL())
	r.Psel.Miso.Store(cfg.SDI.PSEL())
	r.Psel.Csn.Store(pin.NoPin.PSEL()) // Software CS

	r.Config.Store(configBits(cfg.Mode, cfg.LSBFirst))
	_, freq := spiFrequency(s.index, cfg.BaudHz)
	r.Frequency.Store(freq)
	r.Orc.Store(0x00)
	r.Txd.List.Store(0)
	r.Rxd.List.Store(0)
	r.Enable.Store(spimEnableVal)
	s.enabled = true
	return nil
}

// SetMode changes the clock polarity and phase.
func (s *SPIM) SetMode(mode Mode) error {
	if mode > Mode3 {
		return corehal.ErrInvalidParameter
	}
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	r := spim0.Instances[s.index]
	r.Enable.Store(spimDisableVal)
	// The idle SCK level must match CPOL while SPIM is enabled.
	if mode.CPOL() {
		s.sck.High()
	} else {
		s.sck.Low()
	}
	r.Config.Store(configBits(mode, s.lsb))
	r.Enable.Store(spimEnableVal)
	return nil
}

// SetFrequency selects the fastest SPIM preset not above hz and returns it.
// SPIM0..SPIM2 reach 8 MHz and SPIM3 32 MHz; the slowest preset is 125 kHz.
func (s *SPIM) SetFrequency(hz uint32) (uint32, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	if hz < spiFrequencies[len(spiFrequencies)-1].hz {
		return 0, corehal.ErrInvalidParameter
	}
	actual, reg := spiFrequency(s.index, hz)
	s.mutex.Lock()
	spim0.Instances[s.index].Frequency.Store(reg)
	s.mutex.Unlock()
	return actual, nil
}

// Transfer implements core/hal/spi.SPI.
func (s *SPIM) Transfer(tx, rx []byte) error {
	if !s.enabled {
		return corehal.ErrInvalidConfig
	}
	total := len(tx)
	if len(rx) > total {
		total = len(rx)
	}
	if total == 0 {
		return nil
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	r := spim0.Instances[s.index]
	const maxChunk = 255 // SPIM0..SPIM2 8-bit MAXCNT limit; also valid on SPIM3.

	for off := 0; off < total; off += maxChunk {
		rem := total - off
		if rem > maxChunk {
			rem = maxChunk
		}

		var txLen int
		if off < len(tx) {
			txLen = len(tx) - off
			if txLen > rem {
				txLen = rem
			}
		}
		var rxLen int
		if off < len(rx) {
			rxLen = len(rx) - off
			if rxLen > rem {
				rxLen = rem
			}
		}

		if txLen > 0 {
			if nrf52840.InDataRAM(unsafe.Pointer(&tx[off])) {
				r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&tx[off]))))
			} else {
				copy(s.txStage[:txLen], tx[off:off+txLen])
				r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&s.txStage[0]))))
			}
			r.Txd.Maxcnt.Store(uint32(txLen))
		} else {
			r.Txd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&s.txStage[0]))))
			r.Txd.Maxcnt.Store(0)
		}

		if rxLen > 0 {
			r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&rx[off]))))
			r.Rxd.Maxcnt.Store(uint32(rxLen))
		} else {
			r.Rxd.Ptr.Store(uint32(uintptr(unsafe.Pointer(&s.txStage[0]))))
			r.Rxd.Maxcnt.Store(0)
		}

		r.Eventsend.Store(0)
		cortexm.DSB()
		r.Tasksstart.Store(1)

		start := nrf52840.Micros()
		for r.Eventsend.Load() == 0 {
			if nrf52840.Micros()-start > 100 {
				runtime.Gosched()
			}
			if nrf52840.Micros()-start > 500_000 {
				r.Tasksstop.Store(1)
				return corehal.ErrTimeout
			}
		}
		r.Eventsend.Store(0)
	}
	return nil
}

func (s *SPIM) Write(p []byte) (int, error) {
	if err := s.Transfer(p, nil); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (s *SPIM) Read(p []byte) (int, error) {
	if err := s.Transfer(nil, p); err != nil {
		return 0, err
	}
	return len(p), nil
}
