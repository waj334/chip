//go:build imxrt1062

// Package i2c drives the NXP i.MX RT1062 Low-Power I2C controllers
// (LPI2C1..LPI2C4) in host (master) mode from the 60 MHz PLL3/8 clock root.
package i2c

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/lpi2c1"
	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
)

const (
	// ErrNACK reports an unacknowledged I2C address or data byte.
	ErrNACK corehal.Error = "i2c: NACK"
	// ErrArbitrationLost reports lost bus arbitration.
	ErrArbitrationLost corehal.Error = "i2c: arbitration lost"
	// ErrTimeout reports a stalled I2C bus transaction.
	ErrTimeout corehal.Error = "i2c: timeout"

	timeoutUs = 50_000
)

// Config configures an LPI2C controller in host mode. Zero Frequency defaults
// to 100 kHz.
type Config struct {
	SCL       pin.Pin
	SDA       pin.Pin
	Frequency uint32
}

// I2C is an i.MX RT1062 LPI2C host controller (LPI2C1..LPI2C4).
type I2C struct {
	index      uint8
	mutex      sync.Mutex
	configured bool
	freqHz     uint32
}

var (
	LPI2C1 = &I2C{index: 0}
	LPI2C2 = &I2C{index: 1}
	LPI2C3 = &I2C{index: 2}
	LPI2C4 = &I2C{index: 3}
)

var _ corei2c.I2C = (*I2C)(nil)

const (
	mcrMEN uint32 = 1 << 0
	mcrRST uint32 = 1 << 1
	mcrRTF uint32 = 1 << 8
	mcrRRF uint32 = 1 << 9

	msrTDF  uint32 = 1 << 0
	msrRDF  uint32 = 1 << 1
	msrEPF  uint32 = 1 << 8
	msrSDF  uint32 = 1 << 9
	msrNDF  uint32 = 1 << 10
	msrALF  uint32 = 1 << 11
	msrFEF  uint32 = 1 << 12
	msrPLTF uint32 = 1 << 13
	msrMBF  uint32 = 1 << 24
	msrBBF  uint32 = 1 << 25

	// MTDR command codes (bits 10:8).
	cmdTxData uint32 = 0 << 8
	cmdRxData uint32 = 1 << 8 // DATA[7:0] = count - 1 (1..256 bytes)
	cmdStop   uint32 = 2 << 8
	cmdStart  uint32 = 4 << 8
)

func ungateLPI2C(index uint8) {
	switch index {
	case 0: // LPI2C1: CCGR2 CG3
		ccm.Ccm.Ccgr2.StoreBits(3 << 6)
	case 1: // LPI2C2: CCGR2 CG4
		ccm.Ccm.Ccgr2.StoreBits(3 << 8)
	case 2: // LPI2C3: CCGR2 CG5
		ccm.Ccm.Ccgr2.StoreBits(3 << 10)
	case 3: // LPI2C4: CCGR6 CG12
		ccm.Ccm.Ccgr6.StoreBits(3 << 24)
	}
}

func configureI2CPin(inst uint8, p pin.Pin, isSCL bool) error {
	if !p.Valid() {
		return corehal.ErrInvalidPinout
	}
	for i := range lpi2cPinMuxes {
		m := &lpi2cPinMuxes[i]
		if m.p == p && m.inst == inst && m.isSCL == isSCL {
			// Open-drain + 22k pull-up + hysteresis + SION=1 (required so LPI2C can
			// sample SCL/SDA while driving them).
			p.SetPadControl(pin.PadHYS | pin.PadPKE | pin.PadPUE | pin.PadPUS22KUp | pin.PadODE | (2 << pin.PadSpeedShift) | (6 << pin.PadDSEShift))
			p.SetAltMux(m.alt, true)
			pin.SelectDaisy(m.daisyOff, m.daisyVal)
			return nil
		}
	}
	return corehal.ErrInvalidPinout
}

