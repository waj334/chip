//go:build atsame5x

package can

import (
	"io"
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

type Frame = corecan.Frame
type DataLengthCode = corecan.DataLengthCode

const (
	DLC8  = corecan.DLC8
	DLC12 = corecan.DLC12
	DLC16 = corecan.DLC16
	DLC20 = corecan.DLC20
	DLC24 = corecan.DLC24
	DLC32 = corecan.DLC32
	DLC48 = corecan.DLC48
	DLC64 = corecan.DLC64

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

var _ io.ReadWriter = CAN0

func ByteLengthToDataLengthCode(length int) DataLengthCode {
	return corecan.ByteLengthToDataLengthCode(length)
}

const (
	FIFOMode  = false
	QueueMode = true

	ErrFrameBufferTooSmall Error = -1
	ErrFIFOOutOfRange      Error = -2
	ErrQueueFull           Error = -3
	ErrUnavailable         Error = -4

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
	case ErrFrameBufferTooSmall:
		return "frame buffer too small"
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

	txDataLength  DataLengthCode
	rx0DataLength DataLengthCode
	rx1DataLength DataLengthCode
	fifo          FIFO
	configured    bool
	mutex         sync.Mutex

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
	TXDataLength  DataLengthCode

	RX0NumElements uint8
	RX0DataLength  DataLengthCode
	RX1NumElements uint8
	RX1DataLength  DataLengthCode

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
		bufLen := FrameLengthInWords(config.TXDataLength) * int(config.TXNumElements)
		st.txBuffer = make([]uint32, bufLen)
		txBufferPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.txBuffer)))

		mod.Txesc.SetTbds(translateTBDS(config.TXDataLength))
		mod.Txbc.SetTbsa(uint16(txBufferPtr))
		mod.Txbc.SetTfqs(config.TXNumElements)
		mod.Txbc.SetTfqm(config.TXQueueMode)
	}

	if config.RX0NumElements > 0 {
		mod.Rxesc.SetF0ds(translateDLC0(config.RX0DataLength))

		bufLen := FrameLengthInWords(config.RX0DataLength) * int(config.RX0NumElements)
		st.rx0Buffer = make([]uint32, bufLen)
		rxBufferPtr := uintptr(unsafe.Pointer(unsafe.SliceData(st.rx0Buffer)))
		mod.Rxf0c.SetF0sa(uint16(rxBufferPtr))
		mod.Rxf0c.SetF0s(config.RX0NumElements)
	}

	if config.RX1NumElements > 0 {
		mod.Rxesc.SetF1ds(translateDLC1(config.RX1DataLength))

		bufLen := FrameLengthInWords(config.RX1DataLength) * int(config.RX1NumElements)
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

	st.txDataLength = config.TXDataLength
	st.rx0DataLength = config.RX0DataLength
	st.rx1DataLength = config.RX1DataLength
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

func (c CAN) ReadFIFO(fifo FIFO, b []byte) (int, error) {
	if c > CAN1 || !controllers[c].configured {
		return 0, ErrUnavailable
	}
	st := &controllers[c]
	st.mutex.Lock()
	defer st.mutex.Unlock()

	mod := regcan.Instances[c]
	var ptr unsafe.Pointer
	var index, fillLevel uint8
	var n int

	switch fifo {
	case FIFO0:
		ptr = unsafe.Pointer(unsafe.SliceData(st.rx0Buffer))
		index = mod.Rxf0s.GetF0gi()
		n = FrameLengthInWords(st.rx0DataLength) * 4
		fillLevel = mod.Rxf0s.GetF0fl()
	case FIFO1:
		ptr = unsafe.Pointer(unsafe.SliceData(st.rx1Buffer))
		index = mod.Rxf1s.GetF1gi()
		n = FrameLengthInWords(st.rx1DataLength) * 4
		fillLevel = mod.Rxf1s.GetF1fl()
	default:
		return 0, ErrFIFOOutOfRange
	}

	if fillLevel == 0 || ptr == nil {
		return 0, nil
	}

	ptr = unsafe.Add(ptr, n*int(index))
	data := unsafe.Slice((*byte)(ptr), n)
	copy(b, data)

	if fifo == FIFO0 {
		mod.Rxf0a.SetF0ai(index)
	} else {
		mod.Rxf1a.SetF1ai(index)
	}
	return n, nil
}

func (c CAN) SetFIFO(index FIFO) {
	if c > CAN1 {
		return
	}
	st := &controllers[c]
	st.mutex.Lock()
	st.fifo = index
	st.mutex.Unlock()
}

func (c CAN) Read(b []byte) (int, error) {
	if c > CAN1 || !controllers[c].configured {
		return 0, ErrUnavailable
	}
	return c.ReadFIFO(controllers[c].fifo, b)
}

func (c CAN) Write(b []byte) (int, error) {
	if c > CAN1 || !controllers[c].configured {
		return 0, ErrUnavailable
	}
	st := &controllers[c]
	st.mutex.Lock()
	defer st.mutex.Unlock()

	mod := regcan.Instances[c]
	if mod.Txfqs.GetTfqf() {
		return 0, ErrQueueFull
	}

	ptr := unsafe.Pointer(unsafe.SliceData(st.txBuffer))
	n := FrameLengthInBytes(st.txDataLength)
	index := int(mod.Txfqs.GetTfqpi())

	slot := unsafe.Add(ptr, n*index)
	frameBuffer := unsafe.Slice((*byte)(slot), n)
	clear(frameBuffer)
	copy(frameBuffer, b)

	mod.Txbar.Store(uint32(1) << index)
	return n, nil
}

func (c CAN) SendFrame(frame Frame) error {
	if c > CAN1 || !controllers[c].configured {
		return ErrUnavailable
	}
	st := &controllers[c]
	st.mutex.Lock()
	defer st.mutex.Unlock()

	mod := regcan.Instances[c]
	if mod.Txfqs.GetTfqf() {
		return ErrQueueFull
	}

	ptr := unsafe.Pointer(unsafe.SliceData(st.txBuffer))
	n := FrameLengthInBytes(st.txDataLength)
	index := int(mod.Txfqs.GetTfqpi())

	slot := unsafe.Add(ptr, n*index)
	frameBuffer := unsafe.Slice((*byte)(slot), n)
	clear(frameBuffer)

	header := (*frameHeader)(slot)
	header.setXTD(frame.Extended)
	if frame.Extended {
		header.setID(frame.ID & 0x1FFFFFFF)
	} else {
		header.setID((frame.ID & 0x7FF) << 18)
	}
	header.setDLC(encodeMcanDLC(frame.DataLengthCode, len(frame.Data)))
	header.setFDF(frame.FD)
	header.setBRS(frame.FD)

	copy(frameBuffer[headerLength:], frame.Data)

	mod.Txbar.Store(uint32(1) << index)
	return nil
}

func (c CAN) ReceiveFrame(fifo FIFO, frameBuffer []byte) (Frame, error) {
	if c > CAN1 || !controllers[c].configured {
		return Frame{Nil: true}, ErrUnavailable
	}
	st := &controllers[c]

	var n int
	switch fifo {
	case FIFO0:
		n = FrameLengthInBytes(st.rx0DataLength)
	case FIFO1:
		n = FrameLengthInBytes(st.rx1DataLength)
	default:
		return Frame{}, ErrFIFOOutOfRange
	}

	if len(frameBuffer) < n {
		return Frame{Nil: true}, ErrFrameBufferTooSmall
	}

	readBytes, err := c.ReadFIFO(fifo, frameBuffer)
	if err != nil || readBytes <= 0 {
		return Frame{Nil: true}, err
	}

	header := (*frameHeader)(unsafe.Pointer(unsafe.SliceData(frameBuffer)))
	ext := header.XTD()
	id := header.ID()
	if !ext {
		id = (id >> 18) & 0x7FF
	}
	dlc, payloadBytes := decodeMcanDLC(header.DLC())
	end := headerLength + payloadBytes
	if end > len(frameBuffer) {
		end = len(frameBuffer)
	}

	return Frame{
		ID:             id,
		Data:           frameBuffer[headerLength:end],
		DataLengthCode: dlc,
		Extended:       ext,
		Nil:            false,
		FD:             header.FDF(),
	}, nil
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

func encodeMcanDLC(code DataLengthCode, dataLen int) uint8 {
	switch code {
	case DLC8:
		if dataLen > 0 && dataLen < 8 {
			return uint8(dataLen)
		}
		return 8
	case DLC12:
		return 9
	case DLC16:
		return 10
	case DLC20:
		return 11
	case DLC24:
		return 12
	case DLC32:
		return 13
	case DLC48:
		return 14
	case DLC64:
		return 15
	default:
		if uint8(code) <= 8 {
			return uint8(code)
		}
		return 8
	}
}

func decodeMcanDLC(raw uint8) (DataLengthCode, int) {
	switch raw {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		return DataLengthCode(raw), int(raw)
	case 8:
		return DLC8, 8
	case 9:
		return DLC12, 12
	case 10:
		return DLC16, 16
	case 11:
		return DLC20, 20
	case 12:
		return DLC24, 24
	case 13:
		return DLC32, 32
	case 14:
		return DLC48, 48
	default:
		return DLC64, 64
	}
}

func translateTBDS(code DataLengthCode) regcan.RegisterTxescFieldTbdsEnumType {
	switch code {
	case DLC8:
		return regcan.RegisterTxescFieldTbdsEnumData8
	case DLC12:
		return regcan.RegisterTxescFieldTbdsEnumData12
	case DLC16:
		return regcan.RegisterTxescFieldTbdsEnumData16
	case DLC20:
		return regcan.RegisterTxescFieldTbdsEnumData20
	case DLC24:
		return regcan.RegisterTxescFieldTbdsEnumData24
	case DLC32:
		return regcan.RegisterTxescFieldTbdsEnumData32
	case DLC48:
		return regcan.RegisterTxescFieldTbdsEnumData48
	case DLC64:
		return regcan.RegisterTxescFieldTbdsEnumData64
	default:
		return regcan.RegisterTxescFieldTbdsEnumData8
	}
}

func translateDLC0(code DataLengthCode) regcan.RegisterRxescFieldF0dsEnumType {
	switch code {
	case DLC8:
		return regcan.RegisterRxescFieldF0dsEnumData8
	case DLC12:
		return regcan.RegisterRxescFieldF0dsEnumData12
	case DLC16:
		return regcan.RegisterRxescFieldF0dsEnumData16
	case DLC20:
		return regcan.RegisterRxescFieldF0dsEnumData20
	case DLC24:
		return regcan.RegisterRxescFieldF0dsEnumData24
	case DLC32:
		return regcan.RegisterRxescFieldF0dsEnumData32
	case DLC48:
		return regcan.RegisterRxescFieldF0dsEnumData48
	case DLC64:
		return regcan.RegisterRxescFieldF0dsEnumData64
	default:
		return regcan.RegisterRxescFieldF0dsEnumData8
	}
}

func translateDLC1(code DataLengthCode) regcan.RegisterRxescFieldF1dsEnumType {
	switch code {
	case DLC8:
		return regcan.RegisterRxescFieldF1dsEnumData8
	case DLC12:
		return regcan.RegisterRxescFieldF1dsEnumData12
	case DLC16:
		return regcan.RegisterRxescFieldF1dsEnumData16
	case DLC20:
		return regcan.RegisterRxescFieldF1dsEnumData20
	case DLC24:
		return regcan.RegisterRxescFieldF1dsEnumData24
	case DLC32:
		return regcan.RegisterRxescFieldF1dsEnumData32
	case DLC48:
		return regcan.RegisterRxescFieldF1dsEnumData48
	case DLC64:
		return regcan.RegisterRxescFieldF1dsEnumData64
	default:
		return regcan.RegisterRxescFieldF1dsEnumData8
	}
}

func FrameLengthInWords(code DataLengthCode) int {
	switch code {
	case DLC8:
		return 4
	case DLC12:
		return 5
	case DLC16:
		return 6
	case DLC20:
		return 7
	case DLC24:
		return 8
	case DLC32:
		return 10
	case DLC48:
		return 14
	case DLC64:
		return 18
	default:
		return 4
	}
}

func FrameLengthInBytes(code DataLengthCode) int {
	return FrameLengthInWords(code) * 4
}
