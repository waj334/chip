//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package usb1

import (
	"unsafe"
	"volatile"
)

var (
	Usb1 = (*_usb1)(unsafe.Pointer(uintptr(0x402e0000)))
	Usb2 = (*_usb1)(unsafe.Pointer(uintptr(0x402e0200)))

	Instances = [2]*_usb1{
		Usb1,
		Usb2,
	}
)

type _usb1 struct {
	Id             RegisterIdType
	Hwgeneral      RegisterHwgeneralType
	Hwhost         RegisterHwhostType
	Hwdevice       RegisterHwdeviceType
	Hwtxbuf        RegisterHwtxbufType
	Hwrxbuf        RegisterHwrxbufType
	_              [104]byte
	Gptimer0ld     RegisterGptimer0ldType
	Gptimer0ctrl   RegisterGptimer0ctrlType
	Gptimer1ld     RegisterGptimer1ldType
	Gptimer1ctrl   RegisterGptimer1ctrlType
	Sbuscfg        RegisterSbuscfgType
	_              [108]byte
	Caplength      RegisterCaplengthType
	_              [1]byte
	Hciversion     RegisterHciversionType
	Hcsparams      RegisterHcsparamsType
	Hccparams      RegisterHccparamsType
	_              [20]byte
	Dciversion     RegisterDciversionType
	_              [2]byte
	Dccparams      RegisterDccparamsType
	_              [24]byte
	Usbcmd         RegisterUsbcmdType
	Usbsts         RegisterUsbstsType
	Usbintr        RegisterUsbintrType
	Frindex        RegisterFrindexType
	_              [4]byte
	Deviceaddr     RegisterDeviceaddrType
	Asynclistaddr  RegisterAsynclistaddrType
	_              [4]byte
	Burstsize      RegisterBurstsizeType
	Txfilltuning   RegisterTxfilltuningType
	_              [16]byte
	Endptnak       RegisterEndptnakType
	Endptnaken     RegisterEndptnakenType
	Configflag     RegisterConfigflagType
	Portsc1        RegisterPortsc1Type
	_              [28]byte
	Otgsc          RegisterOtgscType
	Usbmode        RegisterUsbmodeType
	Endptsetupstat RegisterEndptsetupstatType
	Endptprime     RegisterEndptprimeType
	Endptflush     RegisterEndptflushType
	Endptstat      RegisterEndptstatType
	Endptcomplete  RegisterEndptcompleteType
	Endptctrl0     RegisterEndptctrl0Type
	Endptctrl1     RegisterEndptctrl1Type
	Endptctrl2     RegisterEndptctrl2Type
	Endptctrl3     RegisterEndptctrl3Type
	Endptctrl4     RegisterEndptctrl4Type
	Endptctrl5     RegisterEndptctrl5Type
	Endptctrl6     RegisterEndptctrl6Type
	Endptctrl7     RegisterEndptctrl7Type
}

func (p *_usb1) Periodiclistbase() *RegisterPeriodiclistbaseType {
	return (*RegisterPeriodiclistbaseType)(unsafe.Add(unsafe.Pointer(p), 0x154))
}

func (p *_usb1) Endptlistaddr() *RegisterEndptlistaddrType {
	return (*RegisterEndptlistaddrType)(unsafe.Add(unsafe.Pointer(p), 0x158))
}

// RegisterIdType Identification register
type RegisterIdType uint32

func (r *RegisterIdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdFieldIdShift = 0
	RegisterIdFieldIdMask  = 0x3f
)

// GetId Configuration number
func (r *RegisterIdType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdFieldIdMask) >> RegisterIdFieldIdShift)
}

const (
	RegisterIdFieldNidShift = 8
	RegisterIdFieldNidMask  = 0x3f00
)

// GetNid Complement version of ID
func (r *RegisterIdType) GetNid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdFieldNidMask) >> RegisterIdFieldNidShift)
}

const (
	RegisterIdFieldRevisionShift = 16
	RegisterIdFieldRevisionMask  = 0xff0000
)

// GetRevision Revision number of the controller core.
func (r *RegisterIdType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdFieldRevisionMask) >> RegisterIdFieldRevisionShift)
}

// RegisterHwgeneralType Hardware General
type RegisterHwgeneralType uint32

func (r *RegisterHwgeneralType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHwgeneralType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHwgeneralType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHwgeneralType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHwgeneralType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHwgeneralFieldPhywEnumType uint8

const (
	// RegisterHwgeneralFieldPhywEnumPhyw_0 8 bit wide data bus Software non-programmable
	RegisterHwgeneralFieldPhywEnumPhyw_0 RegisterHwgeneralFieldPhywEnumType = 0x0

	// RegisterHwgeneralFieldPhywEnumPhyw_1 16 bit wide data bus Software non-programmable
	RegisterHwgeneralFieldPhywEnumPhyw_1 RegisterHwgeneralFieldPhywEnumType = 0x1

	// RegisterHwgeneralFieldPhywEnumPhyw_2 Reset to 8 bit wide data bus Software programmable
	RegisterHwgeneralFieldPhywEnumPhyw_2 RegisterHwgeneralFieldPhywEnumType = 0x2

	// RegisterHwgeneralFieldPhywEnumPhyw_3 Reset to 16 bit wide data bus Software programmable
	RegisterHwgeneralFieldPhywEnumPhyw_3 RegisterHwgeneralFieldPhywEnumType = 0x3

	RegisterHwgeneralFieldPhywShift = 4
	RegisterHwgeneralFieldPhywMask  = 0x30
)

// GetPhyw Data width of the transciever connected to the controller core. PHYW bit reset value is
func (r *RegisterHwgeneralType) GetPhyw() RegisterHwgeneralFieldPhywEnumType {
	return RegisterHwgeneralFieldPhywEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHwgeneralFieldPhywMask) >> RegisterHwgeneralFieldPhywShift)
}

type RegisterHwgeneralFieldPhymEnumType uint8

const (
	// RegisterHwgeneralFieldPhymEnumPhym_0 UTMI/UMTI+
	RegisterHwgeneralFieldPhymEnumPhym_0 RegisterHwgeneralFieldPhymEnumType = 0x0

	// RegisterHwgeneralFieldPhymEnumPhym_1 ULPI DDR
	RegisterHwgeneralFieldPhymEnumPhym_1 RegisterHwgeneralFieldPhymEnumType = 0x1

	// RegisterHwgeneralFieldPhymEnumPhym_2 ULPI
	RegisterHwgeneralFieldPhymEnumPhym_2 RegisterHwgeneralFieldPhymEnumType = 0x2

	// RegisterHwgeneralFieldPhymEnumPhym_3 Serial Only
	RegisterHwgeneralFieldPhymEnumPhym_3 RegisterHwgeneralFieldPhymEnumType = 0x3

	// RegisterHwgeneralFieldPhymEnumPhym_4 Software programmable - reset to UTMI/UTMI+
	RegisterHwgeneralFieldPhymEnumPhym_4 RegisterHwgeneralFieldPhymEnumType = 0x4

	// RegisterHwgeneralFieldPhymEnumPhym_5 Software programmable - reset to ULPI DDR
	RegisterHwgeneralFieldPhymEnumPhym_5 RegisterHwgeneralFieldPhymEnumType = 0x5

	// RegisterHwgeneralFieldPhymEnumPhym_6 Software programmable - reset to ULPI
	RegisterHwgeneralFieldPhymEnumPhym_6 RegisterHwgeneralFieldPhymEnumType = 0x6

	// RegisterHwgeneralFieldPhymEnumPhym_7 Software programmable - reset to Serial
	RegisterHwgeneralFieldPhymEnumPhym_7 RegisterHwgeneralFieldPhymEnumType = 0x7

	RegisterHwgeneralFieldPhymShift = 6
	RegisterHwgeneralFieldPhymMask  = 0x1c0
)

// GetPhym Transciever type
func (r *RegisterHwgeneralType) GetPhym() RegisterHwgeneralFieldPhymEnumType {
	return RegisterHwgeneralFieldPhymEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHwgeneralFieldPhymMask) >> RegisterHwgeneralFieldPhymShift)
}

type RegisterHwgeneralFieldSmEnumType uint8

const (
	// RegisterHwgeneralFieldSmEnumSm_0 No Serial Engine, always use parallel signalling.
	RegisterHwgeneralFieldSmEnumSm_0 RegisterHwgeneralFieldSmEnumType = 0x0

	// RegisterHwgeneralFieldSmEnumSm_1 Serial Engine present, always use serial signalling for FS/LS.
	RegisterHwgeneralFieldSmEnumSm_1 RegisterHwgeneralFieldSmEnumType = 0x1

	// RegisterHwgeneralFieldSmEnumSm_2 Software programmable - Reset to use parallel signalling for FS/LS
	RegisterHwgeneralFieldSmEnumSm_2 RegisterHwgeneralFieldSmEnumType = 0x2

	// RegisterHwgeneralFieldSmEnumSm_3 Software programmable - Reset to use serial signalling for FS/LS
	RegisterHwgeneralFieldSmEnumSm_3 RegisterHwgeneralFieldSmEnumType = 0x3

	RegisterHwgeneralFieldSmShift = 9
	RegisterHwgeneralFieldSmMask  = 0x600
)

// GetSm Serial interface mode capability
func (r *RegisterHwgeneralType) GetSm() RegisterHwgeneralFieldSmEnumType {
	return RegisterHwgeneralFieldSmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHwgeneralFieldSmMask) >> RegisterHwgeneralFieldSmShift)
}

// RegisterHwhostType Host Hardware Parameters
type RegisterHwhostType uint32

func (r *RegisterHwhostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHwhostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHwhostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHwhostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHwhostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHwhostFieldHcEnumType bool

const (
	// RegisterHwhostFieldHcEnumHc_0 Not supported
	RegisterHwhostFieldHcEnumHc_0 RegisterHwhostFieldHcEnumType = false

	// RegisterHwhostFieldHcEnumHc_1 Supported
	RegisterHwhostFieldHcEnumHc_1 RegisterHwhostFieldHcEnumType = true

	RegisterHwhostFieldHcShift = 0
	RegisterHwhostFieldHcMask  = 0x1
)

// GetHc Host Capable. Indicating whether host operation mode is supported or not.
func (r *RegisterHwhostType) GetHc() RegisterHwhostFieldHcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHwhostFieldHcMask) != 0
}

const (
	RegisterHwhostFieldNportShift = 1
	RegisterHwhostFieldNportMask  = 0xe
)

// GetNport The Nmber of downstream ports supported by the host controller is (NPORT+1)
func (r *RegisterHwhostType) GetNport() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwhostFieldNportMask) >> RegisterHwhostFieldNportShift)
}

// RegisterHwdeviceType Device Hardware Parameters
type RegisterHwdeviceType uint32

func (r *RegisterHwdeviceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHwdeviceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHwdeviceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHwdeviceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHwdeviceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHwdeviceFieldDcEnumType bool

const (
	// RegisterHwdeviceFieldDcEnumDc_0 Not supported
	RegisterHwdeviceFieldDcEnumDc_0 RegisterHwdeviceFieldDcEnumType = false

	// RegisterHwdeviceFieldDcEnumDc_1 Supported
	RegisterHwdeviceFieldDcEnumDc_1 RegisterHwdeviceFieldDcEnumType = true

	RegisterHwdeviceFieldDcShift = 0
	RegisterHwdeviceFieldDcMask  = 0x1
)

// GetDc Device Capable. Indicating whether device operation mode is supported or not.
func (r *RegisterHwdeviceType) GetDc() RegisterHwdeviceFieldDcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHwdeviceFieldDcMask) != 0
}

const (
	RegisterHwdeviceFieldDevepShift = 1
	RegisterHwdeviceFieldDevepMask  = 0x3e
)

// GetDevep Device Endpoint Number
func (r *RegisterHwdeviceType) GetDevep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwdeviceFieldDevepMask) >> RegisterHwdeviceFieldDevepShift)
}

// RegisterHwtxbufType TX Buffer Hardware Parameters
type RegisterHwtxbufType uint32

func (r *RegisterHwtxbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHwtxbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHwtxbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHwtxbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHwtxbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHwtxbufFieldTxburstShift = 0
	RegisterHwtxbufFieldTxburstMask  = 0xff
)

// GetTxburst Default burst size for memory to TX buffer transfer
func (r *RegisterHwtxbufType) GetTxburst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwtxbufFieldTxburstMask) >> RegisterHwtxbufFieldTxburstShift)
}

const (
	RegisterHwtxbufFieldTxchanaddShift = 16
	RegisterHwtxbufFieldTxchanaddMask  = 0xff0000
)

// GetTxchanadd TX FIFO Buffer size is: (2^TXCHANADD) * 4 Bytes
func (r *RegisterHwtxbufType) GetTxchanadd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwtxbufFieldTxchanaddMask) >> RegisterHwtxbufFieldTxchanaddShift)
}

// RegisterHwrxbufType RX Buffer Hardware Parameters
type RegisterHwrxbufType uint32

func (r *RegisterHwrxbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHwrxbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHwrxbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHwrxbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHwrxbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHwrxbufFieldRxburstShift = 0
	RegisterHwrxbufFieldRxburstMask  = 0xff
)

// GetRxburst Default burst size for memory to RX buffer transfer
func (r *RegisterHwrxbufType) GetRxburst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwrxbufFieldRxburstMask) >> RegisterHwrxbufFieldRxburstShift)
}

const (
	RegisterHwrxbufFieldRxaddShift = 8
	RegisterHwrxbufFieldRxaddMask  = 0xff00
)

// GetRxadd Buffer total size for all receive endpoints is (2^RXADD)
func (r *RegisterHwrxbufType) GetRxadd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHwrxbufFieldRxaddMask) >> RegisterHwrxbufFieldRxaddShift)
}

// RegisterGptimer0ldType General Purpose Timer #0 Load
type RegisterGptimer0ldType uint32

func (r *RegisterGptimer0ldType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGptimer0ldType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGptimer0ldType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGptimer0ldType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGptimer0ldType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGptimer0ldFieldGptldShift = 0
	RegisterGptimer0ldFieldGptldMask  = 0xffffff
)

// GetGptld General Purpose Timer Load Value These bit fields are loaded to GPTCNT bits when GPTRST bit is set '1b'
func (r *RegisterGptimer0ldType) GetGptld() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGptimer0ldFieldGptldMask) >> RegisterGptimer0ldFieldGptldShift)
}

// SetGptld General Purpose Timer Load Value These bit fields are loaded to GPTCNT bits when GPTRST bit is set '1b'
func (r *RegisterGptimer0ldType) SetGptld(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGptimer0ldFieldGptldMask)|(uint32(value)<<RegisterGptimer0ldFieldGptldShift))
}

// RegisterGptimer0ctrlType General Purpose Timer #0 Controller
type RegisterGptimer0ctrlType uint32

func (r *RegisterGptimer0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGptimer0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGptimer0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGptimer0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGptimer0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGptimer0ctrlFieldGptcntShift = 0
	RegisterGptimer0ctrlFieldGptcntMask  = 0xffffff
)

// GetGptcnt General Purpose Timer Counter. This field is the count value of the countdown timer.
func (r *RegisterGptimer0ctrlType) GetGptcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGptimer0ctrlFieldGptcntMask) >> RegisterGptimer0ctrlFieldGptcntShift)
}

// SetGptcnt General Purpose Timer Counter. This field is the count value of the countdown timer.
func (r *RegisterGptimer0ctrlType) SetGptcnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGptimer0ctrlFieldGptcntMask)|(uint32(value)<<RegisterGptimer0ctrlFieldGptcntShift))
}

type RegisterGptimer0ctrlFieldGptmodeEnumType bool

const (
	// RegisterGptimer0ctrlFieldGptmodeEnumGptmode_0 One Shot Mode
	RegisterGptimer0ctrlFieldGptmodeEnumGptmode_0 RegisterGptimer0ctrlFieldGptmodeEnumType = false

	// RegisterGptimer0ctrlFieldGptmodeEnumGptmode_1 Repeat Mode
	RegisterGptimer0ctrlFieldGptmodeEnumGptmode_1 RegisterGptimer0ctrlFieldGptmodeEnumType = true

	RegisterGptimer0ctrlFieldGptmodeShift = 24
	RegisterGptimer0ctrlFieldGptmodeMask  = 0x1000000
)

