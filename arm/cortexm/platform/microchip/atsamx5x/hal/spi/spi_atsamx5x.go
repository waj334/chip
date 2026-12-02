//go:build atsamx5x

package spi

import (
	"io"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/spim"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
	corehal "pkg.si-go.dev/chip/core/hal"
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
	SPI0 = &spiInstances[0]
	SPI1 = &spiInstances[1]
	SPI2 = &spiInstances[2]
	SPI3 = &spiInstances[3]
	SPI4 = &spiInstances[4]
	SPI5 = &spiInstances[5]
	SPI6 = &spiInstances[6]
	SPI7 = &spiInstances[7]
)

var _ io.ReadWriter = (*SPI)(nil)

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

type SPI struct {
	atsamx5x.SERCOM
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

func (s *SPI) Configure(config Config) error {
	var mode pin.PMUXFunction
	var doPad int
	var diPad int

	if config.DO != pin.NoPin && config.DI != pin.NoPin && config.SCK != pin.NoPin &&
		config.DO.GetSERCOM() == s.SERCOM && config.DI.GetSERCOM() == s.SERCOM && config.SCK.GetSERCOM() == s.SERCOM &&
		(!config.HardwareSelect || (config.CS != pin.NoPin && config.CS.GetSERCOM() == s.SERCOM)) &&
		(config.DO.GetPAD() == 0 || config.DO.GetPAD() == 3) && config.SCK.GetPAD() == 1 &&
		(!config.HardwareSelect || config.CS.GetPAD() == 2) {
		mode = pin.PMUXFunctionC
		doPad = config.DO.GetPAD()
		diPad = config.DI.GetPAD()
	} else if config.DO != pin.NoPin && config.DI != pin.NoPin && config.SCK != pin.NoPin &&
		config.DO.GetAltSERCOM() == s.SERCOM && config.DI.GetAltSERCOM() == s.SERCOM && config.SCK.GetAltSERCOM() == s.SERCOM &&
		(!config.HardwareSelect || (config.CS != pin.NoPin && config.CS.GetAltSERCOM() == s.SERCOM)) &&
		(config.DO.GetAltPAD() == 0 || config.DO.GetAltPAD() == 3) && config.SCK.GetAltPAD() == 1 &&
		(!config.HardwareSelect || config.CS.GetAltPAD() == 2) {
		mode = pin.PMUXFunctionD
		doPad = config.DO.GetAltPAD()
		diPad = config.DI.GetAltPAD()
	} else {
		return corehal.ErrInvalidPinout
	}

	if diPad < 0 || diPad > 3 || diPad == doPad || diPad == 1 || (config.HardwareSelect && diPad == 2) {
		return corehal.ErrInvalidPinout
	}
	if config.BaudHz == 0 {
		return corehal.ErrInvalidConfig
	}

	// DO on PAD0 -> DOPO=0x0; DO on PAD3 -> DOPO=0x2.
	if doPad == 3 {
		doPad = 2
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

	// Enable MCLK APB clock BEFORE touching SERCOM registers.
	s.SetEnabled(true)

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
	inst.Ctrla.SetDipo(spim.RegisterCtrlaFieldDipoEnumType(diPad))
	inst.Ctrla.SetDopo(spim.RegisterCtrlaFieldDopoEnumType(doPad))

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

	atsamx5x.SERCOMHandlers[s.SERCOM][0].Set(dreHandler)
	atsamx5x.SERCOMHandlers[s.SERCOM][2].Set(rxcHandler)
	s.Irq0().Enable()
	s.Irq2().Enable()

	inst.Ctrla.SetEnable(true)
	for inst.Syncbusy.GetEnable() {
	}

	s.cs = config.CS
	s.hardwareCS = config.HardwareSelect
	s.busMutex.Lock()
	return nil
}

func (s *SPI) Read(p []byte) (n int, err error) {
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

func (s *SPI) Write(p []byte) (n int, err error) {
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

func (s *SPI) Transact(rx []byte, tx []byte) error {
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

func (s *SPI) Select() {
	if !s.hardwareCS && s.cs != pin.NoPin {
		s.cs.Low()
	}
}

func (s *SPI) Deselect() {
	if !s.hardwareCS && s.cs != pin.NoPin {
		s.cs.High()
	}
}

func activeSercom() int {
	return (int(scb.Scb.Icsr.GetVectactive()) - 16 - int(atsamx5x.IrqSercom00)) / 4
}

func rxcHandler() {
	sercom := activeSercom()
	if sercom < 0 || sercom >= len(spiInstances) {
		return
	}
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

func dreHandler() {
	sercom := activeSercom()
	if sercom < 0 || sercom >= len(spiInstances) {
		return
	}
	s := &spiInstances[sercom]
	inst := spim.Instances[sercom]
	if s.state == stateDone {
		return
	}

	if s.nbytes < len(s.txBuffer) {
		inst.Data.SetData(uint32(s.txBuffer[s.nbytes]))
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
