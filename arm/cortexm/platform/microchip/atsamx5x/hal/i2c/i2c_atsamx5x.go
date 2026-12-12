//go:build atsamx5x

package i2c

import (
	"errors"
	"sync"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/i2cm"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
	corehal "pkg.si-go.dev/chip/core/hal"
	corei2c "pkg.si-go.dev/chip/core/hal/i2c"
)

const (
	StandardAndFastMode = i2cm.RegisterCtrlaFieldSpeedEnumStandard_and_fast_mode
	FastMode            = i2cm.RegisterCtrlaFieldSpeedEnumFastplus_mode
	HighSpeedMode       = i2cm.RegisterCtrlaFieldSpeedEnumHigh_speed_mode

	NoSDAHold    = i2cm.RegisterCtrlaFieldSdaholdEnumDisable
	SDAHold75NS  = i2cm.RegisterCtrlaFieldSdaholdEnumV_75ns
	SDAHold450NS = i2cm.RegisterCtrlaFieldSdaholdEnumV_450ns
	SDAHold600NS = i2cm.RegisterCtrlaFieldSdaholdEnumV_600ns

	NoTimeout    = i2cm.RegisterCtrlaFieldInactoutEnumDisable
	Timeout55US  = i2cm.RegisterCtrlaFieldInactoutEnumV_55us
	Timeout105US = i2cm.RegisterCtrlaFieldInactoutEnumV_105us
	Timeout205US = i2cm.RegisterCtrlaFieldInactoutEnumV_205us

	busStateUnknown = 0
	busStateIdle    = 1
	busStateOwner   = 2
	busStateBusy    = 3

	cmdStart = 0x1
	cmdRead  = 0x2
	cmdStop  = 0x3
)

const (
	stateIdle = iota
	stateSendMasterCode
	stateSendAddress
	stateWriting
	stateReading
	stateDone
	stateError
)

type MasterCode uint8

const (
	MasterCode1 MasterCode = iota + 0x09
	MasterCode2
	MasterCode3
	MasterCode4
	MasterCode5
	MasterCode6
	MasterCode7
)

var (
	i2cInstances = [8]I2CM{
		{SERCOM: 0},
		{SERCOM: 1},
		{SERCOM: 2},
		{SERCOM: 3},
		{SERCOM: 4},
		{SERCOM: 5},
		{SERCOM: 6},
		{SERCOM: 7},
	}
	SERCOM0 = &i2cInstances[0]
	SERCOM1 = &i2cInstances[1]
	SERCOM2 = &i2cInstances[2]
	SERCOM3 = &i2cInstances[3]
	SERCOM4 = &i2cInstances[4]
	SERCOM5 = &i2cInstances[5]
	SERCOM6 = &i2cInstances[6]
	SERCOM7 = &i2cInstances[7]

	errLENERR   = errors.New("i2c: transaction length error")
	errSEXTTOUT = errors.New("i2c: client SCL low extend time-out")
	errMEXTTOUT = errors.New("i2c: host SCL low extend time-out")
	errLOWTOUT  = errors.New("i2c: SCL low time-out")
	errARBLOST  = errors.New("i2c: arbitration lost")
	errBUSERR   = errors.New("i2c: bus error")
	errRXNACK   = errors.New("i2c: received not acknowledge")
)

var _ corei2c.I2C = (*I2CM)(nil)

// I2CM is a SERCOM in I2C master mode. It implements core/hal/i2c.I2C.
type I2CM struct {
	atsamx5x.SERCOM
	address    uint16 // 7-bit target of the current transfer
	holdBus    bool   // end the write phase without STOP (repeated START follows)
	mutex      sync.Mutex
	busMutex   sync.Mutex
	masterCode MasterCode

	buf    []byte
	nbytes int
	state  int
	fSCL   uint32
}