// GetGptmode General Purpose Timer Mode In one shot mode, the timer will count down to zero, generate an interrupt, and stop until the counter is reset by software; In repeat mode, the timer will count down to zero, generate an interrupt and automatically reload the counter value from GPTLD bits to start again
func (r *RegisterGptimer0ctrlType) GetGptmode() RegisterGptimer0ctrlFieldGptmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer0ctrlFieldGptmodeMask) != 0
}

// SetGptmode General Purpose Timer Mode In one shot mode, the timer will count down to zero, generate an interrupt, and stop until the counter is reset by software; In repeat mode, the timer will count down to zero, generate an interrupt and automatically reload the counter value from GPTLD bits to start again
func (r *RegisterGptimer0ctrlType) SetGptmode(value RegisterGptimer0ctrlFieldGptmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer0ctrlFieldGptmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer0ctrlFieldGptmodeMask)
	}
}

type RegisterGptimer0ctrlFieldGptrstEnumType bool

const (
	// RegisterGptimer0ctrlFieldGptrstEnumGptrst_0 No action
	RegisterGptimer0ctrlFieldGptrstEnumGptrst_0 RegisterGptimer0ctrlFieldGptrstEnumType = false

	// RegisterGptimer0ctrlFieldGptrstEnumGptrst_1 Load counter value from GPTLD bits in n_GPTIMER0LD
	RegisterGptimer0ctrlFieldGptrstEnumGptrst_1 RegisterGptimer0ctrlFieldGptrstEnumType = true

	RegisterGptimer0ctrlFieldGptrstShift = 30
	RegisterGptimer0ctrlFieldGptrstMask  = 0x40000000
)

// GetGptrst General Purpose Timer Reset
func (r *RegisterGptimer0ctrlType) GetGptrst() RegisterGptimer0ctrlFieldGptrstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer0ctrlFieldGptrstMask) != 0
}

// SetGptrst General Purpose Timer Reset
func (r *RegisterGptimer0ctrlType) SetGptrst(value RegisterGptimer0ctrlFieldGptrstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer0ctrlFieldGptrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer0ctrlFieldGptrstMask)
	}
}

type RegisterGptimer0ctrlFieldGptrunEnumType bool

const (
	// RegisterGptimer0ctrlFieldGptrunEnumGptrun_0 Stop counting
	RegisterGptimer0ctrlFieldGptrunEnumGptrun_0 RegisterGptimer0ctrlFieldGptrunEnumType = false

	// RegisterGptimer0ctrlFieldGptrunEnumGptrun_1 Run
	RegisterGptimer0ctrlFieldGptrunEnumGptrun_1 RegisterGptimer0ctrlFieldGptrunEnumType = true

	RegisterGptimer0ctrlFieldGptrunShift = 31
	RegisterGptimer0ctrlFieldGptrunMask  = 0x80000000
)

// GetGptrun General Purpose Timer Run GPTCNT bits are not effected when setting or clearing this bit.
func (r *RegisterGptimer0ctrlType) GetGptrun() RegisterGptimer0ctrlFieldGptrunEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer0ctrlFieldGptrunMask) != 0
}

// SetGptrun General Purpose Timer Run GPTCNT bits are not effected when setting or clearing this bit.
func (r *RegisterGptimer0ctrlType) SetGptrun(value RegisterGptimer0ctrlFieldGptrunEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer0ctrlFieldGptrunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer0ctrlFieldGptrunMask)
	}
}

// RegisterGptimer1ldType General Purpose Timer #1 Load
type RegisterGptimer1ldType uint32

func (r *RegisterGptimer1ldType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGptimer1ldType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGptimer1ldType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGptimer1ldType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGptimer1ldType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGptimer1ldFieldGptldShift = 0
	RegisterGptimer1ldFieldGptldMask  = 0xffffff
)

// GetGptld General Purpose Timer Load Value These bit fields are loaded to GPTCNT bits when GPTRST bit is set '1b'
func (r *RegisterGptimer1ldType) GetGptld() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGptimer1ldFieldGptldMask) >> RegisterGptimer1ldFieldGptldShift)
}

// SetGptld General Purpose Timer Load Value These bit fields are loaded to GPTCNT bits when GPTRST bit is set '1b'
func (r *RegisterGptimer1ldType) SetGptld(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGptimer1ldFieldGptldMask)|(uint32(value)<<RegisterGptimer1ldFieldGptldShift))
}

// RegisterGptimer1ctrlType General Purpose Timer #1 Controller
type RegisterGptimer1ctrlType uint32

func (r *RegisterGptimer1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGptimer1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGptimer1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGptimer1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGptimer1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGptimer1ctrlFieldGptcntShift = 0
	RegisterGptimer1ctrlFieldGptcntMask  = 0xffffff
)

// GetGptcnt General Purpose Timer Counter. This field is the count value of the countdown timer.
func (r *RegisterGptimer1ctrlType) GetGptcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGptimer1ctrlFieldGptcntMask) >> RegisterGptimer1ctrlFieldGptcntShift)
}

// SetGptcnt General Purpose Timer Counter. This field is the count value of the countdown timer.
func (r *RegisterGptimer1ctrlType) SetGptcnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGptimer1ctrlFieldGptcntMask)|(uint32(value)<<RegisterGptimer1ctrlFieldGptcntShift))
}

type RegisterGptimer1ctrlFieldGptmodeEnumType bool

const (
	// RegisterGptimer1ctrlFieldGptmodeEnumGptmode_0 One Shot Mode
	RegisterGptimer1ctrlFieldGptmodeEnumGptmode_0 RegisterGptimer1ctrlFieldGptmodeEnumType = false

	// RegisterGptimer1ctrlFieldGptmodeEnumGptmode_1 Repeat Mode
	RegisterGptimer1ctrlFieldGptmodeEnumGptmode_1 RegisterGptimer1ctrlFieldGptmodeEnumType = true

	RegisterGptimer1ctrlFieldGptmodeShift = 24
	RegisterGptimer1ctrlFieldGptmodeMask  = 0x1000000
)

// GetGptmode General Purpose Timer Mode In one shot mode, the timer will count down to zero, generate an interrupt, and stop until the counter is reset by software
func (r *RegisterGptimer1ctrlType) GetGptmode() RegisterGptimer1ctrlFieldGptmodeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer1ctrlFieldGptmodeMask) != 0
}

// SetGptmode General Purpose Timer Mode In one shot mode, the timer will count down to zero, generate an interrupt, and stop until the counter is reset by software
func (r *RegisterGptimer1ctrlType) SetGptmode(value RegisterGptimer1ctrlFieldGptmodeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer1ctrlFieldGptmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer1ctrlFieldGptmodeMask)
	}
}

type RegisterGptimer1ctrlFieldGptrstEnumType bool

const (
	// RegisterGptimer1ctrlFieldGptrstEnumGptrst_0 No action
	RegisterGptimer1ctrlFieldGptrstEnumGptrst_0 RegisterGptimer1ctrlFieldGptrstEnumType = false

	// RegisterGptimer1ctrlFieldGptrstEnumGptrst_1 Load counter value from GPTLD bits in USB_n_GPTIMER0LD
	RegisterGptimer1ctrlFieldGptrstEnumGptrst_1 RegisterGptimer1ctrlFieldGptrstEnumType = true

	RegisterGptimer1ctrlFieldGptrstShift = 30
	RegisterGptimer1ctrlFieldGptrstMask  = 0x40000000
)

// GetGptrst General Purpose Timer Reset
func (r *RegisterGptimer1ctrlType) GetGptrst() RegisterGptimer1ctrlFieldGptrstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer1ctrlFieldGptrstMask) != 0
}

// SetGptrst General Purpose Timer Reset
func (r *RegisterGptimer1ctrlType) SetGptrst(value RegisterGptimer1ctrlFieldGptrstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer1ctrlFieldGptrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer1ctrlFieldGptrstMask)
	}
}

type RegisterGptimer1ctrlFieldGptrunEnumType bool

const (
	// RegisterGptimer1ctrlFieldGptrunEnumGptrun_0 Stop counting
	RegisterGptimer1ctrlFieldGptrunEnumGptrun_0 RegisterGptimer1ctrlFieldGptrunEnumType = false

	// RegisterGptimer1ctrlFieldGptrunEnumGptrun_1 Run
	RegisterGptimer1ctrlFieldGptrunEnumGptrun_1 RegisterGptimer1ctrlFieldGptrunEnumType = true

	RegisterGptimer1ctrlFieldGptrunShift = 31
	RegisterGptimer1ctrlFieldGptrunMask  = 0x80000000
)

// GetGptrun General Purpose Timer Run GPTCNT bits are not effected when setting or clearing this bit.
func (r *RegisterGptimer1ctrlType) GetGptrun() RegisterGptimer1ctrlFieldGptrunEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGptimer1ctrlFieldGptrunMask) != 0
}

// SetGptrun General Purpose Timer Run GPTCNT bits are not effected when setting or clearing this bit.
func (r *RegisterGptimer1ctrlType) SetGptrun(value RegisterGptimer1ctrlFieldGptrunEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGptimer1ctrlFieldGptrunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGptimer1ctrlFieldGptrunMask)
	}
}

// RegisterSbuscfgType System Bus Config
type RegisterSbuscfgType uint32

func (r *RegisterSbuscfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbuscfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbuscfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbuscfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbuscfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSbuscfgFieldAhbbrstEnumType uint8

const (
	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_0 Incremental burst of unspecified length only
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_0 RegisterSbuscfgFieldAhbbrstEnumType = 0x0

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_1 INCR4 burst, then single transfer
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_1 RegisterSbuscfgFieldAhbbrstEnumType = 0x1

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_2 INCR8 burst, INCR4 burst, then single transfer
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_2 RegisterSbuscfgFieldAhbbrstEnumType = 0x2

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_3 INCR16 burst, INCR8 burst, INCR4 burst, then single transfer
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_3 RegisterSbuscfgFieldAhbbrstEnumType = 0x3

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_5 INCR4 burst, then incremental burst of unspecified length
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_5 RegisterSbuscfgFieldAhbbrstEnumType = 0x5

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_6 INCR8 burst, INCR4 burst, then incremental burst of unspecified length
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_6 RegisterSbuscfgFieldAhbbrstEnumType = 0x6

	// RegisterSbuscfgFieldAhbbrstEnumAhbbrst_7 INCR16 burst, INCR8 burst, INCR4 burst, then incremental burst of unspecified length
	RegisterSbuscfgFieldAhbbrstEnumAhbbrst_7 RegisterSbuscfgFieldAhbbrstEnumType = 0x7

	RegisterSbuscfgFieldAhbbrstShift = 0
	RegisterSbuscfgFieldAhbbrstMask  = 0x7
)

// GetAhbbrst AHB master interface Burst configuration These bits control AHB master transfer type sequence (or priority)
func (r *RegisterSbuscfgType) GetAhbbrst() RegisterSbuscfgFieldAhbbrstEnumType {
	return RegisterSbuscfgFieldAhbbrstEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSbuscfgFieldAhbbrstMask) >> RegisterSbuscfgFieldAhbbrstShift)
}

// SetAhbbrst AHB master interface Burst configuration These bits control AHB master transfer type sequence (or priority)
func (r *RegisterSbuscfgType) SetAhbbrst(value RegisterSbuscfgFieldAhbbrstEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSbuscfgFieldAhbbrstMask)|(uint32(value)<<RegisterSbuscfgFieldAhbbrstShift))
}

// RegisterCaplengthType Capability Registers Length
type RegisterCaplengthType uint8

func (r *RegisterCaplengthType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCaplengthType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCaplengthType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCaplengthType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCaplengthType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCaplengthFieldCaplengthShift = 0
	RegisterCaplengthFieldCaplengthMask  = 0xff
)

// GetCaplength These bits are used as an offset to add to register base to find the beginning of the Operational Register
func (r *RegisterCaplengthType) GetCaplength() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCaplengthFieldCaplengthMask) >> RegisterCaplengthFieldCaplengthShift)
}

// RegisterHciversionType Host Controller Interface Version
type RegisterHciversionType uint16

func (r *RegisterHciversionType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterHciversionType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterHciversionType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterHciversionType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterHciversionType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterHciversionFieldHciversionShift = 0
	RegisterHciversionFieldHciversionMask  = 0xffff
)

// GetHciversion Host Controller Interface Version Number Default value is '10h', which means EHCI rev1.0.
func (r *RegisterHciversionType) GetHciversion() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterHciversionFieldHciversionMask) >> RegisterHciversionFieldHciversionShift)
}

// RegisterHcsparamsType Host Controller Structural Parameters
type RegisterHcsparamsType uint32

func (r *RegisterHcsparamsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcsparamsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcsparamsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcsparamsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcsparamsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcsparamsFieldNportsShift = 0
	RegisterHcsparamsFieldNportsMask  = 0xf
)

// GetNports Number of downstream ports
func (r *RegisterHcsparamsType) GetNports() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldNportsMask) >> RegisterHcsparamsFieldNportsShift)
}

const (
	RegisterHcsparamsFieldPpcShift = 4
	RegisterHcsparamsFieldPpcMask  = 0x10
)

// GetPpc Port Power Control This field indicates whether the host controller implementation includes port power control
func (r *RegisterHcsparamsType) GetPpc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldPpcMask) != 0
}

const (
	RegisterHcsparamsFieldNpccShift = 8
	RegisterHcsparamsFieldNpccMask  = 0xf00
)

// GetNpcc Number of Ports per Companion Controller This field indicates the number of ports supported per internal Companion Controller
func (r *RegisterHcsparamsType) GetNpcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldNpccMask) >> RegisterHcsparamsFieldNpccShift)
}

type RegisterHcsparamsFieldN_ccEnumType uint8

const (
	// RegisterHcsparamsFieldNccEnumN_cc_0 There is no internal Companion Controller and port-ownership hand-off is not supported.
	RegisterHcsparamsFieldNccEnumN_cc_0 RegisterHcsparamsFieldN_ccEnumType = 0x0

	// RegisterHcsparamsFieldNccEnumN_cc_1 There are internal companion controller(s) and port-ownership hand-offs is supported.
	RegisterHcsparamsFieldNccEnumN_cc_1 RegisterHcsparamsFieldN_ccEnumType = 0x1

	RegisterHcsparamsFieldNccShift = 12
	RegisterHcsparamsFieldNccMask  = 0xf000
)

// GetNcc Number of Companion Controller (N_CC)
func (r *RegisterHcsparamsType) GetNcc() RegisterHcsparamsFieldN_ccEnumType {
	return RegisterHcsparamsFieldN_ccEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldNccMask) >> RegisterHcsparamsFieldNccShift)
}

const (
	RegisterHcsparamsFieldPiShift = 16
	RegisterHcsparamsFieldPiMask  = 0x10000
)

// GetPi Port Indicators (P INDICATOR) This bit indicates whether the ports support port indicator control
func (r *RegisterHcsparamsType) GetPi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldPiMask) != 0
}

const (
	RegisterHcsparamsFieldNpttShift = 20
	RegisterHcsparamsFieldNpttMask  = 0xf00000
)

// GetNptt Number of Ports per Transaction Translator (N_PTT)
func (r *RegisterHcsparamsType) GetNptt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldNpttMask) >> RegisterHcsparamsFieldNpttShift)
}

const (
	RegisterHcsparamsFieldNttShift = 24
	RegisterHcsparamsFieldNttMask  = 0xf000000
)

// GetNtt Number of Transaction Translators (N_TT)
func (r *RegisterHcsparamsType) GetNtt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcsparamsFieldNttMask) >> RegisterHcsparamsFieldNttShift)
}

// RegisterHccparamsType Host Controller Capability Parameters
type RegisterHccparamsType uint32

func (r *RegisterHccparamsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHccparamsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHccparamsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHccparamsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHccparamsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHccparamsFieldAdcShift = 0
	RegisterHccparamsFieldAdcMask  = 0x1
)

// GetAdc 64-bit Addressing Capability This bit is set '0b' in all controller core, no 64-bit addressing capability is supported
func (r *RegisterHccparamsType) GetAdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHccparamsFieldAdcMask) != 0
}

