//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && (stm32h747ag || stm32h747ig || stm32h747bg || stm32h747xg || stm32h747zi || stm32h747ai || stm32h747ii || stm32h747bi || stm32h747xi || stm32h757zi || stm32h757ai || stm32h757ii || stm32h757bi || stm32h757xi || stm32h747ag_cm7 || stm32h747ig_cm7 || stm32h747bg_cm7 || stm32h747xg_cm7 || stm32h747zi_cm7 || stm32h747ai_cm7 || stm32h747ii_cm7 || stm32h747bi_cm7 || stm32h747xi_cm7 || stm32h757zi_cm7 || stm32h757ai_cm7 || stm32h757ii_cm7 || stm32h757bi_cm7 || stm32h757xi_cm7)

package otg_hs_device

import (
	"unsafe"
	"volatile"
)

var (
	Otg1HsDevice = (*_otgHsDevice)(unsafe.Pointer(uintptr(0x40040800)))
	Otg2HsDevice = (*_otgHsDevice)(unsafe.Pointer(uintptr(0x40080800)))

	Instances = [2]*_otgHsDevice{
		Otg1HsDevice,
		Otg2HsDevice,
	}
)

type _otgHsDevice struct {
	Otghsdcfg        RegisterOtghsdcfgType
	Otghsdctl        RegisterOtghsdctlType
	Otghsdsts        RegisterOtghsdstsType
	_                [4]byte
	Otghsdiepmsk     RegisterOtghsdiepmskType
	Otghsdoepmsk     RegisterOtghsdoepmskType
	Otghsdaint       RegisterOtghsdaintType
	Otghsdaintmsk    RegisterOtghsdaintmskType
	_                [8]byte
	Otghsdvbusdis    RegisterOtghsdvbusdisType
	Otghsdvbuspulse  RegisterOtghsdvbuspulseType
	Otghsdthrctl     RegisterOtghsdthrctlType
	Otghsdiepempmsk  RegisterOtghsdiepempmskType
	Otghsdeachint    RegisterOtghsdeachintType
	Otghsdeachintmsk RegisterOtghsdeachintmskType
	_                [192]byte
	Inendpoint       [9]_subInendpoint
	_                [224]byte
	Outendpoint      [9]_subOutendpoint
}

type _subInendpoint struct {
	Diepctl  RegisterDiepctlType
	_        [4]byte
	Diepint  RegisterDiepintType
	_        [4]byte
	Dieptsiz RegisterDieptsizType
	Diepdma  RegisterDiepdmaType
	Dtxfsts  RegisterDtxfstsType
	_        [4]byte
}

type _subOutendpoint struct {
	Doepctl  RegisterDoepctlType
	_        [4]byte
	Doepint  RegisterDoepintType
	_        [4]byte
	Doeptsiz RegisterDoeptsizType
	Doepdma  RegisterDoepdmaType
	_        [8]byte
}

// RegisterOtghsdcfgType OTG_HS device configuration register
type RegisterOtghsdcfgType uint32

func (r *RegisterOtghsdcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdcfgFieldDspdShift = 0
	RegisterOtghsdcfgFieldDspdMask  = 0x3
)

// GetDspd Device speed
func (r *RegisterOtghsdcfgType) GetDspd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdcfgFieldDspdMask) >> RegisterOtghsdcfgFieldDspdShift)
}

// SetDspd Device speed
func (r *RegisterOtghsdcfgType) SetDspd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdcfgFieldDspdMask)|(uint32(value)<<RegisterOtghsdcfgFieldDspdShift))
}

const (
	RegisterOtghsdcfgFieldNzlsohskShift = 2
	RegisterOtghsdcfgFieldNzlsohskMask  = 0x4
)

// GetNzlsohsk Nonzero-length status OUT handshake
func (r *RegisterOtghsdcfgType) GetNzlsohsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdcfgFieldNzlsohskMask) != 0
}

// SetNzlsohsk Nonzero-length status OUT handshake
func (r *RegisterOtghsdcfgType) SetNzlsohsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdcfgFieldNzlsohskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdcfgFieldNzlsohskMask)
	}
}

const (
	RegisterOtghsdcfgFieldDadShift = 4
	RegisterOtghsdcfgFieldDadMask  = 0x7f0
)

// GetDad Device address
func (r *RegisterOtghsdcfgType) GetDad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdcfgFieldDadMask) >> RegisterOtghsdcfgFieldDadShift)
}

// SetDad Device address
func (r *RegisterOtghsdcfgType) SetDad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdcfgFieldDadMask)|(uint32(value)<<RegisterOtghsdcfgFieldDadShift))
}

const (
	RegisterOtghsdcfgFieldPfivlShift = 11
	RegisterOtghsdcfgFieldPfivlMask  = 0x1800
)

// GetPfivl Periodic (micro)frame interval
func (r *RegisterOtghsdcfgType) GetPfivl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdcfgFieldPfivlMask) >> RegisterOtghsdcfgFieldPfivlShift)
}

// SetPfivl Periodic (micro)frame interval
func (r *RegisterOtghsdcfgType) SetPfivl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdcfgFieldPfivlMask)|(uint32(value)<<RegisterOtghsdcfgFieldPfivlShift))
}

const (
	RegisterOtghsdcfgFieldPerschivlShift = 24
	RegisterOtghsdcfgFieldPerschivlMask  = 0x3000000
)

// GetPerschivl Periodic scheduling interval
func (r *RegisterOtghsdcfgType) GetPerschivl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdcfgFieldPerschivlMask) >> RegisterOtghsdcfgFieldPerschivlShift)
}

// SetPerschivl Periodic scheduling interval
func (r *RegisterOtghsdcfgType) SetPerschivl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdcfgFieldPerschivlMask)|(uint32(value)<<RegisterOtghsdcfgFieldPerschivlShift))
}

// RegisterOtghsdctlType OTG_HS device control register
type RegisterOtghsdctlType uint32

func (r *RegisterOtghsdctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdctlFieldRwusigShift = 0
	RegisterOtghsdctlFieldRwusigMask  = 0x1
)

// GetRwusig Remote wakeup signaling
func (r *RegisterOtghsdctlType) GetRwusig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldRwusigMask) != 0
}

// SetRwusig Remote wakeup signaling
func (r *RegisterOtghsdctlType) SetRwusig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldRwusigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldRwusigMask)
	}
}

const (
	RegisterOtghsdctlFieldSdisShift = 1
	RegisterOtghsdctlFieldSdisMask  = 0x2
)

// GetSdis Soft disconnect
func (r *RegisterOtghsdctlType) GetSdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldSdisMask) != 0
}

// SetSdis Soft disconnect
func (r *RegisterOtghsdctlType) SetSdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldSdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldSdisMask)
	}
}

