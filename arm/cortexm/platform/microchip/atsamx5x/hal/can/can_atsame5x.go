//go:build atsame5x

package can

import (
	"runtime"
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/hal/pin"
	regcan "pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/can"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/can_sidfe"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/can_xidfe"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mclk"
	corehal "pkg.si-go.dev/chip/core/hal"
	corecan "pkg.si-go.dev/chip/core/hal/can"
)

// Frame is a CAN or CAN FD frame.
type Frame = corecan.Frame

// ElementSize selects the payload capacity of each message RAM element in a
// transmit or receive FIFO (MCAN TXESC.TBDS / RXESC.FnDS). Frames longer than
// the element size cannot be sent or are truncated by the controller on
// reception.
type ElementSize uint8

const (
	Data8 ElementSize = iota
	Data12
	Data16
	Data20
	Data24
	Data32
	Data48
	Data64
)

const (
	headerLength = 8

	// On all ATSAME5x variants with CAN, CAN0 is NVIC IRQ 78 and CAN1 is NVIC IRQ 79.
	irqCAN0 cortexm.Interrupt = 78
)

// CAN identifies a hardware CAN-FD controller instance (CAN0 or CAN1).
// Being a value handle backed by static .bss state avoids heap allocation.
type CAN uint8

const (
	CAN0 CAN = 0
	CAN1 CAN = 1
)

var _ corecan.CAN = CAN0

const (
	FIFOMode  = false
	QueueMode = true

	ErrFrameTooLarge  Error = -1
	ErrFIFOOutOfRange Error = -2
	ErrQueueFull      Error = -3
	ErrUnavailable    Error = -4

	RejectAll     FilterMode = 0
	AcceptInFIFO0 FilterMode = 1
	AcceptInFIFO1 FilterMode = 2

	FIFO0 FIFO = 0
	FIFO1 FIFO = 1

	Range       FilterType = 0
	Dual        FilterType = 1
	Classic     FilterType = 2
	RangeNoMask FilterType = 3

	Disable                 FilterConfig = 0
	StoreInFIFO0            FilterConfig = 1
	StoreInFIFO1            FilterConfig = 2
	Reject                  FilterConfig = 3
	Priority                FilterConfig = 4
	PriorityAndStoreInFIFO0 FilterConfig = 5
	PriorityAndStoreInFIF1  FilterConfig = 6
	StoreInRXBuffer         FilterConfig = 7
)

var (
	DefaultTiming = BitTiming{
		isDefault: true,
	}

	// Static .bss controller state — no heap allocation for controller instances.
	controllers [2]canState
)

type Error int
type FilterMode uint8
type FIFO uint8
type FilterType uint8
type FilterConfig uint8

func (e Error) Error() string {
	switch e {
	case 0:
		return "no error"
	case ErrFrameTooLarge:
		return "frame payload exceeds the FIFO element size"
	case ErrFIFOOutOfRange:
		return "FIFO index is out of range"
	case ErrQueueFull:
		return "queue is full"
	case ErrUnavailable:
		return "CAN controller unavailable or not configured"
	default:
		return "unknown error"
	}
}

type canState struct {
	rx0Buffer []uint32
	rx1Buffer []uint32
	txBuffer  []uint32

	txElementSize  ElementSize
	rx0ElementSize ElementSize
	rx1ElementSize ElementSize
	configured     bool
	mutex          sync.Mutex

	onNewMessage    func(FIFO)
	onMessageLost   func(FIFO)
	onProtocolError func()

	standardFilters []can_sidfe.PeripheralType
	extendedFilters []can_xidfe.PeripheralType
}

type BitTiming struct {
	JumpWidth         uint8
	AfterSample       uint8
	BeforeSample      uint8
	Prescaler         uint16
	DelayCompensation bool

	isDefault bool
}

type Filter struct {
	ID1    uint32
	ID2    uint32
	Type   FilterType
	Config FilterConfig
}

func (f *Filter) toStandardFilter() (result can_sidfe.PeripheralType) {
	result.Cansidfe0.SetSft(can_sidfe.RegisterCansidfe0FieldSftEnumType(f.Type & 0x3))
	result.Cansidfe0.SetSfec(can_sidfe.RegisterCansidfe0FieldSfecEnumType(f.Config & 0x7))
	result.Cansidfe0.SetSfid1(uint16(f.ID1 & 0x7FF))
	result.Cansidfe0.SetSfid2(uint16(f.ID2 & 0x7FF))
	return result
}