const (
	RegisterHccparamsFieldPflShift = 1
	RegisterHccparamsFieldPflMask  = 0x2
)

// GetPfl Programmable Frame List Flag If this bit is set to zero, then the system software must use a frame list length of 1024 elements with this host controller
func (r *RegisterHccparamsType) GetPfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHccparamsFieldPflMask) != 0
}

const (
	RegisterHccparamsFieldAspShift = 2
	RegisterHccparamsFieldAspMask  = 0x4
)

// GetAsp Asynchronous Schedule Park Capability If this bit is set to a one, then the host controller supports the park feature for high-speed queue heads in the Asynchronous Schedule
func (r *RegisterHccparamsType) GetAsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHccparamsFieldAspMask) != 0
}

const (
	RegisterHccparamsFieldIstShift = 4
	RegisterHccparamsFieldIstMask  = 0xf0
)

// GetIst Isochronous Scheduling Threshold
func (r *RegisterHccparamsType) GetIst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHccparamsFieldIstMask) >> RegisterHccparamsFieldIstShift)
}

const (
	RegisterHccparamsFieldEecpShift = 8
	RegisterHccparamsFieldEecpMask  = 0xff00
)

// GetEecp EHCI Extended Capabilities Pointer
func (r *RegisterHccparamsType) GetEecp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHccparamsFieldEecpMask) >> RegisterHccparamsFieldEecpShift)
}

// RegisterDciversionType Device Controller Interface Version
type RegisterDciversionType uint16

func (r *RegisterDciversionType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDciversionType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDciversionType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDciversionType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDciversionType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterDciversionFieldDciversionShift = 0
	RegisterDciversionFieldDciversionMask  = 0xffff
)

// GetDciversion Device Controller Interface Version Number Default value is '01h', which means rev0.1.
func (r *RegisterDciversionType) GetDciversion() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterDciversionFieldDciversionMask) >> RegisterDciversionFieldDciversionShift)
}

// RegisterDccparamsType Device Controller Capability Parameters
type RegisterDccparamsType uint32

func (r *RegisterDccparamsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDccparamsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDccparamsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDccparamsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDccparamsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDccparamsFieldDenShift = 0
	RegisterDccparamsFieldDenMask  = 0x1f
)

// GetDen Device Endpoint Number This field indicates the number of endpoints built into the device controller
func (r *RegisterDccparamsType) GetDen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDccparamsFieldDenMask) >> RegisterDccparamsFieldDenShift)
}

const (
	RegisterDccparamsFieldDcShift = 7
	RegisterDccparamsFieldDcMask  = 0x80
)

// GetDc Device Capable When this bit is 1, this controller is capable of operating as a USB 2.0 device.
func (r *RegisterDccparamsType) GetDc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDccparamsFieldDcMask) != 0
}

const (
	RegisterDccparamsFieldHcShift = 8
	RegisterDccparamsFieldHcMask  = 0x100
)

// GetHc Host Capable When this bit is 1, this controller is capable of operating as an EHCI compatible USB 2
func (r *RegisterDccparamsType) GetHc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDccparamsFieldHcMask) != 0
}

// RegisterUsbcmdType USB Command Register
type RegisterUsbcmdType uint32

func (r *RegisterUsbcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbcmdFieldRsShift = 0
	RegisterUsbcmdFieldRsMask  = 0x1
)

// GetRs Run/Stop (RS) - Read/Write
func (r *RegisterUsbcmdType) GetRs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldRsMask) != 0
}

// SetRs Run/Stop (RS) - Read/Write
func (r *RegisterUsbcmdType) SetRs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldRsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldRsMask)
	}
}

const (
	RegisterUsbcmdFieldRstShift = 1
	RegisterUsbcmdFieldRstMask  = 0x2
)

// GetRst Controller Reset (RESET) - Read/Write
func (r *RegisterUsbcmdType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldRstMask) != 0
}

// SetRst Controller Reset (RESET) - Read/Write
func (r *RegisterUsbcmdType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldRstMask)
	}
}

const (
	RegisterUsbcmdFieldFs1Shift = 2
	RegisterUsbcmdFieldFs1Mask  = 0xc
)

// GetFs1 See description at bit 15
func (r *RegisterUsbcmdType) GetFs1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldFs1Mask) >> RegisterUsbcmdFieldFs1Shift)
}

// SetFs1 See description at bit 15
func (r *RegisterUsbcmdType) SetFs1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldFs1Mask)|(uint32(value)<<RegisterUsbcmdFieldFs1Shift))
}

type RegisterUsbcmdFieldPseEnumType bool

const (
	// RegisterUsbcmdFieldPseEnumPse_0 Do not process the Periodic Schedule
	RegisterUsbcmdFieldPseEnumPse_0 RegisterUsbcmdFieldPseEnumType = false

	// RegisterUsbcmdFieldPseEnumPse_1 Use the PERIODICLISTBASE register to access the Periodic Schedule.
	RegisterUsbcmdFieldPseEnumPse_1 RegisterUsbcmdFieldPseEnumType = true

	RegisterUsbcmdFieldPseShift = 4
	RegisterUsbcmdFieldPseMask  = 0x10
)

// GetPse Periodic Schedule Enable- Read/Write
func (r *RegisterUsbcmdType) GetPse() RegisterUsbcmdFieldPseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldPseMask) != 0
}

// SetPse Periodic Schedule Enable- Read/Write
func (r *RegisterUsbcmdType) SetPse(value RegisterUsbcmdFieldPseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldPseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldPseMask)
	}
}

type RegisterUsbcmdFieldAseEnumType bool

const (
	// RegisterUsbcmdFieldAseEnumAse_0 Do not process the Asynchronous Schedule.
	RegisterUsbcmdFieldAseEnumAse_0 RegisterUsbcmdFieldAseEnumType = false

	// RegisterUsbcmdFieldAseEnumAse_1 Use the ASYNCLISTADDR register to access the Asynchronous Schedule.
	RegisterUsbcmdFieldAseEnumAse_1 RegisterUsbcmdFieldAseEnumType = true

	RegisterUsbcmdFieldAseShift = 5
	RegisterUsbcmdFieldAseMask  = 0x20
)

// GetAse Asynchronous Schedule Enable - Read/Write
func (r *RegisterUsbcmdType) GetAse() RegisterUsbcmdFieldAseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldAseMask) != 0
}

// SetAse Asynchronous Schedule Enable - Read/Write
func (r *RegisterUsbcmdType) SetAse(value RegisterUsbcmdFieldAseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldAseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldAseMask)
	}
}

const (
	RegisterUsbcmdFieldIaaShift = 6
	RegisterUsbcmdFieldIaaMask  = 0x40
)

// GetIaa Interrupt on Async Advance Doorbell - Read/Write
func (r *RegisterUsbcmdType) GetIaa() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldIaaMask) != 0
}

// SetIaa Interrupt on Async Advance Doorbell - Read/Write
func (r *RegisterUsbcmdType) SetIaa(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldIaaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldIaaMask)
	}
}

const (
	RegisterUsbcmdFieldAspShift = 8
	RegisterUsbcmdFieldAspMask  = 0x300
)

// GetAsp Asynchronous Schedule Park Mode Count - Read/Write
func (r *RegisterUsbcmdType) GetAsp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldAspMask) >> RegisterUsbcmdFieldAspShift)
}

// SetAsp Asynchronous Schedule Park Mode Count - Read/Write
func (r *RegisterUsbcmdType) SetAsp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldAspMask)|(uint32(value)<<RegisterUsbcmdFieldAspShift))
}

const (
	RegisterUsbcmdFieldAspeShift = 11
	RegisterUsbcmdFieldAspeMask  = 0x800
)

// GetAspe Asynchronous Schedule Park Mode Enable - Read/Write
func (r *RegisterUsbcmdType) GetAspe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldAspeMask) != 0
}

// SetAspe Asynchronous Schedule Park Mode Enable - Read/Write
func (r *RegisterUsbcmdType) SetAspe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldAspeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldAspeMask)
	}
}

const (
	RegisterUsbcmdFieldAtdtwShift = 12
	RegisterUsbcmdFieldAtdtwMask  = 0x1000
)

// GetAtdtw Add dTD TripWire - Read/Write
func (r *RegisterUsbcmdType) GetAtdtw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldAtdtwMask) != 0
}

// SetAtdtw Add dTD TripWire - Read/Write
func (r *RegisterUsbcmdType) SetAtdtw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldAtdtwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldAtdtwMask)
	}
}

const (
	RegisterUsbcmdFieldSutwShift = 13
	RegisterUsbcmdFieldSutwMask  = 0x2000
)

// GetSutw Setup TripWire - Read/Write
func (r *RegisterUsbcmdType) GetSutw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldSutwMask) != 0
}

// SetSutw Setup TripWire - Read/Write
func (r *RegisterUsbcmdType) SetSutw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldSutwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldSutwMask)
	}
}

type RegisterUsbcmdFieldFs_2EnumType bool

const (
	// RegisterUsbcmdFieldFs2EnumFs_2_0 1024 elements (4096 bytes) Default value
	RegisterUsbcmdFieldFs2EnumFs_2_0 RegisterUsbcmdFieldFs_2EnumType = false

	// RegisterUsbcmdFieldFs2EnumFs_2_1 512 elements (2048 bytes)
	RegisterUsbcmdFieldFs2EnumFs_2_1 RegisterUsbcmdFieldFs_2EnumType = true

	RegisterUsbcmdFieldFs2Shift = 15
	RegisterUsbcmdFieldFs2Mask  = 0x8000
)

// GetFs2 See also bits 3-2 Frame List Size - (Read/Write or Read Only)
func (r *RegisterUsbcmdType) GetFs2() RegisterUsbcmdFieldFs_2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldFs2Mask) != 0
}

// SetFs2 See also bits 3-2 Frame List Size - (Read/Write or Read Only)
func (r *RegisterUsbcmdType) SetFs2(value RegisterUsbcmdFieldFs_2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbcmdFieldFs2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldFs2Mask)
	}
}

type RegisterUsbcmdFieldItcEnumType uint8

const (
	// RegisterUsbcmdFieldItcEnumItc_0 Immediate (no threshold)
	RegisterUsbcmdFieldItcEnumItc_0 RegisterUsbcmdFieldItcEnumType = 0x0

	// RegisterUsbcmdFieldItcEnumItc_1 1 micro-frame
	RegisterUsbcmdFieldItcEnumItc_1 RegisterUsbcmdFieldItcEnumType = 0x1

	// RegisterUsbcmdFieldItcEnumItc_2 2 micro-frames
	RegisterUsbcmdFieldItcEnumItc_2 RegisterUsbcmdFieldItcEnumType = 0x2

	// RegisterUsbcmdFieldItcEnumItc_4 4 micro-frames
	RegisterUsbcmdFieldItcEnumItc_4 RegisterUsbcmdFieldItcEnumType = 0x4

	// RegisterUsbcmdFieldItcEnumItc_8 8 micro-frames
	RegisterUsbcmdFieldItcEnumItc_8 RegisterUsbcmdFieldItcEnumType = 0x8

	// RegisterUsbcmdFieldItcEnumItc_16 16 micro-frames
	RegisterUsbcmdFieldItcEnumItc_16 RegisterUsbcmdFieldItcEnumType = 0x10

	// RegisterUsbcmdFieldItcEnumItc_32 32 micro-frames
	RegisterUsbcmdFieldItcEnumItc_32 RegisterUsbcmdFieldItcEnumType = 0x20

	// RegisterUsbcmdFieldItcEnumItc_64 64 micro-frames
	RegisterUsbcmdFieldItcEnumItc_64 RegisterUsbcmdFieldItcEnumType = 0x40

	RegisterUsbcmdFieldItcShift = 16
	RegisterUsbcmdFieldItcMask  = 0xff0000
)

// GetItc Interrupt Threshold Control -Read/Write
func (r *RegisterUsbcmdType) GetItc() RegisterUsbcmdFieldItcEnumType {
	return RegisterUsbcmdFieldItcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsbcmdFieldItcMask) >> RegisterUsbcmdFieldItcShift)
}

// SetItc Interrupt Threshold Control -Read/Write
func (r *RegisterUsbcmdType) SetItc(value RegisterUsbcmdFieldItcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbcmdFieldItcMask)|(uint32(value)<<RegisterUsbcmdFieldItcShift))
}

// RegisterUsbstsType USB Status Register
type RegisterUsbstsType uint32

func (r *RegisterUsbstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbstsFieldUiShift = 0
	RegisterUsbstsFieldUiMask  = 0x1
)

// GetUi USB Interrupt (USBINT) - R/WC
func (r *RegisterUsbstsType) GetUi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldUiMask) != 0
}

// SetUi USB Interrupt (USBINT) - R/WC
func (r *RegisterUsbstsType) SetUi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldUiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldUiMask)
	}
}

const (
	RegisterUsbstsFieldUeiShift = 1
	RegisterUsbstsFieldUeiMask  = 0x2
)

// GetUei USB Error Interrupt (USBERRINT) - R/WC
func (r *RegisterUsbstsType) GetUei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldUeiMask) != 0
}

// SetUei USB Error Interrupt (USBERRINT) - R/WC
func (r *RegisterUsbstsType) SetUei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldUeiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldUeiMask)
	}
}

const (
	RegisterUsbstsFieldPciShift = 2
	RegisterUsbstsFieldPciMask  = 0x4
)

// GetPci Port Change Detect - R/WC
func (r *RegisterUsbstsType) GetPci() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldPciMask) != 0
}

// SetPci Port Change Detect - R/WC
func (r *RegisterUsbstsType) SetPci(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldPciMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldPciMask)
	}
}

const (
	RegisterUsbstsFieldFriShift = 3
	RegisterUsbstsFieldFriMask  = 0x8
)

// GetFri Frame List Rollover - R/WC
func (r *RegisterUsbstsType) GetFri() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldFriMask) != 0
}

// SetFri Frame List Rollover - R/WC
func (r *RegisterUsbstsType) SetFri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldFriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldFriMask)
	}
}

const (
	RegisterUsbstsFieldSeiShift = 4
	RegisterUsbstsFieldSeiMask  = 0x10
)

// GetSei System Error- R/WC
func (r *RegisterUsbstsType) GetSei() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldSeiMask) != 0
}

// SetSei System Error- R/WC
func (r *RegisterUsbstsType) SetSei(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldSeiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldSeiMask)
	}
}

const (
	RegisterUsbstsFieldAaiShift = 5
	RegisterUsbstsFieldAaiMask  = 0x20
)

// GetAai Interrupt on Async Advance - R/WC
func (r *RegisterUsbstsType) GetAai() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldAaiMask) != 0
}

// SetAai Interrupt on Async Advance - R/WC
func (r *RegisterUsbstsType) SetAai(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldAaiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldAaiMask)
	}
}

const (
	RegisterUsbstsFieldUriShift = 6
	RegisterUsbstsFieldUriMask  = 0x40
)

// GetUri USB Reset Received - R/WC
func (r *RegisterUsbstsType) GetUri() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldUriMask) != 0
}

// SetUri USB Reset Received - R/WC
func (r *RegisterUsbstsType) SetUri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldUriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldUriMask)
	}
}

const (
	RegisterUsbstsFieldSriShift = 7
	RegisterUsbstsFieldSriMask  = 0x80
)

// GetSri SOF Received - R/WC
func (r *RegisterUsbstsType) GetSri() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldSriMask) != 0
}

// SetSri SOF Received - R/WC
func (r *RegisterUsbstsType) SetSri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldSriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldSriMask)
	}
}

const (
	RegisterUsbstsFieldSliShift = 8
	RegisterUsbstsFieldSliMask  = 0x100
)

// GetSli DCSuspend - R/WC
func (r *RegisterUsbstsType) GetSli() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldSliMask) != 0
}

// SetSli DCSuspend - R/WC
func (r *RegisterUsbstsType) SetSli(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldSliMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldSliMask)
	}
}

const (
	RegisterUsbstsFieldUlpiiShift = 10
	RegisterUsbstsFieldUlpiiMask  = 0x400
)

