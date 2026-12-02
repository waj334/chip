//go:build atsamd21

package spi

import (
	"io"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/spim"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
	corehal "pkg.si-go.dev/chip/core/hal"
)

var (
	spiInstances = [6]_spi{
		{SERCOM: 0},
		{SERCOM: 1},
		{SERCOM: 2},
		{SERCOM: 3},
		{SERCOM: 4},
		{SERCOM: 5},
	}
	SPI0 = &spiInstances[0]
	SPI1 = &spiInstances[1]
	SPI2 = &spiInstances[2]
	SPI3 = &spiInstances[3]
	SPI4 = &spiInstances[4]
	SPI5 = &spiInstances[5]
)

var _ io.ReadWriter = (*_spi)(nil)

const (
	HostMode   = spim.RegisterCtrlaFieldModeEnumSpi_master
	ClientMode = spim.RegisterCtrlaFieldModeEnumSpi_slave

	MSB = spim.RegisterCtrlaFieldDordEnumMsb
	LSB = spim.RegisterCtrlaFieldDordEnumLsb

	Frame            = spim.RegisterCtrlaFieldFormEnumSpi_frame
	FrameWithAddress = spim.RegisterCtrlaFieldFormEnumSpi_frame_with_addr

	LeadingEdge  = spim.RegisterCtrlaFieldCphaEnumLeading_edge
	TrailingEdge = spim.RegisterCtrlaFieldCphaEnumTrailing_edge

	IdleLow  = spim.RegisterCtrlaFieldCpolEnumIdle_low
	IdleHigh = spim.RegisterCtrlaFieldCpolEnumIdle_high
)

const (
	stateIdle uint8 = iota
	stateReading
	stateWriting
	stateTransacting
	stateDone
)

type _spi struct {
	atsamd21.SERCOM
	cs         pin.Pin
	hardwareCS bool
	mutex      sync.Mutex

	rxBuffer []byte
	txBuffer []byte
	busMutex sync.Mutex
	nbytes   int
	state    uint8
}

type Config struct {
	DI  pin.Pin
	DO  pin.Pin
	SCK pin.Pin
	CS  pin.Pin

	BaudHz         uint
	CharacterSize  uint8
	DataOrder      spim.RegisterCtrlaFieldDordEnumType
	Form           spim.RegisterCtrlaFieldFormEnumType
	HardwareSelect bool
	Mode           spim.RegisterCtrlaFieldModeEnumType
	Phase          spim.RegisterCtrlaFieldCphaEnumType
	Polarity       spim.RegisterCtrlaFieldCpolEnumType
	ReceiveEnabled bool
}

func spiValidateDOPO(do, sck, cs int, mssen bool) (dopo spim.RegisterCtrlaFieldDopoEnumType, ok bool) {
	switch do {
	case 0:
		if sck == 1 {
			dopo = spim.RegisterCtrlaFieldDopoEnumPad0
		} else if sck == 3 {
			dopo = spim.RegisterCtrlaFieldDopoEnumPad3
		} else {
			return 0, false
		}
		if mssen && cs != 2 && cs != 1 {
			return 0, false
		}
		return dopo, true
	case 2:
		if sck != 3 {
			return 0, false
		}
		if mssen && cs != 1 {
			return 0, false
		}
		return spim.RegisterCtrlaFieldDopoEnumPad1, true
	case 3:
		if sck != 1 {
			return 0, false
		}
		if mssen && cs != 2 {
			return 0, false
		}
		return spim.RegisterCtrlaFieldDopoEnumPad2, true
	default:
		return 0, false
	}
}

func (s *_spi) Configure(config Config) error {
	var mode pin.PMUXFunction
	var doPad spim.RegisterCtrlaFieldDopoEnumType
	var diPad spim.RegisterCtrlaFieldDipoEnumType
	alt := false

	if config.DO.GetSERCOM() == s.SERCOM && config.SCK.GetSERCOM() == s.SERCOM &&
		(!config.HardwareSelect || config.CS.GetSERCOM() == s.SERCOM) {
		if dopo, ok := spiValidateDOPO(config.DO.GetPAD(), config.SCK.GetPAD(), config.CS.GetPAD(), config.HardwareSelect); ok {
			mode = pin.PMUXFunctionC
			doPad = dopo
		}
	}
	if mode == 0 && config.DO.GetAltSERCOM() == s.SERCOM && config.SCK.GetAltSERCOM() == s.SERCOM &&
		(!config.HardwareSelect || config.CS.GetAltSERCOM() == s.SERCOM) {
		if dopo, ok := spiValidateDOPO(config.DO.GetAltPAD(), config.SCK.GetAltPAD(), config.CS.GetAltPAD(), config.HardwareSelect); ok {
			mode = pin.PMUXFunctionD
			alt = true
			doPad = dopo
		}
	}
	if mode == 0 {
		return corehal.ErrInvalidPinout
	}

	if config.DI == pin.NoPin || config.DI == config.CS || config.DI == config.DO || config.DI == config.SCK {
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
		return corehal.ErrInvalidConfig
	}

	config.DI.SetPMUX(mode, true)
	config.DO.SetPMUX(mode, true)
	config.SCK.SetPMUX(mode, true)
	if config.HardwareSelect {
		config.CS.SetPMUX(mode, true)
	} else if config.CS != pin.NoPin {
		config.CS.SetMode(pin.Output)
		config.CS.High()
	}

	// Enable APBC clock BEFORE touching SERCOM registers.
	s.SetPMEnabled(true)

	inst := spim.Instances[s.SERCOM]
	inst.Ctrla.SetSwrst(true)
	for inst.Syncbusy.GetSwrst() {
	}

	inst.Baud.SetBaud(s.Baud(config.BaudHz))
	inst.Ctrla.SetDord(config.DataOrder)
	inst.Ctrla.SetForm(config.Form)
	if config.Mode == 0 {
		config.Mode = HostMode
	}
	inst.Ctrla.SetMode(config.Mode)
	inst.Ctrla.SetCpha(config.Phase)
	inst.Ctrla.SetCpol(config.Polarity)
	inst.Ctrla.SetDipo(diPad)
	inst.Ctrla.SetDopo(doPad)

	inst.Ctrlb.SetRxen(config.ReceiveEnabled)
	inst.Ctrlb.SetMssen(config.HardwareSelect)
	switch config.CharacterSize {
	case 9:
		inst.Ctrlb.SetChsize(spim.RegisterCtrlbFieldChsizeEnumV_9_bit)
	default:
		inst.Ctrlb.SetChsize(spim.RegisterCtrlbFieldChsizeEnumV_8_bit)
	}
	for inst.Syncbusy.GetCtrlb() {
	}

	s.SetHandler(irqHandler)
	s.Irq().Enable()

	inst.Ctrla.SetEnable(true)
	for inst.Syncbusy.GetEnable() {
	}

	s.cs = config.CS
	s.hardwareCS = config.HardwareSelect
	s.busMutex.Lock()
	return nil
}