// Configure initializes the LPI2C peripheral and its open-drain SCL/SDA pads.
func (b *I2C) Configure(cfg Config) error {
	if err := configureI2CPin(b.index, cfg.SCL, true); err != nil {
		return err
	}
	if err := configureI2CPin(b.index, cfg.SDA, false); err != nil {
		return err
	}

	ungateLPI2C(b.index)
	hw := lpi2c1.Instances[b.index]

	hw.Mcr.Store(mcrRST | mcrRTF | mcrRRF)
	hw.Mcr.Store(0)
	hw.Mier.Store(0)
	hw.Mder.Store(0)
	hw.Mfcr.Store(0)

	// Glitch filters (2 cycles) + bus idle timeout.
	hw.Mcfgr2.Store((2 << 24) | (2 << 16) | 0xFFF)
	hw.Mcfgr3.Store(0xFFF << 8)

	hz := cfg.Frequency
	if hz == 0 {
		hz = 100_000
	}
	b.configured = true
	hw.Mcr.Store(mcrMEN)
	return b.SetFrequency(hz)
}

// Frequency returns the configured SCL clock frequency in Hz.
func (b *I2C) Frequency() uint32 {
	return b.freqHz
}

// SetFrequency updates the LPI2C SCL clock rate (e.g. 100 kHz, 400 kHz, 1 MHz).
func (b *I2C) SetFrequency(hz uint32) error {
	if !b.configured {
		return corehal.ErrInvalidState
	}
	if hz == 0 || hz > 1_000_000 {
		return corehal.ErrInvalidParameter
	}

	// Source clock = 60 MHz. Pick PRESCALE (0..7 => /1../128) so CLKLO+CLKHI fit in 3..63.
	const srcHz uint32 = imxrt1062.LPI2CClockFrequencyHz
	var (
		bestPresc uint32
		bestLo    uint32 = 32
		bestHi    uint32 = 24
		bestDiff  uint32 = 0xFFFF_FFFF
		bestFreq  uint32
	)
	for p := uint32(0); p <= 7; p++ {
		pClk := srcHz >> p
		// f_SCL ~= pClk / (CLKLO + CLKHI + 2 + floor(2 / 2^p))
		overhead := uint32(2)
		if p == 0 {
			overhead = 4
		} else if p == 1 {
			overhead = 3
		}
		cycles := (pClk + hz/2) / hz
		if cycles <= overhead+4 {
			continue
		}
		sum := cycles - overhead
		hi := (sum * 2) / 5
		if hi < 1 {
			hi = 1
		}
		lo := sum - hi
		if lo < 3 {
			lo = 3
		}
		if hi > 63 || lo > 63 {
			continue
		}
		actual := pClk / (lo + hi + overhead)
		var diff uint32
		if actual >= hz {
			diff = actual - hz
		} else {
			diff = hz - actual
		}
		if diff < bestDiff {
			bestDiff = diff
			bestPresc = p
			bestLo = lo
			bestHi = hi
			bestFreq = actual
		}
	}
	setHold := bestHi / 2
	if setHold < 2 {
		setHold = 2
	}
	datavd := bestHi / 2
	if datavd < 1 {
		datavd = 1
	}

	b.mutex.Lock()
	hw := lpi2c1.Instances[b.index]
	hw.Mcr.ClearBits(mcrMEN)
	hw.Mcfgr1.Store(bestPresc & 0x7) // IGNACK=0, AUTOSTOP=0, PRESCALE
	hw.Mccr0.Store(((datavd & 0x3F) << 24) | ((setHold & 0x3F) << 16) | ((bestHi & 0x3F) << 8) | (bestLo & 0x3F))
	b.freqHz = bestFreq
	hw.Mcr.StoreBits(mcrMEN)
	b.mutex.Unlock()
	return nil
}