// GetUlpii ULPI Interrupt - R/WC
func (r *RegisterUsbstsType) GetUlpii() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldUlpiiMask) != 0
}

// SetUlpii ULPI Interrupt - R/WC
func (r *RegisterUsbstsType) SetUlpii(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldUlpiiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldUlpiiMask)
	}
}

const (
	RegisterUsbstsFieldHchShift = 12
	RegisterUsbstsFieldHchMask  = 0x1000
)

// GetHch HCHaIted - Read Only
func (r *RegisterUsbstsType) GetHch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldHchMask) != 0
}

// SetHch HCHaIted - Read Only
func (r *RegisterUsbstsType) SetHch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldHchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldHchMask)
	}
}

const (
	RegisterUsbstsFieldRclShift = 13
	RegisterUsbstsFieldRclMask  = 0x2000
)

// GetRcl Reclamation - Read Only
func (r *RegisterUsbstsType) GetRcl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldRclMask) != 0
}

// SetRcl Reclamation - Read Only
func (r *RegisterUsbstsType) SetRcl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldRclMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldRclMask)
	}
}

const (
	RegisterUsbstsFieldPsShift = 14
	RegisterUsbstsFieldPsMask  = 0x4000
)

// GetPs Periodic Schedule Status - Read Only
func (r *RegisterUsbstsType) GetPs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldPsMask) != 0
}

// SetPs Periodic Schedule Status - Read Only
func (r *RegisterUsbstsType) SetPs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldPsMask)
	}
}

const (
	RegisterUsbstsFieldAsShift = 15
	RegisterUsbstsFieldAsMask  = 0x8000
)

// GetAs Asynchronous Schedule Status - Read Only
func (r *RegisterUsbstsType) GetAs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldAsMask) != 0
}

// SetAs Asynchronous Schedule Status - Read Only
func (r *RegisterUsbstsType) SetAs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldAsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldAsMask)
	}
}

const (
	RegisterUsbstsFieldNakiShift = 16
	RegisterUsbstsFieldNakiMask  = 0x10000
)

// GetNaki NAK Interrupt Bit--RO
func (r *RegisterUsbstsType) GetNaki() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldNakiMask) != 0
}

const (
	RegisterUsbstsFieldTi0Shift = 24
	RegisterUsbstsFieldTi0Mask  = 0x1000000
)

// GetTi0 General Purpose Timer Interrupt 0(GPTINT0)--R/WC
func (r *RegisterUsbstsType) GetTi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldTi0Mask) != 0
}

// SetTi0 General Purpose Timer Interrupt 0(GPTINT0)--R/WC
func (r *RegisterUsbstsType) SetTi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldTi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldTi0Mask)
	}
}

const (
	RegisterUsbstsFieldTi1Shift = 25
	RegisterUsbstsFieldTi1Mask  = 0x2000000
)

// GetTi1 General Purpose Timer Interrupt 1(GPTINT1)--R/WC
func (r *RegisterUsbstsType) GetTi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbstsFieldTi1Mask) != 0
}

// SetTi1 General Purpose Timer Interrupt 1(GPTINT1)--R/WC
func (r *RegisterUsbstsType) SetTi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbstsFieldTi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbstsFieldTi1Mask)
	}
}

// RegisterUsbintrType Interrupt Enable Register
type RegisterUsbintrType uint32

func (r *RegisterUsbintrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbintrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbintrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbintrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbintrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbintrFieldUeShift = 0
	RegisterUsbintrFieldUeMask  = 0x1
)

// GetUe USB Interrupt Enable When this bit is one and the UI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetUe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUeMask) != 0
}

// SetUe USB Interrupt Enable When this bit is one and the UI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetUe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUeMask)
	}
}

const (
	RegisterUsbintrFieldUeeShift = 1
	RegisterUsbintrFieldUeeMask  = 0x2
)

// GetUee USB Error Interrupt Enable When this bit is one and the UEI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetUee() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUeeMask) != 0
}

// SetUee USB Error Interrupt Enable When this bit is one and the UEI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetUee(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUeeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUeeMask)
	}
}

const (
	RegisterUsbintrFieldPceShift = 2
	RegisterUsbintrFieldPceMask  = 0x4
)

// GetPce Port Change Detect Interrupt Enable When this bit is one and the PCI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetPce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldPceMask) != 0
}

// SetPce Port Change Detect Interrupt Enable When this bit is one and the PCI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetPce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldPceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldPceMask)
	}
}

const (
	RegisterUsbintrFieldFreShift = 3
	RegisterUsbintrFieldFreMask  = 0x8
)

// GetFre Frame List Rollover Interrupt Enable When this bit is one and the FRI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetFre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldFreMask) != 0
}

// SetFre Frame List Rollover Interrupt Enable When this bit is one and the FRI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetFre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldFreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldFreMask)
	}
}

const (
	RegisterUsbintrFieldSeeShift = 4
	RegisterUsbintrFieldSeeMask  = 0x10
)

// GetSee System Error Interrupt Enable When this bit is one and the SEI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetSee() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldSeeMask) != 0
}

// SetSee System Error Interrupt Enable When this bit is one and the SEI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetSee(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldSeeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldSeeMask)
	}
}

const (
	RegisterUsbintrFieldAaeShift = 5
	RegisterUsbintrFieldAaeMask  = 0x20
)

// GetAae Async Advance Interrupt Enable When this bit is one and the AAI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetAae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldAaeMask) != 0
}

// SetAae Async Advance Interrupt Enable When this bit is one and the AAI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetAae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldAaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldAaeMask)
	}
}

const (
	RegisterUsbintrFieldUreShift = 6
	RegisterUsbintrFieldUreMask  = 0x40
)

// GetUre USB Reset Interrupt Enable When this bit is one and the URI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetUre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUreMask) != 0
}

// SetUre USB Reset Interrupt Enable When this bit is one and the URI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetUre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUreMask)
	}
}

const (
	RegisterUsbintrFieldSreShift = 7
	RegisterUsbintrFieldSreMask  = 0x80
)

// GetSre SOF Received Interrupt Enable When this bit is one and the SRI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetSre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldSreMask) != 0
}

// SetSre SOF Received Interrupt Enable When this bit is one and the SRI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetSre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldSreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldSreMask)
	}
}

const (
	RegisterUsbintrFieldSleShift = 8
	RegisterUsbintrFieldSleMask  = 0x100
)

// GetSle Sleep Interrupt Enable When this bit is one and the SLI bit in n_n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetSle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldSleMask) != 0
}

// SetSle Sleep Interrupt Enable When this bit is one and the SLI bit in n_n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetSle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldSleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldSleMask)
	}
}

const (
	RegisterUsbintrFieldUlpieShift = 10
	RegisterUsbintrFieldUlpieMask  = 0x400
)

// GetUlpie ULPI Interrupt Enable When this bit is one and the UPLII bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetUlpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUlpieMask) != 0
}

// SetUlpie ULPI Interrupt Enable When this bit is one and the UPLII bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetUlpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUlpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUlpieMask)
	}
}

const (
	RegisterUsbintrFieldNakeShift = 16
	RegisterUsbintrFieldNakeMask  = 0x10000
)

// GetNake NAK Interrupt Enable When this bit is one and the NAKI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetNake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldNakeMask) != 0
}

// SetNake NAK Interrupt Enable When this bit is one and the NAKI bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetNake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldNakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldNakeMask)
	}
}

const (
	RegisterUsbintrFieldUaieShift = 18
	RegisterUsbintrFieldUaieMask  = 0x40000
)

// GetUaie USB Host Asynchronous Interrupt Enable When this bit is one, and the UAI bit in the n_USBSTS register is one, host controller will issue an interrupt at the next interrupt threshold
func (r *RegisterUsbintrType) GetUaie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUaieMask) != 0
}

// SetUaie USB Host Asynchronous Interrupt Enable When this bit is one, and the UAI bit in the n_USBSTS register is one, host controller will issue an interrupt at the next interrupt threshold
func (r *RegisterUsbintrType) SetUaie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUaieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUaieMask)
	}
}

const (
	RegisterUsbintrFieldUpieShift = 19
	RegisterUsbintrFieldUpieMask  = 0x80000
)

// GetUpie USB Host Periodic Interrupt Enable When this bit is one, and the UPI bit in the n_USBSTS register is one, host controller will issue an interrupt at the next interrupt threshold
func (r *RegisterUsbintrType) GetUpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldUpieMask) != 0
}

// SetUpie USB Host Periodic Interrupt Enable When this bit is one, and the UPI bit in the n_USBSTS register is one, host controller will issue an interrupt at the next interrupt threshold
func (r *RegisterUsbintrType) SetUpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldUpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldUpieMask)
	}
}

const (
	RegisterUsbintrFieldTie0Shift = 24
	RegisterUsbintrFieldTie0Mask  = 0x1000000
)

// GetTie0 General Purpose Timer #0 Interrupt Enable When this bit is one and the TI0 bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetTie0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldTie0Mask) != 0
}

// SetTie0 General Purpose Timer #0 Interrupt Enable When this bit is one and the TI0 bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetTie0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldTie0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldTie0Mask)
	}
}

const (
	RegisterUsbintrFieldTie1Shift = 25
	RegisterUsbintrFieldTie1Mask  = 0x2000000
)

// GetTie1 General Purpose Timer #1 Interrupt Enable When this bit is one and the TI1 bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) GetTie1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrFieldTie1Mask) != 0
}

// SetTie1 General Purpose Timer #1 Interrupt Enable When this bit is one and the TI1 bit in n_USBSTS register is a one the controller will issue an interrupt
func (r *RegisterUsbintrType) SetTie1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbintrFieldTie1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrFieldTie1Mask)
	}
}

// RegisterFrindexType USB Frame Index
type RegisterFrindexType uint32

func (r *RegisterFrindexType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrindexType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrindexType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrindexType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrindexType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFrindexFieldFrindexEnumType uint16

const (
	// RegisterFrindexFieldFrindexEnumFrindex_0 (1024) 12
	RegisterFrindexFieldFrindexEnumFrindex_0 RegisterFrindexFieldFrindexEnumType = 0x0

	// RegisterFrindexFieldFrindexEnumFrindex_1 (512) 11
	RegisterFrindexFieldFrindexEnumFrindex_1 RegisterFrindexFieldFrindexEnumType = 0x1

	// RegisterFrindexFieldFrindexEnumFrindex_2 (256) 10
	RegisterFrindexFieldFrindexEnumFrindex_2 RegisterFrindexFieldFrindexEnumType = 0x2

	// RegisterFrindexFieldFrindexEnumFrindex_3 (128) 9
	RegisterFrindexFieldFrindexEnumFrindex_3 RegisterFrindexFieldFrindexEnumType = 0x3

	// RegisterFrindexFieldFrindexEnumFrindex_4 (64) 8
	RegisterFrindexFieldFrindexEnumFrindex_4 RegisterFrindexFieldFrindexEnumType = 0x4

	// RegisterFrindexFieldFrindexEnumFrindex_5 (32) 7
	RegisterFrindexFieldFrindexEnumFrindex_5 RegisterFrindexFieldFrindexEnumType = 0x5

	// RegisterFrindexFieldFrindexEnumFrindex_6 (16) 6
	RegisterFrindexFieldFrindexEnumFrindex_6 RegisterFrindexFieldFrindexEnumType = 0x6

	// RegisterFrindexFieldFrindexEnumFrindex_7 (8) 5
	RegisterFrindexFieldFrindexEnumFrindex_7 RegisterFrindexFieldFrindexEnumType = 0x7

	RegisterFrindexFieldFrindexShift = 0
	RegisterFrindexFieldFrindexMask  = 0x3fff
)

// GetFrindex Frame Index
func (r *RegisterFrindexType) GetFrindex() RegisterFrindexFieldFrindexEnumType {
	return RegisterFrindexFieldFrindexEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFrindexFieldFrindexMask) >> RegisterFrindexFieldFrindexShift)
}

// SetFrindex Frame Index
func (r *RegisterFrindexType) SetFrindex(value RegisterFrindexFieldFrindexEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFrindexFieldFrindexMask)|(uint32(value)<<RegisterFrindexFieldFrindexShift))
}

// RegisterDeviceaddrType Device Address
type RegisterDeviceaddrType uint32

func (r *RegisterDeviceaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDeviceaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDeviceaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDeviceaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDeviceaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDeviceaddrFieldUsbadraShift = 24
	RegisterDeviceaddrFieldUsbadraMask  = 0x1000000
)

// GetUsbadra Device Address Advance
func (r *RegisterDeviceaddrType) GetUsbadra() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDeviceaddrFieldUsbadraMask) != 0
}

// SetUsbadra Device Address Advance
func (r *RegisterDeviceaddrType) SetUsbadra(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDeviceaddrFieldUsbadraMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDeviceaddrFieldUsbadraMask)
	}
}

const (
	RegisterDeviceaddrFieldUsbadrShift = 25
	RegisterDeviceaddrFieldUsbadrMask  = 0xfe000000
)

// GetUsbadr Device Address. These bits correspond to the USB device address
func (r *RegisterDeviceaddrType) GetUsbadr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDeviceaddrFieldUsbadrMask) >> RegisterDeviceaddrFieldUsbadrShift)
}

// SetUsbadr Device Address. These bits correspond to the USB device address
func (r *RegisterDeviceaddrType) SetUsbadr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDeviceaddrFieldUsbadrMask)|(uint32(value)<<RegisterDeviceaddrFieldUsbadrShift))
}

// RegisterPeriodiclistbaseType Frame List Base Address
type RegisterPeriodiclistbaseType uint32

func (r *RegisterPeriodiclistbaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriodiclistbaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriodiclistbaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriodiclistbaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriodiclistbaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriodiclistbaseFieldBaseadrShift = 12
	RegisterPeriodiclistbaseFieldBaseadrMask  = 0xfffff000
)

// GetBaseadr Base Address (Low)
func (r *RegisterPeriodiclistbaseType) GetBaseadr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPeriodiclistbaseFieldBaseadrMask) >> RegisterPeriodiclistbaseFieldBaseadrShift)
}

// SetBaseadr Base Address (Low)
func (r *RegisterPeriodiclistbaseType) SetBaseadr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeriodiclistbaseFieldBaseadrMask)|(uint32(value)<<RegisterPeriodiclistbaseFieldBaseadrShift))
}

// RegisterAsynclistaddrType Next Asynch. Address
type RegisterAsynclistaddrType uint32

func (r *RegisterAsynclistaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsynclistaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsynclistaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsynclistaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsynclistaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsynclistaddrFieldAsybaseShift = 5
	RegisterAsynclistaddrFieldAsybaseMask  = 0xffffffe0
)

// GetAsybase Link Pointer Low (LPL)
func (r *RegisterAsynclistaddrType) GetAsybase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAsynclistaddrFieldAsybaseMask) >> RegisterAsynclistaddrFieldAsybaseShift)
}

// SetAsybase Link Pointer Low (LPL)
func (r *RegisterAsynclistaddrType) SetAsybase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsynclistaddrFieldAsybaseMask)|(uint32(value)<<RegisterAsynclistaddrFieldAsybaseShift))
}

// RegisterEndptlistaddrType Endpoint List Address
type RegisterEndptlistaddrType uint32

func (r *RegisterEndptlistaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptlistaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptlistaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptlistaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptlistaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptlistaddrFieldEpbaseShift = 11
	RegisterEndptlistaddrFieldEpbaseMask  = 0xfffff800
)

// GetEpbase Endpoint List Pointer(Low)
func (r *RegisterEndptlistaddrType) GetEpbase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEndptlistaddrFieldEpbaseMask) >> RegisterEndptlistaddrFieldEpbaseShift)
}

// SetEpbase Endpoint List Pointer(Low)
func (r *RegisterEndptlistaddrType) SetEpbase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptlistaddrFieldEpbaseMask)|(uint32(value)<<RegisterEndptlistaddrFieldEpbaseShift))
}

// RegisterBurstsizeType Programmable Burst Size
type RegisterBurstsizeType uint32

func (r *RegisterBurstsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBurstsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBurstsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBurstsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBurstsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBurstsizeFieldRxpburstShift = 0
	RegisterBurstsizeFieldRxpburstMask  = 0xff
)