const (
	RegisterOtghsdctlFieldGinstsShift = 2
	RegisterOtghsdctlFieldGinstsMask  = 0x4
)

// GetGinsts Global IN NAK status
func (r *RegisterOtghsdctlType) GetGinsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldGinstsMask) != 0
}

const (
	RegisterOtghsdctlFieldGonstsShift = 3
	RegisterOtghsdctlFieldGonstsMask  = 0x8
)

// GetGonsts Global OUT NAK status
func (r *RegisterOtghsdctlType) GetGonsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldGonstsMask) != 0
}

const (
	RegisterOtghsdctlFieldTctlShift = 4
	RegisterOtghsdctlFieldTctlMask  = 0x70
)

// GetTctl Test control
func (r *RegisterOtghsdctlType) GetTctl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldTctlMask) >> RegisterOtghsdctlFieldTctlShift)
}

// SetTctl Test control
func (r *RegisterOtghsdctlType) SetTctl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldTctlMask)|(uint32(value)<<RegisterOtghsdctlFieldTctlShift))
}

const (
	RegisterOtghsdctlFieldSginakShift = 7
	RegisterOtghsdctlFieldSginakMask  = 0x80
)

// SetSginak Set global IN NAK
func (r *RegisterOtghsdctlType) SetSginak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldSginakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldSginakMask)
	}
}

const (
	RegisterOtghsdctlFieldCginakShift = 8
	RegisterOtghsdctlFieldCginakMask  = 0x100
)

// SetCginak Clear global IN NAK
func (r *RegisterOtghsdctlType) SetCginak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldCginakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldCginakMask)
	}
}

const (
	RegisterOtghsdctlFieldSgonakShift = 9
	RegisterOtghsdctlFieldSgonakMask  = 0x200
)

// SetSgonak Set global OUT NAK
func (r *RegisterOtghsdctlType) SetSgonak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldSgonakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldSgonakMask)
	}
}

const (
	RegisterOtghsdctlFieldCgonakShift = 10
	RegisterOtghsdctlFieldCgonakMask  = 0x400
)

// SetCgonak Clear global OUT NAK
func (r *RegisterOtghsdctlType) SetCgonak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldCgonakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldCgonakMask)
	}
}

const (
	RegisterOtghsdctlFieldPoprgdneShift = 11
	RegisterOtghsdctlFieldPoprgdneMask  = 0x800
)

// GetPoprgdne Power-on programming done
func (r *RegisterOtghsdctlType) GetPoprgdne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdctlFieldPoprgdneMask) != 0
}

// SetPoprgdne Power-on programming done
func (r *RegisterOtghsdctlType) SetPoprgdne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdctlFieldPoprgdneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdctlFieldPoprgdneMask)
	}
}

// RegisterOtghsdstsType OTG_HS device status register
type RegisterOtghsdstsType uint32

func (r *RegisterOtghsdstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdstsFieldSuspstsShift = 0
	RegisterOtghsdstsFieldSuspstsMask  = 0x1
)

// GetSuspsts Suspend status
func (r *RegisterOtghsdstsType) GetSuspsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdstsFieldSuspstsMask) != 0
}

// SetSuspsts Suspend status
func (r *RegisterOtghsdstsType) SetSuspsts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdstsFieldSuspstsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdstsFieldSuspstsMask)
	}
}

const (
	RegisterOtghsdstsFieldEnumspdShift = 1
	RegisterOtghsdstsFieldEnumspdMask  = 0x6
)

// GetEnumspd Enumerated speed
func (r *RegisterOtghsdstsType) GetEnumspd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdstsFieldEnumspdMask) >> RegisterOtghsdstsFieldEnumspdShift)
}

// SetEnumspd Enumerated speed
func (r *RegisterOtghsdstsType) SetEnumspd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdstsFieldEnumspdMask)|(uint32(value)<<RegisterOtghsdstsFieldEnumspdShift))
}

const (
	RegisterOtghsdstsFieldEerrShift = 3
	RegisterOtghsdstsFieldEerrMask  = 0x8
)

// GetEerr Erratic error
func (r *RegisterOtghsdstsType) GetEerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdstsFieldEerrMask) != 0
}

// SetEerr Erratic error
func (r *RegisterOtghsdstsType) SetEerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdstsFieldEerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdstsFieldEerrMask)
	}
}

const (
	RegisterOtghsdstsFieldFnsofShift = 8
	RegisterOtghsdstsFieldFnsofMask  = 0x3fff00
)

// GetFnsof Frame number of the received SOF
func (r *RegisterOtghsdstsType) GetFnsof() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdstsFieldFnsofMask) >> RegisterOtghsdstsFieldFnsofShift)
}

// SetFnsof Frame number of the received SOF
func (r *RegisterOtghsdstsType) SetFnsof(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdstsFieldFnsofMask)|(uint32(value)<<RegisterOtghsdstsFieldFnsofShift))
}

// RegisterOtghsdiepmskType OTG_HS device IN endpoint common interrupt mask register
type RegisterOtghsdiepmskType uint32

func (r *RegisterOtghsdiepmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdiepmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdiepmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdiepmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdiepmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdiepmskFieldXfrcmShift = 0
	RegisterOtghsdiepmskFieldXfrcmMask  = 0x1
)

// GetXfrcm Transfer completed interrupt mask
func (r *RegisterOtghsdiepmskType) GetXfrcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldXfrcmMask) != 0
}

// SetXfrcm Transfer completed interrupt mask
func (r *RegisterOtghsdiepmskType) SetXfrcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldXfrcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldXfrcmMask)
	}
}

const (
	RegisterOtghsdiepmskFieldEpdmShift = 1
	RegisterOtghsdiepmskFieldEpdmMask  = 0x2
)

// GetEpdm Endpoint disabled interrupt mask
func (r *RegisterOtghsdiepmskType) GetEpdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldEpdmMask) != 0
}

// SetEpdm Endpoint disabled interrupt mask
func (r *RegisterOtghsdiepmskType) SetEpdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldEpdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldEpdmMask)
	}
}

const (
	RegisterOtghsdiepmskFieldTomShift = 3
	RegisterOtghsdiepmskFieldTomMask  = 0x8
)

// GetTom Timeout condition mask (nonisochronous endpoints)
func (r *RegisterOtghsdiepmskType) GetTom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldTomMask) != 0
}

// SetTom Timeout condition mask (nonisochronous endpoints)
func (r *RegisterOtghsdiepmskType) SetTom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldTomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldTomMask)
	}
}

const (
	RegisterOtghsdiepmskFieldIttxfemskShift = 4
	RegisterOtghsdiepmskFieldIttxfemskMask  = 0x10
)

// GetIttxfemsk IN token received when TxFIFO empty mask
func (r *RegisterOtghsdiepmskType) GetIttxfemsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldIttxfemskMask) != 0
}