// Tx performs an atomic I2C bus transaction with the 7-bit address addr.
func (b *I2C) Tx(addr uint16, w, r []byte) error {
	if !b.configured {
		return corehal.ErrInvalidState
	}
	if addr > corei2c.MaxAddress {
		return corehal.ErrInvalidParameter
	}

	b.mutex.Lock()
	defer b.mutex.Unlock()

	hw := lpi2c1.Instances[b.index]

	// Flush FIFOs and clear sticky status flags before starting.
	hw.Mcr.Store(mcrMEN | mcrRTF | mcrRRF)
	hw.Msr.Store(msrEPF | msrSDF | msrNDF | msrALF | msrFEF | msrPLTF)

	startUs := imxrt1062.Micros()
	checkErr := func() error {
		st := hw.Msr.Load()
		if st&msrNDF != 0 {
			hw.Mcr.Store(mcrMEN | mcrRTF | mcrRRF)
			if hw.Msr.Load()&msrMBF != 0 {
				hw.Mtdr.Store(cmdStop)
			}
			hw.Msr.Store(msrNDF | msrFEF | msrSDF | msrEPF)
			return ErrNACK
		}
		if st&msrALF != 0 {
			hw.Mcr.Store(mcrMEN | mcrRTF | mcrRRF)
			hw.Msr.Store(msrALF | msrFEF | msrSDF | msrEPF)
			return ErrArbitrationLost
		}
		if imxrt1062.Micros()-startUs > timeoutUs {
			hw.Mcr.Store(mcrRST | mcrRTF | mcrRRF)
			hw.Mcr.Store(mcrMEN)
			return ErrTimeout
		}
		return nil
	}

	pushCmd := func(cmd uint32) error {
		for ((hw.Mfsr.Load()) & 0x7) >= 4 {
			if err := checkErr(); err != nil {
				return err
			}
			runtime.Gosched()
		}
		if err := checkErr(); err != nil {
			return err
		}
		hw.Mtdr.Store(cmd)
		return nil
	}

	// Wait if bus is still busy from a prior STOP.
	for hw.Msr.Load()&(msrMBF|msrBBF) != 0 {
		if imxrt1062.Micros()-startUs > timeoutUs {
			hw.Mcr.Store(mcrRST | mcrRTF | mcrRRF)
			hw.Mcr.Store(mcrMEN)
			return ErrTimeout
		}
	}

	// Write phase (or 0-byte address probe when both w and r are empty).
	if len(w) > 0 || len(r) == 0 {
		if err := pushCmd(cmdStart | uint32(addr<<1)); err != nil {
			return err
		}
		for i := 0; i < len(w); i++ {
			if err := pushCmd(cmdTxData | uint32(w[i])); err != nil {
				return err
			}
		}
	}

	// Read phase (in chunks of up to 256 bytes per cmdRxData command).
	if len(r) > 0 {
		if err := pushCmd(cmdStart | uint32((addr<<1)|1)); err != nil {
			return err
		}
		rem := len(r)
		rxIdx := 0
		for rem > 0 {
			chunk := rem
			if chunk > 256 {
				chunk = 256
			}
			if err := pushCmd(cmdRxData | uint32(chunk-1)); err != nil {
				return err
			}
			for i := 0; i < chunk; i++ {
				for {
					if err := checkErr(); err != nil {
						return err
					}
					v := hw.Mrdr.Load()
					if v&(1<<14) == 0 { // RXEMPTY == 0
						r[rxIdx] = byte(v)
						rxIdx++
						break
					}
					runtime.Gosched()
				}
			}
			rem -= chunk
		}
	}

	// Issue STOP and wait for Stop Detect Flag (SDF) or NACK (NDF).
	if err := pushCmd(cmdStop); err != nil {
		return err
	}
	for hw.Msr.Load()&msrSDF == 0 {
		if err := checkErr(); err != nil {
			return err
		}
		runtime.Gosched()
	}
	hw.Msr.Store(msrSDF | msrEPF)
	return nil
}