func (s *_spi) Read(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mutex.Lock()
	inst := spim.Instances[s.SERCOM]

	s.rxBuffer = p
	s.nbytes = 0
	s.state = stateReading

	inst.Intenset.SetRxc(true)
	inst.Data.SetData(0)

	s.busMutex.Lock()

	inst.Intenclr.SetRxc(true)
	s.state = stateIdle
	s.rxBuffer = nil
	n = s.nbytes
	s.nbytes = 0

	s.mutex.Unlock()
	return n, nil
}

func (s *_spi) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.mutex.Lock()
	inst := spim.Instances[s.SERCOM]

	s.txBuffer = p
	s.nbytes = 0
	s.state = stateWriting

	inst.Intenset.SetDre(true)

	s.busMutex.Lock()

	inst.Intenclr.SetDre(true)
	s.state = stateIdle
	s.txBuffer = nil
	n = s.nbytes
	s.nbytes = 0

	s.mutex.Unlock()
	return n, nil
}

func (s *_spi) Transact(rx []byte, tx []byte) error {
	if len(rx) != len(tx) {
		return corehal.ErrInvalidBuffer
	}
	if len(tx) == 0 {
		return nil
	}
	s.mutex.Lock()
	inst := spim.Instances[s.SERCOM]

	s.rxBuffer = rx
	s.txBuffer = tx
	s.nbytes = 0
	s.state = stateTransacting

	inst.Intenset.SetDre(true)
	inst.Intenset.SetRxc(true)

	s.busMutex.Lock()

	inst.Intenclr.SetDre(true)
	inst.Intenclr.SetRxc(true)
	s.state = stateIdle
	s.txBuffer = nil
	s.rxBuffer = nil
	s.nbytes = 0

	s.mutex.Unlock()
	return nil
}

func (s *_spi) Select() {
	if !s.hardwareCS && s.cs != pin.NoPin {
		s.cs.Low()
	}
}

func (s *_spi) Deselect() {
	if !s.hardwareCS && s.cs != pin.NoPin {
		s.cs.High()
	}
}

func irqHandler() {
	sercom := int(scb.Scb.Icsr.GetVectactive()) - 16 - int(atsamd21.IrqSercom0)
	if sercom < 0 || sercom >= len(spiInstances) {
		return
	}
	inst := spim.Instances[sercom]
	if inst.Intflag.GetRxc() && inst.Intenset.GetRxc() {
		rxcHandler(sercom)
	}
	if inst.Intflag.GetDre() && inst.Intenset.GetDre() {
		dreHandler(sercom)
	}
}

func rxcHandler(sercom int) {
	s := &spiInstances[sercom]
	inst := spim.Instances[sercom]
	if s.state == stateDone {
		return
	}

	b := byte(inst.Data.GetData())
	if s.state == stateReading {
		if s.nbytes < len(s.rxBuffer) {
			s.rxBuffer[s.nbytes] = b
		}
		s.nbytes++
		if s.nbytes < len(s.rxBuffer) {
			inst.Data.SetData(0)
		} else {
			inst.Intenclr.SetRxc(true)
			s.state = stateDone
			s.busMutex.Unlock()
		}
	} else if s.state == stateTransacting {
		rxIdx := s.nbytes - 1
		if rxIdx >= 0 && rxIdx < len(s.rxBuffer) {
			s.rxBuffer[rxIdx] = b
		}
		if s.nbytes >= len(s.txBuffer) {
			inst.Intenclr.SetRxc(true)
			s.state = stateDone
			s.busMutex.Unlock()
		}
	}
}

func dreHandler(sercom int) {
	s := &spiInstances[sercom]
	inst := spim.Instances[sercom]
	if s.state == stateDone {
		return
	}

	if s.nbytes < len(s.txBuffer) {
		inst.Data.SetData(uint16(s.txBuffer[s.nbytes]))
		s.nbytes++
	}
	if s.nbytes >= len(s.txBuffer) {
		inst.Intenclr.SetDre(true)
		if s.state == stateWriting {
			s.state = stateDone
			s.busMutex.Unlock()
		}
	}
}