// SetIttxfemsk IN token received when TxFIFO empty mask
func (r *RegisterOtghsdiepmskType) SetIttxfemsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldIttxfemskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldIttxfemskMask)
	}
}

const (
	RegisterOtghsdiepmskFieldInepnmmShift = 5
	RegisterOtghsdiepmskFieldInepnmmMask  = 0x20
)

// GetInepnmm IN token received with EP mismatch mask
func (r *RegisterOtghsdiepmskType) GetInepnmm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldInepnmmMask) != 0
}

// SetInepnmm IN token received with EP mismatch mask
func (r *RegisterOtghsdiepmskType) SetInepnmm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldInepnmmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldInepnmmMask)
	}
}

const (
	RegisterOtghsdiepmskFieldInepnemShift = 6
	RegisterOtghsdiepmskFieldInepnemMask  = 0x40
)

// GetInepnem IN endpoint NAK effective mask
func (r *RegisterOtghsdiepmskType) GetInepnem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldInepnemMask) != 0
}

// SetInepnem IN endpoint NAK effective mask
func (r *RegisterOtghsdiepmskType) SetInepnem(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldInepnemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldInepnemMask)
	}
}

const (
	RegisterOtghsdiepmskFieldTxfurmShift = 8
	RegisterOtghsdiepmskFieldTxfurmMask  = 0x100
)

// GetTxfurm FIFO underrun mask
func (r *RegisterOtghsdiepmskType) GetTxfurm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldTxfurmMask) != 0
}

// SetTxfurm FIFO underrun mask
func (r *RegisterOtghsdiepmskType) SetTxfurm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldTxfurmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldTxfurmMask)
	}
}

const (
	RegisterOtghsdiepmskFieldBimShift = 9
	RegisterOtghsdiepmskFieldBimMask  = 0x200
)

// GetBim BNA interrupt mask
func (r *RegisterOtghsdiepmskType) GetBim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepmskFieldBimMask) != 0
}

// SetBim BNA interrupt mask
func (r *RegisterOtghsdiepmskType) SetBim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdiepmskFieldBimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepmskFieldBimMask)
	}
}

// RegisterOtghsdoepmskType OTG_HS device OUT endpoint common interrupt mask register
type RegisterOtghsdoepmskType uint32

func (r *RegisterOtghsdoepmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdoepmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdoepmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdoepmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdoepmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdoepmskFieldXfrcmShift = 0
	RegisterOtghsdoepmskFieldXfrcmMask  = 0x1
)

// GetXfrcm Transfer completed interrupt mask
func (r *RegisterOtghsdoepmskType) GetXfrcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldXfrcmMask) != 0
}

// SetXfrcm Transfer completed interrupt mask
func (r *RegisterOtghsdoepmskType) SetXfrcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldXfrcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldXfrcmMask)
	}
}

const (
	RegisterOtghsdoepmskFieldEpdmShift = 1
	RegisterOtghsdoepmskFieldEpdmMask  = 0x2
)

// GetEpdm Endpoint disabled interrupt mask
func (r *RegisterOtghsdoepmskType) GetEpdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldEpdmMask) != 0
}

// SetEpdm Endpoint disabled interrupt mask
func (r *RegisterOtghsdoepmskType) SetEpdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldEpdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldEpdmMask)
	}
}

const (
	RegisterOtghsdoepmskFieldStupmShift = 3
	RegisterOtghsdoepmskFieldStupmMask  = 0x8
)

// GetStupm SETUP phase done mask
func (r *RegisterOtghsdoepmskType) GetStupm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldStupmMask) != 0
}

// SetStupm SETUP phase done mask
func (r *RegisterOtghsdoepmskType) SetStupm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldStupmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldStupmMask)
	}
}

const (
	RegisterOtghsdoepmskFieldOtepdmShift = 4
	RegisterOtghsdoepmskFieldOtepdmMask  = 0x10
)

// GetOtepdm OUT token received when endpoint disabled mask
func (r *RegisterOtghsdoepmskType) GetOtepdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldOtepdmMask) != 0
}

// SetOtepdm OUT token received when endpoint disabled mask
func (r *RegisterOtghsdoepmskType) SetOtepdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldOtepdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldOtepdmMask)
	}
}

const (
	RegisterOtghsdoepmskFieldB2bstupShift = 6
	RegisterOtghsdoepmskFieldB2bstupMask  = 0x40
)

// GetB2bstup Back-to-back SETUP packets received mask
func (r *RegisterOtghsdoepmskType) GetB2bstup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldB2bstupMask) != 0
}

// SetB2bstup Back-to-back SETUP packets received mask
func (r *RegisterOtghsdoepmskType) SetB2bstup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldB2bstupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldB2bstupMask)
	}
}

const (
	RegisterOtghsdoepmskFieldOpemShift = 8
	RegisterOtghsdoepmskFieldOpemMask  = 0x100
)

// GetOpem OUT packet error mask
func (r *RegisterOtghsdoepmskType) GetOpem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldOpemMask) != 0
}

// SetOpem OUT packet error mask
func (r *RegisterOtghsdoepmskType) SetOpem(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldOpemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldOpemMask)
	}
}

const (
	RegisterOtghsdoepmskFieldBoimShift = 9
	RegisterOtghsdoepmskFieldBoimMask  = 0x200
)

// GetBoim BNA interrupt mask
func (r *RegisterOtghsdoepmskType) GetBoim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdoepmskFieldBoimMask) != 0
}

// SetBoim BNA interrupt mask
func (r *RegisterOtghsdoepmskType) SetBoim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdoepmskFieldBoimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdoepmskFieldBoimMask)
	}
}

// RegisterOtghsdaintType OTG_HS device all endpoints interrupt register
type RegisterOtghsdaintType uint32

func (r *RegisterOtghsdaintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdaintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdaintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdaintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdaintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdaintFieldIepintShift = 0
	RegisterOtghsdaintFieldIepintMask  = 0xffff
)

// GetIepint IN endpoint interrupt bits
func (r *RegisterOtghsdaintType) GetIepint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdaintFieldIepintMask) >> RegisterOtghsdaintFieldIepintShift)
}

// SetIepint IN endpoint interrupt bits
func (r *RegisterOtghsdaintType) SetIepint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdaintFieldIepintMask)|(uint32(value)<<RegisterOtghsdaintFieldIepintShift))
}

const (
	RegisterOtghsdaintFieldOepintShift = 16
	RegisterOtghsdaintFieldOepintMask  = 0xffff0000
)

// GetOepint OUT endpoint interrupt bits
func (r *RegisterOtghsdaintType) GetOepint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdaintFieldOepintMask) >> RegisterOtghsdaintFieldOepintShift)
}