func (f *Filter) toExtendedFilter() (result can_xidfe.PeripheralType) {
	result.Canxidfe0.SetEfec(can_xidfe.RegisterCanxidfe0FieldEfecEnumType(f.Config & 0x7))
	result.Canxidfe0.SetEfid1(f.ID1 & 0x1FFFFFFF)
	result.Canxidfe1.SetEft(can_xidfe.RegisterCanxidfe1FieldEftEnumType(f.Type & 0x3))
	result.Canxidfe1.SetEfid2(f.ID2 & 0x1FFFFFFF)
	return result
}

type Config struct {
	TX pin.Pin
	RX pin.Pin

	TXQueueMode   bool
	TXNumElements uint8
	TXElementSize ElementSize

	RX0NumElements uint8
	RX0ElementSize ElementSize
	RX1NumElements uint8
	RX1ElementSize ElementSize

	StandardFilterMode FilterMode
	ExtendedFilterMode FilterMode
	FD                 bool

	StandardFilters []Filter
	ExtendedFilters []Filter

	DataBitTiming    BitTiming
	NominalBitTiming BitTiming

	OnNewMessage    func(FIFO)
	OnMessageLost   func(FIFO)
	OnProtocolError func()
}

func (c *Config) validate() (CAN, error) {
	if c.TX == pin.PA22 || c.TX == pin.PA24 {
		if c.RX == pin.PA23 || c.RX == pin.PA25 {
			return CAN0, nil
		}
	} else if c.TX == pin.PB12 || c.TX == pin.PB14 {
		if c.RX == pin.PB13 || c.RX == pin.PB15 {
			return CAN1, nil
		}
	}
	return 0xFF, corehal.ErrInvalidPinout
}

// enableAHBClock enables the controller's AHB clock bit and verifies that the
// hardware implements that CAN instance (unimplemented CAN0/CAN1 bits in
// MCLK.AHBMASK are RAZ/WI on 0-CAN and 1-CAN variants).
func (c CAN) enableAHBClock() bool {
	switch c {
	case CAN0:
		mclk.Mclk.Ahbmask.SetCan0(true)
		return mclk.Mclk.Ahbmask.GetCan0()
	case CAN1:
		mclk.Mclk.Ahbmask.SetCan1(true)
		return mclk.Mclk.Ahbmask.GetCan1()
	default:
		return false
	}
}

