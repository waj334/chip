//go:build esp32

// Package spi drives the ESP32 general-purpose SPI controllers (SPI2/HSPI and
// SPI3/VSPI) as full-duplex masters. SCK, SDO, and SDI reach any pin through
// the GPIO matrix; chip select is owned by device drivers (core/hal/spi).
package spi

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corespi "pkg.si-go.dev/chip/core/hal/spi"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

// Mode is the SPI clock mode (CPOL<<1 | CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0
	Mode1 = corespi.Mode1
	Mode2 = corespi.Mode2
	Mode3 = corespi.Mode3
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

// GPSPI is an ESP32 general-purpose SPI controller (SPI2/HSPI, SPI3/VSPI).
type GPSPI struct {
	base         uintptr
	periph       esp32.Peripheral
	sigCLK, sigD pin.Signal
	sigQ         pin.Signal
	mutex        sync.Mutex
	baud         uint32
	enabled      bool
}

var (
	instances = [2]GPSPI{
		{base: 0x3FF6_4000, periph: esp32.PeriphSPI2, sigCLK: pin.SigHSPICLK, sigD: pin.SigHSPID, sigQ: pin.SigHSPIQ},
		{base: 0x3FF6_5000, periph: esp32.PeriphSPI3, sigCLK: pin.SigVSPICLK, sigD: pin.SigVSPID, sigQ: pin.SigVSPIQ},
	}

	// SPI2 is HSPI.
	SPI2 = &instances[0]
	// SPI3 is VSPI.
	SPI3 = &instances[1]
)

var _ corespi.SPI = (*GPSPI)(nil)

// Original ESP32 SPI register offsets and bits.
const (
	regCmd      = 0x00
	regCtrl     = 0x08
	regClock    = 0x18
	regUser     = 0x1C
	regUser1    = 0x20
	regUser2    = 0x24
	regMosiDlen = 0x28
	regMisoDlen = 0x2C
	regPin      = 0x30
	regSlave    = 0x38
	regW0       = 0x80

	cmdUsr = 1 << 18

	ctrlRdLSB = 1 << 25
	ctrlWrLSB = 1 << 26

	userDoutDin   = 1 << 0
	userCSHold    = 1 << 4
	userCSSetup   = 1 << 5
	userCkIEdge   = 1 << 6
	userCkOutEdge = 1 << 7
	userMOSI      = 1 << 27
	userMISO      = 1 << 28

	pinCSDisAll   = 0x07 // CS0_DIS | CS1_DIS | CS2_DIS
	pinCkIdleEdge = 1 << 29

	clkEqSysclk = 1 << 31

	bufferBytes = 64
	sourceHz    = esp32.APBFrequency
)

func (s *GPSPI) reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(s.base + off)) }
func (s *GPSPI) load(off uintptr) uint32     { return volatile.LoadUint32(s.reg(off)) }
func (s *GPSPI) store(off uintptr, v uint32) { volatile.StoreUint32(s.reg(off), v) }

func clockRegister(baud uint32) (uint32, uint32) {
	if baud >= sourceHz {
		return clkEqSysclk, sourceHz
	}
	bestReg, bestHz := uint32(0), uint32(0)
	for pre := uint32(0); pre < 8192; pre++ {
		n := (sourceHz/(pre+1) + baud - 1) / baud
		if n < 2 {
			n = 2
		}
		if n > 64 {
			continue
		}
		hz := sourceHz / ((pre + 1) * n)
		if hz <= baud && hz > bestHz {
			bestHz = hz
			h := n/2 - 1
			bestReg = (pre << 18) | ((n - 1) << 12) | (h << 6) | (n - 1)
			if hz == baud {
				break
			}
		}
	}
	if bestHz == 0 {
		pre, n := uint32(8191), uint32(64)
		bestHz = sourceHz / ((pre + 1) * n)
		bestReg = (pre << 18) | ((n - 1) << 12) | ((n/2 - 1) << 6) | (n - 1)
	}
	return bestReg, bestHz
}

// Configure sets up the SPI controller as a master on cfg.SCK, cfg.SDO, cfg.SDI.
func (s *GPSPI) Configure(cfg Config) error {
	if cfg.SCK == pin.NoPin || cfg.SDO == pin.NoPin {
		return corehal.ErrInvalidParameter
	}
	if cfg.BaudHz == 0 {
		cfg.BaudHz = 1_000_000
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.periph.Reset()
	s.store(regSlave, 0)
	s.store(regUser1, 0)
	s.store(regUser2, 0)

	var ctrl uint32
	if cfg.LSBFirst {
		ctrl |= ctrlRdLSB | ctrlWrLSB
	}
	s.store(regCtrl, ctrl)

	clkReg, actual := clockRegister(cfg.BaudHz)
	s.store(regClock, clkReg)
	s.baud = actual

	s.applyMode(cfg.Mode)

	cfg.SCK.ConnectOutput(s.sigCLK, false)
	cfg.SDO.ConnectOutput(s.sigD, false)
	if cfg.SDI != pin.NoPin {
		cfg.SDI.ConnectInput(s.sigQ, false)
	}

	s.enabled = true
	return nil
}

func (s *GPSPI) applyMode(mode Mode) {
	cpol := mode&2 != 0
	cpha := mode&1 != 0

	p := uint32(pinCSDisAll)
	if cpol {
		p |= pinCkIdleEdge
	}
	s.store(regPin, p)

	u := uint32(userDoutDin | userMOSI | userMISO)
	if cpol != cpha {
		u |= userCkOutEdge
	}
	s.store(regUser, u)
}

func (s *GPSPI) SetMode(mode Mode) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.applyMode(mode)
	return nil
}

func (s *GPSPI) SetFrequency(hz uint32) (uint32, error) {
	if hz == 0 {
		return 0, corehal.ErrInvalidParameter
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	clkReg, actual := clockRegister(hz)
	s.store(regClock, clkReg)
	s.baud = actual
	return actual, nil
}

func (s *GPSPI) Frequency() uint32 { return s.baud }

// Transfer clocks max(len(tx), len(rx)) bytes full-duplex.
func (s *GPSPI) Transfer(tx, rx []byte) error {
	n := len(tx)
	if len(rx) > n {
		n = len(rx)
	}
	if n == 0 {
		return nil
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.enabled {
		return corehal.ErrInvalidState
	}

	for off := 0; off < n; off += bufferBytes {
		chunk := n - off
		if chunk > bufferBytes {
			chunk = bufferBytes
		}
		words := (chunk + 3) / 4
		for w := 0; w < words; w++ {
			var word uint32
			for b := 0; b < 4; b++ {
				idx := off + w*4 + b
				if idx < len(tx) {
					word |= uint32(tx[idx]) << (8 * b)
				}
			}
			s.store(regW0+uintptr(w)*4, word)
		}
		bits := uint32(chunk*8 - 1)
		s.store(regMosiDlen, bits)
		s.store(regMisoDlen, bits)
		s.store(regCmd, cmdUsr)
		for s.load(regCmd)&cmdUsr != 0 {
		}
		if off < len(rx) {
			for w := 0; w < words; w++ {
				word := s.load(regW0 + uintptr(w)*4)
				for b := 0; b < 4; b++ {
					idx := off + w*4 + b
					if idx < len(rx) {
						rx[idx] = byte(word >> (8 * b))
					}
				}
			}
		}
	}
	return nil
}

func (s *GPSPI) Write(p []byte) (int, error) {
	if err := s.Transfer(p, nil); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (s *GPSPI) Read(p []byte) (int, error) {
	if err := s.Transfer(nil, p); err != nil {
		return 0, err
	}
	return len(p), nil
}