type Config struct {
	SDA     pin.Pin
	SCL     pin.Pin
	SDA_OUT pin.Pin
	SCL_OUT pin.Pin

	ClockSpeedHz uint32
	MasterCode   MasterCode

	Speed      i2cm.RegisterCtrlaFieldSpeedEnumType
	SDAHold    i2cm.RegisterCtrlaFieldSdaholdEnumType
	BusTimeout i2cm.RegisterCtrlaFieldInactoutEnumType

	SCLStretch                bool
	SCLLowTimeout             bool
	ExtendClientSCLLowTimeout bool
	ExtendHostSCLLowTimeout   bool

	FourWireOperation bool
	RunInStandby      bool
	TransmitWord      bool
}

func (c *Config) validate(s atsamx5x.SERCOM) bool {
	sdaPrimary := c.SDA.GetPAD() == 0 && c.SDA.GetSERCOM() == s
	sdaAlt := c.SDA.GetAltPAD() == 0 && c.SDA.GetAltSERCOM() == s
	if !sdaPrimary && !sdaAlt {
		return false
	}

	sclPrimary := c.SCL.GetPAD() == 1 && c.SCL.GetSERCOM() == s
	sclAlt := c.SCL.GetAltPAD() == 1 && c.SCL.GetAltSERCOM() == s
	if !sclPrimary && !sclAlt {
		return false
	}

	if c.SDA_OUT != pin.NoPin {
		outPrimary := c.SDA_OUT.GetPAD() == 2 && c.SDA_OUT.GetSERCOM() == s
		outAlt := c.SDA_OUT.GetAltPAD() == 2 && c.SDA_OUT.GetAltSERCOM() == s
		if !outPrimary && !outAlt {
			return false
		}
	}

	if c.SCL_OUT != pin.NoPin {
		outPrimary := c.SCL_OUT.GetPAD() == 3 && c.SCL_OUT.GetSERCOM() == s
		outAlt := c.SCL_OUT.GetAltPAD() == 3 && c.SCL_OUT.GetAltSERCOM() == s
		if !outPrimary && !outAlt {
			return false
		}
	}

	return true
}