func (c CAN) Configure(config Config) error {
	if c > CAN1 {
		return ErrUnavailable
	}
	st := &controllers[c]
	st.configured = false

	pinInstance, err := config.validate()
	if err != nil {
		return err
	}
	if pinInstance != c {
		return corehal.ErrInvalidConfig
	}

	if !c.enableAHBClock() {
		return ErrUnavailable
	}

	if c == CAN0 {
		config.TX.SetPMUX(pin.PMUXFunctionI, true)
		config.RX.SetPMUX(pin.PMUXFunctionI, true)
	} else {
		config.TX.SetPMUX(pin.PMUXFunctionH, true)
		config.RX.SetPMUX(pin.PMUXFunctionH, true)
	}

	mod := regcan.Instances[c]

	// Enter initialization mode and enable configuration changes.
	c.setInit(true)
	mod.Cccr.SetCce(true)

	if !config.NominalBitTiming.isDefault {
		mod.Nbtp.SetNtseg2(config.NominalBitTiming.AfterSample)
		mod.Nbtp.SetNtseg1(config.NominalBitTiming.BeforeSample)
		mod.Nbtp.SetNbrp(config.NominalBitTiming.Prescaler)
		mod.Nbtp.SetNsjw(config.NominalBitTiming.JumpWidth)
	}

	if !config.DataBitTiming.isDefault {
		mod.Dbtp.SetDtseg2(config.DataBitTiming.AfterSample)
		mod.Dbtp.SetDtseg1(config.DataBitTiming.BeforeSample)
		mod.Dbtp.SetDbrp(uint8(config.DataBitTiming.Prescaler))
		mod.Dbtp.SetDsjw(config.DataBitTiming.JumpWidth)
		mod.Dbtp.SetTdc(config.DataBitTiming.DelayCompensation)
	}

	mod.Cccr.SetFdoe(config.FD)
	mod.Cccr.SetBrse(config.FD)

	if config.TXNumElements > 0 {
		bufLen := config.TXElementSize.words() * int(config.TXNumElements)
		st.txBuffer = make([]uint32, bufLen)
		txBufferPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.txBuffer)))

		mod.Txesc.SetTbds(translateTBDS(config.TXElementSize))
		mod.Txbc.SetTbsa(uint16(txBufferPtr))
		mod.Txbc.SetTfqs(config.TXNumElements)
		mod.Txbc.SetTfqm(config.TXQueueMode)
	}

	if config.RX0NumElements > 0 {
		mod.Rxesc.SetF0ds(translateF0DS(config.RX0ElementSize))

		bufLen := config.RX0ElementSize.words() * int(config.RX0NumElements)
		st.rx0Buffer = make([]uint32, bufLen)
		rxBufferPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.rx0Buffer)))
		mod.Rxf0c.SetF0sa(uint16(rxBufferPtr))
		mod.Rxf0c.SetF0s(config.RX0NumElements)
	}

	if config.RX1NumElements > 0 {
		mod.Rxesc.SetF1ds(translateF1DS(config.RX1ElementSize))

		bufLen := config.RX1ElementSize.words() * int(config.RX1NumElements)
		st.rx1Buffer = make([]uint32, bufLen)
		rxBufferPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.rx1Buffer)))
		mod.Rxf1c.SetF1sa(uint16(rxBufferPtr))
		mod.Rxf1c.SetF1s(config.RX1NumElements)
	}

	mod.Gfc.SetRrfe(false)

	var standardFilterMode regcan.RegisterGfcFieldAnfsEnumType
	switch config.StandardFilterMode {
	case RejectAll:
		standardFilterMode = regcan.RegisterGfcFieldAnfsEnumReject
	case AcceptInFIFO0:
		standardFilterMode = regcan.RegisterGfcFieldAnfsEnumRxf0
	case AcceptInFIFO1:
		standardFilterMode = regcan.RegisterGfcFieldAnfsEnumRxf1
	default:
		return corehal.ErrInvalidConfig
	}
	mod.Gfc.SetAnfs(standardFilterMode)

	var extendedFilterMode regcan.RegisterGfcFieldAnfeEnumType
	switch config.ExtendedFilterMode {
	case RejectAll:
		extendedFilterMode = regcan.RegisterGfcFieldAnfeEnumReject
	case AcceptInFIFO0:
		extendedFilterMode = regcan.RegisterGfcFieldAnfeEnumRxf0
	case AcceptInFIFO1:
		extendedFilterMode = regcan.RegisterGfcFieldAnfeEnumRxf1
	default:
		return corehal.ErrInvalidConfig
	}
	mod.Gfc.SetAnfe(extendedFilterMode)

	if numElements := len(config.StandardFilters); numElements > 0 {
		st.standardFilters = make([]can_sidfe.PeripheralType, numElements)
		for i := range config.StandardFilters {
			st.standardFilters[i] = config.StandardFilters[i].toStandardFilter()
		}
		flssaPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.standardFilters)))
		mod.Sidfc.SetFlssa(uint16(flssaPtr))
		mod.Sidfc.SetLss(uint8(numElements))
	}

	if numElements := len(config.ExtendedFilters); numElements > 0 {
		st.extendedFilters = make([]can_xidfe.PeripheralType, numElements)
		for i := range config.ExtendedFilters {
			st.extendedFilters[i] = config.ExtendedFilters[i].toExtendedFilter()
		}
		flesaPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.extendedFilters)))
		mod.Xidfc.SetFlesa(uint16(flesaPtr))
		mod.Xidfc.SetLse(uint8(numElements))
	}

	st.txElementSize = config.TXElementSize
	st.rx0ElementSize = config.RX0ElementSize
	st.rx1ElementSize = config.RX1ElementSize
	st.onMessageLost = config.OnMessageLost
	st.onNewMessage = config.OnNewMessage
	st.onProtocolError = config.OnProtocolError
	st.configured = true

	(irqCAN0 + cortexm.Interrupt(c)).Enable()

	mod.Ie.SetRf0ne(true)
	mod.Ie.SetRf1ne(config.RX1NumElements > 0)
	mod.Ie.SetPede(true)
	mod.Ie.SetPeae(true)

	// Route enabled interrupts onto line 0 (EINT0).
	mod.Ils.SetRf0nl(false)
	mod.Ils.SetRf1nl(false)
	mod.Ils.SetPedl(false)
	mod.Ils.SetPeal(false)

	mod.Ile.SetEint0(true)
	mod.Ile.SetEint1(true)

	mod.Cccr.SetCce(false)
	c.setInit(false)

	return nil
}

