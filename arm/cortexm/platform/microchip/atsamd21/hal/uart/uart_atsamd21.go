//go:build atsamd21

package uart

import (
	"io"
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamd21/reg/usart_int"
	"pkg.si-go.dev/chip/arm/cortexm/reg/scb"
	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/core/ringbuffer"
)

const (
	UsartFrame           = usart_int.RegisterCtrlaFieldFormEnumUsart_frame_no_parity
	UsartFrameWithParity = usart_int.RegisterCtrlaFieldFormEnumUsart_frame_with_parity
)

var (
	uartInstances = [6]_uart{
		{SERCOM: 0},
		{SERCOM: 1},
		{SERCOM: 2},
		{SERCOM: 3},
		{SERCOM: 4},
		{SERCOM: 5},
	}
	UART0 = &uartInstances[0]
	UART1 = &uartInstances[1]
	UART2 = &uartInstances[2]
	UART3 = &uartInstances[3]
	UART4 = &uartInstances[4]
	UART5 = &uartInstances[5]
)

var (
	_ io.ReadWriter   = (*_uart)(nil)
	_ io.StringWriter = (*_uart)(nil)
)

type _uart struct {
	atsamd21.SERCOM
	txBuffer ringbuffer.RingBuffer
	rxBuffer ringbuffer.RingBuffer
	rxMutex  sync.Mutex
	txMutex  sync.Mutex
}

type Config struct {
	TXD             pin.Pin
	RXD             pin.Pin
	XCK             pin.Pin
	RTS             pin.Pin
	CTS             pin.Pin
	FrameFormat     usart_int.RegisterCtrlaFieldFormEnumType
	BaudHz          uint
	CharacterSize   uint
	NumStopBits     uint
	ReceiveEnabled  bool
	TransmitEnabled bool
	RXBufferSize    uintptr
	TXBufferSize    uintptr
}