func (i *I2CM) Configure(config Config) error {
	if !config.validate(i.SERCOM) {
		return corehal.ErrInvalidPinout
	}
	if config.ClockSpeedHz == 0 {
		config.ClockSpeedHz = 100_000
	}

	baudLow, baudHigh, ok := CalculateBaudValue(atsamx5x.SercomRefFrequency, config.ClockSpeedHz)
	if !ok {
		return corehal.ErrInvalidConfig
	}

	if config.SDA.GetPAD() == 0 && config.SDA.GetSERCOM() == i.SERCOM {
		config.SDA.SetPMUX(pin.PMUXFunctionC, true)
	} else {
		config.SDA.SetPMUX(pin.PMUXFunctionD, true)
	}

	if config.SCL.GetPAD() == 1 && config.SCL.GetSERCOM() == i.SERCOM {
		config.SCL.SetPMUX(pin.PMUXFunctionC, true)
	} else {
		config.SCL.SetPMUX(pin.PMUXFunctionD, true)
	}

	if config.SDA_OUT != pin.NoPin {
		if config.SDA_OUT.GetPAD() == 2 && config.SDA_OUT.GetSERCOM() == i.SERCOM {
			config.SDA_OUT.SetPMUX(pin.PMUXFunctionC, true)
		} else {
			config.SDA_OUT.SetPMUX(pin.PMUXFunctionD, true)
		}
	}

	if config.SCL_OUT != pin.NoPin {
		if config.SCL_OUT.GetPAD() == 3 && config.SCL_OUT.GetSERCOM() == i.SERCOM {
			config.SCL_OUT.SetPMUX(pin.PMUXFunctionC, true)
		} else {
			config.SCL_OUT.SetPMUX(pin.PMUXFunctionD, true)
		}
	}

	if config.MasterCode == 0 {
		config.MasterCode = MasterCode1
	}
	i.masterCode = config.MasterCode
	i.fSCL = config.ClockSpeedHz

	// Enable MCLK APB clock BEFORE touching SERCOM registers.
	i.SERCOM.SetEnabled(true)

	inst := i2cm.Instances[i.SERCOM]
	inst.Ctrla.SetSwrst()
	i.Synchronize()

	inst.Ctrla.SetMode(i2cm.RegisterCtrlaFieldModeEnumI2c_master)
	inst.Ctrlb.SetSmen(true)
	i.Synchronize()

	inst.Ctrla.SetSdahold(config.SDAHold)
	inst.Ctrla.SetSpeed(config.Speed)
	inst.Ctrla.SetPinout(config.FourWireOperation)
	inst.Ctrla.SetRunstdby(config.RunInStandby)
	inst.Ctrla.SetLowtouten(config.SCLLowTimeout)
	inst.Ctrla.SetMexttoen(config.ExtendHostSCLLowTimeout)
	inst.Ctrla.SetSexttoen(config.ExtendClientSCLLowTimeout)
	inst.Ctrla.SetInactout(config.BusTimeout)

	if config.TransmitWord {
		inst.Ctrlc.SetData32b(i2cm.RegisterCtrlcFieldData32bEnumData_trans_32bit)
	} else {
		inst.Ctrlc.SetData32b(i2cm.RegisterCtrlcFieldData32bEnumData_trans_8bit)
	}

	if config.Speed == HighSpeedMode {
		inst.Ctrla.SetSclsm(true)
		inst.Baud.SetHsbaud(uint8(baudHigh))
		inst.Baud.SetHsbaudlow(uint8(baudLow))

		baudLow, baudHigh, ok = CalculateBaudValue(atsamx5x.SercomRefFrequency, 400_000)
		if !ok {
			return corehal.ErrInvalidConfig
		}
	} else {
		inst.Ctrla.SetSclsm(config.SCLStretch)
	}

	inst.Baud.SetBaud(uint8(baudHigh))
	inst.Baud.SetBaudlow(uint8(baudLow))

	inst.Ctrla.SetEnable(true)
	i.Synchronize()

	inst.Status.SetBusstate(busStateIdle)
	i.Synchronize()

	atsamx5x.SERCOMHandlers[i.SERCOM][0].Set(irqMBHandler)
	atsamx5x.SERCOMHandlers[i.SERCOM][1].Set(irqSBHandler)
	atsamx5x.SERCOMHandlers[i.SERCOM][3].Set(irqERRORHandler)
	i.Irq0().Enable()
	i.Irq1().Enable()
	i.IrqMisc().Enable()
	inst.Intenset.SetError()
	inst.Intenset.SetSb()
	inst.Intenset.SetMb()

	i.busMutex.Lock()
	return nil
}

// SetFrequency changes the SCL frequency.
func (i *I2CM) SetFrequency(hz uint32) error {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	baudLow, baudHigh, ok := CalculateBaudValue(atsamx5x.SercomRefFrequency, hz)
	if !ok {
		return corehal.ErrInvalidParameter
	}

	inst := i2cm.Instances[i.SERCOM]
	inst.Ctrla.SetEnable(false)
	i.Synchronize()

	if inst.Ctrla.GetSpeed() == HighSpeedMode {
		inst.Baud.SetHsbaud(uint8(baudHigh))
		inst.Baud.SetHsbaudlow(uint8(baudLow))

		baudLow, baudHigh, ok = CalculateBaudValue(atsamx5x.SercomRefFrequency, 400_000)
		if !ok {
			return corehal.ErrInvalidParameter
		}
	}

	inst.Baud.SetBaud(uint8(baudHigh))
	inst.Baud.SetBaudlow(uint8(baudLow))

	inst.Ctrla.SetEnable(true)
	i.Synchronize()

	inst.Status.SetBusstate(busStateIdle)
	i.Synchronize()

	i.fSCL = hz
	return nil
}

// Frequency returns the current SCL frequency in Hz.
func (i *I2CM) Frequency() uint32 {
	return i.fSCL
}

// Tx implements core/hal/i2c.I2C. When a read follows a write, the write
// phase ends without STOP and writing ADDR again while the host still owns
// the bus issues a repeated START.
func (i *I2CM) Tx(addr uint16, w, r []byte) error {
	if addr > corei2c.MaxAddress {
		return corehal.ErrInvalidParameter
	}
	i.mutex.Lock()
	defer i.mutex.Unlock()
	i.address = addr
	if len(r) == 0 {
		_, err := i.write(w, false)
		return err
	}
	restart := false
	if len(w) > 0 {
		if _, err := i.write(w, true); err != nil {
			return err
		}
		restart = true
	}
	_, err := i.read(r, restart)
	return err
}

