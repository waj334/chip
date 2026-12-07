//go:build atsamd21

package spi

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/spim"
	corehal "pkg.si-go.dev/chip/core/hal"

	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

var (
	spiInstances = [6]SPI{
		{SERCOM: 0},
		{SERCOM: 1},
		{SERCOM: 2},
		{SERCOM: 3},
		{SERCOM: 4},
		{SERCOM: 5},
	}
	SERCOM0 = &spiInstances[0]
	SERCOM1 = &spiInstances[1]
	SERCOM2 = &spiInstances[2]
	SERCOM3 = &spiInstances[3]
	SERCOM4 = &spiInstances[4]
	SERCOM5 = &spiInstances[5]
)

var _ corespi.SPI = (*SPI)(nil)

// SPI is a SERCOM in SPI host mode. It implements core/hal/spi.SPI.
//
// Chip select belongs to the device driver (see core/hal/spi); the SERCOM's
// hardware SS output is not used because it deasserts between transfers.
type SPI struct {
	atsamd21.SERCOM
	enabled bool
	mutex   sync.Mutex
}

// Mode selects the clock polarity (CPOL) and phase (CPHA).
type Mode = corespi.Mode

const (
	Mode0 = corespi.Mode0 // CPOL=0, CPHA=0
	Mode1 = corespi.Mode1 // CPOL=0, CPHA=1
	Mode2 = corespi.Mode2 // CPOL=1, CPHA=0
	Mode3 = corespi.Mode3 // CPOL=1, CPHA=1
)

// DataOrder selects which bit is shifted first.
type DataOrder = spim.RegisterCtrlaFieldDordEnumType

const (
	MSB = spim.RegisterCtrlaFieldDordEnumMsb
	LSB = spim.RegisterCtrlaFieldDordEnumLsb
)

// Config configures a SERCOM as an SPI host with 8-bit frames. Zero values
// default to 1 MHz, Mode0, MSB-first.
type Config struct {
	DI  pin.Pin // MISO
	DO  pin.Pin // MOSI
	SCK pin.Pin

	BaudHz    uint32
	Mode      Mode
	DataOrder DataOrder
}

// baudFor returns the BAUD value giving the fastest SCK not above hz
// (f = ref / (2 * (BAUD + 1))) and that frequency.
func baudFor(hz uint32) (baud uint8, actual uint32, ok bool) {
	ref := atsamd21.SercomRefFrequency
	if hz == 0 {
		return 0, 0, false
	}
	if hz >= ref/2 {
		return 0, ref / 2, true
	}
	div := (ref + 2*hz - 1) / (2 * hz) // ceil(ref / 2hz) = BAUD + 1
	if div > 256 {
		return 0, 0, false
	}
	return uint8(div - 1), ref / (2 * div), true
}

func spiValidateDOPO(do, sck int) (dopo spim.RegisterCtrlaFieldDopoEnumType, ok bool) {
	switch do {
	case 0:
		if sck == 1 {
			dopo = spim.RegisterCtrlaFieldDopoEnumPad0
		} else if sck == 3 {
			dopo = spim.RegisterCtrlaFieldDopoEnumPad3
		} else {
			return 0, false
		}
		return dopo, true
	case 2:
		if sck != 3 {
			return 0, false
		}
		return spim.RegisterCtrlaFieldDopoEnumPad1, true
	case 3:
		if sck != 1 {
			return 0, false
		}
		return spim.RegisterCtrlaFieldDopoEnumPad2, true
	default:
		return 0, false
	}
}