func (u *_uart) Configure(config Config) error {
	var mode pin.PMUXFunction
	var rxPad int

	if config.TXD.GetPAD() == 0 && config.TXD.GetSERCOM() == u.SERCOM {
		mode = pin.PMUXFunctionC
		rxPad = config.RXD.GetPAD()
		if (config.RXD != pin.NoPin && (config.RXD.GetSERCOM() != u.SERCOM || rxPad < 0)) ||
			(config.XCK != pin.NoPin && (config.XCK.GetSERCOM() != u.SERCOM || config.XCK.GetPAD() != 1)) ||
			(config.RTS != pin.NoPin && (config.RTS.GetSERCOM() != u.SERCOM || config.RTS.GetPAD() != 2)) ||
			(config.CTS != pin.NoPin && (config.CTS.GetSERCOM() != u.SERCOM || config.CTS.GetPAD() != 3)) ||
			(config.RXD != pin.NoPin && (rxPad == 0 ||
				(config.XCK != pin.NoPin && rxPad == config.XCK.GetPAD()) ||
				(config.RTS != pin.NoPin && rxPad == config.RTS.GetPAD()) ||
				(config.CTS != pin.NoPin && rxPad == config.CTS.GetPAD()))) {
			return corehal.ErrInvalidPinout
		}
	} else if config.TXD.GetAltPAD() == 0 && config.TXD.GetAltSERCOM() == u.SERCOM {
		mode = pin.PMUXFunctionD
		rxPad = config.RXD.GetAltPAD()
		if (config.RXD != pin.NoPin && (config.RXD.GetAltSERCOM() != u.SERCOM || rxPad < 0)) ||
			(config.XCK != pin.NoPin && (config.XCK.GetAltSERCOM() != u.SERCOM || config.XCK.GetAltPAD() != 1)) ||
			(config.RTS != pin.NoPin && (config.RTS.GetAltSERCOM() != u.SERCOM || config.RTS.GetAltPAD() != 2)) ||
			(config.CTS != pin.NoPin && (config.CTS.GetAltSERCOM() != u.SERCOM || config.CTS.GetAltPAD() != 3)) ||
			(config.RXD != pin.NoPin && (rxPad == 0 ||
				(config.XCK != pin.NoPin && rxPad == config.XCK.GetAltPAD()) ||
				(config.RTS != pin.NoPin && rxPad == config.RTS.GetAltPAD()) ||
				(config.CTS != pin.NoPin && rxPad == config.CTS.GetAltPAD()))) {
			return corehal.ErrInvalidPinout
		}
	} else if config.TXD.GetPAD() == 2 && config.TXD.GetSERCOM() == u.SERCOM {
		mode = pin.PMUXFunctionC
		rxPad = config.RXD.GetPAD()
		if (config.RXD != pin.NoPin && (config.RXD.GetSERCOM() != u.SERCOM || rxPad < 0)) ||
			(config.XCK != pin.NoPin && (config.XCK.GetSERCOM() != u.SERCOM || config.XCK.GetPAD() != 3)) ||
			config.RTS != pin.NoPin ||
			config.CTS != pin.NoPin ||
			(config.RXD != pin.NoPin && (rxPad == 2 || (config.XCK != pin.NoPin && rxPad == config.XCK.GetPAD()))) {
			return corehal.ErrInvalidPinout
		}
	} else if config.TXD.GetAltPAD() == 2 && config.TXD.GetAltSERCOM() == u.SERCOM {
		mode = pin.PMUXFunctionD
		rxPad = config.RXD.GetAltPAD()
		if (config.RXD != pin.NoPin && (config.RXD.GetAltSERCOM() != u.SERCOM || rxPad < 0)) ||
			(config.XCK != pin.NoPin && (config.XCK.GetAltSERCOM() != u.SERCOM || config.XCK.GetAltPAD() != 3)) ||
			config.RTS != pin.NoPin ||
			config.CTS != pin.NoPin ||
			(config.RXD != pin.NoPin && (rxPad == 2 || (config.XCK != pin.NoPin && rxPad == config.XCK.GetAltPAD()))) {
			return corehal.ErrInvalidPinout
		}
	} else {
		return corehal.ErrInvalidPinout
	}

	if config.BaudHz == 0 {
		return corehal.ErrInvalidConfig
	}
	if config.CharacterSize == 0 {
		config.CharacterSize = 8
	}
	if config.NumStopBits == 0 {
		config.NumStopBits = 1
	}

	config.TXD.SetPMUX(mode, true)
	if config.RXD != pin.NoPin {
		config.RXD.SetPMUX(mode, true)
	}
	if config.XCK != pin.NoPin {
		config.XCK.SetPMUX(mode, true)
	}
	if config.RTS != pin.NoPin {
		config.RTS.SetPMUX(mode, true)
	}
	if config.CTS != pin.NoPin {
		config.CTS.SetPMUX(mode, true)
	}

	// Enable APBC clock BEFORE touching SERCOM registers.
	u.SERCOM.SetPMEnabled(true)

	inst := usart_int.Instances[u.SERCOM]
	inst.Ctrla.SetSwrst(true)
	for inst.Syncbusy.GetSwrst() {
	}

	baud, fp := u.SERCOM.BaudFP(config.BaudHz)
	inst.Ctrla.SetSampr(usart_int.RegisterCtrlaFieldSamprEnumV_16x_fractional)
	inst.Baud.SetFracfpbaud(baud)
	inst.Baud.SetFracfpfp(fp)

	inst.Ctrla.SetMode(usart_int.RegisterCtrlaFieldModeEnumUsart_int_clk)
	if rxPad >= 0 {
		inst.Ctrla.SetRxpo(usart_int.RegisterCtrlaFieldRxpoEnumType(rxPad))
	}
	if config.XCK != pin.NoPin && config.RTS != pin.NoPin {
		return corehal.ErrInvalidConfig
	} else if config.RTS != pin.NoPin && config.CTS != pin.NoPin {
		inst.Ctrla.SetTxpo(usart_int.RegisterCtrlaFieldTxpoEnumPad2)
	} else if (mode == pin.PMUXFunctionC && config.TXD.GetPAD() == 2) || (mode == pin.PMUXFunctionD && config.TXD.GetAltPAD() == 2) {
		inst.Ctrla.SetTxpo(usart_int.RegisterCtrlaFieldTxpoEnumPad1)
	} else {
		inst.Ctrla.SetTxpo(usart_int.RegisterCtrlaFieldTxpoEnumPad0)
	}
	inst.Ctrla.SetDord(usart_int.RegisterCtrlaFieldDordEnumLsb)
	inst.Ctrla.SetCmode(usart_int.RegisterCtrlaFieldCmodeEnumAsync)

	switch config.CharacterSize {
	case 5:
		inst.Ctrlb.SetChsize(usart_int.RegisterCtrlbFieldChsizeEnumV_5_bit)
	case 6:
		inst.Ctrlb.SetChsize(usart_int.RegisterCtrlbFieldChsizeEnumV_6_bit)
	case 7:
		inst.Ctrlb.SetChsize(usart_int.RegisterCtrlbFieldChsizeEnumV_7_bit)
	case 8:
		inst.Ctrlb.SetChsize(usart_int.RegisterCtrlbFieldChsizeEnumV_8_bit)
	case 9:
		inst.Ctrlb.SetChsize(usart_int.RegisterCtrlbFieldChsizeEnumV_9_bit)
	default:
		return corehal.ErrInvalidConfig
	}
	for inst.Syncbusy.GetCtrlb() {
	}

	inst.Ctrla.SetForm(config.FrameFormat)

	switch config.NumStopBits {
	case 1:
		inst.Ctrlb.SetSbmode(usart_int.RegisterCtrlbFieldSbmodeEnumV_1_bit)
	case 2:
		inst.Ctrlb.SetSbmode(usart_int.RegisterCtrlbFieldSbmodeEnumV_2_bit)
	default:
		return corehal.ErrInvalidConfig
	}
	for inst.Syncbusy.GetCtrlb() {
	}

	if config.ReceiveEnabled {
		inst.Ctrlb.SetRxen(true)
		for inst.Syncbusy.GetCtrlb() {
		}
	}
	if config.TransmitEnabled {
		inst.Ctrlb.SetTxen(true)
		for inst.Syncbusy.GetCtrlb() {
		}
	}

	u.rxBuffer = ringbuffer.New(config.RXBufferSize)
	u.txBuffer = ringbuffer.New(config.TXBufferSize)

	u.SERCOM.SetHandler(irqHandler)
	u.SERCOM.Irq().Enable()
	if config.ReceiveEnabled {
		inst.Intenset.SetRxc(true)
	}

	inst.Ctrla.SetEnable(true)
	for inst.Syncbusy.GetEnable() {
	}
	return nil
}

