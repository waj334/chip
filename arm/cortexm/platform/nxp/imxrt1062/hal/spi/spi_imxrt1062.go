//go:build imxrt1062

// Package spi drives the NXP i.MX RT1062 Low-Power SPI controllers
// (LPSPI1..LPSPI4) in host mode from the 132 MHz LPSPI clock root.
package spi

import (
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/lpspi1"
	corehal "pkg.si-go.dev/chip/core/hal"
	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

// Mode selects SPI clock polarity (CPOL) and phase (CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0
	Mode1 = corespi.Mode1
	Mode2 = corespi.Mode2
	Mode3 = corespi.Mode3
)

// Config configures an LPSPI controller in host mode. Zero values default to
// 4 MHz, Mode0, 8-bit frames. Chip select is driven by device drivers via pin.Pin.
type Config struct {
	SCK    pin.Pin
	SDO    pin.Pin // MOSI
	SDI    pin.Pin // MISO
	BaudHz uint32
	Mode   Mode
}

// SPI is an i.MX RT1062 LPSPI host controller (LPSPI1..LPSPI4).
type SPI struct {
	index      uint8
	mutex      sync.Mutex
	configured bool
	mode       Mode
	prescale   uint8
	actualHz   uint32
}

var (
	LPSPI1 = &SPI{index: 0}
	LPSPI2 = &SPI{index: 1}
	LPSPI3 = &SPI{index: 2}
	LPSPI4 = &SPI{index: 3}
)

var _ corespi.SPI = (*SPI)(nil)

const (
	crMEN uint32 = 1 << 0
	crRST uint32 = 1 << 1
	crRRF uint32 = 1 << 9
	crRTF uint32 = 1 << 8

	srTDF uint32 = 1 << 0
	srRDF uint32 = 1 << 1
	srMBF uint32 = 1 << 24
)

func configureSPIPin(inst uint8, p pin.Pin, role pinRole) error {
	if !p.Valid() {
		return nil
	}
	for i := range lpspiPinMuxes {
		m := &lpspiPinMuxes[i]
		if m.p == p && m.inst == inst && m.role == role {
			padCtl := (3 << pin.PadSpeedShift) | (7 << pin.PadDSEShift) | pin.PadSRE
			if role == roleSDI {
				padCtl |= pin.PadHYS | pin.PadPKE | pin.PadPUE | pin.PadPUS100KUp
			}
			p.SetPadControl(padCtl)
			p.SetAltMux(m.alt, role == roleSCK)
			pin.SelectDaisy(m.daisyOff, m.daisyVal)
			return nil
		}
	}
	return corehal.ErrInvalidPinout
}

// Configure initializes the LPSPI peripheral and configures its SCK/SDO/SDI pins.
func (s *SPI) Configure(cfg Config) error {
	if !cfg.SCK.Valid() || (!cfg.SDO.Valid() && !cfg.SDI.Valid()) {
		return corehal.ErrInvalidPinout
	}
	if err := configureSPIPin(s.index, cfg.SCK, roleSCK); err != nil {
		return err
	}
	if err := configureSPIPin(s.index, cfg.SDO, roleSDO); err != nil {
		return err
	}
	if err := configureSPIPin(s.index, cfg.SDI, roleSDI); err != nil {
		return err
	}

	// Ungate LPSPI1..4 in CCM CCGR1 (CG0..CG3).
	ccm.Ccm.Ccgr1.StoreBits(3 << (uint(s.index) * 2))

	hw := lpspi1.Instances[s.index]
	hw.Cr.Store(crRST | crRRF | crRTF)
	hw.Cr.Store(0)

	// Host mode (MASTER=1), NOSTALL=1 so transfers never deadlock if RX isn't read yet.
	hw.Cfgr0.Store(0)
	hw.Cfgr1.Store(1 | (1 << 3))
	hw.Fcr.Store(0)
	hw.Ier.Store(0)
	hw.Der.Store(0)

	s.mode = cfg.Mode
	hz := cfg.BaudHz
	if hz == 0 {
		hz = 4_000_000
	}
	s.configured = true
	hw.Cr.Store(crMEN)
	if _, err := s.SetFrequency(hz); err != nil {
		return err
	}
	return nil
}