// initTransfer starts a transfer by writing ADDR. restart marks a repeated
// START, which does not resend the high-speed master code.
func (i *I2CM) initTransfer(b []byte, write, restart bool) {
	inst := i2cm.Instances[i.SERCOM]
	isHighSpeed := false
	if inst.Ctrla.GetSpeed() == HighSpeedMode {
		isHighSpeed = true
	}
	if isHighSpeed && !restart {
		i.state = stateSendMasterCode
	} else {
		i.state = stateSendAddress
	}

	if i.state == stateSendMasterCode {
		var addr i2cm.RegisterAddrType
		addr.SetHs(false)
		addr.SetAddr(uint16(i.masterCode))
		inst.Addr = addr
		i.Synchronize()
		i.state = stateSendAddress
	}

	if i.state == stateSendAddress {
		i.buf = b
		address := i.address << 1
		if !write {
			address |= 1
			i.state = stateReading
		} else {
			i.state = stateWriting
		}

		var addr i2cm.RegisterAddrType
		addr.SetHs(isHighSpeed)
		addr.SetAddr(address)
		inst.Addr = addr
		i.Synchronize()
	}
}

func (i *I2CM) read(b []byte, restart bool) (n int, err error) {
	if len(b) == 0 {
		return 0, nil
	}
	i.initTransfer(b, false, restart)
	i.busMutex.Lock()

	n = i.nbytes
	if i.state == stateError {
		err = i.statusError()
	}
	i.resetState()
	return n, err
}

// write sends b. holdBus ends the transfer without STOP so a repeated START
// can follow.
func (i *I2CM) write(b []byte, holdBus bool) (n int, err error) {
	i.holdBus = holdBus
	i.initTransfer(b, true, false)
	i.busMutex.Lock()

	n = i.nbytes
	if i.state == stateError {
		err = i.statusError()
	}
	i.resetState()
	return n, err
}

func (i *I2CM) resetState() {
	i.nbytes = 0
	i.state = stateIdle
	i.buf = nil
}

func CalculateBaudValue(srcClkFreq uint32, i2cClkSpeed uint32) (uint32, uint32, bool) {
	if i2cClkSpeed == 0 || srcClkFreq < (2*i2cClkSpeed) {
		return 0, 0, false
	}

	fSrcClkFreq := float32(srcClkFreq)
	fI2cClkSpeed := float32(i2cClkSpeed)

	if i2cClkSpeed > 1_000_000 {
		fBaudValue := (fSrcClkFreq / fI2cClkSpeed) - 2.0
		if fBaudValue < 1 {
			fBaudValue = 1
		}
		baudValue := uint32(fBaudValue)
		if baudValue > 0xFF {
			baudValue = 0xFF
		}
		return baudValue, baudValue, true
	}

	fBaudValue := (fSrcClkFreq / fI2cClkSpeed) - ((fSrcClkFreq * (100.0 / 1_000_000_000.0)) + 10.0)
	var baudValue uint32
	if fBaudValue > 0 {
		baudValue = uint32(fBaudValue)
	}

	if i2cClkSpeed <= 400_000 {
		if baudValue > (0xFF * 2) {
			baudValue = 0xFF
		} else if baudValue <= 1 {
			baudValue = 1
		} else {
			baudValue /= 2
		}
		return baudValue, baudValue, true
	}

	// Fast-mode Plus (400 kHz < fSCL <= 1 MHz): maintain SCL_L:SCL_H = 2:1.
	if baudValue >= 382 {
		return 0xFF, 0x7F, true
	}
	if baudValue <= 3 {
		return 2, 1, true
	}
	baudLow := (baudValue * 2) / 3
	baudHigh := baudValue / 3
	return baudLow, baudHigh, true
}