// GetRxpburst Programmable RX Burst Size
func (r *RegisterBurstsizeType) GetRxpburst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBurstsizeFieldRxpburstMask) >> RegisterBurstsizeFieldRxpburstShift)
}

// SetRxpburst Programmable RX Burst Size
func (r *RegisterBurstsizeType) SetRxpburst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBurstsizeFieldRxpburstMask)|(uint32(value)<<RegisterBurstsizeFieldRxpburstShift))
}

const (
	RegisterBurstsizeFieldTxpburstShift = 8
	RegisterBurstsizeFieldTxpburstMask  = 0x1ff00
)

// GetTxpburst Programmable TX Burst Size
func (r *RegisterBurstsizeType) GetTxpburst() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBurstsizeFieldTxpburstMask) >> RegisterBurstsizeFieldTxpburstShift)
}

// SetTxpburst Programmable TX Burst Size
func (r *RegisterBurstsizeType) SetTxpburst(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBurstsizeFieldTxpburstMask)|(uint32(value)<<RegisterBurstsizeFieldTxpburstShift))
}

// RegisterTxfilltuningType TX FIFO Fill Tuning
type RegisterTxfilltuningType uint32

func (r *RegisterTxfilltuningType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxfilltuningType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxfilltuningType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxfilltuningType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxfilltuningType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxfilltuningFieldTxschohShift = 0
	RegisterTxfilltuningFieldTxschohMask  = 0xff
)

// GetTxschoh Scheduler Overhead
func (r *RegisterTxfilltuningType) GetTxschoh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfilltuningFieldTxschohMask) >> RegisterTxfilltuningFieldTxschohShift)
}

// SetTxschoh Scheduler Overhead
func (r *RegisterTxfilltuningType) SetTxschoh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxfilltuningFieldTxschohMask)|(uint32(value)<<RegisterTxfilltuningFieldTxschohShift))
}

const (
	RegisterTxfilltuningFieldTxschhealthShift = 8
	RegisterTxfilltuningFieldTxschhealthMask  = 0x1f00
)

// GetTxschhealth Scheduler Health Counter
func (r *RegisterTxfilltuningType) GetTxschhealth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfilltuningFieldTxschhealthMask) >> RegisterTxfilltuningFieldTxschhealthShift)
}

// SetTxschhealth Scheduler Health Counter
func (r *RegisterTxfilltuningType) SetTxschhealth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxfilltuningFieldTxschhealthMask)|(uint32(value)<<RegisterTxfilltuningFieldTxschhealthShift))
}

const (
	RegisterTxfilltuningFieldTxfifothresShift = 16
	RegisterTxfilltuningFieldTxfifothresMask  = 0x3f0000
)

// GetTxfifothres FIFO Burst Threshold
func (r *RegisterTxfilltuningType) GetTxfifothres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxfilltuningFieldTxfifothresMask) >> RegisterTxfilltuningFieldTxfifothresShift)
}

// SetTxfifothres FIFO Burst Threshold
func (r *RegisterTxfilltuningType) SetTxfifothres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxfilltuningFieldTxfifothresMask)|(uint32(value)<<RegisterTxfilltuningFieldTxfifothresShift))
}

// RegisterEndptnakType Endpoint NAK
type RegisterEndptnakType uint32

func (r *RegisterEndptnakType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptnakType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptnakType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptnakType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptnakType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptnakFieldEprnShift = 0
	RegisterEndptnakFieldEprnMask  = 0xff
)

// GetEprn RX Endpoint NAK - R/WC
func (r *RegisterEndptnakType) GetEprn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptnakFieldEprnMask) >> RegisterEndptnakFieldEprnShift)
}

// SetEprn RX Endpoint NAK - R/WC
func (r *RegisterEndptnakType) SetEprn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptnakFieldEprnMask)|(uint32(value)<<RegisterEndptnakFieldEprnShift))
}

const (
	RegisterEndptnakFieldEptnShift = 16
	RegisterEndptnakFieldEptnMask  = 0xff0000
)

// GetEptn TX Endpoint NAK - R/WC
func (r *RegisterEndptnakType) GetEptn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptnakFieldEptnMask) >> RegisterEndptnakFieldEptnShift)
}

// SetEptn TX Endpoint NAK - R/WC
func (r *RegisterEndptnakType) SetEptn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptnakFieldEptnMask)|(uint32(value)<<RegisterEndptnakFieldEptnShift))
}

// RegisterEndptnakenType Endpoint NAK Enable
type RegisterEndptnakenType uint32

func (r *RegisterEndptnakenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptnakenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptnakenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptnakenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptnakenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptnakenFieldEprneShift = 0
	RegisterEndptnakenFieldEprneMask  = 0xff
)

// GetEprne RX Endpoint NAK Enable - R/W
func (r *RegisterEndptnakenType) GetEprne() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptnakenFieldEprneMask) >> RegisterEndptnakenFieldEprneShift)
}

// SetEprne RX Endpoint NAK Enable - R/W
func (r *RegisterEndptnakenType) SetEprne(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptnakenFieldEprneMask)|(uint32(value)<<RegisterEndptnakenFieldEprneShift))
}

const (
	RegisterEndptnakenFieldEptneShift = 16
	RegisterEndptnakenFieldEptneMask  = 0xff0000
)

// GetEptne TX Endpoint NAK Enable - R/W
func (r *RegisterEndptnakenType) GetEptne() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptnakenFieldEptneMask) >> RegisterEndptnakenFieldEptneShift)
}

// SetEptne TX Endpoint NAK Enable - R/W
func (r *RegisterEndptnakenType) SetEptne(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptnakenFieldEptneMask)|(uint32(value)<<RegisterEndptnakenFieldEptneShift))
}

// RegisterConfigflagType Configure Flag Register
type RegisterConfigflagType uint32

func (r *RegisterConfigflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigflagFieldCfEnumType bool

const (
	// RegisterConfigflagFieldCfEnumCf_0 Port routing control logic default-routes each port to an implementation dependent classic host controller.
	RegisterConfigflagFieldCfEnumCf_0 RegisterConfigflagFieldCfEnumType = false

	// RegisterConfigflagFieldCfEnumCf_1 Port routing control logic default-routes all ports to this host controller.
	RegisterConfigflagFieldCfEnumCf_1 RegisterConfigflagFieldCfEnumType = true

	RegisterConfigflagFieldCfShift = 0
	RegisterConfigflagFieldCfMask  = 0x1
)

// GetCf Configure Flag Host software sets this bit as the last action in its process of configuring the Host Controller
func (r *RegisterConfigflagType) GetCf() RegisterConfigflagFieldCfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigflagFieldCfMask) != 0
}

// RegisterPortsc1Type Port Status & Control
type RegisterPortsc1Type uint32

func (r *RegisterPortsc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPortsc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPortsc1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPortsc1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPortsc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPortsc1FieldCcsShift = 0
	RegisterPortsc1FieldCcsMask  = 0x1
)

// GetCcs Current Connect Status-Read Only
func (r *RegisterPortsc1Type) GetCcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldCcsMask) != 0
}

const (
	RegisterPortsc1FieldCscShift = 1
	RegisterPortsc1FieldCscMask  = 0x2
)

// GetCsc Connect Status Change-R/WC
func (r *RegisterPortsc1Type) GetCsc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldCscMask) != 0
}

// SetCsc Connect Status Change-R/WC
func (r *RegisterPortsc1Type) SetCsc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldCscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldCscMask)
	}
}

const (
	RegisterPortsc1FieldPeShift = 2
	RegisterPortsc1FieldPeMask  = 0x4
)

// GetPe Port Enabled/Disabled-Read/Write
func (r *RegisterPortsc1Type) GetPe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPeMask) != 0
}

// SetPe Port Enabled/Disabled-Read/Write
func (r *RegisterPortsc1Type) SetPe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPeMask)
	}
}

const (
	RegisterPortsc1FieldPecShift = 3
	RegisterPortsc1FieldPecMask  = 0x8
)

// GetPec Port Enable/Disable Change-R/WC
func (r *RegisterPortsc1Type) GetPec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPecMask) != 0
}

// SetPec Port Enable/Disable Change-R/WC
func (r *RegisterPortsc1Type) SetPec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPecMask)
	}
}

type RegisterPortsc1FieldOcaEnumType bool

const (
	// RegisterPortsc1FieldOcaEnumOca_0 This port does not have an over-current condition.
	RegisterPortsc1FieldOcaEnumOca_0 RegisterPortsc1FieldOcaEnumType = false

	// RegisterPortsc1FieldOcaEnumOca_1 This port currently has an over-current condition
	RegisterPortsc1FieldOcaEnumOca_1 RegisterPortsc1FieldOcaEnumType = true

	RegisterPortsc1FieldOcaShift = 4
	RegisterPortsc1FieldOcaMask  = 0x10
)

// GetOca Over-current Active-Read Only
func (r *RegisterPortsc1Type) GetOca() RegisterPortsc1FieldOcaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldOcaMask) != 0
}

const (
	RegisterPortsc1FieldOccShift = 5
	RegisterPortsc1FieldOccMask  = 0x20
)

// GetOcc Over-current Change-R/WC
func (r *RegisterPortsc1Type) GetOcc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldOccMask) != 0
}

// SetOcc Over-current Change-R/WC
func (r *RegisterPortsc1Type) SetOcc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldOccMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldOccMask)
	}
}

const (
	RegisterPortsc1FieldFprShift = 6
	RegisterPortsc1FieldFprMask  = 0x40
)

// GetFpr Force Port Resume -Read/Write
func (r *RegisterPortsc1Type) GetFpr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldFprMask) != 0
}

// SetFpr Force Port Resume -Read/Write
func (r *RegisterPortsc1Type) SetFpr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldFprMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldFprMask)
	}
}

const (
	RegisterPortsc1FieldSuspShift = 7
	RegisterPortsc1FieldSuspMask  = 0x80
)

// GetSusp Suspend - Read/Write or Read Only
func (r *RegisterPortsc1Type) GetSusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldSuspMask) != 0
}

// SetSusp Suspend - Read/Write or Read Only
func (r *RegisterPortsc1Type) SetSusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldSuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldSuspMask)
	}
}

const (
	RegisterPortsc1FieldPrShift = 8
	RegisterPortsc1FieldPrMask  = 0x100
)

// GetPr Port Reset - Read/Write or Read Only
func (r *RegisterPortsc1Type) GetPr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPrMask) != 0
}

// SetPr Port Reset - Read/Write or Read Only
func (r *RegisterPortsc1Type) SetPr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPrMask)
	}
}

const (
	RegisterPortsc1FieldHspShift = 9
	RegisterPortsc1FieldHspMask  = 0x200
)

// GetHsp High-Speed Port - Read Only
func (r *RegisterPortsc1Type) GetHsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldHspMask) != 0
}

type RegisterPortsc1FieldLsEnumType uint8

const (
	// RegisterPortsc1FieldLsEnumLs_0 SE0
	RegisterPortsc1FieldLsEnumLs_0 RegisterPortsc1FieldLsEnumType = 0x0

	// RegisterPortsc1FieldLsEnumLs_1 K-state
	RegisterPortsc1FieldLsEnumLs_1 RegisterPortsc1FieldLsEnumType = 0x1

	// RegisterPortsc1FieldLsEnumLs_2 J-state
	RegisterPortsc1FieldLsEnumLs_2 RegisterPortsc1FieldLsEnumType = 0x2

	// RegisterPortsc1FieldLsEnumLs_3 Undefined
	RegisterPortsc1FieldLsEnumLs_3 RegisterPortsc1FieldLsEnumType = 0x3

	RegisterPortsc1FieldLsShift = 10
	RegisterPortsc1FieldLsMask  = 0xc00
)

// GetLs Line Status-Read Only
func (r *RegisterPortsc1Type) GetLs() RegisterPortsc1FieldLsEnumType {
	return RegisterPortsc1FieldLsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldLsMask) >> RegisterPortsc1FieldLsShift)
}

// SetLs Line Status-Read Only
func (r *RegisterPortsc1Type) SetLs(value RegisterPortsc1FieldLsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldLsMask)|(uint32(value)<<RegisterPortsc1FieldLsShift))
}

const (
	RegisterPortsc1FieldPpShift = 12
	RegisterPortsc1FieldPpMask  = 0x1000
)

// GetPp Port Power (PP)-Read/Write or Read Only
func (r *RegisterPortsc1Type) GetPp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPpMask) != 0
}

// SetPp Port Power (PP)-Read/Write or Read Only
func (r *RegisterPortsc1Type) SetPp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPpMask)
	}
}

const (
	RegisterPortsc1FieldPoShift = 13
	RegisterPortsc1FieldPoMask  = 0x2000
)

// GetPo Port Owner-Read/Write
func (r *RegisterPortsc1Type) GetPo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPoMask) != 0
}

// SetPo Port Owner-Read/Write
func (r *RegisterPortsc1Type) SetPo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPoMask)
	}
}

type RegisterPortsc1FieldPicEnumType uint8

const (
	// RegisterPortsc1FieldPicEnumPic_0 Port indicators are off
	RegisterPortsc1FieldPicEnumPic_0 RegisterPortsc1FieldPicEnumType = 0x0

	// RegisterPortsc1FieldPicEnumPic_1 Amber
	RegisterPortsc1FieldPicEnumPic_1 RegisterPortsc1FieldPicEnumType = 0x1

	// RegisterPortsc1FieldPicEnumPic_2 Green
	RegisterPortsc1FieldPicEnumPic_2 RegisterPortsc1FieldPicEnumType = 0x2

	// RegisterPortsc1FieldPicEnumPic_3 Undefined
	RegisterPortsc1FieldPicEnumPic_3 RegisterPortsc1FieldPicEnumType = 0x3

	RegisterPortsc1FieldPicShift = 14
	RegisterPortsc1FieldPicMask  = 0xc000
)

// GetPic Port Indicator Control - Read/Write
func (r *RegisterPortsc1Type) GetPic() RegisterPortsc1FieldPicEnumType {
	return RegisterPortsc1FieldPicEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPicMask) >> RegisterPortsc1FieldPicShift)
}

// SetPic Port Indicator Control - Read/Write
func (r *RegisterPortsc1Type) SetPic(value RegisterPortsc1FieldPicEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPicMask)|(uint32(value)<<RegisterPortsc1FieldPicShift))
}

type RegisterPortsc1FieldPtcEnumType uint8

const (
	// RegisterPortsc1FieldPtcEnumPtc_0 TEST_MODE_DISABLE
	RegisterPortsc1FieldPtcEnumPtc_0 RegisterPortsc1FieldPtcEnumType = 0x0

	// RegisterPortsc1FieldPtcEnumPtc_1 J_STATE
	RegisterPortsc1FieldPtcEnumPtc_1 RegisterPortsc1FieldPtcEnumType = 0x1

	// RegisterPortsc1FieldPtcEnumPtc_2 K_STATE
	RegisterPortsc1FieldPtcEnumPtc_2 RegisterPortsc1FieldPtcEnumType = 0x2

	// RegisterPortsc1FieldPtcEnumPtc_3 SE0 (host) / NAK (device)
	RegisterPortsc1FieldPtcEnumPtc_3 RegisterPortsc1FieldPtcEnumType = 0x3

	// RegisterPortsc1FieldPtcEnumPtc_4 Packet
	RegisterPortsc1FieldPtcEnumPtc_4 RegisterPortsc1FieldPtcEnumType = 0x4

	// RegisterPortsc1FieldPtcEnumPtc_5 FORCE_ENABLE_HS
	RegisterPortsc1FieldPtcEnumPtc_5 RegisterPortsc1FieldPtcEnumType = 0x5

	// RegisterPortsc1FieldPtcEnumPtc_6 FORCE_ENABLE_FS
	RegisterPortsc1FieldPtcEnumPtc_6 RegisterPortsc1FieldPtcEnumType = 0x6

	// RegisterPortsc1FieldPtcEnumPtc_7 FORCE_ENABLE_LS
	RegisterPortsc1FieldPtcEnumPtc_7 RegisterPortsc1FieldPtcEnumType = 0x7

	RegisterPortsc1FieldPtcShift = 16
	RegisterPortsc1FieldPtcMask  = 0xf0000
)

