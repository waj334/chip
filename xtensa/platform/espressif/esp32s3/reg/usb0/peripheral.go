//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package usb0

import (
	"unsafe"
	"volatile"
)

var (
	Usb0 = (*_usb0)(unsafe.Pointer(uintptr(0x60080000)))
)

type _usb0 struct {
	Gotgctl    RegisterGotgctlType
	Gotgint    RegisterGotgintType
	Gahbcfg    RegisterGahbcfgType
	Gusbcfg    RegisterGusbcfgType
	Grstctl    RegisterGrstctlType
	Gintsts    RegisterGintstsType
	Gintmsk    RegisterGintmskType
	Grxstsr    RegisterGrxstsrType
	Grxstsp    RegisterGrxstspType
	Grxfsiz    RegisterGrxfsizType
	Gnptxfsiz  RegisterGnptxfsizType
	Gnptxsts   RegisterGnptxstsType
	_          [16]byte
	Gsnpsid    RegisterGsnpsidType
	Ghwcfg1    RegisterGhwcfg1Type
	Ghwcfg2    RegisterGhwcfg2Type
	Ghwcfg3    RegisterGhwcfg3Type
	Ghwcfg4    RegisterGhwcfg4Type
	_          [8]byte
	Gdfifocfg  RegisterGdfifocfgType
	_          [160]byte
	Hptxfsiz   RegisterHptxfsizType
	Dieptxf1   RegisterDieptxf1Type
	Dieptxf2   RegisterDieptxf2Type
	Dieptxf3   RegisterDieptxf3Type
	Dieptxf4   RegisterDieptxf4Type
	_          [748]byte
	Hcfg       RegisterHcfgType
	Hfir       RegisterHfirType
	Hfnum      RegisterHfnumType
	_          [4]byte
	Hptxsts    RegisterHptxstsType
	Haint      RegisterHaintType
	Haintmsk   RegisterHaintmskType
	Hflbaddr   RegisterHflbaddrType
	_          [32]byte
	Hprt       RegisterHprtType
	_          [188]byte
	Hcchar0    RegisterHcchar0Type
	_          [4]byte
	Hcint0     RegisterHcint0Type
	Hcintmsk0  RegisterHcintmsk0Type
	Hctsiz0    RegisterHctsiz0Type
	Hcdma0     RegisterHcdma0Type
	_          [4]byte
	Hcdmab0    RegisterHcdmab0Type
	Hcchar1    RegisterHcchar1Type
	_          [4]byte
	Hcint1     RegisterHcint1Type
	Hcintmsk1  RegisterHcintmsk1Type
	Hctsiz1    RegisterHctsiz1Type
	Hcdma1     RegisterHcdma1Type
	_          [4]byte
	Hcdmab1    RegisterHcdmab1Type
	Hcchar2    RegisterHcchar2Type
	_          [4]byte
	Hcint2     RegisterHcint2Type
	Hcintmsk2  RegisterHcintmsk2Type
	Hctsiz2    RegisterHctsiz2Type
	Hcdma2     RegisterHcdma2Type
	_          [4]byte
	Hcdmab2    RegisterHcdmab2Type
	Hcchar3    RegisterHcchar3Type
	_          [4]byte
	Hcint3     RegisterHcint3Type
	Hcintmsk3  RegisterHcintmsk3Type
	Hctsiz3    RegisterHctsiz3Type
	Hcdma3     RegisterHcdma3Type
	_          [4]byte
	Hcdmab3    RegisterHcdmab3Type
	Hcchar4    RegisterHcchar4Type
	_          [4]byte
	Hcint4     RegisterHcint4Type
	Hcintmsk4  RegisterHcintmsk4Type
	Hctsiz4    RegisterHctsiz4Type
	Hcdma4     RegisterHcdma4Type
	_          [4]byte
	Hcdmab4    RegisterHcdmab4Type
	Hcchar5    RegisterHcchar5Type
	_          [4]byte
	Hcint5     RegisterHcint5Type
	Hcintmsk5  RegisterHcintmsk5Type
	Hctsiz5    RegisterHctsiz5Type
	Hcdma5     RegisterHcdma5Type
	_          [4]byte
	Hcdmab5    RegisterHcdmab5Type
	Hcchar6    RegisterHcchar6Type
	_          [4]byte
	Hcint6     RegisterHcint6Type
	Hcintmsk6  RegisterHcintmsk6Type
	Hctsiz6    RegisterHctsiz6Type
	Hcdma6     RegisterHcdma6Type
	_          [4]byte
	Hcdmab6    RegisterHcdmab6Type
	Hcchar7    RegisterHcchar7Type
	_          [4]byte
	Hcint7     RegisterHcint7Type
	Hcintmsk7  RegisterHcintmsk7Type
	Hctsiz7    RegisterHctsiz7Type
	Hcdma7     RegisterHcdma7Type
	_          [4]byte
	Hcdmab7    RegisterHcdmab7Type
	_          [512]byte
	Dcfg       RegisterDcfgType
	Dctl       RegisterDctlType
	Dsts       RegisterDstsType
	_          [4]byte
	Diepmsk    RegisterDiepmskType
	Doepmsk    RegisterDoepmskType
	Daint      RegisterDaintType
	Daintmsk   RegisterDaintmskType
	_          [8]byte
	Dvbusdis   RegisterDvbusdisType
	Dvbuspulse RegisterDvbuspulseType
	Dthrctl    RegisterDthrctlType
	Diepempmsk RegisterDiepempmskType
	_          [200]byte
	Diepctl0   RegisterDiepctl0Type
	_          [4]byte
	Diepint0   RegisterDiepint0Type
	_          [4]byte
	Dieptsiz0  RegisterDieptsiz0Type
	Diepdma0   RegisterDiepdma0Type
	Dtxfsts0   RegisterDtxfsts0Type
	Diepdmab0  RegisterDiepdmab0Type
	Diepctl1   RegisterDiepctl1Type
	_          [4]byte
	Diepint1   RegisterDiepint1Type
	_          [4]byte
	Dieptsiz1  RegisterDieptsiz1Type
	Diepdma1   RegisterDiepdma1Type
	Dtxfsts1   RegisterDtxfsts1Type
	Diepdmab1  RegisterDiepdmab1Type
	Diepctl2   RegisterDiepctl2Type
	_          [4]byte
	Diepint2   RegisterDiepint2Type
	_          [4]byte
	Dieptsiz2  RegisterDieptsiz2Type
	Diepdma2   RegisterDiepdma2Type
	Dtxfsts2   RegisterDtxfsts2Type
	Diepdmab2  RegisterDiepdmab2Type
	Diepctl3   RegisterDiepctl3Type
	_          [4]byte
	Diepint3   RegisterDiepint3Type
	_          [4]byte
	Dieptsiz3  RegisterDieptsiz3Type
	Diepdma3   RegisterDiepdma3Type
	Dtxfsts3   RegisterDtxfsts3Type
	Diepdmab3  RegisterDiepdmab3Type
	Diepctl4   RegisterDiepctl4Type
	_          [4]byte
	Diepint4   RegisterDiepint4Type
	_          [4]byte
	Dieptsiz4  RegisterDieptsiz4Type
	Diepdma4   RegisterDiepdma4Type
	Dtxfsts4   RegisterDtxfsts4Type
	Diepdmab4  RegisterDiepdmab4Type
	Diepctl5   RegisterDiepctl5Type
	_          [4]byte
	Diepint5   RegisterDiepint5Type
	_          [4]byte
	Dieptsiz5  RegisterDieptsiz5Type
	Diepdma5   RegisterDiepdma5Type
	Dtxfsts5   RegisterDtxfsts5Type
	Diepdmab5  RegisterDiepdmab5Type
	Diepctl6   RegisterDiepctl6Type
	_          [4]byte
	Diepint6   RegisterDiepint6Type
	_          [4]byte
	Dieptsiz6  RegisterDieptsiz6Type
	Diepdma6   RegisterDiepdma6Type
	Dtxfsts6   RegisterDtxfsts6Type
	Diepdmab6  RegisterDiepdmab6Type
	_          [288]byte
	Doepctl0   RegisterDoepctl0Type
	_          [4]byte
	Doepint0   RegisterDoepint0Type
	_          [4]byte
	Doeptsiz0  RegisterDoeptsiz0Type
	Doepdma0   RegisterDoepdma0Type
	_          [4]byte
	Doepdmab0  RegisterDoepdmab0Type
	Doepctl1   RegisterDoepctl1Type
	_          [4]byte
	Doepint1   RegisterDoepint1Type
	_          [4]byte
	Doeptsiz1  RegisterDoeptsiz1Type
	Doepdma1   RegisterDoepdma1Type
	_          [4]byte
	Doepdmab1  RegisterDoepdmab1Type
	Doepctl2   RegisterDoepctl2Type
	_          [4]byte
	Doepint2   RegisterDoepint2Type
	_          [4]byte
	Doeptsiz2  RegisterDoeptsiz2Type
	Doepdma2   RegisterDoepdma2Type
	_          [4]byte
	Doepdmab2  RegisterDoepdmab2Type
	Doepctl3   RegisterDoepctl3Type
	_          [4]byte
	Doepint3   RegisterDoepint3Type
	_          [4]byte
	Doeptsiz3  RegisterDoeptsiz3Type
	Doepdma3   RegisterDoepdma3Type
	_          [4]byte
	Doepdmab3  RegisterDoepdmab3Type
	Doepctl4   RegisterDoepctl4Type
	_          [4]byte
	Doepint4   RegisterDoepint4Type
	_          [4]byte
	Doeptsiz4  RegisterDoeptsiz4Type
	Doepdma4   RegisterDoepdma4Type
	_          [4]byte
	Doepdmab4  RegisterDoepdmab4Type
	Doepctl5   RegisterDoepctl5Type
	_          [4]byte
	Doepint5   RegisterDoepint5Type
	_          [4]byte
	Doeptsiz5  RegisterDoeptsiz5Type
	Doepdma5   RegisterDoepdma5Type
	_          [4]byte
	Doepdmab5  RegisterDoepdmab5Type
	Doepctl6   RegisterDoepctl6Type
	_          [4]byte
	Doepint6   RegisterDoepint6Type
	_          [4]byte
	Doeptsiz6  RegisterDoeptsiz6Type
	Doepdma6   RegisterDoepdma6Type
	_          [4]byte
	Doepdmab6  RegisterDoepdmab6Type
	_          [544]byte
	Pcgcctl    RegisterPcgcctlType
}

type RegisterGotgctlType uint32

func (r *RegisterGotgctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGotgctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGotgctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGotgctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGotgctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGotgctlFieldSesreqscsShift = 0
	RegisterGotgctlFieldSesreqscsMask  = 0x1
)

func (r *RegisterGotgctlType) GetSesreqscs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldSesreqscsMask) != 0
}

const (
	RegisterGotgctlFieldSesreqShift = 1
	RegisterGotgctlFieldSesreqMask  = 0x2
)

func (r *RegisterGotgctlType) GetSesreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldSesreqMask) != 0
}

func (r *RegisterGotgctlType) SetSesreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldSesreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldSesreqMask)
	}
}

const (
	RegisterGotgctlFieldVbvalidovenShift = 2
	RegisterGotgctlFieldVbvalidovenMask  = 0x4
)

func (r *RegisterGotgctlType) GetVbvalidoven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldVbvalidovenMask) != 0
}

func (r *RegisterGotgctlType) SetVbvalidoven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldVbvalidovenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldVbvalidovenMask)
	}
}

const (
	RegisterGotgctlFieldVbvalidovvalShift = 3
	RegisterGotgctlFieldVbvalidovvalMask  = 0x8
)

func (r *RegisterGotgctlType) GetVbvalidovval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldVbvalidovvalMask) != 0
}

func (r *RegisterGotgctlType) SetVbvalidovval(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldVbvalidovvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldVbvalidovvalMask)
	}
}

const (
	RegisterGotgctlFieldAvalidovenShift = 4
	RegisterGotgctlFieldAvalidovenMask  = 0x10
)

func (r *RegisterGotgctlType) GetAvalidoven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldAvalidovenMask) != 0
}

func (r *RegisterGotgctlType) SetAvalidoven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldAvalidovenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldAvalidovenMask)
	}
}

const (
	RegisterGotgctlFieldAvalidovvalShift = 5
	RegisterGotgctlFieldAvalidovvalMask  = 0x20
)

func (r *RegisterGotgctlType) GetAvalidovval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldAvalidovvalMask) != 0
}

func (r *RegisterGotgctlType) SetAvalidovval(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldAvalidovvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldAvalidovvalMask)
	}
}

const (
	RegisterGotgctlFieldBvalidovenShift = 6
	RegisterGotgctlFieldBvalidovenMask  = 0x40
)

func (r *RegisterGotgctlType) GetBvalidoven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldBvalidovenMask) != 0
}

func (r *RegisterGotgctlType) SetBvalidoven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldBvalidovenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldBvalidovenMask)
	}
}

const (
	RegisterGotgctlFieldBvalidovvalShift = 7
	RegisterGotgctlFieldBvalidovvalMask  = 0x80
)

func (r *RegisterGotgctlType) GetBvalidovval() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldBvalidovvalMask) != 0
}

func (r *RegisterGotgctlType) SetBvalidovval(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldBvalidovvalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldBvalidovvalMask)
	}
}

const (
	RegisterGotgctlFieldHstnegscsShift = 8
	RegisterGotgctlFieldHstnegscsMask  = 0x100
)

func (r *RegisterGotgctlType) GetHstnegscs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldHstnegscsMask) != 0
}

const (
	RegisterGotgctlFieldHnpreqShift = 9
	RegisterGotgctlFieldHnpreqMask  = 0x200
)

func (r *RegisterGotgctlType) GetHnpreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldHnpreqMask) != 0
}

func (r *RegisterGotgctlType) SetHnpreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldHnpreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldHnpreqMask)
	}
}

const (
	RegisterGotgctlFieldHstsethnpenShift = 10
	RegisterGotgctlFieldHstsethnpenMask  = 0x400
)

func (r *RegisterGotgctlType) GetHstsethnpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldHstsethnpenMask) != 0
}

func (r *RegisterGotgctlType) SetHstsethnpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldHstsethnpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldHstsethnpenMask)
	}
}

const (
	RegisterGotgctlFieldDevhnpenShift = 11
	RegisterGotgctlFieldDevhnpenMask  = 0x800
)

func (r *RegisterGotgctlType) GetDevhnpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldDevhnpenMask) != 0
}

func (r *RegisterGotgctlType) SetDevhnpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldDevhnpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldDevhnpenMask)
	}
}

const (
	RegisterGotgctlFieldEhenShift = 12
	RegisterGotgctlFieldEhenMask  = 0x1000
)

func (r *RegisterGotgctlType) GetEhen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldEhenMask) != 0
}

func (r *RegisterGotgctlType) SetEhen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldEhenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldEhenMask)
	}
}

const (
	RegisterGotgctlFieldDbncefltrbypassShift = 15
	RegisterGotgctlFieldDbncefltrbypassMask  = 0x8000
)

func (r *RegisterGotgctlType) GetDbncefltrbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldDbncefltrbypassMask) != 0
}

func (r *RegisterGotgctlType) SetDbncefltrbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldDbncefltrbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldDbncefltrbypassMask)
	}
}

const (
	RegisterGotgctlFieldConidstsShift = 16
	RegisterGotgctlFieldConidstsMask  = 0x10000
)

func (r *RegisterGotgctlType) GetConidsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldConidstsMask) != 0
}

const (
	RegisterGotgctlFieldDbnctimeShift = 17
	RegisterGotgctlFieldDbnctimeMask  = 0x20000
)

func (r *RegisterGotgctlType) GetDbnctime() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldDbnctimeMask) != 0
}

const (
	RegisterGotgctlFieldAsesvldShift = 18
	RegisterGotgctlFieldAsesvldMask  = 0x40000
)

func (r *RegisterGotgctlType) GetAsesvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldAsesvldMask) != 0
}

const (
	RegisterGotgctlFieldBsesvldShift = 19
	RegisterGotgctlFieldBsesvldMask  = 0x80000
)

func (r *RegisterGotgctlType) GetBsesvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldBsesvldMask) != 0
}

const (
	RegisterGotgctlFieldOtgverShift = 20
	RegisterGotgctlFieldOtgverMask  = 0x100000
)

func (r *RegisterGotgctlType) GetOtgver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldOtgverMask) != 0
}

func (r *RegisterGotgctlType) SetOtgver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgctlFieldOtgverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgctlFieldOtgverMask)
	}
}

const (
	RegisterGotgctlFieldCurmodShift = 21
	RegisterGotgctlFieldCurmodMask  = 0x200000
)

func (r *RegisterGotgctlType) GetCurmod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgctlFieldCurmodMask) != 0
}

type RegisterGotgintType uint32

func (r *RegisterGotgintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGotgintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGotgintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGotgintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGotgintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGotgintFieldSesenddetShift = 2
	RegisterGotgintFieldSesenddetMask  = 0x4
)

func (r *RegisterGotgintType) GetSesenddet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldSesenddetMask) != 0
}

func (r *RegisterGotgintType) SetSesenddet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldSesenddetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldSesenddetMask)
	}
}

const (
	RegisterGotgintFieldSesreqsucstschngShift = 8
	RegisterGotgintFieldSesreqsucstschngMask  = 0x100
)

func (r *RegisterGotgintType) GetSesreqsucstschng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldSesreqsucstschngMask) != 0
}

func (r *RegisterGotgintType) SetSesreqsucstschng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldSesreqsucstschngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldSesreqsucstschngMask)
	}
}

const (
	RegisterGotgintFieldHstnegsucstschngShift = 9
	RegisterGotgintFieldHstnegsucstschngMask  = 0x200
)

func (r *RegisterGotgintType) GetHstnegsucstschng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldHstnegsucstschngMask) != 0
}

func (r *RegisterGotgintType) SetHstnegsucstschng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldHstnegsucstschngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldHstnegsucstschngMask)
	}
}

const (
	RegisterGotgintFieldHstnegdetShift = 17
	RegisterGotgintFieldHstnegdetMask  = 0x20000
)

func (r *RegisterGotgintType) GetHstnegdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldHstnegdetMask) != 0
}

func (r *RegisterGotgintType) SetHstnegdet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldHstnegdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldHstnegdetMask)
	}
}

const (
	RegisterGotgintFieldAdevtoutchgShift = 18
	RegisterGotgintFieldAdevtoutchgMask  = 0x40000
)

func (r *RegisterGotgintType) GetAdevtoutchg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldAdevtoutchgMask) != 0
}

func (r *RegisterGotgintType) SetAdevtoutchg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldAdevtoutchgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldAdevtoutchgMask)
	}
}

const (
	RegisterGotgintFieldDbncedoneShift = 19
	RegisterGotgintFieldDbncedoneMask  = 0x80000
)

func (r *RegisterGotgintType) GetDbncedone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGotgintFieldDbncedoneMask) != 0
}

func (r *RegisterGotgintType) SetDbncedone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGotgintFieldDbncedoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGotgintFieldDbncedoneMask)
	}
}

type RegisterGahbcfgType uint32

func (r *RegisterGahbcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGahbcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGahbcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGahbcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGahbcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGahbcfgFieldGlbllntrmskShift = 0
	RegisterGahbcfgFieldGlbllntrmskMask  = 0x1
)

func (r *RegisterGahbcfgType) GetGlbllntrmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldGlbllntrmskMask) != 0
}

func (r *RegisterGahbcfgType) SetGlbllntrmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldGlbllntrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldGlbllntrmskMask)
	}
}

const (
	RegisterGahbcfgFieldHbstlenShift = 1
	RegisterGahbcfgFieldHbstlenMask  = 0x1e
)

func (r *RegisterGahbcfgType) GetHbstlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldHbstlenMask) >> RegisterGahbcfgFieldHbstlenShift)
}

func (r *RegisterGahbcfgType) SetHbstlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldHbstlenMask)|(uint32(value)<<RegisterGahbcfgFieldHbstlenShift))
}

const (
	RegisterGahbcfgFieldDmaenShift = 5
	RegisterGahbcfgFieldDmaenMask  = 0x20
)

func (r *RegisterGahbcfgType) GetDmaen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldDmaenMask) != 0
}

func (r *RegisterGahbcfgType) SetDmaen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldDmaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldDmaenMask)
	}
}

const (
	RegisterGahbcfgFieldNptxfemplvlShift = 7
	RegisterGahbcfgFieldNptxfemplvlMask  = 0x80
)

func (r *RegisterGahbcfgType) GetNptxfemplvl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldNptxfemplvlMask) != 0
}

func (r *RegisterGahbcfgType) SetNptxfemplvl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldNptxfemplvlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldNptxfemplvlMask)
	}
}

const (
	RegisterGahbcfgFieldPtxfemplvlShift = 8
	RegisterGahbcfgFieldPtxfemplvlMask  = 0x100
)

func (r *RegisterGahbcfgType) GetPtxfemplvl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldPtxfemplvlMask) != 0
}

func (r *RegisterGahbcfgType) SetPtxfemplvl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldPtxfemplvlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldPtxfemplvlMask)
	}
}

const (
	RegisterGahbcfgFieldRemmemsuppShift = 21
	RegisterGahbcfgFieldRemmemsuppMask  = 0x200000
)

func (r *RegisterGahbcfgType) GetRemmemsupp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldRemmemsuppMask) != 0
}

func (r *RegisterGahbcfgType) SetRemmemsupp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldRemmemsuppMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldRemmemsuppMask)
	}
}

const (
	RegisterGahbcfgFieldNotialldmawritShift = 22
	RegisterGahbcfgFieldNotialldmawritMask  = 0x400000
)

func (r *RegisterGahbcfgType) GetNotialldmawrit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldNotialldmawritMask) != 0
}

func (r *RegisterGahbcfgType) SetNotialldmawrit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldNotialldmawritMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldNotialldmawritMask)
	}
}

const (
	RegisterGahbcfgFieldAhbsingleShift = 23
	RegisterGahbcfgFieldAhbsingleMask  = 0x800000
)

func (r *RegisterGahbcfgType) GetAhbsingle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldAhbsingleMask) != 0
}

func (r *RegisterGahbcfgType) SetAhbsingle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldAhbsingleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldAhbsingleMask)
	}
}

const (
	RegisterGahbcfgFieldInvdescendianessShift = 24
	RegisterGahbcfgFieldInvdescendianessMask  = 0x1000000
)

func (r *RegisterGahbcfgType) GetInvdescendianess() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGahbcfgFieldInvdescendianessMask) != 0
}

func (r *RegisterGahbcfgType) SetInvdescendianess(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGahbcfgFieldInvdescendianessMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGahbcfgFieldInvdescendianessMask)
	}
}

type RegisterGusbcfgType uint32

func (r *RegisterGusbcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGusbcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGusbcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGusbcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGusbcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGusbcfgFieldToutcalShift = 0
	RegisterGusbcfgFieldToutcalMask  = 0x7
)

func (r *RegisterGusbcfgType) GetToutcal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldToutcalMask) >> RegisterGusbcfgFieldToutcalShift)
}

func (r *RegisterGusbcfgType) SetToutcal(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldToutcalMask)|(uint32(value)<<RegisterGusbcfgFieldToutcalShift))
}

const (
	RegisterGusbcfgFieldPhyifShift = 3
	RegisterGusbcfgFieldPhyifMask  = 0x8
)

func (r *RegisterGusbcfgType) GetPhyif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldPhyifMask) != 0
}

func (r *RegisterGusbcfgType) SetPhyif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldPhyifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldPhyifMask)
	}
}

const (
	RegisterGusbcfgFieldUlpiutmiselShift = 4
	RegisterGusbcfgFieldUlpiutmiselMask  = 0x10
)

func (r *RegisterGusbcfgType) GetUlpiutmisel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldUlpiutmiselMask) != 0
}

const (
	RegisterGusbcfgFieldFsintfShift = 5
	RegisterGusbcfgFieldFsintfMask  = 0x20
)

func (r *RegisterGusbcfgType) GetFsintf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldFsintfMask) != 0
}

func (r *RegisterGusbcfgType) SetFsintf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldFsintfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldFsintfMask)
	}
}

const (
	RegisterGusbcfgFieldPhyselShift = 6
	RegisterGusbcfgFieldPhyselMask  = 0x40
)

func (r *RegisterGusbcfgType) GetPhysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldPhyselMask) != 0
}

const (
	RegisterGusbcfgFieldSrpcapShift = 8
	RegisterGusbcfgFieldSrpcapMask  = 0x100
)

func (r *RegisterGusbcfgType) GetSrpcap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldSrpcapMask) != 0
}

func (r *RegisterGusbcfgType) SetSrpcap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldSrpcapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldSrpcapMask)
	}
}

const (
	RegisterGusbcfgFieldHnpcapShift = 9
	RegisterGusbcfgFieldHnpcapMask  = 0x200
)

func (r *RegisterGusbcfgType) GetHnpcap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldHnpcapMask) != 0
}

func (r *RegisterGusbcfgType) SetHnpcap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldHnpcapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldHnpcapMask)
	}
}

const (
	RegisterGusbcfgFieldUsbtrdtimShift = 10
	RegisterGusbcfgFieldUsbtrdtimMask  = 0x3c00
)

func (r *RegisterGusbcfgType) GetUsbtrdtim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldUsbtrdtimMask) >> RegisterGusbcfgFieldUsbtrdtimShift)
}

func (r *RegisterGusbcfgType) SetUsbtrdtim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldUsbtrdtimMask)|(uint32(value)<<RegisterGusbcfgFieldUsbtrdtimShift))
}

const (
	RegisterGusbcfgFieldTermseldlpulseShift = 22
	RegisterGusbcfgFieldTermseldlpulseMask  = 0x400000
)

func (r *RegisterGusbcfgType) GetTermseldlpulse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldTermseldlpulseMask) != 0
}

func (r *RegisterGusbcfgType) SetTermseldlpulse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldTermseldlpulseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldTermseldlpulseMask)
	}
}

const (
	RegisterGusbcfgFieldTxenddelayShift = 28
	RegisterGusbcfgFieldTxenddelayMask  = 0x10000000
)

func (r *RegisterGusbcfgType) GetTxenddelay() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldTxenddelayMask) != 0
}

func (r *RegisterGusbcfgType) SetTxenddelay(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldTxenddelayMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldTxenddelayMask)
	}
}

const (
	RegisterGusbcfgFieldForcehstmodeShift = 29
	RegisterGusbcfgFieldForcehstmodeMask  = 0x20000000
)

func (r *RegisterGusbcfgType) GetForcehstmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldForcehstmodeMask) != 0
}

func (r *RegisterGusbcfgType) SetForcehstmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldForcehstmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldForcehstmodeMask)
	}
}

const (
	RegisterGusbcfgFieldForcedevmodeShift = 30
	RegisterGusbcfgFieldForcedevmodeMask  = 0x40000000
)

func (r *RegisterGusbcfgType) GetForcedevmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldForcedevmodeMask) != 0
}

func (r *RegisterGusbcfgType) SetForcedevmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldForcedevmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldForcedevmodeMask)
	}
}

const (
	RegisterGusbcfgFieldCorrupttxpktShift = 31
	RegisterGusbcfgFieldCorrupttxpktMask  = 0x80000000
)

func (r *RegisterGusbcfgType) GetCorrupttxpkt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGusbcfgFieldCorrupttxpktMask) != 0
}

func (r *RegisterGusbcfgType) SetCorrupttxpkt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGusbcfgFieldCorrupttxpktMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGusbcfgFieldCorrupttxpktMask)
	}
}

type RegisterGrstctlType uint32

func (r *RegisterGrstctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGrstctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGrstctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGrstctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGrstctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGrstctlFieldCsftrstShift = 0
	RegisterGrstctlFieldCsftrstMask  = 0x1
)

func (r *RegisterGrstctlType) GetCsftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldCsftrstMask) != 0
}

func (r *RegisterGrstctlType) SetCsftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGrstctlFieldCsftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldCsftrstMask)
	}
}

const (
	RegisterGrstctlFieldPiufssftrstShift = 1
	RegisterGrstctlFieldPiufssftrstMask  = 0x2
)

func (r *RegisterGrstctlType) GetPiufssftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldPiufssftrstMask) != 0
}

func (r *RegisterGrstctlType) SetPiufssftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGrstctlFieldPiufssftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldPiufssftrstMask)
	}
}

const (
	RegisterGrstctlFieldFrmcntrrstShift = 2
	RegisterGrstctlFieldFrmcntrrstMask  = 0x4
)

func (r *RegisterGrstctlType) GetFrmcntrrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldFrmcntrrstMask) != 0
}

func (r *RegisterGrstctlType) SetFrmcntrrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGrstctlFieldFrmcntrrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldFrmcntrrstMask)
	}
}

const (
	RegisterGrstctlFieldRxfflshShift = 4
	RegisterGrstctlFieldRxfflshMask  = 0x10
)

func (r *RegisterGrstctlType) GetRxfflsh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldRxfflshMask) != 0
}

func (r *RegisterGrstctlType) SetRxfflsh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGrstctlFieldRxfflshMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldRxfflshMask)
	}
}

const (
	RegisterGrstctlFieldTxfflshShift = 5
	RegisterGrstctlFieldTxfflshMask  = 0x20
)

func (r *RegisterGrstctlType) GetTxfflsh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldTxfflshMask) != 0
}

func (r *RegisterGrstctlType) SetTxfflsh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGrstctlFieldTxfflshMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldTxfflshMask)
	}
}

const (
	RegisterGrstctlFieldTxfnumShift = 6
	RegisterGrstctlFieldTxfnumMask  = 0x7c0
)

func (r *RegisterGrstctlType) GetTxfnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldTxfnumMask) >> RegisterGrstctlFieldTxfnumShift)
}

func (r *RegisterGrstctlType) SetTxfnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGrstctlFieldTxfnumMask)|(uint32(value)<<RegisterGrstctlFieldTxfnumShift))
}

const (
	RegisterGrstctlFieldDmareqShift = 30
	RegisterGrstctlFieldDmareqMask  = 0x40000000
)

func (r *RegisterGrstctlType) GetDmareq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldDmareqMask) != 0
}

const (
	RegisterGrstctlFieldAhbidleShift = 31
	RegisterGrstctlFieldAhbidleMask  = 0x80000000
)

func (r *RegisterGrstctlType) GetAhbidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGrstctlFieldAhbidleMask) != 0
}

type RegisterGintstsType uint32

func (r *RegisterGintstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGintstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGintstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGintstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGintstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGintstsFieldCurmodintShift = 0
	RegisterGintstsFieldCurmodintMask  = 0x1
)

func (r *RegisterGintstsType) GetCurmodint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldCurmodintMask) != 0
}

const (
	RegisterGintstsFieldModemisShift = 1
	RegisterGintstsFieldModemisMask  = 0x2
)

func (r *RegisterGintstsType) GetModemis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldModemisMask) != 0
}

func (r *RegisterGintstsType) SetModemis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldModemisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldModemisMask)
	}
}

const (
	RegisterGintstsFieldOtgintShift = 2
	RegisterGintstsFieldOtgintMask  = 0x4
)

func (r *RegisterGintstsType) GetOtgint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldOtgintMask) != 0
}

const (
	RegisterGintstsFieldSofShift = 3
	RegisterGintstsFieldSofMask  = 0x8
)

func (r *RegisterGintstsType) GetSof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldSofMask) != 0
}

func (r *RegisterGintstsType) SetSof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldSofMask)
	}
}

const (
	RegisterGintstsFieldRxflviShift = 4
	RegisterGintstsFieldRxflviMask  = 0x10
)

func (r *RegisterGintstsType) GetRxflvi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldRxflviMask) != 0
}

const (
	RegisterGintstsFieldNptxfempShift = 5
	RegisterGintstsFieldNptxfempMask  = 0x20
)

func (r *RegisterGintstsType) GetNptxfemp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldNptxfempMask) != 0
}

const (
	RegisterGintstsFieldGinnakeffShift = 6
	RegisterGintstsFieldGinnakeffMask  = 0x40
)

func (r *RegisterGintstsType) GetGinnakeff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldGinnakeffMask) != 0
}

const (
	RegisterGintstsFieldGoutnakeffShift = 7
	RegisterGintstsFieldGoutnakeffMask  = 0x80
)

func (r *RegisterGintstsType) GetGoutnakeff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldGoutnakeffMask) != 0
}

const (
	RegisterGintstsFieldErlysuspShift = 10
	RegisterGintstsFieldErlysuspMask  = 0x400
)

func (r *RegisterGintstsType) GetErlysusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldErlysuspMask) != 0
}

func (r *RegisterGintstsType) SetErlysusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldErlysuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldErlysuspMask)
	}
}

const (
	RegisterGintstsFieldUsbsuspShift = 11
	RegisterGintstsFieldUsbsuspMask  = 0x800
)

func (r *RegisterGintstsType) GetUsbsusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldUsbsuspMask) != 0
}

func (r *RegisterGintstsType) SetUsbsusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldUsbsuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldUsbsuspMask)
	}
}

const (
	RegisterGintstsFieldUsbrstShift = 12
	RegisterGintstsFieldUsbrstMask  = 0x1000
)

func (r *RegisterGintstsType) GetUsbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldUsbrstMask) != 0
}

func (r *RegisterGintstsType) SetUsbrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldUsbrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldUsbrstMask)
	}
}

const (
	RegisterGintstsFieldEnumdoneShift = 13
	RegisterGintstsFieldEnumdoneMask  = 0x2000
)

func (r *RegisterGintstsType) GetEnumdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldEnumdoneMask) != 0
}

func (r *RegisterGintstsType) SetEnumdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldEnumdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldEnumdoneMask)
	}
}

const (
	RegisterGintstsFieldIsooutdropShift = 14
	RegisterGintstsFieldIsooutdropMask  = 0x4000
)

func (r *RegisterGintstsType) GetIsooutdrop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldIsooutdropMask) != 0
}

func (r *RegisterGintstsType) SetIsooutdrop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldIsooutdropMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldIsooutdropMask)
	}
}

const (
	RegisterGintstsFieldEopfShift = 15
	RegisterGintstsFieldEopfMask  = 0x8000
)

func (r *RegisterGintstsType) GetEopf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldEopfMask) != 0
}

func (r *RegisterGintstsType) SetEopf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldEopfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldEopfMask)
	}
}

const (
	RegisterGintstsFieldEpmisShift = 17
	RegisterGintstsFieldEpmisMask  = 0x20000
)

func (r *RegisterGintstsType) GetEpmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldEpmisMask) != 0
}

func (r *RegisterGintstsType) SetEpmis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldEpmisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldEpmisMask)
	}
}

const (
	RegisterGintstsFieldIepintShift = 18
	RegisterGintstsFieldIepintMask  = 0x40000
)

func (r *RegisterGintstsType) GetIepint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldIepintMask) != 0
}

const (
	RegisterGintstsFieldOepintShift = 19
	RegisterGintstsFieldOepintMask  = 0x80000
)

func (r *RegisterGintstsType) GetOepint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldOepintMask) != 0
}

const (
	RegisterGintstsFieldIncompisoinShift = 20
	RegisterGintstsFieldIncompisoinMask  = 0x100000
)

func (r *RegisterGintstsType) GetIncompisoin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldIncompisoinMask) != 0
}

func (r *RegisterGintstsType) SetIncompisoin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldIncompisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldIncompisoinMask)
	}
}

const (
	RegisterGintstsFieldIncompipShift = 21
	RegisterGintstsFieldIncompipMask  = 0x200000
)

func (r *RegisterGintstsType) GetIncompip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldIncompipMask) != 0
}

func (r *RegisterGintstsType) SetIncompip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldIncompipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldIncompipMask)
	}
}

const (
	RegisterGintstsFieldFetsuspShift = 22
	RegisterGintstsFieldFetsuspMask  = 0x400000
)

func (r *RegisterGintstsType) GetFetsusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldFetsuspMask) != 0
}

func (r *RegisterGintstsType) SetFetsusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldFetsuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldFetsuspMask)
	}
}

const (
	RegisterGintstsFieldResetdetShift = 23
	RegisterGintstsFieldResetdetMask  = 0x800000
)

func (r *RegisterGintstsType) GetResetdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldResetdetMask) != 0
}

func (r *RegisterGintstsType) SetResetdet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldResetdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldResetdetMask)
	}
}

const (
	RegisterGintstsFieldPrtlntShift = 24
	RegisterGintstsFieldPrtlntMask  = 0x1000000
)

func (r *RegisterGintstsType) GetPrtlnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldPrtlntMask) != 0
}

const (
	RegisterGintstsFieldHchlntShift = 25
	RegisterGintstsFieldHchlntMask  = 0x2000000
)

func (r *RegisterGintstsType) GetHchlnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldHchlntMask) != 0
}

const (
	RegisterGintstsFieldPtxfempShift = 26
	RegisterGintstsFieldPtxfempMask  = 0x4000000
)

func (r *RegisterGintstsType) GetPtxfemp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldPtxfempMask) != 0
}

const (
	RegisterGintstsFieldConidstschngShift = 28
	RegisterGintstsFieldConidstschngMask  = 0x10000000
)

func (r *RegisterGintstsType) GetConidstschng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldConidstschngMask) != 0
}

func (r *RegisterGintstsType) SetConidstschng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldConidstschngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldConidstschngMask)
	}
}

const (
	RegisterGintstsFieldDisconnintShift = 29
	RegisterGintstsFieldDisconnintMask  = 0x20000000
)

func (r *RegisterGintstsType) GetDisconnint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldDisconnintMask) != 0
}

func (r *RegisterGintstsType) SetDisconnint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldDisconnintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldDisconnintMask)
	}
}

const (
	RegisterGintstsFieldSessreqintShift = 30
	RegisterGintstsFieldSessreqintMask  = 0x40000000
)

func (r *RegisterGintstsType) GetSessreqint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldSessreqintMask) != 0
}

func (r *RegisterGintstsType) SetSessreqint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldSessreqintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldSessreqintMask)
	}
}

const (
	RegisterGintstsFieldWkupintShift = 31
	RegisterGintstsFieldWkupintMask  = 0x80000000
)

func (r *RegisterGintstsType) GetWkupint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintstsFieldWkupintMask) != 0
}

func (r *RegisterGintstsType) SetWkupint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintstsFieldWkupintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintstsFieldWkupintMask)
	}
}

type RegisterGintmskType uint32

func (r *RegisterGintmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGintmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGintmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGintmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGintmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGintmskFieldModemismskShift = 1
	RegisterGintmskFieldModemismskMask  = 0x2
)

func (r *RegisterGintmskType) GetModemismsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldModemismskMask) != 0
}

func (r *RegisterGintmskType) SetModemismsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldModemismskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldModemismskMask)
	}
}

const (
	RegisterGintmskFieldOtgintmskShift = 2
	RegisterGintmskFieldOtgintmskMask  = 0x4
)

func (r *RegisterGintmskType) GetOtgintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldOtgintmskMask) != 0
}

func (r *RegisterGintmskType) SetOtgintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldOtgintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldOtgintmskMask)
	}
}

const (
	RegisterGintmskFieldSofmskShift = 3
	RegisterGintmskFieldSofmskMask  = 0x8
)

func (r *RegisterGintmskType) GetSofmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldSofmskMask) != 0
}

func (r *RegisterGintmskType) SetSofmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldSofmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldSofmskMask)
	}
}

const (
	RegisterGintmskFieldRxflvimskShift = 4
	RegisterGintmskFieldRxflvimskMask  = 0x10
)

func (r *RegisterGintmskType) GetRxflvimsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldRxflvimskMask) != 0
}

func (r *RegisterGintmskType) SetRxflvimsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldRxflvimskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldRxflvimskMask)
	}
}

const (
	RegisterGintmskFieldNptxfempmskShift = 5
	RegisterGintmskFieldNptxfempmskMask  = 0x20
)

func (r *RegisterGintmskType) GetNptxfempmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldNptxfempmskMask) != 0
}

func (r *RegisterGintmskType) SetNptxfempmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldNptxfempmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldNptxfempmskMask)
	}
}

const (
	RegisterGintmskFieldGinnakeffmskShift = 6
	RegisterGintmskFieldGinnakeffmskMask  = 0x40
)

func (r *RegisterGintmskType) GetGinnakeffmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldGinnakeffmskMask) != 0
}

func (r *RegisterGintmskType) SetGinnakeffmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldGinnakeffmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldGinnakeffmskMask)
	}
}

const (
	RegisterGintmskFieldGoutnackeffmskShift = 7
	RegisterGintmskFieldGoutnackeffmskMask  = 0x80
)

func (r *RegisterGintmskType) GetGoutnackeffmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldGoutnackeffmskMask) != 0
}

func (r *RegisterGintmskType) SetGoutnackeffmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldGoutnackeffmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldGoutnackeffmskMask)
	}
}

const (
	RegisterGintmskFieldErlysuspmskShift = 10
	RegisterGintmskFieldErlysuspmskMask  = 0x400
)

func (r *RegisterGintmskType) GetErlysuspmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldErlysuspmskMask) != 0
}

func (r *RegisterGintmskType) SetErlysuspmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldErlysuspmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldErlysuspmskMask)
	}
}

const (
	RegisterGintmskFieldUsbsuspmskShift = 11
	RegisterGintmskFieldUsbsuspmskMask  = 0x800
)

func (r *RegisterGintmskType) GetUsbsuspmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldUsbsuspmskMask) != 0
}

func (r *RegisterGintmskType) SetUsbsuspmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldUsbsuspmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldUsbsuspmskMask)
	}
}

const (
	RegisterGintmskFieldUsbrstmskShift = 12
	RegisterGintmskFieldUsbrstmskMask  = 0x1000
)

func (r *RegisterGintmskType) GetUsbrstmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldUsbrstmskMask) != 0
}

func (r *RegisterGintmskType) SetUsbrstmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldUsbrstmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldUsbrstmskMask)
	}
}

const (
	RegisterGintmskFieldEnumdonemskShift = 13
	RegisterGintmskFieldEnumdonemskMask  = 0x2000
)

func (r *RegisterGintmskType) GetEnumdonemsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldEnumdonemskMask) != 0
}

func (r *RegisterGintmskType) SetEnumdonemsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldEnumdonemskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldEnumdonemskMask)
	}
}

const (
	RegisterGintmskFieldIsooutdropmskShift = 14
	RegisterGintmskFieldIsooutdropmskMask  = 0x4000
)

func (r *RegisterGintmskType) GetIsooutdropmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldIsooutdropmskMask) != 0
}

func (r *RegisterGintmskType) SetIsooutdropmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldIsooutdropmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldIsooutdropmskMask)
	}
}

const (
	RegisterGintmskFieldEopfmskShift = 15
	RegisterGintmskFieldEopfmskMask  = 0x8000
)

func (r *RegisterGintmskType) GetEopfmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldEopfmskMask) != 0
}

func (r *RegisterGintmskType) SetEopfmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldEopfmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldEopfmskMask)
	}
}

const (
	RegisterGintmskFieldEpmismskShift = 17
	RegisterGintmskFieldEpmismskMask  = 0x20000
)

func (r *RegisterGintmskType) GetEpmismsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldEpmismskMask) != 0
}

func (r *RegisterGintmskType) SetEpmismsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldEpmismskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldEpmismskMask)
	}
}

const (
	RegisterGintmskFieldIepintmskShift = 18
	RegisterGintmskFieldIepintmskMask  = 0x40000
)

func (r *RegisterGintmskType) GetIepintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldIepintmskMask) != 0
}

func (r *RegisterGintmskType) SetIepintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldIepintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldIepintmskMask)
	}
}

const (
	RegisterGintmskFieldOepintmskShift = 19
	RegisterGintmskFieldOepintmskMask  = 0x80000
)

func (r *RegisterGintmskType) GetOepintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldOepintmskMask) != 0
}

func (r *RegisterGintmskType) SetOepintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldOepintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldOepintmskMask)
	}
}

const (
	RegisterGintmskFieldIncompisoinmskShift = 20
	RegisterGintmskFieldIncompisoinmskMask  = 0x100000
)

func (r *RegisterGintmskType) GetIncompisoinmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldIncompisoinmskMask) != 0
}

func (r *RegisterGintmskType) SetIncompisoinmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldIncompisoinmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldIncompisoinmskMask)
	}
}

const (
	RegisterGintmskFieldIncompipmskShift = 21
	RegisterGintmskFieldIncompipmskMask  = 0x200000
)

func (r *RegisterGintmskType) GetIncompipmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldIncompipmskMask) != 0
}

func (r *RegisterGintmskType) SetIncompipmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldIncompipmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldIncompipmskMask)
	}
}

const (
	RegisterGintmskFieldFetsuspmskShift = 22
	RegisterGintmskFieldFetsuspmskMask  = 0x400000
)

func (r *RegisterGintmskType) GetFetsuspmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldFetsuspmskMask) != 0
}

func (r *RegisterGintmskType) SetFetsuspmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldFetsuspmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldFetsuspmskMask)
	}
}

const (
	RegisterGintmskFieldResetdetmskShift = 23
	RegisterGintmskFieldResetdetmskMask  = 0x800000
)

func (r *RegisterGintmskType) GetResetdetmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldResetdetmskMask) != 0
}

func (r *RegisterGintmskType) SetResetdetmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldResetdetmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldResetdetmskMask)
	}
}

const (
	RegisterGintmskFieldPrtlntmskShift = 24
	RegisterGintmskFieldPrtlntmskMask  = 0x1000000
)

func (r *RegisterGintmskType) GetPrtlntmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldPrtlntmskMask) != 0
}

func (r *RegisterGintmskType) SetPrtlntmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldPrtlntmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldPrtlntmskMask)
	}
}

const (
	RegisterGintmskFieldHchintmskShift = 25
	RegisterGintmskFieldHchintmskMask  = 0x2000000
)

func (r *RegisterGintmskType) GetHchintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldHchintmskMask) != 0
}

func (r *RegisterGintmskType) SetHchintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldHchintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldHchintmskMask)
	}
}

const (
	RegisterGintmskFieldPtxfempmskShift = 26
	RegisterGintmskFieldPtxfempmskMask  = 0x4000000
)

func (r *RegisterGintmskType) GetPtxfempmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldPtxfempmskMask) != 0
}

func (r *RegisterGintmskType) SetPtxfempmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldPtxfempmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldPtxfempmskMask)
	}
}

const (
	RegisterGintmskFieldConidstschngmskShift = 28
	RegisterGintmskFieldConidstschngmskMask  = 0x10000000
)

func (r *RegisterGintmskType) GetConidstschngmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldConidstschngmskMask) != 0
}

func (r *RegisterGintmskType) SetConidstschngmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldConidstschngmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldConidstschngmskMask)
	}
}

const (
	RegisterGintmskFieldDisconnintmskShift = 29
	RegisterGintmskFieldDisconnintmskMask  = 0x20000000
)

func (r *RegisterGintmskType) GetDisconnintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldDisconnintmskMask) != 0
}

func (r *RegisterGintmskType) SetDisconnintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldDisconnintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldDisconnintmskMask)
	}
}

const (
	RegisterGintmskFieldSessreqintmskShift = 30
	RegisterGintmskFieldSessreqintmskMask  = 0x40000000
)

func (r *RegisterGintmskType) GetSessreqintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldSessreqintmskMask) != 0
}

func (r *RegisterGintmskType) SetSessreqintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldSessreqintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldSessreqintmskMask)
	}
}

const (
	RegisterGintmskFieldWkupintmskShift = 31
	RegisterGintmskFieldWkupintmskMask  = 0x80000000
)

func (r *RegisterGintmskType) GetWkupintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGintmskFieldWkupintmskMask) != 0
}

func (r *RegisterGintmskType) SetWkupintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGintmskFieldWkupintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGintmskFieldWkupintmskMask)
	}
}

type RegisterGrxstsrType uint32

func (r *RegisterGrxstsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGrxstsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGrxstsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGrxstsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGrxstsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGrxstsrFieldGchnumShift = 0
	RegisterGrxstsrFieldGchnumMask  = 0xf
)

func (r *RegisterGrxstsrType) GetGchnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstsrFieldGchnumMask) >> RegisterGrxstsrFieldGchnumShift)
}

const (
	RegisterGrxstsrFieldGbcntShift = 4
	RegisterGrxstsrFieldGbcntMask  = 0x7ff0
)

func (r *RegisterGrxstsrType) GetGbcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstsrFieldGbcntMask) >> RegisterGrxstsrFieldGbcntShift)
}

const (
	RegisterGrxstsrFieldGdpidShift = 15
	RegisterGrxstsrFieldGdpidMask  = 0x18000
)

func (r *RegisterGrxstsrType) GetGdpid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstsrFieldGdpidMask) >> RegisterGrxstsrFieldGdpidShift)
}

const (
	RegisterGrxstsrFieldGpktstsShift = 17
	RegisterGrxstsrFieldGpktstsMask  = 0x1e0000
)

func (r *RegisterGrxstsrType) GetGpktsts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstsrFieldGpktstsMask) >> RegisterGrxstsrFieldGpktstsShift)
}

const (
	RegisterGrxstsrFieldGfnShift = 21
	RegisterGrxstsrFieldGfnMask  = 0x1e00000
)

func (r *RegisterGrxstsrType) GetGfn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstsrFieldGfnMask) >> RegisterGrxstsrFieldGfnShift)
}

type RegisterGrxstspType uint32

func (r *RegisterGrxstspType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGrxstspType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGrxstspType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGrxstspType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGrxstspType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGrxstspFieldChnumShift = 0
	RegisterGrxstspFieldChnumMask  = 0xf
)

func (r *RegisterGrxstspType) GetChnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstspFieldChnumMask) >> RegisterGrxstspFieldChnumShift)
}

const (
	RegisterGrxstspFieldBcntShift = 4
	RegisterGrxstspFieldBcntMask  = 0x7ff0
)

func (r *RegisterGrxstspType) GetBcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstspFieldBcntMask) >> RegisterGrxstspFieldBcntShift)
}

const (
	RegisterGrxstspFieldDpidShift = 15
	RegisterGrxstspFieldDpidMask  = 0x18000
)

func (r *RegisterGrxstspType) GetDpid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstspFieldDpidMask) >> RegisterGrxstspFieldDpidShift)
}

const (
	RegisterGrxstspFieldPktstsShift = 17
	RegisterGrxstspFieldPktstsMask  = 0x1e0000
)

func (r *RegisterGrxstspType) GetPktsts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstspFieldPktstsMask) >> RegisterGrxstspFieldPktstsShift)
}

const (
	RegisterGrxstspFieldFnShift = 21
	RegisterGrxstspFieldFnMask  = 0x1e00000
)

func (r *RegisterGrxstspType) GetFn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGrxstspFieldFnMask) >> RegisterGrxstspFieldFnShift)
}

type RegisterGrxfsizType uint32

func (r *RegisterGrxfsizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGrxfsizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGrxfsizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGrxfsizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGrxfsizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGrxfsizFieldRxfdepShift = 0
	RegisterGrxfsizFieldRxfdepMask  = 0xffff
)

func (r *RegisterGrxfsizType) GetRxfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGrxfsizFieldRxfdepMask) >> RegisterGrxfsizFieldRxfdepShift)
}

func (r *RegisterGrxfsizType) SetRxfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGrxfsizFieldRxfdepMask)|(uint32(value)<<RegisterGrxfsizFieldRxfdepShift))
}

type RegisterGnptxfsizType uint32

func (r *RegisterGnptxfsizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGnptxfsizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGnptxfsizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGnptxfsizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGnptxfsizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGnptxfsizFieldNptxfstaddrShift = 0
	RegisterGnptxfsizFieldNptxfstaddrMask  = 0xffff
)

func (r *RegisterGnptxfsizType) GetNptxfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGnptxfsizFieldNptxfstaddrMask) >> RegisterGnptxfsizFieldNptxfstaddrShift)
}

func (r *RegisterGnptxfsizType) SetNptxfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGnptxfsizFieldNptxfstaddrMask)|(uint32(value)<<RegisterGnptxfsizFieldNptxfstaddrShift))
}

const (
	RegisterGnptxfsizFieldNptxfdepShift = 16
	RegisterGnptxfsizFieldNptxfdepMask  = 0xffff0000
)

func (r *RegisterGnptxfsizType) GetNptxfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGnptxfsizFieldNptxfdepMask) >> RegisterGnptxfsizFieldNptxfdepShift)
}

func (r *RegisterGnptxfsizType) SetNptxfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGnptxfsizFieldNptxfdepMask)|(uint32(value)<<RegisterGnptxfsizFieldNptxfdepShift))
}

type RegisterGnptxstsType uint32

func (r *RegisterGnptxstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGnptxstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGnptxstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGnptxstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGnptxstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGnptxstsFieldNptxfspcavailShift = 0
	RegisterGnptxstsFieldNptxfspcavailMask  = 0xffff
)

func (r *RegisterGnptxstsType) GetNptxfspcavail() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGnptxstsFieldNptxfspcavailMask) >> RegisterGnptxstsFieldNptxfspcavailShift)
}

const (
	RegisterGnptxstsFieldNptxqspcavailShift = 16
	RegisterGnptxstsFieldNptxqspcavailMask  = 0xf0000
)

func (r *RegisterGnptxstsType) GetNptxqspcavail() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGnptxstsFieldNptxqspcavailMask) >> RegisterGnptxstsFieldNptxqspcavailShift)
}

const (
	RegisterGnptxstsFieldNptxqtopShift = 24
	RegisterGnptxstsFieldNptxqtopMask  = 0x7f000000
)

func (r *RegisterGnptxstsType) GetNptxqtop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGnptxstsFieldNptxqtopMask) >> RegisterGnptxstsFieldNptxqtopShift)
}

type RegisterGsnpsidType uint32

func (r *RegisterGsnpsidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGsnpsidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGsnpsidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGsnpsidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGsnpsidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGsnpsidFieldSynopsysidShift = 0
	RegisterGsnpsidFieldSynopsysidMask  = 0xffffffff
)

func (r *RegisterGsnpsidType) GetSynopsysid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGsnpsidFieldSynopsysidMask) >> RegisterGsnpsidFieldSynopsysidShift)
}

type RegisterGhwcfg1Type uint32

func (r *RegisterGhwcfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGhwcfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGhwcfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGhwcfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGhwcfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGhwcfg1FieldEpdirShift = 0
	RegisterGhwcfg1FieldEpdirMask  = 0xffffffff
)

func (r *RegisterGhwcfg1Type) GetEpdir() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg1FieldEpdirMask) >> RegisterGhwcfg1FieldEpdirShift)
}

type RegisterGhwcfg2Type uint32

func (r *RegisterGhwcfg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGhwcfg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGhwcfg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGhwcfg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGhwcfg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGhwcfg2FieldOtgmodeShift = 0
	RegisterGhwcfg2FieldOtgmodeMask  = 0x7
)

func (r *RegisterGhwcfg2Type) GetOtgmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldOtgmodeMask) >> RegisterGhwcfg2FieldOtgmodeShift)
}

const (
	RegisterGhwcfg2FieldOtgarchShift = 3
	RegisterGhwcfg2FieldOtgarchMask  = 0x18
)

func (r *RegisterGhwcfg2Type) GetOtgarch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldOtgarchMask) >> RegisterGhwcfg2FieldOtgarchShift)
}

const (
	RegisterGhwcfg2FieldSingpntShift = 5
	RegisterGhwcfg2FieldSingpntMask  = 0x20
)

func (r *RegisterGhwcfg2Type) GetSingpnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldSingpntMask) != 0
}

const (
	RegisterGhwcfg2FieldHsphytypeShift = 6
	RegisterGhwcfg2FieldHsphytypeMask  = 0xc0
)

func (r *RegisterGhwcfg2Type) GetHsphytype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldHsphytypeMask) >> RegisterGhwcfg2FieldHsphytypeShift)
}

const (
	RegisterGhwcfg2FieldFsphytypeShift = 8
	RegisterGhwcfg2FieldFsphytypeMask  = 0x300
)

func (r *RegisterGhwcfg2Type) GetFsphytype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldFsphytypeMask) >> RegisterGhwcfg2FieldFsphytypeShift)
}

const (
	RegisterGhwcfg2FieldNumdevepsShift = 10
	RegisterGhwcfg2FieldNumdevepsMask  = 0x3c00
)

func (r *RegisterGhwcfg2Type) GetNumdeveps() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldNumdevepsMask) >> RegisterGhwcfg2FieldNumdevepsShift)
}

const (
	RegisterGhwcfg2FieldNumhstchnlShift = 14
	RegisterGhwcfg2FieldNumhstchnlMask  = 0x3c000
)

func (r *RegisterGhwcfg2Type) GetNumhstchnl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldNumhstchnlMask) >> RegisterGhwcfg2FieldNumhstchnlShift)
}

const (
	RegisterGhwcfg2FieldPeriosupportShift = 18
	RegisterGhwcfg2FieldPeriosupportMask  = 0x40000
)

func (r *RegisterGhwcfg2Type) GetPeriosupport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldPeriosupportMask) != 0
}

const (
	RegisterGhwcfg2FieldDynfifosizingShift = 19
	RegisterGhwcfg2FieldDynfifosizingMask  = 0x80000
)

func (r *RegisterGhwcfg2Type) GetDynfifosizing() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldDynfifosizingMask) != 0
}

const (
	RegisterGhwcfg2FieldMultiprocintrptShift = 20
	RegisterGhwcfg2FieldMultiprocintrptMask  = 0x100000
)

func (r *RegisterGhwcfg2Type) GetMultiprocintrpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldMultiprocintrptMask) != 0
}

const (
	RegisterGhwcfg2FieldNptxqdepthShift = 22
	RegisterGhwcfg2FieldNptxqdepthMask  = 0xc00000
)

func (r *RegisterGhwcfg2Type) GetNptxqdepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldNptxqdepthMask) >> RegisterGhwcfg2FieldNptxqdepthShift)
}

const (
	RegisterGhwcfg2FieldPtxqdepthShift = 24
	RegisterGhwcfg2FieldPtxqdepthMask  = 0x3000000
)

func (r *RegisterGhwcfg2Type) GetPtxqdepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldPtxqdepthMask) >> RegisterGhwcfg2FieldPtxqdepthShift)
}

const (
	RegisterGhwcfg2FieldTknqdepthShift = 26
	RegisterGhwcfg2FieldTknqdepthMask  = 0x7c000000
)

func (r *RegisterGhwcfg2Type) GetTknqdepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldTknqdepthMask) >> RegisterGhwcfg2FieldTknqdepthShift)
}

const (
	RegisterGhwcfg2FieldOtgenableicusbShift = 31
	RegisterGhwcfg2FieldOtgenableicusbMask  = 0x80000000
)

func (r *RegisterGhwcfg2Type) GetOtgenableicusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg2FieldOtgenableicusbMask) != 0
}

type RegisterGhwcfg3Type uint32

func (r *RegisterGhwcfg3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGhwcfg3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGhwcfg3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGhwcfg3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGhwcfg3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGhwcfg3FieldXfersizewidthShift = 0
	RegisterGhwcfg3FieldXfersizewidthMask  = 0xf
)

func (r *RegisterGhwcfg3Type) GetXfersizewidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldXfersizewidthMask) >> RegisterGhwcfg3FieldXfersizewidthShift)
}

const (
	RegisterGhwcfg3FieldPktsizewidthShift = 4
	RegisterGhwcfg3FieldPktsizewidthMask  = 0x70
)

func (r *RegisterGhwcfg3Type) GetPktsizewidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldPktsizewidthMask) >> RegisterGhwcfg3FieldPktsizewidthShift)
}

const (
	RegisterGhwcfg3FieldOtgenShift = 7
	RegisterGhwcfg3FieldOtgenMask  = 0x80
)

func (r *RegisterGhwcfg3Type) GetOtgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldOtgenMask) != 0
}

const (
	RegisterGhwcfg3FieldI2cintselShift = 8
	RegisterGhwcfg3FieldI2cintselMask  = 0x100
)

func (r *RegisterGhwcfg3Type) GetI2cintsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldI2cintselMask) != 0
}

const (
	RegisterGhwcfg3FieldVndctlsuptShift = 9
	RegisterGhwcfg3FieldVndctlsuptMask  = 0x200
)

func (r *RegisterGhwcfg3Type) GetVndctlsupt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldVndctlsuptMask) != 0
}

const (
	RegisterGhwcfg3FieldOptfeatureShift = 10
	RegisterGhwcfg3FieldOptfeatureMask  = 0x400
)

func (r *RegisterGhwcfg3Type) GetOptfeature() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldOptfeatureMask) != 0
}

const (
	RegisterGhwcfg3FieldRsttypeShift = 11
	RegisterGhwcfg3FieldRsttypeMask  = 0x800
)

func (r *RegisterGhwcfg3Type) GetRsttype() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldRsttypeMask) != 0
}

const (
	RegisterGhwcfg3FieldAdpsupportShift = 12
	RegisterGhwcfg3FieldAdpsupportMask  = 0x1000
)

func (r *RegisterGhwcfg3Type) GetAdpsupport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldAdpsupportMask) != 0
}

const (
	RegisterGhwcfg3FieldHsicmodeShift = 13
	RegisterGhwcfg3FieldHsicmodeMask  = 0x2000
)

func (r *RegisterGhwcfg3Type) GetHsicmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldHsicmodeMask) != 0
}

const (
	RegisterGhwcfg3FieldBcsupportShift = 14
	RegisterGhwcfg3FieldBcsupportMask  = 0x4000
)

func (r *RegisterGhwcfg3Type) GetBcsupport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldBcsupportMask) != 0
}

const (
	RegisterGhwcfg3FieldLpmmodeShift = 15
	RegisterGhwcfg3FieldLpmmodeMask  = 0x8000
)

func (r *RegisterGhwcfg3Type) GetLpmmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldLpmmodeMask) != 0
}

const (
	RegisterGhwcfg3FieldDfifodepthShift = 16
	RegisterGhwcfg3FieldDfifodepthMask  = 0xffff0000
)

func (r *RegisterGhwcfg3Type) GetDfifodepth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg3FieldDfifodepthMask) >> RegisterGhwcfg3FieldDfifodepthShift)
}

type RegisterGhwcfg4Type uint32

func (r *RegisterGhwcfg4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGhwcfg4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGhwcfg4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGhwcfg4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGhwcfg4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGhwcfg4FieldGnumdevperioepsShift = 0
	RegisterGhwcfg4FieldGnumdevperioepsMask  = 0xf
)

func (r *RegisterGhwcfg4Type) GetGnumdevperioeps() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGnumdevperioepsMask) >> RegisterGhwcfg4FieldGnumdevperioepsShift)
}

const (
	RegisterGhwcfg4FieldGpartialpwrdnShift = 4
	RegisterGhwcfg4FieldGpartialpwrdnMask  = 0x10
)

func (r *RegisterGhwcfg4Type) GetGpartialpwrdn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGpartialpwrdnMask) != 0
}

const (
	RegisterGhwcfg4FieldGahbfreqShift = 5
	RegisterGhwcfg4FieldGahbfreqMask  = 0x20
)

func (r *RegisterGhwcfg4Type) GetGahbfreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGahbfreqMask) != 0
}

const (
	RegisterGhwcfg4FieldGhibernationShift = 6
	RegisterGhwcfg4FieldGhibernationMask  = 0x40
)

func (r *RegisterGhwcfg4Type) GetGhibernation() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGhibernationMask) != 0
}

const (
	RegisterGhwcfg4FieldGextendedhibernationShift = 7
	RegisterGhwcfg4FieldGextendedhibernationMask  = 0x80
)

func (r *RegisterGhwcfg4Type) GetGextendedhibernation() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGextendedhibernationMask) != 0
}

const (
	RegisterGhwcfg4FieldGacgsuptShift = 12
	RegisterGhwcfg4FieldGacgsuptMask  = 0x1000
)

func (r *RegisterGhwcfg4Type) GetGacgsupt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGacgsuptMask) != 0
}

const (
	RegisterGhwcfg4FieldGenhancedlpmsuptShift = 13
	RegisterGhwcfg4FieldGenhancedlpmsuptMask  = 0x2000
)

func (r *RegisterGhwcfg4Type) GetGenhancedlpmsupt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGenhancedlpmsuptMask) != 0
}

const (
	RegisterGhwcfg4FieldGphydatawidthShift = 14
	RegisterGhwcfg4FieldGphydatawidthMask  = 0xc000
)

func (r *RegisterGhwcfg4Type) GetGphydatawidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGphydatawidthMask) >> RegisterGhwcfg4FieldGphydatawidthShift)
}

const (
	RegisterGhwcfg4FieldGnumctlepsShift = 16
	RegisterGhwcfg4FieldGnumctlepsMask  = 0xf0000
)

func (r *RegisterGhwcfg4Type) GetGnumctleps() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGnumctlepsMask) >> RegisterGhwcfg4FieldGnumctlepsShift)
}

const (
	RegisterGhwcfg4FieldGiddqfltrShift = 20
	RegisterGhwcfg4FieldGiddqfltrMask  = 0x100000
)

func (r *RegisterGhwcfg4Type) GetGiddqfltr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGiddqfltrMask) != 0
}

const (
	RegisterGhwcfg4FieldGvbusvalidfltrShift = 21
	RegisterGhwcfg4FieldGvbusvalidfltrMask  = 0x200000
)

func (r *RegisterGhwcfg4Type) GetGvbusvalidfltr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGvbusvalidfltrMask) != 0
}

const (
	RegisterGhwcfg4FieldGavalidfltrShift = 22
	RegisterGhwcfg4FieldGavalidfltrMask  = 0x400000
)

func (r *RegisterGhwcfg4Type) GetGavalidfltr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGavalidfltrMask) != 0
}

const (
	RegisterGhwcfg4FieldGbvalidfltrShift = 23
	RegisterGhwcfg4FieldGbvalidfltrMask  = 0x800000
)

func (r *RegisterGhwcfg4Type) GetGbvalidfltr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGbvalidfltrMask) != 0
}

const (
	RegisterGhwcfg4FieldGsessendfltrShift = 24
	RegisterGhwcfg4FieldGsessendfltrMask  = 0x1000000
)

func (r *RegisterGhwcfg4Type) GetGsessendfltr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGsessendfltrMask) != 0
}

const (
	RegisterGhwcfg4FieldGdedfifomodeShift = 25
	RegisterGhwcfg4FieldGdedfifomodeMask  = 0x2000000
)

func (r *RegisterGhwcfg4Type) GetGdedfifomode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGdedfifomodeMask) != 0
}

const (
	RegisterGhwcfg4FieldGinepsShift = 26
	RegisterGhwcfg4FieldGinepsMask  = 0x3c000000
)

func (r *RegisterGhwcfg4Type) GetGineps() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGinepsMask) >> RegisterGhwcfg4FieldGinepsShift)
}

const (
	RegisterGhwcfg4FieldGdescdmaenabledShift = 30
	RegisterGhwcfg4FieldGdescdmaenabledMask  = 0x40000000
)

func (r *RegisterGhwcfg4Type) GetGdescdmaenabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGdescdmaenabledMask) != 0
}

const (
	RegisterGhwcfg4FieldGdescdmaShift = 31
	RegisterGhwcfg4FieldGdescdmaMask  = 0x80000000
)

func (r *RegisterGhwcfg4Type) GetGdescdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGhwcfg4FieldGdescdmaMask) != 0
}

type RegisterGdfifocfgType uint32

func (r *RegisterGdfifocfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGdfifocfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGdfifocfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGdfifocfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGdfifocfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGdfifocfgFieldGdfifocfgShift = 0
	RegisterGdfifocfgFieldGdfifocfgMask  = 0xffff
)

func (r *RegisterGdfifocfgType) GetGdfifocfg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGdfifocfgFieldGdfifocfgMask) >> RegisterGdfifocfgFieldGdfifocfgShift)
}

func (r *RegisterGdfifocfgType) SetGdfifocfg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGdfifocfgFieldGdfifocfgMask)|(uint32(value)<<RegisterGdfifocfgFieldGdfifocfgShift))
}

const (
	RegisterGdfifocfgFieldEpinfobaseaddrShift = 16
	RegisterGdfifocfgFieldEpinfobaseaddrMask  = 0xffff0000
)

func (r *RegisterGdfifocfgType) GetEpinfobaseaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGdfifocfgFieldEpinfobaseaddrMask) >> RegisterGdfifocfgFieldEpinfobaseaddrShift)
}

func (r *RegisterGdfifocfgType) SetEpinfobaseaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGdfifocfgFieldEpinfobaseaddrMask)|(uint32(value)<<RegisterGdfifocfgFieldEpinfobaseaddrShift))
}

type RegisterHptxfsizType uint32

func (r *RegisterHptxfsizType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHptxfsizType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHptxfsizType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHptxfsizType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHptxfsizType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHptxfsizFieldPtxfstaddrShift = 0
	RegisterHptxfsizFieldPtxfstaddrMask  = 0xffff
)

func (r *RegisterHptxfsizType) GetPtxfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHptxfsizFieldPtxfstaddrMask) >> RegisterHptxfsizFieldPtxfstaddrShift)
}

func (r *RegisterHptxfsizType) SetPtxfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHptxfsizFieldPtxfstaddrMask)|(uint32(value)<<RegisterHptxfsizFieldPtxfstaddrShift))
}

const (
	RegisterHptxfsizFieldPtxfsizeShift = 16
	RegisterHptxfsizFieldPtxfsizeMask  = 0xffff0000
)

func (r *RegisterHptxfsizType) GetPtxfsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHptxfsizFieldPtxfsizeMask) >> RegisterHptxfsizFieldPtxfsizeShift)
}

func (r *RegisterHptxfsizType) SetPtxfsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHptxfsizFieldPtxfsizeMask)|(uint32(value)<<RegisterHptxfsizFieldPtxfsizeShift))
}

type RegisterDieptxf1Type uint32

func (r *RegisterDieptxf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptxf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptxf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptxf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptxf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptxf1FieldInep1txfstaddrShift = 0
	RegisterDieptxf1FieldInep1txfstaddrMask  = 0xffff
)

func (r *RegisterDieptxf1Type) GetInep1txfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf1FieldInep1txfstaddrMask) >> RegisterDieptxf1FieldInep1txfstaddrShift)
}

func (r *RegisterDieptxf1Type) SetInep1txfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf1FieldInep1txfstaddrMask)|(uint32(value)<<RegisterDieptxf1FieldInep1txfstaddrShift))
}

const (
	RegisterDieptxf1FieldInep1txfdepShift = 16
	RegisterDieptxf1FieldInep1txfdepMask  = 0xffff0000
)

func (r *RegisterDieptxf1Type) GetInep1txfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf1FieldInep1txfdepMask) >> RegisterDieptxf1FieldInep1txfdepShift)
}

func (r *RegisterDieptxf1Type) SetInep1txfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf1FieldInep1txfdepMask)|(uint32(value)<<RegisterDieptxf1FieldInep1txfdepShift))
}

type RegisterDieptxf2Type uint32

func (r *RegisterDieptxf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptxf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptxf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptxf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptxf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptxf2FieldInep2txfstaddrShift = 0
	RegisterDieptxf2FieldInep2txfstaddrMask  = 0xffff
)

func (r *RegisterDieptxf2Type) GetInep2txfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf2FieldInep2txfstaddrMask) >> RegisterDieptxf2FieldInep2txfstaddrShift)
}

func (r *RegisterDieptxf2Type) SetInep2txfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf2FieldInep2txfstaddrMask)|(uint32(value)<<RegisterDieptxf2FieldInep2txfstaddrShift))
}

const (
	RegisterDieptxf2FieldInep2txfdepShift = 16
	RegisterDieptxf2FieldInep2txfdepMask  = 0xffff0000
)

func (r *RegisterDieptxf2Type) GetInep2txfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf2FieldInep2txfdepMask) >> RegisterDieptxf2FieldInep2txfdepShift)
}

func (r *RegisterDieptxf2Type) SetInep2txfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf2FieldInep2txfdepMask)|(uint32(value)<<RegisterDieptxf2FieldInep2txfdepShift))
}

type RegisterDieptxf3Type uint32

func (r *RegisterDieptxf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptxf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptxf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptxf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptxf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptxf3FieldInep3txfstaddrShift = 0
	RegisterDieptxf3FieldInep3txfstaddrMask  = 0xffff
)

func (r *RegisterDieptxf3Type) GetInep3txfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf3FieldInep3txfstaddrMask) >> RegisterDieptxf3FieldInep3txfstaddrShift)
}

func (r *RegisterDieptxf3Type) SetInep3txfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf3FieldInep3txfstaddrMask)|(uint32(value)<<RegisterDieptxf3FieldInep3txfstaddrShift))
}

const (
	RegisterDieptxf3FieldInep3txfdepShift = 16
	RegisterDieptxf3FieldInep3txfdepMask  = 0xffff0000
)

func (r *RegisterDieptxf3Type) GetInep3txfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf3FieldInep3txfdepMask) >> RegisterDieptxf3FieldInep3txfdepShift)
}

func (r *RegisterDieptxf3Type) SetInep3txfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf3FieldInep3txfdepMask)|(uint32(value)<<RegisterDieptxf3FieldInep3txfdepShift))
}

type RegisterDieptxf4Type uint32

func (r *RegisterDieptxf4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptxf4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptxf4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptxf4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptxf4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptxf4FieldInep4txfstaddrShift = 0
	RegisterDieptxf4FieldInep4txfstaddrMask  = 0xffff
)

func (r *RegisterDieptxf4Type) GetInep4txfstaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf4FieldInep4txfstaddrMask) >> RegisterDieptxf4FieldInep4txfstaddrShift)
}

func (r *RegisterDieptxf4Type) SetInep4txfstaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf4FieldInep4txfstaddrMask)|(uint32(value)<<RegisterDieptxf4FieldInep4txfstaddrShift))
}

const (
	RegisterDieptxf4FieldInep4txfdepShift = 16
	RegisterDieptxf4FieldInep4txfdepMask  = 0xffff0000
)

func (r *RegisterDieptxf4Type) GetInep4txfdep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDieptxf4FieldInep4txfdepMask) >> RegisterDieptxf4FieldInep4txfdepShift)
}

func (r *RegisterDieptxf4Type) SetInep4txfdep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptxf4FieldInep4txfdepMask)|(uint32(value)<<RegisterDieptxf4FieldInep4txfdepShift))
}

type RegisterHcfgType uint32

func (r *RegisterHcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcfgFieldHfslspclkselShift = 0
	RegisterHcfgFieldHfslspclkselMask  = 0x3
)

func (r *RegisterHcfgType) GetHfslspclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHfslspclkselMask) >> RegisterHcfgFieldHfslspclkselShift)
}

func (r *RegisterHcfgType) SetHfslspclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHfslspclkselMask)|(uint32(value)<<RegisterHcfgFieldHfslspclkselShift))
}

const (
	RegisterHcfgFieldHfslssuppShift = 2
	RegisterHcfgFieldHfslssuppMask  = 0x4
)

func (r *RegisterHcfgType) GetHfslssupp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHfslssuppMask) != 0
}

func (r *RegisterHcfgType) SetHfslssupp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcfgFieldHfslssuppMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHfslssuppMask)
	}
}

const (
	RegisterHcfgFieldHena32khzsShift = 7
	RegisterHcfgFieldHena32khzsMask  = 0x80
)

func (r *RegisterHcfgType) GetHena32khzs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHena32khzsMask) != 0
}

func (r *RegisterHcfgType) SetHena32khzs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcfgFieldHena32khzsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHena32khzsMask)
	}
}

const (
	RegisterHcfgFieldHdescdmaShift = 23
	RegisterHcfgFieldHdescdmaMask  = 0x800000
)

func (r *RegisterHcfgType) GetHdescdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHdescdmaMask) != 0
}

func (r *RegisterHcfgType) SetHdescdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcfgFieldHdescdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHdescdmaMask)
	}
}

const (
	RegisterHcfgFieldHfrlistenShift = 24
	RegisterHcfgFieldHfrlistenMask  = 0x3000000
)

func (r *RegisterHcfgType) GetHfrlisten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHfrlistenMask) >> RegisterHcfgFieldHfrlistenShift)
}

func (r *RegisterHcfgType) SetHfrlisten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHfrlistenMask)|(uint32(value)<<RegisterHcfgFieldHfrlistenShift))
}

const (
	RegisterHcfgFieldHperschedenaShift = 26
	RegisterHcfgFieldHperschedenaMask  = 0x4000000
)

func (r *RegisterHcfgType) GetHperschedena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHperschedenaMask) != 0
}

func (r *RegisterHcfgType) SetHperschedena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcfgFieldHperschedenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHperschedenaMask)
	}
}

const (
	RegisterHcfgFieldHmodechtimenShift = 31
	RegisterHcfgFieldHmodechtimenMask  = 0x80000000
)

func (r *RegisterHcfgType) GetHmodechtimen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcfgFieldHmodechtimenMask) != 0
}

func (r *RegisterHcfgType) SetHmodechtimen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcfgFieldHmodechtimenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcfgFieldHmodechtimenMask)
	}
}

type RegisterHfirType uint32

func (r *RegisterHfirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHfirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHfirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHfirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHfirFieldFrintShift = 0
	RegisterHfirFieldFrintMask  = 0xffff
)

func (r *RegisterHfirType) GetFrint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHfirFieldFrintMask) >> RegisterHfirFieldFrintShift)
}

func (r *RegisterHfirType) SetFrint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHfirFieldFrintMask)|(uint32(value)<<RegisterHfirFieldFrintShift))
}

const (
	RegisterHfirFieldHfirrldctrlShift = 16
	RegisterHfirFieldHfirrldctrlMask  = 0x10000
)

func (r *RegisterHfirType) GetHfirrldctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfirFieldHfirrldctrlMask) != 0
}

func (r *RegisterHfirType) SetHfirrldctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHfirFieldHfirrldctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHfirFieldHfirrldctrlMask)
	}
}

type RegisterHfnumType uint32

func (r *RegisterHfnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHfnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHfnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHfnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHfnumFieldFrnumShift = 0
	RegisterHfnumFieldFrnumMask  = 0x3fff
)

func (r *RegisterHfnumType) GetFrnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHfnumFieldFrnumMask) >> RegisterHfnumFieldFrnumShift)
}

const (
	RegisterHfnumFieldFrremShift = 16
	RegisterHfnumFieldFrremMask  = 0xffff0000
)

func (r *RegisterHfnumType) GetFrrem() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHfnumFieldFrremMask) >> RegisterHfnumFieldFrremShift)
}

type RegisterHptxstsType uint32

func (r *RegisterHptxstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHptxstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHptxstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHptxstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHptxstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHptxstsFieldPtxfspcavailShift = 0
	RegisterHptxstsFieldPtxfspcavailMask  = 0xffff
)

func (r *RegisterHptxstsType) GetPtxfspcavail() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHptxstsFieldPtxfspcavailMask) >> RegisterHptxstsFieldPtxfspcavailShift)
}

const (
	RegisterHptxstsFieldPtxqspcavailShift = 16
	RegisterHptxstsFieldPtxqspcavailMask  = 0x1f0000
)

func (r *RegisterHptxstsType) GetPtxqspcavail() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHptxstsFieldPtxqspcavailMask) >> RegisterHptxstsFieldPtxqspcavailShift)
}

const (
	RegisterHptxstsFieldPtxqtopShift = 24
	RegisterHptxstsFieldPtxqtopMask  = 0xff000000
)

func (r *RegisterHptxstsType) GetPtxqtop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHptxstsFieldPtxqtopMask) >> RegisterHptxstsFieldPtxqtopShift)
}

type RegisterHaintType uint32

func (r *RegisterHaintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHaintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHaintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHaintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHaintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHaintFieldHaintShift = 0
	RegisterHaintFieldHaintMask  = 0xff
)

func (r *RegisterHaintType) GetHaint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHaintFieldHaintMask) >> RegisterHaintFieldHaintShift)
}

type RegisterHaintmskType uint32

func (r *RegisterHaintmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHaintmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHaintmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHaintmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHaintmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHaintmskFieldHaintmskShift = 0
	RegisterHaintmskFieldHaintmskMask  = 0xff
)

func (r *RegisterHaintmskType) GetHaintmsk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHaintmskFieldHaintmskMask) >> RegisterHaintmskFieldHaintmskShift)
}

func (r *RegisterHaintmskType) SetHaintmsk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHaintmskFieldHaintmskMask)|(uint32(value)<<RegisterHaintmskFieldHaintmskShift))
}

type RegisterHflbaddrType uint32

func (r *RegisterHflbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHflbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHflbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHflbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHflbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHflbaddrFieldHflbaddrShift = 0
	RegisterHflbaddrFieldHflbaddrMask  = 0xffffffff
)

func (r *RegisterHflbaddrType) GetHflbaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHflbaddrFieldHflbaddrMask) >> RegisterHflbaddrFieldHflbaddrShift)
}

func (r *RegisterHflbaddrType) SetHflbaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHflbaddrFieldHflbaddrMask)|(uint32(value)<<RegisterHflbaddrFieldHflbaddrShift))
}

type RegisterHprtType uint32

func (r *RegisterHprtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHprtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHprtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHprtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHprtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHprtFieldPrtconnstsShift = 0
	RegisterHprtFieldPrtconnstsMask  = 0x1
)

func (r *RegisterHprtType) GetPrtconnsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtconnstsMask) != 0
}

const (
	RegisterHprtFieldPrtconndetShift = 1
	RegisterHprtFieldPrtconndetMask  = 0x2
)

func (r *RegisterHprtType) GetPrtconndet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtconndetMask) != 0
}

func (r *RegisterHprtType) SetPrtconndet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtconndetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtconndetMask)
	}
}

const (
	RegisterHprtFieldPrtenaShift = 2
	RegisterHprtFieldPrtenaMask  = 0x4
)

func (r *RegisterHprtType) GetPrtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtenaMask) != 0
}

func (r *RegisterHprtType) SetPrtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtenaMask)
	}
}

const (
	RegisterHprtFieldPrtenchngShift = 3
	RegisterHprtFieldPrtenchngMask  = 0x8
)

func (r *RegisterHprtType) GetPrtenchng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtenchngMask) != 0
}

func (r *RegisterHprtType) SetPrtenchng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtenchngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtenchngMask)
	}
}

const (
	RegisterHprtFieldPrtovrcurractShift = 4
	RegisterHprtFieldPrtovrcurractMask  = 0x10
)

func (r *RegisterHprtType) GetPrtovrcurract() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtovrcurractMask) != 0
}

const (
	RegisterHprtFieldPrtovrcurrchngShift = 5
	RegisterHprtFieldPrtovrcurrchngMask  = 0x20
)

func (r *RegisterHprtType) GetPrtovrcurrchng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtovrcurrchngMask) != 0
}

func (r *RegisterHprtType) SetPrtovrcurrchng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtovrcurrchngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtovrcurrchngMask)
	}
}

const (
	RegisterHprtFieldPrtresShift = 6
	RegisterHprtFieldPrtresMask  = 0x40
)

func (r *RegisterHprtType) GetPrtres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtresMask) != 0
}

func (r *RegisterHprtType) SetPrtres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtresMask)
	}
}

const (
	RegisterHprtFieldPrtsuspShift = 7
	RegisterHprtFieldPrtsuspMask  = 0x80
)

func (r *RegisterHprtType) GetPrtsusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtsuspMask) != 0
}

func (r *RegisterHprtType) SetPrtsusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtsuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtsuspMask)
	}
}

const (
	RegisterHprtFieldPrtrstShift = 8
	RegisterHprtFieldPrtrstMask  = 0x100
)

func (r *RegisterHprtType) GetPrtrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtrstMask) != 0
}

func (r *RegisterHprtType) SetPrtrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtrstMask)
	}
}

const (
	RegisterHprtFieldPrtlnstsShift = 10
	RegisterHprtFieldPrtlnstsMask  = 0xc00
)

func (r *RegisterHprtType) GetPrtlnsts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtlnstsMask) >> RegisterHprtFieldPrtlnstsShift)
}

const (
	RegisterHprtFieldPrtpwrShift = 12
	RegisterHprtFieldPrtpwrMask  = 0x1000
)

func (r *RegisterHprtType) GetPrtpwr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtpwrMask) != 0
}

func (r *RegisterHprtType) SetPrtpwr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHprtFieldPrtpwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrtpwrMask)
	}
}

const (
	RegisterHprtFieldPrttstctlShift = 13
	RegisterHprtFieldPrttstctlMask  = 0x1e000
)

func (r *RegisterHprtType) GetPrttstctl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrttstctlMask) >> RegisterHprtFieldPrttstctlShift)
}

func (r *RegisterHprtType) SetPrttstctl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHprtFieldPrttstctlMask)|(uint32(value)<<RegisterHprtFieldPrttstctlShift))
}

const (
	RegisterHprtFieldPrtspdShift = 17
	RegisterHprtFieldPrtspdMask  = 0x60000
)

func (r *RegisterHprtType) GetPrtspd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHprtFieldPrtspdMask) >> RegisterHprtFieldPrtspdShift)
}

type RegisterHcchar0Type uint32

func (r *RegisterHcchar0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar0FieldHmps0Shift = 0
	RegisterHcchar0FieldHmps0Mask  = 0x7ff
)

func (r *RegisterHcchar0Type) GetHmps0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHmps0Mask) >> RegisterHcchar0FieldHmps0Shift)
}

func (r *RegisterHcchar0Type) SetHmps0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHmps0Mask)|(uint32(value)<<RegisterHcchar0FieldHmps0Shift))
}

const (
	RegisterHcchar0FieldHepnum0Shift = 11
	RegisterHcchar0FieldHepnum0Mask  = 0x7800
)

func (r *RegisterHcchar0Type) GetHepnum0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHepnum0Mask) >> RegisterHcchar0FieldHepnum0Shift)
}

func (r *RegisterHcchar0Type) SetHepnum0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHepnum0Mask)|(uint32(value)<<RegisterHcchar0FieldHepnum0Shift))
}

const (
	RegisterHcchar0FieldHepdir0Shift = 15
	RegisterHcchar0FieldHepdir0Mask  = 0x8000
)

func (r *RegisterHcchar0Type) GetHepdir0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHepdir0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHepdir0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHepdir0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHepdir0Mask)
	}
}

const (
	RegisterHcchar0FieldHlspddev0Shift = 17
	RegisterHcchar0FieldHlspddev0Mask  = 0x20000
)

func (r *RegisterHcchar0Type) GetHlspddev0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHlspddev0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHlspddev0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHlspddev0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHlspddev0Mask)
	}
}

const (
	RegisterHcchar0FieldHeptype0Shift = 18
	RegisterHcchar0FieldHeptype0Mask  = 0xc0000
)

func (r *RegisterHcchar0Type) GetHeptype0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHeptype0Mask) >> RegisterHcchar0FieldHeptype0Shift)
}

func (r *RegisterHcchar0Type) SetHeptype0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHeptype0Mask)|(uint32(value)<<RegisterHcchar0FieldHeptype0Shift))
}

const (
	RegisterHcchar0FieldHec0Shift = 21
	RegisterHcchar0FieldHec0Mask  = 0x200000
)

func (r *RegisterHcchar0Type) GetHec0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHec0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHec0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHec0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHec0Mask)
	}
}

const (
	RegisterHcchar0FieldHdevaddr0Shift = 22
	RegisterHcchar0FieldHdevaddr0Mask  = 0x1fc00000
)

func (r *RegisterHcchar0Type) GetHdevaddr0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHdevaddr0Mask) >> RegisterHcchar0FieldHdevaddr0Shift)
}

func (r *RegisterHcchar0Type) SetHdevaddr0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHdevaddr0Mask)|(uint32(value)<<RegisterHcchar0FieldHdevaddr0Shift))
}

const (
	RegisterHcchar0FieldHoddfrm0Shift = 29
	RegisterHcchar0FieldHoddfrm0Mask  = 0x20000000
)

func (r *RegisterHcchar0Type) GetHoddfrm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHoddfrm0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHoddfrm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHoddfrm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHoddfrm0Mask)
	}
}

const (
	RegisterHcchar0FieldHchdis0Shift = 30
	RegisterHcchar0FieldHchdis0Mask  = 0x40000000
)

func (r *RegisterHcchar0Type) GetHchdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHchdis0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHchdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHchdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHchdis0Mask)
	}
}

const (
	RegisterHcchar0FieldHchena0Shift = 31
	RegisterHcchar0FieldHchena0Mask  = 0x80000000
)

func (r *RegisterHcchar0Type) GetHchena0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar0FieldHchena0Mask) != 0
}

func (r *RegisterHcchar0Type) SetHchena0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar0FieldHchena0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar0FieldHchena0Mask)
	}
}

type RegisterHcint0Type uint32

func (r *RegisterHcint0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint0FieldHxfercompl0Shift = 0
	RegisterHcint0FieldHxfercompl0Mask  = 0x1
)

func (r *RegisterHcint0Type) GetHxfercompl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHxfercompl0Mask) != 0
}

func (r *RegisterHcint0Type) SetHxfercompl0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHxfercompl0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHxfercompl0Mask)
	}
}

const (
	RegisterHcint0FieldHchhltd0Shift = 1
	RegisterHcint0FieldHchhltd0Mask  = 0x2
)

func (r *RegisterHcint0Type) GetHchhltd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHchhltd0Mask) != 0
}

func (r *RegisterHcint0Type) SetHchhltd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHchhltd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHchhltd0Mask)
	}
}

const (
	RegisterHcint0FieldHahberr0Shift = 2
	RegisterHcint0FieldHahberr0Mask  = 0x4
)

func (r *RegisterHcint0Type) GetHahberr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHahberr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHahberr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHahberr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHahberr0Mask)
	}
}

const (
	RegisterHcint0FieldHstall0Shift = 3
	RegisterHcint0FieldHstall0Mask  = 0x8
)

func (r *RegisterHcint0Type) GetHstall0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHstall0Mask) != 0
}

func (r *RegisterHcint0Type) SetHstall0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHstall0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHstall0Mask)
	}
}

const (
	RegisterHcint0FieldHnack0Shift = 4
	RegisterHcint0FieldHnack0Mask  = 0x10
)

func (r *RegisterHcint0Type) GetHnack0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHnack0Mask) != 0
}

func (r *RegisterHcint0Type) SetHnack0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHnack0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHnack0Mask)
	}
}

const (
	RegisterHcint0FieldHack0Shift = 5
	RegisterHcint0FieldHack0Mask  = 0x20
)

func (r *RegisterHcint0Type) GetHack0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHack0Mask) != 0
}

func (r *RegisterHcint0Type) SetHack0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHack0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHack0Mask)
	}
}

const (
	RegisterHcint0FieldHnyet0Shift = 6
	RegisterHcint0FieldHnyet0Mask  = 0x40
)

func (r *RegisterHcint0Type) GetHnyet0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHnyet0Mask) != 0
}

func (r *RegisterHcint0Type) SetHnyet0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHnyet0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHnyet0Mask)
	}
}

const (
	RegisterHcint0FieldHxacterr0Shift = 7
	RegisterHcint0FieldHxacterr0Mask  = 0x80
)

func (r *RegisterHcint0Type) GetHxacterr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHxacterr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHxacterr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHxacterr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHxacterr0Mask)
	}
}

const (
	RegisterHcint0FieldHbblerr0Shift = 8
	RegisterHcint0FieldHbblerr0Mask  = 0x100
)

func (r *RegisterHcint0Type) GetHbblerr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHbblerr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHbblerr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHbblerr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHbblerr0Mask)
	}
}

const (
	RegisterHcint0FieldHfrmovrun0Shift = 9
	RegisterHcint0FieldHfrmovrun0Mask  = 0x200
)

func (r *RegisterHcint0Type) GetHfrmovrun0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHfrmovrun0Mask) != 0
}

func (r *RegisterHcint0Type) SetHfrmovrun0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHfrmovrun0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHfrmovrun0Mask)
	}
}

const (
	RegisterHcint0FieldHdatatglerr0Shift = 10
	RegisterHcint0FieldHdatatglerr0Mask  = 0x400
)

func (r *RegisterHcint0Type) GetHdatatglerr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHdatatglerr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHdatatglerr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHdatatglerr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHdatatglerr0Mask)
	}
}

const (
	RegisterHcint0FieldHbnaintr0Shift = 11
	RegisterHcint0FieldHbnaintr0Mask  = 0x800
)

func (r *RegisterHcint0Type) GetHbnaintr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHbnaintr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHbnaintr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHbnaintr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHbnaintr0Mask)
	}
}

const (
	RegisterHcint0FieldHxcsxacterr0Shift = 12
	RegisterHcint0FieldHxcsxacterr0Mask  = 0x1000
)

func (r *RegisterHcint0Type) GetHxcsxacterr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHxcsxacterr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHxcsxacterr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHxcsxacterr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHxcsxacterr0Mask)
	}
}

const (
	RegisterHcint0FieldHdesclstrollintr0Shift = 13
	RegisterHcint0FieldHdesclstrollintr0Mask  = 0x2000
)

func (r *RegisterHcint0Type) GetHdesclstrollintr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint0FieldHdesclstrollintr0Mask) != 0
}

func (r *RegisterHcint0Type) SetHdesclstrollintr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint0FieldHdesclstrollintr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint0FieldHdesclstrollintr0Mask)
	}
}

type RegisterHcintmsk0Type uint32

func (r *RegisterHcintmsk0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk0FieldHxfercomplmsk0Shift = 0
	RegisterHcintmsk0FieldHxfercomplmsk0Mask  = 0x1
)

func (r *RegisterHcintmsk0Type) GetHxfercomplmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHxfercomplmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHxfercomplmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHxfercomplmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHxfercomplmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHchhltdmsk0Shift = 1
	RegisterHcintmsk0FieldHchhltdmsk0Mask  = 0x2
)

func (r *RegisterHcintmsk0Type) GetHchhltdmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHchhltdmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHchhltdmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHchhltdmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHchhltdmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHahberrmsk0Shift = 2
	RegisterHcintmsk0FieldHahberrmsk0Mask  = 0x4
)

func (r *RegisterHcintmsk0Type) GetHahberrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHahberrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHahberrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHahberrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHahberrmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHstallmsk0Shift = 3
	RegisterHcintmsk0FieldHstallmsk0Mask  = 0x8
)

func (r *RegisterHcintmsk0Type) GetHstallmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHstallmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHstallmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHstallmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHstallmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHnakmsk0Shift = 4
	RegisterHcintmsk0FieldHnakmsk0Mask  = 0x10
)

func (r *RegisterHcintmsk0Type) GetHnakmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHnakmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHnakmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHnakmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHnakmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHackmsk0Shift = 5
	RegisterHcintmsk0FieldHackmsk0Mask  = 0x20
)

func (r *RegisterHcintmsk0Type) GetHackmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHackmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHackmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHackmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHackmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHnyetmsk0Shift = 6
	RegisterHcintmsk0FieldHnyetmsk0Mask  = 0x40
)

func (r *RegisterHcintmsk0Type) GetHnyetmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHnyetmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHnyetmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHnyetmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHnyetmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHxacterrmsk0Shift = 7
	RegisterHcintmsk0FieldHxacterrmsk0Mask  = 0x80
)

func (r *RegisterHcintmsk0Type) GetHxacterrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHxacterrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHxacterrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHxacterrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHxacterrmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHbblerrmsk0Shift = 8
	RegisterHcintmsk0FieldHbblerrmsk0Mask  = 0x100
)

func (r *RegisterHcintmsk0Type) GetHbblerrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHbblerrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHbblerrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHbblerrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHbblerrmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHfrmovrunmsk0Shift = 9
	RegisterHcintmsk0FieldHfrmovrunmsk0Mask  = 0x200
)

func (r *RegisterHcintmsk0Type) GetHfrmovrunmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHfrmovrunmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHfrmovrunmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHfrmovrunmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHfrmovrunmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHdatatglerrmsk0Shift = 10
	RegisterHcintmsk0FieldHdatatglerrmsk0Mask  = 0x400
)

func (r *RegisterHcintmsk0Type) GetHdatatglerrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHdatatglerrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHdatatglerrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHdatatglerrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHdatatglerrmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHbnaintrmsk0Shift = 11
	RegisterHcintmsk0FieldHbnaintrmsk0Mask  = 0x800
)

func (r *RegisterHcintmsk0Type) GetHbnaintrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHbnaintrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHbnaintrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHbnaintrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHbnaintrmsk0Mask)
	}
}

const (
	RegisterHcintmsk0FieldHdesclstrollintrmsk0Shift = 13
	RegisterHcintmsk0FieldHdesclstrollintrmsk0Mask  = 0x2000
)

func (r *RegisterHcintmsk0Type) GetHdesclstrollintrmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk0FieldHdesclstrollintrmsk0Mask) != 0
}

func (r *RegisterHcintmsk0Type) SetHdesclstrollintrmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk0FieldHdesclstrollintrmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk0FieldHdesclstrollintrmsk0Mask)
	}
}

type RegisterHctsiz0Type uint32

func (r *RegisterHctsiz0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz0FieldHxfersize0Shift = 0
	RegisterHctsiz0FieldHxfersize0Mask  = 0x7ffff
)

func (r *RegisterHctsiz0Type) GetHxfersize0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz0FieldHxfersize0Mask) >> RegisterHctsiz0FieldHxfersize0Shift)
}

func (r *RegisterHctsiz0Type) SetHxfersize0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz0FieldHxfersize0Mask)|(uint32(value)<<RegisterHctsiz0FieldHxfersize0Shift))
}

const (
	RegisterHctsiz0FieldHpktcnt0Shift = 19
	RegisterHctsiz0FieldHpktcnt0Mask  = 0x1ff80000
)

func (r *RegisterHctsiz0Type) GetHpktcnt0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz0FieldHpktcnt0Mask) >> RegisterHctsiz0FieldHpktcnt0Shift)
}

func (r *RegisterHctsiz0Type) SetHpktcnt0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz0FieldHpktcnt0Mask)|(uint32(value)<<RegisterHctsiz0FieldHpktcnt0Shift))
}

const (
	RegisterHctsiz0FieldHpid0Shift = 29
	RegisterHctsiz0FieldHpid0Mask  = 0x60000000
)

func (r *RegisterHctsiz0Type) GetHpid0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz0FieldHpid0Mask) >> RegisterHctsiz0FieldHpid0Shift)
}

func (r *RegisterHctsiz0Type) SetHpid0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz0FieldHpid0Mask)|(uint32(value)<<RegisterHctsiz0FieldHpid0Shift))
}

const (
	RegisterHctsiz0FieldHdopng0Shift = 31
	RegisterHctsiz0FieldHdopng0Mask  = 0x80000000
)

func (r *RegisterHctsiz0Type) GetHdopng0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz0FieldHdopng0Mask) != 0
}

func (r *RegisterHctsiz0Type) SetHdopng0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz0FieldHdopng0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz0FieldHdopng0Mask)
	}
}

type RegisterHcdma0Type uint32

func (r *RegisterHcdma0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma0FieldHdmaaddr0Shift = 0
	RegisterHcdma0FieldHdmaaddr0Mask  = 0xffffffff
)

func (r *RegisterHcdma0Type) GetHdmaaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma0FieldHdmaaddr0Mask) >> RegisterHcdma0FieldHdmaaddr0Shift)
}

func (r *RegisterHcdma0Type) SetHdmaaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma0FieldHdmaaddr0Mask)|(uint32(value)<<RegisterHcdma0FieldHdmaaddr0Shift))
}

type RegisterHcdmab0Type uint32

func (r *RegisterHcdmab0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab0FieldHhcdmab0Shift = 0
	RegisterHcdmab0FieldHhcdmab0Mask  = 0xffffffff
)

func (r *RegisterHcdmab0Type) GetHhcdmab0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab0FieldHhcdmab0Mask) >> RegisterHcdmab0FieldHhcdmab0Shift)
}

type RegisterHcchar1Type uint32

func (r *RegisterHcchar1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar1FieldHmps1Shift = 0
	RegisterHcchar1FieldHmps1Mask  = 0x7ff
)

func (r *RegisterHcchar1Type) GetHmps1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHmps1Mask) >> RegisterHcchar1FieldHmps1Shift)
}

func (r *RegisterHcchar1Type) SetHmps1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHmps1Mask)|(uint32(value)<<RegisterHcchar1FieldHmps1Shift))
}

const (
	RegisterHcchar1FieldHepnum1Shift = 11
	RegisterHcchar1FieldHepnum1Mask  = 0x7800
)

func (r *RegisterHcchar1Type) GetHepnum1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHepnum1Mask) >> RegisterHcchar1FieldHepnum1Shift)
}

func (r *RegisterHcchar1Type) SetHepnum1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHepnum1Mask)|(uint32(value)<<RegisterHcchar1FieldHepnum1Shift))
}

const (
	RegisterHcchar1FieldHepdir1Shift = 15
	RegisterHcchar1FieldHepdir1Mask  = 0x8000
)

func (r *RegisterHcchar1Type) GetHepdir1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHepdir1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHepdir1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHepdir1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHepdir1Mask)
	}
}

const (
	RegisterHcchar1FieldHlspddev1Shift = 17
	RegisterHcchar1FieldHlspddev1Mask  = 0x20000
)

func (r *RegisterHcchar1Type) GetHlspddev1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHlspddev1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHlspddev1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHlspddev1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHlspddev1Mask)
	}
}

const (
	RegisterHcchar1FieldHeptype1Shift = 18
	RegisterHcchar1FieldHeptype1Mask  = 0xc0000
)

func (r *RegisterHcchar1Type) GetHeptype1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHeptype1Mask) >> RegisterHcchar1FieldHeptype1Shift)
}

func (r *RegisterHcchar1Type) SetHeptype1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHeptype1Mask)|(uint32(value)<<RegisterHcchar1FieldHeptype1Shift))
}

const (
	RegisterHcchar1FieldHec1Shift = 21
	RegisterHcchar1FieldHec1Mask  = 0x200000
)

func (r *RegisterHcchar1Type) GetHec1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHec1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHec1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHec1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHec1Mask)
	}
}

const (
	RegisterHcchar1FieldHdevaddr1Shift = 22
	RegisterHcchar1FieldHdevaddr1Mask  = 0x1fc00000
)

func (r *RegisterHcchar1Type) GetHdevaddr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHdevaddr1Mask) >> RegisterHcchar1FieldHdevaddr1Shift)
}

func (r *RegisterHcchar1Type) SetHdevaddr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHdevaddr1Mask)|(uint32(value)<<RegisterHcchar1FieldHdevaddr1Shift))
}

const (
	RegisterHcchar1FieldHoddfrm1Shift = 29
	RegisterHcchar1FieldHoddfrm1Mask  = 0x20000000
)

func (r *RegisterHcchar1Type) GetHoddfrm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHoddfrm1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHoddfrm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHoddfrm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHoddfrm1Mask)
	}
}

const (
	RegisterHcchar1FieldHchdis1Shift = 30
	RegisterHcchar1FieldHchdis1Mask  = 0x40000000
)

func (r *RegisterHcchar1Type) GetHchdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHchdis1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHchdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHchdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHchdis1Mask)
	}
}

const (
	RegisterHcchar1FieldHchena1Shift = 31
	RegisterHcchar1FieldHchena1Mask  = 0x80000000
)

func (r *RegisterHcchar1Type) GetHchena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar1FieldHchena1Mask) != 0
}

func (r *RegisterHcchar1Type) SetHchena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar1FieldHchena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar1FieldHchena1Mask)
	}
}

type RegisterHcint1Type uint32

func (r *RegisterHcint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint1FieldHxfercompl1Shift = 0
	RegisterHcint1FieldHxfercompl1Mask  = 0x1
)

func (r *RegisterHcint1Type) GetHxfercompl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHxfercompl1Mask) != 0
}

func (r *RegisterHcint1Type) SetHxfercompl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHxfercompl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHxfercompl1Mask)
	}
}

const (
	RegisterHcint1FieldHchhltd1Shift = 1
	RegisterHcint1FieldHchhltd1Mask  = 0x2
)

func (r *RegisterHcint1Type) GetHchhltd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHchhltd1Mask) != 0
}

func (r *RegisterHcint1Type) SetHchhltd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHchhltd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHchhltd1Mask)
	}
}

const (
	RegisterHcint1FieldHahberr1Shift = 2
	RegisterHcint1FieldHahberr1Mask  = 0x4
)

func (r *RegisterHcint1Type) GetHahberr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHahberr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHahberr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHahberr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHahberr1Mask)
	}
}

const (
	RegisterHcint1FieldHstall1Shift = 3
	RegisterHcint1FieldHstall1Mask  = 0x8
)

func (r *RegisterHcint1Type) GetHstall1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHstall1Mask) != 0
}

func (r *RegisterHcint1Type) SetHstall1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHstall1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHstall1Mask)
	}
}

const (
	RegisterHcint1FieldHnack1Shift = 4
	RegisterHcint1FieldHnack1Mask  = 0x10
)

func (r *RegisterHcint1Type) GetHnack1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHnack1Mask) != 0
}

func (r *RegisterHcint1Type) SetHnack1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHnack1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHnack1Mask)
	}
}

const (
	RegisterHcint1FieldHack1Shift = 5
	RegisterHcint1FieldHack1Mask  = 0x20
)

func (r *RegisterHcint1Type) GetHack1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHack1Mask) != 0
}

func (r *RegisterHcint1Type) SetHack1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHack1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHack1Mask)
	}
}

const (
	RegisterHcint1FieldHnyet1Shift = 6
	RegisterHcint1FieldHnyet1Mask  = 0x40
)

func (r *RegisterHcint1Type) GetHnyet1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHnyet1Mask) != 0
}

func (r *RegisterHcint1Type) SetHnyet1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHnyet1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHnyet1Mask)
	}
}

const (
	RegisterHcint1FieldHxacterr1Shift = 7
	RegisterHcint1FieldHxacterr1Mask  = 0x80
)

func (r *RegisterHcint1Type) GetHxacterr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHxacterr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHxacterr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHxacterr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHxacterr1Mask)
	}
}

const (
	RegisterHcint1FieldHbblerr1Shift = 8
	RegisterHcint1FieldHbblerr1Mask  = 0x100
)

func (r *RegisterHcint1Type) GetHbblerr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHbblerr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHbblerr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHbblerr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHbblerr1Mask)
	}
}

const (
	RegisterHcint1FieldHfrmovrun1Shift = 9
	RegisterHcint1FieldHfrmovrun1Mask  = 0x200
)

func (r *RegisterHcint1Type) GetHfrmovrun1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHfrmovrun1Mask) != 0
}

func (r *RegisterHcint1Type) SetHfrmovrun1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHfrmovrun1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHfrmovrun1Mask)
	}
}

const (
	RegisterHcint1FieldHdatatglerr1Shift = 10
	RegisterHcint1FieldHdatatglerr1Mask  = 0x400
)

func (r *RegisterHcint1Type) GetHdatatglerr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHdatatglerr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHdatatglerr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHdatatglerr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHdatatglerr1Mask)
	}
}

const (
	RegisterHcint1FieldHbnaintr1Shift = 11
	RegisterHcint1FieldHbnaintr1Mask  = 0x800
)

func (r *RegisterHcint1Type) GetHbnaintr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHbnaintr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHbnaintr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHbnaintr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHbnaintr1Mask)
	}
}

const (
	RegisterHcint1FieldHxcsxacterr1Shift = 12
	RegisterHcint1FieldHxcsxacterr1Mask  = 0x1000
)

func (r *RegisterHcint1Type) GetHxcsxacterr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHxcsxacterr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHxcsxacterr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHxcsxacterr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHxcsxacterr1Mask)
	}
}

const (
	RegisterHcint1FieldHdesclstrollintr1Shift = 13
	RegisterHcint1FieldHdesclstrollintr1Mask  = 0x2000
)

func (r *RegisterHcint1Type) GetHdesclstrollintr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint1FieldHdesclstrollintr1Mask) != 0
}

func (r *RegisterHcint1Type) SetHdesclstrollintr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint1FieldHdesclstrollintr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint1FieldHdesclstrollintr1Mask)
	}
}

type RegisterHcintmsk1Type uint32

func (r *RegisterHcintmsk1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk1FieldHxfercomplmsk1Shift = 0
	RegisterHcintmsk1FieldHxfercomplmsk1Mask  = 0x1
)

func (r *RegisterHcintmsk1Type) GetHxfercomplmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHxfercomplmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHxfercomplmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHxfercomplmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHxfercomplmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHchhltdmsk1Shift = 1
	RegisterHcintmsk1FieldHchhltdmsk1Mask  = 0x2
)

func (r *RegisterHcintmsk1Type) GetHchhltdmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHchhltdmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHchhltdmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHchhltdmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHchhltdmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHahberrmsk1Shift = 2
	RegisterHcintmsk1FieldHahberrmsk1Mask  = 0x4
)

func (r *RegisterHcintmsk1Type) GetHahberrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHahberrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHahberrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHahberrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHahberrmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHstallmsk1Shift = 3
	RegisterHcintmsk1FieldHstallmsk1Mask  = 0x8
)

func (r *RegisterHcintmsk1Type) GetHstallmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHstallmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHstallmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHstallmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHstallmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHnakmsk1Shift = 4
	RegisterHcintmsk1FieldHnakmsk1Mask  = 0x10
)

func (r *RegisterHcintmsk1Type) GetHnakmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHnakmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHnakmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHnakmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHnakmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHackmsk1Shift = 5
	RegisterHcintmsk1FieldHackmsk1Mask  = 0x20
)

func (r *RegisterHcintmsk1Type) GetHackmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHackmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHackmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHackmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHackmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHnyetmsk1Shift = 6
	RegisterHcintmsk1FieldHnyetmsk1Mask  = 0x40
)

func (r *RegisterHcintmsk1Type) GetHnyetmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHnyetmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHnyetmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHnyetmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHnyetmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHxacterrmsk1Shift = 7
	RegisterHcintmsk1FieldHxacterrmsk1Mask  = 0x80
)

func (r *RegisterHcintmsk1Type) GetHxacterrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHxacterrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHxacterrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHxacterrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHxacterrmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHbblerrmsk1Shift = 8
	RegisterHcintmsk1FieldHbblerrmsk1Mask  = 0x100
)

func (r *RegisterHcintmsk1Type) GetHbblerrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHbblerrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHbblerrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHbblerrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHbblerrmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHfrmovrunmsk1Shift = 9
	RegisterHcintmsk1FieldHfrmovrunmsk1Mask  = 0x200
)

func (r *RegisterHcintmsk1Type) GetHfrmovrunmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHfrmovrunmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHfrmovrunmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHfrmovrunmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHfrmovrunmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHdatatglerrmsk1Shift = 10
	RegisterHcintmsk1FieldHdatatglerrmsk1Mask  = 0x400
)

func (r *RegisterHcintmsk1Type) GetHdatatglerrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHdatatglerrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHdatatglerrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHdatatglerrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHdatatglerrmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHbnaintrmsk1Shift = 11
	RegisterHcintmsk1FieldHbnaintrmsk1Mask  = 0x800
)

func (r *RegisterHcintmsk1Type) GetHbnaintrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHbnaintrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHbnaintrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHbnaintrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHbnaintrmsk1Mask)
	}
}

const (
	RegisterHcintmsk1FieldHdesclstrollintrmsk1Shift = 13
	RegisterHcintmsk1FieldHdesclstrollintrmsk1Mask  = 0x2000
)

func (r *RegisterHcintmsk1Type) GetHdesclstrollintrmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk1FieldHdesclstrollintrmsk1Mask) != 0
}

func (r *RegisterHcintmsk1Type) SetHdesclstrollintrmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk1FieldHdesclstrollintrmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk1FieldHdesclstrollintrmsk1Mask)
	}
}

type RegisterHctsiz1Type uint32

func (r *RegisterHctsiz1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz1FieldHxfersize1Shift = 0
	RegisterHctsiz1FieldHxfersize1Mask  = 0x7ffff
)

func (r *RegisterHctsiz1Type) GetHxfersize1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz1FieldHxfersize1Mask) >> RegisterHctsiz1FieldHxfersize1Shift)
}

func (r *RegisterHctsiz1Type) SetHxfersize1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz1FieldHxfersize1Mask)|(uint32(value)<<RegisterHctsiz1FieldHxfersize1Shift))
}

const (
	RegisterHctsiz1FieldHpktcnt1Shift = 19
	RegisterHctsiz1FieldHpktcnt1Mask  = 0x1ff80000
)

func (r *RegisterHctsiz1Type) GetHpktcnt1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz1FieldHpktcnt1Mask) >> RegisterHctsiz1FieldHpktcnt1Shift)
}

func (r *RegisterHctsiz1Type) SetHpktcnt1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz1FieldHpktcnt1Mask)|(uint32(value)<<RegisterHctsiz1FieldHpktcnt1Shift))
}

const (
	RegisterHctsiz1FieldHpid1Shift = 29
	RegisterHctsiz1FieldHpid1Mask  = 0x60000000
)

func (r *RegisterHctsiz1Type) GetHpid1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz1FieldHpid1Mask) >> RegisterHctsiz1FieldHpid1Shift)
}

func (r *RegisterHctsiz1Type) SetHpid1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz1FieldHpid1Mask)|(uint32(value)<<RegisterHctsiz1FieldHpid1Shift))
}

const (
	RegisterHctsiz1FieldHdopng1Shift = 31
	RegisterHctsiz1FieldHdopng1Mask  = 0x80000000
)

func (r *RegisterHctsiz1Type) GetHdopng1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz1FieldHdopng1Mask) != 0
}

func (r *RegisterHctsiz1Type) SetHdopng1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz1FieldHdopng1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz1FieldHdopng1Mask)
	}
}

type RegisterHcdma1Type uint32

func (r *RegisterHcdma1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma1FieldHdmaaddr1Shift = 0
	RegisterHcdma1FieldHdmaaddr1Mask  = 0xffffffff
)

func (r *RegisterHcdma1Type) GetHdmaaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma1FieldHdmaaddr1Mask) >> RegisterHcdma1FieldHdmaaddr1Shift)
}

func (r *RegisterHcdma1Type) SetHdmaaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma1FieldHdmaaddr1Mask)|(uint32(value)<<RegisterHcdma1FieldHdmaaddr1Shift))
}

type RegisterHcdmab1Type uint32

func (r *RegisterHcdmab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab1FieldHhcdmab1Shift = 0
	RegisterHcdmab1FieldHhcdmab1Mask  = 0xffffffff
)

func (r *RegisterHcdmab1Type) GetHhcdmab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab1FieldHhcdmab1Mask) >> RegisterHcdmab1FieldHhcdmab1Shift)
}

type RegisterHcchar2Type uint32

func (r *RegisterHcchar2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar2FieldHmps2Shift = 0
	RegisterHcchar2FieldHmps2Mask  = 0x7ff
)

func (r *RegisterHcchar2Type) GetHmps2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHmps2Mask) >> RegisterHcchar2FieldHmps2Shift)
}

func (r *RegisterHcchar2Type) SetHmps2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHmps2Mask)|(uint32(value)<<RegisterHcchar2FieldHmps2Shift))
}

const (
	RegisterHcchar2FieldHepnum2Shift = 11
	RegisterHcchar2FieldHepnum2Mask  = 0x7800
)

func (r *RegisterHcchar2Type) GetHepnum2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHepnum2Mask) >> RegisterHcchar2FieldHepnum2Shift)
}

func (r *RegisterHcchar2Type) SetHepnum2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHepnum2Mask)|(uint32(value)<<RegisterHcchar2FieldHepnum2Shift))
}

const (
	RegisterHcchar2FieldHepdir2Shift = 15
	RegisterHcchar2FieldHepdir2Mask  = 0x8000
)

func (r *RegisterHcchar2Type) GetHepdir2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHepdir2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHepdir2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHepdir2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHepdir2Mask)
	}
}

const (
	RegisterHcchar2FieldHlspddev2Shift = 17
	RegisterHcchar2FieldHlspddev2Mask  = 0x20000
)

func (r *RegisterHcchar2Type) GetHlspddev2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHlspddev2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHlspddev2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHlspddev2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHlspddev2Mask)
	}
}

const (
	RegisterHcchar2FieldHeptype2Shift = 18
	RegisterHcchar2FieldHeptype2Mask  = 0xc0000
)

func (r *RegisterHcchar2Type) GetHeptype2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHeptype2Mask) >> RegisterHcchar2FieldHeptype2Shift)
}

func (r *RegisterHcchar2Type) SetHeptype2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHeptype2Mask)|(uint32(value)<<RegisterHcchar2FieldHeptype2Shift))
}

const (
	RegisterHcchar2FieldHec2Shift = 21
	RegisterHcchar2FieldHec2Mask  = 0x200000
)

func (r *RegisterHcchar2Type) GetHec2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHec2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHec2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHec2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHec2Mask)
	}
}

const (
	RegisterHcchar2FieldHdevaddr2Shift = 22
	RegisterHcchar2FieldHdevaddr2Mask  = 0x1fc00000
)

func (r *RegisterHcchar2Type) GetHdevaddr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHdevaddr2Mask) >> RegisterHcchar2FieldHdevaddr2Shift)
}

func (r *RegisterHcchar2Type) SetHdevaddr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHdevaddr2Mask)|(uint32(value)<<RegisterHcchar2FieldHdevaddr2Shift))
}

const (
	RegisterHcchar2FieldHoddfrm2Shift = 29
	RegisterHcchar2FieldHoddfrm2Mask  = 0x20000000
)

func (r *RegisterHcchar2Type) GetHoddfrm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHoddfrm2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHoddfrm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHoddfrm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHoddfrm2Mask)
	}
}

const (
	RegisterHcchar2FieldHchdis2Shift = 30
	RegisterHcchar2FieldHchdis2Mask  = 0x40000000
)

func (r *RegisterHcchar2Type) GetHchdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHchdis2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHchdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHchdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHchdis2Mask)
	}
}

const (
	RegisterHcchar2FieldHchena2Shift = 31
	RegisterHcchar2FieldHchena2Mask  = 0x80000000
)

func (r *RegisterHcchar2Type) GetHchena2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar2FieldHchena2Mask) != 0
}

func (r *RegisterHcchar2Type) SetHchena2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar2FieldHchena2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar2FieldHchena2Mask)
	}
}

type RegisterHcint2Type uint32

func (r *RegisterHcint2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint2FieldHxfercompl2Shift = 0
	RegisterHcint2FieldHxfercompl2Mask  = 0x1
)

func (r *RegisterHcint2Type) GetHxfercompl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHxfercompl2Mask) != 0
}

func (r *RegisterHcint2Type) SetHxfercompl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHxfercompl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHxfercompl2Mask)
	}
}

const (
	RegisterHcint2FieldHchhltd2Shift = 1
	RegisterHcint2FieldHchhltd2Mask  = 0x2
)

func (r *RegisterHcint2Type) GetHchhltd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHchhltd2Mask) != 0
}

func (r *RegisterHcint2Type) SetHchhltd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHchhltd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHchhltd2Mask)
	}
}

const (
	RegisterHcint2FieldHahberr2Shift = 2
	RegisterHcint2FieldHahberr2Mask  = 0x4
)

func (r *RegisterHcint2Type) GetHahberr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHahberr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHahberr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHahberr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHahberr2Mask)
	}
}

const (
	RegisterHcint2FieldHstall2Shift = 3
	RegisterHcint2FieldHstall2Mask  = 0x8
)

func (r *RegisterHcint2Type) GetHstall2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHstall2Mask) != 0
}

func (r *RegisterHcint2Type) SetHstall2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHstall2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHstall2Mask)
	}
}

const (
	RegisterHcint2FieldHnack2Shift = 4
	RegisterHcint2FieldHnack2Mask  = 0x10
)

func (r *RegisterHcint2Type) GetHnack2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHnack2Mask) != 0
}

func (r *RegisterHcint2Type) SetHnack2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHnack2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHnack2Mask)
	}
}

const (
	RegisterHcint2FieldHack2Shift = 5
	RegisterHcint2FieldHack2Mask  = 0x20
)

func (r *RegisterHcint2Type) GetHack2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHack2Mask) != 0
}

func (r *RegisterHcint2Type) SetHack2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHack2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHack2Mask)
	}
}

const (
	RegisterHcint2FieldHnyet2Shift = 6
	RegisterHcint2FieldHnyet2Mask  = 0x40
)

func (r *RegisterHcint2Type) GetHnyet2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHnyet2Mask) != 0
}

func (r *RegisterHcint2Type) SetHnyet2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHnyet2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHnyet2Mask)
	}
}

const (
	RegisterHcint2FieldHxacterr2Shift = 7
	RegisterHcint2FieldHxacterr2Mask  = 0x80
)

func (r *RegisterHcint2Type) GetHxacterr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHxacterr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHxacterr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHxacterr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHxacterr2Mask)
	}
}

const (
	RegisterHcint2FieldHbblerr2Shift = 8
	RegisterHcint2FieldHbblerr2Mask  = 0x100
)

func (r *RegisterHcint2Type) GetHbblerr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHbblerr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHbblerr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHbblerr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHbblerr2Mask)
	}
}

const (
	RegisterHcint2FieldHfrmovrun2Shift = 9
	RegisterHcint2FieldHfrmovrun2Mask  = 0x200
)

func (r *RegisterHcint2Type) GetHfrmovrun2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHfrmovrun2Mask) != 0
}

func (r *RegisterHcint2Type) SetHfrmovrun2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHfrmovrun2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHfrmovrun2Mask)
	}
}

const (
	RegisterHcint2FieldHdatatglerr2Shift = 10
	RegisterHcint2FieldHdatatglerr2Mask  = 0x400
)

func (r *RegisterHcint2Type) GetHdatatglerr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHdatatglerr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHdatatglerr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHdatatglerr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHdatatglerr2Mask)
	}
}

const (
	RegisterHcint2FieldHbnaintr2Shift = 11
	RegisterHcint2FieldHbnaintr2Mask  = 0x800
)

func (r *RegisterHcint2Type) GetHbnaintr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHbnaintr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHbnaintr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHbnaintr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHbnaintr2Mask)
	}
}

const (
	RegisterHcint2FieldHxcsxacterr2Shift = 12
	RegisterHcint2FieldHxcsxacterr2Mask  = 0x1000
)

func (r *RegisterHcint2Type) GetHxcsxacterr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHxcsxacterr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHxcsxacterr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHxcsxacterr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHxcsxacterr2Mask)
	}
}

const (
	RegisterHcint2FieldHdesclstrollintr2Shift = 13
	RegisterHcint2FieldHdesclstrollintr2Mask  = 0x2000
)

func (r *RegisterHcint2Type) GetHdesclstrollintr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint2FieldHdesclstrollintr2Mask) != 0
}

func (r *RegisterHcint2Type) SetHdesclstrollintr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint2FieldHdesclstrollintr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint2FieldHdesclstrollintr2Mask)
	}
}

type RegisterHcintmsk2Type uint32

func (r *RegisterHcintmsk2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk2FieldHxfercomplmsk2Shift = 0
	RegisterHcintmsk2FieldHxfercomplmsk2Mask  = 0x1
)

func (r *RegisterHcintmsk2Type) GetHxfercomplmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHxfercomplmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHxfercomplmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHxfercomplmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHxfercomplmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHchhltdmsk2Shift = 1
	RegisterHcintmsk2FieldHchhltdmsk2Mask  = 0x2
)

func (r *RegisterHcintmsk2Type) GetHchhltdmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHchhltdmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHchhltdmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHchhltdmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHchhltdmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHahberrmsk2Shift = 2
	RegisterHcintmsk2FieldHahberrmsk2Mask  = 0x4
)

func (r *RegisterHcintmsk2Type) GetHahberrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHahberrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHahberrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHahberrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHahberrmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHstallmsk2Shift = 3
	RegisterHcintmsk2FieldHstallmsk2Mask  = 0x8
)

func (r *RegisterHcintmsk2Type) GetHstallmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHstallmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHstallmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHstallmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHstallmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHnakmsk2Shift = 4
	RegisterHcintmsk2FieldHnakmsk2Mask  = 0x10
)

func (r *RegisterHcintmsk2Type) GetHnakmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHnakmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHnakmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHnakmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHnakmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHackmsk2Shift = 5
	RegisterHcintmsk2FieldHackmsk2Mask  = 0x20
)

func (r *RegisterHcintmsk2Type) GetHackmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHackmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHackmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHackmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHackmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHnyetmsk2Shift = 6
	RegisterHcintmsk2FieldHnyetmsk2Mask  = 0x40
)

func (r *RegisterHcintmsk2Type) GetHnyetmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHnyetmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHnyetmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHnyetmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHnyetmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHxacterrmsk2Shift = 7
	RegisterHcintmsk2FieldHxacterrmsk2Mask  = 0x80
)

func (r *RegisterHcintmsk2Type) GetHxacterrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHxacterrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHxacterrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHxacterrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHxacterrmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHbblerrmsk2Shift = 8
	RegisterHcintmsk2FieldHbblerrmsk2Mask  = 0x100
)

func (r *RegisterHcintmsk2Type) GetHbblerrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHbblerrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHbblerrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHbblerrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHbblerrmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHfrmovrunmsk2Shift = 9
	RegisterHcintmsk2FieldHfrmovrunmsk2Mask  = 0x200
)

func (r *RegisterHcintmsk2Type) GetHfrmovrunmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHfrmovrunmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHfrmovrunmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHfrmovrunmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHfrmovrunmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHdatatglerrmsk2Shift = 10
	RegisterHcintmsk2FieldHdatatglerrmsk2Mask  = 0x400
)

func (r *RegisterHcintmsk2Type) GetHdatatglerrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHdatatglerrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHdatatglerrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHdatatglerrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHdatatglerrmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHbnaintrmsk2Shift = 11
	RegisterHcintmsk2FieldHbnaintrmsk2Mask  = 0x800
)

func (r *RegisterHcintmsk2Type) GetHbnaintrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHbnaintrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHbnaintrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHbnaintrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHbnaintrmsk2Mask)
	}
}

const (
	RegisterHcintmsk2FieldHdesclstrollintrmsk2Shift = 13
	RegisterHcintmsk2FieldHdesclstrollintrmsk2Mask  = 0x2000
)

func (r *RegisterHcintmsk2Type) GetHdesclstrollintrmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk2FieldHdesclstrollintrmsk2Mask) != 0
}

func (r *RegisterHcintmsk2Type) SetHdesclstrollintrmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk2FieldHdesclstrollintrmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk2FieldHdesclstrollintrmsk2Mask)
	}
}

type RegisterHctsiz2Type uint32

func (r *RegisterHctsiz2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz2FieldHxfersize2Shift = 0
	RegisterHctsiz2FieldHxfersize2Mask  = 0x7ffff
)

func (r *RegisterHctsiz2Type) GetHxfersize2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz2FieldHxfersize2Mask) >> RegisterHctsiz2FieldHxfersize2Shift)
}

func (r *RegisterHctsiz2Type) SetHxfersize2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz2FieldHxfersize2Mask)|(uint32(value)<<RegisterHctsiz2FieldHxfersize2Shift))
}

const (
	RegisterHctsiz2FieldHpktcnt2Shift = 19
	RegisterHctsiz2FieldHpktcnt2Mask  = 0x1ff80000
)

func (r *RegisterHctsiz2Type) GetHpktcnt2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz2FieldHpktcnt2Mask) >> RegisterHctsiz2FieldHpktcnt2Shift)
}

func (r *RegisterHctsiz2Type) SetHpktcnt2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz2FieldHpktcnt2Mask)|(uint32(value)<<RegisterHctsiz2FieldHpktcnt2Shift))
}

const (
	RegisterHctsiz2FieldHpid2Shift = 29
	RegisterHctsiz2FieldHpid2Mask  = 0x60000000
)

func (r *RegisterHctsiz2Type) GetHpid2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz2FieldHpid2Mask) >> RegisterHctsiz2FieldHpid2Shift)
}

func (r *RegisterHctsiz2Type) SetHpid2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz2FieldHpid2Mask)|(uint32(value)<<RegisterHctsiz2FieldHpid2Shift))
}

const (
	RegisterHctsiz2FieldHdopng2Shift = 31
	RegisterHctsiz2FieldHdopng2Mask  = 0x80000000
)

func (r *RegisterHctsiz2Type) GetHdopng2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz2FieldHdopng2Mask) != 0
}

func (r *RegisterHctsiz2Type) SetHdopng2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz2FieldHdopng2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz2FieldHdopng2Mask)
	}
}

type RegisterHcdma2Type uint32

func (r *RegisterHcdma2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma2FieldHdmaaddr2Shift = 0
	RegisterHcdma2FieldHdmaaddr2Mask  = 0xffffffff
)

func (r *RegisterHcdma2Type) GetHdmaaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma2FieldHdmaaddr2Mask) >> RegisterHcdma2FieldHdmaaddr2Shift)
}

func (r *RegisterHcdma2Type) SetHdmaaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma2FieldHdmaaddr2Mask)|(uint32(value)<<RegisterHcdma2FieldHdmaaddr2Shift))
}

type RegisterHcdmab2Type uint32

func (r *RegisterHcdmab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab2FieldHhcdmab2Shift = 0
	RegisterHcdmab2FieldHhcdmab2Mask  = 0xffffffff
)

func (r *RegisterHcdmab2Type) GetHhcdmab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab2FieldHhcdmab2Mask) >> RegisterHcdmab2FieldHhcdmab2Shift)
}

type RegisterHcchar3Type uint32

func (r *RegisterHcchar3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar3FieldHmps3Shift = 0
	RegisterHcchar3FieldHmps3Mask  = 0x7ff
)

func (r *RegisterHcchar3Type) GetHmps3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHmps3Mask) >> RegisterHcchar3FieldHmps3Shift)
}

func (r *RegisterHcchar3Type) SetHmps3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHmps3Mask)|(uint32(value)<<RegisterHcchar3FieldHmps3Shift))
}

const (
	RegisterHcchar3FieldHepnum3Shift = 11
	RegisterHcchar3FieldHepnum3Mask  = 0x7800
)

func (r *RegisterHcchar3Type) GetHepnum3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHepnum3Mask) >> RegisterHcchar3FieldHepnum3Shift)
}

func (r *RegisterHcchar3Type) SetHepnum3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHepnum3Mask)|(uint32(value)<<RegisterHcchar3FieldHepnum3Shift))
}

const (
	RegisterHcchar3FieldHepdir3Shift = 15
	RegisterHcchar3FieldHepdir3Mask  = 0x8000
)

func (r *RegisterHcchar3Type) GetHepdir3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHepdir3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHepdir3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHepdir3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHepdir3Mask)
	}
}

const (
	RegisterHcchar3FieldHlspddev3Shift = 17
	RegisterHcchar3FieldHlspddev3Mask  = 0x20000
)

func (r *RegisterHcchar3Type) GetHlspddev3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHlspddev3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHlspddev3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHlspddev3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHlspddev3Mask)
	}
}

const (
	RegisterHcchar3FieldHeptype3Shift = 18
	RegisterHcchar3FieldHeptype3Mask  = 0xc0000
)

func (r *RegisterHcchar3Type) GetHeptype3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHeptype3Mask) >> RegisterHcchar3FieldHeptype3Shift)
}

func (r *RegisterHcchar3Type) SetHeptype3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHeptype3Mask)|(uint32(value)<<RegisterHcchar3FieldHeptype3Shift))
}

const (
	RegisterHcchar3FieldHec3Shift = 21
	RegisterHcchar3FieldHec3Mask  = 0x200000
)

func (r *RegisterHcchar3Type) GetHec3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHec3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHec3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHec3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHec3Mask)
	}
}

const (
	RegisterHcchar3FieldHdevaddr3Shift = 22
	RegisterHcchar3FieldHdevaddr3Mask  = 0x1fc00000
)

func (r *RegisterHcchar3Type) GetHdevaddr3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHdevaddr3Mask) >> RegisterHcchar3FieldHdevaddr3Shift)
}

func (r *RegisterHcchar3Type) SetHdevaddr3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHdevaddr3Mask)|(uint32(value)<<RegisterHcchar3FieldHdevaddr3Shift))
}

const (
	RegisterHcchar3FieldHoddfrm3Shift = 29
	RegisterHcchar3FieldHoddfrm3Mask  = 0x20000000
)

func (r *RegisterHcchar3Type) GetHoddfrm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHoddfrm3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHoddfrm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHoddfrm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHoddfrm3Mask)
	}
}

const (
	RegisterHcchar3FieldHchdis3Shift = 30
	RegisterHcchar3FieldHchdis3Mask  = 0x40000000
)

func (r *RegisterHcchar3Type) GetHchdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHchdis3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHchdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHchdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHchdis3Mask)
	}
}

const (
	RegisterHcchar3FieldHchena3Shift = 31
	RegisterHcchar3FieldHchena3Mask  = 0x80000000
)

func (r *RegisterHcchar3Type) GetHchena3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar3FieldHchena3Mask) != 0
}

func (r *RegisterHcchar3Type) SetHchena3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar3FieldHchena3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar3FieldHchena3Mask)
	}
}

type RegisterHcint3Type uint32

func (r *RegisterHcint3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint3FieldHxfercompl3Shift = 0
	RegisterHcint3FieldHxfercompl3Mask  = 0x1
)

func (r *RegisterHcint3Type) GetHxfercompl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHxfercompl3Mask) != 0
}

func (r *RegisterHcint3Type) SetHxfercompl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHxfercompl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHxfercompl3Mask)
	}
}

const (
	RegisterHcint3FieldHchhltd3Shift = 1
	RegisterHcint3FieldHchhltd3Mask  = 0x2
)

func (r *RegisterHcint3Type) GetHchhltd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHchhltd3Mask) != 0
}

func (r *RegisterHcint3Type) SetHchhltd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHchhltd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHchhltd3Mask)
	}
}

const (
	RegisterHcint3FieldHahberr3Shift = 2
	RegisterHcint3FieldHahberr3Mask  = 0x4
)

func (r *RegisterHcint3Type) GetHahberr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHahberr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHahberr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHahberr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHahberr3Mask)
	}
}

const (
	RegisterHcint3FieldHstall3Shift = 3
	RegisterHcint3FieldHstall3Mask  = 0x8
)

func (r *RegisterHcint3Type) GetHstall3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHstall3Mask) != 0
}

func (r *RegisterHcint3Type) SetHstall3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHstall3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHstall3Mask)
	}
}

const (
	RegisterHcint3FieldHnack3Shift = 4
	RegisterHcint3FieldHnack3Mask  = 0x10
)

func (r *RegisterHcint3Type) GetHnack3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHnack3Mask) != 0
}

func (r *RegisterHcint3Type) SetHnack3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHnack3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHnack3Mask)
	}
}

const (
	RegisterHcint3FieldHack3Shift = 5
	RegisterHcint3FieldHack3Mask  = 0x20
)

func (r *RegisterHcint3Type) GetHack3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHack3Mask) != 0
}

func (r *RegisterHcint3Type) SetHack3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHack3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHack3Mask)
	}
}

const (
	RegisterHcint3FieldHnyet3Shift = 6
	RegisterHcint3FieldHnyet3Mask  = 0x40
)

func (r *RegisterHcint3Type) GetHnyet3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHnyet3Mask) != 0
}

func (r *RegisterHcint3Type) SetHnyet3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHnyet3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHnyet3Mask)
	}
}

const (
	RegisterHcint3FieldHxacterr3Shift = 7
	RegisterHcint3FieldHxacterr3Mask  = 0x80
)

func (r *RegisterHcint3Type) GetHxacterr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHxacterr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHxacterr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHxacterr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHxacterr3Mask)
	}
}

const (
	RegisterHcint3FieldHbblerr3Shift = 8
	RegisterHcint3FieldHbblerr3Mask  = 0x100
)

func (r *RegisterHcint3Type) GetHbblerr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHbblerr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHbblerr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHbblerr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHbblerr3Mask)
	}
}

const (
	RegisterHcint3FieldHfrmovrun3Shift = 9
	RegisterHcint3FieldHfrmovrun3Mask  = 0x200
)

func (r *RegisterHcint3Type) GetHfrmovrun3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHfrmovrun3Mask) != 0
}

func (r *RegisterHcint3Type) SetHfrmovrun3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHfrmovrun3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHfrmovrun3Mask)
	}
}

const (
	RegisterHcint3FieldHdatatglerr3Shift = 10
	RegisterHcint3FieldHdatatglerr3Mask  = 0x400
)

func (r *RegisterHcint3Type) GetHdatatglerr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHdatatglerr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHdatatglerr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHdatatglerr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHdatatglerr3Mask)
	}
}

const (
	RegisterHcint3FieldHbnaintr3Shift = 11
	RegisterHcint3FieldHbnaintr3Mask  = 0x800
)

func (r *RegisterHcint3Type) GetHbnaintr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHbnaintr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHbnaintr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHbnaintr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHbnaintr3Mask)
	}
}

const (
	RegisterHcint3FieldHxcsxacterr3Shift = 12
	RegisterHcint3FieldHxcsxacterr3Mask  = 0x1000
)

func (r *RegisterHcint3Type) GetHxcsxacterr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHxcsxacterr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHxcsxacterr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHxcsxacterr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHxcsxacterr3Mask)
	}
}

const (
	RegisterHcint3FieldHdesclstrollintr3Shift = 13
	RegisterHcint3FieldHdesclstrollintr3Mask  = 0x2000
)

func (r *RegisterHcint3Type) GetHdesclstrollintr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint3FieldHdesclstrollintr3Mask) != 0
}

func (r *RegisterHcint3Type) SetHdesclstrollintr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint3FieldHdesclstrollintr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint3FieldHdesclstrollintr3Mask)
	}
}

type RegisterHcintmsk3Type uint32

func (r *RegisterHcintmsk3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk3FieldHxfercomplmsk3Shift = 0
	RegisterHcintmsk3FieldHxfercomplmsk3Mask  = 0x1
)

func (r *RegisterHcintmsk3Type) GetHxfercomplmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHxfercomplmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHxfercomplmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHxfercomplmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHxfercomplmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHchhltdmsk3Shift = 1
	RegisterHcintmsk3FieldHchhltdmsk3Mask  = 0x2
)

func (r *RegisterHcintmsk3Type) GetHchhltdmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHchhltdmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHchhltdmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHchhltdmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHchhltdmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHahberrmsk3Shift = 2
	RegisterHcintmsk3FieldHahberrmsk3Mask  = 0x4
)

func (r *RegisterHcintmsk3Type) GetHahberrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHahberrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHahberrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHahberrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHahberrmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHstallmsk3Shift = 3
	RegisterHcintmsk3FieldHstallmsk3Mask  = 0x8
)

func (r *RegisterHcintmsk3Type) GetHstallmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHstallmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHstallmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHstallmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHstallmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHnakmsk3Shift = 4
	RegisterHcintmsk3FieldHnakmsk3Mask  = 0x10
)

func (r *RegisterHcintmsk3Type) GetHnakmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHnakmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHnakmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHnakmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHnakmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHackmsk3Shift = 5
	RegisterHcintmsk3FieldHackmsk3Mask  = 0x20
)

func (r *RegisterHcintmsk3Type) GetHackmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHackmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHackmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHackmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHackmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHnyetmsk3Shift = 6
	RegisterHcintmsk3FieldHnyetmsk3Mask  = 0x40
)

func (r *RegisterHcintmsk3Type) GetHnyetmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHnyetmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHnyetmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHnyetmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHnyetmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHxacterrmsk3Shift = 7
	RegisterHcintmsk3FieldHxacterrmsk3Mask  = 0x80
)

func (r *RegisterHcintmsk3Type) GetHxacterrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHxacterrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHxacterrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHxacterrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHxacterrmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHbblerrmsk3Shift = 8
	RegisterHcintmsk3FieldHbblerrmsk3Mask  = 0x100
)

func (r *RegisterHcintmsk3Type) GetHbblerrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHbblerrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHbblerrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHbblerrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHbblerrmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHfrmovrunmsk3Shift = 9
	RegisterHcintmsk3FieldHfrmovrunmsk3Mask  = 0x200
)

func (r *RegisterHcintmsk3Type) GetHfrmovrunmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHfrmovrunmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHfrmovrunmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHfrmovrunmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHfrmovrunmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHdatatglerrmsk3Shift = 10
	RegisterHcintmsk3FieldHdatatglerrmsk3Mask  = 0x400
)

func (r *RegisterHcintmsk3Type) GetHdatatglerrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHdatatglerrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHdatatglerrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHdatatglerrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHdatatglerrmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHbnaintrmsk3Shift = 11
	RegisterHcintmsk3FieldHbnaintrmsk3Mask  = 0x800
)

func (r *RegisterHcintmsk3Type) GetHbnaintrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHbnaintrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHbnaintrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHbnaintrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHbnaintrmsk3Mask)
	}
}

const (
	RegisterHcintmsk3FieldHdesclstrollintrmsk3Shift = 13
	RegisterHcintmsk3FieldHdesclstrollintrmsk3Mask  = 0x2000
)

func (r *RegisterHcintmsk3Type) GetHdesclstrollintrmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk3FieldHdesclstrollintrmsk3Mask) != 0
}

func (r *RegisterHcintmsk3Type) SetHdesclstrollintrmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk3FieldHdesclstrollintrmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk3FieldHdesclstrollintrmsk3Mask)
	}
}

type RegisterHctsiz3Type uint32

func (r *RegisterHctsiz3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz3FieldHxfersize3Shift = 0
	RegisterHctsiz3FieldHxfersize3Mask  = 0x7ffff
)

func (r *RegisterHctsiz3Type) GetHxfersize3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz3FieldHxfersize3Mask) >> RegisterHctsiz3FieldHxfersize3Shift)
}

func (r *RegisterHctsiz3Type) SetHxfersize3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz3FieldHxfersize3Mask)|(uint32(value)<<RegisterHctsiz3FieldHxfersize3Shift))
}

const (
	RegisterHctsiz3FieldHpktcnt3Shift = 19
	RegisterHctsiz3FieldHpktcnt3Mask  = 0x1ff80000
)

func (r *RegisterHctsiz3Type) GetHpktcnt3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz3FieldHpktcnt3Mask) >> RegisterHctsiz3FieldHpktcnt3Shift)
}

func (r *RegisterHctsiz3Type) SetHpktcnt3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz3FieldHpktcnt3Mask)|(uint32(value)<<RegisterHctsiz3FieldHpktcnt3Shift))
}

const (
	RegisterHctsiz3FieldHpid3Shift = 29
	RegisterHctsiz3FieldHpid3Mask  = 0x60000000
)

func (r *RegisterHctsiz3Type) GetHpid3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz3FieldHpid3Mask) >> RegisterHctsiz3FieldHpid3Shift)
}

func (r *RegisterHctsiz3Type) SetHpid3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz3FieldHpid3Mask)|(uint32(value)<<RegisterHctsiz3FieldHpid3Shift))
}

const (
	RegisterHctsiz3FieldHdopng3Shift = 31
	RegisterHctsiz3FieldHdopng3Mask  = 0x80000000
)

func (r *RegisterHctsiz3Type) GetHdopng3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz3FieldHdopng3Mask) != 0
}

func (r *RegisterHctsiz3Type) SetHdopng3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz3FieldHdopng3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz3FieldHdopng3Mask)
	}
}

type RegisterHcdma3Type uint32

func (r *RegisterHcdma3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma3FieldHdmaaddr3Shift = 0
	RegisterHcdma3FieldHdmaaddr3Mask  = 0xffffffff
)

func (r *RegisterHcdma3Type) GetHdmaaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma3FieldHdmaaddr3Mask) >> RegisterHcdma3FieldHdmaaddr3Shift)
}

func (r *RegisterHcdma3Type) SetHdmaaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma3FieldHdmaaddr3Mask)|(uint32(value)<<RegisterHcdma3FieldHdmaaddr3Shift))
}

type RegisterHcdmab3Type uint32

func (r *RegisterHcdmab3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab3FieldHhcdmab3Shift = 0
	RegisterHcdmab3FieldHhcdmab3Mask  = 0xffffffff
)

func (r *RegisterHcdmab3Type) GetHhcdmab3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab3FieldHhcdmab3Mask) >> RegisterHcdmab3FieldHhcdmab3Shift)
}

type RegisterHcchar4Type uint32

func (r *RegisterHcchar4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar4FieldHmps4Shift = 0
	RegisterHcchar4FieldHmps4Mask  = 0x7ff
)

func (r *RegisterHcchar4Type) GetHmps4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHmps4Mask) >> RegisterHcchar4FieldHmps4Shift)
}

func (r *RegisterHcchar4Type) SetHmps4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHmps4Mask)|(uint32(value)<<RegisterHcchar4FieldHmps4Shift))
}

const (
	RegisterHcchar4FieldHepnum4Shift = 11
	RegisterHcchar4FieldHepnum4Mask  = 0x7800
)

func (r *RegisterHcchar4Type) GetHepnum4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHepnum4Mask) >> RegisterHcchar4FieldHepnum4Shift)
}

func (r *RegisterHcchar4Type) SetHepnum4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHepnum4Mask)|(uint32(value)<<RegisterHcchar4FieldHepnum4Shift))
}

const (
	RegisterHcchar4FieldHepdir4Shift = 15
	RegisterHcchar4FieldHepdir4Mask  = 0x8000
)

func (r *RegisterHcchar4Type) GetHepdir4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHepdir4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHepdir4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHepdir4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHepdir4Mask)
	}
}

const (
	RegisterHcchar4FieldHlspddev4Shift = 17
	RegisterHcchar4FieldHlspddev4Mask  = 0x20000
)

func (r *RegisterHcchar4Type) GetHlspddev4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHlspddev4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHlspddev4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHlspddev4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHlspddev4Mask)
	}
}

const (
	RegisterHcchar4FieldHeptype4Shift = 18
	RegisterHcchar4FieldHeptype4Mask  = 0xc0000
)

func (r *RegisterHcchar4Type) GetHeptype4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHeptype4Mask) >> RegisterHcchar4FieldHeptype4Shift)
}

func (r *RegisterHcchar4Type) SetHeptype4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHeptype4Mask)|(uint32(value)<<RegisterHcchar4FieldHeptype4Shift))
}

const (
	RegisterHcchar4FieldHec4Shift = 21
	RegisterHcchar4FieldHec4Mask  = 0x200000
)

func (r *RegisterHcchar4Type) GetHec4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHec4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHec4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHec4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHec4Mask)
	}
}

const (
	RegisterHcchar4FieldHdevaddr4Shift = 22
	RegisterHcchar4FieldHdevaddr4Mask  = 0x1fc00000
)

func (r *RegisterHcchar4Type) GetHdevaddr4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHdevaddr4Mask) >> RegisterHcchar4FieldHdevaddr4Shift)
}

func (r *RegisterHcchar4Type) SetHdevaddr4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHdevaddr4Mask)|(uint32(value)<<RegisterHcchar4FieldHdevaddr4Shift))
}

const (
	RegisterHcchar4FieldHoddfrm4Shift = 29
	RegisterHcchar4FieldHoddfrm4Mask  = 0x20000000
)

func (r *RegisterHcchar4Type) GetHoddfrm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHoddfrm4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHoddfrm4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHoddfrm4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHoddfrm4Mask)
	}
}

const (
	RegisterHcchar4FieldHchdis4Shift = 30
	RegisterHcchar4FieldHchdis4Mask  = 0x40000000
)

func (r *RegisterHcchar4Type) GetHchdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHchdis4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHchdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHchdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHchdis4Mask)
	}
}

const (
	RegisterHcchar4FieldHchena4Shift = 31
	RegisterHcchar4FieldHchena4Mask  = 0x80000000
)

func (r *RegisterHcchar4Type) GetHchena4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar4FieldHchena4Mask) != 0
}

func (r *RegisterHcchar4Type) SetHchena4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar4FieldHchena4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar4FieldHchena4Mask)
	}
}

type RegisterHcint4Type uint32

func (r *RegisterHcint4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint4FieldHxfercompl4Shift = 0
	RegisterHcint4FieldHxfercompl4Mask  = 0x1
)

func (r *RegisterHcint4Type) GetHxfercompl4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHxfercompl4Mask) != 0
}

func (r *RegisterHcint4Type) SetHxfercompl4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHxfercompl4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHxfercompl4Mask)
	}
}

const (
	RegisterHcint4FieldHchhltd4Shift = 1
	RegisterHcint4FieldHchhltd4Mask  = 0x2
)

func (r *RegisterHcint4Type) GetHchhltd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHchhltd4Mask) != 0
}

func (r *RegisterHcint4Type) SetHchhltd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHchhltd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHchhltd4Mask)
	}
}

const (
	RegisterHcint4FieldHahberr4Shift = 2
	RegisterHcint4FieldHahberr4Mask  = 0x4
)

func (r *RegisterHcint4Type) GetHahberr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHahberr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHahberr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHahberr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHahberr4Mask)
	}
}

const (
	RegisterHcint4FieldHstall4Shift = 3
	RegisterHcint4FieldHstall4Mask  = 0x8
)

func (r *RegisterHcint4Type) GetHstall4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHstall4Mask) != 0
}

func (r *RegisterHcint4Type) SetHstall4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHstall4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHstall4Mask)
	}
}

const (
	RegisterHcint4FieldHnack4Shift = 4
	RegisterHcint4FieldHnack4Mask  = 0x10
)

func (r *RegisterHcint4Type) GetHnack4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHnack4Mask) != 0
}

func (r *RegisterHcint4Type) SetHnack4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHnack4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHnack4Mask)
	}
}

const (
	RegisterHcint4FieldHack4Shift = 5
	RegisterHcint4FieldHack4Mask  = 0x20
)

func (r *RegisterHcint4Type) GetHack4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHack4Mask) != 0
}

func (r *RegisterHcint4Type) SetHack4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHack4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHack4Mask)
	}
}

const (
	RegisterHcint4FieldHnyet4Shift = 6
	RegisterHcint4FieldHnyet4Mask  = 0x40
)

func (r *RegisterHcint4Type) GetHnyet4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHnyet4Mask) != 0
}

func (r *RegisterHcint4Type) SetHnyet4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHnyet4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHnyet4Mask)
	}
}

const (
	RegisterHcint4FieldHxacterr4Shift = 7
	RegisterHcint4FieldHxacterr4Mask  = 0x80
)

func (r *RegisterHcint4Type) GetHxacterr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHxacterr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHxacterr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHxacterr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHxacterr4Mask)
	}
}

const (
	RegisterHcint4FieldHbblerr4Shift = 8
	RegisterHcint4FieldHbblerr4Mask  = 0x100
)

func (r *RegisterHcint4Type) GetHbblerr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHbblerr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHbblerr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHbblerr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHbblerr4Mask)
	}
}

const (
	RegisterHcint4FieldHfrmovrun4Shift = 9
	RegisterHcint4FieldHfrmovrun4Mask  = 0x200
)

func (r *RegisterHcint4Type) GetHfrmovrun4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHfrmovrun4Mask) != 0
}

func (r *RegisterHcint4Type) SetHfrmovrun4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHfrmovrun4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHfrmovrun4Mask)
	}
}

const (
	RegisterHcint4FieldHdatatglerr4Shift = 10
	RegisterHcint4FieldHdatatglerr4Mask  = 0x400
)

func (r *RegisterHcint4Type) GetHdatatglerr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHdatatglerr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHdatatglerr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHdatatglerr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHdatatglerr4Mask)
	}
}

const (
	RegisterHcint4FieldHbnaintr4Shift = 11
	RegisterHcint4FieldHbnaintr4Mask  = 0x800
)

func (r *RegisterHcint4Type) GetHbnaintr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHbnaintr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHbnaintr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHbnaintr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHbnaintr4Mask)
	}
}

const (
	RegisterHcint4FieldHxcsxacterr4Shift = 12
	RegisterHcint4FieldHxcsxacterr4Mask  = 0x1000
)

func (r *RegisterHcint4Type) GetHxcsxacterr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHxcsxacterr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHxcsxacterr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHxcsxacterr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHxcsxacterr4Mask)
	}
}

const (
	RegisterHcint4FieldHdesclstrollintr4Shift = 13
	RegisterHcint4FieldHdesclstrollintr4Mask  = 0x2000
)

func (r *RegisterHcint4Type) GetHdesclstrollintr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint4FieldHdesclstrollintr4Mask) != 0
}

func (r *RegisterHcint4Type) SetHdesclstrollintr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint4FieldHdesclstrollintr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint4FieldHdesclstrollintr4Mask)
	}
}

type RegisterHcintmsk4Type uint32

func (r *RegisterHcintmsk4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk4FieldHxfercomplmsk4Shift = 0
	RegisterHcintmsk4FieldHxfercomplmsk4Mask  = 0x1
)

func (r *RegisterHcintmsk4Type) GetHxfercomplmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHxfercomplmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHxfercomplmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHxfercomplmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHxfercomplmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHchhltdmsk4Shift = 1
	RegisterHcintmsk4FieldHchhltdmsk4Mask  = 0x2
)

func (r *RegisterHcintmsk4Type) GetHchhltdmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHchhltdmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHchhltdmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHchhltdmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHchhltdmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHahberrmsk4Shift = 2
	RegisterHcintmsk4FieldHahberrmsk4Mask  = 0x4
)

func (r *RegisterHcintmsk4Type) GetHahberrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHahberrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHahberrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHahberrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHahberrmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHstallmsk4Shift = 3
	RegisterHcintmsk4FieldHstallmsk4Mask  = 0x8
)

func (r *RegisterHcintmsk4Type) GetHstallmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHstallmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHstallmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHstallmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHstallmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHnakmsk4Shift = 4
	RegisterHcintmsk4FieldHnakmsk4Mask  = 0x10
)

func (r *RegisterHcintmsk4Type) GetHnakmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHnakmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHnakmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHnakmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHnakmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHackmsk4Shift = 5
	RegisterHcintmsk4FieldHackmsk4Mask  = 0x20
)

func (r *RegisterHcintmsk4Type) GetHackmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHackmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHackmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHackmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHackmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHnyetmsk4Shift = 6
	RegisterHcintmsk4FieldHnyetmsk4Mask  = 0x40
)

func (r *RegisterHcintmsk4Type) GetHnyetmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHnyetmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHnyetmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHnyetmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHnyetmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHxacterrmsk4Shift = 7
	RegisterHcintmsk4FieldHxacterrmsk4Mask  = 0x80
)

func (r *RegisterHcintmsk4Type) GetHxacterrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHxacterrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHxacterrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHxacterrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHxacterrmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHbblerrmsk4Shift = 8
	RegisterHcintmsk4FieldHbblerrmsk4Mask  = 0x100
)

func (r *RegisterHcintmsk4Type) GetHbblerrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHbblerrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHbblerrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHbblerrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHbblerrmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHfrmovrunmsk4Shift = 9
	RegisterHcintmsk4FieldHfrmovrunmsk4Mask  = 0x200
)

func (r *RegisterHcintmsk4Type) GetHfrmovrunmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHfrmovrunmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHfrmovrunmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHfrmovrunmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHfrmovrunmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHdatatglerrmsk4Shift = 10
	RegisterHcintmsk4FieldHdatatglerrmsk4Mask  = 0x400
)

func (r *RegisterHcintmsk4Type) GetHdatatglerrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHdatatglerrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHdatatglerrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHdatatglerrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHdatatglerrmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHbnaintrmsk4Shift = 11
	RegisterHcintmsk4FieldHbnaintrmsk4Mask  = 0x800
)

func (r *RegisterHcintmsk4Type) GetHbnaintrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHbnaintrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHbnaintrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHbnaintrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHbnaintrmsk4Mask)
	}
}

const (
	RegisterHcintmsk4FieldHdesclstrollintrmsk4Shift = 13
	RegisterHcintmsk4FieldHdesclstrollintrmsk4Mask  = 0x2000
)

func (r *RegisterHcintmsk4Type) GetHdesclstrollintrmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk4FieldHdesclstrollintrmsk4Mask) != 0
}

func (r *RegisterHcintmsk4Type) SetHdesclstrollintrmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk4FieldHdesclstrollintrmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk4FieldHdesclstrollintrmsk4Mask)
	}
}

type RegisterHctsiz4Type uint32

func (r *RegisterHctsiz4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz4FieldHxfersize4Shift = 0
	RegisterHctsiz4FieldHxfersize4Mask  = 0x7ffff
)

func (r *RegisterHctsiz4Type) GetHxfersize4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz4FieldHxfersize4Mask) >> RegisterHctsiz4FieldHxfersize4Shift)
}

func (r *RegisterHctsiz4Type) SetHxfersize4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz4FieldHxfersize4Mask)|(uint32(value)<<RegisterHctsiz4FieldHxfersize4Shift))
}

const (
	RegisterHctsiz4FieldHpktcnt4Shift = 19
	RegisterHctsiz4FieldHpktcnt4Mask  = 0x1ff80000
)

func (r *RegisterHctsiz4Type) GetHpktcnt4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz4FieldHpktcnt4Mask) >> RegisterHctsiz4FieldHpktcnt4Shift)
}

func (r *RegisterHctsiz4Type) SetHpktcnt4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz4FieldHpktcnt4Mask)|(uint32(value)<<RegisterHctsiz4FieldHpktcnt4Shift))
}

const (
	RegisterHctsiz4FieldHpid4Shift = 29
	RegisterHctsiz4FieldHpid4Mask  = 0x60000000
)

func (r *RegisterHctsiz4Type) GetHpid4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz4FieldHpid4Mask) >> RegisterHctsiz4FieldHpid4Shift)
}

func (r *RegisterHctsiz4Type) SetHpid4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz4FieldHpid4Mask)|(uint32(value)<<RegisterHctsiz4FieldHpid4Shift))
}

const (
	RegisterHctsiz4FieldHdopng4Shift = 31
	RegisterHctsiz4FieldHdopng4Mask  = 0x80000000
)

func (r *RegisterHctsiz4Type) GetHdopng4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz4FieldHdopng4Mask) != 0
}

func (r *RegisterHctsiz4Type) SetHdopng4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz4FieldHdopng4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz4FieldHdopng4Mask)
	}
}

type RegisterHcdma4Type uint32

func (r *RegisterHcdma4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma4FieldHdmaaddr4Shift = 0
	RegisterHcdma4FieldHdmaaddr4Mask  = 0xffffffff
)

func (r *RegisterHcdma4Type) GetHdmaaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma4FieldHdmaaddr4Mask) >> RegisterHcdma4FieldHdmaaddr4Shift)
}

func (r *RegisterHcdma4Type) SetHdmaaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma4FieldHdmaaddr4Mask)|(uint32(value)<<RegisterHcdma4FieldHdmaaddr4Shift))
}

type RegisterHcdmab4Type uint32

func (r *RegisterHcdmab4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab4FieldHhcdmab4Shift = 0
	RegisterHcdmab4FieldHhcdmab4Mask  = 0xffffffff
)

func (r *RegisterHcdmab4Type) GetHhcdmab4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab4FieldHhcdmab4Mask) >> RegisterHcdmab4FieldHhcdmab4Shift)
}

type RegisterHcchar5Type uint32

func (r *RegisterHcchar5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar5FieldHmps5Shift = 0
	RegisterHcchar5FieldHmps5Mask  = 0x7ff
)

func (r *RegisterHcchar5Type) GetHmps5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHmps5Mask) >> RegisterHcchar5FieldHmps5Shift)
}

func (r *RegisterHcchar5Type) SetHmps5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHmps5Mask)|(uint32(value)<<RegisterHcchar5FieldHmps5Shift))
}

const (
	RegisterHcchar5FieldHepnum5Shift = 11
	RegisterHcchar5FieldHepnum5Mask  = 0x7800
)

func (r *RegisterHcchar5Type) GetHepnum5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHepnum5Mask) >> RegisterHcchar5FieldHepnum5Shift)
}

func (r *RegisterHcchar5Type) SetHepnum5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHepnum5Mask)|(uint32(value)<<RegisterHcchar5FieldHepnum5Shift))
}

const (
	RegisterHcchar5FieldHepdir5Shift = 15
	RegisterHcchar5FieldHepdir5Mask  = 0x8000
)

func (r *RegisterHcchar5Type) GetHepdir5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHepdir5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHepdir5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHepdir5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHepdir5Mask)
	}
}

const (
	RegisterHcchar5FieldHlspddev5Shift = 17
	RegisterHcchar5FieldHlspddev5Mask  = 0x20000
)

func (r *RegisterHcchar5Type) GetHlspddev5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHlspddev5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHlspddev5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHlspddev5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHlspddev5Mask)
	}
}

const (
	RegisterHcchar5FieldHeptype5Shift = 18
	RegisterHcchar5FieldHeptype5Mask  = 0xc0000
)

func (r *RegisterHcchar5Type) GetHeptype5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHeptype5Mask) >> RegisterHcchar5FieldHeptype5Shift)
}

func (r *RegisterHcchar5Type) SetHeptype5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHeptype5Mask)|(uint32(value)<<RegisterHcchar5FieldHeptype5Shift))
}

const (
	RegisterHcchar5FieldHec5Shift = 21
	RegisterHcchar5FieldHec5Mask  = 0x200000
)

func (r *RegisterHcchar5Type) GetHec5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHec5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHec5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHec5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHec5Mask)
	}
}

const (
	RegisterHcchar5FieldHdevaddr5Shift = 22
	RegisterHcchar5FieldHdevaddr5Mask  = 0x1fc00000
)

func (r *RegisterHcchar5Type) GetHdevaddr5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHdevaddr5Mask) >> RegisterHcchar5FieldHdevaddr5Shift)
}

func (r *RegisterHcchar5Type) SetHdevaddr5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHdevaddr5Mask)|(uint32(value)<<RegisterHcchar5FieldHdevaddr5Shift))
}

const (
	RegisterHcchar5FieldHoddfrm5Shift = 29
	RegisterHcchar5FieldHoddfrm5Mask  = 0x20000000
)

func (r *RegisterHcchar5Type) GetHoddfrm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHoddfrm5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHoddfrm5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHoddfrm5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHoddfrm5Mask)
	}
}

const (
	RegisterHcchar5FieldHchdis5Shift = 30
	RegisterHcchar5FieldHchdis5Mask  = 0x40000000
)

func (r *RegisterHcchar5Type) GetHchdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHchdis5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHchdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHchdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHchdis5Mask)
	}
}

const (
	RegisterHcchar5FieldHchena5Shift = 31
	RegisterHcchar5FieldHchena5Mask  = 0x80000000
)

func (r *RegisterHcchar5Type) GetHchena5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar5FieldHchena5Mask) != 0
}

func (r *RegisterHcchar5Type) SetHchena5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar5FieldHchena5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar5FieldHchena5Mask)
	}
}

type RegisterHcint5Type uint32

func (r *RegisterHcint5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint5FieldHxfercompl5Shift = 0
	RegisterHcint5FieldHxfercompl5Mask  = 0x1
)

func (r *RegisterHcint5Type) GetHxfercompl5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHxfercompl5Mask) != 0
}

func (r *RegisterHcint5Type) SetHxfercompl5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHxfercompl5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHxfercompl5Mask)
	}
}

const (
	RegisterHcint5FieldHchhltd5Shift = 1
	RegisterHcint5FieldHchhltd5Mask  = 0x2
)

func (r *RegisterHcint5Type) GetHchhltd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHchhltd5Mask) != 0
}

func (r *RegisterHcint5Type) SetHchhltd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHchhltd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHchhltd5Mask)
	}
}

const (
	RegisterHcint5FieldHahberr5Shift = 2
	RegisterHcint5FieldHahberr5Mask  = 0x4
)

func (r *RegisterHcint5Type) GetHahberr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHahberr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHahberr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHahberr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHahberr5Mask)
	}
}

const (
	RegisterHcint5FieldHstall5Shift = 3
	RegisterHcint5FieldHstall5Mask  = 0x8
)

func (r *RegisterHcint5Type) GetHstall5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHstall5Mask) != 0
}

func (r *RegisterHcint5Type) SetHstall5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHstall5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHstall5Mask)
	}
}

const (
	RegisterHcint5FieldHnack5Shift = 4
	RegisterHcint5FieldHnack5Mask  = 0x10
)

func (r *RegisterHcint5Type) GetHnack5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHnack5Mask) != 0
}

func (r *RegisterHcint5Type) SetHnack5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHnack5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHnack5Mask)
	}
}

const (
	RegisterHcint5FieldHack5Shift = 5
	RegisterHcint5FieldHack5Mask  = 0x20
)

func (r *RegisterHcint5Type) GetHack5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHack5Mask) != 0
}

func (r *RegisterHcint5Type) SetHack5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHack5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHack5Mask)
	}
}

const (
	RegisterHcint5FieldHnyet5Shift = 6
	RegisterHcint5FieldHnyet5Mask  = 0x40
)

func (r *RegisterHcint5Type) GetHnyet5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHnyet5Mask) != 0
}

func (r *RegisterHcint5Type) SetHnyet5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHnyet5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHnyet5Mask)
	}
}

const (
	RegisterHcint5FieldHxacterr5Shift = 7
	RegisterHcint5FieldHxacterr5Mask  = 0x80
)

func (r *RegisterHcint5Type) GetHxacterr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHxacterr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHxacterr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHxacterr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHxacterr5Mask)
	}
}

const (
	RegisterHcint5FieldHbblerr5Shift = 8
	RegisterHcint5FieldHbblerr5Mask  = 0x100
)

func (r *RegisterHcint5Type) GetHbblerr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHbblerr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHbblerr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHbblerr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHbblerr5Mask)
	}
}

const (
	RegisterHcint5FieldHfrmovrun5Shift = 9
	RegisterHcint5FieldHfrmovrun5Mask  = 0x200
)

func (r *RegisterHcint5Type) GetHfrmovrun5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHfrmovrun5Mask) != 0
}

func (r *RegisterHcint5Type) SetHfrmovrun5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHfrmovrun5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHfrmovrun5Mask)
	}
}

const (
	RegisterHcint5FieldHdatatglerr5Shift = 10
	RegisterHcint5FieldHdatatglerr5Mask  = 0x400
)

func (r *RegisterHcint5Type) GetHdatatglerr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHdatatglerr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHdatatglerr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHdatatglerr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHdatatglerr5Mask)
	}
}

const (
	RegisterHcint5FieldHbnaintr5Shift = 11
	RegisterHcint5FieldHbnaintr5Mask  = 0x800
)

func (r *RegisterHcint5Type) GetHbnaintr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHbnaintr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHbnaintr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHbnaintr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHbnaintr5Mask)
	}
}

const (
	RegisterHcint5FieldHxcsxacterr5Shift = 12
	RegisterHcint5FieldHxcsxacterr5Mask  = 0x1000
)

func (r *RegisterHcint5Type) GetHxcsxacterr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHxcsxacterr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHxcsxacterr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHxcsxacterr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHxcsxacterr5Mask)
	}
}

const (
	RegisterHcint5FieldHdesclstrollintr5Shift = 13
	RegisterHcint5FieldHdesclstrollintr5Mask  = 0x2000
)

func (r *RegisterHcint5Type) GetHdesclstrollintr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint5FieldHdesclstrollintr5Mask) != 0
}

func (r *RegisterHcint5Type) SetHdesclstrollintr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint5FieldHdesclstrollintr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint5FieldHdesclstrollintr5Mask)
	}
}

type RegisterHcintmsk5Type uint32

func (r *RegisterHcintmsk5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk5FieldHxfercomplmsk5Shift = 0
	RegisterHcintmsk5FieldHxfercomplmsk5Mask  = 0x1
)

func (r *RegisterHcintmsk5Type) GetHxfercomplmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHxfercomplmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHxfercomplmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHxfercomplmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHxfercomplmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHchhltdmsk5Shift = 1
	RegisterHcintmsk5FieldHchhltdmsk5Mask  = 0x2
)

func (r *RegisterHcintmsk5Type) GetHchhltdmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHchhltdmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHchhltdmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHchhltdmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHchhltdmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHahberrmsk5Shift = 2
	RegisterHcintmsk5FieldHahberrmsk5Mask  = 0x4
)

func (r *RegisterHcintmsk5Type) GetHahberrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHahberrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHahberrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHahberrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHahberrmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHstallmsk5Shift = 3
	RegisterHcintmsk5FieldHstallmsk5Mask  = 0x8
)

func (r *RegisterHcintmsk5Type) GetHstallmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHstallmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHstallmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHstallmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHstallmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHnakmsk5Shift = 4
	RegisterHcintmsk5FieldHnakmsk5Mask  = 0x10
)

func (r *RegisterHcintmsk5Type) GetHnakmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHnakmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHnakmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHnakmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHnakmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHackmsk5Shift = 5
	RegisterHcintmsk5FieldHackmsk5Mask  = 0x20
)

func (r *RegisterHcintmsk5Type) GetHackmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHackmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHackmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHackmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHackmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHnyetmsk5Shift = 6
	RegisterHcintmsk5FieldHnyetmsk5Mask  = 0x40
)

func (r *RegisterHcintmsk5Type) GetHnyetmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHnyetmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHnyetmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHnyetmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHnyetmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHxacterrmsk5Shift = 7
	RegisterHcintmsk5FieldHxacterrmsk5Mask  = 0x80
)

func (r *RegisterHcintmsk5Type) GetHxacterrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHxacterrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHxacterrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHxacterrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHxacterrmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHbblerrmsk5Shift = 8
	RegisterHcintmsk5FieldHbblerrmsk5Mask  = 0x100
)

func (r *RegisterHcintmsk5Type) GetHbblerrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHbblerrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHbblerrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHbblerrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHbblerrmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHfrmovrunmsk5Shift = 9
	RegisterHcintmsk5FieldHfrmovrunmsk5Mask  = 0x200
)

func (r *RegisterHcintmsk5Type) GetHfrmovrunmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHfrmovrunmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHfrmovrunmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHfrmovrunmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHfrmovrunmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHdatatglerrmsk5Shift = 10
	RegisterHcintmsk5FieldHdatatglerrmsk5Mask  = 0x400
)

func (r *RegisterHcintmsk5Type) GetHdatatglerrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHdatatglerrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHdatatglerrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHdatatglerrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHdatatglerrmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHbnaintrmsk5Shift = 11
	RegisterHcintmsk5FieldHbnaintrmsk5Mask  = 0x800
)

func (r *RegisterHcintmsk5Type) GetHbnaintrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHbnaintrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHbnaintrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHbnaintrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHbnaintrmsk5Mask)
	}
}

const (
	RegisterHcintmsk5FieldHdesclstrollintrmsk5Shift = 13
	RegisterHcintmsk5FieldHdesclstrollintrmsk5Mask  = 0x2000
)

func (r *RegisterHcintmsk5Type) GetHdesclstrollintrmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk5FieldHdesclstrollintrmsk5Mask) != 0
}

func (r *RegisterHcintmsk5Type) SetHdesclstrollintrmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk5FieldHdesclstrollintrmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk5FieldHdesclstrollintrmsk5Mask)
	}
}

type RegisterHctsiz5Type uint32

func (r *RegisterHctsiz5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz5FieldHxfersize5Shift = 0
	RegisterHctsiz5FieldHxfersize5Mask  = 0x7ffff
)

func (r *RegisterHctsiz5Type) GetHxfersize5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz5FieldHxfersize5Mask) >> RegisterHctsiz5FieldHxfersize5Shift)
}

func (r *RegisterHctsiz5Type) SetHxfersize5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz5FieldHxfersize5Mask)|(uint32(value)<<RegisterHctsiz5FieldHxfersize5Shift))
}

const (
	RegisterHctsiz5FieldHpktcnt5Shift = 19
	RegisterHctsiz5FieldHpktcnt5Mask  = 0x1ff80000
)

func (r *RegisterHctsiz5Type) GetHpktcnt5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz5FieldHpktcnt5Mask) >> RegisterHctsiz5FieldHpktcnt5Shift)
}

func (r *RegisterHctsiz5Type) SetHpktcnt5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz5FieldHpktcnt5Mask)|(uint32(value)<<RegisterHctsiz5FieldHpktcnt5Shift))
}

const (
	RegisterHctsiz5FieldHpid5Shift = 29
	RegisterHctsiz5FieldHpid5Mask  = 0x60000000
)

func (r *RegisterHctsiz5Type) GetHpid5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz5FieldHpid5Mask) >> RegisterHctsiz5FieldHpid5Shift)
}

func (r *RegisterHctsiz5Type) SetHpid5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz5FieldHpid5Mask)|(uint32(value)<<RegisterHctsiz5FieldHpid5Shift))
}

const (
	RegisterHctsiz5FieldHdopng5Shift = 31
	RegisterHctsiz5FieldHdopng5Mask  = 0x80000000
)

func (r *RegisterHctsiz5Type) GetHdopng5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz5FieldHdopng5Mask) != 0
}

func (r *RegisterHctsiz5Type) SetHdopng5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz5FieldHdopng5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz5FieldHdopng5Mask)
	}
}

type RegisterHcdma5Type uint32

func (r *RegisterHcdma5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma5FieldHdmaaddr5Shift = 0
	RegisterHcdma5FieldHdmaaddr5Mask  = 0xffffffff
)

func (r *RegisterHcdma5Type) GetHdmaaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma5FieldHdmaaddr5Mask) >> RegisterHcdma5FieldHdmaaddr5Shift)
}

func (r *RegisterHcdma5Type) SetHdmaaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma5FieldHdmaaddr5Mask)|(uint32(value)<<RegisterHcdma5FieldHdmaaddr5Shift))
}

type RegisterHcdmab5Type uint32

func (r *RegisterHcdmab5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab5FieldHhcdmab5Shift = 0
	RegisterHcdmab5FieldHhcdmab5Mask  = 0xffffffff
)

func (r *RegisterHcdmab5Type) GetHhcdmab5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab5FieldHhcdmab5Mask) >> RegisterHcdmab5FieldHhcdmab5Shift)
}

type RegisterHcchar6Type uint32

func (r *RegisterHcchar6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar6FieldHmps6Shift = 0
	RegisterHcchar6FieldHmps6Mask  = 0x7ff
)

func (r *RegisterHcchar6Type) GetHmps6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHmps6Mask) >> RegisterHcchar6FieldHmps6Shift)
}

func (r *RegisterHcchar6Type) SetHmps6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHmps6Mask)|(uint32(value)<<RegisterHcchar6FieldHmps6Shift))
}

const (
	RegisterHcchar6FieldHepnum6Shift = 11
	RegisterHcchar6FieldHepnum6Mask  = 0x7800
)

func (r *RegisterHcchar6Type) GetHepnum6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHepnum6Mask) >> RegisterHcchar6FieldHepnum6Shift)
}

func (r *RegisterHcchar6Type) SetHepnum6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHepnum6Mask)|(uint32(value)<<RegisterHcchar6FieldHepnum6Shift))
}

const (
	RegisterHcchar6FieldHepdir6Shift = 15
	RegisterHcchar6FieldHepdir6Mask  = 0x8000
)

func (r *RegisterHcchar6Type) GetHepdir6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHepdir6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHepdir6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHepdir6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHepdir6Mask)
	}
}

const (
	RegisterHcchar6FieldHlspddev6Shift = 17
	RegisterHcchar6FieldHlspddev6Mask  = 0x20000
)

func (r *RegisterHcchar6Type) GetHlspddev6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHlspddev6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHlspddev6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHlspddev6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHlspddev6Mask)
	}
}

const (
	RegisterHcchar6FieldHeptype6Shift = 18
	RegisterHcchar6FieldHeptype6Mask  = 0xc0000
)

func (r *RegisterHcchar6Type) GetHeptype6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHeptype6Mask) >> RegisterHcchar6FieldHeptype6Shift)
}

func (r *RegisterHcchar6Type) SetHeptype6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHeptype6Mask)|(uint32(value)<<RegisterHcchar6FieldHeptype6Shift))
}

const (
	RegisterHcchar6FieldHec6Shift = 21
	RegisterHcchar6FieldHec6Mask  = 0x200000
)

func (r *RegisterHcchar6Type) GetHec6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHec6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHec6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHec6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHec6Mask)
	}
}

const (
	RegisterHcchar6FieldHdevaddr6Shift = 22
	RegisterHcchar6FieldHdevaddr6Mask  = 0x1fc00000
)

func (r *RegisterHcchar6Type) GetHdevaddr6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHdevaddr6Mask) >> RegisterHcchar6FieldHdevaddr6Shift)
}

func (r *RegisterHcchar6Type) SetHdevaddr6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHdevaddr6Mask)|(uint32(value)<<RegisterHcchar6FieldHdevaddr6Shift))
}

const (
	RegisterHcchar6FieldHoddfrm6Shift = 29
	RegisterHcchar6FieldHoddfrm6Mask  = 0x20000000
)

func (r *RegisterHcchar6Type) GetHoddfrm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHoddfrm6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHoddfrm6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHoddfrm6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHoddfrm6Mask)
	}
}

const (
	RegisterHcchar6FieldHchdis6Shift = 30
	RegisterHcchar6FieldHchdis6Mask  = 0x40000000
)

func (r *RegisterHcchar6Type) GetHchdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHchdis6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHchdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHchdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHchdis6Mask)
	}
}

const (
	RegisterHcchar6FieldHchena6Shift = 31
	RegisterHcchar6FieldHchena6Mask  = 0x80000000
)

func (r *RegisterHcchar6Type) GetHchena6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar6FieldHchena6Mask) != 0
}

func (r *RegisterHcchar6Type) SetHchena6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar6FieldHchena6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar6FieldHchena6Mask)
	}
}

type RegisterHcint6Type uint32

func (r *RegisterHcint6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint6FieldHxfercompl6Shift = 0
	RegisterHcint6FieldHxfercompl6Mask  = 0x1
)

func (r *RegisterHcint6Type) GetHxfercompl6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHxfercompl6Mask) != 0
}

func (r *RegisterHcint6Type) SetHxfercompl6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHxfercompl6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHxfercompl6Mask)
	}
}

const (
	RegisterHcint6FieldHchhltd6Shift = 1
	RegisterHcint6FieldHchhltd6Mask  = 0x2
)

func (r *RegisterHcint6Type) GetHchhltd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHchhltd6Mask) != 0
}

func (r *RegisterHcint6Type) SetHchhltd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHchhltd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHchhltd6Mask)
	}
}

const (
	RegisterHcint6FieldHahberr6Shift = 2
	RegisterHcint6FieldHahberr6Mask  = 0x4
)

func (r *RegisterHcint6Type) GetHahberr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHahberr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHahberr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHahberr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHahberr6Mask)
	}
}

const (
	RegisterHcint6FieldHstall6Shift = 3
	RegisterHcint6FieldHstall6Mask  = 0x8
)

func (r *RegisterHcint6Type) GetHstall6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHstall6Mask) != 0
}

func (r *RegisterHcint6Type) SetHstall6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHstall6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHstall6Mask)
	}
}

const (
	RegisterHcint6FieldHnack6Shift = 4
	RegisterHcint6FieldHnack6Mask  = 0x10
)

func (r *RegisterHcint6Type) GetHnack6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHnack6Mask) != 0
}

func (r *RegisterHcint6Type) SetHnack6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHnack6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHnack6Mask)
	}
}

const (
	RegisterHcint6FieldHack6Shift = 5
	RegisterHcint6FieldHack6Mask  = 0x20
)

func (r *RegisterHcint6Type) GetHack6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHack6Mask) != 0
}

func (r *RegisterHcint6Type) SetHack6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHack6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHack6Mask)
	}
}

const (
	RegisterHcint6FieldHnyet6Shift = 6
	RegisterHcint6FieldHnyet6Mask  = 0x40
)

func (r *RegisterHcint6Type) GetHnyet6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHnyet6Mask) != 0
}

func (r *RegisterHcint6Type) SetHnyet6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHnyet6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHnyet6Mask)
	}
}

const (
	RegisterHcint6FieldHxacterr6Shift = 7
	RegisterHcint6FieldHxacterr6Mask  = 0x80
)

func (r *RegisterHcint6Type) GetHxacterr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHxacterr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHxacterr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHxacterr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHxacterr6Mask)
	}
}

const (
	RegisterHcint6FieldHbblerr6Shift = 8
	RegisterHcint6FieldHbblerr6Mask  = 0x100
)

func (r *RegisterHcint6Type) GetHbblerr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHbblerr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHbblerr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHbblerr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHbblerr6Mask)
	}
}

const (
	RegisterHcint6FieldHfrmovrun6Shift = 9
	RegisterHcint6FieldHfrmovrun6Mask  = 0x200
)

func (r *RegisterHcint6Type) GetHfrmovrun6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHfrmovrun6Mask) != 0
}

func (r *RegisterHcint6Type) SetHfrmovrun6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHfrmovrun6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHfrmovrun6Mask)
	}
}

const (
	RegisterHcint6FieldHdatatglerr6Shift = 10
	RegisterHcint6FieldHdatatglerr6Mask  = 0x400
)

func (r *RegisterHcint6Type) GetHdatatglerr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHdatatglerr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHdatatglerr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHdatatglerr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHdatatglerr6Mask)
	}
}

const (
	RegisterHcint6FieldHbnaintr6Shift = 11
	RegisterHcint6FieldHbnaintr6Mask  = 0x800
)

func (r *RegisterHcint6Type) GetHbnaintr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHbnaintr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHbnaintr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHbnaintr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHbnaintr6Mask)
	}
}

const (
	RegisterHcint6FieldHxcsxacterr6Shift = 12
	RegisterHcint6FieldHxcsxacterr6Mask  = 0x1000
)

func (r *RegisterHcint6Type) GetHxcsxacterr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHxcsxacterr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHxcsxacterr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHxcsxacterr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHxcsxacterr6Mask)
	}
}

const (
	RegisterHcint6FieldHdesclstrollintr6Shift = 13
	RegisterHcint6FieldHdesclstrollintr6Mask  = 0x2000
)

func (r *RegisterHcint6Type) GetHdesclstrollintr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint6FieldHdesclstrollintr6Mask) != 0
}

func (r *RegisterHcint6Type) SetHdesclstrollintr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint6FieldHdesclstrollintr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint6FieldHdesclstrollintr6Mask)
	}
}

type RegisterHcintmsk6Type uint32

func (r *RegisterHcintmsk6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk6FieldHxfercomplmsk6Shift = 0
	RegisterHcintmsk6FieldHxfercomplmsk6Mask  = 0x1
)

func (r *RegisterHcintmsk6Type) GetHxfercomplmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHxfercomplmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHxfercomplmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHxfercomplmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHxfercomplmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHchhltdmsk6Shift = 1
	RegisterHcintmsk6FieldHchhltdmsk6Mask  = 0x2
)

func (r *RegisterHcintmsk6Type) GetHchhltdmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHchhltdmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHchhltdmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHchhltdmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHchhltdmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHahberrmsk6Shift = 2
	RegisterHcintmsk6FieldHahberrmsk6Mask  = 0x4
)

func (r *RegisterHcintmsk6Type) GetHahberrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHahberrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHahberrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHahberrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHahberrmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHstallmsk6Shift = 3
	RegisterHcintmsk6FieldHstallmsk6Mask  = 0x8
)

func (r *RegisterHcintmsk6Type) GetHstallmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHstallmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHstallmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHstallmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHstallmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHnakmsk6Shift = 4
	RegisterHcintmsk6FieldHnakmsk6Mask  = 0x10
)

func (r *RegisterHcintmsk6Type) GetHnakmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHnakmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHnakmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHnakmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHnakmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHackmsk6Shift = 5
	RegisterHcintmsk6FieldHackmsk6Mask  = 0x20
)

func (r *RegisterHcintmsk6Type) GetHackmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHackmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHackmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHackmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHackmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHnyetmsk6Shift = 6
	RegisterHcintmsk6FieldHnyetmsk6Mask  = 0x40
)

func (r *RegisterHcintmsk6Type) GetHnyetmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHnyetmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHnyetmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHnyetmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHnyetmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHxacterrmsk6Shift = 7
	RegisterHcintmsk6FieldHxacterrmsk6Mask  = 0x80
)

func (r *RegisterHcintmsk6Type) GetHxacterrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHxacterrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHxacterrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHxacterrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHxacterrmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHbblerrmsk6Shift = 8
	RegisterHcintmsk6FieldHbblerrmsk6Mask  = 0x100
)

func (r *RegisterHcintmsk6Type) GetHbblerrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHbblerrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHbblerrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHbblerrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHbblerrmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHfrmovrunmsk6Shift = 9
	RegisterHcintmsk6FieldHfrmovrunmsk6Mask  = 0x200
)

func (r *RegisterHcintmsk6Type) GetHfrmovrunmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHfrmovrunmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHfrmovrunmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHfrmovrunmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHfrmovrunmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHdatatglerrmsk6Shift = 10
	RegisterHcintmsk6FieldHdatatglerrmsk6Mask  = 0x400
)

func (r *RegisterHcintmsk6Type) GetHdatatglerrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHdatatglerrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHdatatglerrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHdatatglerrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHdatatglerrmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHbnaintrmsk6Shift = 11
	RegisterHcintmsk6FieldHbnaintrmsk6Mask  = 0x800
)

func (r *RegisterHcintmsk6Type) GetHbnaintrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHbnaintrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHbnaintrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHbnaintrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHbnaintrmsk6Mask)
	}
}

const (
	RegisterHcintmsk6FieldHdesclstrollintrmsk6Shift = 13
	RegisterHcintmsk6FieldHdesclstrollintrmsk6Mask  = 0x2000
)

func (r *RegisterHcintmsk6Type) GetHdesclstrollintrmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk6FieldHdesclstrollintrmsk6Mask) != 0
}

func (r *RegisterHcintmsk6Type) SetHdesclstrollintrmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk6FieldHdesclstrollintrmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk6FieldHdesclstrollintrmsk6Mask)
	}
}

type RegisterHctsiz6Type uint32

func (r *RegisterHctsiz6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz6FieldHxfersize6Shift = 0
	RegisterHctsiz6FieldHxfersize6Mask  = 0x7ffff
)

func (r *RegisterHctsiz6Type) GetHxfersize6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz6FieldHxfersize6Mask) >> RegisterHctsiz6FieldHxfersize6Shift)
}

func (r *RegisterHctsiz6Type) SetHxfersize6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz6FieldHxfersize6Mask)|(uint32(value)<<RegisterHctsiz6FieldHxfersize6Shift))
}

const (
	RegisterHctsiz6FieldHpktcnt6Shift = 19
	RegisterHctsiz6FieldHpktcnt6Mask  = 0x1ff80000
)

func (r *RegisterHctsiz6Type) GetHpktcnt6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz6FieldHpktcnt6Mask) >> RegisterHctsiz6FieldHpktcnt6Shift)
}

func (r *RegisterHctsiz6Type) SetHpktcnt6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz6FieldHpktcnt6Mask)|(uint32(value)<<RegisterHctsiz6FieldHpktcnt6Shift))
}

const (
	RegisterHctsiz6FieldHpid6Shift = 29
	RegisterHctsiz6FieldHpid6Mask  = 0x60000000
)

func (r *RegisterHctsiz6Type) GetHpid6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz6FieldHpid6Mask) >> RegisterHctsiz6FieldHpid6Shift)
}

func (r *RegisterHctsiz6Type) SetHpid6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz6FieldHpid6Mask)|(uint32(value)<<RegisterHctsiz6FieldHpid6Shift))
}

const (
	RegisterHctsiz6FieldHdopng6Shift = 31
	RegisterHctsiz6FieldHdopng6Mask  = 0x80000000
)

func (r *RegisterHctsiz6Type) GetHdopng6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz6FieldHdopng6Mask) != 0
}

func (r *RegisterHctsiz6Type) SetHdopng6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz6FieldHdopng6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz6FieldHdopng6Mask)
	}
}

type RegisterHcdma6Type uint32

func (r *RegisterHcdma6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma6FieldHdmaaddr6Shift = 0
	RegisterHcdma6FieldHdmaaddr6Mask  = 0xffffffff
)

func (r *RegisterHcdma6Type) GetHdmaaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma6FieldHdmaaddr6Mask) >> RegisterHcdma6FieldHdmaaddr6Shift)
}

func (r *RegisterHcdma6Type) SetHdmaaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma6FieldHdmaaddr6Mask)|(uint32(value)<<RegisterHcdma6FieldHdmaaddr6Shift))
}

type RegisterHcdmab6Type uint32

func (r *RegisterHcdmab6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab6FieldHhcdmab6Shift = 0
	RegisterHcdmab6FieldHhcdmab6Mask  = 0xffffffff
)

func (r *RegisterHcdmab6Type) GetHhcdmab6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab6FieldHhcdmab6Mask) >> RegisterHcdmab6FieldHhcdmab6Shift)
}

type RegisterHcchar7Type uint32

func (r *RegisterHcchar7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcchar7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcchar7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcchar7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcchar7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcchar7FieldHmps7Shift = 0
	RegisterHcchar7FieldHmps7Mask  = 0x7ff
)

func (r *RegisterHcchar7Type) GetHmps7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHmps7Mask) >> RegisterHcchar7FieldHmps7Shift)
}

func (r *RegisterHcchar7Type) SetHmps7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHmps7Mask)|(uint32(value)<<RegisterHcchar7FieldHmps7Shift))
}

const (
	RegisterHcchar7FieldHepnum7Shift = 11
	RegisterHcchar7FieldHepnum7Mask  = 0x7800
)

func (r *RegisterHcchar7Type) GetHepnum7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHepnum7Mask) >> RegisterHcchar7FieldHepnum7Shift)
}

func (r *RegisterHcchar7Type) SetHepnum7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHepnum7Mask)|(uint32(value)<<RegisterHcchar7FieldHepnum7Shift))
}

const (
	RegisterHcchar7FieldHepdir7Shift = 15
	RegisterHcchar7FieldHepdir7Mask  = 0x8000
)

func (r *RegisterHcchar7Type) GetHepdir7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHepdir7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHepdir7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHepdir7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHepdir7Mask)
	}
}

const (
	RegisterHcchar7FieldHlspddev7Shift = 17
	RegisterHcchar7FieldHlspddev7Mask  = 0x20000
)

func (r *RegisterHcchar7Type) GetHlspddev7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHlspddev7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHlspddev7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHlspddev7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHlspddev7Mask)
	}
}

const (
	RegisterHcchar7FieldHeptype7Shift = 18
	RegisterHcchar7FieldHeptype7Mask  = 0xc0000
)

func (r *RegisterHcchar7Type) GetHeptype7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHeptype7Mask) >> RegisterHcchar7FieldHeptype7Shift)
}

func (r *RegisterHcchar7Type) SetHeptype7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHeptype7Mask)|(uint32(value)<<RegisterHcchar7FieldHeptype7Shift))
}

const (
	RegisterHcchar7FieldHec7Shift = 21
	RegisterHcchar7FieldHec7Mask  = 0x200000
)

func (r *RegisterHcchar7Type) GetHec7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHec7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHec7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHec7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHec7Mask)
	}
}

const (
	RegisterHcchar7FieldHdevaddr7Shift = 22
	RegisterHcchar7FieldHdevaddr7Mask  = 0x1fc00000
)

func (r *RegisterHcchar7Type) GetHdevaddr7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHdevaddr7Mask) >> RegisterHcchar7FieldHdevaddr7Shift)
}

func (r *RegisterHcchar7Type) SetHdevaddr7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHdevaddr7Mask)|(uint32(value)<<RegisterHcchar7FieldHdevaddr7Shift))
}

const (
	RegisterHcchar7FieldHoddfrm7Shift = 29
	RegisterHcchar7FieldHoddfrm7Mask  = 0x20000000
)

func (r *RegisterHcchar7Type) GetHoddfrm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHoddfrm7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHoddfrm7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHoddfrm7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHoddfrm7Mask)
	}
}

const (
	RegisterHcchar7FieldHchdis7Shift = 30
	RegisterHcchar7FieldHchdis7Mask  = 0x40000000
)

func (r *RegisterHcchar7Type) GetHchdis7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHchdis7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHchdis7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHchdis7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHchdis7Mask)
	}
}

const (
	RegisterHcchar7FieldHchena7Shift = 31
	RegisterHcchar7FieldHchena7Mask  = 0x80000000
)

func (r *RegisterHcchar7Type) GetHchena7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcchar7FieldHchena7Mask) != 0
}

func (r *RegisterHcchar7Type) SetHchena7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcchar7FieldHchena7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcchar7FieldHchena7Mask)
	}
}

type RegisterHcint7Type uint32

func (r *RegisterHcint7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcint7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcint7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcint7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcint7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcint7FieldHxfercompl7Shift = 0
	RegisterHcint7FieldHxfercompl7Mask  = 0x1
)

func (r *RegisterHcint7Type) GetHxfercompl7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHxfercompl7Mask) != 0
}

func (r *RegisterHcint7Type) SetHxfercompl7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHxfercompl7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHxfercompl7Mask)
	}
}

const (
	RegisterHcint7FieldHchhltd7Shift = 1
	RegisterHcint7FieldHchhltd7Mask  = 0x2
)

func (r *RegisterHcint7Type) GetHchhltd7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHchhltd7Mask) != 0
}

func (r *RegisterHcint7Type) SetHchhltd7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHchhltd7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHchhltd7Mask)
	}
}

const (
	RegisterHcint7FieldHahberr7Shift = 2
	RegisterHcint7FieldHahberr7Mask  = 0x4
)

func (r *RegisterHcint7Type) GetHahberr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHahberr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHahberr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHahberr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHahberr7Mask)
	}
}

const (
	RegisterHcint7FieldHstall7Shift = 3
	RegisterHcint7FieldHstall7Mask  = 0x8
)

func (r *RegisterHcint7Type) GetHstall7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHstall7Mask) != 0
}

func (r *RegisterHcint7Type) SetHstall7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHstall7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHstall7Mask)
	}
}

const (
	RegisterHcint7FieldHnack7Shift = 4
	RegisterHcint7FieldHnack7Mask  = 0x10
)

func (r *RegisterHcint7Type) GetHnack7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHnack7Mask) != 0
}

func (r *RegisterHcint7Type) SetHnack7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHnack7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHnack7Mask)
	}
}

const (
	RegisterHcint7FieldHack7Shift = 5
	RegisterHcint7FieldHack7Mask  = 0x20
)

func (r *RegisterHcint7Type) GetHack7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHack7Mask) != 0
}

func (r *RegisterHcint7Type) SetHack7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHack7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHack7Mask)
	}
}

const (
	RegisterHcint7FieldHnyet7Shift = 6
	RegisterHcint7FieldHnyet7Mask  = 0x40
)

func (r *RegisterHcint7Type) GetHnyet7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHnyet7Mask) != 0
}

func (r *RegisterHcint7Type) SetHnyet7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHnyet7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHnyet7Mask)
	}
}

const (
	RegisterHcint7FieldHxacterr7Shift = 7
	RegisterHcint7FieldHxacterr7Mask  = 0x80
)

func (r *RegisterHcint7Type) GetHxacterr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHxacterr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHxacterr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHxacterr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHxacterr7Mask)
	}
}

const (
	RegisterHcint7FieldHbblerr7Shift = 8
	RegisterHcint7FieldHbblerr7Mask  = 0x100
)

func (r *RegisterHcint7Type) GetHbblerr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHbblerr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHbblerr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHbblerr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHbblerr7Mask)
	}
}

const (
	RegisterHcint7FieldHfrmovrun7Shift = 9
	RegisterHcint7FieldHfrmovrun7Mask  = 0x200
)

func (r *RegisterHcint7Type) GetHfrmovrun7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHfrmovrun7Mask) != 0
}

func (r *RegisterHcint7Type) SetHfrmovrun7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHfrmovrun7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHfrmovrun7Mask)
	}
}

const (
	RegisterHcint7FieldHdatatglerr7Shift = 10
	RegisterHcint7FieldHdatatglerr7Mask  = 0x400
)

func (r *RegisterHcint7Type) GetHdatatglerr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHdatatglerr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHdatatglerr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHdatatglerr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHdatatglerr7Mask)
	}
}

const (
	RegisterHcint7FieldHbnaintr7Shift = 11
	RegisterHcint7FieldHbnaintr7Mask  = 0x800
)

func (r *RegisterHcint7Type) GetHbnaintr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHbnaintr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHbnaintr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHbnaintr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHbnaintr7Mask)
	}
}

const (
	RegisterHcint7FieldHxcsxacterr7Shift = 12
	RegisterHcint7FieldHxcsxacterr7Mask  = 0x1000
)

func (r *RegisterHcint7Type) GetHxcsxacterr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHxcsxacterr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHxcsxacterr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHxcsxacterr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHxcsxacterr7Mask)
	}
}

const (
	RegisterHcint7FieldHdesclstrollintr7Shift = 13
	RegisterHcint7FieldHdesclstrollintr7Mask  = 0x2000
)

func (r *RegisterHcint7Type) GetHdesclstrollintr7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcint7FieldHdesclstrollintr7Mask) != 0
}

func (r *RegisterHcint7Type) SetHdesclstrollintr7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcint7FieldHdesclstrollintr7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcint7FieldHdesclstrollintr7Mask)
	}
}

type RegisterHcintmsk7Type uint32

func (r *RegisterHcintmsk7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcintmsk7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcintmsk7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcintmsk7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcintmsk7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcintmsk7FieldHxfercomplmsk7Shift = 0
	RegisterHcintmsk7FieldHxfercomplmsk7Mask  = 0x1
)

func (r *RegisterHcintmsk7Type) GetHxfercomplmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHxfercomplmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHxfercomplmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHxfercomplmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHxfercomplmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHchhltdmsk7Shift = 1
	RegisterHcintmsk7FieldHchhltdmsk7Mask  = 0x2
)

func (r *RegisterHcintmsk7Type) GetHchhltdmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHchhltdmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHchhltdmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHchhltdmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHchhltdmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHahberrmsk7Shift = 2
	RegisterHcintmsk7FieldHahberrmsk7Mask  = 0x4
)

func (r *RegisterHcintmsk7Type) GetHahberrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHahberrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHahberrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHahberrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHahberrmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHstallmsk7Shift = 3
	RegisterHcintmsk7FieldHstallmsk7Mask  = 0x8
)

func (r *RegisterHcintmsk7Type) GetHstallmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHstallmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHstallmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHstallmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHstallmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHnakmsk7Shift = 4
	RegisterHcintmsk7FieldHnakmsk7Mask  = 0x10
)

func (r *RegisterHcintmsk7Type) GetHnakmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHnakmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHnakmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHnakmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHnakmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHackmsk7Shift = 5
	RegisterHcintmsk7FieldHackmsk7Mask  = 0x20
)

func (r *RegisterHcintmsk7Type) GetHackmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHackmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHackmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHackmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHackmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHnyetmsk7Shift = 6
	RegisterHcintmsk7FieldHnyetmsk7Mask  = 0x40
)

func (r *RegisterHcintmsk7Type) GetHnyetmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHnyetmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHnyetmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHnyetmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHnyetmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHxacterrmsk7Shift = 7
	RegisterHcintmsk7FieldHxacterrmsk7Mask  = 0x80
)

func (r *RegisterHcintmsk7Type) GetHxacterrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHxacterrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHxacterrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHxacterrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHxacterrmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHbblerrmsk7Shift = 8
	RegisterHcintmsk7FieldHbblerrmsk7Mask  = 0x100
)

func (r *RegisterHcintmsk7Type) GetHbblerrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHbblerrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHbblerrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHbblerrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHbblerrmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHfrmovrunmsk7Shift = 9
	RegisterHcintmsk7FieldHfrmovrunmsk7Mask  = 0x200
)

func (r *RegisterHcintmsk7Type) GetHfrmovrunmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHfrmovrunmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHfrmovrunmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHfrmovrunmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHfrmovrunmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHdatatglerrmsk7Shift = 10
	RegisterHcintmsk7FieldHdatatglerrmsk7Mask  = 0x400
)

func (r *RegisterHcintmsk7Type) GetHdatatglerrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHdatatglerrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHdatatglerrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHdatatglerrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHdatatglerrmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHbnaintrmsk7Shift = 11
	RegisterHcintmsk7FieldHbnaintrmsk7Mask  = 0x800
)

func (r *RegisterHcintmsk7Type) GetHbnaintrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHbnaintrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHbnaintrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHbnaintrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHbnaintrmsk7Mask)
	}
}

const (
	RegisterHcintmsk7FieldHdesclstrollintrmsk7Shift = 13
	RegisterHcintmsk7FieldHdesclstrollintrmsk7Mask  = 0x2000
)

func (r *RegisterHcintmsk7Type) GetHdesclstrollintrmsk7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHcintmsk7FieldHdesclstrollintrmsk7Mask) != 0
}

func (r *RegisterHcintmsk7Type) SetHdesclstrollintrmsk7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHcintmsk7FieldHdesclstrollintrmsk7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHcintmsk7FieldHdesclstrollintrmsk7Mask)
	}
}

type RegisterHctsiz7Type uint32

func (r *RegisterHctsiz7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHctsiz7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHctsiz7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHctsiz7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHctsiz7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHctsiz7FieldHxfersize7Shift = 0
	RegisterHctsiz7FieldHxfersize7Mask  = 0x7ffff
)

func (r *RegisterHctsiz7Type) GetHxfersize7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz7FieldHxfersize7Mask) >> RegisterHctsiz7FieldHxfersize7Shift)
}

func (r *RegisterHctsiz7Type) SetHxfersize7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz7FieldHxfersize7Mask)|(uint32(value)<<RegisterHctsiz7FieldHxfersize7Shift))
}

const (
	RegisterHctsiz7FieldHpktcnt7Shift = 19
	RegisterHctsiz7FieldHpktcnt7Mask  = 0x1ff80000
)

func (r *RegisterHctsiz7Type) GetHpktcnt7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz7FieldHpktcnt7Mask) >> RegisterHctsiz7FieldHpktcnt7Shift)
}

func (r *RegisterHctsiz7Type) SetHpktcnt7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz7FieldHpktcnt7Mask)|(uint32(value)<<RegisterHctsiz7FieldHpktcnt7Shift))
}

const (
	RegisterHctsiz7FieldHpid7Shift = 29
	RegisterHctsiz7FieldHpid7Mask  = 0x60000000
)

func (r *RegisterHctsiz7Type) GetHpid7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz7FieldHpid7Mask) >> RegisterHctsiz7FieldHpid7Shift)
}

func (r *RegisterHctsiz7Type) SetHpid7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz7FieldHpid7Mask)|(uint32(value)<<RegisterHctsiz7FieldHpid7Shift))
}

const (
	RegisterHctsiz7FieldHdopng7Shift = 31
	RegisterHctsiz7FieldHdopng7Mask  = 0x80000000
)

func (r *RegisterHctsiz7Type) GetHdopng7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHctsiz7FieldHdopng7Mask) != 0
}

func (r *RegisterHctsiz7Type) SetHdopng7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHctsiz7FieldHdopng7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHctsiz7FieldHdopng7Mask)
	}
}

type RegisterHcdma7Type uint32

func (r *RegisterHcdma7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdma7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdma7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdma7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdma7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdma7FieldHdmaaddr7Shift = 0
	RegisterHcdma7FieldHdmaaddr7Mask  = 0xffffffff
)

func (r *RegisterHcdma7Type) GetHdmaaddr7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdma7FieldHdmaaddr7Mask) >> RegisterHcdma7FieldHdmaaddr7Shift)
}

func (r *RegisterHcdma7Type) SetHdmaaddr7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHcdma7FieldHdmaaddr7Mask)|(uint32(value)<<RegisterHcdma7FieldHdmaaddr7Shift))
}

type RegisterHcdmab7Type uint32

func (r *RegisterHcdmab7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHcdmab7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHcdmab7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHcdmab7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHcdmab7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHcdmab7FieldHhcdmab7Shift = 0
	RegisterHcdmab7FieldHhcdmab7Mask  = 0xffffffff
)

func (r *RegisterHcdmab7Type) GetHhcdmab7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHcdmab7FieldHhcdmab7Mask) >> RegisterHcdmab7FieldHhcdmab7Shift)
}

type RegisterDcfgType uint32

func (r *RegisterDcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcfgFieldNzstsouthshkShift = 2
	RegisterDcfgFieldNzstsouthshkMask  = 0x4
)

func (r *RegisterDcfgType) GetNzstsouthshk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldNzstsouthshkMask) != 0
}

func (r *RegisterDcfgType) SetNzstsouthshk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldNzstsouthshkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldNzstsouthshkMask)
	}
}

const (
	RegisterDcfgFieldEna32khzsuspShift = 3
	RegisterDcfgFieldEna32khzsuspMask  = 0x8
)

func (r *RegisterDcfgType) GetEna32khzsusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldEna32khzsuspMask) != 0
}

func (r *RegisterDcfgType) SetEna32khzsusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldEna32khzsuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldEna32khzsuspMask)
	}
}

const (
	RegisterDcfgFieldDevaddrShift = 4
	RegisterDcfgFieldDevaddrMask  = 0x7f0
)

func (r *RegisterDcfgType) GetDevaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldDevaddrMask) >> RegisterDcfgFieldDevaddrShift)
}

func (r *RegisterDcfgType) SetDevaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldDevaddrMask)|(uint32(value)<<RegisterDcfgFieldDevaddrShift))
}

const (
	RegisterDcfgFieldPerfrlintShift = 11
	RegisterDcfgFieldPerfrlintMask  = 0x1800
)

func (r *RegisterDcfgType) GetPerfrlint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldPerfrlintMask) >> RegisterDcfgFieldPerfrlintShift)
}

func (r *RegisterDcfgType) SetPerfrlint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldPerfrlintMask)|(uint32(value)<<RegisterDcfgFieldPerfrlintShift))
}

const (
	RegisterDcfgFieldEndevoutnakShift = 13
	RegisterDcfgFieldEndevoutnakMask  = 0x2000
)

func (r *RegisterDcfgType) GetEndevoutnak() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldEndevoutnakMask) != 0
}

func (r *RegisterDcfgType) SetEndevoutnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldEndevoutnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldEndevoutnakMask)
	}
}

const (
	RegisterDcfgFieldXcvrdlyShift = 14
	RegisterDcfgFieldXcvrdlyMask  = 0x4000
)

func (r *RegisterDcfgType) GetXcvrdly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldXcvrdlyMask) != 0
}

func (r *RegisterDcfgType) SetXcvrdly(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldXcvrdlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldXcvrdlyMask)
	}
}

const (
	RegisterDcfgFieldErraticintmskShift = 15
	RegisterDcfgFieldErraticintmskMask  = 0x8000
)

func (r *RegisterDcfgType) GetErraticintmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldErraticintmskMask) != 0
}

func (r *RegisterDcfgType) SetErraticintmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldErraticintmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldErraticintmskMask)
	}
}

const (
	RegisterDcfgFieldEpmiscntShift = 18
	RegisterDcfgFieldEpmiscntMask  = 0x7c0000
)

func (r *RegisterDcfgType) GetEpmiscnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldEpmiscntMask) >> RegisterDcfgFieldEpmiscntShift)
}

func (r *RegisterDcfgType) SetEpmiscnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldEpmiscntMask)|(uint32(value)<<RegisterDcfgFieldEpmiscntShift))
}

const (
	RegisterDcfgFieldDescdmaShift = 23
	RegisterDcfgFieldDescdmaMask  = 0x800000
)

func (r *RegisterDcfgType) GetDescdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldDescdmaMask) != 0
}

func (r *RegisterDcfgType) SetDescdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgFieldDescdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldDescdmaMask)
	}
}

const (
	RegisterDcfgFieldPerschintvlShift = 24
	RegisterDcfgFieldPerschintvlMask  = 0x3000000
)

func (r *RegisterDcfgType) GetPerschintvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldPerschintvlMask) >> RegisterDcfgFieldPerschintvlShift)
}

func (r *RegisterDcfgType) SetPerschintvl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldPerschintvlMask)|(uint32(value)<<RegisterDcfgFieldPerschintvlShift))
}

const (
	RegisterDcfgFieldResvalidShift = 26
	RegisterDcfgFieldResvalidMask  = 0xfc000000
)

func (r *RegisterDcfgType) GetResvalid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgFieldResvalidMask) >> RegisterDcfgFieldResvalidShift)
}

func (r *RegisterDcfgType) SetResvalid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgFieldResvalidMask)|(uint32(value)<<RegisterDcfgFieldResvalidShift))
}

type RegisterDctlType uint32

func (r *RegisterDctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDctlFieldRmtwkupsigShift = 0
	RegisterDctlFieldRmtwkupsigMask  = 0x1
)

func (r *RegisterDctlType) GetRmtwkupsig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldRmtwkupsigMask) != 0
}

func (r *RegisterDctlType) SetRmtwkupsig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldRmtwkupsigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldRmtwkupsigMask)
	}
}

const (
	RegisterDctlFieldSftdisconShift = 1
	RegisterDctlFieldSftdisconMask  = 0x2
)

func (r *RegisterDctlType) GetSftdiscon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldSftdisconMask) != 0
}

func (r *RegisterDctlType) SetSftdiscon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldSftdisconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldSftdisconMask)
	}
}

const (
	RegisterDctlFieldGnpinnakstsShift = 2
	RegisterDctlFieldGnpinnakstsMask  = 0x4
)

func (r *RegisterDctlType) GetGnpinnaksts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldGnpinnakstsMask) != 0
}

const (
	RegisterDctlFieldGoutnakstsShift = 3
	RegisterDctlFieldGoutnakstsMask  = 0x8
)

func (r *RegisterDctlType) GetGoutnaksts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldGoutnakstsMask) != 0
}

const (
	RegisterDctlFieldTstctlShift = 4
	RegisterDctlFieldTstctlMask  = 0x70
)

func (r *RegisterDctlType) GetTstctl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldTstctlMask) >> RegisterDctlFieldTstctlShift)
}

func (r *RegisterDctlType) SetTstctl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldTstctlMask)|(uint32(value)<<RegisterDctlFieldTstctlShift))
}

const (
	RegisterDctlFieldSgnpinnakShift = 7
	RegisterDctlFieldSgnpinnakMask  = 0x80
)

func (r *RegisterDctlType) SetSgnpinnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldSgnpinnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldSgnpinnakMask)
	}
}

const (
	RegisterDctlFieldCgnpinnakShift = 8
	RegisterDctlFieldCgnpinnakMask  = 0x100
)

func (r *RegisterDctlType) SetCgnpinnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldCgnpinnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldCgnpinnakMask)
	}
}

const (
	RegisterDctlFieldSgoutnakShift = 9
	RegisterDctlFieldSgoutnakMask  = 0x200
)

func (r *RegisterDctlType) SetSgoutnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldSgoutnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldSgoutnakMask)
	}
}

const (
	RegisterDctlFieldCgoutnakShift = 10
	RegisterDctlFieldCgoutnakMask  = 0x400
)

func (r *RegisterDctlType) SetCgoutnak(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldCgoutnakMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldCgoutnakMask)
	}
}

const (
	RegisterDctlFieldPwronprgdoneShift = 11
	RegisterDctlFieldPwronprgdoneMask  = 0x800
)

func (r *RegisterDctlType) GetPwronprgdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldPwronprgdoneMask) != 0
}

func (r *RegisterDctlType) SetPwronprgdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldPwronprgdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldPwronprgdoneMask)
	}
}

const (
	RegisterDctlFieldGmcShift = 13
	RegisterDctlFieldGmcMask  = 0x6000
)

func (r *RegisterDctlType) GetGmc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldGmcMask) >> RegisterDctlFieldGmcShift)
}

func (r *RegisterDctlType) SetGmc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldGmcMask)|(uint32(value)<<RegisterDctlFieldGmcShift))
}

const (
	RegisterDctlFieldIgnrfrmnumShift = 15
	RegisterDctlFieldIgnrfrmnumMask  = 0x8000
)

func (r *RegisterDctlType) GetIgnrfrmnum() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldIgnrfrmnumMask) != 0
}

func (r *RegisterDctlType) SetIgnrfrmnum(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldIgnrfrmnumMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldIgnrfrmnumMask)
	}
}

const (
	RegisterDctlFieldNakonbbleShift = 16
	RegisterDctlFieldNakonbbleMask  = 0x10000
)

func (r *RegisterDctlType) GetNakonbble() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldNakonbbleMask) != 0
}

func (r *RegisterDctlType) SetNakonbble(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldNakonbbleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldNakonbbleMask)
	}
}

const (
	RegisterDctlFieldEncountonbnaShift = 17
	RegisterDctlFieldEncountonbnaMask  = 0x20000
)

func (r *RegisterDctlType) GetEncountonbna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldEncountonbnaMask) != 0
}

func (r *RegisterDctlType) SetEncountonbna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldEncountonbnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldEncountonbnaMask)
	}
}

const (
	RegisterDctlFieldDeepsleepbeslrejectShift = 18
	RegisterDctlFieldDeepsleepbeslrejectMask  = 0x40000
)

func (r *RegisterDctlType) GetDeepsleepbeslreject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDctlFieldDeepsleepbeslrejectMask) != 0
}

func (r *RegisterDctlType) SetDeepsleepbeslreject(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDctlFieldDeepsleepbeslrejectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDctlFieldDeepsleepbeslrejectMask)
	}
}

type RegisterDstsType uint32

func (r *RegisterDstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDstsFieldSuspstsShift = 0
	RegisterDstsFieldSuspstsMask  = 0x1
)

func (r *RegisterDstsType) GetSuspsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDstsFieldSuspstsMask) != 0
}

const (
	RegisterDstsFieldEnumspdShift = 1
	RegisterDstsFieldEnumspdMask  = 0x6
)

func (r *RegisterDstsType) GetEnumspd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDstsFieldEnumspdMask) >> RegisterDstsFieldEnumspdShift)
}

const (
	RegisterDstsFieldErrticerrShift = 3
	RegisterDstsFieldErrticerrMask  = 0x8
)

func (r *RegisterDstsType) GetErrticerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDstsFieldErrticerrMask) != 0
}

const (
	RegisterDstsFieldSoffnShift = 8
	RegisterDstsFieldSoffnMask  = 0x3fff00
)

func (r *RegisterDstsType) GetSoffn() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDstsFieldSoffnMask) >> RegisterDstsFieldSoffnShift)
}

const (
	RegisterDstsFieldDevlnstsShift = 22
	RegisterDstsFieldDevlnstsMask  = 0xc00000
)

func (r *RegisterDstsType) GetDevlnsts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDstsFieldDevlnstsMask) >> RegisterDstsFieldDevlnstsShift)
}

type RegisterDiepmskType uint32

func (r *RegisterDiepmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepmskFieldDixfercomplmskShift = 0
	RegisterDiepmskFieldDixfercomplmskMask  = 0x1
)

func (r *RegisterDiepmskType) GetDixfercomplmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldDixfercomplmskMask) != 0
}

func (r *RegisterDiepmskType) SetDixfercomplmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldDixfercomplmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldDixfercomplmskMask)
	}
}

const (
	RegisterDiepmskFieldDiepdisbldmskShift = 1
	RegisterDiepmskFieldDiepdisbldmskMask  = 0x2
)

func (r *RegisterDiepmskType) GetDiepdisbldmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldDiepdisbldmskMask) != 0
}

func (r *RegisterDiepmskType) SetDiepdisbldmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldDiepdisbldmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldDiepdisbldmskMask)
	}
}

const (
	RegisterDiepmskFieldDiahbermskShift = 2
	RegisterDiepmskFieldDiahbermskMask  = 0x4
)

func (r *RegisterDiepmskType) GetDiahbermsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldDiahbermskMask) != 0
}

func (r *RegisterDiepmskType) SetDiahbermsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldDiahbermskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldDiahbermskMask)
	}
}

const (
	RegisterDiepmskFieldTimeoutmskShift = 3
	RegisterDiepmskFieldTimeoutmskMask  = 0x8
)

func (r *RegisterDiepmskType) GetTimeoutmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldTimeoutmskMask) != 0
}

func (r *RegisterDiepmskType) SetTimeoutmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldTimeoutmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldTimeoutmskMask)
	}
}

const (
	RegisterDiepmskFieldIntkntxfempmskShift = 4
	RegisterDiepmskFieldIntkntxfempmskMask  = 0x10
)

func (r *RegisterDiepmskType) GetIntkntxfempmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldIntkntxfempmskMask) != 0
}

func (r *RegisterDiepmskType) SetIntkntxfempmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldIntkntxfempmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldIntkntxfempmskMask)
	}
}

const (
	RegisterDiepmskFieldIntknepmismskShift = 5
	RegisterDiepmskFieldIntknepmismskMask  = 0x20
)

func (r *RegisterDiepmskType) GetIntknepmismsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldIntknepmismskMask) != 0
}

func (r *RegisterDiepmskType) SetIntknepmismsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldIntknepmismskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldIntknepmismskMask)
	}
}

const (
	RegisterDiepmskFieldInepnakeffmskShift = 6
	RegisterDiepmskFieldInepnakeffmskMask  = 0x40
)

func (r *RegisterDiepmskType) GetInepnakeffmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldInepnakeffmskMask) != 0
}

func (r *RegisterDiepmskType) SetInepnakeffmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldInepnakeffmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldInepnakeffmskMask)
	}
}

const (
	RegisterDiepmskFieldTxfifoundrnmskShift = 8
	RegisterDiepmskFieldTxfifoundrnmskMask  = 0x100
)

func (r *RegisterDiepmskType) GetTxfifoundrnmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldTxfifoundrnmskMask) != 0
}

func (r *RegisterDiepmskType) SetTxfifoundrnmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldTxfifoundrnmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldTxfifoundrnmskMask)
	}
}

const (
	RegisterDiepmskFieldBnainintrmskShift = 9
	RegisterDiepmskFieldBnainintrmskMask  = 0x200
)

func (r *RegisterDiepmskType) GetBnainintrmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldBnainintrmskMask) != 0
}

func (r *RegisterDiepmskType) SetBnainintrmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldBnainintrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldBnainintrmskMask)
	}
}

const (
	RegisterDiepmskFieldDinakmskShift = 13
	RegisterDiepmskFieldDinakmskMask  = 0x2000
)

func (r *RegisterDiepmskType) GetDinakmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepmskFieldDinakmskMask) != 0
}

func (r *RegisterDiepmskType) SetDinakmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepmskFieldDinakmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepmskFieldDinakmskMask)
	}
}

type RegisterDoepmskType uint32

func (r *RegisterDoepmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepmskFieldXfercomplmskShift = 0
	RegisterDoepmskFieldXfercomplmskMask  = 0x1
)

func (r *RegisterDoepmskType) GetXfercomplmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldXfercomplmskMask) != 0
}

func (r *RegisterDoepmskType) SetXfercomplmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldXfercomplmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldXfercomplmskMask)
	}
}

const (
	RegisterDoepmskFieldEpdisbldmskShift = 1
	RegisterDoepmskFieldEpdisbldmskMask  = 0x2
)

func (r *RegisterDoepmskType) GetEpdisbldmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldEpdisbldmskMask) != 0
}

func (r *RegisterDoepmskType) SetEpdisbldmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldEpdisbldmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldEpdisbldmskMask)
	}
}

const (
	RegisterDoepmskFieldAhbermskShift = 2
	RegisterDoepmskFieldAhbermskMask  = 0x4
)

func (r *RegisterDoepmskType) GetAhbermsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldAhbermskMask) != 0
}

func (r *RegisterDoepmskType) SetAhbermsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldAhbermskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldAhbermskMask)
	}
}

const (
	RegisterDoepmskFieldSetupmskShift = 3
	RegisterDoepmskFieldSetupmskMask  = 0x8
)

func (r *RegisterDoepmskType) GetSetupmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldSetupmskMask) != 0
}

func (r *RegisterDoepmskType) SetSetupmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldSetupmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldSetupmskMask)
	}
}

const (
	RegisterDoepmskFieldOuttknepdismskShift = 4
	RegisterDoepmskFieldOuttknepdismskMask  = 0x10
)

func (r *RegisterDoepmskType) GetOuttknepdismsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldOuttknepdismskMask) != 0
}

func (r *RegisterDoepmskType) SetOuttknepdismsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldOuttknepdismskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldOuttknepdismskMask)
	}
}

const (
	RegisterDoepmskFieldStsphsercvdmskShift = 5
	RegisterDoepmskFieldStsphsercvdmskMask  = 0x20
)

func (r *RegisterDoepmskType) GetStsphsercvdmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldStsphsercvdmskMask) != 0
}

func (r *RegisterDoepmskType) SetStsphsercvdmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldStsphsercvdmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldStsphsercvdmskMask)
	}
}

const (
	RegisterDoepmskFieldBack2backsetupShift = 6
	RegisterDoepmskFieldBack2backsetupMask  = 0x40
)

func (r *RegisterDoepmskType) GetBack2backsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldBack2backsetupMask) != 0
}

func (r *RegisterDoepmskType) SetBack2backsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldBack2backsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldBack2backsetupMask)
	}
}

const (
	RegisterDoepmskFieldOutpkterrmskShift = 8
	RegisterDoepmskFieldOutpkterrmskMask  = 0x100
)

func (r *RegisterDoepmskType) GetOutpkterrmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldOutpkterrmskMask) != 0
}

func (r *RegisterDoepmskType) SetOutpkterrmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldOutpkterrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldOutpkterrmskMask)
	}
}

const (
	RegisterDoepmskFieldBnaoutintrmskShift = 9
	RegisterDoepmskFieldBnaoutintrmskMask  = 0x200
)

func (r *RegisterDoepmskType) GetBnaoutintrmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldBnaoutintrmskMask) != 0
}

func (r *RegisterDoepmskType) SetBnaoutintrmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldBnaoutintrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldBnaoutintrmskMask)
	}
}

const (
	RegisterDoepmskFieldBbleerrmskShift = 12
	RegisterDoepmskFieldBbleerrmskMask  = 0x1000
)

func (r *RegisterDoepmskType) GetBbleerrmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldBbleerrmskMask) != 0
}

func (r *RegisterDoepmskType) SetBbleerrmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldBbleerrmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldBbleerrmskMask)
	}
}

const (
	RegisterDoepmskFieldNakmskShift = 13
	RegisterDoepmskFieldNakmskMask  = 0x2000
)

func (r *RegisterDoepmskType) GetNakmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldNakmskMask) != 0
}

func (r *RegisterDoepmskType) SetNakmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldNakmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldNakmskMask)
	}
}

const (
	RegisterDoepmskFieldNyetmskShift = 14
	RegisterDoepmskFieldNyetmskMask  = 0x4000
)

func (r *RegisterDoepmskType) GetNyetmsk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepmskFieldNyetmskMask) != 0
}

func (r *RegisterDoepmskType) SetNyetmsk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepmskFieldNyetmskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepmskFieldNyetmskMask)
	}
}

type RegisterDaintType uint32

func (r *RegisterDaintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDaintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDaintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDaintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDaintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDaintFieldInepint0Shift = 0
	RegisterDaintFieldInepint0Mask  = 0x1
)

func (r *RegisterDaintType) GetInepint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint0Mask) != 0
}

const (
	RegisterDaintFieldInepint1Shift = 1
	RegisterDaintFieldInepint1Mask  = 0x2
)

func (r *RegisterDaintType) GetInepint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint1Mask) != 0
}

const (
	RegisterDaintFieldInepint2Shift = 2
	RegisterDaintFieldInepint2Mask  = 0x4
)

func (r *RegisterDaintType) GetInepint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint2Mask) != 0
}

const (
	RegisterDaintFieldInepint3Shift = 3
	RegisterDaintFieldInepint3Mask  = 0x8
)

func (r *RegisterDaintType) GetInepint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint3Mask) != 0
}

const (
	RegisterDaintFieldInepint4Shift = 4
	RegisterDaintFieldInepint4Mask  = 0x10
)

func (r *RegisterDaintType) GetInepint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint4Mask) != 0
}

const (
	RegisterDaintFieldInepint5Shift = 5
	RegisterDaintFieldInepint5Mask  = 0x20
)

func (r *RegisterDaintType) GetInepint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint5Mask) != 0
}

const (
	RegisterDaintFieldInepint6Shift = 6
	RegisterDaintFieldInepint6Mask  = 0x40
)

func (r *RegisterDaintType) GetInepint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldInepint6Mask) != 0
}

const (
	RegisterDaintFieldOutepint0Shift = 16
	RegisterDaintFieldOutepint0Mask  = 0x10000
)

func (r *RegisterDaintType) GetOutepint0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint0Mask) != 0
}

const (
	RegisterDaintFieldOutepint1Shift = 17
	RegisterDaintFieldOutepint1Mask  = 0x20000
)

func (r *RegisterDaintType) GetOutepint1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint1Mask) != 0
}

const (
	RegisterDaintFieldOutepint2Shift = 18
	RegisterDaintFieldOutepint2Mask  = 0x40000
)

func (r *RegisterDaintType) GetOutepint2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint2Mask) != 0
}

const (
	RegisterDaintFieldOutepint3Shift = 19
	RegisterDaintFieldOutepint3Mask  = 0x80000
)

func (r *RegisterDaintType) GetOutepint3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint3Mask) != 0
}

const (
	RegisterDaintFieldOutepint4Shift = 20
	RegisterDaintFieldOutepint4Mask  = 0x100000
)

func (r *RegisterDaintType) GetOutepint4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint4Mask) != 0
}

const (
	RegisterDaintFieldOutepint5Shift = 21
	RegisterDaintFieldOutepint5Mask  = 0x200000
)

func (r *RegisterDaintType) GetOutepint5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint5Mask) != 0
}

const (
	RegisterDaintFieldOutepint6Shift = 22
	RegisterDaintFieldOutepint6Mask  = 0x400000
)

func (r *RegisterDaintType) GetOutepint6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintFieldOutepint6Mask) != 0
}

type RegisterDaintmskType uint32

func (r *RegisterDaintmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDaintmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDaintmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDaintmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDaintmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDaintmskFieldInepmsk0Shift = 0
	RegisterDaintmskFieldInepmsk0Mask  = 0x1
)

func (r *RegisterDaintmskType) GetInepmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk0Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk0Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk1Shift = 1
	RegisterDaintmskFieldInepmsk1Mask  = 0x2
)

func (r *RegisterDaintmskType) GetInepmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk1Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk1Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk2Shift = 2
	RegisterDaintmskFieldInepmsk2Mask  = 0x4
)

func (r *RegisterDaintmskType) GetInepmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk2Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk2Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk3Shift = 3
	RegisterDaintmskFieldInepmsk3Mask  = 0x8
)

func (r *RegisterDaintmskType) GetInepmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk3Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk3Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk4Shift = 4
	RegisterDaintmskFieldInepmsk4Mask  = 0x10
)

func (r *RegisterDaintmskType) GetInepmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk4Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk4Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk5Shift = 5
	RegisterDaintmskFieldInepmsk5Mask  = 0x20
)

func (r *RegisterDaintmskType) GetInepmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk5Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk5Mask)
	}
}

const (
	RegisterDaintmskFieldInepmsk6Shift = 6
	RegisterDaintmskFieldInepmsk6Mask  = 0x40
)

func (r *RegisterDaintmskType) GetInepmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldInepmsk6Mask) != 0
}

func (r *RegisterDaintmskType) SetInepmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldInepmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldInepmsk6Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk0Shift = 16
	RegisterDaintmskFieldOutepmsk0Mask  = 0x10000
)

func (r *RegisterDaintmskType) GetOutepmsk0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk0Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk0Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk1Shift = 17
	RegisterDaintmskFieldOutepmsk1Mask  = 0x20000
)

func (r *RegisterDaintmskType) GetOutepmsk1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk1Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk1Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk2Shift = 18
	RegisterDaintmskFieldOutepmsk2Mask  = 0x40000
)

func (r *RegisterDaintmskType) GetOutepmsk2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk2Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk2Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk3Shift = 19
	RegisterDaintmskFieldOutepmsk3Mask  = 0x80000
)

func (r *RegisterDaintmskType) GetOutepmsk3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk3Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk3Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk4Shift = 20
	RegisterDaintmskFieldOutepmsk4Mask  = 0x100000
)

func (r *RegisterDaintmskType) GetOutepmsk4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk4Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk4Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk5Shift = 21
	RegisterDaintmskFieldOutepmsk5Mask  = 0x200000
)

func (r *RegisterDaintmskType) GetOutepmsk5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk5Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk5Mask)
	}
}

const (
	RegisterDaintmskFieldOutepmsk6Shift = 22
	RegisterDaintmskFieldOutepmsk6Mask  = 0x400000
)

func (r *RegisterDaintmskType) GetOutepmsk6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDaintmskFieldOutepmsk6Mask) != 0
}

func (r *RegisterDaintmskType) SetOutepmsk6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDaintmskFieldOutepmsk6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDaintmskFieldOutepmsk6Mask)
	}
}

type RegisterDvbusdisType uint32

func (r *RegisterDvbusdisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDvbusdisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDvbusdisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDvbusdisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDvbusdisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDvbusdisFieldDvbusdisShift = 0
	RegisterDvbusdisFieldDvbusdisMask  = 0xffff
)

func (r *RegisterDvbusdisType) GetDvbusdis() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDvbusdisFieldDvbusdisMask) >> RegisterDvbusdisFieldDvbusdisShift)
}

func (r *RegisterDvbusdisType) SetDvbusdis(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDvbusdisFieldDvbusdisMask)|(uint32(value)<<RegisterDvbusdisFieldDvbusdisShift))
}

type RegisterDvbuspulseType uint32

func (r *RegisterDvbuspulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDvbuspulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDvbuspulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDvbuspulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDvbuspulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDvbuspulseFieldDvbuspulseShift = 0
	RegisterDvbuspulseFieldDvbuspulseMask  = 0xfff
)

func (r *RegisterDvbuspulseType) GetDvbuspulse() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDvbuspulseFieldDvbuspulseMask) >> RegisterDvbuspulseFieldDvbuspulseShift)
}

func (r *RegisterDvbuspulseType) SetDvbuspulse(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDvbuspulseFieldDvbuspulseMask)|(uint32(value)<<RegisterDvbuspulseFieldDvbuspulseShift))
}

type RegisterDthrctlType uint32

func (r *RegisterDthrctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDthrctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDthrctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDthrctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDthrctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDthrctlFieldNonisothrenShift = 0
	RegisterDthrctlFieldNonisothrenMask  = 0x1
)

func (r *RegisterDthrctlType) GetNonisothren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldNonisothrenMask) != 0
}

func (r *RegisterDthrctlType) SetNonisothren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDthrctlFieldNonisothrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldNonisothrenMask)
	}
}

const (
	RegisterDthrctlFieldIsothrenShift = 1
	RegisterDthrctlFieldIsothrenMask  = 0x2
)

func (r *RegisterDthrctlType) GetIsothren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldIsothrenMask) != 0
}

func (r *RegisterDthrctlType) SetIsothren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDthrctlFieldIsothrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldIsothrenMask)
	}
}

const (
	RegisterDthrctlFieldTxthrlenShift = 2
	RegisterDthrctlFieldTxthrlenMask  = 0x7fc
)

func (r *RegisterDthrctlType) GetTxthrlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldTxthrlenMask) >> RegisterDthrctlFieldTxthrlenShift)
}

func (r *RegisterDthrctlType) SetTxthrlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldTxthrlenMask)|(uint32(value)<<RegisterDthrctlFieldTxthrlenShift))
}

const (
	RegisterDthrctlFieldAhbthrratioShift = 11
	RegisterDthrctlFieldAhbthrratioMask  = 0x1800
)

func (r *RegisterDthrctlType) GetAhbthrratio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldAhbthrratioMask) >> RegisterDthrctlFieldAhbthrratioShift)
}

func (r *RegisterDthrctlType) SetAhbthrratio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldAhbthrratioMask)|(uint32(value)<<RegisterDthrctlFieldAhbthrratioShift))
}

const (
	RegisterDthrctlFieldRxthrenShift = 16
	RegisterDthrctlFieldRxthrenMask  = 0x10000
)

func (r *RegisterDthrctlType) GetRxthren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldRxthrenMask) != 0
}

func (r *RegisterDthrctlType) SetRxthren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDthrctlFieldRxthrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldRxthrenMask)
	}
}

const (
	RegisterDthrctlFieldRxthrlenShift = 17
	RegisterDthrctlFieldRxthrlenMask  = 0x3fe0000
)

func (r *RegisterDthrctlType) GetRxthrlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldRxthrlenMask) >> RegisterDthrctlFieldRxthrlenShift)
}

func (r *RegisterDthrctlType) SetRxthrlen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldRxthrlenMask)|(uint32(value)<<RegisterDthrctlFieldRxthrlenShift))
}

const (
	RegisterDthrctlFieldArbprkenShift = 27
	RegisterDthrctlFieldArbprkenMask  = 0x8000000
)

func (r *RegisterDthrctlType) GetArbprken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDthrctlFieldArbprkenMask) != 0
}

func (r *RegisterDthrctlType) SetArbprken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDthrctlFieldArbprkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDthrctlFieldArbprkenMask)
	}
}

type RegisterDiepempmskType uint32

func (r *RegisterDiepempmskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepempmskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepempmskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepempmskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepempmskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepempmskFieldDineptxfempmskShift = 0
	RegisterDiepempmskFieldDineptxfempmskMask  = 0xffff
)

func (r *RegisterDiepempmskType) GetDineptxfempmsk() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDiepempmskFieldDineptxfempmskMask) >> RegisterDiepempmskFieldDineptxfempmskShift)
}

func (r *RegisterDiepempmskType) SetDineptxfempmsk(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepempmskFieldDineptxfempmskMask)|(uint32(value)<<RegisterDiepempmskFieldDineptxfempmskShift))
}

type RegisterDiepctl0Type uint32

func (r *RegisterDiepctl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl0FieldDmps0Shift = 0
	RegisterDiepctl0FieldDmps0Mask  = 0x3
)

func (r *RegisterDiepctl0Type) GetDmps0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDmps0Mask) >> RegisterDiepctl0FieldDmps0Shift)
}

func (r *RegisterDiepctl0Type) SetDmps0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDmps0Mask)|(uint32(value)<<RegisterDiepctl0FieldDmps0Shift))
}

const (
	RegisterDiepctl0FieldDusbactep0Shift = 15
	RegisterDiepctl0FieldDusbactep0Mask  = 0x8000
)

func (r *RegisterDiepctl0Type) GetDusbactep0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDusbactep0Mask) != 0
}

const (
	RegisterDiepctl0FieldDnaksts0Shift = 17
	RegisterDiepctl0FieldDnaksts0Mask  = 0x20000
)

func (r *RegisterDiepctl0Type) GetDnaksts0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDnaksts0Mask) != 0
}

const (
	RegisterDiepctl0FieldDeptype0Shift = 18
	RegisterDiepctl0FieldDeptype0Mask  = 0xc0000
)

func (r *RegisterDiepctl0Type) GetDeptype0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDeptype0Mask) >> RegisterDiepctl0FieldDeptype0Shift)
}

const (
	RegisterDiepctl0FieldDstall0Shift = 21
	RegisterDiepctl0FieldDstall0Mask  = 0x200000
)

func (r *RegisterDiepctl0Type) GetDstall0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDstall0Mask) != 0
}

func (r *RegisterDiepctl0Type) SetDstall0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl0FieldDstall0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDstall0Mask)
	}
}

const (
	RegisterDiepctl0FieldDtxfnum0Shift = 22
	RegisterDiepctl0FieldDtxfnum0Mask  = 0x3c00000
)

func (r *RegisterDiepctl0Type) GetDtxfnum0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDtxfnum0Mask) >> RegisterDiepctl0FieldDtxfnum0Shift)
}

func (r *RegisterDiepctl0Type) SetDtxfnum0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDtxfnum0Mask)|(uint32(value)<<RegisterDiepctl0FieldDtxfnum0Shift))
}

const (
	RegisterDiepctl0FieldDcnak0Shift = 26
	RegisterDiepctl0FieldDcnak0Mask  = 0x4000000
)

func (r *RegisterDiepctl0Type) SetDcnak0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl0FieldDcnak0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDcnak0Mask)
	}
}

const (
	RegisterDiepctl0FieldDisnak0Shift = 27
	RegisterDiepctl0FieldDisnak0Mask  = 0x8000000
)

func (r *RegisterDiepctl0Type) SetDisnak0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl0FieldDisnak0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDisnak0Mask)
	}
}

const (
	RegisterDiepctl0FieldDepdis0Shift = 30
	RegisterDiepctl0FieldDepdis0Mask  = 0x40000000
)

func (r *RegisterDiepctl0Type) GetDepdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDepdis0Mask) != 0
}

func (r *RegisterDiepctl0Type) SetDepdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl0FieldDepdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDepdis0Mask)
	}
}

const (
	RegisterDiepctl0FieldDepena0Shift = 31
	RegisterDiepctl0FieldDepena0Mask  = 0x80000000
)

func (r *RegisterDiepctl0Type) GetDepena0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl0FieldDepena0Mask) != 0
}

func (r *RegisterDiepctl0Type) SetDepena0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl0FieldDepena0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl0FieldDepena0Mask)
	}
}

type RegisterDiepint0Type uint32

func (r *RegisterDiepint0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint0FieldDxfercompl0Shift = 0
	RegisterDiepint0FieldDxfercompl0Mask  = 0x1
)

func (r *RegisterDiepint0Type) GetDxfercompl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDxfercompl0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDxfercompl0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDxfercompl0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDxfercompl0Mask)
	}
}

const (
	RegisterDiepint0FieldDepdisbld0Shift = 1
	RegisterDiepint0FieldDepdisbld0Mask  = 0x2
)

func (r *RegisterDiepint0Type) GetDepdisbld0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDepdisbld0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDepdisbld0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDepdisbld0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDepdisbld0Mask)
	}
}

const (
	RegisterDiepint0FieldDahberr0Shift = 2
	RegisterDiepint0FieldDahberr0Mask  = 0x4
)

func (r *RegisterDiepint0Type) GetDahberr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDahberr0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDahberr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDahberr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDahberr0Mask)
	}
}

const (
	RegisterDiepint0FieldDtimeout0Shift = 3
	RegisterDiepint0FieldDtimeout0Mask  = 0x8
)

func (r *RegisterDiepint0Type) GetDtimeout0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDtimeout0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDtimeout0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDtimeout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDtimeout0Mask)
	}
}

const (
	RegisterDiepint0FieldDintkntxfemp0Shift = 4
	RegisterDiepint0FieldDintkntxfemp0Mask  = 0x10
)

func (r *RegisterDiepint0Type) GetDintkntxfemp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDintkntxfemp0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDintkntxfemp0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDintkntxfemp0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDintkntxfemp0Mask)
	}
}

const (
	RegisterDiepint0FieldDintknepmis0Shift = 5
	RegisterDiepint0FieldDintknepmis0Mask  = 0x20
)

func (r *RegisterDiepint0Type) GetDintknepmis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDintknepmis0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDintknepmis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDintknepmis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDintknepmis0Mask)
	}
}

const (
	RegisterDiepint0FieldDinepnakeff0Shift = 6
	RegisterDiepint0FieldDinepnakeff0Mask  = 0x40
)

func (r *RegisterDiepint0Type) GetDinepnakeff0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDinepnakeff0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDinepnakeff0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDinepnakeff0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDinepnakeff0Mask)
	}
}

const (
	RegisterDiepint0FieldDtxfemp0Shift = 7
	RegisterDiepint0FieldDtxfemp0Mask  = 0x80
)

func (r *RegisterDiepint0Type) GetDtxfemp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDtxfemp0Mask) != 0
}

const (
	RegisterDiepint0FieldDtxfifoundrn0Shift = 8
	RegisterDiepint0FieldDtxfifoundrn0Mask  = 0x100
)

func (r *RegisterDiepint0Type) GetDtxfifoundrn0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDtxfifoundrn0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDtxfifoundrn0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDtxfifoundrn0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDtxfifoundrn0Mask)
	}
}

const (
	RegisterDiepint0FieldDbnaintr0Shift = 9
	RegisterDiepint0FieldDbnaintr0Mask  = 0x200
)

func (r *RegisterDiepint0Type) GetDbnaintr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDbnaintr0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDbnaintr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDbnaintr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDbnaintr0Mask)
	}
}

const (
	RegisterDiepint0FieldDpktdrpsts0Shift = 11
	RegisterDiepint0FieldDpktdrpsts0Mask  = 0x800
)

func (r *RegisterDiepint0Type) GetDpktdrpsts0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDpktdrpsts0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDpktdrpsts0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDpktdrpsts0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDpktdrpsts0Mask)
	}
}

const (
	RegisterDiepint0FieldDbbleerr0Shift = 12
	RegisterDiepint0FieldDbbleerr0Mask  = 0x1000
)

func (r *RegisterDiepint0Type) GetDbbleerr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDbbleerr0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDbbleerr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDbbleerr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDbbleerr0Mask)
	}
}

const (
	RegisterDiepint0FieldDnakintrpt0Shift = 13
	RegisterDiepint0FieldDnakintrpt0Mask  = 0x2000
)

func (r *RegisterDiepint0Type) GetDnakintrpt0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDnakintrpt0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDnakintrpt0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDnakintrpt0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDnakintrpt0Mask)
	}
}

const (
	RegisterDiepint0FieldDnyetintrpt0Shift = 14
	RegisterDiepint0FieldDnyetintrpt0Mask  = 0x4000
)

func (r *RegisterDiepint0Type) GetDnyetintrpt0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint0FieldDnyetintrpt0Mask) != 0
}

func (r *RegisterDiepint0Type) SetDnyetintrpt0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint0FieldDnyetintrpt0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint0FieldDnyetintrpt0Mask)
	}
}

type RegisterDieptsiz0Type uint32

func (r *RegisterDieptsiz0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz0FieldDxfersize0Shift = 0
	RegisterDieptsiz0FieldDxfersize0Mask  = 0x7f
)

func (r *RegisterDieptsiz0Type) GetDxfersize0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz0FieldDxfersize0Mask) >> RegisterDieptsiz0FieldDxfersize0Shift)
}

func (r *RegisterDieptsiz0Type) SetDxfersize0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz0FieldDxfersize0Mask)|(uint32(value)<<RegisterDieptsiz0FieldDxfersize0Shift))
}

const (
	RegisterDieptsiz0FieldDpktcnt0Shift = 19
	RegisterDieptsiz0FieldDpktcnt0Mask  = 0x180000
)

func (r *RegisterDieptsiz0Type) GetDpktcnt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz0FieldDpktcnt0Mask) >> RegisterDieptsiz0FieldDpktcnt0Shift)
}

func (r *RegisterDieptsiz0Type) SetDpktcnt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz0FieldDpktcnt0Mask)|(uint32(value)<<RegisterDieptsiz0FieldDpktcnt0Shift))
}

type RegisterDiepdma0Type uint32

func (r *RegisterDiepdma0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma0FieldDdmaaddr0Shift = 0
	RegisterDiepdma0FieldDdmaaddr0Mask  = 0xffffffff
)

func (r *RegisterDiepdma0Type) GetDdmaaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma0FieldDdmaaddr0Mask) >> RegisterDiepdma0FieldDdmaaddr0Shift)
}

func (r *RegisterDiepdma0Type) SetDdmaaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma0FieldDdmaaddr0Mask)|(uint32(value)<<RegisterDiepdma0FieldDdmaaddr0Shift))
}

type RegisterDtxfsts0Type uint32

func (r *RegisterDtxfsts0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts0FieldDineptxfspcavail0Shift = 0
	RegisterDtxfsts0FieldDineptxfspcavail0Mask  = 0xffff
)

func (r *RegisterDtxfsts0Type) GetDineptxfspcavail0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts0FieldDineptxfspcavail0Mask) >> RegisterDtxfsts0FieldDineptxfspcavail0Shift)
}

type RegisterDiepdmab0Type uint32

func (r *RegisterDiepdmab0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab0FieldDdmabufferaddr0Shift = 0
	RegisterDiepdmab0FieldDdmabufferaddr0Mask  = 0xffffffff
)

func (r *RegisterDiepdmab0Type) GetDdmabufferaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab0FieldDdmabufferaddr0Mask) >> RegisterDiepdmab0FieldDdmabufferaddr0Shift)
}

type RegisterDiepctl1Type uint32

func (r *RegisterDiepctl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl1FieldDmps1Shift = 0
	RegisterDiepctl1FieldDmps1Mask  = 0x3
)

func (r *RegisterDiepctl1Type) GetDmps1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDmps1Mask) >> RegisterDiepctl1FieldDmps1Shift)
}

func (r *RegisterDiepctl1Type) SetDmps1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDmps1Mask)|(uint32(value)<<RegisterDiepctl1FieldDmps1Shift))
}

const (
	RegisterDiepctl1FieldDusbactep1Shift = 15
	RegisterDiepctl1FieldDusbactep1Mask  = 0x8000
)

func (r *RegisterDiepctl1Type) GetDusbactep1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDusbactep1Mask) != 0
}

const (
	RegisterDiepctl1FieldDnaksts1Shift = 17
	RegisterDiepctl1FieldDnaksts1Mask  = 0x20000
)

func (r *RegisterDiepctl1Type) GetDnaksts1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDnaksts1Mask) != 0
}

const (
	RegisterDiepctl1FieldDeptype1Shift = 18
	RegisterDiepctl1FieldDeptype1Mask  = 0xc0000
)

func (r *RegisterDiepctl1Type) GetDeptype1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDeptype1Mask) >> RegisterDiepctl1FieldDeptype1Shift)
}

const (
	RegisterDiepctl1FieldDstall1Shift = 21
	RegisterDiepctl1FieldDstall1Mask  = 0x200000
)

func (r *RegisterDiepctl1Type) GetDstall1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDstall1Mask) != 0
}

func (r *RegisterDiepctl1Type) SetDstall1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDstall1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDstall1Mask)
	}
}

const (
	RegisterDiepctl1FieldDtxfnum1Shift = 22
	RegisterDiepctl1FieldDtxfnum1Mask  = 0x3c00000
)

func (r *RegisterDiepctl1Type) GetDtxfnum1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDtxfnum1Mask) >> RegisterDiepctl1FieldDtxfnum1Shift)
}

func (r *RegisterDiepctl1Type) SetDtxfnum1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDtxfnum1Mask)|(uint32(value)<<RegisterDiepctl1FieldDtxfnum1Shift))
}

const (
	RegisterDiepctl1FieldDcnak1Shift = 26
	RegisterDiepctl1FieldDcnak1Mask  = 0x4000000
)

func (r *RegisterDiepctl1Type) SetDcnak1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDcnak1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDcnak1Mask)
	}
}

const (
	RegisterDiepctl1FieldDisnak1Shift = 27
	RegisterDiepctl1FieldDisnak1Mask  = 0x8000000
)

func (r *RegisterDiepctl1Type) SetDisnak1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDisnak1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDisnak1Mask)
	}
}

const (
	RegisterDiepctl1FieldDisetd0pid1Shift = 28
	RegisterDiepctl1FieldDisetd0pid1Mask  = 0x10000000
)

func (r *RegisterDiepctl1Type) SetDisetd0pid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDisetd0pid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDisetd0pid1Mask)
	}
}

const (
	RegisterDiepctl1FieldDisetd1pid1Shift = 29
	RegisterDiepctl1FieldDisetd1pid1Mask  = 0x20000000
)

func (r *RegisterDiepctl1Type) SetDisetd1pid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDisetd1pid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDisetd1pid1Mask)
	}
}

const (
	RegisterDiepctl1FieldDepdis1Shift = 30
	RegisterDiepctl1FieldDepdis1Mask  = 0x40000000
)

func (r *RegisterDiepctl1Type) GetDepdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDepdis1Mask) != 0
}

func (r *RegisterDiepctl1Type) SetDepdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDepdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDepdis1Mask)
	}
}

const (
	RegisterDiepctl1FieldDepena1Shift = 31
	RegisterDiepctl1FieldDepena1Mask  = 0x80000000
)

func (r *RegisterDiepctl1Type) GetDepena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl1FieldDepena1Mask) != 0
}

func (r *RegisterDiepctl1Type) SetDepena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl1FieldDepena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl1FieldDepena1Mask)
	}
}

type RegisterDiepint1Type uint32

func (r *RegisterDiepint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint1FieldDxfercompl1Shift = 0
	RegisterDiepint1FieldDxfercompl1Mask  = 0x1
)

func (r *RegisterDiepint1Type) GetDxfercompl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDxfercompl1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDxfercompl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDxfercompl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDxfercompl1Mask)
	}
}

const (
	RegisterDiepint1FieldDepdisbld1Shift = 1
	RegisterDiepint1FieldDepdisbld1Mask  = 0x2
)

func (r *RegisterDiepint1Type) GetDepdisbld1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDepdisbld1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDepdisbld1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDepdisbld1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDepdisbld1Mask)
	}
}

const (
	RegisterDiepint1FieldDahberr1Shift = 2
	RegisterDiepint1FieldDahberr1Mask  = 0x4
)

func (r *RegisterDiepint1Type) GetDahberr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDahberr1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDahberr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDahberr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDahberr1Mask)
	}
}

const (
	RegisterDiepint1FieldDtimeout1Shift = 3
	RegisterDiepint1FieldDtimeout1Mask  = 0x8
)

func (r *RegisterDiepint1Type) GetDtimeout1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDtimeout1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDtimeout1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDtimeout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDtimeout1Mask)
	}
}

const (
	RegisterDiepint1FieldDintkntxfemp1Shift = 4
	RegisterDiepint1FieldDintkntxfemp1Mask  = 0x10
)

func (r *RegisterDiepint1Type) GetDintkntxfemp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDintkntxfemp1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDintkntxfemp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDintkntxfemp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDintkntxfemp1Mask)
	}
}

const (
	RegisterDiepint1FieldDintknepmis1Shift = 5
	RegisterDiepint1FieldDintknepmis1Mask  = 0x20
)

func (r *RegisterDiepint1Type) GetDintknepmis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDintknepmis1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDintknepmis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDintknepmis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDintknepmis1Mask)
	}
}

const (
	RegisterDiepint1FieldDinepnakeff1Shift = 6
	RegisterDiepint1FieldDinepnakeff1Mask  = 0x40
)

func (r *RegisterDiepint1Type) GetDinepnakeff1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDinepnakeff1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDinepnakeff1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDinepnakeff1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDinepnakeff1Mask)
	}
}

const (
	RegisterDiepint1FieldDtxfemp1Shift = 7
	RegisterDiepint1FieldDtxfemp1Mask  = 0x80
)

func (r *RegisterDiepint1Type) GetDtxfemp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDtxfemp1Mask) != 0
}

const (
	RegisterDiepint1FieldDtxfifoundrn1Shift = 8
	RegisterDiepint1FieldDtxfifoundrn1Mask  = 0x100
)

func (r *RegisterDiepint1Type) GetDtxfifoundrn1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDtxfifoundrn1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDtxfifoundrn1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDtxfifoundrn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDtxfifoundrn1Mask)
	}
}

const (
	RegisterDiepint1FieldDbnaintr1Shift = 9
	RegisterDiepint1FieldDbnaintr1Mask  = 0x200
)

func (r *RegisterDiepint1Type) GetDbnaintr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDbnaintr1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDbnaintr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDbnaintr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDbnaintr1Mask)
	}
}

const (
	RegisterDiepint1FieldDpktdrpsts1Shift = 11
	RegisterDiepint1FieldDpktdrpsts1Mask  = 0x800
)

func (r *RegisterDiepint1Type) GetDpktdrpsts1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDpktdrpsts1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDpktdrpsts1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDpktdrpsts1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDpktdrpsts1Mask)
	}
}

const (
	RegisterDiepint1FieldDbbleerr1Shift = 12
	RegisterDiepint1FieldDbbleerr1Mask  = 0x1000
)

func (r *RegisterDiepint1Type) GetDbbleerr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDbbleerr1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDbbleerr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDbbleerr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDbbleerr1Mask)
	}
}

const (
	RegisterDiepint1FieldDnakintrpt1Shift = 13
	RegisterDiepint1FieldDnakintrpt1Mask  = 0x2000
)

func (r *RegisterDiepint1Type) GetDnakintrpt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDnakintrpt1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDnakintrpt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDnakintrpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDnakintrpt1Mask)
	}
}

const (
	RegisterDiepint1FieldDnyetintrpt1Shift = 14
	RegisterDiepint1FieldDnyetintrpt1Mask  = 0x4000
)

func (r *RegisterDiepint1Type) GetDnyetintrpt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint1FieldDnyetintrpt1Mask) != 0
}

func (r *RegisterDiepint1Type) SetDnyetintrpt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint1FieldDnyetintrpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint1FieldDnyetintrpt1Mask)
	}
}

type RegisterDieptsiz1Type uint32

func (r *RegisterDieptsiz1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz1FieldDxfersize1Shift = 0
	RegisterDieptsiz1FieldDxfersize1Mask  = 0x7f
)

func (r *RegisterDieptsiz1Type) GetDxfersize1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz1FieldDxfersize1Mask) >> RegisterDieptsiz1FieldDxfersize1Shift)
}

func (r *RegisterDieptsiz1Type) SetDxfersize1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz1FieldDxfersize1Mask)|(uint32(value)<<RegisterDieptsiz1FieldDxfersize1Shift))
}

const (
	RegisterDieptsiz1FieldDpktcnt1Shift = 19
	RegisterDieptsiz1FieldDpktcnt1Mask  = 0x180000
)

func (r *RegisterDieptsiz1Type) GetDpktcnt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz1FieldDpktcnt1Mask) >> RegisterDieptsiz1FieldDpktcnt1Shift)
}

func (r *RegisterDieptsiz1Type) SetDpktcnt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz1FieldDpktcnt1Mask)|(uint32(value)<<RegisterDieptsiz1FieldDpktcnt1Shift))
}

type RegisterDiepdma1Type uint32

func (r *RegisterDiepdma1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma1FieldDdmaaddr1Shift = 0
	RegisterDiepdma1FieldDdmaaddr1Mask  = 0xffffffff
)

func (r *RegisterDiepdma1Type) GetDdmaaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma1FieldDdmaaddr1Mask) >> RegisterDiepdma1FieldDdmaaddr1Shift)
}

func (r *RegisterDiepdma1Type) SetDdmaaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma1FieldDdmaaddr1Mask)|(uint32(value)<<RegisterDiepdma1FieldDdmaaddr1Shift))
}

type RegisterDtxfsts1Type uint32

func (r *RegisterDtxfsts1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts1FieldDineptxfspcavail1Shift = 0
	RegisterDtxfsts1FieldDineptxfspcavail1Mask  = 0xffff
)

func (r *RegisterDtxfsts1Type) GetDineptxfspcavail1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts1FieldDineptxfspcavail1Mask) >> RegisterDtxfsts1FieldDineptxfspcavail1Shift)
}

type RegisterDiepdmab1Type uint32

func (r *RegisterDiepdmab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab1FieldDdmabufferaddr1Shift = 0
	RegisterDiepdmab1FieldDdmabufferaddr1Mask  = 0xffffffff
)

func (r *RegisterDiepdmab1Type) GetDdmabufferaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab1FieldDdmabufferaddr1Mask) >> RegisterDiepdmab1FieldDdmabufferaddr1Shift)
}

type RegisterDiepctl2Type uint32

func (r *RegisterDiepctl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl2FieldDmps2Shift = 0
	RegisterDiepctl2FieldDmps2Mask  = 0x3
)

func (r *RegisterDiepctl2Type) GetDmps2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDmps2Mask) >> RegisterDiepctl2FieldDmps2Shift)
}

func (r *RegisterDiepctl2Type) SetDmps2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDmps2Mask)|(uint32(value)<<RegisterDiepctl2FieldDmps2Shift))
}

const (
	RegisterDiepctl2FieldDusbactep2Shift = 15
	RegisterDiepctl2FieldDusbactep2Mask  = 0x8000
)

func (r *RegisterDiepctl2Type) GetDusbactep2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDusbactep2Mask) != 0
}

const (
	RegisterDiepctl2FieldDnaksts2Shift = 17
	RegisterDiepctl2FieldDnaksts2Mask  = 0x20000
)

func (r *RegisterDiepctl2Type) GetDnaksts2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDnaksts2Mask) != 0
}

const (
	RegisterDiepctl2FieldDeptype2Shift = 18
	RegisterDiepctl2FieldDeptype2Mask  = 0xc0000
)

func (r *RegisterDiepctl2Type) GetDeptype2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDeptype2Mask) >> RegisterDiepctl2FieldDeptype2Shift)
}

const (
	RegisterDiepctl2FieldDstall2Shift = 21
	RegisterDiepctl2FieldDstall2Mask  = 0x200000
)

func (r *RegisterDiepctl2Type) GetDstall2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDstall2Mask) != 0
}

func (r *RegisterDiepctl2Type) SetDstall2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDstall2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDstall2Mask)
	}
}

const (
	RegisterDiepctl2FieldDtxfnum2Shift = 22
	RegisterDiepctl2FieldDtxfnum2Mask  = 0x3c00000
)

func (r *RegisterDiepctl2Type) GetDtxfnum2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDtxfnum2Mask) >> RegisterDiepctl2FieldDtxfnum2Shift)
}

func (r *RegisterDiepctl2Type) SetDtxfnum2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDtxfnum2Mask)|(uint32(value)<<RegisterDiepctl2FieldDtxfnum2Shift))
}

const (
	RegisterDiepctl2FieldDcnak2Shift = 26
	RegisterDiepctl2FieldDcnak2Mask  = 0x4000000
)

func (r *RegisterDiepctl2Type) SetDcnak2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDcnak2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDcnak2Mask)
	}
}

const (
	RegisterDiepctl2FieldDisnak2Shift = 27
	RegisterDiepctl2FieldDisnak2Mask  = 0x8000000
)

func (r *RegisterDiepctl2Type) SetDisnak2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDisnak2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDisnak2Mask)
	}
}

const (
	RegisterDiepctl2FieldDisetd0pid2Shift = 28
	RegisterDiepctl2FieldDisetd0pid2Mask  = 0x10000000
)

func (r *RegisterDiepctl2Type) SetDisetd0pid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDisetd0pid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDisetd0pid2Mask)
	}
}

const (
	RegisterDiepctl2FieldDisetd1pid2Shift = 29
	RegisterDiepctl2FieldDisetd1pid2Mask  = 0x20000000
)

func (r *RegisterDiepctl2Type) SetDisetd1pid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDisetd1pid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDisetd1pid2Mask)
	}
}

const (
	RegisterDiepctl2FieldDepdis2Shift = 30
	RegisterDiepctl2FieldDepdis2Mask  = 0x40000000
)

func (r *RegisterDiepctl2Type) GetDepdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDepdis2Mask) != 0
}

func (r *RegisterDiepctl2Type) SetDepdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDepdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDepdis2Mask)
	}
}

const (
	RegisterDiepctl2FieldDepena2Shift = 31
	RegisterDiepctl2FieldDepena2Mask  = 0x80000000
)

func (r *RegisterDiepctl2Type) GetDepena2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl2FieldDepena2Mask) != 0
}

func (r *RegisterDiepctl2Type) SetDepena2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl2FieldDepena2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl2FieldDepena2Mask)
	}
}

type RegisterDiepint2Type uint32

func (r *RegisterDiepint2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint2FieldDxfercompl2Shift = 0
	RegisterDiepint2FieldDxfercompl2Mask  = 0x1
)

func (r *RegisterDiepint2Type) GetDxfercompl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDxfercompl2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDxfercompl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDxfercompl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDxfercompl2Mask)
	}
}

const (
	RegisterDiepint2FieldDepdisbld2Shift = 1
	RegisterDiepint2FieldDepdisbld2Mask  = 0x2
)

func (r *RegisterDiepint2Type) GetDepdisbld2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDepdisbld2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDepdisbld2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDepdisbld2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDepdisbld2Mask)
	}
}

const (
	RegisterDiepint2FieldDahberr2Shift = 2
	RegisterDiepint2FieldDahberr2Mask  = 0x4
)

func (r *RegisterDiepint2Type) GetDahberr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDahberr2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDahberr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDahberr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDahberr2Mask)
	}
}

const (
	RegisterDiepint2FieldDtimeout2Shift = 3
	RegisterDiepint2FieldDtimeout2Mask  = 0x8
)

func (r *RegisterDiepint2Type) GetDtimeout2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDtimeout2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDtimeout2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDtimeout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDtimeout2Mask)
	}
}

const (
	RegisterDiepint2FieldDintkntxfemp2Shift = 4
	RegisterDiepint2FieldDintkntxfemp2Mask  = 0x10
)

func (r *RegisterDiepint2Type) GetDintkntxfemp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDintkntxfemp2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDintkntxfemp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDintkntxfemp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDintkntxfemp2Mask)
	}
}

const (
	RegisterDiepint2FieldDintknepmis2Shift = 5
	RegisterDiepint2FieldDintknepmis2Mask  = 0x20
)

func (r *RegisterDiepint2Type) GetDintknepmis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDintknepmis2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDintknepmis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDintknepmis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDintknepmis2Mask)
	}
}

const (
	RegisterDiepint2FieldDinepnakeff2Shift = 6
	RegisterDiepint2FieldDinepnakeff2Mask  = 0x40
)

func (r *RegisterDiepint2Type) GetDinepnakeff2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDinepnakeff2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDinepnakeff2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDinepnakeff2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDinepnakeff2Mask)
	}
}

const (
	RegisterDiepint2FieldDtxfemp2Shift = 7
	RegisterDiepint2FieldDtxfemp2Mask  = 0x80
)

func (r *RegisterDiepint2Type) GetDtxfemp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDtxfemp2Mask) != 0
}

const (
	RegisterDiepint2FieldDtxfifoundrn2Shift = 8
	RegisterDiepint2FieldDtxfifoundrn2Mask  = 0x100
)

func (r *RegisterDiepint2Type) GetDtxfifoundrn2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDtxfifoundrn2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDtxfifoundrn2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDtxfifoundrn2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDtxfifoundrn2Mask)
	}
}

const (
	RegisterDiepint2FieldDbnaintr2Shift = 9
	RegisterDiepint2FieldDbnaintr2Mask  = 0x200
)

func (r *RegisterDiepint2Type) GetDbnaintr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDbnaintr2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDbnaintr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDbnaintr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDbnaintr2Mask)
	}
}

const (
	RegisterDiepint2FieldDpktdrpsts2Shift = 11
	RegisterDiepint2FieldDpktdrpsts2Mask  = 0x800
)

func (r *RegisterDiepint2Type) GetDpktdrpsts2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDpktdrpsts2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDpktdrpsts2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDpktdrpsts2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDpktdrpsts2Mask)
	}
}

const (
	RegisterDiepint2FieldDbbleerr2Shift = 12
	RegisterDiepint2FieldDbbleerr2Mask  = 0x1000
)

func (r *RegisterDiepint2Type) GetDbbleerr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDbbleerr2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDbbleerr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDbbleerr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDbbleerr2Mask)
	}
}

const (
	RegisterDiepint2FieldDnakintrpt2Shift = 13
	RegisterDiepint2FieldDnakintrpt2Mask  = 0x2000
)

func (r *RegisterDiepint2Type) GetDnakintrpt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDnakintrpt2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDnakintrpt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDnakintrpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDnakintrpt2Mask)
	}
}

const (
	RegisterDiepint2FieldDnyetintrpt2Shift = 14
	RegisterDiepint2FieldDnyetintrpt2Mask  = 0x4000
)

func (r *RegisterDiepint2Type) GetDnyetintrpt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint2FieldDnyetintrpt2Mask) != 0
}

func (r *RegisterDiepint2Type) SetDnyetintrpt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint2FieldDnyetintrpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint2FieldDnyetintrpt2Mask)
	}
}

type RegisterDieptsiz2Type uint32

func (r *RegisterDieptsiz2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz2FieldDxfersize2Shift = 0
	RegisterDieptsiz2FieldDxfersize2Mask  = 0x7f
)

func (r *RegisterDieptsiz2Type) GetDxfersize2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz2FieldDxfersize2Mask) >> RegisterDieptsiz2FieldDxfersize2Shift)
}

func (r *RegisterDieptsiz2Type) SetDxfersize2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz2FieldDxfersize2Mask)|(uint32(value)<<RegisterDieptsiz2FieldDxfersize2Shift))
}

const (
	RegisterDieptsiz2FieldDpktcnt2Shift = 19
	RegisterDieptsiz2FieldDpktcnt2Mask  = 0x180000
)

func (r *RegisterDieptsiz2Type) GetDpktcnt2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz2FieldDpktcnt2Mask) >> RegisterDieptsiz2FieldDpktcnt2Shift)
}

func (r *RegisterDieptsiz2Type) SetDpktcnt2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz2FieldDpktcnt2Mask)|(uint32(value)<<RegisterDieptsiz2FieldDpktcnt2Shift))
}

type RegisterDiepdma2Type uint32

func (r *RegisterDiepdma2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma2FieldDdmaaddr2Shift = 0
	RegisterDiepdma2FieldDdmaaddr2Mask  = 0xffffffff
)

func (r *RegisterDiepdma2Type) GetDdmaaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma2FieldDdmaaddr2Mask) >> RegisterDiepdma2FieldDdmaaddr2Shift)
}

func (r *RegisterDiepdma2Type) SetDdmaaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma2FieldDdmaaddr2Mask)|(uint32(value)<<RegisterDiepdma2FieldDdmaaddr2Shift))
}

type RegisterDtxfsts2Type uint32

func (r *RegisterDtxfsts2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts2FieldDineptxfspcavail2Shift = 0
	RegisterDtxfsts2FieldDineptxfspcavail2Mask  = 0xffff
)

func (r *RegisterDtxfsts2Type) GetDineptxfspcavail2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts2FieldDineptxfspcavail2Mask) >> RegisterDtxfsts2FieldDineptxfspcavail2Shift)
}

type RegisterDiepdmab2Type uint32

func (r *RegisterDiepdmab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab2FieldDdmabufferaddr2Shift = 0
	RegisterDiepdmab2FieldDdmabufferaddr2Mask  = 0xffffffff
)

func (r *RegisterDiepdmab2Type) GetDdmabufferaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab2FieldDdmabufferaddr2Mask) >> RegisterDiepdmab2FieldDdmabufferaddr2Shift)
}

type RegisterDiepctl3Type uint32

func (r *RegisterDiepctl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl3FieldDimps3Shift = 0
	RegisterDiepctl3FieldDimps3Mask  = 0x3
)

func (r *RegisterDiepctl3Type) GetDimps3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDimps3Mask) >> RegisterDiepctl3FieldDimps3Shift)
}

func (r *RegisterDiepctl3Type) SetDimps3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDimps3Mask)|(uint32(value)<<RegisterDiepctl3FieldDimps3Shift))
}

const (
	RegisterDiepctl3FieldDiusbactep3Shift = 15
	RegisterDiepctl3FieldDiusbactep3Mask  = 0x8000
)

func (r *RegisterDiepctl3Type) GetDiusbactep3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDiusbactep3Mask) != 0
}

const (
	RegisterDiepctl3FieldDinaksts3Shift = 17
	RegisterDiepctl3FieldDinaksts3Mask  = 0x20000
)

func (r *RegisterDiepctl3Type) GetDinaksts3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDinaksts3Mask) != 0
}

const (
	RegisterDiepctl3FieldDieptype3Shift = 18
	RegisterDiepctl3FieldDieptype3Mask  = 0xc0000
)

func (r *RegisterDiepctl3Type) GetDieptype3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDieptype3Mask) >> RegisterDiepctl3FieldDieptype3Shift)
}

const (
	RegisterDiepctl3FieldDistall3Shift = 21
	RegisterDiepctl3FieldDistall3Mask  = 0x200000
)

func (r *RegisterDiepctl3Type) GetDistall3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDistall3Mask) != 0
}

func (r *RegisterDiepctl3Type) SetDistall3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDistall3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDistall3Mask)
	}
}

const (
	RegisterDiepctl3FieldDitxfnum3Shift = 22
	RegisterDiepctl3FieldDitxfnum3Mask  = 0x3c00000
)

func (r *RegisterDiepctl3Type) GetDitxfnum3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDitxfnum3Mask) >> RegisterDiepctl3FieldDitxfnum3Shift)
}

func (r *RegisterDiepctl3Type) SetDitxfnum3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDitxfnum3Mask)|(uint32(value)<<RegisterDiepctl3FieldDitxfnum3Shift))
}

const (
	RegisterDiepctl3FieldDicnak3Shift = 26
	RegisterDiepctl3FieldDicnak3Mask  = 0x4000000
)

func (r *RegisterDiepctl3Type) SetDicnak3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDicnak3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDicnak3Mask)
	}
}

const (
	RegisterDiepctl3FieldDisnak3Shift = 27
	RegisterDiepctl3FieldDisnak3Mask  = 0x8000000
)

func (r *RegisterDiepctl3Type) SetDisnak3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDisnak3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDisnak3Mask)
	}
}

const (
	RegisterDiepctl3FieldDisetd0pid3Shift = 28
	RegisterDiepctl3FieldDisetd0pid3Mask  = 0x10000000
)

func (r *RegisterDiepctl3Type) SetDisetd0pid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDisetd0pid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDisetd0pid3Mask)
	}
}

const (
	RegisterDiepctl3FieldDisetd1pid3Shift = 29
	RegisterDiepctl3FieldDisetd1pid3Mask  = 0x20000000
)

func (r *RegisterDiepctl3Type) SetDisetd1pid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDisetd1pid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDisetd1pid3Mask)
	}
}

const (
	RegisterDiepctl3FieldDiepdis3Shift = 30
	RegisterDiepctl3FieldDiepdis3Mask  = 0x40000000
)

func (r *RegisterDiepctl3Type) GetDiepdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDiepdis3Mask) != 0
}

func (r *RegisterDiepctl3Type) SetDiepdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDiepdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDiepdis3Mask)
	}
}

const (
	RegisterDiepctl3FieldDiepena3Shift = 31
	RegisterDiepctl3FieldDiepena3Mask  = 0x80000000
)

func (r *RegisterDiepctl3Type) GetDiepena3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl3FieldDiepena3Mask) != 0
}

func (r *RegisterDiepctl3Type) SetDiepena3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl3FieldDiepena3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl3FieldDiepena3Mask)
	}
}

type RegisterDiepint3Type uint32

func (r *RegisterDiepint3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint3FieldDxfercompl3Shift = 0
	RegisterDiepint3FieldDxfercompl3Mask  = 0x1
)

func (r *RegisterDiepint3Type) GetDxfercompl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDxfercompl3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDxfercompl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDxfercompl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDxfercompl3Mask)
	}
}

const (
	RegisterDiepint3FieldDepdisbld3Shift = 1
	RegisterDiepint3FieldDepdisbld3Mask  = 0x2
)

func (r *RegisterDiepint3Type) GetDepdisbld3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDepdisbld3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDepdisbld3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDepdisbld3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDepdisbld3Mask)
	}
}

const (
	RegisterDiepint3FieldDahberr3Shift = 2
	RegisterDiepint3FieldDahberr3Mask  = 0x4
)

func (r *RegisterDiepint3Type) GetDahberr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDahberr3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDahberr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDahberr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDahberr3Mask)
	}
}

const (
	RegisterDiepint3FieldDtimeout3Shift = 3
	RegisterDiepint3FieldDtimeout3Mask  = 0x8
)

func (r *RegisterDiepint3Type) GetDtimeout3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDtimeout3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDtimeout3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDtimeout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDtimeout3Mask)
	}
}

const (
	RegisterDiepint3FieldDintkntxfemp3Shift = 4
	RegisterDiepint3FieldDintkntxfemp3Mask  = 0x10
)

func (r *RegisterDiepint3Type) GetDintkntxfemp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDintkntxfemp3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDintkntxfemp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDintkntxfemp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDintkntxfemp3Mask)
	}
}

const (
	RegisterDiepint3FieldDintknepmis3Shift = 5
	RegisterDiepint3FieldDintknepmis3Mask  = 0x20
)

func (r *RegisterDiepint3Type) GetDintknepmis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDintknepmis3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDintknepmis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDintknepmis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDintknepmis3Mask)
	}
}

const (
	RegisterDiepint3FieldDinepnakeff3Shift = 6
	RegisterDiepint3FieldDinepnakeff3Mask  = 0x40
)

func (r *RegisterDiepint3Type) GetDinepnakeff3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDinepnakeff3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDinepnakeff3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDinepnakeff3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDinepnakeff3Mask)
	}
}

const (
	RegisterDiepint3FieldDtxfemp3Shift = 7
	RegisterDiepint3FieldDtxfemp3Mask  = 0x80
)

func (r *RegisterDiepint3Type) GetDtxfemp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDtxfemp3Mask) != 0
}

const (
	RegisterDiepint3FieldDtxfifoundrn3Shift = 8
	RegisterDiepint3FieldDtxfifoundrn3Mask  = 0x100
)

func (r *RegisterDiepint3Type) GetDtxfifoundrn3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDtxfifoundrn3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDtxfifoundrn3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDtxfifoundrn3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDtxfifoundrn3Mask)
	}
}

const (
	RegisterDiepint3FieldDbnaintr3Shift = 9
	RegisterDiepint3FieldDbnaintr3Mask  = 0x200
)

func (r *RegisterDiepint3Type) GetDbnaintr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDbnaintr3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDbnaintr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDbnaintr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDbnaintr3Mask)
	}
}

const (
	RegisterDiepint3FieldDpktdrpsts3Shift = 11
	RegisterDiepint3FieldDpktdrpsts3Mask  = 0x800
)

func (r *RegisterDiepint3Type) GetDpktdrpsts3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDpktdrpsts3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDpktdrpsts3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDpktdrpsts3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDpktdrpsts3Mask)
	}
}

const (
	RegisterDiepint3FieldDbbleerr3Shift = 12
	RegisterDiepint3FieldDbbleerr3Mask  = 0x1000
)

func (r *RegisterDiepint3Type) GetDbbleerr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDbbleerr3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDbbleerr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDbbleerr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDbbleerr3Mask)
	}
}

const (
	RegisterDiepint3FieldDnakintrpt3Shift = 13
	RegisterDiepint3FieldDnakintrpt3Mask  = 0x2000
)

func (r *RegisterDiepint3Type) GetDnakintrpt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDnakintrpt3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDnakintrpt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDnakintrpt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDnakintrpt3Mask)
	}
}

const (
	RegisterDiepint3FieldDnyetintrpt3Shift = 14
	RegisterDiepint3FieldDnyetintrpt3Mask  = 0x4000
)

func (r *RegisterDiepint3Type) GetDnyetintrpt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint3FieldDnyetintrpt3Mask) != 0
}

func (r *RegisterDiepint3Type) SetDnyetintrpt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint3FieldDnyetintrpt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint3FieldDnyetintrpt3Mask)
	}
}

type RegisterDieptsiz3Type uint32

func (r *RegisterDieptsiz3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz3FieldDxfersize3Shift = 0
	RegisterDieptsiz3FieldDxfersize3Mask  = 0x7f
)

func (r *RegisterDieptsiz3Type) GetDxfersize3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz3FieldDxfersize3Mask) >> RegisterDieptsiz3FieldDxfersize3Shift)
}

func (r *RegisterDieptsiz3Type) SetDxfersize3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz3FieldDxfersize3Mask)|(uint32(value)<<RegisterDieptsiz3FieldDxfersize3Shift))
}

const (
	RegisterDieptsiz3FieldDpktcnt3Shift = 19
	RegisterDieptsiz3FieldDpktcnt3Mask  = 0x180000
)

func (r *RegisterDieptsiz3Type) GetDpktcnt3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz3FieldDpktcnt3Mask) >> RegisterDieptsiz3FieldDpktcnt3Shift)
}

func (r *RegisterDieptsiz3Type) SetDpktcnt3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz3FieldDpktcnt3Mask)|(uint32(value)<<RegisterDieptsiz3FieldDpktcnt3Shift))
}

type RegisterDiepdma3Type uint32

func (r *RegisterDiepdma3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma3FieldDdmaaddr3Shift = 0
	RegisterDiepdma3FieldDdmaaddr3Mask  = 0xffffffff
)

func (r *RegisterDiepdma3Type) GetDdmaaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma3FieldDdmaaddr3Mask) >> RegisterDiepdma3FieldDdmaaddr3Shift)
}

func (r *RegisterDiepdma3Type) SetDdmaaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma3FieldDdmaaddr3Mask)|(uint32(value)<<RegisterDiepdma3FieldDdmaaddr3Shift))
}

type RegisterDtxfsts3Type uint32

func (r *RegisterDtxfsts3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts3FieldDineptxfspcavail3Shift = 0
	RegisterDtxfsts3FieldDineptxfspcavail3Mask  = 0xffff
)

func (r *RegisterDtxfsts3Type) GetDineptxfspcavail3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts3FieldDineptxfspcavail3Mask) >> RegisterDtxfsts3FieldDineptxfspcavail3Shift)
}

type RegisterDiepdmab3Type uint32

func (r *RegisterDiepdmab3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab3FieldDdmabufferaddr3Shift = 0
	RegisterDiepdmab3FieldDdmabufferaddr3Mask  = 0xffffffff
)

func (r *RegisterDiepdmab3Type) GetDdmabufferaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab3FieldDdmabufferaddr3Mask) >> RegisterDiepdmab3FieldDdmabufferaddr3Shift)
}

type RegisterDiepctl4Type uint32

func (r *RegisterDiepctl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl4FieldDmps4Shift = 0
	RegisterDiepctl4FieldDmps4Mask  = 0x3
)

func (r *RegisterDiepctl4Type) GetDmps4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDmps4Mask) >> RegisterDiepctl4FieldDmps4Shift)
}

func (r *RegisterDiepctl4Type) SetDmps4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDmps4Mask)|(uint32(value)<<RegisterDiepctl4FieldDmps4Shift))
}

const (
	RegisterDiepctl4FieldDusbactep4Shift = 15
	RegisterDiepctl4FieldDusbactep4Mask  = 0x8000
)

func (r *RegisterDiepctl4Type) GetDusbactep4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDusbactep4Mask) != 0
}

const (
	RegisterDiepctl4FieldDnaksts4Shift = 17
	RegisterDiepctl4FieldDnaksts4Mask  = 0x20000
)

func (r *RegisterDiepctl4Type) GetDnaksts4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDnaksts4Mask) != 0
}

const (
	RegisterDiepctl4FieldDeptype4Shift = 18
	RegisterDiepctl4FieldDeptype4Mask  = 0xc0000
)

func (r *RegisterDiepctl4Type) GetDeptype4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDeptype4Mask) >> RegisterDiepctl4FieldDeptype4Shift)
}

const (
	RegisterDiepctl4FieldDstall4Shift = 21
	RegisterDiepctl4FieldDstall4Mask  = 0x200000
)

func (r *RegisterDiepctl4Type) GetDstall4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDstall4Mask) != 0
}

func (r *RegisterDiepctl4Type) SetDstall4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDstall4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDstall4Mask)
	}
}

const (
	RegisterDiepctl4FieldDtxfnum4Shift = 22
	RegisterDiepctl4FieldDtxfnum4Mask  = 0x3c00000
)

func (r *RegisterDiepctl4Type) GetDtxfnum4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDtxfnum4Mask) >> RegisterDiepctl4FieldDtxfnum4Shift)
}

func (r *RegisterDiepctl4Type) SetDtxfnum4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDtxfnum4Mask)|(uint32(value)<<RegisterDiepctl4FieldDtxfnum4Shift))
}

const (
	RegisterDiepctl4FieldDcnak4Shift = 26
	RegisterDiepctl4FieldDcnak4Mask  = 0x4000000
)

func (r *RegisterDiepctl4Type) SetDcnak4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDcnak4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDcnak4Mask)
	}
}

const (
	RegisterDiepctl4FieldDisnak4Shift = 27
	RegisterDiepctl4FieldDisnak4Mask  = 0x8000000
)

func (r *RegisterDiepctl4Type) SetDisnak4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDisnak4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDisnak4Mask)
	}
}

const (
	RegisterDiepctl4FieldDisetd0pid4Shift = 28
	RegisterDiepctl4FieldDisetd0pid4Mask  = 0x10000000
)

func (r *RegisterDiepctl4Type) SetDisetd0pid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDisetd0pid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDisetd0pid4Mask)
	}
}

const (
	RegisterDiepctl4FieldDisetd1pid4Shift = 29
	RegisterDiepctl4FieldDisetd1pid4Mask  = 0x20000000
)

func (r *RegisterDiepctl4Type) SetDisetd1pid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDisetd1pid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDisetd1pid4Mask)
	}
}

const (
	RegisterDiepctl4FieldDepdis4Shift = 30
	RegisterDiepctl4FieldDepdis4Mask  = 0x40000000
)

func (r *RegisterDiepctl4Type) GetDepdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDepdis4Mask) != 0
}

func (r *RegisterDiepctl4Type) SetDepdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDepdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDepdis4Mask)
	}
}

const (
	RegisterDiepctl4FieldDepena4Shift = 31
	RegisterDiepctl4FieldDepena4Mask  = 0x80000000
)

func (r *RegisterDiepctl4Type) GetDepena4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl4FieldDepena4Mask) != 0
}

func (r *RegisterDiepctl4Type) SetDepena4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl4FieldDepena4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl4FieldDepena4Mask)
	}
}

type RegisterDiepint4Type uint32

func (r *RegisterDiepint4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint4FieldDxfercompl4Shift = 0
	RegisterDiepint4FieldDxfercompl4Mask  = 0x1
)

func (r *RegisterDiepint4Type) GetDxfercompl4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDxfercompl4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDxfercompl4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDxfercompl4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDxfercompl4Mask)
	}
}

const (
	RegisterDiepint4FieldDepdisbld4Shift = 1
	RegisterDiepint4FieldDepdisbld4Mask  = 0x2
)

func (r *RegisterDiepint4Type) GetDepdisbld4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDepdisbld4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDepdisbld4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDepdisbld4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDepdisbld4Mask)
	}
}

const (
	RegisterDiepint4FieldDahberr4Shift = 2
	RegisterDiepint4FieldDahberr4Mask  = 0x4
)

func (r *RegisterDiepint4Type) GetDahberr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDahberr4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDahberr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDahberr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDahberr4Mask)
	}
}

const (
	RegisterDiepint4FieldDtimeout4Shift = 3
	RegisterDiepint4FieldDtimeout4Mask  = 0x8
)

func (r *RegisterDiepint4Type) GetDtimeout4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDtimeout4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDtimeout4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDtimeout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDtimeout4Mask)
	}
}

const (
	RegisterDiepint4FieldDintkntxfemp4Shift = 4
	RegisterDiepint4FieldDintkntxfemp4Mask  = 0x10
)

func (r *RegisterDiepint4Type) GetDintkntxfemp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDintkntxfemp4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDintkntxfemp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDintkntxfemp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDintkntxfemp4Mask)
	}
}

const (
	RegisterDiepint4FieldDintknepmis4Shift = 5
	RegisterDiepint4FieldDintknepmis4Mask  = 0x20
)

func (r *RegisterDiepint4Type) GetDintknepmis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDintknepmis4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDintknepmis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDintknepmis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDintknepmis4Mask)
	}
}

const (
	RegisterDiepint4FieldDinepnakeff4Shift = 6
	RegisterDiepint4FieldDinepnakeff4Mask  = 0x40
)

func (r *RegisterDiepint4Type) GetDinepnakeff4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDinepnakeff4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDinepnakeff4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDinepnakeff4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDinepnakeff4Mask)
	}
}

const (
	RegisterDiepint4FieldDtxfemp4Shift = 7
	RegisterDiepint4FieldDtxfemp4Mask  = 0x80
)

func (r *RegisterDiepint4Type) GetDtxfemp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDtxfemp4Mask) != 0
}

const (
	RegisterDiepint4FieldDtxfifoundrn4Shift = 8
	RegisterDiepint4FieldDtxfifoundrn4Mask  = 0x100
)

func (r *RegisterDiepint4Type) GetDtxfifoundrn4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDtxfifoundrn4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDtxfifoundrn4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDtxfifoundrn4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDtxfifoundrn4Mask)
	}
}

const (
	RegisterDiepint4FieldDbnaintr4Shift = 9
	RegisterDiepint4FieldDbnaintr4Mask  = 0x200
)

func (r *RegisterDiepint4Type) GetDbnaintr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDbnaintr4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDbnaintr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDbnaintr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDbnaintr4Mask)
	}
}

const (
	RegisterDiepint4FieldDpktdrpsts4Shift = 11
	RegisterDiepint4FieldDpktdrpsts4Mask  = 0x800
)

func (r *RegisterDiepint4Type) GetDpktdrpsts4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDpktdrpsts4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDpktdrpsts4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDpktdrpsts4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDpktdrpsts4Mask)
	}
}

const (
	RegisterDiepint4FieldDbbleerr4Shift = 12
	RegisterDiepint4FieldDbbleerr4Mask  = 0x1000
)

func (r *RegisterDiepint4Type) GetDbbleerr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDbbleerr4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDbbleerr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDbbleerr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDbbleerr4Mask)
	}
}

const (
	RegisterDiepint4FieldDnakintrpt4Shift = 13
	RegisterDiepint4FieldDnakintrpt4Mask  = 0x2000
)

func (r *RegisterDiepint4Type) GetDnakintrpt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDnakintrpt4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDnakintrpt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDnakintrpt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDnakintrpt4Mask)
	}
}

const (
	RegisterDiepint4FieldDnyetintrpt4Shift = 14
	RegisterDiepint4FieldDnyetintrpt4Mask  = 0x4000
)

func (r *RegisterDiepint4Type) GetDnyetintrpt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint4FieldDnyetintrpt4Mask) != 0
}

func (r *RegisterDiepint4Type) SetDnyetintrpt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint4FieldDnyetintrpt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint4FieldDnyetintrpt4Mask)
	}
}

type RegisterDieptsiz4Type uint32

func (r *RegisterDieptsiz4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz4FieldDxfersize4Shift = 0
	RegisterDieptsiz4FieldDxfersize4Mask  = 0x7f
)

func (r *RegisterDieptsiz4Type) GetDxfersize4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz4FieldDxfersize4Mask) >> RegisterDieptsiz4FieldDxfersize4Shift)
}

func (r *RegisterDieptsiz4Type) SetDxfersize4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz4FieldDxfersize4Mask)|(uint32(value)<<RegisterDieptsiz4FieldDxfersize4Shift))
}

const (
	RegisterDieptsiz4FieldDpktcnt4Shift = 19
	RegisterDieptsiz4FieldDpktcnt4Mask  = 0x180000
)

func (r *RegisterDieptsiz4Type) GetDpktcnt4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz4FieldDpktcnt4Mask) >> RegisterDieptsiz4FieldDpktcnt4Shift)
}

func (r *RegisterDieptsiz4Type) SetDpktcnt4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz4FieldDpktcnt4Mask)|(uint32(value)<<RegisterDieptsiz4FieldDpktcnt4Shift))
}

type RegisterDiepdma4Type uint32

func (r *RegisterDiepdma4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma4FieldDdmaaddr4Shift = 0
	RegisterDiepdma4FieldDdmaaddr4Mask  = 0xffffffff
)

func (r *RegisterDiepdma4Type) GetDdmaaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma4FieldDdmaaddr4Mask) >> RegisterDiepdma4FieldDdmaaddr4Shift)
}

func (r *RegisterDiepdma4Type) SetDdmaaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma4FieldDdmaaddr4Mask)|(uint32(value)<<RegisterDiepdma4FieldDdmaaddr4Shift))
}

type RegisterDtxfsts4Type uint32

func (r *RegisterDtxfsts4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts4FieldDineptxfspcavail4Shift = 0
	RegisterDtxfsts4FieldDineptxfspcavail4Mask  = 0xffff
)

func (r *RegisterDtxfsts4Type) GetDineptxfspcavail4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts4FieldDineptxfspcavail4Mask) >> RegisterDtxfsts4FieldDineptxfspcavail4Shift)
}

type RegisterDiepdmab4Type uint32

func (r *RegisterDiepdmab4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab4FieldDdmabufferaddr4Shift = 0
	RegisterDiepdmab4FieldDdmabufferaddr4Mask  = 0xffffffff
)

func (r *RegisterDiepdmab4Type) GetDdmabufferaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab4FieldDdmabufferaddr4Mask) >> RegisterDiepdmab4FieldDdmabufferaddr4Shift)
}

type RegisterDiepctl5Type uint32

func (r *RegisterDiepctl5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl5FieldDimps5Shift = 0
	RegisterDiepctl5FieldDimps5Mask  = 0x3
)

func (r *RegisterDiepctl5Type) GetDimps5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDimps5Mask) >> RegisterDiepctl5FieldDimps5Shift)
}

func (r *RegisterDiepctl5Type) SetDimps5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDimps5Mask)|(uint32(value)<<RegisterDiepctl5FieldDimps5Shift))
}

const (
	RegisterDiepctl5FieldDiusbactep5Shift = 15
	RegisterDiepctl5FieldDiusbactep5Mask  = 0x8000
)

func (r *RegisterDiepctl5Type) GetDiusbactep5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDiusbactep5Mask) != 0
}

const (
	RegisterDiepctl5FieldDinaksts5Shift = 17
	RegisterDiepctl5FieldDinaksts5Mask  = 0x20000
)

func (r *RegisterDiepctl5Type) GetDinaksts5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDinaksts5Mask) != 0
}

const (
	RegisterDiepctl5FieldDieptype5Shift = 18
	RegisterDiepctl5FieldDieptype5Mask  = 0xc0000
)

func (r *RegisterDiepctl5Type) GetDieptype5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDieptype5Mask) >> RegisterDiepctl5FieldDieptype5Shift)
}

const (
	RegisterDiepctl5FieldDistall5Shift = 21
	RegisterDiepctl5FieldDistall5Mask  = 0x200000
)

func (r *RegisterDiepctl5Type) GetDistall5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDistall5Mask) != 0
}

func (r *RegisterDiepctl5Type) SetDistall5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDistall5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDistall5Mask)
	}
}

const (
	RegisterDiepctl5FieldDitxfnum5Shift = 22
	RegisterDiepctl5FieldDitxfnum5Mask  = 0x3c00000
)

func (r *RegisterDiepctl5Type) GetDitxfnum5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDitxfnum5Mask) >> RegisterDiepctl5FieldDitxfnum5Shift)
}

func (r *RegisterDiepctl5Type) SetDitxfnum5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDitxfnum5Mask)|(uint32(value)<<RegisterDiepctl5FieldDitxfnum5Shift))
}

const (
	RegisterDiepctl5FieldDicnak5Shift = 26
	RegisterDiepctl5FieldDicnak5Mask  = 0x4000000
)

func (r *RegisterDiepctl5Type) SetDicnak5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDicnak5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDicnak5Mask)
	}
}

const (
	RegisterDiepctl5FieldDisnak5Shift = 27
	RegisterDiepctl5FieldDisnak5Mask  = 0x8000000
)

func (r *RegisterDiepctl5Type) SetDisnak5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDisnak5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDisnak5Mask)
	}
}

const (
	RegisterDiepctl5FieldDisetd0pid5Shift = 28
	RegisterDiepctl5FieldDisetd0pid5Mask  = 0x10000000
)

func (r *RegisterDiepctl5Type) SetDisetd0pid5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDisetd0pid5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDisetd0pid5Mask)
	}
}

const (
	RegisterDiepctl5FieldDisetd1pid5Shift = 29
	RegisterDiepctl5FieldDisetd1pid5Mask  = 0x20000000
)

func (r *RegisterDiepctl5Type) SetDisetd1pid5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDisetd1pid5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDisetd1pid5Mask)
	}
}

const (
	RegisterDiepctl5FieldDiepdis5Shift = 30
	RegisterDiepctl5FieldDiepdis5Mask  = 0x40000000
)

func (r *RegisterDiepctl5Type) GetDiepdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDiepdis5Mask) != 0
}

func (r *RegisterDiepctl5Type) SetDiepdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDiepdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDiepdis5Mask)
	}
}

const (
	RegisterDiepctl5FieldDiepena5Shift = 31
	RegisterDiepctl5FieldDiepena5Mask  = 0x80000000
)

func (r *RegisterDiepctl5Type) GetDiepena5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl5FieldDiepena5Mask) != 0
}

func (r *RegisterDiepctl5Type) SetDiepena5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl5FieldDiepena5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl5FieldDiepena5Mask)
	}
}

type RegisterDiepint5Type uint32

func (r *RegisterDiepint5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint5FieldDxfercompl5Shift = 0
	RegisterDiepint5FieldDxfercompl5Mask  = 0x1
)

func (r *RegisterDiepint5Type) GetDxfercompl5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDxfercompl5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDxfercompl5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDxfercompl5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDxfercompl5Mask)
	}
}

const (
	RegisterDiepint5FieldDepdisbld5Shift = 1
	RegisterDiepint5FieldDepdisbld5Mask  = 0x2
)

func (r *RegisterDiepint5Type) GetDepdisbld5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDepdisbld5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDepdisbld5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDepdisbld5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDepdisbld5Mask)
	}
}

const (
	RegisterDiepint5FieldDahberr5Shift = 2
	RegisterDiepint5FieldDahberr5Mask  = 0x4
)

func (r *RegisterDiepint5Type) GetDahberr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDahberr5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDahberr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDahberr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDahberr5Mask)
	}
}

const (
	RegisterDiepint5FieldDtimeout5Shift = 3
	RegisterDiepint5FieldDtimeout5Mask  = 0x8
)

func (r *RegisterDiepint5Type) GetDtimeout5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDtimeout5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDtimeout5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDtimeout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDtimeout5Mask)
	}
}

const (
	RegisterDiepint5FieldDintkntxfemp5Shift = 4
	RegisterDiepint5FieldDintkntxfemp5Mask  = 0x10
)

func (r *RegisterDiepint5Type) GetDintkntxfemp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDintkntxfemp5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDintkntxfemp5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDintkntxfemp5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDintkntxfemp5Mask)
	}
}

const (
	RegisterDiepint5FieldDintknepmis5Shift = 5
	RegisterDiepint5FieldDintknepmis5Mask  = 0x20
)

func (r *RegisterDiepint5Type) GetDintknepmis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDintknepmis5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDintknepmis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDintknepmis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDintknepmis5Mask)
	}
}

const (
	RegisterDiepint5FieldDinepnakeff5Shift = 6
	RegisterDiepint5FieldDinepnakeff5Mask  = 0x40
)

func (r *RegisterDiepint5Type) GetDinepnakeff5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDinepnakeff5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDinepnakeff5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDinepnakeff5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDinepnakeff5Mask)
	}
}

const (
	RegisterDiepint5FieldDtxfemp5Shift = 7
	RegisterDiepint5FieldDtxfemp5Mask  = 0x80
)

func (r *RegisterDiepint5Type) GetDtxfemp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDtxfemp5Mask) != 0
}

const (
	RegisterDiepint5FieldDtxfifoundrn5Shift = 8
	RegisterDiepint5FieldDtxfifoundrn5Mask  = 0x100
)

func (r *RegisterDiepint5Type) GetDtxfifoundrn5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDtxfifoundrn5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDtxfifoundrn5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDtxfifoundrn5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDtxfifoundrn5Mask)
	}
}

const (
	RegisterDiepint5FieldDbnaintr5Shift = 9
	RegisterDiepint5FieldDbnaintr5Mask  = 0x200
)

func (r *RegisterDiepint5Type) GetDbnaintr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDbnaintr5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDbnaintr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDbnaintr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDbnaintr5Mask)
	}
}

const (
	RegisterDiepint5FieldDpktdrpsts5Shift = 11
	RegisterDiepint5FieldDpktdrpsts5Mask  = 0x800
)

func (r *RegisterDiepint5Type) GetDpktdrpsts5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDpktdrpsts5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDpktdrpsts5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDpktdrpsts5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDpktdrpsts5Mask)
	}
}

const (
	RegisterDiepint5FieldDbbleerr5Shift = 12
	RegisterDiepint5FieldDbbleerr5Mask  = 0x1000
)

func (r *RegisterDiepint5Type) GetDbbleerr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDbbleerr5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDbbleerr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDbbleerr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDbbleerr5Mask)
	}
}

const (
	RegisterDiepint5FieldDnakintrpt5Shift = 13
	RegisterDiepint5FieldDnakintrpt5Mask  = 0x2000
)

func (r *RegisterDiepint5Type) GetDnakintrpt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDnakintrpt5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDnakintrpt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDnakintrpt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDnakintrpt5Mask)
	}
}

const (
	RegisterDiepint5FieldDnyetintrpt5Shift = 14
	RegisterDiepint5FieldDnyetintrpt5Mask  = 0x4000
)

func (r *RegisterDiepint5Type) GetDnyetintrpt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint5FieldDnyetintrpt5Mask) != 0
}

func (r *RegisterDiepint5Type) SetDnyetintrpt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint5FieldDnyetintrpt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint5FieldDnyetintrpt5Mask)
	}
}

type RegisterDieptsiz5Type uint32

func (r *RegisterDieptsiz5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz5FieldDxfersize5Shift = 0
	RegisterDieptsiz5FieldDxfersize5Mask  = 0x7f
)

func (r *RegisterDieptsiz5Type) GetDxfersize5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz5FieldDxfersize5Mask) >> RegisterDieptsiz5FieldDxfersize5Shift)
}

func (r *RegisterDieptsiz5Type) SetDxfersize5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz5FieldDxfersize5Mask)|(uint32(value)<<RegisterDieptsiz5FieldDxfersize5Shift))
}

const (
	RegisterDieptsiz5FieldDpktcnt5Shift = 19
	RegisterDieptsiz5FieldDpktcnt5Mask  = 0x180000
)

func (r *RegisterDieptsiz5Type) GetDpktcnt5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz5FieldDpktcnt5Mask) >> RegisterDieptsiz5FieldDpktcnt5Shift)
}

func (r *RegisterDieptsiz5Type) SetDpktcnt5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz5FieldDpktcnt5Mask)|(uint32(value)<<RegisterDieptsiz5FieldDpktcnt5Shift))
}

type RegisterDiepdma5Type uint32

func (r *RegisterDiepdma5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma5FieldDdmaaddr5Shift = 0
	RegisterDiepdma5FieldDdmaaddr5Mask  = 0xffffffff
)

func (r *RegisterDiepdma5Type) GetDdmaaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma5FieldDdmaaddr5Mask) >> RegisterDiepdma5FieldDdmaaddr5Shift)
}

func (r *RegisterDiepdma5Type) SetDdmaaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma5FieldDdmaaddr5Mask)|(uint32(value)<<RegisterDiepdma5FieldDdmaaddr5Shift))
}

type RegisterDtxfsts5Type uint32

func (r *RegisterDtxfsts5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts5FieldDineptxfspcavail5Shift = 0
	RegisterDtxfsts5FieldDineptxfspcavail5Mask  = 0xffff
)

func (r *RegisterDtxfsts5Type) GetDineptxfspcavail5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts5FieldDineptxfspcavail5Mask) >> RegisterDtxfsts5FieldDineptxfspcavail5Shift)
}

type RegisterDiepdmab5Type uint32

func (r *RegisterDiepdmab5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab5FieldDdmabufferaddr5Shift = 0
	RegisterDiepdmab5FieldDdmabufferaddr5Mask  = 0xffffffff
)

func (r *RegisterDiepdmab5Type) GetDdmabufferaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab5FieldDdmabufferaddr5Mask) >> RegisterDiepdmab5FieldDdmabufferaddr5Shift)
}

type RegisterDiepctl6Type uint32

func (r *RegisterDiepctl6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepctl6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepctl6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepctl6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepctl6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepctl6FieldDmps6Shift = 0
	RegisterDiepctl6FieldDmps6Mask  = 0x3
)

func (r *RegisterDiepctl6Type) GetDmps6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDmps6Mask) >> RegisterDiepctl6FieldDmps6Shift)
}

func (r *RegisterDiepctl6Type) SetDmps6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDmps6Mask)|(uint32(value)<<RegisterDiepctl6FieldDmps6Shift))
}

const (
	RegisterDiepctl6FieldDusbactep6Shift = 15
	RegisterDiepctl6FieldDusbactep6Mask  = 0x8000
)

func (r *RegisterDiepctl6Type) GetDusbactep6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDusbactep6Mask) != 0
}

const (
	RegisterDiepctl6FieldDnaksts6Shift = 17
	RegisterDiepctl6FieldDnaksts6Mask  = 0x20000
)

func (r *RegisterDiepctl6Type) GetDnaksts6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDnaksts6Mask) != 0
}

const (
	RegisterDiepctl6FieldDeptype6Shift = 18
	RegisterDiepctl6FieldDeptype6Mask  = 0xc0000
)

func (r *RegisterDiepctl6Type) GetDeptype6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDeptype6Mask) >> RegisterDiepctl6FieldDeptype6Shift)
}

const (
	RegisterDiepctl6FieldDstall6Shift = 21
	RegisterDiepctl6FieldDstall6Mask  = 0x200000
)

func (r *RegisterDiepctl6Type) GetDstall6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDstall6Mask) != 0
}

func (r *RegisterDiepctl6Type) SetDstall6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDstall6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDstall6Mask)
	}
}

const (
	RegisterDiepctl6FieldDtxfnum6Shift = 22
	RegisterDiepctl6FieldDtxfnum6Mask  = 0x3c00000
)

func (r *RegisterDiepctl6Type) GetDtxfnum6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDtxfnum6Mask) >> RegisterDiepctl6FieldDtxfnum6Shift)
}

func (r *RegisterDiepctl6Type) SetDtxfnum6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDtxfnum6Mask)|(uint32(value)<<RegisterDiepctl6FieldDtxfnum6Shift))
}

const (
	RegisterDiepctl6FieldDcnak6Shift = 26
	RegisterDiepctl6FieldDcnak6Mask  = 0x4000000
)

func (r *RegisterDiepctl6Type) SetDcnak6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDcnak6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDcnak6Mask)
	}
}

const (
	RegisterDiepctl6FieldDisnak6Shift = 27
	RegisterDiepctl6FieldDisnak6Mask  = 0x8000000
)

func (r *RegisterDiepctl6Type) SetDisnak6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDisnak6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDisnak6Mask)
	}
}

const (
	RegisterDiepctl6FieldDisetd0pid6Shift = 28
	RegisterDiepctl6FieldDisetd0pid6Mask  = 0x10000000
)

func (r *RegisterDiepctl6Type) SetDisetd0pid6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDisetd0pid6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDisetd0pid6Mask)
	}
}

const (
	RegisterDiepctl6FieldDisetd1pid6Shift = 29
	RegisterDiepctl6FieldDisetd1pid6Mask  = 0x20000000
)

func (r *RegisterDiepctl6Type) SetDisetd1pid6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDisetd1pid6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDisetd1pid6Mask)
	}
}

const (
	RegisterDiepctl6FieldDepdis6Shift = 30
	RegisterDiepctl6FieldDepdis6Mask  = 0x40000000
)

func (r *RegisterDiepctl6Type) GetDepdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDepdis6Mask) != 0
}

func (r *RegisterDiepctl6Type) SetDepdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDepdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDepdis6Mask)
	}
}

const (
	RegisterDiepctl6FieldDepena6Shift = 31
	RegisterDiepctl6FieldDepena6Mask  = 0x80000000
)

func (r *RegisterDiepctl6Type) GetDepena6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepctl6FieldDepena6Mask) != 0
}

func (r *RegisterDiepctl6Type) SetDepena6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepctl6FieldDepena6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepctl6FieldDepena6Mask)
	}
}

type RegisterDiepint6Type uint32

func (r *RegisterDiepint6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepint6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepint6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepint6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepint6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepint6FieldDxfercompl6Shift = 0
	RegisterDiepint6FieldDxfercompl6Mask  = 0x1
)

func (r *RegisterDiepint6Type) GetDxfercompl6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDxfercompl6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDxfercompl6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDxfercompl6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDxfercompl6Mask)
	}
}

const (
	RegisterDiepint6FieldDepdisbld6Shift = 1
	RegisterDiepint6FieldDepdisbld6Mask  = 0x2
)

func (r *RegisterDiepint6Type) GetDepdisbld6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDepdisbld6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDepdisbld6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDepdisbld6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDepdisbld6Mask)
	}
}

const (
	RegisterDiepint6FieldDahberr6Shift = 2
	RegisterDiepint6FieldDahberr6Mask  = 0x4
)

func (r *RegisterDiepint6Type) GetDahberr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDahberr6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDahberr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDahberr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDahberr6Mask)
	}
}

const (
	RegisterDiepint6FieldDtimeout6Shift = 3
	RegisterDiepint6FieldDtimeout6Mask  = 0x8
)

func (r *RegisterDiepint6Type) GetDtimeout6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDtimeout6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDtimeout6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDtimeout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDtimeout6Mask)
	}
}

const (
	RegisterDiepint6FieldDintkntxfemp6Shift = 4
	RegisterDiepint6FieldDintkntxfemp6Mask  = 0x10
)

func (r *RegisterDiepint6Type) GetDintkntxfemp6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDintkntxfemp6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDintkntxfemp6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDintkntxfemp6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDintkntxfemp6Mask)
	}
}

const (
	RegisterDiepint6FieldDintknepmis6Shift = 5
	RegisterDiepint6FieldDintknepmis6Mask  = 0x20
)

func (r *RegisterDiepint6Type) GetDintknepmis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDintknepmis6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDintknepmis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDintknepmis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDintknepmis6Mask)
	}
}

const (
	RegisterDiepint6FieldDinepnakeff6Shift = 6
	RegisterDiepint6FieldDinepnakeff6Mask  = 0x40
)

func (r *RegisterDiepint6Type) GetDinepnakeff6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDinepnakeff6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDinepnakeff6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDinepnakeff6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDinepnakeff6Mask)
	}
}

const (
	RegisterDiepint6FieldDtxfemp6Shift = 7
	RegisterDiepint6FieldDtxfemp6Mask  = 0x80
)

func (r *RegisterDiepint6Type) GetDtxfemp6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDtxfemp6Mask) != 0
}

const (
	RegisterDiepint6FieldDtxfifoundrn6Shift = 8
	RegisterDiepint6FieldDtxfifoundrn6Mask  = 0x100
)

func (r *RegisterDiepint6Type) GetDtxfifoundrn6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDtxfifoundrn6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDtxfifoundrn6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDtxfifoundrn6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDtxfifoundrn6Mask)
	}
}

const (
	RegisterDiepint6FieldDbnaintr6Shift = 9
	RegisterDiepint6FieldDbnaintr6Mask  = 0x200
)

func (r *RegisterDiepint6Type) GetDbnaintr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDbnaintr6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDbnaintr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDbnaintr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDbnaintr6Mask)
	}
}

const (
	RegisterDiepint6FieldDpktdrpsts6Shift = 11
	RegisterDiepint6FieldDpktdrpsts6Mask  = 0x800
)

func (r *RegisterDiepint6Type) GetDpktdrpsts6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDpktdrpsts6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDpktdrpsts6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDpktdrpsts6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDpktdrpsts6Mask)
	}
}

const (
	RegisterDiepint6FieldDbbleerr6Shift = 12
	RegisterDiepint6FieldDbbleerr6Mask  = 0x1000
)

func (r *RegisterDiepint6Type) GetDbbleerr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDbbleerr6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDbbleerr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDbbleerr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDbbleerr6Mask)
	}
}

const (
	RegisterDiepint6FieldDnakintrpt6Shift = 13
	RegisterDiepint6FieldDnakintrpt6Mask  = 0x2000
)

func (r *RegisterDiepint6Type) GetDnakintrpt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDnakintrpt6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDnakintrpt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDnakintrpt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDnakintrpt6Mask)
	}
}

const (
	RegisterDiepint6FieldDnyetintrpt6Shift = 14
	RegisterDiepint6FieldDnyetintrpt6Mask  = 0x4000
)

func (r *RegisterDiepint6Type) GetDnyetintrpt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDiepint6FieldDnyetintrpt6Mask) != 0
}

func (r *RegisterDiepint6Type) SetDnyetintrpt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDiepint6FieldDnyetintrpt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDiepint6FieldDnyetintrpt6Mask)
	}
}

type RegisterDieptsiz6Type uint32

func (r *RegisterDieptsiz6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDieptsiz6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDieptsiz6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDieptsiz6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDieptsiz6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDieptsiz6FieldDxfersize6Shift = 0
	RegisterDieptsiz6FieldDxfersize6Mask  = 0x7f
)

func (r *RegisterDieptsiz6Type) GetDxfersize6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz6FieldDxfersize6Mask) >> RegisterDieptsiz6FieldDxfersize6Shift)
}

func (r *RegisterDieptsiz6Type) SetDxfersize6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz6FieldDxfersize6Mask)|(uint32(value)<<RegisterDieptsiz6FieldDxfersize6Shift))
}

const (
	RegisterDieptsiz6FieldDpktcnt6Shift = 19
	RegisterDieptsiz6FieldDpktcnt6Mask  = 0x180000
)

func (r *RegisterDieptsiz6Type) GetDpktcnt6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDieptsiz6FieldDpktcnt6Mask) >> RegisterDieptsiz6FieldDpktcnt6Shift)
}

func (r *RegisterDieptsiz6Type) SetDpktcnt6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDieptsiz6FieldDpktcnt6Mask)|(uint32(value)<<RegisterDieptsiz6FieldDpktcnt6Shift))
}

type RegisterDiepdma6Type uint32

func (r *RegisterDiepdma6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdma6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdma6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdma6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdma6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdma6FieldDdmaaddr6Shift = 0
	RegisterDiepdma6FieldDdmaaddr6Mask  = 0xffffffff
)

func (r *RegisterDiepdma6Type) GetDdmaaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdma6FieldDdmaaddr6Mask) >> RegisterDiepdma6FieldDdmaaddr6Shift)
}

func (r *RegisterDiepdma6Type) SetDdmaaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDiepdma6FieldDdmaaddr6Mask)|(uint32(value)<<RegisterDiepdma6FieldDdmaaddr6Shift))
}

type RegisterDtxfsts6Type uint32

func (r *RegisterDtxfsts6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtxfsts6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtxfsts6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtxfsts6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtxfsts6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtxfsts6FieldDineptxfspcavail6Shift = 0
	RegisterDtxfsts6FieldDineptxfspcavail6Mask  = 0xffff
)

func (r *RegisterDtxfsts6Type) GetDineptxfspcavail6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtxfsts6FieldDineptxfspcavail6Mask) >> RegisterDtxfsts6FieldDineptxfspcavail6Shift)
}

type RegisterDiepdmab6Type uint32

func (r *RegisterDiepdmab6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiepdmab6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiepdmab6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiepdmab6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiepdmab6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiepdmab6FieldDdmabufferaddr6Shift = 0
	RegisterDiepdmab6FieldDdmabufferaddr6Mask  = 0xffffffff
)

func (r *RegisterDiepdmab6Type) GetDdmabufferaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiepdmab6FieldDdmabufferaddr6Mask) >> RegisterDiepdmab6FieldDdmabufferaddr6Shift)
}

type RegisterDoepctl0Type uint32

func (r *RegisterDoepctl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl0FieldMps0Shift = 0
	RegisterDoepctl0FieldMps0Mask  = 0x3
)

func (r *RegisterDoepctl0Type) GetMps0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldMps0Mask) >> RegisterDoepctl0FieldMps0Shift)
}

const (
	RegisterDoepctl0FieldUsbactep0Shift = 15
	RegisterDoepctl0FieldUsbactep0Mask  = 0x8000
)

func (r *RegisterDoepctl0Type) GetUsbactep0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldUsbactep0Mask) != 0
}

const (
	RegisterDoepctl0FieldNaksts0Shift = 17
	RegisterDoepctl0FieldNaksts0Mask  = 0x20000
)

func (r *RegisterDoepctl0Type) GetNaksts0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldNaksts0Mask) != 0
}

const (
	RegisterDoepctl0FieldEptype0Shift = 18
	RegisterDoepctl0FieldEptype0Mask  = 0xc0000
)

func (r *RegisterDoepctl0Type) GetEptype0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldEptype0Mask) >> RegisterDoepctl0FieldEptype0Shift)
}

const (
	RegisterDoepctl0FieldSnp0Shift = 20
	RegisterDoepctl0FieldSnp0Mask  = 0x100000
)

func (r *RegisterDoepctl0Type) GetSnp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldSnp0Mask) != 0
}

func (r *RegisterDoepctl0Type) SetSnp0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl0FieldSnp0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl0FieldSnp0Mask)
	}
}

const (
	RegisterDoepctl0FieldStall0Shift = 21
	RegisterDoepctl0FieldStall0Mask  = 0x200000
)

func (r *RegisterDoepctl0Type) GetStall0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldStall0Mask) != 0
}

func (r *RegisterDoepctl0Type) SetStall0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl0FieldStall0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl0FieldStall0Mask)
	}
}

const (
	RegisterDoepctl0FieldCnak0Shift = 26
	RegisterDoepctl0FieldCnak0Mask  = 0x4000000
)

func (r *RegisterDoepctl0Type) SetCnak0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl0FieldCnak0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl0FieldCnak0Mask)
	}
}

const (
	RegisterDoepctl0FieldDosnak0Shift = 27
	RegisterDoepctl0FieldDosnak0Mask  = 0x8000000
)

func (r *RegisterDoepctl0Type) SetDosnak0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl0FieldDosnak0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl0FieldDosnak0Mask)
	}
}

const (
	RegisterDoepctl0FieldEpdis0Shift = 30
	RegisterDoepctl0FieldEpdis0Mask  = 0x40000000
)

func (r *RegisterDoepctl0Type) GetEpdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldEpdis0Mask) != 0
}

const (
	RegisterDoepctl0FieldEpena0Shift = 31
	RegisterDoepctl0FieldEpena0Mask  = 0x80000000
)

func (r *RegisterDoepctl0Type) GetEpena0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl0FieldEpena0Mask) != 0
}

func (r *RegisterDoepctl0Type) SetEpena0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl0FieldEpena0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl0FieldEpena0Mask)
	}
}

type RegisterDoepint0Type uint32

func (r *RegisterDoepint0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint0FieldXfercompl0Shift = 0
	RegisterDoepint0FieldXfercompl0Mask  = 0x1
)

func (r *RegisterDoepint0Type) GetXfercompl0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldXfercompl0Mask) != 0
}

func (r *RegisterDoepint0Type) SetXfercompl0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldXfercompl0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldXfercompl0Mask)
	}
}

const (
	RegisterDoepint0FieldEpdisbld0Shift = 1
	RegisterDoepint0FieldEpdisbld0Mask  = 0x2
)

func (r *RegisterDoepint0Type) GetEpdisbld0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldEpdisbld0Mask) != 0
}

func (r *RegisterDoepint0Type) SetEpdisbld0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldEpdisbld0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldEpdisbld0Mask)
	}
}

const (
	RegisterDoepint0FieldAhberr0Shift = 2
	RegisterDoepint0FieldAhberr0Mask  = 0x4
)

func (r *RegisterDoepint0Type) GetAhberr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldAhberr0Mask) != 0
}

func (r *RegisterDoepint0Type) SetAhberr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldAhberr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldAhberr0Mask)
	}
}

const (
	RegisterDoepint0FieldSetup0Shift = 3
	RegisterDoepint0FieldSetup0Mask  = 0x8
)

func (r *RegisterDoepint0Type) GetSetup0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldSetup0Mask) != 0
}

func (r *RegisterDoepint0Type) SetSetup0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldSetup0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldSetup0Mask)
	}
}

const (
	RegisterDoepint0FieldOuttknepdis0Shift = 4
	RegisterDoepint0FieldOuttknepdis0Mask  = 0x10
)

func (r *RegisterDoepint0Type) GetOuttknepdis0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldOuttknepdis0Mask) != 0
}

func (r *RegisterDoepint0Type) SetOuttknepdis0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldOuttknepdis0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldOuttknepdis0Mask)
	}
}

const (
	RegisterDoepint0FieldStsphsercvd0Shift = 5
	RegisterDoepint0FieldStsphsercvd0Mask  = 0x20
)

func (r *RegisterDoepint0Type) GetStsphsercvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldStsphsercvd0Mask) != 0
}

func (r *RegisterDoepint0Type) SetStsphsercvd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldStsphsercvd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldStsphsercvd0Mask)
	}
}

const (
	RegisterDoepint0FieldBack2backsetup0Shift = 6
	RegisterDoepint0FieldBack2backsetup0Mask  = 0x40
)

func (r *RegisterDoepint0Type) GetBack2backsetup0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldBack2backsetup0Mask) != 0
}

func (r *RegisterDoepint0Type) SetBack2backsetup0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldBack2backsetup0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldBack2backsetup0Mask)
	}
}

const (
	RegisterDoepint0FieldOutpkterr0Shift = 8
	RegisterDoepint0FieldOutpkterr0Mask  = 0x100
)

func (r *RegisterDoepint0Type) GetOutpkterr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldOutpkterr0Mask) != 0
}

func (r *RegisterDoepint0Type) SetOutpkterr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldOutpkterr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldOutpkterr0Mask)
	}
}

const (
	RegisterDoepint0FieldBnaintr0Shift = 9
	RegisterDoepint0FieldBnaintr0Mask  = 0x200
)

func (r *RegisterDoepint0Type) GetBnaintr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldBnaintr0Mask) != 0
}

func (r *RegisterDoepint0Type) SetBnaintr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldBnaintr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldBnaintr0Mask)
	}
}

const (
	RegisterDoepint0FieldPktdrpsts0Shift = 11
	RegisterDoepint0FieldPktdrpsts0Mask  = 0x800
)

func (r *RegisterDoepint0Type) GetPktdrpsts0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldPktdrpsts0Mask) != 0
}

func (r *RegisterDoepint0Type) SetPktdrpsts0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldPktdrpsts0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldPktdrpsts0Mask)
	}
}

const (
	RegisterDoepint0FieldBbleerr0Shift = 12
	RegisterDoepint0FieldBbleerr0Mask  = 0x1000
)

func (r *RegisterDoepint0Type) GetBbleerr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldBbleerr0Mask) != 0
}

func (r *RegisterDoepint0Type) SetBbleerr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldBbleerr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldBbleerr0Mask)
	}
}

const (
	RegisterDoepint0FieldNakintrpt0Shift = 13
	RegisterDoepint0FieldNakintrpt0Mask  = 0x2000
)

func (r *RegisterDoepint0Type) GetNakintrpt0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldNakintrpt0Mask) != 0
}

func (r *RegisterDoepint0Type) SetNakintrpt0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldNakintrpt0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldNakintrpt0Mask)
	}
}

const (
	RegisterDoepint0FieldNyepintrpt0Shift = 14
	RegisterDoepint0FieldNyepintrpt0Mask  = 0x4000
)

func (r *RegisterDoepint0Type) GetNyepintrpt0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldNyepintrpt0Mask) != 0
}

func (r *RegisterDoepint0Type) SetNyepintrpt0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldNyepintrpt0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldNyepintrpt0Mask)
	}
}

const (
	RegisterDoepint0FieldStuppktrcvd0Shift = 15
	RegisterDoepint0FieldStuppktrcvd0Mask  = 0x8000
)

func (r *RegisterDoepint0Type) GetStuppktrcvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint0FieldStuppktrcvd0Mask) != 0
}

func (r *RegisterDoepint0Type) SetStuppktrcvd0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint0FieldStuppktrcvd0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint0FieldStuppktrcvd0Mask)
	}
}

type RegisterDoeptsiz0Type uint32

func (r *RegisterDoeptsiz0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz0FieldXfersize0Shift = 0
	RegisterDoeptsiz0FieldXfersize0Mask  = 0x7f
)

func (r *RegisterDoeptsiz0Type) GetXfersize0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz0FieldXfersize0Mask) >> RegisterDoeptsiz0FieldXfersize0Shift)
}

func (r *RegisterDoeptsiz0Type) SetXfersize0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz0FieldXfersize0Mask)|(uint32(value)<<RegisterDoeptsiz0FieldXfersize0Shift))
}

const (
	RegisterDoeptsiz0FieldPktcnt0Shift = 19
	RegisterDoeptsiz0FieldPktcnt0Mask  = 0x80000
)

func (r *RegisterDoeptsiz0Type) GetPktcnt0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz0FieldPktcnt0Mask) != 0
}

func (r *RegisterDoeptsiz0Type) SetPktcnt0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz0FieldPktcnt0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz0FieldPktcnt0Mask)
	}
}

const (
	RegisterDoeptsiz0FieldSupcnt0Shift = 29
	RegisterDoeptsiz0FieldSupcnt0Mask  = 0x60000000
)

func (r *RegisterDoeptsiz0Type) GetSupcnt0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz0FieldSupcnt0Mask) >> RegisterDoeptsiz0FieldSupcnt0Shift)
}

func (r *RegisterDoeptsiz0Type) SetSupcnt0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz0FieldSupcnt0Mask)|(uint32(value)<<RegisterDoeptsiz0FieldSupcnt0Shift))
}

type RegisterDoepdma0Type uint32

func (r *RegisterDoepdma0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma0FieldDmaaddr0Shift = 0
	RegisterDoepdma0FieldDmaaddr0Mask  = 0xffffffff
)

func (r *RegisterDoepdma0Type) GetDmaaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma0FieldDmaaddr0Mask) >> RegisterDoepdma0FieldDmaaddr0Shift)
}

func (r *RegisterDoepdma0Type) SetDmaaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma0FieldDmaaddr0Mask)|(uint32(value)<<RegisterDoepdma0FieldDmaaddr0Shift))
}

type RegisterDoepdmab0Type uint32

func (r *RegisterDoepdmab0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab0FieldDmabufferaddr0Shift = 0
	RegisterDoepdmab0FieldDmabufferaddr0Mask  = 0xffffffff
)

func (r *RegisterDoepdmab0Type) GetDmabufferaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab0FieldDmabufferaddr0Mask) >> RegisterDoepdmab0FieldDmabufferaddr0Shift)
}

func (r *RegisterDoepdmab0Type) SetDmabufferaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab0FieldDmabufferaddr0Mask)|(uint32(value)<<RegisterDoepdmab0FieldDmabufferaddr0Shift))
}

type RegisterDoepctl1Type uint32

func (r *RegisterDoepctl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl1FieldMps1Shift = 0
	RegisterDoepctl1FieldMps1Mask  = 0x7ff
)

func (r *RegisterDoepctl1Type) GetMps1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldMps1Mask) >> RegisterDoepctl1FieldMps1Shift)
}

const (
	RegisterDoepctl1FieldUsbactep1Shift = 15
	RegisterDoepctl1FieldUsbactep1Mask  = 0x8000
)

func (r *RegisterDoepctl1Type) GetUsbactep1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldUsbactep1Mask) != 0
}

const (
	RegisterDoepctl1FieldNaksts1Shift = 17
	RegisterDoepctl1FieldNaksts1Mask  = 0x20000
)

func (r *RegisterDoepctl1Type) GetNaksts1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldNaksts1Mask) != 0
}

const (
	RegisterDoepctl1FieldEptype1Shift = 18
	RegisterDoepctl1FieldEptype1Mask  = 0xc0000
)

func (r *RegisterDoepctl1Type) GetEptype1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldEptype1Mask) >> RegisterDoepctl1FieldEptype1Shift)
}

const (
	RegisterDoepctl1FieldSnp1Shift = 20
	RegisterDoepctl1FieldSnp1Mask  = 0x100000
)

func (r *RegisterDoepctl1Type) GetSnp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldSnp1Mask) != 0
}

func (r *RegisterDoepctl1Type) SetSnp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldSnp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldSnp1Mask)
	}
}

const (
	RegisterDoepctl1FieldStall1Shift = 21
	RegisterDoepctl1FieldStall1Mask  = 0x200000
)

func (r *RegisterDoepctl1Type) GetStall1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldStall1Mask) != 0
}

func (r *RegisterDoepctl1Type) SetStall1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldStall1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldStall1Mask)
	}
}

const (
	RegisterDoepctl1FieldCnak1Shift = 26
	RegisterDoepctl1FieldCnak1Mask  = 0x4000000
)

func (r *RegisterDoepctl1Type) SetCnak1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldCnak1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldCnak1Mask)
	}
}

const (
	RegisterDoepctl1FieldDosnak1Shift = 27
	RegisterDoepctl1FieldDosnak1Mask  = 0x8000000
)

func (r *RegisterDoepctl1Type) SetDosnak1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldDosnak1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldDosnak1Mask)
	}
}

const (
	RegisterDoepctl1FieldDosetd0pid1Shift = 28
	RegisterDoepctl1FieldDosetd0pid1Mask  = 0x10000000
)

func (r *RegisterDoepctl1Type) SetDosetd0pid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldDosetd0pid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldDosetd0pid1Mask)
	}
}

const (
	RegisterDoepctl1FieldDosetd1pid1Shift = 29
	RegisterDoepctl1FieldDosetd1pid1Mask  = 0x20000000
)

func (r *RegisterDoepctl1Type) SetDosetd1pid1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldDosetd1pid1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldDosetd1pid1Mask)
	}
}

const (
	RegisterDoepctl1FieldEpdis1Shift = 30
	RegisterDoepctl1FieldEpdis1Mask  = 0x40000000
)

func (r *RegisterDoepctl1Type) GetEpdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldEpdis1Mask) != 0
}

const (
	RegisterDoepctl1FieldEpena1Shift = 31
	RegisterDoepctl1FieldEpena1Mask  = 0x80000000
)

func (r *RegisterDoepctl1Type) GetEpena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl1FieldEpena1Mask) != 0
}

func (r *RegisterDoepctl1Type) SetEpena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl1FieldEpena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl1FieldEpena1Mask)
	}
}

type RegisterDoepint1Type uint32

func (r *RegisterDoepint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint1FieldXfercompl1Shift = 0
	RegisterDoepint1FieldXfercompl1Mask  = 0x1
)

func (r *RegisterDoepint1Type) GetXfercompl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldXfercompl1Mask) != 0
}

func (r *RegisterDoepint1Type) SetXfercompl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldXfercompl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldXfercompl1Mask)
	}
}

const (
	RegisterDoepint1FieldEpdisbld1Shift = 1
	RegisterDoepint1FieldEpdisbld1Mask  = 0x2
)

func (r *RegisterDoepint1Type) GetEpdisbld1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldEpdisbld1Mask) != 0
}

func (r *RegisterDoepint1Type) SetEpdisbld1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldEpdisbld1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldEpdisbld1Mask)
	}
}

const (
	RegisterDoepint1FieldAhberr1Shift = 2
	RegisterDoepint1FieldAhberr1Mask  = 0x4
)

func (r *RegisterDoepint1Type) GetAhberr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldAhberr1Mask) != 0
}

func (r *RegisterDoepint1Type) SetAhberr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldAhberr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldAhberr1Mask)
	}
}

const (
	RegisterDoepint1FieldSetup1Shift = 3
	RegisterDoepint1FieldSetup1Mask  = 0x8
)

func (r *RegisterDoepint1Type) GetSetup1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldSetup1Mask) != 0
}

func (r *RegisterDoepint1Type) SetSetup1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldSetup1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldSetup1Mask)
	}
}

const (
	RegisterDoepint1FieldOuttknepdis1Shift = 4
	RegisterDoepint1FieldOuttknepdis1Mask  = 0x10
)

func (r *RegisterDoepint1Type) GetOuttknepdis1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldOuttknepdis1Mask) != 0
}

func (r *RegisterDoepint1Type) SetOuttknepdis1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldOuttknepdis1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldOuttknepdis1Mask)
	}
}

const (
	RegisterDoepint1FieldStsphsercvd1Shift = 5
	RegisterDoepint1FieldStsphsercvd1Mask  = 0x20
)

func (r *RegisterDoepint1Type) GetStsphsercvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldStsphsercvd1Mask) != 0
}

func (r *RegisterDoepint1Type) SetStsphsercvd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldStsphsercvd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldStsphsercvd1Mask)
	}
}

const (
	RegisterDoepint1FieldBack2backsetup1Shift = 6
	RegisterDoepint1FieldBack2backsetup1Mask  = 0x40
)

func (r *RegisterDoepint1Type) GetBack2backsetup1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldBack2backsetup1Mask) != 0
}

func (r *RegisterDoepint1Type) SetBack2backsetup1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldBack2backsetup1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldBack2backsetup1Mask)
	}
}

const (
	RegisterDoepint1FieldOutpkterr1Shift = 8
	RegisterDoepint1FieldOutpkterr1Mask  = 0x100
)

func (r *RegisterDoepint1Type) GetOutpkterr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldOutpkterr1Mask) != 0
}

func (r *RegisterDoepint1Type) SetOutpkterr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldOutpkterr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldOutpkterr1Mask)
	}
}

const (
	RegisterDoepint1FieldBnaintr1Shift = 9
	RegisterDoepint1FieldBnaintr1Mask  = 0x200
)

func (r *RegisterDoepint1Type) GetBnaintr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldBnaintr1Mask) != 0
}

func (r *RegisterDoepint1Type) SetBnaintr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldBnaintr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldBnaintr1Mask)
	}
}

const (
	RegisterDoepint1FieldPktdrpsts1Shift = 11
	RegisterDoepint1FieldPktdrpsts1Mask  = 0x800
)

func (r *RegisterDoepint1Type) GetPktdrpsts1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldPktdrpsts1Mask) != 0
}

func (r *RegisterDoepint1Type) SetPktdrpsts1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldPktdrpsts1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldPktdrpsts1Mask)
	}
}

const (
	RegisterDoepint1FieldBbleerr1Shift = 12
	RegisterDoepint1FieldBbleerr1Mask  = 0x1000
)

func (r *RegisterDoepint1Type) GetBbleerr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldBbleerr1Mask) != 0
}

func (r *RegisterDoepint1Type) SetBbleerr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldBbleerr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldBbleerr1Mask)
	}
}

const (
	RegisterDoepint1FieldNakintrpt1Shift = 13
	RegisterDoepint1FieldNakintrpt1Mask  = 0x2000
)

func (r *RegisterDoepint1Type) GetNakintrpt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldNakintrpt1Mask) != 0
}

func (r *RegisterDoepint1Type) SetNakintrpt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldNakintrpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldNakintrpt1Mask)
	}
}

const (
	RegisterDoepint1FieldNyepintrpt1Shift = 14
	RegisterDoepint1FieldNyepintrpt1Mask  = 0x4000
)

func (r *RegisterDoepint1Type) GetNyepintrpt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldNyepintrpt1Mask) != 0
}

func (r *RegisterDoepint1Type) SetNyepintrpt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldNyepintrpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldNyepintrpt1Mask)
	}
}

const (
	RegisterDoepint1FieldStuppktrcvd1Shift = 15
	RegisterDoepint1FieldStuppktrcvd1Mask  = 0x8000
)

func (r *RegisterDoepint1Type) GetStuppktrcvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint1FieldStuppktrcvd1Mask) != 0
}

func (r *RegisterDoepint1Type) SetStuppktrcvd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint1FieldStuppktrcvd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint1FieldStuppktrcvd1Mask)
	}
}

type RegisterDoeptsiz1Type uint32

func (r *RegisterDoeptsiz1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz1FieldXfersize1Shift = 0
	RegisterDoeptsiz1FieldXfersize1Mask  = 0x7f
)

func (r *RegisterDoeptsiz1Type) GetXfersize1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz1FieldXfersize1Mask) >> RegisterDoeptsiz1FieldXfersize1Shift)
}

func (r *RegisterDoeptsiz1Type) SetXfersize1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz1FieldXfersize1Mask)|(uint32(value)<<RegisterDoeptsiz1FieldXfersize1Shift))
}

const (
	RegisterDoeptsiz1FieldPktcnt1Shift = 19
	RegisterDoeptsiz1FieldPktcnt1Mask  = 0x80000
)

func (r *RegisterDoeptsiz1Type) GetPktcnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz1FieldPktcnt1Mask) != 0
}

func (r *RegisterDoeptsiz1Type) SetPktcnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz1FieldPktcnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz1FieldPktcnt1Mask)
	}
}

const (
	RegisterDoeptsiz1FieldSupcnt1Shift = 29
	RegisterDoeptsiz1FieldSupcnt1Mask  = 0x60000000
)

func (r *RegisterDoeptsiz1Type) GetSupcnt1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz1FieldSupcnt1Mask) >> RegisterDoeptsiz1FieldSupcnt1Shift)
}

func (r *RegisterDoeptsiz1Type) SetSupcnt1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz1FieldSupcnt1Mask)|(uint32(value)<<RegisterDoeptsiz1FieldSupcnt1Shift))
}

type RegisterDoepdma1Type uint32

func (r *RegisterDoepdma1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma1FieldDmaaddr1Shift = 0
	RegisterDoepdma1FieldDmaaddr1Mask  = 0xffffffff
)

func (r *RegisterDoepdma1Type) GetDmaaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma1FieldDmaaddr1Mask) >> RegisterDoepdma1FieldDmaaddr1Shift)
}

func (r *RegisterDoepdma1Type) SetDmaaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma1FieldDmaaddr1Mask)|(uint32(value)<<RegisterDoepdma1FieldDmaaddr1Shift))
}

type RegisterDoepdmab1Type uint32

func (r *RegisterDoepdmab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab1FieldDmabufferaddr1Shift = 0
	RegisterDoepdmab1FieldDmabufferaddr1Mask  = 0xffffffff
)

func (r *RegisterDoepdmab1Type) GetDmabufferaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab1FieldDmabufferaddr1Mask) >> RegisterDoepdmab1FieldDmabufferaddr1Shift)
}

func (r *RegisterDoepdmab1Type) SetDmabufferaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab1FieldDmabufferaddr1Mask)|(uint32(value)<<RegisterDoepdmab1FieldDmabufferaddr1Shift))
}

type RegisterDoepctl2Type uint32

func (r *RegisterDoepctl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl2FieldMps2Shift = 0
	RegisterDoepctl2FieldMps2Mask  = 0x7ff
)

func (r *RegisterDoepctl2Type) GetMps2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldMps2Mask) >> RegisterDoepctl2FieldMps2Shift)
}

const (
	RegisterDoepctl2FieldUsbactep2Shift = 15
	RegisterDoepctl2FieldUsbactep2Mask  = 0x8000
)

func (r *RegisterDoepctl2Type) GetUsbactep2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldUsbactep2Mask) != 0
}

const (
	RegisterDoepctl2FieldNaksts2Shift = 17
	RegisterDoepctl2FieldNaksts2Mask  = 0x20000
)

func (r *RegisterDoepctl2Type) GetNaksts2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldNaksts2Mask) != 0
}

const (
	RegisterDoepctl2FieldEptype2Shift = 18
	RegisterDoepctl2FieldEptype2Mask  = 0xc0000
)

func (r *RegisterDoepctl2Type) GetEptype2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldEptype2Mask) >> RegisterDoepctl2FieldEptype2Shift)
}

const (
	RegisterDoepctl2FieldSnp2Shift = 20
	RegisterDoepctl2FieldSnp2Mask  = 0x100000
)

func (r *RegisterDoepctl2Type) GetSnp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldSnp2Mask) != 0
}

func (r *RegisterDoepctl2Type) SetSnp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldSnp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldSnp2Mask)
	}
}

const (
	RegisterDoepctl2FieldStall2Shift = 21
	RegisterDoepctl2FieldStall2Mask  = 0x200000
)

func (r *RegisterDoepctl2Type) GetStall2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldStall2Mask) != 0
}

func (r *RegisterDoepctl2Type) SetStall2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldStall2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldStall2Mask)
	}
}

const (
	RegisterDoepctl2FieldCnak2Shift = 26
	RegisterDoepctl2FieldCnak2Mask  = 0x4000000
)

func (r *RegisterDoepctl2Type) SetCnak2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldCnak2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldCnak2Mask)
	}
}

const (
	RegisterDoepctl2FieldDosnak2Shift = 27
	RegisterDoepctl2FieldDosnak2Mask  = 0x8000000
)

func (r *RegisterDoepctl2Type) SetDosnak2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldDosnak2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldDosnak2Mask)
	}
}

const (
	RegisterDoepctl2FieldDosetd0pid2Shift = 28
	RegisterDoepctl2FieldDosetd0pid2Mask  = 0x10000000
)

func (r *RegisterDoepctl2Type) SetDosetd0pid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldDosetd0pid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldDosetd0pid2Mask)
	}
}

const (
	RegisterDoepctl2FieldDosetd1pid2Shift = 29
	RegisterDoepctl2FieldDosetd1pid2Mask  = 0x20000000
)

func (r *RegisterDoepctl2Type) SetDosetd1pid2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldDosetd1pid2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldDosetd1pid2Mask)
	}
}

const (
	RegisterDoepctl2FieldEpdis2Shift = 30
	RegisterDoepctl2FieldEpdis2Mask  = 0x40000000
)

func (r *RegisterDoepctl2Type) GetEpdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldEpdis2Mask) != 0
}

const (
	RegisterDoepctl2FieldEpena2Shift = 31
	RegisterDoepctl2FieldEpena2Mask  = 0x80000000
)

func (r *RegisterDoepctl2Type) GetEpena2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl2FieldEpena2Mask) != 0
}

func (r *RegisterDoepctl2Type) SetEpena2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl2FieldEpena2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl2FieldEpena2Mask)
	}
}

type RegisterDoepint2Type uint32

func (r *RegisterDoepint2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint2FieldXfercompl2Shift = 0
	RegisterDoepint2FieldXfercompl2Mask  = 0x1
)

func (r *RegisterDoepint2Type) GetXfercompl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldXfercompl2Mask) != 0
}

func (r *RegisterDoepint2Type) SetXfercompl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldXfercompl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldXfercompl2Mask)
	}
}

const (
	RegisterDoepint2FieldEpdisbld2Shift = 1
	RegisterDoepint2FieldEpdisbld2Mask  = 0x2
)

func (r *RegisterDoepint2Type) GetEpdisbld2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldEpdisbld2Mask) != 0
}

func (r *RegisterDoepint2Type) SetEpdisbld2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldEpdisbld2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldEpdisbld2Mask)
	}
}

const (
	RegisterDoepint2FieldAhberr2Shift = 2
	RegisterDoepint2FieldAhberr2Mask  = 0x4
)

func (r *RegisterDoepint2Type) GetAhberr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldAhberr2Mask) != 0
}

func (r *RegisterDoepint2Type) SetAhberr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldAhberr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldAhberr2Mask)
	}
}

const (
	RegisterDoepint2FieldSetup2Shift = 3
	RegisterDoepint2FieldSetup2Mask  = 0x8
)

func (r *RegisterDoepint2Type) GetSetup2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldSetup2Mask) != 0
}

func (r *RegisterDoepint2Type) SetSetup2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldSetup2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldSetup2Mask)
	}
}

const (
	RegisterDoepint2FieldOuttknepdis2Shift = 4
	RegisterDoepint2FieldOuttknepdis2Mask  = 0x10
)

func (r *RegisterDoepint2Type) GetOuttknepdis2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldOuttknepdis2Mask) != 0
}

func (r *RegisterDoepint2Type) SetOuttknepdis2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldOuttknepdis2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldOuttknepdis2Mask)
	}
}

const (
	RegisterDoepint2FieldStsphsercvd2Shift = 5
	RegisterDoepint2FieldStsphsercvd2Mask  = 0x20
)

func (r *RegisterDoepint2Type) GetStsphsercvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldStsphsercvd2Mask) != 0
}

func (r *RegisterDoepint2Type) SetStsphsercvd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldStsphsercvd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldStsphsercvd2Mask)
	}
}

const (
	RegisterDoepint2FieldBack2backsetup2Shift = 6
	RegisterDoepint2FieldBack2backsetup2Mask  = 0x40
)

func (r *RegisterDoepint2Type) GetBack2backsetup2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldBack2backsetup2Mask) != 0
}

func (r *RegisterDoepint2Type) SetBack2backsetup2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldBack2backsetup2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldBack2backsetup2Mask)
	}
}

const (
	RegisterDoepint2FieldOutpkterr2Shift = 8
	RegisterDoepint2FieldOutpkterr2Mask  = 0x100
)

func (r *RegisterDoepint2Type) GetOutpkterr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldOutpkterr2Mask) != 0
}

func (r *RegisterDoepint2Type) SetOutpkterr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldOutpkterr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldOutpkterr2Mask)
	}
}

const (
	RegisterDoepint2FieldBnaintr2Shift = 9
	RegisterDoepint2FieldBnaintr2Mask  = 0x200
)

func (r *RegisterDoepint2Type) GetBnaintr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldBnaintr2Mask) != 0
}

func (r *RegisterDoepint2Type) SetBnaintr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldBnaintr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldBnaintr2Mask)
	}
}

const (
	RegisterDoepint2FieldPktdrpsts2Shift = 11
	RegisterDoepint2FieldPktdrpsts2Mask  = 0x800
)

func (r *RegisterDoepint2Type) GetPktdrpsts2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldPktdrpsts2Mask) != 0
}

func (r *RegisterDoepint2Type) SetPktdrpsts2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldPktdrpsts2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldPktdrpsts2Mask)
	}
}

const (
	RegisterDoepint2FieldBbleerr2Shift = 12
	RegisterDoepint2FieldBbleerr2Mask  = 0x1000
)

func (r *RegisterDoepint2Type) GetBbleerr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldBbleerr2Mask) != 0
}

func (r *RegisterDoepint2Type) SetBbleerr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldBbleerr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldBbleerr2Mask)
	}
}

const (
	RegisterDoepint2FieldNakintrpt2Shift = 13
	RegisterDoepint2FieldNakintrpt2Mask  = 0x2000
)

func (r *RegisterDoepint2Type) GetNakintrpt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldNakintrpt2Mask) != 0
}

func (r *RegisterDoepint2Type) SetNakintrpt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldNakintrpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldNakintrpt2Mask)
	}
}

const (
	RegisterDoepint2FieldNyepintrpt2Shift = 14
	RegisterDoepint2FieldNyepintrpt2Mask  = 0x4000
)

func (r *RegisterDoepint2Type) GetNyepintrpt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldNyepintrpt2Mask) != 0
}

func (r *RegisterDoepint2Type) SetNyepintrpt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldNyepintrpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldNyepintrpt2Mask)
	}
}

const (
	RegisterDoepint2FieldStuppktrcvd2Shift = 15
	RegisterDoepint2FieldStuppktrcvd2Mask  = 0x8000
)

func (r *RegisterDoepint2Type) GetStuppktrcvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint2FieldStuppktrcvd2Mask) != 0
}

func (r *RegisterDoepint2Type) SetStuppktrcvd2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint2FieldStuppktrcvd2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint2FieldStuppktrcvd2Mask)
	}
}

type RegisterDoeptsiz2Type uint32

func (r *RegisterDoeptsiz2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz2FieldXfersize2Shift = 0
	RegisterDoeptsiz2FieldXfersize2Mask  = 0x7f
)

func (r *RegisterDoeptsiz2Type) GetXfersize2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz2FieldXfersize2Mask) >> RegisterDoeptsiz2FieldXfersize2Shift)
}

func (r *RegisterDoeptsiz2Type) SetXfersize2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz2FieldXfersize2Mask)|(uint32(value)<<RegisterDoeptsiz2FieldXfersize2Shift))
}

const (
	RegisterDoeptsiz2FieldPktcnt2Shift = 19
	RegisterDoeptsiz2FieldPktcnt2Mask  = 0x80000
)

func (r *RegisterDoeptsiz2Type) GetPktcnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz2FieldPktcnt2Mask) != 0
}

func (r *RegisterDoeptsiz2Type) SetPktcnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz2FieldPktcnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz2FieldPktcnt2Mask)
	}
}

const (
	RegisterDoeptsiz2FieldSupcnt2Shift = 29
	RegisterDoeptsiz2FieldSupcnt2Mask  = 0x60000000
)

func (r *RegisterDoeptsiz2Type) GetSupcnt2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz2FieldSupcnt2Mask) >> RegisterDoeptsiz2FieldSupcnt2Shift)
}

func (r *RegisterDoeptsiz2Type) SetSupcnt2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz2FieldSupcnt2Mask)|(uint32(value)<<RegisterDoeptsiz2FieldSupcnt2Shift))
}

type RegisterDoepdma2Type uint32

func (r *RegisterDoepdma2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma2FieldDmaaddr2Shift = 0
	RegisterDoepdma2FieldDmaaddr2Mask  = 0xffffffff
)

func (r *RegisterDoepdma2Type) GetDmaaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma2FieldDmaaddr2Mask) >> RegisterDoepdma2FieldDmaaddr2Shift)
}

func (r *RegisterDoepdma2Type) SetDmaaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma2FieldDmaaddr2Mask)|(uint32(value)<<RegisterDoepdma2FieldDmaaddr2Shift))
}

type RegisterDoepdmab2Type uint32

func (r *RegisterDoepdmab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab2FieldDmabufferaddr2Shift = 0
	RegisterDoepdmab2FieldDmabufferaddr2Mask  = 0xffffffff
)

func (r *RegisterDoepdmab2Type) GetDmabufferaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab2FieldDmabufferaddr2Mask) >> RegisterDoepdmab2FieldDmabufferaddr2Shift)
}

func (r *RegisterDoepdmab2Type) SetDmabufferaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab2FieldDmabufferaddr2Mask)|(uint32(value)<<RegisterDoepdmab2FieldDmabufferaddr2Shift))
}

type RegisterDoepctl3Type uint32

func (r *RegisterDoepctl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl3FieldMps3Shift = 0
	RegisterDoepctl3FieldMps3Mask  = 0x7ff
)

func (r *RegisterDoepctl3Type) GetMps3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldMps3Mask) >> RegisterDoepctl3FieldMps3Shift)
}

const (
	RegisterDoepctl3FieldUsbactep3Shift = 15
	RegisterDoepctl3FieldUsbactep3Mask  = 0x8000
)

func (r *RegisterDoepctl3Type) GetUsbactep3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldUsbactep3Mask) != 0
}

const (
	RegisterDoepctl3FieldNaksts3Shift = 17
	RegisterDoepctl3FieldNaksts3Mask  = 0x20000
)

func (r *RegisterDoepctl3Type) GetNaksts3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldNaksts3Mask) != 0
}

const (
	RegisterDoepctl3FieldEptype3Shift = 18
	RegisterDoepctl3FieldEptype3Mask  = 0xc0000
)

func (r *RegisterDoepctl3Type) GetEptype3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldEptype3Mask) >> RegisterDoepctl3FieldEptype3Shift)
}

const (
	RegisterDoepctl3FieldSnp3Shift = 20
	RegisterDoepctl3FieldSnp3Mask  = 0x100000
)

func (r *RegisterDoepctl3Type) GetSnp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldSnp3Mask) != 0
}

func (r *RegisterDoepctl3Type) SetSnp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldSnp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldSnp3Mask)
	}
}

const (
	RegisterDoepctl3FieldStall3Shift = 21
	RegisterDoepctl3FieldStall3Mask  = 0x200000
)

func (r *RegisterDoepctl3Type) GetStall3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldStall3Mask) != 0
}

func (r *RegisterDoepctl3Type) SetStall3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldStall3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldStall3Mask)
	}
}

const (
	RegisterDoepctl3FieldCnak3Shift = 26
	RegisterDoepctl3FieldCnak3Mask  = 0x4000000
)

func (r *RegisterDoepctl3Type) SetCnak3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldCnak3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldCnak3Mask)
	}
}

const (
	RegisterDoepctl3FieldDosnak3Shift = 27
	RegisterDoepctl3FieldDosnak3Mask  = 0x8000000
)

func (r *RegisterDoepctl3Type) SetDosnak3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldDosnak3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldDosnak3Mask)
	}
}

const (
	RegisterDoepctl3FieldDosetd0pid3Shift = 28
	RegisterDoepctl3FieldDosetd0pid3Mask  = 0x10000000
)

func (r *RegisterDoepctl3Type) SetDosetd0pid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldDosetd0pid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldDosetd0pid3Mask)
	}
}

const (
	RegisterDoepctl3FieldDosetd1pid3Shift = 29
	RegisterDoepctl3FieldDosetd1pid3Mask  = 0x20000000
)

func (r *RegisterDoepctl3Type) SetDosetd1pid3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldDosetd1pid3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldDosetd1pid3Mask)
	}
}

const (
	RegisterDoepctl3FieldEpdis3Shift = 30
	RegisterDoepctl3FieldEpdis3Mask  = 0x40000000
)

func (r *RegisterDoepctl3Type) GetEpdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldEpdis3Mask) != 0
}

const (
	RegisterDoepctl3FieldEpena3Shift = 31
	RegisterDoepctl3FieldEpena3Mask  = 0x80000000
)

func (r *RegisterDoepctl3Type) GetEpena3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl3FieldEpena3Mask) != 0
}

func (r *RegisterDoepctl3Type) SetEpena3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl3FieldEpena3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl3FieldEpena3Mask)
	}
}

type RegisterDoepint3Type uint32

func (r *RegisterDoepint3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint3FieldXfercompl3Shift = 0
	RegisterDoepint3FieldXfercompl3Mask  = 0x1
)

func (r *RegisterDoepint3Type) GetXfercompl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldXfercompl3Mask) != 0
}

func (r *RegisterDoepint3Type) SetXfercompl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldXfercompl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldXfercompl3Mask)
	}
}

const (
	RegisterDoepint3FieldEpdisbld3Shift = 1
	RegisterDoepint3FieldEpdisbld3Mask  = 0x2
)

func (r *RegisterDoepint3Type) GetEpdisbld3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldEpdisbld3Mask) != 0
}

func (r *RegisterDoepint3Type) SetEpdisbld3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldEpdisbld3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldEpdisbld3Mask)
	}
}

const (
	RegisterDoepint3FieldAhberr3Shift = 2
	RegisterDoepint3FieldAhberr3Mask  = 0x4
)

func (r *RegisterDoepint3Type) GetAhberr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldAhberr3Mask) != 0
}

func (r *RegisterDoepint3Type) SetAhberr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldAhberr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldAhberr3Mask)
	}
}

const (
	RegisterDoepint3FieldSetup3Shift = 3
	RegisterDoepint3FieldSetup3Mask  = 0x8
)

func (r *RegisterDoepint3Type) GetSetup3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldSetup3Mask) != 0
}

func (r *RegisterDoepint3Type) SetSetup3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldSetup3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldSetup3Mask)
	}
}

const (
	RegisterDoepint3FieldOuttknepdis3Shift = 4
	RegisterDoepint3FieldOuttknepdis3Mask  = 0x10
)

func (r *RegisterDoepint3Type) GetOuttknepdis3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldOuttknepdis3Mask) != 0
}

func (r *RegisterDoepint3Type) SetOuttknepdis3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldOuttknepdis3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldOuttknepdis3Mask)
	}
}

const (
	RegisterDoepint3FieldStsphsercvd3Shift = 5
	RegisterDoepint3FieldStsphsercvd3Mask  = 0x20
)

func (r *RegisterDoepint3Type) GetStsphsercvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldStsphsercvd3Mask) != 0
}

func (r *RegisterDoepint3Type) SetStsphsercvd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldStsphsercvd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldStsphsercvd3Mask)
	}
}

const (
	RegisterDoepint3FieldBack2backsetup3Shift = 6
	RegisterDoepint3FieldBack2backsetup3Mask  = 0x40
)

func (r *RegisterDoepint3Type) GetBack2backsetup3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldBack2backsetup3Mask) != 0
}

func (r *RegisterDoepint3Type) SetBack2backsetup3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldBack2backsetup3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldBack2backsetup3Mask)
	}
}

const (
	RegisterDoepint3FieldOutpkterr3Shift = 8
	RegisterDoepint3FieldOutpkterr3Mask  = 0x100
)

func (r *RegisterDoepint3Type) GetOutpkterr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldOutpkterr3Mask) != 0
}

func (r *RegisterDoepint3Type) SetOutpkterr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldOutpkterr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldOutpkterr3Mask)
	}
}

const (
	RegisterDoepint3FieldBnaintr3Shift = 9
	RegisterDoepint3FieldBnaintr3Mask  = 0x200
)

func (r *RegisterDoepint3Type) GetBnaintr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldBnaintr3Mask) != 0
}

func (r *RegisterDoepint3Type) SetBnaintr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldBnaintr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldBnaintr3Mask)
	}
}

const (
	RegisterDoepint3FieldPktdrpsts3Shift = 11
	RegisterDoepint3FieldPktdrpsts3Mask  = 0x800
)

func (r *RegisterDoepint3Type) GetPktdrpsts3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldPktdrpsts3Mask) != 0
}

func (r *RegisterDoepint3Type) SetPktdrpsts3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldPktdrpsts3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldPktdrpsts3Mask)
	}
}

const (
	RegisterDoepint3FieldBbleerr3Shift = 12
	RegisterDoepint3FieldBbleerr3Mask  = 0x1000
)

func (r *RegisterDoepint3Type) GetBbleerr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldBbleerr3Mask) != 0
}

func (r *RegisterDoepint3Type) SetBbleerr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldBbleerr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldBbleerr3Mask)
	}
}

const (
	RegisterDoepint3FieldNakintrpt3Shift = 13
	RegisterDoepint3FieldNakintrpt3Mask  = 0x2000
)

func (r *RegisterDoepint3Type) GetNakintrpt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldNakintrpt3Mask) != 0
}

func (r *RegisterDoepint3Type) SetNakintrpt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldNakintrpt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldNakintrpt3Mask)
	}
}

const (
	RegisterDoepint3FieldNyepintrpt3Shift = 14
	RegisterDoepint3FieldNyepintrpt3Mask  = 0x4000
)

func (r *RegisterDoepint3Type) GetNyepintrpt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldNyepintrpt3Mask) != 0
}

func (r *RegisterDoepint3Type) SetNyepintrpt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldNyepintrpt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldNyepintrpt3Mask)
	}
}

const (
	RegisterDoepint3FieldStuppktrcvd3Shift = 15
	RegisterDoepint3FieldStuppktrcvd3Mask  = 0x8000
)

func (r *RegisterDoepint3Type) GetStuppktrcvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint3FieldStuppktrcvd3Mask) != 0
}

func (r *RegisterDoepint3Type) SetStuppktrcvd3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint3FieldStuppktrcvd3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint3FieldStuppktrcvd3Mask)
	}
}

type RegisterDoeptsiz3Type uint32

func (r *RegisterDoeptsiz3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz3FieldXfersize3Shift = 0
	RegisterDoeptsiz3FieldXfersize3Mask  = 0x7f
)

func (r *RegisterDoeptsiz3Type) GetXfersize3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz3FieldXfersize3Mask) >> RegisterDoeptsiz3FieldXfersize3Shift)
}

func (r *RegisterDoeptsiz3Type) SetXfersize3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz3FieldXfersize3Mask)|(uint32(value)<<RegisterDoeptsiz3FieldXfersize3Shift))
}

const (
	RegisterDoeptsiz3FieldPktcnt3Shift = 19
	RegisterDoeptsiz3FieldPktcnt3Mask  = 0x80000
)

func (r *RegisterDoeptsiz3Type) GetPktcnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz3FieldPktcnt3Mask) != 0
}

func (r *RegisterDoeptsiz3Type) SetPktcnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz3FieldPktcnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz3FieldPktcnt3Mask)
	}
}

const (
	RegisterDoeptsiz3FieldSupcnt3Shift = 29
	RegisterDoeptsiz3FieldSupcnt3Mask  = 0x60000000
)

func (r *RegisterDoeptsiz3Type) GetSupcnt3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz3FieldSupcnt3Mask) >> RegisterDoeptsiz3FieldSupcnt3Shift)
}

func (r *RegisterDoeptsiz3Type) SetSupcnt3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz3FieldSupcnt3Mask)|(uint32(value)<<RegisterDoeptsiz3FieldSupcnt3Shift))
}

type RegisterDoepdma3Type uint32

func (r *RegisterDoepdma3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma3FieldDmaaddr3Shift = 0
	RegisterDoepdma3FieldDmaaddr3Mask  = 0xffffffff
)

func (r *RegisterDoepdma3Type) GetDmaaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma3FieldDmaaddr3Mask) >> RegisterDoepdma3FieldDmaaddr3Shift)
}

func (r *RegisterDoepdma3Type) SetDmaaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma3FieldDmaaddr3Mask)|(uint32(value)<<RegisterDoepdma3FieldDmaaddr3Shift))
}

type RegisterDoepdmab3Type uint32

func (r *RegisterDoepdmab3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab3FieldDmabufferaddr3Shift = 0
	RegisterDoepdmab3FieldDmabufferaddr3Mask  = 0xffffffff
)

func (r *RegisterDoepdmab3Type) GetDmabufferaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab3FieldDmabufferaddr3Mask) >> RegisterDoepdmab3FieldDmabufferaddr3Shift)
}

func (r *RegisterDoepdmab3Type) SetDmabufferaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab3FieldDmabufferaddr3Mask)|(uint32(value)<<RegisterDoepdmab3FieldDmabufferaddr3Shift))
}

type RegisterDoepctl4Type uint32

func (r *RegisterDoepctl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl4FieldMps4Shift = 0
	RegisterDoepctl4FieldMps4Mask  = 0x7ff
)

func (r *RegisterDoepctl4Type) GetMps4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldMps4Mask) >> RegisterDoepctl4FieldMps4Shift)
}

const (
	RegisterDoepctl4FieldUsbactep4Shift = 15
	RegisterDoepctl4FieldUsbactep4Mask  = 0x8000
)

func (r *RegisterDoepctl4Type) GetUsbactep4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldUsbactep4Mask) != 0
}

const (
	RegisterDoepctl4FieldNaksts4Shift = 17
	RegisterDoepctl4FieldNaksts4Mask  = 0x20000
)

func (r *RegisterDoepctl4Type) GetNaksts4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldNaksts4Mask) != 0
}

const (
	RegisterDoepctl4FieldEptype4Shift = 18
	RegisterDoepctl4FieldEptype4Mask  = 0xc0000
)

func (r *RegisterDoepctl4Type) GetEptype4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldEptype4Mask) >> RegisterDoepctl4FieldEptype4Shift)
}

const (
	RegisterDoepctl4FieldSnp4Shift = 20
	RegisterDoepctl4FieldSnp4Mask  = 0x100000
)

func (r *RegisterDoepctl4Type) GetSnp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldSnp4Mask) != 0
}

func (r *RegisterDoepctl4Type) SetSnp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldSnp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldSnp4Mask)
	}
}

const (
	RegisterDoepctl4FieldStall4Shift = 21
	RegisterDoepctl4FieldStall4Mask  = 0x200000
)

func (r *RegisterDoepctl4Type) GetStall4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldStall4Mask) != 0
}

func (r *RegisterDoepctl4Type) SetStall4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldStall4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldStall4Mask)
	}
}

const (
	RegisterDoepctl4FieldCnak4Shift = 26
	RegisterDoepctl4FieldCnak4Mask  = 0x4000000
)

func (r *RegisterDoepctl4Type) SetCnak4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldCnak4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldCnak4Mask)
	}
}

const (
	RegisterDoepctl4FieldDosnak4Shift = 27
	RegisterDoepctl4FieldDosnak4Mask  = 0x8000000
)

func (r *RegisterDoepctl4Type) SetDosnak4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldDosnak4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldDosnak4Mask)
	}
}

const (
	RegisterDoepctl4FieldDosetd0pid4Shift = 28
	RegisterDoepctl4FieldDosetd0pid4Mask  = 0x10000000
)

func (r *RegisterDoepctl4Type) SetDosetd0pid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldDosetd0pid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldDosetd0pid4Mask)
	}
}

const (
	RegisterDoepctl4FieldDosetd1pid4Shift = 29
	RegisterDoepctl4FieldDosetd1pid4Mask  = 0x20000000
)

func (r *RegisterDoepctl4Type) SetDosetd1pid4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldDosetd1pid4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldDosetd1pid4Mask)
	}
}

const (
	RegisterDoepctl4FieldEpdis4Shift = 30
	RegisterDoepctl4FieldEpdis4Mask  = 0x40000000
)

func (r *RegisterDoepctl4Type) GetEpdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldEpdis4Mask) != 0
}

const (
	RegisterDoepctl4FieldEpena4Shift = 31
	RegisterDoepctl4FieldEpena4Mask  = 0x80000000
)

func (r *RegisterDoepctl4Type) GetEpena4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl4FieldEpena4Mask) != 0
}

func (r *RegisterDoepctl4Type) SetEpena4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl4FieldEpena4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl4FieldEpena4Mask)
	}
}

type RegisterDoepint4Type uint32

func (r *RegisterDoepint4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint4FieldXfercompl4Shift = 0
	RegisterDoepint4FieldXfercompl4Mask  = 0x1
)

func (r *RegisterDoepint4Type) GetXfercompl4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldXfercompl4Mask) != 0
}

func (r *RegisterDoepint4Type) SetXfercompl4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldXfercompl4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldXfercompl4Mask)
	}
}

const (
	RegisterDoepint4FieldEpdisbld4Shift = 1
	RegisterDoepint4FieldEpdisbld4Mask  = 0x2
)

func (r *RegisterDoepint4Type) GetEpdisbld4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldEpdisbld4Mask) != 0
}

func (r *RegisterDoepint4Type) SetEpdisbld4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldEpdisbld4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldEpdisbld4Mask)
	}
}

const (
	RegisterDoepint4FieldAhberr4Shift = 2
	RegisterDoepint4FieldAhberr4Mask  = 0x4
)

func (r *RegisterDoepint4Type) GetAhberr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldAhberr4Mask) != 0
}

func (r *RegisterDoepint4Type) SetAhberr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldAhberr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldAhberr4Mask)
	}
}

const (
	RegisterDoepint4FieldSetup4Shift = 3
	RegisterDoepint4FieldSetup4Mask  = 0x8
)

func (r *RegisterDoepint4Type) GetSetup4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldSetup4Mask) != 0
}

func (r *RegisterDoepint4Type) SetSetup4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldSetup4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldSetup4Mask)
	}
}

const (
	RegisterDoepint4FieldOuttknepdis4Shift = 4
	RegisterDoepint4FieldOuttknepdis4Mask  = 0x10
)

func (r *RegisterDoepint4Type) GetOuttknepdis4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldOuttknepdis4Mask) != 0
}

func (r *RegisterDoepint4Type) SetOuttknepdis4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldOuttknepdis4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldOuttknepdis4Mask)
	}
}

const (
	RegisterDoepint4FieldStsphsercvd4Shift = 5
	RegisterDoepint4FieldStsphsercvd4Mask  = 0x20
)

func (r *RegisterDoepint4Type) GetStsphsercvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldStsphsercvd4Mask) != 0
}

func (r *RegisterDoepint4Type) SetStsphsercvd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldStsphsercvd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldStsphsercvd4Mask)
	}
}

const (
	RegisterDoepint4FieldBack2backsetup4Shift = 6
	RegisterDoepint4FieldBack2backsetup4Mask  = 0x40
)

func (r *RegisterDoepint4Type) GetBack2backsetup4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldBack2backsetup4Mask) != 0
}

func (r *RegisterDoepint4Type) SetBack2backsetup4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldBack2backsetup4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldBack2backsetup4Mask)
	}
}

const (
	RegisterDoepint4FieldOutpkterr4Shift = 8
	RegisterDoepint4FieldOutpkterr4Mask  = 0x100
)

func (r *RegisterDoepint4Type) GetOutpkterr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldOutpkterr4Mask) != 0
}

func (r *RegisterDoepint4Type) SetOutpkterr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldOutpkterr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldOutpkterr4Mask)
	}
}

const (
	RegisterDoepint4FieldBnaintr4Shift = 9
	RegisterDoepint4FieldBnaintr4Mask  = 0x200
)

func (r *RegisterDoepint4Type) GetBnaintr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldBnaintr4Mask) != 0
}

func (r *RegisterDoepint4Type) SetBnaintr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldBnaintr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldBnaintr4Mask)
	}
}

const (
	RegisterDoepint4FieldPktdrpsts4Shift = 11
	RegisterDoepint4FieldPktdrpsts4Mask  = 0x800
)

func (r *RegisterDoepint4Type) GetPktdrpsts4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldPktdrpsts4Mask) != 0
}

func (r *RegisterDoepint4Type) SetPktdrpsts4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldPktdrpsts4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldPktdrpsts4Mask)
	}
}

const (
	RegisterDoepint4FieldBbleerr4Shift = 12
	RegisterDoepint4FieldBbleerr4Mask  = 0x1000
)

func (r *RegisterDoepint4Type) GetBbleerr4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldBbleerr4Mask) != 0
}

func (r *RegisterDoepint4Type) SetBbleerr4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldBbleerr4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldBbleerr4Mask)
	}
}

const (
	RegisterDoepint4FieldNakintrpt4Shift = 13
	RegisterDoepint4FieldNakintrpt4Mask  = 0x2000
)

func (r *RegisterDoepint4Type) GetNakintrpt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldNakintrpt4Mask) != 0
}

func (r *RegisterDoepint4Type) SetNakintrpt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldNakintrpt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldNakintrpt4Mask)
	}
}

const (
	RegisterDoepint4FieldNyepintrpt4Shift = 14
	RegisterDoepint4FieldNyepintrpt4Mask  = 0x4000
)

func (r *RegisterDoepint4Type) GetNyepintrpt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldNyepintrpt4Mask) != 0
}

func (r *RegisterDoepint4Type) SetNyepintrpt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldNyepintrpt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldNyepintrpt4Mask)
	}
}

const (
	RegisterDoepint4FieldStuppktrcvd4Shift = 15
	RegisterDoepint4FieldStuppktrcvd4Mask  = 0x8000
)

func (r *RegisterDoepint4Type) GetStuppktrcvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint4FieldStuppktrcvd4Mask) != 0
}

func (r *RegisterDoepint4Type) SetStuppktrcvd4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint4FieldStuppktrcvd4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint4FieldStuppktrcvd4Mask)
	}
}

type RegisterDoeptsiz4Type uint32

func (r *RegisterDoeptsiz4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz4FieldXfersize4Shift = 0
	RegisterDoeptsiz4FieldXfersize4Mask  = 0x7f
)

func (r *RegisterDoeptsiz4Type) GetXfersize4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz4FieldXfersize4Mask) >> RegisterDoeptsiz4FieldXfersize4Shift)
}

func (r *RegisterDoeptsiz4Type) SetXfersize4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz4FieldXfersize4Mask)|(uint32(value)<<RegisterDoeptsiz4FieldXfersize4Shift))
}

const (
	RegisterDoeptsiz4FieldPktcnt4Shift = 19
	RegisterDoeptsiz4FieldPktcnt4Mask  = 0x80000
)

func (r *RegisterDoeptsiz4Type) GetPktcnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz4FieldPktcnt4Mask) != 0
}

func (r *RegisterDoeptsiz4Type) SetPktcnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz4FieldPktcnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz4FieldPktcnt4Mask)
	}
}

const (
	RegisterDoeptsiz4FieldSupcnt4Shift = 29
	RegisterDoeptsiz4FieldSupcnt4Mask  = 0x60000000
)

func (r *RegisterDoeptsiz4Type) GetSupcnt4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz4FieldSupcnt4Mask) >> RegisterDoeptsiz4FieldSupcnt4Shift)
}

func (r *RegisterDoeptsiz4Type) SetSupcnt4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz4FieldSupcnt4Mask)|(uint32(value)<<RegisterDoeptsiz4FieldSupcnt4Shift))
}

type RegisterDoepdma4Type uint32

func (r *RegisterDoepdma4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma4FieldDmaaddr4Shift = 0
	RegisterDoepdma4FieldDmaaddr4Mask  = 0xffffffff
)

func (r *RegisterDoepdma4Type) GetDmaaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma4FieldDmaaddr4Mask) >> RegisterDoepdma4FieldDmaaddr4Shift)
}

func (r *RegisterDoepdma4Type) SetDmaaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma4FieldDmaaddr4Mask)|(uint32(value)<<RegisterDoepdma4FieldDmaaddr4Shift))
}

type RegisterDoepdmab4Type uint32

func (r *RegisterDoepdmab4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab4FieldDmabufferaddr4Shift = 0
	RegisterDoepdmab4FieldDmabufferaddr4Mask  = 0xffffffff
)

func (r *RegisterDoepdmab4Type) GetDmabufferaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab4FieldDmabufferaddr4Mask) >> RegisterDoepdmab4FieldDmabufferaddr4Shift)
}

func (r *RegisterDoepdmab4Type) SetDmabufferaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab4FieldDmabufferaddr4Mask)|(uint32(value)<<RegisterDoepdmab4FieldDmabufferaddr4Shift))
}

type RegisterDoepctl5Type uint32

func (r *RegisterDoepctl5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl5FieldMps5Shift = 0
	RegisterDoepctl5FieldMps5Mask  = 0x7ff
)

func (r *RegisterDoepctl5Type) GetMps5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldMps5Mask) >> RegisterDoepctl5FieldMps5Shift)
}

const (
	RegisterDoepctl5FieldUsbactep5Shift = 15
	RegisterDoepctl5FieldUsbactep5Mask  = 0x8000
)

func (r *RegisterDoepctl5Type) GetUsbactep5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldUsbactep5Mask) != 0
}

const (
	RegisterDoepctl5FieldNaksts5Shift = 17
	RegisterDoepctl5FieldNaksts5Mask  = 0x20000
)

func (r *RegisterDoepctl5Type) GetNaksts5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldNaksts5Mask) != 0
}

const (
	RegisterDoepctl5FieldEptype5Shift = 18
	RegisterDoepctl5FieldEptype5Mask  = 0xc0000
)

func (r *RegisterDoepctl5Type) GetEptype5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldEptype5Mask) >> RegisterDoepctl5FieldEptype5Shift)
}

const (
	RegisterDoepctl5FieldSnp5Shift = 20
	RegisterDoepctl5FieldSnp5Mask  = 0x100000
)

func (r *RegisterDoepctl5Type) GetSnp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldSnp5Mask) != 0
}

func (r *RegisterDoepctl5Type) SetSnp5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldSnp5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldSnp5Mask)
	}
}

const (
	RegisterDoepctl5FieldStall5Shift = 21
	RegisterDoepctl5FieldStall5Mask  = 0x200000
)

func (r *RegisterDoepctl5Type) GetStall5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldStall5Mask) != 0
}

func (r *RegisterDoepctl5Type) SetStall5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldStall5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldStall5Mask)
	}
}

const (
	RegisterDoepctl5FieldCnak5Shift = 26
	RegisterDoepctl5FieldCnak5Mask  = 0x4000000
)

func (r *RegisterDoepctl5Type) SetCnak5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldCnak5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldCnak5Mask)
	}
}

const (
	RegisterDoepctl5FieldDosnak5Shift = 27
	RegisterDoepctl5FieldDosnak5Mask  = 0x8000000
)

func (r *RegisterDoepctl5Type) SetDosnak5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldDosnak5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldDosnak5Mask)
	}
}

const (
	RegisterDoepctl5FieldDosetd0pid5Shift = 28
	RegisterDoepctl5FieldDosetd0pid5Mask  = 0x10000000
)

func (r *RegisterDoepctl5Type) SetDosetd0pid5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldDosetd0pid5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldDosetd0pid5Mask)
	}
}

const (
	RegisterDoepctl5FieldDosetd1pid5Shift = 29
	RegisterDoepctl5FieldDosetd1pid5Mask  = 0x20000000
)

func (r *RegisterDoepctl5Type) SetDosetd1pid5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldDosetd1pid5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldDosetd1pid5Mask)
	}
}

const (
	RegisterDoepctl5FieldEpdis5Shift = 30
	RegisterDoepctl5FieldEpdis5Mask  = 0x40000000
)

func (r *RegisterDoepctl5Type) GetEpdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldEpdis5Mask) != 0
}

const (
	RegisterDoepctl5FieldEpena5Shift = 31
	RegisterDoepctl5FieldEpena5Mask  = 0x80000000
)

func (r *RegisterDoepctl5Type) GetEpena5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl5FieldEpena5Mask) != 0
}

func (r *RegisterDoepctl5Type) SetEpena5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl5FieldEpena5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl5FieldEpena5Mask)
	}
}

type RegisterDoepint5Type uint32

func (r *RegisterDoepint5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint5FieldXfercompl5Shift = 0
	RegisterDoepint5FieldXfercompl5Mask  = 0x1
)

func (r *RegisterDoepint5Type) GetXfercompl5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldXfercompl5Mask) != 0
}

func (r *RegisterDoepint5Type) SetXfercompl5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldXfercompl5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldXfercompl5Mask)
	}
}

const (
	RegisterDoepint5FieldEpdisbld5Shift = 1
	RegisterDoepint5FieldEpdisbld5Mask  = 0x2
)

func (r *RegisterDoepint5Type) GetEpdisbld5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldEpdisbld5Mask) != 0
}

func (r *RegisterDoepint5Type) SetEpdisbld5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldEpdisbld5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldEpdisbld5Mask)
	}
}

const (
	RegisterDoepint5FieldAhberr5Shift = 2
	RegisterDoepint5FieldAhberr5Mask  = 0x4
)

func (r *RegisterDoepint5Type) GetAhberr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldAhberr5Mask) != 0
}

func (r *RegisterDoepint5Type) SetAhberr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldAhberr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldAhberr5Mask)
	}
}

const (
	RegisterDoepint5FieldSetup5Shift = 3
	RegisterDoepint5FieldSetup5Mask  = 0x8
)

func (r *RegisterDoepint5Type) GetSetup5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldSetup5Mask) != 0
}

func (r *RegisterDoepint5Type) SetSetup5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldSetup5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldSetup5Mask)
	}
}

const (
	RegisterDoepint5FieldOuttknepdis5Shift = 4
	RegisterDoepint5FieldOuttknepdis5Mask  = 0x10
)

func (r *RegisterDoepint5Type) GetOuttknepdis5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldOuttknepdis5Mask) != 0
}

func (r *RegisterDoepint5Type) SetOuttknepdis5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldOuttknepdis5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldOuttknepdis5Mask)
	}
}

const (
	RegisterDoepint5FieldStsphsercvd5Shift = 5
	RegisterDoepint5FieldStsphsercvd5Mask  = 0x20
)

func (r *RegisterDoepint5Type) GetStsphsercvd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldStsphsercvd5Mask) != 0
}

func (r *RegisterDoepint5Type) SetStsphsercvd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldStsphsercvd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldStsphsercvd5Mask)
	}
}

const (
	RegisterDoepint5FieldBack2backsetup5Shift = 6
	RegisterDoepint5FieldBack2backsetup5Mask  = 0x40
)

func (r *RegisterDoepint5Type) GetBack2backsetup5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldBack2backsetup5Mask) != 0
}

func (r *RegisterDoepint5Type) SetBack2backsetup5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldBack2backsetup5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldBack2backsetup5Mask)
	}
}

const (
	RegisterDoepint5FieldOutpkterr5Shift = 8
	RegisterDoepint5FieldOutpkterr5Mask  = 0x100
)

func (r *RegisterDoepint5Type) GetOutpkterr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldOutpkterr5Mask) != 0
}

func (r *RegisterDoepint5Type) SetOutpkterr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldOutpkterr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldOutpkterr5Mask)
	}
}

const (
	RegisterDoepint5FieldBnaintr5Shift = 9
	RegisterDoepint5FieldBnaintr5Mask  = 0x200
)

func (r *RegisterDoepint5Type) GetBnaintr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldBnaintr5Mask) != 0
}

func (r *RegisterDoepint5Type) SetBnaintr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldBnaintr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldBnaintr5Mask)
	}
}

const (
	RegisterDoepint5FieldPktdrpsts5Shift = 11
	RegisterDoepint5FieldPktdrpsts5Mask  = 0x800
)

func (r *RegisterDoepint5Type) GetPktdrpsts5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldPktdrpsts5Mask) != 0
}

func (r *RegisterDoepint5Type) SetPktdrpsts5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldPktdrpsts5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldPktdrpsts5Mask)
	}
}

const (
	RegisterDoepint5FieldBbleerr5Shift = 12
	RegisterDoepint5FieldBbleerr5Mask  = 0x1000
)

func (r *RegisterDoepint5Type) GetBbleerr5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldBbleerr5Mask) != 0
}

func (r *RegisterDoepint5Type) SetBbleerr5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldBbleerr5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldBbleerr5Mask)
	}
}

const (
	RegisterDoepint5FieldNakintrpt5Shift = 13
	RegisterDoepint5FieldNakintrpt5Mask  = 0x2000
)

func (r *RegisterDoepint5Type) GetNakintrpt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldNakintrpt5Mask) != 0
}

func (r *RegisterDoepint5Type) SetNakintrpt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldNakintrpt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldNakintrpt5Mask)
	}
}

const (
	RegisterDoepint5FieldNyepintrpt5Shift = 14
	RegisterDoepint5FieldNyepintrpt5Mask  = 0x4000
)

func (r *RegisterDoepint5Type) GetNyepintrpt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldNyepintrpt5Mask) != 0
}

func (r *RegisterDoepint5Type) SetNyepintrpt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldNyepintrpt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldNyepintrpt5Mask)
	}
}

const (
	RegisterDoepint5FieldStuppktrcvd5Shift = 15
	RegisterDoepint5FieldStuppktrcvd5Mask  = 0x8000
)

func (r *RegisterDoepint5Type) GetStuppktrcvd5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint5FieldStuppktrcvd5Mask) != 0
}

func (r *RegisterDoepint5Type) SetStuppktrcvd5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint5FieldStuppktrcvd5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint5FieldStuppktrcvd5Mask)
	}
}

type RegisterDoeptsiz5Type uint32

func (r *RegisterDoeptsiz5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz5FieldXfersize5Shift = 0
	RegisterDoeptsiz5FieldXfersize5Mask  = 0x7f
)

func (r *RegisterDoeptsiz5Type) GetXfersize5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz5FieldXfersize5Mask) >> RegisterDoeptsiz5FieldXfersize5Shift)
}

func (r *RegisterDoeptsiz5Type) SetXfersize5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz5FieldXfersize5Mask)|(uint32(value)<<RegisterDoeptsiz5FieldXfersize5Shift))
}

const (
	RegisterDoeptsiz5FieldPktcnt5Shift = 19
	RegisterDoeptsiz5FieldPktcnt5Mask  = 0x80000
)

func (r *RegisterDoeptsiz5Type) GetPktcnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz5FieldPktcnt5Mask) != 0
}

func (r *RegisterDoeptsiz5Type) SetPktcnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz5FieldPktcnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz5FieldPktcnt5Mask)
	}
}

const (
	RegisterDoeptsiz5FieldSupcnt5Shift = 29
	RegisterDoeptsiz5FieldSupcnt5Mask  = 0x60000000
)

func (r *RegisterDoeptsiz5Type) GetSupcnt5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz5FieldSupcnt5Mask) >> RegisterDoeptsiz5FieldSupcnt5Shift)
}

func (r *RegisterDoeptsiz5Type) SetSupcnt5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz5FieldSupcnt5Mask)|(uint32(value)<<RegisterDoeptsiz5FieldSupcnt5Shift))
}

type RegisterDoepdma5Type uint32

func (r *RegisterDoepdma5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma5FieldDmaaddr5Shift = 0
	RegisterDoepdma5FieldDmaaddr5Mask  = 0xffffffff
)

func (r *RegisterDoepdma5Type) GetDmaaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma5FieldDmaaddr5Mask) >> RegisterDoepdma5FieldDmaaddr5Shift)
}

func (r *RegisterDoepdma5Type) SetDmaaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma5FieldDmaaddr5Mask)|(uint32(value)<<RegisterDoepdma5FieldDmaaddr5Shift))
}

type RegisterDoepdmab5Type uint32

func (r *RegisterDoepdmab5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab5FieldDmabufferaddr5Shift = 0
	RegisterDoepdmab5FieldDmabufferaddr5Mask  = 0xffffffff
)

func (r *RegisterDoepdmab5Type) GetDmabufferaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab5FieldDmabufferaddr5Mask) >> RegisterDoepdmab5FieldDmabufferaddr5Shift)
}

func (r *RegisterDoepdmab5Type) SetDmabufferaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab5FieldDmabufferaddr5Mask)|(uint32(value)<<RegisterDoepdmab5FieldDmabufferaddr5Shift))
}

type RegisterDoepctl6Type uint32

func (r *RegisterDoepctl6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepctl6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepctl6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepctl6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepctl6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepctl6FieldMps6Shift = 0
	RegisterDoepctl6FieldMps6Mask  = 0x7ff
)

func (r *RegisterDoepctl6Type) GetMps6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldMps6Mask) >> RegisterDoepctl6FieldMps6Shift)
}

const (
	RegisterDoepctl6FieldUsbactep6Shift = 15
	RegisterDoepctl6FieldUsbactep6Mask  = 0x8000
)

func (r *RegisterDoepctl6Type) GetUsbactep6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldUsbactep6Mask) != 0
}

const (
	RegisterDoepctl6FieldNaksts6Shift = 17
	RegisterDoepctl6FieldNaksts6Mask  = 0x20000
)

func (r *RegisterDoepctl6Type) GetNaksts6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldNaksts6Mask) != 0
}

const (
	RegisterDoepctl6FieldEptype6Shift = 18
	RegisterDoepctl6FieldEptype6Mask  = 0xc0000
)

func (r *RegisterDoepctl6Type) GetEptype6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldEptype6Mask) >> RegisterDoepctl6FieldEptype6Shift)
}

const (
	RegisterDoepctl6FieldSnp6Shift = 20
	RegisterDoepctl6FieldSnp6Mask  = 0x100000
)

func (r *RegisterDoepctl6Type) GetSnp6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldSnp6Mask) != 0
}

func (r *RegisterDoepctl6Type) SetSnp6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldSnp6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldSnp6Mask)
	}
}

const (
	RegisterDoepctl6FieldStall6Shift = 21
	RegisterDoepctl6FieldStall6Mask  = 0x200000
)

func (r *RegisterDoepctl6Type) GetStall6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldStall6Mask) != 0
}

func (r *RegisterDoepctl6Type) SetStall6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldStall6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldStall6Mask)
	}
}

const (
	RegisterDoepctl6FieldCnak6Shift = 26
	RegisterDoepctl6FieldCnak6Mask  = 0x4000000
)

func (r *RegisterDoepctl6Type) SetCnak6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldCnak6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldCnak6Mask)
	}
}

const (
	RegisterDoepctl6FieldDosnak6Shift = 27
	RegisterDoepctl6FieldDosnak6Mask  = 0x8000000
)

func (r *RegisterDoepctl6Type) SetDosnak6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldDosnak6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldDosnak6Mask)
	}
}

const (
	RegisterDoepctl6FieldDosetd0pid6Shift = 28
	RegisterDoepctl6FieldDosetd0pid6Mask  = 0x10000000
)

func (r *RegisterDoepctl6Type) SetDosetd0pid6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldDosetd0pid6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldDosetd0pid6Mask)
	}
}

const (
	RegisterDoepctl6FieldDosetd1pid6Shift = 29
	RegisterDoepctl6FieldDosetd1pid6Mask  = 0x20000000
)

func (r *RegisterDoepctl6Type) SetDosetd1pid6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldDosetd1pid6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldDosetd1pid6Mask)
	}
}

const (
	RegisterDoepctl6FieldEpdis6Shift = 30
	RegisterDoepctl6FieldEpdis6Mask  = 0x40000000
)

func (r *RegisterDoepctl6Type) GetEpdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldEpdis6Mask) != 0
}

const (
	RegisterDoepctl6FieldEpena6Shift = 31
	RegisterDoepctl6FieldEpena6Mask  = 0x80000000
)

func (r *RegisterDoepctl6Type) GetEpena6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepctl6FieldEpena6Mask) != 0
}

func (r *RegisterDoepctl6Type) SetEpena6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepctl6FieldEpena6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepctl6FieldEpena6Mask)
	}
}

type RegisterDoepint6Type uint32

func (r *RegisterDoepint6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepint6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepint6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepint6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepint6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepint6FieldXfercompl6Shift = 0
	RegisterDoepint6FieldXfercompl6Mask  = 0x1
)

func (r *RegisterDoepint6Type) GetXfercompl6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldXfercompl6Mask) != 0
}

func (r *RegisterDoepint6Type) SetXfercompl6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldXfercompl6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldXfercompl6Mask)
	}
}

const (
	RegisterDoepint6FieldEpdisbld6Shift = 1
	RegisterDoepint6FieldEpdisbld6Mask  = 0x2
)

func (r *RegisterDoepint6Type) GetEpdisbld6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldEpdisbld6Mask) != 0
}

func (r *RegisterDoepint6Type) SetEpdisbld6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldEpdisbld6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldEpdisbld6Mask)
	}
}

const (
	RegisterDoepint6FieldAhberr6Shift = 2
	RegisterDoepint6FieldAhberr6Mask  = 0x4
)

func (r *RegisterDoepint6Type) GetAhberr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldAhberr6Mask) != 0
}

func (r *RegisterDoepint6Type) SetAhberr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldAhberr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldAhberr6Mask)
	}
}

const (
	RegisterDoepint6FieldSetup6Shift = 3
	RegisterDoepint6FieldSetup6Mask  = 0x8
)

func (r *RegisterDoepint6Type) GetSetup6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldSetup6Mask) != 0
}

func (r *RegisterDoepint6Type) SetSetup6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldSetup6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldSetup6Mask)
	}
}

const (
	RegisterDoepint6FieldOuttknepdis6Shift = 4
	RegisterDoepint6FieldOuttknepdis6Mask  = 0x10
)

func (r *RegisterDoepint6Type) GetOuttknepdis6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldOuttknepdis6Mask) != 0
}

func (r *RegisterDoepint6Type) SetOuttknepdis6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldOuttknepdis6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldOuttknepdis6Mask)
	}
}

const (
	RegisterDoepint6FieldStsphsercvd6Shift = 5
	RegisterDoepint6FieldStsphsercvd6Mask  = 0x20
)

func (r *RegisterDoepint6Type) GetStsphsercvd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldStsphsercvd6Mask) != 0
}

func (r *RegisterDoepint6Type) SetStsphsercvd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldStsphsercvd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldStsphsercvd6Mask)
	}
}

const (
	RegisterDoepint6FieldBack2backsetup6Shift = 6
	RegisterDoepint6FieldBack2backsetup6Mask  = 0x40
)

func (r *RegisterDoepint6Type) GetBack2backsetup6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldBack2backsetup6Mask) != 0
}

func (r *RegisterDoepint6Type) SetBack2backsetup6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldBack2backsetup6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldBack2backsetup6Mask)
	}
}

const (
	RegisterDoepint6FieldOutpkterr6Shift = 8
	RegisterDoepint6FieldOutpkterr6Mask  = 0x100
)

func (r *RegisterDoepint6Type) GetOutpkterr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldOutpkterr6Mask) != 0
}

func (r *RegisterDoepint6Type) SetOutpkterr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldOutpkterr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldOutpkterr6Mask)
	}
}

const (
	RegisterDoepint6FieldBnaintr6Shift = 9
	RegisterDoepint6FieldBnaintr6Mask  = 0x200
)

func (r *RegisterDoepint6Type) GetBnaintr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldBnaintr6Mask) != 0
}

func (r *RegisterDoepint6Type) SetBnaintr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldBnaintr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldBnaintr6Mask)
	}
}

const (
	RegisterDoepint6FieldPktdrpsts6Shift = 11
	RegisterDoepint6FieldPktdrpsts6Mask  = 0x800
)

func (r *RegisterDoepint6Type) GetPktdrpsts6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldPktdrpsts6Mask) != 0
}

func (r *RegisterDoepint6Type) SetPktdrpsts6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldPktdrpsts6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldPktdrpsts6Mask)
	}
}

const (
	RegisterDoepint6FieldBbleerr6Shift = 12
	RegisterDoepint6FieldBbleerr6Mask  = 0x1000
)

func (r *RegisterDoepint6Type) GetBbleerr6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldBbleerr6Mask) != 0
}

func (r *RegisterDoepint6Type) SetBbleerr6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldBbleerr6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldBbleerr6Mask)
	}
}

const (
	RegisterDoepint6FieldNakintrpt6Shift = 13
	RegisterDoepint6FieldNakintrpt6Mask  = 0x2000
)

func (r *RegisterDoepint6Type) GetNakintrpt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldNakintrpt6Mask) != 0
}

func (r *RegisterDoepint6Type) SetNakintrpt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldNakintrpt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldNakintrpt6Mask)
	}
}

const (
	RegisterDoepint6FieldNyepintrpt6Shift = 14
	RegisterDoepint6FieldNyepintrpt6Mask  = 0x4000
)

func (r *RegisterDoepint6Type) GetNyepintrpt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldNyepintrpt6Mask) != 0
}

func (r *RegisterDoepint6Type) SetNyepintrpt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldNyepintrpt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldNyepintrpt6Mask)
	}
}

const (
	RegisterDoepint6FieldStuppktrcvd6Shift = 15
	RegisterDoepint6FieldStuppktrcvd6Mask  = 0x8000
)

func (r *RegisterDoepint6Type) GetStuppktrcvd6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoepint6FieldStuppktrcvd6Mask) != 0
}

func (r *RegisterDoepint6Type) SetStuppktrcvd6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoepint6FieldStuppktrcvd6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoepint6FieldStuppktrcvd6Mask)
	}
}

type RegisterDoeptsiz6Type uint32

func (r *RegisterDoeptsiz6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoeptsiz6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoeptsiz6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoeptsiz6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoeptsiz6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoeptsiz6FieldXfersize6Shift = 0
	RegisterDoeptsiz6FieldXfersize6Mask  = 0x7f
)

func (r *RegisterDoeptsiz6Type) GetXfersize6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz6FieldXfersize6Mask) >> RegisterDoeptsiz6FieldXfersize6Shift)
}

func (r *RegisterDoeptsiz6Type) SetXfersize6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz6FieldXfersize6Mask)|(uint32(value)<<RegisterDoeptsiz6FieldXfersize6Shift))
}

const (
	RegisterDoeptsiz6FieldPktcnt6Shift = 19
	RegisterDoeptsiz6FieldPktcnt6Mask  = 0x80000
)

func (r *RegisterDoeptsiz6Type) GetPktcnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz6FieldPktcnt6Mask) != 0
}

func (r *RegisterDoeptsiz6Type) SetPktcnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDoeptsiz6FieldPktcnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz6FieldPktcnt6Mask)
	}
}

const (
	RegisterDoeptsiz6FieldSupcnt6Shift = 29
	RegisterDoeptsiz6FieldSupcnt6Mask  = 0x60000000
)

func (r *RegisterDoeptsiz6Type) GetSupcnt6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoeptsiz6FieldSupcnt6Mask) >> RegisterDoeptsiz6FieldSupcnt6Shift)
}

func (r *RegisterDoeptsiz6Type) SetSupcnt6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoeptsiz6FieldSupcnt6Mask)|(uint32(value)<<RegisterDoeptsiz6FieldSupcnt6Shift))
}

type RegisterDoepdma6Type uint32

func (r *RegisterDoepdma6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdma6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdma6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdma6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdma6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdma6FieldDmaaddr6Shift = 0
	RegisterDoepdma6FieldDmaaddr6Mask  = 0xffffffff
)

func (r *RegisterDoepdma6Type) GetDmaaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdma6FieldDmaaddr6Mask) >> RegisterDoepdma6FieldDmaaddr6Shift)
}

func (r *RegisterDoepdma6Type) SetDmaaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdma6FieldDmaaddr6Mask)|(uint32(value)<<RegisterDoepdma6FieldDmaaddr6Shift))
}

type RegisterDoepdmab6Type uint32

func (r *RegisterDoepdmab6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoepdmab6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDoepdmab6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDoepdmab6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDoepdmab6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoepdmab6FieldDmabufferaddr6Shift = 0
	RegisterDoepdmab6FieldDmabufferaddr6Mask  = 0xffffffff
)

func (r *RegisterDoepdmab6Type) GetDmabufferaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDoepdmab6FieldDmabufferaddr6Mask) >> RegisterDoepdmab6FieldDmabufferaddr6Shift)
}

func (r *RegisterDoepdmab6Type) SetDmabufferaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDoepdmab6FieldDmabufferaddr6Mask)|(uint32(value)<<RegisterDoepdmab6FieldDmabufferaddr6Shift))
}

type RegisterPcgcctlType uint32

func (r *RegisterPcgcctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcgcctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcgcctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcgcctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcgcctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcgcctlFieldStoppclkShift = 0
	RegisterPcgcctlFieldStoppclkMask  = 0x1
)

func (r *RegisterPcgcctlType) GetStoppclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldStoppclkMask) != 0
}

func (r *RegisterPcgcctlType) SetStoppclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcgcctlFieldStoppclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcgcctlFieldStoppclkMask)
	}
}

const (
	RegisterPcgcctlFieldGatehclkShift = 1
	RegisterPcgcctlFieldGatehclkMask  = 0x2
)

func (r *RegisterPcgcctlType) GetGatehclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldGatehclkMask) != 0
}

func (r *RegisterPcgcctlType) SetGatehclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcgcctlFieldGatehclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcgcctlFieldGatehclkMask)
	}
}

const (
	RegisterPcgcctlFieldPwrclmpShift = 2
	RegisterPcgcctlFieldPwrclmpMask  = 0x4
)

func (r *RegisterPcgcctlType) GetPwrclmp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldPwrclmpMask) != 0
}

func (r *RegisterPcgcctlType) SetPwrclmp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcgcctlFieldPwrclmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcgcctlFieldPwrclmpMask)
	}
}

const (
	RegisterPcgcctlFieldRstpdwnmoduleShift = 3
	RegisterPcgcctlFieldRstpdwnmoduleMask  = 0x8
)

func (r *RegisterPcgcctlType) GetRstpdwnmodule() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldRstpdwnmoduleMask) != 0
}

func (r *RegisterPcgcctlType) SetRstpdwnmodule(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcgcctlFieldRstpdwnmoduleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcgcctlFieldRstpdwnmoduleMask)
	}
}

const (
	RegisterPcgcctlFieldPhysleepShift = 6
	RegisterPcgcctlFieldPhysleepMask  = 0x40
)

func (r *RegisterPcgcctlType) GetPhysleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldPhysleepMask) != 0
}

const (
	RegisterPcgcctlFieldL1suspendedShift = 7
	RegisterPcgcctlFieldL1suspendedMask  = 0x80
)

func (r *RegisterPcgcctlType) GetL1suspended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldL1suspendedMask) != 0
}

const (
	RegisterPcgcctlFieldResetaftersuspShift = 8
	RegisterPcgcctlFieldResetaftersuspMask  = 0x100
)

func (r *RegisterPcgcctlType) GetResetaftersusp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPcgcctlFieldResetaftersuspMask) != 0
}

func (r *RegisterPcgcctlType) SetResetaftersusp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPcgcctlFieldResetaftersuspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPcgcctlFieldResetaftersuspMask)
	}
}