func (i *I2CM) statusError() error {
	st := &i2cm.Instances[i.SERCOM].Status
	switch {
	case st.GetLenerr():
		return errLENERR
	case st.GetSexttout():
		return errSEXTTOUT
	case st.GetMexttout():
		return errMEXTTOUT
	case st.GetLowtout():
		return errLOWTOUT
	case st.GetArblost():
		return errARBLOST
	case st.GetBuserr():
		return errBUSERR
	case st.GetRxnack():
		return errRXNACK
	default:
		return nil
	}
}

func activeSercom() int {
	return (int(scb.Scb.Icsr.GetVectactive()) - 16 - int(atsamx5x.IrqSercom00)) / 4
}

func irqMBHandler() {
	sercom := activeSercom()
	if sercom < 0 || sercom >= len(i2cInstances) {
		return
	}
	i := &i2cInstances[sercom]
	inst := i2cm.Instances[sercom]

	if inst.Intflag.GetMb() {
		switch {
		case inst.Status.GetRxnack():
			inst.Ctrlb.SetCmd(cmdStop)
			fallthrough
		case inst.Status.GetArblost():
			i.state = stateError
			i.busMutex.Unlock()
		default:
			if i.state == stateWriting {
				if len(i.buf) > 0 && i.nbytes < len(i.buf) {
					var data uint32
					if inst.Ctrlc.GetData32b() == i2cm.RegisterCtrlcFieldData32bEnumData_trans_8bit {
						data = uint32(i.buf[i.nbytes])
						i.nbytes++
					} else {
						for n := 0; n < 4 && i.nbytes < len(i.buf); n++ {
							data |= uint32(i.buf[i.nbytes]) << (n * 8)
							i.nbytes++
						}
					}
					ptr := (*uint32)(unsafe.Pointer(&inst.Data))
					volatile.StoreUint32(ptr, data)
					i.Synchronize()
				} else {
					i.state = stateDone
					if !i.holdBus {
						inst.Ctrlb.SetCmd(cmdStop)
					}
					i.busMutex.Unlock()
				}
			}
		}
		inst.Intflag.Store(i2cm.RegisterIntflagFieldMbMask)
	}
}

func irqSBHandler() {
	sercom := activeSercom()
	if sercom < 0 || sercom >= len(i2cInstances) {
		return
	}
	i := &i2cInstances[sercom]
	inst := i2cm.Instances[sercom]

	if inst.Intflag.GetSb() {
		switch {
		case inst.Status.GetRxnack():
			inst.Ctrlb.SetCmd(cmdStop)
			fallthrough
		case inst.Status.GetArblost():
			i.state = stateError
			i.busMutex.Unlock()
		default:
			if i.state == stateReading && i.nbytes < len(i.buf) {
				ptr := (*uint32)(unsafe.Pointer(&inst.Data))
				width := 1
				if inst.Ctrlc.GetData32b() != i2cm.RegisterCtrlcFieldData32bEnumData_trans_8bit {
					width = 4
				}

				if i.nbytes+width >= len(i.buf) {
					inst.Ctrlb.SetAckact(true)
					inst.Ctrlb.SetCmd(cmdStop)
				} else {
					inst.Ctrlb.SetAckact(false)
				}
				i.Synchronize()

				value := volatile.LoadUint32(ptr)
				for k := 0; k < width && i.nbytes < len(i.buf); k++ {
					i.buf[i.nbytes] = uint8(value >> (8 * k))
					i.nbytes++
				}

				if i.nbytes == len(i.buf) {
					i.state = stateDone
					i.busMutex.Unlock()
				}
			}
		}
		inst.Intflag.Store(i2cm.RegisterIntflagFieldSbMask)
	}
}

func irqERRORHandler() {
	sercom := activeSercom()
	if sercom < 0 || sercom >= len(i2cInstances) {
		return
	}
	i := &i2cInstances[sercom]
	inst := i2cm.Instances[sercom]
	if inst.Intflag.GetError() {
		i.state = stateError
		inst.Intflag.Store(i2cm.RegisterIntflagFieldErrorMask)
		i.busMutex.Unlock()
	}
}
