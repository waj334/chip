//go:build atsamx5x

package spi

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/spim"
	corehal "pkg.si-go.dev/chip/core/hal"

	corespi "pkg.si-go.dev/chip/core/hal/spi"
)

var (
	spiInstances = [8]SPI{
		{SERCOM: 0},
		{SERCOM: 1},
		{SERCOM: 2},
		{SERCOM: 3},
		{SERCOM: 4},
		{SERCOM: 5},
		{SERCOM: 6},
		{SERCOM: 7},
	}
	SERCOM0 = &spiInstances[0]
	SERCOM1 = &spiInstances[1]
	SERCOM2 = &spiInstances[2]
	SERCOM3 = &spiInstances[3]
	SERCOM4 = &spiInstances[4]
	SERCOM5 = &spiInstances[5]
	SERCOM6 = &spiInstances[6]
	SERCOM7 = &spiInstances[7]
)

var _ corespi.SPI = (*SPI)(nil)

// SPI is a SERCOM in SPI host mode. It implements core/hal/spi.SPI.
//
// Chip select belongs to the device driver (see core/hal/spi); the SERCOM's
// hardware SS output is not used because it deasserts between transfers.
type SPI struct {
	atsamx5x.SERCOM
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
	ref := atsamx5x.SercomRefFrequency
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

// Configure resets the SERCOM and starts it as an SPI host. DO must be on
// PAD0 or PAD3 and SCK on PAD1.
func (s *SPI) Configure(config Config) error {
	var mode pin.PMUXFunction
	var doPad int
	var diPad int

	if config.DO != pin.NoPin && config.DI != pin.NoPin && config.SCK != pin.NoPin &&
		config.DO.GetSERCOM() == s.SERCOM && config.DI.GetSERCOM() == s.SERCOM && config.SCK.GetSERCOM() == s.SERCOM &&
		(config.DO.GetPAD() == 0 || config.DO.GetPAD() == 3) && config.SCK.GetPAD() == 1 {
		mode = pin.PMUXFunctionC
		doPad = config.DO.GetPAD()
		diPad = config.DI.GetPAD()
	} else if config.DO != pin.NoPin && config.DI != pin.NoPin && config.SCK != pin.NoPin &&
		config.DO.GetAltSERCOM() == s.SERCOM && config.DI.GetAltSERCOM() == s.SERCOM && config.SCK.GetAltSERCOM() == s.SERCOM &&
		(config.DO.GetAltPAD() == 0 || config.DO.GetAltPAD() == 3) && config.SCK.GetAltPAD() == 1 {
		mode = pin.PMUXFunctionD
		doPad = config.DO.GetAltPAD()
		diPad = config.DI.GetAltPAD()
	} else {
		return corehal.ErrInvalidPinout
	}

	if diPad < 0 || diPad > 3 || diPad == doPad || diPad == 1 {
		return corehal.ErrInvalidPinout
	}

	// DO on PAD0 -> DOPO=0x0; DO on PAD3 -> DOPO=0x2.
	if doPad == 3 {
		doPad = 2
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
	s.SetEnabled(true)

	inst := spim.Instances[s.SERCOM]
	inst.Ctrla.SetSwrst(true)
	for inst.Syncbusy.GetSwrst() {
	}

	inst.Baud.SetBaud(baud)
	inst.Ctrla.SetMode(spim.RegisterCtrlaFieldModeEnumSpi_master)
	inst.Ctrla.SetForm(spim.RegisterCtrlaFieldFormEnumSpi_frame)
	inst.Ctrla.SetDord(config.DataOrder)
	setMode(s.SERCOM, config.Mode)
	inst.Ctrla.SetDipo(spim.RegisterCtrlaFieldDipoEnumType(diPad))
	inst.Ctrla.SetDopo(spim.RegisterCtrlaFieldDopoEnumType(doPad))

	inst.Ctrlb.SetChsize(spim.RegisterCtrlbFieldChsizeEnumV_8_bit)
	inst.Ctrlb.SetRxen(true)
	for inst.Syncbusy.GetCtrlb() {
	}

	s.setEnable(true)
	s.enabled = true
	return nil
}

// setMode writes CPOL/CPHA. The caller disables the SERCOM first.
func setMode(sercom atsamx5x.SERCOM, mode Mode) {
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