// SetOepint OUT endpoint interrupt bits
func (r *RegisterOtghsdaintType) SetOepint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdaintFieldOepintMask)|(uint32(value)<<RegisterOtghsdaintFieldOepintShift))
}

// RegisterOtghsdaintmskType OTG_HS all endpoints interrupt mask register
type RegisterOtghsdaintmskType uint32

func (r *RegisterOtghsdaintmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdaintmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdaintmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdaintmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdaintmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdaintmskFieldIepmShift = 0
	RegisterOtghsdaintmskFieldIepmMask  = 0xffff
)

// GetIepm IN EP interrupt mask bits
func (r *RegisterOtghsdaintmskType) GetIepm() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdaintmskFieldIepmMask) >> RegisterOtghsdaintmskFieldIepmShift)
}

// SetIepm IN EP interrupt mask bits
func (r *RegisterOtghsdaintmskType) SetIepm(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdaintmskFieldIepmMask)|(uint32(value)<<RegisterOtghsdaintmskFieldIepmShift))
}

const (
	RegisterOtghsdaintmskFieldOepmShift = 16
	RegisterOtghsdaintmskFieldOepmMask  = 0xffff0000
)

// GetOepm OUT EP interrupt mask bits
func (r *RegisterOtghsdaintmskType) GetOepm() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdaintmskFieldOepmMask) >> RegisterOtghsdaintmskFieldOepmShift)
}

// SetOepm OUT EP interrupt mask bits
func (r *RegisterOtghsdaintmskType) SetOepm(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdaintmskFieldOepmMask)|(uint32(value)<<RegisterOtghsdaintmskFieldOepmShift))
}

// RegisterOtghsdvbusdisType OTG_HS device VBUS discharge time register
type RegisterOtghsdvbusdisType uint32

func (r *RegisterOtghsdvbusdisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdvbusdisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdvbusdisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdvbusdisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdvbusdisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdvbusdisFieldVbusdtShift = 0
	RegisterOtghsdvbusdisFieldVbusdtMask  = 0xffff
)

// GetVbusdt Device VBUS discharge time
func (r *RegisterOtghsdvbusdisType) GetVbusdt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdvbusdisFieldVbusdtMask) >> RegisterOtghsdvbusdisFieldVbusdtShift)
}

// SetVbusdt Device VBUS discharge time
func (r *RegisterOtghsdvbusdisType) SetVbusdt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdvbusdisFieldVbusdtMask)|(uint32(value)<<RegisterOtghsdvbusdisFieldVbusdtShift))
}

// RegisterOtghsdvbuspulseType OTG_HS device VBUS pulsing time register
type RegisterOtghsdvbuspulseType uint32

func (r *RegisterOtghsdvbuspulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdvbuspulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdvbuspulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdvbuspulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdvbuspulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdvbuspulseFieldDvbuspShift = 0
	RegisterOtghsdvbuspulseFieldDvbuspMask  = 0xfff
)

// GetDvbusp Device VBUS pulsing time
func (r *RegisterOtghsdvbuspulseType) GetDvbusp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdvbuspulseFieldDvbuspMask) >> RegisterOtghsdvbuspulseFieldDvbuspShift)
}

// SetDvbusp Device VBUS pulsing time
func (r *RegisterOtghsdvbuspulseType) SetDvbusp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdvbuspulseFieldDvbuspMask)|(uint32(value)<<RegisterOtghsdvbuspulseFieldDvbuspShift))
}

// RegisterOtghsdthrctlType OTG_HS Device threshold control register
type RegisterOtghsdthrctlType uint32

func (r *RegisterOtghsdthrctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdthrctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdthrctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdthrctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdthrctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdthrctlFieldNonisothrenShift = 0
	RegisterOtghsdthrctlFieldNonisothrenMask  = 0x1
)

// GetNonisothren Nonisochronous IN endpoints threshold enable
func (r *RegisterOtghsdthrctlType) GetNonisothren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldNonisothrenMask) != 0
}

// SetNonisothren Nonisochronous IN endpoints threshold enable
func (r *RegisterOtghsdthrctlType) SetNonisothren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdthrctlFieldNonisothrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldNonisothrenMask)
	}
}

const (
	RegisterOtghsdthrctlFieldIsothrenShift = 1
	RegisterOtghsdthrctlFieldIsothrenMask  = 0x2
)

// GetIsothren ISO IN endpoint threshold enable
func (r *RegisterOtghsdthrctlType) GetIsothren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldIsothrenMask) != 0
}

// SetIsothren ISO IN endpoint threshold enable
func (r *RegisterOtghsdthrctlType) SetIsothren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdthrctlFieldIsothrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldIsothrenMask)
	}
}

const (
	RegisterOtghsdthrctlFieldTxthrlenShift = 2
	RegisterOtghsdthrctlFieldTxthrlenMask  = 0x7fc
)

// GetTxthrlen Transmit threshold length
func (r *RegisterOtghsdthrctlType) GetTxthrlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldTxthrlenMask) >> RegisterOtghsdthrctlFieldTxthrlenShift)
}

// SetTxthrlen Transmit threshold length
func (r *RegisterOtghsdthrctlType) SetTxthrlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldTxthrlenMask)|(uint32(value)<<RegisterOtghsdthrctlFieldTxthrlenShift))
}

const (
	RegisterOtghsdthrctlFieldRxthrenShift = 16
	RegisterOtghsdthrctlFieldRxthrenMask  = 0x10000
)

// GetRxthren Receive threshold enable
func (r *RegisterOtghsdthrctlType) GetRxthren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldRxthrenMask) != 0
}

// SetRxthren Receive threshold enable
func (r *RegisterOtghsdthrctlType) SetRxthren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdthrctlFieldRxthrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldRxthrenMask)
	}
}

const (
	RegisterOtghsdthrctlFieldRxthrlenShift = 17
	RegisterOtghsdthrctlFieldRxthrlenMask  = 0x3fe0000
)

// GetRxthrlen Receive threshold length
func (r *RegisterOtghsdthrctlType) GetRxthrlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldRxthrlenMask) >> RegisterOtghsdthrctlFieldRxthrlenShift)
}

// SetRxthrlen Receive threshold length
func (r *RegisterOtghsdthrctlType) SetRxthrlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldRxthrlenMask)|(uint32(value)<<RegisterOtghsdthrctlFieldRxthrlenShift))
}

const (
	RegisterOtghsdthrctlFieldArpenShift = 27
	RegisterOtghsdthrctlFieldArpenMask  = 0x8000000
)

// GetArpen Arbiter parking enable
func (r *RegisterOtghsdthrctlType) GetArpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdthrctlFieldArpenMask) != 0
}

// SetArpen Arbiter parking enable
func (r *RegisterOtghsdthrctlType) SetArpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdthrctlFieldArpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdthrctlFieldArpenMask)
	}
}