// GetPtc Port Test Control - Read/Write
func (r *RegisterPortsc1Type) GetPtc() RegisterPortsc1FieldPtcEnumType {
	return RegisterPortsc1FieldPtcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPtcMask) >> RegisterPortsc1FieldPtcShift)
}

// SetPtc Port Test Control - Read/Write
func (r *RegisterPortsc1Type) SetPtc(value RegisterPortsc1FieldPtcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPtcMask)|(uint32(value)<<RegisterPortsc1FieldPtcShift))
}

const (
	RegisterPortsc1FieldWkcnShift = 20
	RegisterPortsc1FieldWkcnMask  = 0x100000
)

// GetWkcn Wake on Connect Enable (WKCNNT_E) - Read/Write
func (r *RegisterPortsc1Type) GetWkcn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldWkcnMask) != 0
}

// SetWkcn Wake on Connect Enable (WKCNNT_E) - Read/Write
func (r *RegisterPortsc1Type) SetWkcn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldWkcnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldWkcnMask)
	}
}

const (
	RegisterPortsc1FieldWkdcShift = 21
	RegisterPortsc1FieldWkdcMask  = 0x200000
)

// GetWkdc Wake on Disconnect Enable (WKDSCNNT_E) - Read/Write
func (r *RegisterPortsc1Type) GetWkdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldWkdcMask) != 0
}

// SetWkdc Wake on Disconnect Enable (WKDSCNNT_E) - Read/Write
func (r *RegisterPortsc1Type) SetWkdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldWkdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldWkdcMask)
	}
}

const (
	RegisterPortsc1FieldWkocShift = 22
	RegisterPortsc1FieldWkocMask  = 0x400000
)

// GetWkoc Wake on Over-current Enable (WKOC_E) - Read/Write
func (r *RegisterPortsc1Type) GetWkoc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldWkocMask) != 0
}

// SetWkoc Wake on Over-current Enable (WKOC_E) - Read/Write
func (r *RegisterPortsc1Type) SetWkoc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldWkocMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldWkocMask)
	}
}

type RegisterPortsc1FieldPhcdEnumType bool

const (
	// RegisterPortsc1FieldPhcdEnumPhcd_0 Enable PHY clock
	RegisterPortsc1FieldPhcdEnumPhcd_0 RegisterPortsc1FieldPhcdEnumType = false

	// RegisterPortsc1FieldPhcdEnumPhcd_1 Disable PHY clock
	RegisterPortsc1FieldPhcdEnumPhcd_1 RegisterPortsc1FieldPhcdEnumType = true

	RegisterPortsc1FieldPhcdShift = 23
	RegisterPortsc1FieldPhcdMask  = 0x800000
)

// GetPhcd PHY Low Power Suspend - Clock Disable (PLPSCD) - Read/Write
func (r *RegisterPortsc1Type) GetPhcd() RegisterPortsc1FieldPhcdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPhcdMask) != 0
}

// SetPhcd PHY Low Power Suspend - Clock Disable (PLPSCD) - Read/Write
func (r *RegisterPortsc1Type) SetPhcd(value RegisterPortsc1FieldPhcdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPhcdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPhcdMask)
	}
}

type RegisterPortsc1FieldPfscEnumType bool

const (
	// RegisterPortsc1FieldPfscEnumPfsc_0 Normal operation
	RegisterPortsc1FieldPfscEnumPfsc_0 RegisterPortsc1FieldPfscEnumType = false

	// RegisterPortsc1FieldPfscEnumPfsc_1 Forced to full speed
	RegisterPortsc1FieldPfscEnumPfsc_1 RegisterPortsc1FieldPfscEnumType = true

	RegisterPortsc1FieldPfscShift = 24
	RegisterPortsc1FieldPfscMask  = 0x1000000
)

// GetPfsc Port Force Full Speed Connect - Read/Write
func (r *RegisterPortsc1Type) GetPfsc() RegisterPortsc1FieldPfscEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPfscMask) != 0
}

// SetPfsc Port Force Full Speed Connect - Read/Write
func (r *RegisterPortsc1Type) SetPfsc(value RegisterPortsc1FieldPfscEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPfscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPfscMask)
	}
}

const (
	RegisterPortsc1FieldPts2Shift = 25
	RegisterPortsc1FieldPts2Mask  = 0x2000000
)

// GetPts2 See description at bits 31-30
func (r *RegisterPortsc1Type) GetPts2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPts2Mask) != 0
}

// SetPts2 See description at bits 31-30
func (r *RegisterPortsc1Type) SetPts2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPts2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPts2Mask)
	}
}

type RegisterPortsc1FieldPspdEnumType uint8

const (
	// RegisterPortsc1FieldPspdEnumPspd_0 Full Speed
	RegisterPortsc1FieldPspdEnumPspd_0 RegisterPortsc1FieldPspdEnumType = 0x0

	// RegisterPortsc1FieldPspdEnumPspd_1 Low Speed
	RegisterPortsc1FieldPspdEnumPspd_1 RegisterPortsc1FieldPspdEnumType = 0x1

	// RegisterPortsc1FieldPspdEnumPspd_2 High Speed
	RegisterPortsc1FieldPspdEnumPspd_2 RegisterPortsc1FieldPspdEnumType = 0x2

	// RegisterPortsc1FieldPspdEnumPspd_3 Undefined
	RegisterPortsc1FieldPspdEnumPspd_3 RegisterPortsc1FieldPspdEnumType = 0x3

	RegisterPortsc1FieldPspdShift = 26
	RegisterPortsc1FieldPspdMask  = 0xc000000
)

// GetPspd Port Speed - Read Only. This register field indicates the speed at which the port is operating.
func (r *RegisterPortsc1Type) GetPspd() RegisterPortsc1FieldPspdEnumType {
	return RegisterPortsc1FieldPspdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPspdMask) >> RegisterPortsc1FieldPspdShift)
}

// SetPspd Port Speed - Read Only. This register field indicates the speed at which the port is operating.
func (r *RegisterPortsc1Type) SetPspd(value RegisterPortsc1FieldPspdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPspdMask)|(uint32(value)<<RegisterPortsc1FieldPspdShift))
}

type RegisterPortsc1FieldPtwEnumType bool

const (
	// RegisterPortsc1FieldPtwEnumPtw_0 Select the 8-bit UTMI interface [60MHz]
	RegisterPortsc1FieldPtwEnumPtw_0 RegisterPortsc1FieldPtwEnumType = false

	// RegisterPortsc1FieldPtwEnumPtw_1 Select the 16-bit UTMI interface [30MHz]
	RegisterPortsc1FieldPtwEnumPtw_1 RegisterPortsc1FieldPtwEnumType = true

	RegisterPortsc1FieldPtwShift = 28
	RegisterPortsc1FieldPtwMask  = 0x10000000
)

// GetPtw Parallel Transceiver Width This bit has no effect if serial interface engine is used
func (r *RegisterPortsc1Type) GetPtw() RegisterPortsc1FieldPtwEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPtwMask) != 0
}

// SetPtw Parallel Transceiver Width This bit has no effect if serial interface engine is used
func (r *RegisterPortsc1Type) SetPtw(value RegisterPortsc1FieldPtwEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldPtwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPtwMask)
	}
}

const (
	RegisterPortsc1FieldStsShift = 29
	RegisterPortsc1FieldStsMask  = 0x20000000
)

// GetSts Serial Transceiver Select 1 Serial Interface Engine is selected 0 Parallel Interface signals is selected Serial Interface Engine can be used in combination with UTMI+/ULPI physical interface to provide FS/LS signaling instead of the parallel interface signals
func (r *RegisterPortsc1Type) GetSts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldStsMask) != 0
}

// SetSts Serial Transceiver Select 1 Serial Interface Engine is selected 0 Parallel Interface signals is selected Serial Interface Engine can be used in combination with UTMI+/ULPI physical interface to provide FS/LS signaling instead of the parallel interface signals
func (r *RegisterPortsc1Type) SetSts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPortsc1FieldStsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldStsMask)
	}
}

const (
	RegisterPortsc1FieldPts1Shift = 30
	RegisterPortsc1FieldPts1Mask  = 0xc0000000
)

// GetPts1 All USB port interface modes are listed in this field description, but not all are supported
func (r *RegisterPortsc1Type) GetPts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPortsc1FieldPts1Mask) >> RegisterPortsc1FieldPts1Shift)
}

// SetPts1 All USB port interface modes are listed in this field description, but not all are supported
func (r *RegisterPortsc1Type) SetPts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPortsc1FieldPts1Mask)|(uint32(value)<<RegisterPortsc1FieldPts1Shift))
}

// RegisterOtgscType On-The-Go Status & control
type RegisterOtgscType uint32

func (r *RegisterOtgscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtgscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtgscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtgscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtgscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtgscFieldVdShift = 0
	RegisterOtgscFieldVdMask  = 0x1
)

// GetVd VBUS_Discharge - Read/Write. Setting this bit causes VBus to discharge through a resistor.
func (r *RegisterOtgscType) GetVd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldVdMask) != 0
}

// SetVd VBUS_Discharge - Read/Write. Setting this bit causes VBus to discharge through a resistor.
func (r *RegisterOtgscType) SetVd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldVdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldVdMask)
	}
}

const (
	RegisterOtgscFieldVcShift = 1
	RegisterOtgscFieldVcMask  = 0x2
)

// GetVc VBUS Charge - Read/Write
func (r *RegisterOtgscType) GetVc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldVcMask) != 0
}

// SetVc VBUS Charge - Read/Write
func (r *RegisterOtgscType) SetVc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldVcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldVcMask)
	}
}

const (
	RegisterOtgscFieldOtShift = 3
	RegisterOtgscFieldOtMask  = 0x8
)

// GetOt OTG Termination - Read/Write
func (r *RegisterOtgscType) GetOt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldOtMask) != 0
}

// SetOt OTG Termination - Read/Write
func (r *RegisterOtgscType) SetOt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldOtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldOtMask)
	}
}

const (
	RegisterOtgscFieldDpShift = 4
	RegisterOtgscFieldDpMask  = 0x10
)

// GetDp Data Pulsing - Read/Write
func (r *RegisterOtgscType) GetDp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldDpMask) != 0
}

// SetDp Data Pulsing - Read/Write
func (r *RegisterOtgscType) SetDp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldDpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldDpMask)
	}
}

const (
	RegisterOtgscFieldIdpuShift = 5
	RegisterOtgscFieldIdpuMask  = 0x20
)

// GetIdpu ID Pullup - Read/Write This bit provide control over the ID pull-up resistor; 0 = off, 1 = on [default]
func (r *RegisterOtgscType) GetIdpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldIdpuMask) != 0
}

// SetIdpu ID Pullup - Read/Write This bit provide control over the ID pull-up resistor; 0 = off, 1 = on [default]
func (r *RegisterOtgscType) SetIdpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldIdpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldIdpuMask)
	}
}

const (
	RegisterOtgscFieldIdShift = 8
	RegisterOtgscFieldIdMask  = 0x100
)

// GetId USB ID - Read Only. 0 = A device, 1 = B device
func (r *RegisterOtgscType) GetId() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldIdMask) != 0
}

const (
	RegisterOtgscFieldAvvShift = 9
	RegisterOtgscFieldAvvMask  = 0x200
)

// GetAvv A VBus Valid - Read Only. Indicates VBus is above the A VBus valid threshold.
func (r *RegisterOtgscType) GetAvv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAvvMask) != 0
}

const (
	RegisterOtgscFieldAsvShift = 10
	RegisterOtgscFieldAsvMask  = 0x400
)

// GetAsv A Session Valid - Read Only. Indicates VBus is above the A session valid threshold.
func (r *RegisterOtgscType) GetAsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAsvMask) != 0
}

const (
	RegisterOtgscFieldBsvShift = 11
	RegisterOtgscFieldBsvMask  = 0x800
)

// GetBsv B Session Valid - Read Only. Indicates VBus is above the B session valid threshold.
func (r *RegisterOtgscType) GetBsv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBsvMask) != 0
}

const (
	RegisterOtgscFieldBseShift = 12
	RegisterOtgscFieldBseMask  = 0x1000
)

// GetBse B Session End - Read Only. Indicates VBus is below the B session end threshold.
func (r *RegisterOtgscType) GetBse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBseMask) != 0
}

const (
	RegisterOtgscFieldTog1msShift = 13
	RegisterOtgscFieldTog1msMask  = 0x2000
)

// GetTog1ms 1 millisecond timer toggle - Read Only. This bit toggles once per millisecond.
func (r *RegisterOtgscType) GetTog1ms() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldTog1msMask) != 0
}

const (
	RegisterOtgscFieldDpsShift = 14
	RegisterOtgscFieldDpsMask  = 0x4000
)

// GetDps Data Bus Pulsing Status - Read Only
func (r *RegisterOtgscType) GetDps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldDpsMask) != 0
}

const (
	RegisterOtgscFieldIdisShift = 16
	RegisterOtgscFieldIdisMask  = 0x10000
)

// GetIdis USB ID Interrupt Status - Read/Write
func (r *RegisterOtgscType) GetIdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldIdisMask) != 0
}

// SetIdis USB ID Interrupt Status - Read/Write
func (r *RegisterOtgscType) SetIdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldIdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldIdisMask)
	}
}

const (
	RegisterOtgscFieldAvvisShift = 17
	RegisterOtgscFieldAvvisMask  = 0x20000
)

// GetAvvis A VBus Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetAvvis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAvvisMask) != 0
}

// SetAvvis A VBus Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetAvvis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldAvvisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldAvvisMask)
	}
}

const (
	RegisterOtgscFieldAsvisShift = 18
	RegisterOtgscFieldAsvisMask  = 0x40000
)

// GetAsvis A Session Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetAsvis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAsvisMask) != 0
}

// SetAsvis A Session Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetAsvis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldAsvisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldAsvisMask)
	}
}

const (
	RegisterOtgscFieldBsvisShift = 19
	RegisterOtgscFieldBsvisMask  = 0x80000
)

// GetBsvis B Session Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetBsvis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBsvisMask) != 0
}

// SetBsvis B Session Valid Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetBsvis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldBsvisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldBsvisMask)
	}
}

const (
	RegisterOtgscFieldBseisShift = 20
	RegisterOtgscFieldBseisMask  = 0x100000
)

// GetBseis B Session End Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetBseis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBseisMask) != 0
}

// SetBseis B Session End Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetBseis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldBseisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldBseisMask)
	}
}

const (
	RegisterOtgscFieldStatus1msShift = 21
	RegisterOtgscFieldStatus1msMask  = 0x200000
)

// GetStatus1ms 1 millisecond timer Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetStatus1ms() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldStatus1msMask) != 0
}

// SetStatus1ms 1 millisecond timer Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetStatus1ms(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldStatus1msMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldStatus1msMask)
	}
}

const (
	RegisterOtgscFieldDpisShift = 22
	RegisterOtgscFieldDpisMask  = 0x400000
)

// GetDpis Data Pulse Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) GetDpis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldDpisMask) != 0
}

// SetDpis Data Pulse Interrupt Status - Read/Write to Clear
func (r *RegisterOtgscType) SetDpis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldDpisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldDpisMask)
	}
}

const (
	RegisterOtgscFieldIdieShift = 24
	RegisterOtgscFieldIdieMask  = 0x1000000
)

// GetIdie USB ID Interrupt Enable - Read/Write. Setting this bit enables the USB ID interrupt.
func (r *RegisterOtgscType) GetIdie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldIdieMask) != 0
}

// SetIdie USB ID Interrupt Enable - Read/Write. Setting this bit enables the USB ID interrupt.
func (r *RegisterOtgscType) SetIdie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldIdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldIdieMask)
	}
}

const (
	RegisterOtgscFieldAvvieShift = 25
	RegisterOtgscFieldAvvieMask  = 0x2000000
)

// GetAvvie A VBus Valid Interrupt Enable - Read/Write. Setting this bit enables the A VBus valid interrupt.
func (r *RegisterOtgscType) GetAvvie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAvvieMask) != 0
}