func (s *SPI) tcrWord() uint32 {
	var tcr uint32 = 7 // FRAMESZ = 8-1 = 7 (8-bit frames)
	if s.mode.CPOL() {
		tcr |= 1 << 31
	}
	if s.mode.CPHA() {
		tcr |= 1 << 30
	}
	tcr |= uint32(s.prescale&0x7) << 27
	return tcr
}

// SetMode updates CPOL and CPHA for subsequent transfers.
func (s *SPI) SetMode(mode Mode) error {
	if !s.configured {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.mode = mode
	s.mutex.Unlock()
	return nil
}

// SetFrequency configures SCK to the highest supported rate <= hz and returns
// the achieved frequency in Hz.
func (s *SPI) SetFrequency(hz uint32) (uint32, error) {
	if !s.configured {
		return 0, corehal.ErrInvalidState
	}
	if hz == 0 {
		return 0, corehal.ErrInvalidParameter
	}

	const srcHz uint32 = imxrt1062.LPSPIClockFrequencyHz
	var (
		bestPresc  uint8  = 7
		bestSckDiv uint32 = 255
		bestActual uint32
	)
	for p := uint8(0); p <= 7; p++ {
		prescHz := srcHz >> p
		// SCK = prescHz / (SCKDIV + 2); pick smallest SCKDIV >= 0 with actual <= hz.
		var div uint32
		if prescHz > hz*2 {
			div = (prescHz+hz-1)/hz - 2
		}
		if div > 255 {
			continue
		}
		actual := prescHz / (div + 2)
		if actual <= hz && actual > bestActual {
			bestActual = actual
			bestPresc = p
			bestSckDiv = div
		}
	}
	if bestActual == 0 {
		bestPresc = 7
		bestSckDiv = 255
		bestActual = (srcHz >> 7) / 257
	}

	s.mutex.Lock()
	hw := lpspi1.Instances[s.index]
	for hw.Sr.Load()&srMBF != 0 {
	}
	hw.Cr.ClearBits(crMEN)
	delay := bestSckDiv / 2
	hw.Ccr.Store((delay << 24) | (delay << 16) | (bestSckDiv & 0xFF))
	s.prescale = bestPresc
	s.actualHz = bestActual
	hw.Cr.StoreBits(crMEN)
	s.mutex.Unlock()
	return bestActual, nil
}

// Transfer clocks max(len(tx), len(rx)) bytes full-duplex with 8-bit frames.
func (s *SPI) Transfer(tx, rx []byte) error {
	if !s.configured {
		return corehal.ErrInvalidState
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

	hw := lpspi1.Instances[s.index]
	for hw.Sr.Load()&srMBF != 0 {
	}
	hw.Cr.Store(crMEN | crRRF | crRTF)
	hw.Sr.Store(0x3F00)

	// Pushing TCR into the command FIFO updates CPOL/CPHA/PRESCALE/FRAMESZ=7.
	hw.Tcr.Store(s.tcrWord())

	const fifoCap = 12 // Leave headroom inside the 16-word FIFO for the TCR entry
	txIdx, rxIdx := 0, 0
	inFlight := 0

	for rxIdx < total {
		for txIdx < total && inFlight < fifoCap && ((hw.Fsr.Load() & 0x1F) < 14) {
			var b byte
			if txIdx < len(tx) {
				b = tx[txIdx]
			}
			hw.Tdr.Store(uint32(b))
			txIdx++
			inFlight++
		}
		if (hw.Rsr.Load() & 0x2) == 0 { // RXEMPTY == 0
			d := byte(hw.Rdr.Load())
			if rxIdx < len(rx) {
				rx[rxIdx] = d
			}
			rxIdx++
			inFlight--
		}
	}
	for hw.Sr.Load()&srMBF != 0 {
	}
	return nil
}

// Write transmits p and discards received bytes.
func (s *SPI) Write(p []byte) (int, error) {
	if err := s.Transfer(p, nil); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Read clocks out 0x00 bytes and fills p with received bytes.
func (s *SPI) Read(p []byte) (int, error) {
	if err := s.Transfer(nil, p); err != nil {
		return 0, err
	}
	return len(p), nil
}