// RegisterOtghsdiepempmskType OTG_HS device IN endpoint FIFO empty interrupt mask register
type RegisterOtghsdiepempmskType uint32

func (r *RegisterOtghsdiepempmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdiepempmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdiepempmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdiepempmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdiepempmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdiepempmskFieldIneptxfemShift = 0
	RegisterOtghsdiepempmskFieldIneptxfemMask  = 0xffff
)

// GetIneptxfem IN EP Tx FIFO empty interrupt mask bits
func (r *RegisterOtghsdiepempmskType) GetIneptxfem() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdiepempmskFieldIneptxfemMask) >> RegisterOtghsdiepempmskFieldIneptxfemShift)
}

// SetIneptxfem IN EP Tx FIFO empty interrupt mask bits
func (r *RegisterOtghsdiepempmskType) SetIneptxfem(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdiepempmskFieldIneptxfemMask)|(uint32(value)<<RegisterOtghsdiepempmskFieldIneptxfemShift))
}

// RegisterOtghsdeachintType OTG_HS device each endpoint interrupt register
type RegisterOtghsdeachintType uint32

func (r *RegisterOtghsdeachintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdeachintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdeachintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdeachintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdeachintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdeachintFieldIep1intShift = 1
	RegisterOtghsdeachintFieldIep1intMask  = 0x2
)

// GetIep1int IN endpoint 1interrupt bit
func (r *RegisterOtghsdeachintType) GetIep1int() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdeachintFieldIep1intMask) != 0
}

// SetIep1int IN endpoint 1interrupt bit
func (r *RegisterOtghsdeachintType) SetIep1int(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdeachintFieldIep1intMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdeachintFieldIep1intMask)
	}
}

const (
	RegisterOtghsdeachintFieldOep1intShift = 17
	RegisterOtghsdeachintFieldOep1intMask  = 0x20000
)

// GetOep1int OUT endpoint 1 interrupt bit
func (r *RegisterOtghsdeachintType) GetOep1int() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdeachintFieldOep1intMask) != 0
}

// SetOep1int OUT endpoint 1 interrupt bit
func (r *RegisterOtghsdeachintType) SetOep1int(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdeachintFieldOep1intMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdeachintFieldOep1intMask)
	}
}

// RegisterOtghsdeachintmskType OTG_HS device each endpoint interrupt register mask
type RegisterOtghsdeachintmskType uint32

func (r *RegisterOtghsdeachintmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtghsdeachintmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtghsdeachintmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtghsdeachintmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtghsdeachintmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtghsdeachintmskFieldIep1intmShift = 1
	RegisterOtghsdeachintmskFieldIep1intmMask  = 0x2
)

// GetIep1intm IN Endpoint 1 interrupt mask bit
func (r *RegisterOtghsdeachintmskType) GetIep1intm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdeachintmskFieldIep1intmMask) != 0
}

// SetIep1intm IN Endpoint 1 interrupt mask bit
func (r *RegisterOtghsdeachintmskType) SetIep1intm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdeachintmskFieldIep1intmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdeachintmskFieldIep1intmMask)
	}
}

const (
	RegisterOtghsdeachintmskFieldOep1intmShift = 17
	RegisterOtghsdeachintmskFieldOep1intmMask  = 0x20000
)

// GetOep1intm OUT Endpoint 1 interrupt mask bit
func (r *RegisterOtghsdeachintmskType) GetOep1intm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtghsdeachintmskFieldOep1intmMask) != 0
}

// SetOep1intm OUT Endpoint 1 interrupt mask bit
func (r *RegisterOtghsdeachintmskType) SetOep1intm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtghsdeachintmskFieldOep1intmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtghsdeachintmskFieldOep1intmMask)
	}
}

// RegisterDiepctlType OTG device IN endpoint control register
type RegisterDiepctlType uint32

func (r *RegisterDiepctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctlFieldMpsizShift = 0
	RegisterDiepctlFieldMpsizMask  = 0x7ff
)

// GetMpsiz Maximum packet size
func (r *RegisterDiepctlType) GetMpsiz() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldMpsizMask) >> RegisterDiepctlFieldMpsizShift)
}

// SetMpsiz Maximum packet size
func (r *RegisterDiepctlType) SetMpsiz(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldMpsizMask)|(uint32(value)<<RegisterDiepctlFieldMpsizShift))
}

const (
	RegisterDiepctlFieldUsbaepShift = 15
	RegisterDiepctlFieldUsbaepMask  = 0x8000
)

// GetUsbaep USB active endpoint
func (r *RegisterDiepctlType) GetUsbaep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldUsbaepMask) != 0
}

// SetUsbaep USB active endpoint
func (r *RegisterDiepctlType) SetUsbaep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldUsbaepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldUsbaepMask)
	}
}

const (
	RegisterDiepctlFieldEonumdpidShift = 16
	RegisterDiepctlFieldEonumdpidMask  = 0x10000
)

// GetEonumdpid Even/odd frame or data PID
func (r *RegisterDiepctlType) GetEonumdpid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldEonumdpidMask) != 0
}

const (
	RegisterDiepctlFieldNakstsShift = 17
	RegisterDiepctlFieldNakstsMask  = 0x20000
)

// GetNaksts NAK status
func (r *RegisterDiepctlType) GetNaksts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldNakstsMask) != 0
}

const (
	RegisterDiepctlFieldEptypShift = 18
	RegisterDiepctlFieldEptypMask  = 0xc0000
)

// GetEptyp Endpoint type
func (r *RegisterDiepctlType) GetEptyp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldEptypMask) >> RegisterDiepctlFieldEptypShift)
}

// SetEptyp Endpoint type
func (r *RegisterDiepctlType) SetEptyp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldEptypMask)|(uint32(value)<<RegisterDiepctlFieldEptypShift))
}

const (
	RegisterDiepctlFieldStallShift = 21
	RegisterDiepctlFieldStallMask  = 0x200000
)

// GetStall STALL handshake
func (r *RegisterDiepctlType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldStallMask) != 0
}

// SetStall STALL handshake
func (r *RegisterDiepctlType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldStallMask)
	}
}

const (
	RegisterDiepctlFieldTxfnumShift = 22
	RegisterDiepctlFieldTxfnumMask  = 0x3c00000
)

// GetTxfnum TxFIFO number
func (r *RegisterDiepctlType) GetTxfnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldTxfnumMask) >> RegisterDiepctlFieldTxfnumShift)
}

// SetTxfnum TxFIFO number
func (r *RegisterDiepctlType) SetTxfnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldTxfnumMask)|(uint32(value)<<RegisterDiepctlFieldTxfnumShift))
}

const (
	RegisterDiepctlFieldCnakShift = 26
	RegisterDiepctlFieldCnakMask  = 0x4000000
)