// SetAvvie A VBus Valid Interrupt Enable - Read/Write. Setting this bit enables the A VBus valid interrupt.
func (r *RegisterOtgscType) SetAvvie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldAvvieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldAvvieMask)
	}
}

const (
	RegisterOtgscFieldAsvieShift = 26
	RegisterOtgscFieldAsvieMask  = 0x4000000
)

// GetAsvie A Session Valid Interrupt Enable - Read/Write
func (r *RegisterOtgscType) GetAsvie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldAsvieMask) != 0
}

// SetAsvie A Session Valid Interrupt Enable - Read/Write
func (r *RegisterOtgscType) SetAsvie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldAsvieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldAsvieMask)
	}
}

const (
	RegisterOtgscFieldBsvieShift = 27
	RegisterOtgscFieldBsvieMask  = 0x8000000
)

// GetBsvie B Session Valid Interrupt Enable - Read/Write
func (r *RegisterOtgscType) GetBsvie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBsvieMask) != 0
}

// SetBsvie B Session Valid Interrupt Enable - Read/Write
func (r *RegisterOtgscType) SetBsvie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldBsvieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldBsvieMask)
	}
}

const (
	RegisterOtgscFieldBseieShift = 28
	RegisterOtgscFieldBseieMask  = 0x10000000
)

// GetBseie B Session End Interrupt Enable - Read/Write. Setting this bit enables the B session end interrupt.
func (r *RegisterOtgscType) GetBseie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldBseieMask) != 0
}

// SetBseie B Session End Interrupt Enable - Read/Write. Setting this bit enables the B session end interrupt.
func (r *RegisterOtgscType) SetBseie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldBseieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldBseieMask)
	}
}

const (
	RegisterOtgscFieldEn1msShift = 29
	RegisterOtgscFieldEn1msMask  = 0x20000000
)

// GetEn1ms 1 millisecond timer Interrupt Enable - Read/Write
func (r *RegisterOtgscType) GetEn1ms() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldEn1msMask) != 0
}

// SetEn1ms 1 millisecond timer Interrupt Enable - Read/Write
func (r *RegisterOtgscType) SetEn1ms(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldEn1msMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldEn1msMask)
	}
}

const (
	RegisterOtgscFieldDpieShift = 30
	RegisterOtgscFieldDpieMask  = 0x40000000
)

// GetDpie Data Pulse Interrupt Enable
func (r *RegisterOtgscType) GetDpie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtgscFieldDpieMask) != 0
}

// SetDpie Data Pulse Interrupt Enable
func (r *RegisterOtgscType) SetDpie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtgscFieldDpieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtgscFieldDpieMask)
	}
}

// RegisterUsbmodeType USB Device Mode
type RegisterUsbmodeType uint32

func (r *RegisterUsbmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsbmodeFieldCmEnumType uint8

const (
	// RegisterUsbmodeFieldCmEnumCm_0 Idle [Default for combination host/device]
	RegisterUsbmodeFieldCmEnumCm_0 RegisterUsbmodeFieldCmEnumType = 0x0

	// RegisterUsbmodeFieldCmEnumCm_2 Device Controller [Default for device only controller]
	RegisterUsbmodeFieldCmEnumCm_2 RegisterUsbmodeFieldCmEnumType = 0x2

	// RegisterUsbmodeFieldCmEnumCm_3 Host Controller [Default for host only controller]
	RegisterUsbmodeFieldCmEnumCm_3 RegisterUsbmodeFieldCmEnumType = 0x3

	RegisterUsbmodeFieldCmShift = 0
	RegisterUsbmodeFieldCmMask  = 0x3
)

// GetCm Controller Mode - R/WO
func (r *RegisterUsbmodeType) GetCm() RegisterUsbmodeFieldCmEnumType {
	return RegisterUsbmodeFieldCmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsbmodeFieldCmMask) >> RegisterUsbmodeFieldCmShift)
}

// SetCm Controller Mode - R/WO
func (r *RegisterUsbmodeType) SetCm(value RegisterUsbmodeFieldCmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbmodeFieldCmMask)|(uint32(value)<<RegisterUsbmodeFieldCmShift))
}

type RegisterUsbmodeFieldEsEnumType bool

const (
	// RegisterUsbmodeFieldEsEnumEs_0 Little Endian [Default]
	RegisterUsbmodeFieldEsEnumEs_0 RegisterUsbmodeFieldEsEnumType = false

	// RegisterUsbmodeFieldEsEnumEs_1 Big Endian
	RegisterUsbmodeFieldEsEnumEs_1 RegisterUsbmodeFieldEsEnumType = true

	RegisterUsbmodeFieldEsShift = 2
	RegisterUsbmodeFieldEsMask  = 0x4
)

// GetEs Endian Select - Read/Write
func (r *RegisterUsbmodeType) GetEs() RegisterUsbmodeFieldEsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmodeFieldEsMask) != 0
}

// SetEs Endian Select - Read/Write
func (r *RegisterUsbmodeType) SetEs(value RegisterUsbmodeFieldEsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmodeFieldEsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmodeFieldEsMask)
	}
}

type RegisterUsbmodeFieldSlomEnumType bool

const (
	// RegisterUsbmodeFieldSlomEnumSlom_0 Setup Lockouts On (default);
	RegisterUsbmodeFieldSlomEnumSlom_0 RegisterUsbmodeFieldSlomEnumType = false

	// RegisterUsbmodeFieldSlomEnumSlom_1 Setup Lockouts Off (DCD requires use of Setup Data Buffer Tripwire in USBCMDUSB Command Register .
	RegisterUsbmodeFieldSlomEnumSlom_1 RegisterUsbmodeFieldSlomEnumType = true

	RegisterUsbmodeFieldSlomShift = 3
	RegisterUsbmodeFieldSlomMask  = 0x8
)

// GetSlom Setup Lockout Mode
func (r *RegisterUsbmodeType) GetSlom() RegisterUsbmodeFieldSlomEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmodeFieldSlomMask) != 0
}

// SetSlom Setup Lockout Mode
func (r *RegisterUsbmodeType) SetSlom(value RegisterUsbmodeFieldSlomEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmodeFieldSlomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmodeFieldSlomMask)
	}
}

const (
	RegisterUsbmodeFieldSdisShift = 4
	RegisterUsbmodeFieldSdisMask  = 0x10
)

// GetSdis Stream Disable Mode
func (r *RegisterUsbmodeType) GetSdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbmodeFieldSdisMask) != 0
}

// SetSdis Stream Disable Mode
func (r *RegisterUsbmodeType) SetSdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbmodeFieldSdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbmodeFieldSdisMask)
	}
}

// RegisterEndptsetupstatType Endpoint Setup Status
type RegisterEndptsetupstatType uint32

func (r *RegisterEndptsetupstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptsetupstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptsetupstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptsetupstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptsetupstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptsetupstatFieldEndptsetupstatShift = 0
	RegisterEndptsetupstatFieldEndptsetupstatMask  = 0xffff
)

// GetEndptsetupstat Setup Endpoint Status
func (r *RegisterEndptsetupstatType) GetEndptsetupstat() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEndptsetupstatFieldEndptsetupstatMask) >> RegisterEndptsetupstatFieldEndptsetupstatShift)
}

// SetEndptsetupstat Setup Endpoint Status
func (r *RegisterEndptsetupstatType) SetEndptsetupstat(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptsetupstatFieldEndptsetupstatMask)|(uint32(value)<<RegisterEndptsetupstatFieldEndptsetupstatShift))
}

// RegisterEndptprimeType Endpoint Prime
type RegisterEndptprimeType uint32

func (r *RegisterEndptprimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptprimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptprimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptprimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptprimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptprimeFieldPerbShift = 0
	RegisterEndptprimeFieldPerbMask  = 0xff
)

// GetPerb Prime Endpoint Receive Buffer - R/WS
func (r *RegisterEndptprimeType) GetPerb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptprimeFieldPerbMask) >> RegisterEndptprimeFieldPerbShift)
}

// SetPerb Prime Endpoint Receive Buffer - R/WS
func (r *RegisterEndptprimeType) SetPerb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptprimeFieldPerbMask)|(uint32(value)<<RegisterEndptprimeFieldPerbShift))
}

const (
	RegisterEndptprimeFieldPetbShift = 16
	RegisterEndptprimeFieldPetbMask  = 0xff0000
)

// GetPetb Prime Endpoint Transmit Buffer - R/WS
func (r *RegisterEndptprimeType) GetPetb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptprimeFieldPetbMask) >> RegisterEndptprimeFieldPetbShift)
}

// SetPetb Prime Endpoint Transmit Buffer - R/WS
func (r *RegisterEndptprimeType) SetPetb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptprimeFieldPetbMask)|(uint32(value)<<RegisterEndptprimeFieldPetbShift))
}

// RegisterEndptflushType Endpoint Flush
type RegisterEndptflushType uint32

func (r *RegisterEndptflushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptflushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptflushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptflushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptflushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptflushFieldFerbShift = 0
	RegisterEndptflushFieldFerbMask  = 0xff
)

// GetFerb Flush Endpoint Receive Buffer - R/WS
func (r *RegisterEndptflushType) GetFerb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptflushFieldFerbMask) >> RegisterEndptflushFieldFerbShift)
}

// SetFerb Flush Endpoint Receive Buffer - R/WS
func (r *RegisterEndptflushType) SetFerb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptflushFieldFerbMask)|(uint32(value)<<RegisterEndptflushFieldFerbShift))
}

const (
	RegisterEndptflushFieldFetbShift = 16
	RegisterEndptflushFieldFetbMask  = 0xff0000
)

// GetFetb Flush Endpoint Transmit Buffer - R/WS
func (r *RegisterEndptflushType) GetFetb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptflushFieldFetbMask) >> RegisterEndptflushFieldFetbShift)
}

// SetFetb Flush Endpoint Transmit Buffer - R/WS
func (r *RegisterEndptflushType) SetFetb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptflushFieldFetbMask)|(uint32(value)<<RegisterEndptflushFieldFetbShift))
}

// RegisterEndptstatType Endpoint Status
type RegisterEndptstatType uint32

func (r *RegisterEndptstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptstatFieldErbrShift = 0
	RegisterEndptstatFieldErbrMask  = 0xff
)

// GetErbr Endpoint Receive Buffer Ready -- Read Only
func (r *RegisterEndptstatType) GetErbr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptstatFieldErbrMask) >> RegisterEndptstatFieldErbrShift)
}

const (
	RegisterEndptstatFieldEtbrShift = 16
	RegisterEndptstatFieldEtbrMask  = 0xff0000
)

// GetEtbr Endpoint Transmit Buffer Ready -- Read Only
func (r *RegisterEndptstatType) GetEtbr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptstatFieldEtbrMask) >> RegisterEndptstatFieldEtbrShift)
}

// RegisterEndptcompleteType Endpoint Complete
type RegisterEndptcompleteType uint32

func (r *RegisterEndptcompleteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptcompleteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptcompleteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptcompleteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptcompleteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptcompleteFieldErceShift = 0
	RegisterEndptcompleteFieldErceMask  = 0xff
)

// GetErce Endpoint Receive Complete Event - RW/C
func (r *RegisterEndptcompleteType) GetErce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptcompleteFieldErceMask) >> RegisterEndptcompleteFieldErceShift)
}

// SetErce Endpoint Receive Complete Event - RW/C
func (r *RegisterEndptcompleteType) SetErce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptcompleteFieldErceMask)|(uint32(value)<<RegisterEndptcompleteFieldErceShift))
}

const (
	RegisterEndptcompleteFieldEtceShift = 16
	RegisterEndptcompleteFieldEtceMask  = 0xff0000
)

// GetEtce Endpoint Transmit Complete Event - R/WC
func (r *RegisterEndptcompleteType) GetEtce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptcompleteFieldEtceMask) >> RegisterEndptcompleteFieldEtceShift)
}

// SetEtce Endpoint Transmit Complete Event - R/WC
func (r *RegisterEndptcompleteType) SetEtce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptcompleteFieldEtceMask)|(uint32(value)<<RegisterEndptcompleteFieldEtceShift))
}

// RegisterEndptctrl0Type Endpoint Control0
type RegisterEndptctrl0Type uint32

func (r *RegisterEndptctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl0FieldRxsShift = 0
	RegisterEndptctrl0FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl0Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl0Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl0FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldRxsMask)
	}
}

const (
	RegisterEndptctrl0FieldRxtShift = 2
	RegisterEndptctrl0FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control Endpoint0 is fixed as a Control End Point.
func (r *RegisterEndptctrl0Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldRxtMask) >> RegisterEndptctrl0FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control Endpoint0 is fixed as a Control End Point.
func (r *RegisterEndptctrl0Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldRxtMask)|(uint32(value)<<RegisterEndptctrl0FieldRxtShift))
}

const (
	RegisterEndptctrl0FieldRxeShift = 7
	RegisterEndptctrl0FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 1 Enabled Endpoint0 is always enabled.
func (r *RegisterEndptctrl0Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 1 Enabled Endpoint0 is always enabled.
func (r *RegisterEndptctrl0Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl0FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldRxeMask)
	}
}

const (
	RegisterEndptctrl0FieldTxsShift = 16
	RegisterEndptctrl0FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK [Default] 1 End Point Stalled Software can write a one to this bit to force the endpoint to return a STALL handshake to the Host
func (r *RegisterEndptctrl0Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK [Default] 1 End Point Stalled Software can write a one to this bit to force the endpoint to return a STALL handshake to the Host
func (r *RegisterEndptctrl0Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl0FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldTxsMask)
	}
}

const (
	RegisterEndptctrl0FieldTxtShift = 18
	RegisterEndptctrl0FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 - Control Endpoint0 is fixed as a Control End Point.
func (r *RegisterEndptctrl0Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldTxtMask) >> RegisterEndptctrl0FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 - Control Endpoint0 is fixed as a Control End Point.
func (r *RegisterEndptctrl0Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldTxtMask)|(uint32(value)<<RegisterEndptctrl0FieldTxtShift))
}

const (
	RegisterEndptctrl0FieldTxeShift = 23
	RegisterEndptctrl0FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 1 Enabled Endpoint0 is always enabled.
func (r *RegisterEndptctrl0Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl0FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 1 Enabled Endpoint0 is always enabled.
func (r *RegisterEndptctrl0Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl0FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl0FieldTxeMask)
	}
}

// RegisterEndptctrl1Type Endpoint Control 1
type RegisterEndptctrl1Type uint32

func (r *RegisterEndptctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl1FieldRxsShift = 0
	RegisterEndptctrl1FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl1Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl1Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxsMask)
	}
}

const (
	RegisterEndptctrl1FieldRxdShift = 1
	RegisterEndptctrl1FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl1Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl1Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxdMask)
	}
}

const (
	RegisterEndptctrl1FieldRxtShift = 2
	RegisterEndptctrl1FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl1Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxtMask) >> RegisterEndptctrl1FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl1Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxtMask)|(uint32(value)<<RegisterEndptctrl1FieldRxtShift))
}

const (
	RegisterEndptctrl1FieldRxiShift = 5
	RegisterEndptctrl1FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl1Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl1Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxiMask)
	}
}

const (
	RegisterEndptctrl1FieldRxrShift = 6
	RegisterEndptctrl1FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl1Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl1Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxrMask)
	}
}

const (
	RegisterEndptctrl1FieldRxeShift = 7
	RegisterEndptctrl1FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl1Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl1Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldRxeMask)
	}
}

const (
	RegisterEndptctrl1FieldTxsShift = 16
	RegisterEndptctrl1FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl1Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl1Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxsMask)
	}
}

const (
	RegisterEndptctrl1FieldTxdShift = 17
	RegisterEndptctrl1FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl1Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl1Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxdMask)
	}
}

const (
	RegisterEndptctrl1FieldTxtShift = 18
	RegisterEndptctrl1FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl1Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxtMask) >> RegisterEndptctrl1FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl1Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxtMask)|(uint32(value)<<RegisterEndptctrl1FieldTxtShift))
}

const (
	RegisterEndptctrl1FieldTxiShift = 21
	RegisterEndptctrl1FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl1Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl1Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxiMask)
	}
}