// Send implements core/hal/can.CAN. It waits (yielding) while the transmit
// FIFO/queue is full.
func (c CAN) Send(f *Frame) error {
	if c > CAN1 || !controllers[c].configured {
		return ErrUnavailable
	}
	st := &controllers[c]
	n := int(f.Len)
	if n > st.txElementSize.payload() || (!f.FD && n > 8) {
		return ErrFrameTooLarge
	}

	mod := regcan.Instances[c]
	for {
		st.mutex.Lock()
		if !mod.Txfqs.GetTfqf() {
			break
		}
		st.mutex.Unlock()
		runtime.Gosched()
	}
	defer st.mutex.Unlock()

	size := st.txElementSize.words() * 4
	index := int(mod.Txfqs.GetTfqpi())
	slot := unsafe.Add(unsafe.Pointer(unsafe.SliceData(st.txBuffer)), size*index)
	element := unsafe.Slice((*byte)(slot), size)
	clear(element)

	header := (*frameHeader)(slot)
	header.setXTD(f.Extended)
	if f.Extended {
		header.setID(f.ID & 0x1FFFFFFF)
	} else {
		header.setID((f.ID & 0x7FF) << 18)
	}
	header.setRTR(f.Remote && !f.FD)
	header.setDLC(corecan.LenToDLC(n))
	header.setFDF(f.FD)
	header.setBRS(f.FD && f.BRS)
	if !header.RTR() {
		copy(element[headerLength:], f.Data[:n])
	}

	mod.Txbar.Store(uint32(1) << index)
	return nil
}

// Receive implements core/hal/can.CAN. It waits (yielding) until a frame is
// available in receive FIFO 0 or FIFO 1, taking FIFO 0 first.
func (c CAN) Receive(f *Frame) error {
	for {
		ok, err := c.ReceiveFIFO(FIFO0, f)
		if err != nil || ok {
			return err
		}
		if ok, err = c.ReceiveFIFO(FIFO1, f); err != nil || ok {
			return err
		}
		runtime.Gosched()
	}
}

// Buffered implements core/hal/can.CAN.
func (c CAN) Buffered() int {
	if c > CAN1 || !controllers[c].configured {
		return 0
	}
	mod := regcan.Instances[c]
	return int(mod.Rxf0s.GetF0fl()) + int(mod.Rxf1s.GetF1fl())
}

// ReceiveFIFO reads the oldest frame from one receive FIFO into f without
// waiting. It reports false if the FIFO is empty.
func (c CAN) ReceiveFIFO(fifo FIFO, f *Frame) (bool, error) {
	if c > CAN1 || !controllers[c].configured {
		return false, ErrUnavailable
	}
	st := &controllers[c]
	st.mutex.Lock()
	defer st.mutex.Unlock()

	mod := regcan.Instances[c]
	var base unsafe.Pointer
	var index, fillLevel uint8
	var size int

	switch fifo {
	case FIFO0:
		base = unsafe.Pointer(unsafe.SliceData(st.rx0Buffer))
		index = mod.Rxf0s.GetF0gi()
		size = st.rx0ElementSize.words() * 4
		fillLevel = mod.Rxf0s.GetF0fl()
	case FIFO1:
		base = unsafe.Pointer(unsafe.SliceData(st.rx1Buffer))
		index = mod.Rxf1s.GetF1gi()
		size = st.rx1ElementSize.words() * 4
		fillLevel = mod.Rxf1s.GetF1fl()
	default:
		return false, ErrFIFOOutOfRange
	}
	if fillLevel == 0 || base == nil {
		return false, nil
	}

	slot := unsafe.Add(base, size*int(index))
	header := (*frameHeader)(slot)
	f.Extended = header.XTD()
	f.ID = header.ID()
	if !f.Extended {
		f.ID = (f.ID >> 18) & 0x7FF
	}
	f.FD = header.FDF()
	f.BRS = header.BRS()
	f.Remote = header.RTR()
	n := corecan.ClassicDLCToLen(header.DLC())
	if f.FD {
		n = corecan.DLCToLen(header.DLC())
	}
	f.Len = uint8(n)
	if max := size - headerLength; n > max {
		n = max
	}
	if !f.Remote {
		copy(f.Data[:n], unsafe.Slice((*byte)(unsafe.Add(slot, headerLength)), n))
	}

	if fifo == FIFO0 {
		mod.Rxf0a.SetF0ai(index)
	} else {
		mod.Rxf1a.SetF1ai(index)
	}
	return true, nil
}

func (c CAN) _onNewMessage(fifo FIFO) {
	st := &controllers[c]
	mod := regcan.Instances[c]
	if st.onNewMessage != nil {
		st.onNewMessage(fifo)
	}
	if fifo == FIFO0 {
		mod.Ir.SetRf0n(true)
	} else {
		mod.Ir.SetRf1n(true)
	}
}

func (c CAN) _onMessageLost(fifo FIFO) {
	st := &controllers[c]
	mod := regcan.Instances[c]
	if st.onMessageLost != nil {
		st.onMessageLost(fifo)
	}
	if fifo == FIFO0 {
		mod.Ir.SetRf0l(true)
	} else {
		mod.Ir.SetRf1l(true)
	}
}