// SetCnak Clear NAK
func (r *RegisterDiepctlType) SetCnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldCnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldCnakMask)
	}
}

const (
	RegisterDiepctlFieldSnakShift = 27
	RegisterDiepctlFieldSnakMask  = 0x8000000
)

// SetSnak Set NAK
func (r *RegisterDiepctlType) SetSnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldSnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldSnakMask)
	}
}

const (
	RegisterDiepctlFieldSd0pidsevnfrmShift = 28
	RegisterDiepctlFieldSd0pidsevnfrmMask  = 0x10000000
)

// SetSd0pidsevnfrm Set DATA0 PID / even frame
func (r *RegisterDiepctlType) SetSd0pidsevnfrm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldSd0pidsevnfrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldSd0pidsevnfrmMask)
	}
}

const (
	RegisterDiepctlFieldSoddfrmShift = 29
	RegisterDiepctlFieldSoddfrmMask  = 0x20000000
)

// SetSoddfrm Set odd frame
func (r *RegisterDiepctlType) SetSoddfrm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldSoddfrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldSoddfrmMask)
	}
}

const (
	RegisterDiepctlFieldEpdisShift = 30
	RegisterDiepctlFieldEpdisMask  = 0x40000000
)

// GetEpdis Endpoint disable
func (r *RegisterDiepctlType) GetEpdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldEpdisMask) != 0
}

// SetEpdis Endpoint disable
func (r *RegisterDiepctlType) SetEpdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldEpdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldEpdisMask)
	}
}

const (
	RegisterDiepctlFieldEpenaShift = 31
	RegisterDiepctlFieldEpenaMask  = 0x80000000
)

// GetEpena Endpoint enable
func (r *RegisterDiepctlType) GetEpena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctlFieldEpenaMask) != 0
}

// SetEpena Endpoint enable
func (r *RegisterDiepctlType) SetEpena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctlFieldEpenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctlFieldEpenaMask)
	}
}

// RegisterDiepintType OTG device IN endpoint interrupt register
type RegisterDiepintType uint32

func (r *RegisterDiepintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepintFieldXfrcShift = 0
	RegisterDiepintFieldXfrcMask  = 0x1
)

// GetXfrc Transfer completed interrupt
func (r *RegisterDiepintType) GetXfrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldXfrcMask) != 0
}

// SetXfrc Transfer completed interrupt
func (r *RegisterDiepintType) SetXfrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldXfrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldXfrcMask)
	}
}

const (
	RegisterDiepintFieldEpdisdShift = 1
	RegisterDiepintFieldEpdisdMask  = 0x2
)

// GetEpdisd Endpoint disabled interrupt
func (r *RegisterDiepintType) GetEpdisd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldEpdisdMask) != 0
}

// SetEpdisd Endpoint disabled interrupt
func (r *RegisterDiepintType) SetEpdisd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldEpdisdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldEpdisdMask)
	}
}

const (
	RegisterDiepintFieldTocShift = 3
	RegisterDiepintFieldTocMask  = 0x8
)

// GetToc Timeout condition
func (r *RegisterDiepintType) GetToc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldTocMask) != 0
}

// SetToc Timeout condition
func (r *RegisterDiepintType) SetToc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldTocMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldTocMask)
	}
}

const (
	RegisterDiepintFieldIttxfeShift = 4
	RegisterDiepintFieldIttxfeMask  = 0x10
)

// GetIttxfe IN token received when TxFIFO is empty
func (r *RegisterDiepintType) GetIttxfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldIttxfeMask) != 0
}

// SetIttxfe IN token received when TxFIFO is empty
func (r *RegisterDiepintType) SetIttxfe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldIttxfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldIttxfeMask)
	}
}

const (
	RegisterDiepintFieldInepnmShift = 5
	RegisterDiepintFieldInepnmMask  = 0x20
)

// GetInepnm IN token received with EP mismatch
func (r *RegisterDiepintType) GetInepnm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldInepnmMask) != 0
}

// SetInepnm IN token received with EP mismatch
func (r *RegisterDiepintType) SetInepnm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldInepnmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldInepnmMask)
	}
}

const (
	RegisterDiepintFieldInepneShift = 6
	RegisterDiepintFieldInepneMask  = 0x40
)

// GetInepne IN endpoint NAK effective
func (r *RegisterDiepintType) GetInepne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldInepneMask) != 0
}

// SetInepne IN endpoint NAK effective
func (r *RegisterDiepintType) SetInepne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldInepneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldInepneMask)
	}
}

const (
	RegisterDiepintFieldTxfeShift = 7
	RegisterDiepintFieldTxfeMask  = 0x80
)

// GetTxfe Transmit FIFO empty
func (r *RegisterDiepintType) GetTxfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldTxfeMask) != 0
}

const (
	RegisterDiepintFieldTxfifoudrnShift = 8
	RegisterDiepintFieldTxfifoudrnMask  = 0x100
)

// GetTxfifoudrn Transmit Fifo Underrun
func (r *RegisterDiepintType) GetTxfifoudrn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldTxfifoudrnMask) != 0
}

// SetTxfifoudrn Transmit Fifo Underrun
func (r *RegisterDiepintType) SetTxfifoudrn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldTxfifoudrnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldTxfifoudrnMask)
	}
}

const (
	RegisterDiepintFieldBnaShift = 9
	RegisterDiepintFieldBnaMask  = 0x200
)

// GetBna Buffer not available interrupt
func (r *RegisterDiepintType) GetBna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldBnaMask) != 0
}

// SetBna Buffer not available interrupt
func (r *RegisterDiepintType) SetBna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldBnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldBnaMask)
	}
}

const (
	RegisterDiepintFieldPktdrpstsShift = 11
	RegisterDiepintFieldPktdrpstsMask  = 0x800
)

// GetPktdrpsts Packet dropped status
func (r *RegisterDiepintType) GetPktdrpsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldPktdrpstsMask) != 0
}

// SetPktdrpsts Packet dropped status
func (r *RegisterDiepintType) SetPktdrpsts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldPktdrpstsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldPktdrpstsMask)
	}
}

const (
	RegisterDiepintFieldBerrShift = 12
	RegisterDiepintFieldBerrMask  = 0x1000
)

// GetBerr Babble error interrupt
func (r *RegisterDiepintType) GetBerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldBerrMask) != 0
}

// SetBerr Babble error interrupt
func (r *RegisterDiepintType) SetBerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldBerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldBerrMask)
	}
}

const (
	RegisterDiepintFieldNakShift = 13
	RegisterDiepintFieldNakMask  = 0x2000
)

// GetNak NAK interrupt
func (r *RegisterDiepintType) GetNak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepintFieldNakMask) != 0
}