// Configure resets the SERCOM and starts it as an SPI host.
func (s *SPI) Configure(config Config) error {
	var mode pin.PMUXFunction
	var doPad spim.RegisterCtrlaFieldDopoEnumType
	var diPad spim.RegisterCtrlaFieldDipoEnumType
	alt := false

	if config.DO.GetSERCOM() == s.SERCOM && config.SCK.GetSERCOM() == s.SERCOM {
		if dopo, ok := spiValidateDOPO(config.DO.GetPAD(), config.SCK.GetPAD()); ok {
			mode = pin.PMUXFunctionC
			doPad = dopo
		}
	}
	if mode == 0 && config.DO.GetAltSERCOM() == s.SERCOM && config.SCK.GetAltSERCOM() == s.SERCOM {
		if dopo, ok := spiValidateDOPO(config.DO.GetAltPAD(), config.SCK.GetAltPAD()); ok {
			mode = pin.PMUXFunctionD
			alt = true
			doPad = dopo
		}
	}
	if mode == 0 {
		return corehal.ErrInvalidPinout
	}

	if config.DI == pin.NoPin || config.DI == config.DO || config.DI == config.SCK {
		return corehal.ErrInvalidPinout
	}
	var pad int
	if alt {
		if config.DI.GetAltSERCOM() != s.SERCOM {
			return corehal.ErrInvalidPinout
		}
		pad = config.DI.GetAltPAD()
	} else {
		if config.DI.GetSERCOM() != s.SERCOM {
			return corehal.ErrInvalidPinout
		}
		pad = config.DI.GetPAD()
	}
	switch pad {
	case 0:
		diPad = spim.RegisterCtrlaFieldDipoEnumPad0
	case 1:
		diPad = spim.RegisterCtrlaFieldDipoEnumPad1
	case 2:
		diPad = spim.RegisterCtrlaFieldDipoEnumPad2
	case 3:
		diPad = spim.RegisterCtrlaFieldDipoEnumPad3
	default:
		return corehal.ErrInvalidPinout
	}

	if config.BaudHz == 0 {
		config.BaudHz = 1_000_000
	}
	if config.Mode > Mode3 {
		return corehal.ErrInvalidConfig
	}
	baud, _, ok := baudFor(config.BaudHz)
	if !ok {
		return corehal.ErrInvalidConfig
	}

	config.DI.SetPMUX(mode, true)
	config.DO.SetPMUX(mode, true)
	config.SCK.SetPMUX(mode, true)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Enable the APB clock BEFORE touching SERCOM registers.
	s.SetPMEnabled(true)

	inst := spim.Instances[s.SERCOM]
	inst.Ctrla.SetSwrst(true)
	for inst.Syncbusy.GetSwrst() {
	}

	inst.Baud.SetBaud(baud)
	inst.Ctrla.SetMode(spim.RegisterCtrlaFieldModeEnumSpi_master)
	inst.Ctrla.SetForm(spim.RegisterCtrlaFieldFormEnumSpi_frame)
	inst.Ctrla.SetDord(config.DataOrder)
	setMode(s.SERCOM, config.Mode)
	inst.Ctrla.SetDipo(diPad)
	inst.Ctrla.SetDopo(doPad)

	inst.Ctrlb.SetChsize(spim.RegisterCtrlbFieldChsizeEnumV_8_bit)
	inst.Ctrlb.SetRxen(true)
	for inst.Syncbusy.GetCtrlb() {
	}

	s.setEnable(true)
	s.enabled = true
	return nil
}

// setMode writes CPOL/CPHA. The caller disables the SERCOM first.
func setMode(sercom atsamd21.SERCOM, mode Mode) {
	inst := spim.Instances[sercom]
	inst.Ctrla.SetCpol(spim.RegisterCtrlaFieldCpolEnumType(mode.CPOL()))
	inst.Ctrla.SetCpha(spim.RegisterCtrlaFieldCphaEnumType(mode.CPHA()))
}

func (s *SPI) setEnable(on bool) {
	inst := spim.Instances[s.SERCOM]
	inst.Ctrla.SetEnable(on)
	for inst.Syncbusy.GetEnable() {
	}
}

// transfer clocks max(len(tx), len(rx)) bytes, keeping at most two in flight
// (DATA buffer plus shift register) so the receiver never overflows.
func (s *SPI) transfer(tx, rx []byte) {
	inst := spim.Instances[s.SERCOM]
	n := len(tx)
	if len(rx) > n {
		n = len(rx)
	}
	if n == 0 {
		return
	}
	for inst.Intflag.GetRxc() {
		_ = inst.Data.Load()
	}
	sent, recv, spins := 0, 0, 0
	for recv < n {
		progressed := false
		if sent < n && sent-recv < 2 && inst.Intflag.GetDre() {
			var b byte
			if sent < len(tx) {
				b = tx[sent]
			}
			inst.Data.Store(uint32(b))
			sent++
			progressed = true
		}
		if recv < sent && inst.Intflag.GetRxc() {
			b := byte(inst.Data.Load())
			if recv < len(rx) {
				rx[recv] = b
			}
			recv++
			progressed = true
		}
		if progressed {
			spins = 0
		} else if spins++; spins >= 256 {
			spins = 0
			runtime.Gosched()
		}
	}
}

// Transfer implements core/hal/spi.SPI.
func (s *SPI) Transfer(tx, rx []byte) error {
	if !s.enabled {
		return corehal.ErrInvalidState
	}
	s.mutex.Lock()
	s.transfer(tx, rx)
	s.mutex.Unlock()
	return nil
}

// Read clocks out 0x00 bytes and fills p with what is received.
func (s *SPI) Read(p []byte) (int, error) {
	if err := s.Transfer(nil, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Write sends p and discards what is received.
func (s *SPI) Write(p []byte) (int, error) {
	if err := s.Transfer(p, nil); err != nil {
		return 0, err
	}
	return len(p), nil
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
	s.setEnable(false)
	setMode(s.SERCOM, mode)
	s.setEnable(true)
	s.mutex.Unlock()
	return nil
}

// SetFrequency sets SCK to the fastest rate not above hz and returns it.
func (s *SPI) SetFrequency(hz uint32) (uint32, error) {
	if !s.enabled {
		return 0, corehal.ErrInvalidState
	}
	baud, actual, ok := baudFor(hz)
	if !ok {
		return 0, corehal.ErrInvalidParameter
	}
	s.mutex.Lock()
	s.setEnable(false)
	spim.Instances[s.SERCOM].Baud.SetBaud(baud)
	s.setEnable(true)
	s.mutex.Unlock()
	return actual, nil
}