func (c CAN) _onProtocolError() {
	st := &controllers[c]
	mod := regcan.Instances[c]
	if st.onProtocolError != nil {
		st.onProtocolError()
	}
	if mod.Ir.GetPed() {
		mod.Ir.SetPed(true)
	}
	if mod.Ir.GetPea() {
		mod.Ir.SetPea(true)
	}
}

func canEvent(c CAN) {
	if c > CAN1 || !controllers[c].configured {
		return
	}
	mod := regcan.Instances[c]

	if mod.Ir.GetPed() || mod.Ir.GetPea() {
		c._onProtocolError()
	}
	if mod.Ir.GetRf0n() {
		c._onNewMessage(FIFO0)
	}
	if mod.Ir.GetRf0l() {
		c._onMessageLost(FIFO0)
	}
	if mod.Ir.GetRf1n() {
		c._onNewMessage(FIFO1)
	}
	if mod.Ir.GetRf1l() {
		c._onMessageLost(FIFO1)
	}
}

func (c CAN) setInit(on bool) {
	mod := regcan.Instances[c]
	mod.Cccr.SetInit(on)
	for mod.Cccr.GetInit() != on {
	}
}

//sigo:interrupt can0Handler Can0Handler
func can0Handler() {
	canEvent(CAN0)
}

//sigo:interrupt can1Handler Can1Handler
func can1Handler() {
	canEvent(CAN1)
}

func translateTBDS(code ElementSize) regcan.RegisterTxescFieldTbdsEnumType {
	switch code {
	case Data8:
		return regcan.RegisterTxescFieldTbdsEnumData8
	case Data12:
		return regcan.RegisterTxescFieldTbdsEnumData12
	case Data16:
		return regcan.RegisterTxescFieldTbdsEnumData16
	case Data20:
		return regcan.RegisterTxescFieldTbdsEnumData20
	case Data24:
		return regcan.RegisterTxescFieldTbdsEnumData24
	case Data32:
		return regcan.RegisterTxescFieldTbdsEnumData32
	case Data48:
		return regcan.RegisterTxescFieldTbdsEnumData48
	case Data64:
		return regcan.RegisterTxescFieldTbdsEnumData64
	default:
		return regcan.RegisterTxescFieldTbdsEnumData8
	}
}

func translateF0DS(code ElementSize) regcan.RegisterRxescFieldF0dsEnumType {
	switch code {
	case Data8:
		return regcan.RegisterRxescFieldF0dsEnumData8
	case Data12:
		return regcan.RegisterRxescFieldF0dsEnumData12
	case Data16:
		return regcan.RegisterRxescFieldF0dsEnumData16
	case Data20:
		return regcan.RegisterRxescFieldF0dsEnumData20
	case Data24:
		return regcan.RegisterRxescFieldF0dsEnumData24
	case Data32:
		return regcan.RegisterRxescFieldF0dsEnumData32
	case Data48:
		return regcan.RegisterRxescFieldF0dsEnumData48
	case Data64:
		return regcan.RegisterRxescFieldF0dsEnumData64
	default:
		return regcan.RegisterRxescFieldF0dsEnumData8
	}
}

func translateF1DS(code ElementSize) regcan.RegisterRxescFieldF1dsEnumType {
	switch code {
	case Data8:
		return regcan.RegisterRxescFieldF1dsEnumData8
	case Data12:
		return regcan.RegisterRxescFieldF1dsEnumData12
	case Data16:
		return regcan.RegisterRxescFieldF1dsEnumData16
	case Data20:
		return regcan.RegisterRxescFieldF1dsEnumData20
	case Data24:
		return regcan.RegisterRxescFieldF1dsEnumData24
	case Data32:
		return regcan.RegisterRxescFieldF1dsEnumData32
	case Data48:
		return regcan.RegisterRxescFieldF1dsEnumData48
	case Data64:
		return regcan.RegisterRxescFieldF1dsEnumData64
	default:
		return regcan.RegisterRxescFieldF1dsEnumData8
	}
}

// words returns the size in 32-bit words of one message RAM element
// (two header words plus the payload).
func (e ElementSize) words() int {
	return 2 + (e.payload()+3)/4
}

// payload returns the payload capacity in bytes.
func (e ElementSize) payload() int {
	switch e {
	case Data12:
		return 12
	case Data16:
		return 16
	case Data20:
		return 20
	case Data24:
		return 24
	case Data32:
		return 32
	case Data48:
		return 48
	case Data64:
		return 64
	default:
		return 8
	}
}