// SetNak NAK interrupt
func (r *RegisterDiepintType) SetNak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepintFieldNakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepintFieldNakMask)
	}
}

// RegisterDieptsizType OTG device IN endpoint transfer size register
type RegisterDieptsizType uint32

func (r *RegisterDieptsizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsizFieldXfrsizShift = 0
	RegisterDieptsizFieldXfrsizMask  = 0x7ffff
)

// GetXfrsiz Transfer size
func (r *RegisterDieptsizType) GetXfrsiz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsizFieldXfrsizMask) >> RegisterDieptsizFieldXfrsizShift)
}

// SetXfrsiz Transfer size
func (r *RegisterDieptsizType) SetXfrsiz(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsizFieldXfrsizMask)|(uint32(value)<<RegisterDieptsizFieldXfrsizShift))
}

const (
	RegisterDieptsizFieldPktcntShift = 19
	RegisterDieptsizFieldPktcntMask  = 0x1ff80000
)

// GetPktcnt Packet count
func (r *RegisterDieptsizType) GetPktcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsizFieldPktcntMask) >> RegisterDieptsizFieldPktcntShift)
}

// SetPktcnt Packet count
func (r *RegisterDieptsizType) SetPktcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsizFieldPktcntMask)|(uint32(value)<<RegisterDieptsizFieldPktcntShift))
}

const (
	RegisterDieptsizFieldMcntShift = 29
	RegisterDieptsizFieldMcntMask  = 0x60000000
)

// GetMcnt Multi count
func (r *RegisterDieptsizType) GetMcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsizFieldMcntMask) >> RegisterDieptsizFieldMcntShift)
}

// SetMcnt Multi count
func (r *RegisterDieptsizType) SetMcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsizFieldMcntMask)|(uint32(value)<<RegisterDieptsizFieldMcntShift))
}

// RegisterDiepdmaType OTG device IN endpoint DMA address register
type RegisterDiepdmaType uint32

func (r *RegisterDiepdmaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmaFieldDmaaddrShift = 0
	RegisterDiepdmaFieldDmaaddrMask  = 0xffffffff
)

// GetDmaaddr DMA address
func (r *RegisterDiepdmaType) GetDmaaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmaFieldDmaaddrMask) >> RegisterDiepdmaFieldDmaaddrShift)
}

// SetDmaaddr DMA address
func (r *RegisterDiepdmaType) SetDmaaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdmaFieldDmaaddrMask)|(uint32(value)<<RegisterDiepdmaFieldDmaaddrShift))
}

// RegisterDtxfstsType OTG device IN endpoint transmit FIFO status register
type RegisterDtxfstsType uint32

func (r *RegisterDtxfstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfstsFieldIneptfsavShift = 0
	RegisterDtxfstsFieldIneptfsavMask  = 0xffff
)

// GetIneptfsav IN endpoint TxFIFO space available
func (r *RegisterDtxfstsType) GetIneptfsav() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfstsFieldIneptfsavMask) >> RegisterDtxfstsFieldIneptfsavShift)
}

// RegisterDoepctlType OTG device OUT endpoint control register
type RegisterDoepctlType uint32

func (r *RegisterDoepctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctlFieldMpsizShift = 0
	RegisterDoepctlFieldMpsizMask  = 0x7ff
)

// GetMpsiz Maximum packet size
func (r *RegisterDoepctlType) GetMpsiz() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldMpsizMask) >> RegisterDoepctlFieldMpsizShift)
}

// SetMpsiz Maximum packet size
func (r *RegisterDoepctlType) SetMpsiz(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldMpsizMask)|(uint32(value)<<RegisterDoepctlFieldMpsizShift))
}

const (
	RegisterDoepctlFieldUsbaepShift = 15
	RegisterDoepctlFieldUsbaepMask  = 0x8000
)

// GetUsbaep USB active endpoint
func (r *RegisterDoepctlType) GetUsbaep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldUsbaepMask) != 0
}

// SetUsbaep USB active endpoint
func (r *RegisterDoepctlType) SetUsbaep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldUsbaepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldUsbaepMask)
	}
}

const (
	RegisterDoepctlFieldEonumdpidShift = 16
	RegisterDoepctlFieldEonumdpidMask  = 0x10000
)

// GetEonumdpid Even odd frame/Endpoint data PID
func (r *RegisterDoepctlType) GetEonumdpid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldEonumdpidMask) != 0
}

const (
	RegisterDoepctlFieldNakstsShift = 17
	RegisterDoepctlFieldNakstsMask  = 0x20000
)

// GetNaksts NAK status
func (r *RegisterDoepctlType) GetNaksts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldNakstsMask) != 0
}

const (
	RegisterDoepctlFieldEptypShift = 18
	RegisterDoepctlFieldEptypMask  = 0xc0000
)

// GetEptyp Endpoint type
func (r *RegisterDoepctlType) GetEptyp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldEptypMask) >> RegisterDoepctlFieldEptypShift)
}

// SetEptyp Endpoint type
func (r *RegisterDoepctlType) SetEptyp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldEptypMask)|(uint32(value)<<RegisterDoepctlFieldEptypShift))
}

const (
	RegisterDoepctlFieldSnpmShift = 20
	RegisterDoepctlFieldSnpmMask  = 0x100000
)

// GetSnpm Snoop mode
func (r *RegisterDoepctlType) GetSnpm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldSnpmMask) != 0
}

// SetSnpm Snoop mode
func (r *RegisterDoepctlType) SetSnpm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldSnpmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldSnpmMask)
	}
}

const (
	RegisterDoepctlFieldStallShift = 21
	RegisterDoepctlFieldStallMask  = 0x200000
)

// GetStall STALL handshake
func (r *RegisterDoepctlType) GetStall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldStallMask) != 0
}

// SetStall STALL handshake
func (r *RegisterDoepctlType) SetStall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldStallMask)
	}
}

const (
	RegisterDoepctlFieldCnakShift = 26
	RegisterDoepctlFieldCnakMask  = 0x4000000
)

// SetCnak Clear NAK
func (r *RegisterDoepctlType) SetCnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldCnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldCnakMask)
	}
}

const (
	RegisterDoepctlFieldSnakShift = 27
	RegisterDoepctlFieldSnakMask  = 0x8000000
)

// SetSnak Set NAK
func (r *RegisterDoepctlType) SetSnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldSnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldSnakMask)
	}
}

const (
	RegisterDoepctlFieldSd0pidsevnfrmShift = 28
	RegisterDoepctlFieldSd0pidsevnfrmMask  = 0x10000000
)

// SetSd0pidsevnfrm Set DATA0 PID/Set even frame
func (r *RegisterDoepctlType) SetSd0pidsevnfrm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldSd0pidsevnfrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldSd0pidsevnfrmMask)
	}
}