func irqHandler() {
	sercom := int(scb.Scb.Icsr.GetVectactive()) - 16 - int(atsamd21.IrqSercom0)
	if sercom < 0 || sercom >= len(uartInstances) {
		return
	}
	inst := usart_int.Instances[sercom]
	if inst.Intflag.GetRxc() {
		rxcHandler(sercom)
	}
	if inst.Intflag.GetDre() && inst.Intenset.GetDre() {
		dreHandler(sercom)
	}
}

func rxcHandler(sercom int) {
	b := byte(usart_int.Instances[sercom].Data.GetData())
	uartInstances[sercom].rxBuffer.WriteByte(b)
}

func dreHandler(sercom int) {
	inst := usart_int.Instances[sercom]
	u := &uartInstances[sercom]
	for inst.Intflag.GetDre() {
		b, ok := u.txBuffer.ReadByte()
		if !ok {
			inst.Intenclr.SetDre(true)
			return
		}
		inst.Data.SetData(uint16(b) & 0x1FF)
	}
}

func (u *_uart) Read(p []byte) (n int, err error) {
	u.rxMutex.Lock()
	n = u.rxBuffer.Read(p)
	u.rxMutex.Unlock()
	return n, nil
}

func (u *_uart) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	u.txMutex.Lock()
	inst := usart_int.Instances[u.SERCOM]
	for n < len(p) {
		n += u.txBuffer.Write(p[n:])
		inst.Intenset.SetDre(true)
		if n < len(p) {
			runtime.Gosched()
		}
	}
	u.txMutex.Unlock()
	return n, nil
}

func (u *_uart) WriteString(s string) (n int, err error) {
	if len(s) == 0 {
		return 0, nil
	}
	u.txMutex.Lock()
	inst := usart_int.Instances[u.SERCOM]
	for n < len(s) {
		n += u.txBuffer.WriteString(s[n:])
		inst.Intenset.SetDre(true)
		if n < len(s) {
			runtime.Gosched()
		}
	}
	u.txMutex.Unlock()
	return n, nil
}