const (
	RegisterEndptctrl1FieldTxrShift = 22
	RegisterEndptctrl1FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl1Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl1Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxrMask)
	}
}

const (
	RegisterEndptctrl1FieldTxeShift = 23
	RegisterEndptctrl1FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl1Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl1FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl1Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl1FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl1FieldTxeMask)
	}
}

// RegisterEndptctrl2Type Endpoint Control 2
type RegisterEndptctrl2Type uint32

func (r *RegisterEndptctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl2FieldRxsShift = 0
	RegisterEndptctrl2FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl2Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl2Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxsMask)
	}
}

const (
	RegisterEndptctrl2FieldRxdShift = 1
	RegisterEndptctrl2FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl2Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl2Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxdMask)
	}
}

const (
	RegisterEndptctrl2FieldRxtShift = 2
	RegisterEndptctrl2FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl2Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxtMask) >> RegisterEndptctrl2FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl2Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxtMask)|(uint32(value)<<RegisterEndptctrl2FieldRxtShift))
}

const (
	RegisterEndptctrl2FieldRxiShift = 5
	RegisterEndptctrl2FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl2Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl2Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxiMask)
	}
}

const (
	RegisterEndptctrl2FieldRxrShift = 6
	RegisterEndptctrl2FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl2Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl2Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxrMask)
	}
}

const (
	RegisterEndptctrl2FieldRxeShift = 7
	RegisterEndptctrl2FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl2Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl2Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldRxeMask)
	}
}

const (
	RegisterEndptctrl2FieldTxsShift = 16
	RegisterEndptctrl2FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl2Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl2Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxsMask)
	}
}

const (
	RegisterEndptctrl2FieldTxdShift = 17
	RegisterEndptctrl2FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl2Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl2Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxdMask)
	}
}

const (
	RegisterEndptctrl2FieldTxtShift = 18
	RegisterEndptctrl2FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl2Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxtMask) >> RegisterEndptctrl2FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl2Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxtMask)|(uint32(value)<<RegisterEndptctrl2FieldTxtShift))
}

const (
	RegisterEndptctrl2FieldTxiShift = 21
	RegisterEndptctrl2FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl2Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl2Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxiMask)
	}
}

const (
	RegisterEndptctrl2FieldTxrShift = 22
	RegisterEndptctrl2FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl2Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl2Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxrMask)
	}
}

const (
	RegisterEndptctrl2FieldTxeShift = 23
	RegisterEndptctrl2FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl2Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl2FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl2Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl2FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl2FieldTxeMask)
	}
}

// RegisterEndptctrl3Type Endpoint Control 3
type RegisterEndptctrl3Type uint32

func (r *RegisterEndptctrl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl3FieldRxsShift = 0
	RegisterEndptctrl3FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl3Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl3Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxsMask)
	}
}

const (
	RegisterEndptctrl3FieldRxdShift = 1
	RegisterEndptctrl3FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl3Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl3Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxdMask)
	}
}

const (
	RegisterEndptctrl3FieldRxtShift = 2
	RegisterEndptctrl3FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl3Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxtMask) >> RegisterEndptctrl3FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl3Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxtMask)|(uint32(value)<<RegisterEndptctrl3FieldRxtShift))
}

const (
	RegisterEndptctrl3FieldRxiShift = 5
	RegisterEndptctrl3FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl3Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl3Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxiMask)
	}
}

const (
	RegisterEndptctrl3FieldRxrShift = 6
	RegisterEndptctrl3FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl3Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl3Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxrMask)
	}
}

const (
	RegisterEndptctrl3FieldRxeShift = 7
	RegisterEndptctrl3FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl3Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl3Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldRxeMask)
	}
}

const (
	RegisterEndptctrl3FieldTxsShift = 16
	RegisterEndptctrl3FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl3Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl3Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxsMask)
	}
}

const (
	RegisterEndptctrl3FieldTxdShift = 17
	RegisterEndptctrl3FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl3Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl3Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxdMask)
	}
}

const (
	RegisterEndptctrl3FieldTxtShift = 18
	RegisterEndptctrl3FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl3Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxtMask) >> RegisterEndptctrl3FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl3Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxtMask)|(uint32(value)<<RegisterEndptctrl3FieldTxtShift))
}

const (
	RegisterEndptctrl3FieldTxiShift = 21
	RegisterEndptctrl3FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl3Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl3Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxiMask)
	}
}

const (
	RegisterEndptctrl3FieldTxrShift = 22
	RegisterEndptctrl3FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl3Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl3Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxrMask)
	}
}

const (
	RegisterEndptctrl3FieldTxeShift = 23
	RegisterEndptctrl3FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl3Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl3FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl3Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl3FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl3FieldTxeMask)
	}
}

// RegisterEndptctrl4Type Endpoint Control 4
type RegisterEndptctrl4Type uint32

func (r *RegisterEndptctrl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl4FieldRxsShift = 0
	RegisterEndptctrl4FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl4Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl4Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxsMask)
	}
}

const (
	RegisterEndptctrl4FieldRxdShift = 1
	RegisterEndptctrl4FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl4Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl4Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxdMask)
	}
}

const (
	RegisterEndptctrl4FieldRxtShift = 2
	RegisterEndptctrl4FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl4Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxtMask) >> RegisterEndptctrl4FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl4Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxtMask)|(uint32(value)<<RegisterEndptctrl4FieldRxtShift))
}

const (
	RegisterEndptctrl4FieldRxiShift = 5
	RegisterEndptctrl4FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl4Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl4Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxiMask)
	}
}

const (
	RegisterEndptctrl4FieldRxrShift = 6
	RegisterEndptctrl4FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl4Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl4Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxrMask)
	}
}

const (
	RegisterEndptctrl4FieldRxeShift = 7
	RegisterEndptctrl4FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl4Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl4Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldRxeMask)
	}
}

const (
	RegisterEndptctrl4FieldTxsShift = 16
	RegisterEndptctrl4FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl4Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl4Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxsMask)
	}
}

const (
	RegisterEndptctrl4FieldTxdShift = 17
	RegisterEndptctrl4FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl4Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl4Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxdMask)
	}
}

const (
	RegisterEndptctrl4FieldTxtShift = 18
	RegisterEndptctrl4FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl4Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxtMask) >> RegisterEndptctrl4FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl4Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxtMask)|(uint32(value)<<RegisterEndptctrl4FieldTxtShift))
}

const (
	RegisterEndptctrl4FieldTxiShift = 21
	RegisterEndptctrl4FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl4Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl4Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxiMask)
	}
}

const (
	RegisterEndptctrl4FieldTxrShift = 22
	RegisterEndptctrl4FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl4Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl4Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxrMask)
	}
}

const (
	RegisterEndptctrl4FieldTxeShift = 23
	RegisterEndptctrl4FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl4Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl4FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl4Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl4FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl4FieldTxeMask)
	}
}

// RegisterEndptctrl5Type Endpoint Control 5
type RegisterEndptctrl5Type uint32

func (r *RegisterEndptctrl5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl5FieldRxsShift = 0
	RegisterEndptctrl5FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl5Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl5Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxsMask)
	}
}

const (
	RegisterEndptctrl5FieldRxdShift = 1
	RegisterEndptctrl5FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl5Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl5Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxdMask)
	}
}

const (
	RegisterEndptctrl5FieldRxtShift = 2
	RegisterEndptctrl5FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl5Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxtMask) >> RegisterEndptctrl5FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl5Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxtMask)|(uint32(value)<<RegisterEndptctrl5FieldRxtShift))
}

const (
	RegisterEndptctrl5FieldRxiShift = 5
	RegisterEndptctrl5FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl5Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl5Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxiMask)
	}
}

const (
	RegisterEndptctrl5FieldRxrShift = 6
	RegisterEndptctrl5FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl5Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl5Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxrMask)
	}
}

const (
	RegisterEndptctrl5FieldRxeShift = 7
	RegisterEndptctrl5FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl5Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl5Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldRxeMask)
	}
}

const (
	RegisterEndptctrl5FieldTxsShift = 16
	RegisterEndptctrl5FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl5Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl5Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxsMask)
	}
}

const (
	RegisterEndptctrl5FieldTxdShift = 17
	RegisterEndptctrl5FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl5Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl5Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxdMask)
	}
}

const (
	RegisterEndptctrl5FieldTxtShift = 18
	RegisterEndptctrl5FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl5Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxtMask) >> RegisterEndptctrl5FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl5Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxtMask)|(uint32(value)<<RegisterEndptctrl5FieldTxtShift))
}

const (
	RegisterEndptctrl5FieldTxiShift = 21
	RegisterEndptctrl5FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl5Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl5Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxiMask)
	}
}

const (
	RegisterEndptctrl5FieldTxrShift = 22
	RegisterEndptctrl5FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl5Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl5Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxrMask)
	}
}

const (
	RegisterEndptctrl5FieldTxeShift = 23
	RegisterEndptctrl5FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl5Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl5FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl5Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl5FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl5FieldTxeMask)
	}
}

// RegisterEndptctrl6Type Endpoint Control 6
type RegisterEndptctrl6Type uint32

func (r *RegisterEndptctrl6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl6FieldRxsShift = 0
	RegisterEndptctrl6FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl6Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl6Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxsMask)
	}
}

const (
	RegisterEndptctrl6FieldRxdShift = 1
	RegisterEndptctrl6FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl6Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl6Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxdMask)
	}
}

const (
	RegisterEndptctrl6FieldRxtShift = 2
	RegisterEndptctrl6FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl6Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxtMask) >> RegisterEndptctrl6FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl6Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxtMask)|(uint32(value)<<RegisterEndptctrl6FieldRxtShift))
}

const (
	RegisterEndptctrl6FieldRxiShift = 5
	RegisterEndptctrl6FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl6Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl6Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxiMask)
	}
}

const (
	RegisterEndptctrl6FieldRxrShift = 6
	RegisterEndptctrl6FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl6Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl6Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxrMask)
	}
}

const (
	RegisterEndptctrl6FieldRxeShift = 7
	RegisterEndptctrl6FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl6Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl6Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldRxeMask)
	}
}

const (
	RegisterEndptctrl6FieldTxsShift = 16
	RegisterEndptctrl6FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl6Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl6Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxsMask)
	}
}

const (
	RegisterEndptctrl6FieldTxdShift = 17
	RegisterEndptctrl6FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl6Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl6Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxdMask)
	}
}

const (
	RegisterEndptctrl6FieldTxtShift = 18
	RegisterEndptctrl6FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl6Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxtMask) >> RegisterEndptctrl6FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl6Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxtMask)|(uint32(value)<<RegisterEndptctrl6FieldTxtShift))
}

const (
	RegisterEndptctrl6FieldTxiShift = 21
	RegisterEndptctrl6FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl6Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl6Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxiMask)
	}
}

const (
	RegisterEndptctrl6FieldTxrShift = 22
	RegisterEndptctrl6FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl6Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl6Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxrMask)
	}
}

const (
	RegisterEndptctrl6FieldTxeShift = 23
	RegisterEndptctrl6FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl6Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl6FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl6Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl6FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl6FieldTxeMask)
	}
}

// RegisterEndptctrl7Type Endpoint Control 7
type RegisterEndptctrl7Type uint32

func (r *RegisterEndptctrl7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEndptctrl7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEndptctrl7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEndptctrl7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEndptctrl7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEndptctrl7FieldRxsShift = 0
	RegisterEndptctrl7FieldRxsMask  = 0x1
)

// GetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl7Type) GetRxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxsMask) != 0
}

// SetRxs RX Endpoint Stall - Read/Write 0 End Point OK
func (r *RegisterEndptctrl7Type) SetRxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldRxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxsMask)
	}
}

const (
	RegisterEndptctrl7FieldRxdShift = 1
	RegisterEndptctrl7FieldRxdMask  = 0x2
)

// GetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl7Type) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxdMask) != 0
}

// SetRxd RX Endpoint Data Sink - Read/Write 0 Dual Port Memory Buffer/DMA Engine [Default] Should always be written as zero
func (r *RegisterEndptctrl7Type) SetRxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldRxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxdMask)
	}
}

const (
	RegisterEndptctrl7FieldRxtShift = 2
	RegisterEndptctrl7FieldRxtMask  = 0xc
)

// GetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl7Type) GetRxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxtMask) >> RegisterEndptctrl7FieldRxtShift)
}

// SetRxt RX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl7Type) SetRxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxtMask)|(uint32(value)<<RegisterEndptctrl7FieldRxtShift))
}

const (
	RegisterEndptctrl7FieldRxiShift = 5
	RegisterEndptctrl7FieldRxiMask  = 0x20
)

// GetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl7Type) GetRxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxiMask) != 0
}

// SetRxi RX Data Toggle Inhibit 0 Disabled [Default] 1 Enabled This bit is only used for test and should always be written as zero
func (r *RegisterEndptctrl7Type) SetRxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldRxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxiMask)
	}
}

const (
	RegisterEndptctrl7FieldRxrShift = 6
	RegisterEndptctrl7FieldRxrMask  = 0x40
)

// GetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl7Type) GetRxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxrMask) != 0
}

// SetRxr RX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the host and device
func (r *RegisterEndptctrl7Type) SetRxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldRxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxrMask)
	}
}

const (
	RegisterEndptctrl7FieldRxeShift = 7
	RegisterEndptctrl7FieldRxeMask  = 0x80
)

// GetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl7Type) GetRxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldRxeMask) != 0
}

// SetRxe RX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl7Type) SetRxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldRxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldRxeMask)
	}
}

const (
	RegisterEndptctrl7FieldTxsShift = 16
	RegisterEndptctrl7FieldTxsMask  = 0x10000
)

// GetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl7Type) GetTxs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxsMask) != 0
}

// SetTxs TX Endpoint Stall - Read/Write 0 End Point OK 1 End Point Stalled This bit will be cleared automatically upon receipt of a SETUP request if this Endpoint is configured as a Control Endpoint and this bit will continue to be cleared by hardware until the associated ENDPTSETUPSTAT bit is cleared
func (r *RegisterEndptctrl7Type) SetTxs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldTxsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxsMask)
	}
}

const (
	RegisterEndptctrl7FieldTxdShift = 17
	RegisterEndptctrl7FieldTxdMask  = 0x20000
)

// GetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl7Type) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxdMask) != 0
}

// SetTxd TX Endpoint Data Source - Read/Write 0 Dual Port Memory Buffer/DMA Engine [DEFAULT] Should always be written as 0
func (r *RegisterEndptctrl7Type) SetTxd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldTxdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxdMask)
	}
}

const (
	RegisterEndptctrl7FieldTxtShift = 18
	RegisterEndptctrl7FieldTxtMask  = 0xc0000
)

// GetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl7Type) GetTxt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxtMask) >> RegisterEndptctrl7FieldTxtShift)
}

// SetTxt TX Endpoint Type - Read/Write 00 Control 01 Isochronous 10 Bulk 11 Interrupt
func (r *RegisterEndptctrl7Type) SetTxt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxtMask)|(uint32(value)<<RegisterEndptctrl7FieldTxtShift))
}

const (
	RegisterEndptctrl7FieldTxiShift = 21
	RegisterEndptctrl7FieldTxiMask  = 0x200000
)

// GetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl7Type) GetTxi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxiMask) != 0
}

// SetTxi TX Data Toggle Inhibit 0 PID Sequencing Enabled
func (r *RegisterEndptctrl7Type) SetTxi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldTxiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxiMask)
	}
}

const (
	RegisterEndptctrl7FieldTxrShift = 22
	RegisterEndptctrl7FieldTxrMask  = 0x400000
)

// GetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl7Type) GetTxr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxrMask) != 0
}

// SetTxr TX Data Toggle Reset (WS) Write 1 - Reset PID Sequence Whenever a configuration event is received for this Endpoint, software must write a one to this bit in order to synchronize the data PID's between the Host and device
func (r *RegisterEndptctrl7Type) SetTxr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldTxrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxrMask)
	}
}

const (
	RegisterEndptctrl7FieldTxeShift = 23
	RegisterEndptctrl7FieldTxeMask  = 0x800000
)

// GetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl7Type) GetTxe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEndptctrl7FieldTxeMask) != 0
}

// SetTxe TX Endpoint Enable 0 Disabled [Default] 1 Enabled An Endpoint should be enabled only after it has been configured
func (r *RegisterEndptctrl7Type) SetTxe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEndptctrl7FieldTxeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEndptctrl7FieldTxeMask)
	}
}