const (
	RegisterDoepctlFieldSoddfrmShift = 29
	RegisterDoepctlFieldSoddfrmMask  = 0x20000000
)

// SetSoddfrm Set odd frame
func (r *RegisterDoepctlType) SetSoddfrm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldSoddfrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldSoddfrmMask)
	}
}

const (
	RegisterDoepctlFieldEpdisShift = 30
	RegisterDoepctlFieldEpdisMask  = 0x40000000
)

// GetEpdis Endpoint disable
func (r *RegisterDoepctlType) GetEpdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldEpdisMask) != 0
}

// SetEpdis Endpoint disable
func (r *RegisterDoepctlType) SetEpdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldEpdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldEpdisMask)
	}
}

const (
	RegisterDoepctlFieldEpenaShift = 31
	RegisterDoepctlFieldEpenaMask  = 0x80000000
)

// GetEpena Endpoint enable
func (r *RegisterDoepctlType) GetEpena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctlFieldEpenaMask) != 0
}

// SetEpena Endpoint enable
func (r *RegisterDoepctlType) SetEpena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctlFieldEpenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctlFieldEpenaMask)
	}
}

// RegisterDoepintType OTG device OUT endpoint interrupt register
type RegisterDoepintType uint32

func (r *RegisterDoepintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepintFieldXfrcShift = 0
	RegisterDoepintFieldXfrcMask  = 0x1
)

// GetXfrc Transfer completed interrupt
func (r *RegisterDoepintType) GetXfrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldXfrcMask) != 0
}

// SetXfrc Transfer completed interrupt
func (r *RegisterDoepintType) SetXfrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldXfrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldXfrcMask)
	}
}

const (
	RegisterDoepintFieldEpdisdShift = 1
	RegisterDoepintFieldEpdisdMask  = 0x2
)

// GetEpdisd Endpoint disabled interrupt
func (r *RegisterDoepintType) GetEpdisd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldEpdisdMask) != 0
}

// SetEpdisd Endpoint disabled interrupt
func (r *RegisterDoepintType) SetEpdisd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldEpdisdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldEpdisdMask)
	}
}

const (
	RegisterDoepintFieldStupShift = 3
	RegisterDoepintFieldStupMask  = 0x8
)

// GetStup SETUP phase done
func (r *RegisterDoepintType) GetStup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldStupMask) != 0
}

// SetStup SETUP phase done
func (r *RegisterDoepintType) SetStup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldStupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldStupMask)
	}
}

const (
	RegisterDoepintFieldOtepdisShift = 4
	RegisterDoepintFieldOtepdisMask  = 0x10
)

// GetOtepdis OUT token received when endpoint disabled
func (r *RegisterDoepintType) GetOtepdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldOtepdisMask) != 0
}

// SetOtepdis OUT token received when endpoint disabled
func (r *RegisterDoepintType) SetOtepdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldOtepdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldOtepdisMask)
	}
}

const (
	RegisterDoepintFieldStsphsrxShift = 5
	RegisterDoepintFieldStsphsrxMask  = 0x20
)

// GetStsphsrx Status phase received for control write
func (r *RegisterDoepintType) GetStsphsrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldStsphsrxMask) != 0
}

// SetStsphsrx Status phase received for control write
func (r *RegisterDoepintType) SetStsphsrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldStsphsrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldStsphsrxMask)
	}
}

const (
	RegisterDoepintFieldB2bstupShift = 6
	RegisterDoepintFieldB2bstupMask  = 0x40
)

// GetB2bstup Back-to-back SETUP packets received
func (r *RegisterDoepintType) GetB2bstup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldB2bstupMask) != 0
}

// SetB2bstup Back-to-back SETUP packets received
func (r *RegisterDoepintType) SetB2bstup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldB2bstupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldB2bstupMask)
	}
}

const (
	RegisterDoepintFieldNyetShift = 14
	RegisterDoepintFieldNyetMask  = 0x4000
)

// GetNyet NYET interrupt
func (r *RegisterDoepintType) GetNyet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepintFieldNyetMask) != 0
}

// SetNyet NYET interrupt
func (r *RegisterDoepintType) SetNyet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepintFieldNyetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepintFieldNyetMask)
	}
}

// RegisterDoeptsizType OTG device OUT endpoint transfer size register
type RegisterDoeptsizType uint32

func (r *RegisterDoeptsizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsizFieldXfrsizShift = 0
	RegisterDoeptsizFieldXfrsizMask  = 0x7ffff
)

// GetXfrsiz Transfer size
func (r *RegisterDoeptsizType) GetXfrsiz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsizFieldXfrsizMask) >> RegisterDoeptsizFieldXfrsizShift)
}

// SetXfrsiz Transfer size
func (r *RegisterDoeptsizType) SetXfrsiz(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsizFieldXfrsizMask)|(uint32(value)<<RegisterDoeptsizFieldXfrsizShift))
}

const (
	RegisterDoeptsizFieldPktcntShift = 19
	RegisterDoeptsizFieldPktcntMask  = 0x1ff80000
)

// GetPktcnt Packet count
func (r *RegisterDoeptsizType) GetPktcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsizFieldPktcntMask) >> RegisterDoeptsizFieldPktcntShift)
}

// SetPktcnt Packet count
func (r *RegisterDoeptsizType) SetPktcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsizFieldPktcntMask)|(uint32(value)<<RegisterDoeptsizFieldPktcntShift))
}

const (
	RegisterDoeptsizFieldRxdpidstupcntShift = 29
	RegisterDoeptsizFieldRxdpidstupcntMask  = 0x60000000
)

// GetRxdpidstupcnt Received data PID/SETUP packet count
func (r *RegisterDoeptsizType) GetRxdpidstupcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsizFieldRxdpidstupcntMask) >> RegisterDoeptsizFieldRxdpidstupcntShift)
}

// SetRxdpidstupcnt Received data PID/SETUP packet count
func (r *RegisterDoeptsizType) SetRxdpidstupcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsizFieldRxdpidstupcntMask)|(uint32(value)<<RegisterDoeptsizFieldRxdpidstupcntShift))
}

// RegisterDoepdmaType OTG device OUT endpoint DMA address register
type RegisterDoepdmaType uint32

func (r *RegisterDoepdmaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmaFieldDmaaddrShift = 0
	RegisterDoepdmaFieldDmaaddrMask  = 0xffffffff
)

// GetDmaaddr DMA address
func (r *RegisterDoepdmaType) GetDmaaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmaFieldDmaaddrMask) >> RegisterDoepdmaFieldDmaaddrShift)
}

// SetDmaaddr DMA address
func (r *RegisterDoepdmaType) SetDmaaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmaFieldDmaaddrMask)|(uint32(value)<<RegisterDoepdmaFieldDmaaddrShift))
}
