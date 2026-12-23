//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package i2s0

import (
	"unsafe"
	"volatile"
)

var (
	I2s0 = (*_i2s0)(unsafe.Pointer(uintptr(0x3ff4f000)))
	I2s1 = (*_i2s0)(unsafe.Pointer(uintptr(0x3ff6d000)))
)

type _i2s0 struct {
	_                [8]byte
	Conf             RegisterConfType
	Intraw           RegisterIntrawType
	Intst            RegisterIntstType
	Intena           RegisterIntenaType
	Intclr           RegisterIntclrType
	Timing           RegisterTimingType
	Fifoconf         RegisterFifoconfType
	Rxeofnum         RegisterRxeofnumType
	Confsigledata    RegisterConfsigledataType
	Confchan         RegisterConfchanType
	Outlink          RegisterOutlinkType
	Inlink           RegisterInlinkType
	Outeofdesaddr    RegisterOuteofdesaddrType
	Ineofdesaddr     RegisterIneofdesaddrType
	Outeofbfrdesaddr RegisterOuteofbfrdesaddrType
	Ahbtest          RegisterAhbtestType
	Inlinkdscr       RegisterInlinkdscrType
	Inlinkdscrbf0    RegisterInlinkdscrbf0Type
	Inlinkdscrbf1    RegisterInlinkdscrbf1Type
	Outlinkdscr      RegisterOutlinkdscrType
	Outlinkdscrbf0   RegisterOutlinkdscrbf0Type
	Outlinkdscrbf1   RegisterOutlinkdscrbf1Type
	Lcconf           RegisterLcconfType
	Outfifopush      RegisterOutfifopushType
	Infifopop        RegisterInfifopopType
	Lcstate0         RegisterLcstate0Type
	Lcstate1         RegisterLcstate1Type
	Lchungconf       RegisterLchungconfType
	_                [8]byte
	Cvsdconf0        RegisterCvsdconf0Type
	Cvsdconf1        RegisterCvsdconf1Type
	Cvsdconf2        RegisterCvsdconf2Type
	Plcconf0         RegisterPlcconf0Type
	Plcconf1         RegisterPlcconf1Type
	Plcconf2         RegisterPlcconf2Type
	Escoconf0        RegisterEscoconf0Type
	Scoconf0         RegisterScoconf0Type
	Conf1            RegisterConf1Type
	Pdconf           RegisterPdconfType
	Conf2            RegisterConf2Type
	Clkmconf         RegisterClkmconfType
	Samplerateconf   RegisterSamplerateconfType
	Pdmconf          RegisterPdmconfType
	Pdmfreqconf      RegisterPdmfreqconfType
	State            RegisterStateType
	_                [60]byte
	Date             RegisterDateType
}

type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldTxresetShift = 0
	RegisterConfFieldTxresetMask  = 0x1
)

func (r *RegisterConfType) GetTxreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxresetMask) != 0
}

func (r *RegisterConfType) SetTxreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxresetMask)
	}
}

const (
	RegisterConfFieldRxresetShift = 1
	RegisterConfFieldRxresetMask  = 0x2
)

func (r *RegisterConfType) GetRxreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxresetMask) != 0
}

func (r *RegisterConfType) SetRxreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxresetMask)
	}
}

const (
	RegisterConfFieldTxfiforesetShift = 2
	RegisterConfFieldTxfiforesetMask  = 0x4
)

func (r *RegisterConfType) GetTxfiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxfiforesetMask) != 0
}

func (r *RegisterConfType) SetTxfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxfiforesetMask)
	}
}

const (
	RegisterConfFieldRxfiforesetShift = 3
	RegisterConfFieldRxfiforesetMask  = 0x8
)

func (r *RegisterConfType) GetRxfiforeset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxfiforesetMask) != 0
}

func (r *RegisterConfType) SetRxfiforeset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxfiforesetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxfiforesetMask)
	}
}

const (
	RegisterConfFieldTxstartShift = 4
	RegisterConfFieldTxstartMask  = 0x10
)

func (r *RegisterConfType) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxstartMask) != 0
}

func (r *RegisterConfType) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxstartMask)
	}
}

const (
	RegisterConfFieldRxstartShift = 5
	RegisterConfFieldRxstartMask  = 0x20
)

func (r *RegisterConfType) GetRxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxstartMask) != 0
}

func (r *RegisterConfType) SetRxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxstartMask)
	}
}

const (
	RegisterConfFieldTxslavemodShift = 6
	RegisterConfFieldTxslavemodMask  = 0x40
)

func (r *RegisterConfType) GetTxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxslavemodMask) != 0
}

func (r *RegisterConfType) SetTxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxslavemodMask)
	}
}

const (
	RegisterConfFieldRxslavemodShift = 7
	RegisterConfFieldRxslavemodMask  = 0x80
)

func (r *RegisterConfType) GetRxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxslavemodMask) != 0
}

func (r *RegisterConfType) SetRxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxslavemodMask)
	}
}

const (
	RegisterConfFieldTxrightfirstShift = 8
	RegisterConfFieldTxrightfirstMask  = 0x100
)

func (r *RegisterConfType) GetTxrightfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxrightfirstMask) != 0
}

func (r *RegisterConfType) SetTxrightfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxrightfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxrightfirstMask)
	}
}

const (
	RegisterConfFieldRxrightfirstShift = 9
	RegisterConfFieldRxrightfirstMask  = 0x200
)

func (r *RegisterConfType) GetRxrightfirst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxrightfirstMask) != 0
}

func (r *RegisterConfType) SetRxrightfirst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxrightfirstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxrightfirstMask)
	}
}

const (
	RegisterConfFieldTxmsbshiftShift = 10
	RegisterConfFieldTxmsbshiftMask  = 0x400
)

func (r *RegisterConfType) GetTxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmsbshiftMask) != 0
}

func (r *RegisterConfType) SetTxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmsbshiftMask)
	}
}

const (
	RegisterConfFieldRxmsbshiftShift = 11
	RegisterConfFieldRxmsbshiftMask  = 0x800
)

func (r *RegisterConfType) GetRxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmsbshiftMask) != 0
}

func (r *RegisterConfType) SetRxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmsbshiftMask)
	}
}

const (
	RegisterConfFieldTxshortsyncShift = 12
	RegisterConfFieldTxshortsyncMask  = 0x1000
)

func (r *RegisterConfType) GetTxshortsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxshortsyncMask) != 0
}

func (r *RegisterConfType) SetTxshortsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxshortsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxshortsyncMask)
	}
}

const (
	RegisterConfFieldRxshortsyncShift = 13
	RegisterConfFieldRxshortsyncMask  = 0x2000
)

func (r *RegisterConfType) GetRxshortsync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxshortsyncMask) != 0
}

func (r *RegisterConfType) SetRxshortsync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxshortsyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxshortsyncMask)
	}
}

const (
	RegisterConfFieldTxmonoShift = 14
	RegisterConfFieldTxmonoMask  = 0x4000
)

func (r *RegisterConfType) GetTxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmonoMask) != 0
}

func (r *RegisterConfType) SetTxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmonoMask)
	}
}

const (
	RegisterConfFieldRxmonoShift = 15
	RegisterConfFieldRxmonoMask  = 0x8000
)

func (r *RegisterConfType) GetRxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmonoMask) != 0
}

func (r *RegisterConfType) SetRxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmonoMask)
	}
}

const (
	RegisterConfFieldTxmsbrightShift = 16
	RegisterConfFieldTxmsbrightMask  = 0x10000
)

func (r *RegisterConfType) GetTxmsbright() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldTxmsbrightMask) != 0
}

func (r *RegisterConfType) SetTxmsbright(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldTxmsbrightMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldTxmsbrightMask)
	}
}

const (
	RegisterConfFieldRxmsbrightShift = 17
	RegisterConfFieldRxmsbrightMask  = 0x20000
)

func (r *RegisterConfType) GetRxmsbright() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldRxmsbrightMask) != 0
}

func (r *RegisterConfType) SetRxmsbright(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldRxmsbrightMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldRxmsbrightMask)
	}
}

const (
	RegisterConfFieldSigloopbackShift = 18
	RegisterConfFieldSigloopbackMask  = 0x40000
)

func (r *RegisterConfType) GetSigloopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldSigloopbackMask) != 0
}

func (r *RegisterConfType) SetSigloopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldSigloopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldSigloopbackMask)
	}
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldRxtakedataintrawShift = 0
	RegisterIntrawFieldRxtakedataintrawMask  = 0x1
)

func (r *RegisterIntrawType) GetRxtakedataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxtakedataintrawMask) != 0
}

const (
	RegisterIntrawFieldTxputdataintrawShift = 1
	RegisterIntrawFieldTxputdataintrawMask  = 0x2
)

func (r *RegisterIntrawType) GetTxputdataintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxputdataintrawMask) != 0
}

const (
	RegisterIntrawFieldRxwfullintrawShift = 2
	RegisterIntrawFieldRxwfullintrawMask  = 0x4
)

func (r *RegisterIntrawType) GetRxwfullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxwfullintrawMask) != 0
}

const (
	RegisterIntrawFieldRxremptyintrawShift = 3
	RegisterIntrawFieldRxremptyintrawMask  = 0x8
)

func (r *RegisterIntrawType) GetRxremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldTxwfullintrawShift = 4
	RegisterIntrawFieldTxwfullintrawMask  = 0x10
)

func (r *RegisterIntrawType) GetTxwfullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxwfullintrawMask) != 0
}

const (
	RegisterIntrawFieldTxremptyintrawShift = 5
	RegisterIntrawFieldTxremptyintrawMask  = 0x20
)

func (r *RegisterIntrawType) GetTxremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldRxhungintrawShift = 6
	RegisterIntrawFieldRxhungintrawMask  = 0x40
)

func (r *RegisterIntrawType) GetRxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldTxhungintrawShift = 7
	RegisterIntrawFieldTxhungintrawMask  = 0x80
)

func (r *RegisterIntrawType) GetTxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxhungintrawMask) != 0
}

const (
	RegisterIntrawFieldIndoneintrawShift = 8
	RegisterIntrawFieldIndoneintrawMask  = 0x100
)

func (r *RegisterIntrawType) GetIndoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndoneintrawMask) != 0
}

const (
	RegisterIntrawFieldInsuceofintrawShift = 9
	RegisterIntrawFieldInsuceofintrawMask  = 0x200
)

func (r *RegisterIntrawType) GetInsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInsuceofintrawMask) != 0
}

const (
	RegisterIntrawFieldInerreofintrawShift = 10
	RegisterIntrawFieldInerreofintrawMask  = 0x400
)

func (r *RegisterIntrawType) GetInerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldInerreofintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdoneintrawShift = 11
	RegisterIntrawFieldOutdoneintrawMask  = 0x800
)

func (r *RegisterIntrawType) GetOutdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldOuteofintrawShift = 12
	RegisterIntrawFieldOuteofintrawMask  = 0x1000
)

func (r *RegisterIntrawType) GetOuteofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuteofintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscrerrintrawShift = 13
	RegisterIntrawFieldIndscrerrintrawMask  = 0x2000
)

func (r *RegisterIntrawType) GetIndscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldOutdscrerrintrawShift = 14
	RegisterIntrawFieldOutdscrerrintrawMask  = 0x4000
)

func (r *RegisterIntrawType) GetOutdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOutdscrerrintrawMask) != 0
}

const (
	RegisterIntrawFieldIndscremptyintrawShift = 15
	RegisterIntrawFieldIndscremptyintrawMask  = 0x8000
)

func (r *RegisterIntrawType) GetIndscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldIndscremptyintrawMask) != 0
}

const (
	RegisterIntrawFieldOuttotaleofintrawShift = 16
	RegisterIntrawFieldOuttotaleofintrawMask  = 0x10000
)

func (r *RegisterIntrawType) GetOuttotaleofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOuttotaleofintrawMask) != 0
}

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldRxtakedataintstShift = 0
	RegisterIntstFieldRxtakedataintstMask  = 0x1
)

func (r *RegisterIntstType) GetRxtakedataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxtakedataintstMask) != 0
}

const (
	RegisterIntstFieldTxputdataintstShift = 1
	RegisterIntstFieldTxputdataintstMask  = 0x2
)

func (r *RegisterIntstType) GetTxputdataintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxputdataintstMask) != 0
}

const (
	RegisterIntstFieldRxwfullintstShift = 2
	RegisterIntstFieldRxwfullintstMask  = 0x4
)

func (r *RegisterIntstType) GetRxwfullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxwfullintstMask) != 0
}

const (
	RegisterIntstFieldRxremptyintstShift = 3
	RegisterIntstFieldRxremptyintstMask  = 0x8
)

func (r *RegisterIntstType) GetRxremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxremptyintstMask) != 0
}

const (
	RegisterIntstFieldTxwfullintstShift = 4
	RegisterIntstFieldTxwfullintstMask  = 0x10
)

func (r *RegisterIntstType) GetTxwfullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxwfullintstMask) != 0
}

const (
	RegisterIntstFieldTxremptyintstShift = 5
	RegisterIntstFieldTxremptyintstMask  = 0x20
)

func (r *RegisterIntstType) GetTxremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxremptyintstMask) != 0
}

const (
	RegisterIntstFieldRxhungintstShift = 6
	RegisterIntstFieldRxhungintstMask  = 0x40
)

func (r *RegisterIntstType) GetRxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxhungintstMask) != 0
}

const (
	RegisterIntstFieldTxhungintstShift = 7
	RegisterIntstFieldTxhungintstMask  = 0x80
)

func (r *RegisterIntstType) GetTxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxhungintstMask) != 0
}

const (
	RegisterIntstFieldIndoneintstShift = 8
	RegisterIntstFieldIndoneintstMask  = 0x100
)

func (r *RegisterIntstType) GetIndoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndoneintstMask) != 0
}

const (
	RegisterIntstFieldInsuceofintstShift = 9
	RegisterIntstFieldInsuceofintstMask  = 0x200
)

func (r *RegisterIntstType) GetInsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInsuceofintstMask) != 0
}

const (
	RegisterIntstFieldInerreofintstShift = 10
	RegisterIntstFieldInerreofintstMask  = 0x400
)

func (r *RegisterIntstType) GetInerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldInerreofintstMask) != 0
}

const (
	RegisterIntstFieldOutdoneintstShift = 11
	RegisterIntstFieldOutdoneintstMask  = 0x800
)

func (r *RegisterIntstType) GetOutdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdoneintstMask) != 0
}

const (
	RegisterIntstFieldOuteofintstShift = 12
	RegisterIntstFieldOuteofintstMask  = 0x1000
)

func (r *RegisterIntstType) GetOuteofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuteofintstMask) != 0
}

const (
	RegisterIntstFieldIndscrerrintstShift = 13
	RegisterIntstFieldIndscrerrintstMask  = 0x2000
)

func (r *RegisterIntstType) GetIndscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscrerrintstMask) != 0
}

const (
	RegisterIntstFieldOutdscrerrintstShift = 14
	RegisterIntstFieldOutdscrerrintstMask  = 0x4000
)

func (r *RegisterIntstType) GetOutdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOutdscrerrintstMask) != 0
}

const (
	RegisterIntstFieldIndscremptyintstShift = 15
	RegisterIntstFieldIndscremptyintstMask  = 0x8000
)

func (r *RegisterIntstType) GetIndscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldIndscremptyintstMask) != 0
}

const (
	RegisterIntstFieldOuttotaleofintstShift = 16
	RegisterIntstFieldOuttotaleofintstMask  = 0x10000
)

func (r *RegisterIntstType) GetOuttotaleofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOuttotaleofintstMask) != 0
}

type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldRxtakedataintenaShift = 0
	RegisterIntenaFieldRxtakedataintenaMask  = 0x1
)

func (r *RegisterIntenaType) GetRxtakedataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxtakedataintenaMask) != 0
}

func (r *RegisterIntenaType) SetRxtakedataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxtakedataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxtakedataintenaMask)
	}
}

const (
	RegisterIntenaFieldTxputdataintenaShift = 1
	RegisterIntenaFieldTxputdataintenaMask  = 0x2
)

func (r *RegisterIntenaType) GetTxputdataintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxputdataintenaMask) != 0
}

func (r *RegisterIntenaType) SetTxputdataintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxputdataintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxputdataintenaMask)
	}
}

const (
	RegisterIntenaFieldRxwfullintenaShift = 2
	RegisterIntenaFieldRxwfullintenaMask  = 0x4
)

func (r *RegisterIntenaType) GetRxwfullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxwfullintenaMask) != 0
}

func (r *RegisterIntenaType) SetRxwfullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxwfullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxwfullintenaMask)
	}
}

const (
	RegisterIntenaFieldRxremptyintenaShift = 3
	RegisterIntenaFieldRxremptyintenaMask  = 0x8
)

func (r *RegisterIntenaType) GetRxremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxremptyintenaMask) != 0
}

func (r *RegisterIntenaType) SetRxremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldTxwfullintenaShift = 4
	RegisterIntenaFieldTxwfullintenaMask  = 0x10
)

func (r *RegisterIntenaType) GetTxwfullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxwfullintenaMask) != 0
}

func (r *RegisterIntenaType) SetTxwfullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxwfullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxwfullintenaMask)
	}
}

const (
	RegisterIntenaFieldTxremptyintenaShift = 5
	RegisterIntenaFieldTxremptyintenaMask  = 0x20
)

func (r *RegisterIntenaType) GetTxremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxremptyintenaMask) != 0
}

func (r *RegisterIntenaType) SetTxremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldRxhungintenaShift = 6
	RegisterIntenaFieldRxhungintenaMask  = 0x40
)

func (r *RegisterIntenaType) GetRxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxhungintenaMask) != 0
}

func (r *RegisterIntenaType) SetRxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldTxhungintenaShift = 7
	RegisterIntenaFieldTxhungintenaMask  = 0x80
)

func (r *RegisterIntenaType) GetTxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxhungintenaMask) != 0
}

func (r *RegisterIntenaType) SetTxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldIndoneintenaShift = 8
	RegisterIntenaFieldIndoneintenaMask  = 0x100
)

func (r *RegisterIntenaType) GetIndoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndoneintenaMask) != 0
}

func (r *RegisterIntenaType) SetIndoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndoneintenaMask)
	}
}

const (
	RegisterIntenaFieldInsuceofintenaShift = 9
	RegisterIntenaFieldInsuceofintenaMask  = 0x200
)

func (r *RegisterIntenaType) GetInsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInsuceofintenaMask) != 0
}

func (r *RegisterIntenaType) SetInsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInsuceofintenaMask)
	}
}

const (
	RegisterIntenaFieldInerreofintenaShift = 10
	RegisterIntenaFieldInerreofintenaMask  = 0x400
)

func (r *RegisterIntenaType) GetInerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldInerreofintenaMask) != 0
}

func (r *RegisterIntenaType) SetInerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldInerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldInerreofintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdoneintenaShift = 11
	RegisterIntenaFieldOutdoneintenaMask  = 0x800
)

func (r *RegisterIntenaType) GetOutdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdoneintenaMask) != 0
}

func (r *RegisterIntenaType) SetOutdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldOuteofintenaShift = 12
	RegisterIntenaFieldOuteofintenaMask  = 0x1000
)

func (r *RegisterIntenaType) GetOuteofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuteofintenaMask) != 0
}

func (r *RegisterIntenaType) SetOuteofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuteofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuteofintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscrerrintenaShift = 13
	RegisterIntenaFieldIndscrerrintenaMask  = 0x2000
)

func (r *RegisterIntenaType) GetIndscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscrerrintenaMask) != 0
}

func (r *RegisterIntenaType) SetIndscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldOutdscrerrintenaShift = 14
	RegisterIntenaFieldOutdscrerrintenaMask  = 0x4000
)

func (r *RegisterIntenaType) GetOutdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOutdscrerrintenaMask) != 0
}

func (r *RegisterIntenaType) SetOutdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOutdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOutdscrerrintenaMask)
	}
}

const (
	RegisterIntenaFieldIndscremptyintenaShift = 15
	RegisterIntenaFieldIndscremptyintenaMask  = 0x8000
)

func (r *RegisterIntenaType) GetIndscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIndscremptyintenaMask) != 0
}

func (r *RegisterIntenaType) SetIndscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIndscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIndscremptyintenaMask)
	}
}

const (
	RegisterIntenaFieldOuttotaleofintenaShift = 16
	RegisterIntenaFieldOuttotaleofintenaMask  = 0x10000
)

func (r *RegisterIntenaType) GetOuttotaleofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOuttotaleofintenaMask) != 0
}

func (r *RegisterIntenaType) SetOuttotaleofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOuttotaleofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOuttotaleofintenaMask)
	}
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldTakedataintclrShift = 0
	RegisterIntclrFieldTakedataintclrMask  = 0x1
)

func (r *RegisterIntclrType) SetTakedataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTakedataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTakedataintclrMask)
	}
}

const (
	RegisterIntclrFieldPutdataintclrShift = 1
	RegisterIntclrFieldPutdataintclrMask  = 0x2
)

func (r *RegisterIntclrType) SetPutdataintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPutdataintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPutdataintclrMask)
	}
}

const (
	RegisterIntclrFieldRxwfullintclrShift = 2
	RegisterIntclrFieldRxwfullintclrMask  = 0x4
)

func (r *RegisterIntclrType) SetRxwfullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxwfullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxwfullintclrMask)
	}
}

const (
	RegisterIntclrFieldRxremptyintclrShift = 3
	RegisterIntclrFieldRxremptyintclrMask  = 0x8
)

func (r *RegisterIntclrType) SetRxremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldTxwfullintclrShift = 4
	RegisterIntclrFieldTxwfullintclrMask  = 0x10
)

func (r *RegisterIntclrType) SetTxwfullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxwfullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxwfullintclrMask)
	}
}

const (
	RegisterIntclrFieldTxremptyintclrShift = 5
	RegisterIntclrFieldTxremptyintclrMask  = 0x20
)

func (r *RegisterIntclrType) SetTxremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldRxhungintclrShift = 6
	RegisterIntclrFieldRxhungintclrMask  = 0x40
)

func (r *RegisterIntclrType) SetRxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldTxhungintclrShift = 7
	RegisterIntclrFieldTxhungintclrMask  = 0x80
)

func (r *RegisterIntclrType) SetTxhungintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxhungintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxhungintclrMask)
	}
}

const (
	RegisterIntclrFieldIndoneintclrShift = 8
	RegisterIntclrFieldIndoneintclrMask  = 0x100
)

func (r *RegisterIntclrType) SetIndoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndoneintclrMask)
	}
}

const (
	RegisterIntclrFieldInsuceofintclrShift = 9
	RegisterIntclrFieldInsuceofintclrMask  = 0x200
)

func (r *RegisterIntclrType) SetInsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInsuceofintclrMask)
	}
}

const (
	RegisterIntclrFieldInerreofintclrShift = 10
	RegisterIntclrFieldInerreofintclrMask  = 0x400
)

func (r *RegisterIntclrType) SetInerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldInerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldInerreofintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdoneintclrShift = 11
	RegisterIntclrFieldOutdoneintclrMask  = 0x800
)

func (r *RegisterIntclrType) SetOutdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldOuteofintclrShift = 12
	RegisterIntclrFieldOuteofintclrMask  = 0x1000
)

func (r *RegisterIntclrType) SetOuteofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuteofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuteofintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscrerrintclrShift = 13
	RegisterIntclrFieldIndscrerrintclrMask  = 0x2000
)

func (r *RegisterIntclrType) SetIndscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldOutdscrerrintclrShift = 14
	RegisterIntclrFieldOutdscrerrintclrMask  = 0x4000
)

func (r *RegisterIntclrType) SetOutdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOutdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOutdscrerrintclrMask)
	}
}

const (
	RegisterIntclrFieldIndscremptyintclrShift = 15
	RegisterIntclrFieldIndscremptyintclrMask  = 0x8000
)

func (r *RegisterIntclrType) SetIndscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldIndscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldIndscremptyintclrMask)
	}
}

const (
	RegisterIntclrFieldOuttotaleofintclrShift = 16
	RegisterIntclrFieldOuttotaleofintclrMask  = 0x10000
)

func (r *RegisterIntclrType) SetOuttotaleofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOuttotaleofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOuttotaleofintclrMask)
	}
}

type RegisterTimingType uint32

func (r *RegisterTimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimingFieldTxbckindelayShift = 0
	RegisterTimingFieldTxbckindelayMask  = 0x3
)

func (r *RegisterTimingType) GetTxbckindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckindelayMask) >> RegisterTimingFieldTxbckindelayShift)
}

func (r *RegisterTimingType) SetTxbckindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckindelayMask)|(uint32(value)<<RegisterTimingFieldTxbckindelayShift))
}

const (
	RegisterTimingFieldTxwsindelayShift = 2
	RegisterTimingFieldTxwsindelayMask  = 0xc
)

func (r *RegisterTimingType) GetTxwsindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxwsindelayMask) >> RegisterTimingFieldTxwsindelayShift)
}

func (r *RegisterTimingType) SetTxwsindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxwsindelayMask)|(uint32(value)<<RegisterTimingFieldTxwsindelayShift))
}

const (
	RegisterTimingFieldRxbckindelayShift = 4
	RegisterTimingFieldRxbckindelayMask  = 0x30
)

func (r *RegisterTimingType) GetRxbckindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxbckindelayMask) >> RegisterTimingFieldRxbckindelayShift)
}

func (r *RegisterTimingType) SetRxbckindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxbckindelayMask)|(uint32(value)<<RegisterTimingFieldRxbckindelayShift))
}

const (
	RegisterTimingFieldRxwsindelayShift = 6
	RegisterTimingFieldRxwsindelayMask  = 0xc0
)

func (r *RegisterTimingType) GetRxwsindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxwsindelayMask) >> RegisterTimingFieldRxwsindelayShift)
}

func (r *RegisterTimingType) SetRxwsindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxwsindelayMask)|(uint32(value)<<RegisterTimingFieldRxwsindelayShift))
}

const (
	RegisterTimingFieldRxsdindelayShift = 8
	RegisterTimingFieldRxsdindelayMask  = 0x300
)

func (r *RegisterTimingType) GetRxsdindelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxsdindelayMask) >> RegisterTimingFieldRxsdindelayShift)
}

func (r *RegisterTimingType) SetRxsdindelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxsdindelayMask)|(uint32(value)<<RegisterTimingFieldRxsdindelayShift))
}

const (
	RegisterTimingFieldTxbckoutdelayShift = 10
	RegisterTimingFieldTxbckoutdelayMask  = 0xc00
)

func (r *RegisterTimingType) GetTxbckoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckoutdelayMask) >> RegisterTimingFieldTxbckoutdelayShift)
}

func (r *RegisterTimingType) SetTxbckoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxbckoutdelayShift))
}

const (
	RegisterTimingFieldTxwsoutdelayShift = 12
	RegisterTimingFieldTxwsoutdelayMask  = 0x3000
)

func (r *RegisterTimingType) GetTxwsoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxwsoutdelayMask) >> RegisterTimingFieldTxwsoutdelayShift)
}

func (r *RegisterTimingType) SetTxwsoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxwsoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxwsoutdelayShift))
}

const (
	RegisterTimingFieldTxsdoutdelayShift = 14
	RegisterTimingFieldTxsdoutdelayMask  = 0xc000
)

func (r *RegisterTimingType) GetTxsdoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxsdoutdelayMask) >> RegisterTimingFieldTxsdoutdelayShift)
}

func (r *RegisterTimingType) SetTxsdoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxsdoutdelayMask)|(uint32(value)<<RegisterTimingFieldTxsdoutdelayShift))
}

const (
	RegisterTimingFieldRxwsoutdelayShift = 16
	RegisterTimingFieldRxwsoutdelayMask  = 0x30000
)

func (r *RegisterTimingType) GetRxwsoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxwsoutdelayMask) >> RegisterTimingFieldRxwsoutdelayShift)
}

func (r *RegisterTimingType) SetRxwsoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxwsoutdelayMask)|(uint32(value)<<RegisterTimingFieldRxwsoutdelayShift))
}

const (
	RegisterTimingFieldRxbckoutdelayShift = 18
	RegisterTimingFieldRxbckoutdelayMask  = 0xc0000
)

func (r *RegisterTimingType) GetRxbckoutdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxbckoutdelayMask) >> RegisterTimingFieldRxbckoutdelayShift)
}

func (r *RegisterTimingType) SetRxbckoutdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxbckoutdelayMask)|(uint32(value)<<RegisterTimingFieldRxbckoutdelayShift))
}

const (
	RegisterTimingFieldTxdsyncswShift = 20
	RegisterTimingFieldTxdsyncswMask  = 0x100000
)

func (r *RegisterTimingType) GetTxdsyncsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxdsyncswMask) != 0
}

func (r *RegisterTimingType) SetTxdsyncsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldTxdsyncswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxdsyncswMask)
	}
}

const (
	RegisterTimingFieldRxdsyncswShift = 21
	RegisterTimingFieldRxdsyncswMask  = 0x200000
)

func (r *RegisterTimingType) GetRxdsyncsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRxdsyncswMask) != 0
}

func (r *RegisterTimingType) SetRxdsyncsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldRxdsyncswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRxdsyncswMask)
	}
}

const (
	RegisterTimingFieldDataenabledelayShift = 22
	RegisterTimingFieldDataenabledelayMask  = 0xc00000
)

func (r *RegisterTimingType) GetDataenabledelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldDataenabledelayMask) >> RegisterTimingFieldDataenabledelayShift)
}

func (r *RegisterTimingType) SetDataenabledelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldDataenabledelayMask)|(uint32(value)<<RegisterTimingFieldDataenabledelayShift))
}

const (
	RegisterTimingFieldTxbckininvShift = 24
	RegisterTimingFieldTxbckininvMask  = 0x1000000
)

func (r *RegisterTimingType) GetTxbckininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldTxbckininvMask) != 0
}

func (r *RegisterTimingType) SetTxbckininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimingFieldTxbckininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldTxbckininvMask)
	}
}

type RegisterFifoconfType uint32

func (r *RegisterFifoconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifoconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifoconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifoconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifoconfFieldRxdatanumShift = 0
	RegisterFifoconfFieldRxdatanumMask  = 0x3f
)

func (r *RegisterFifoconfType) GetRxdatanum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxdatanumMask) >> RegisterFifoconfFieldRxdatanumShift)
}

func (r *RegisterFifoconfType) SetRxdatanum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxdatanumMask)|(uint32(value)<<RegisterFifoconfFieldRxdatanumShift))
}

const (
	RegisterFifoconfFieldTxdatanumShift = 6
	RegisterFifoconfFieldTxdatanumMask  = 0xfc0
)

func (r *RegisterFifoconfType) GetTxdatanum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxdatanumMask) >> RegisterFifoconfFieldTxdatanumShift)
}

func (r *RegisterFifoconfType) SetTxdatanum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxdatanumMask)|(uint32(value)<<RegisterFifoconfFieldTxdatanumShift))
}

const (
	RegisterFifoconfFieldDscrenShift = 12
	RegisterFifoconfFieldDscrenMask  = 0x1000
)

func (r *RegisterFifoconfType) GetDscren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldDscrenMask) != 0
}

func (r *RegisterFifoconfType) SetDscren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldDscrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldDscrenMask)
	}
}

const (
	RegisterFifoconfFieldTxfifomodShift = 13
	RegisterFifoconfFieldTxfifomodMask  = 0xe000
)

func (r *RegisterFifoconfType) GetTxfifomod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifomodMask) >> RegisterFifoconfFieldTxfifomodShift)
}

func (r *RegisterFifoconfType) SetTxfifomod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifomodMask)|(uint32(value)<<RegisterFifoconfFieldTxfifomodShift))
}

const (
	RegisterFifoconfFieldRxfifomodShift = 16
	RegisterFifoconfFieldRxfifomodMask  = 0x70000
)

func (r *RegisterFifoconfType) GetRxfifomod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifomodMask) >> RegisterFifoconfFieldRxfifomodShift)
}

func (r *RegisterFifoconfType) SetRxfifomod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifomodMask)|(uint32(value)<<RegisterFifoconfFieldRxfifomodShift))
}

const (
	RegisterFifoconfFieldTxfifomodforceenShift = 19
	RegisterFifoconfFieldTxfifomodforceenMask  = 0x80000
)

func (r *RegisterFifoconfType) GetTxfifomodforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldTxfifomodforceenMask) != 0
}

func (r *RegisterFifoconfType) SetTxfifomodforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldTxfifomodforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldTxfifomodforceenMask)
	}
}

const (
	RegisterFifoconfFieldRxfifomodforceenShift = 20
	RegisterFifoconfFieldRxfifomodforceenMask  = 0x100000
)

func (r *RegisterFifoconfType) GetRxfifomodforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoconfFieldRxfifomodforceenMask) != 0
}

func (r *RegisterFifoconfType) SetRxfifomodforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFifoconfFieldRxfifomodforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFifoconfFieldRxfifomodforceenMask)
	}
}

type RegisterRxeofnumType uint32

func (r *RegisterRxeofnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxeofnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxeofnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxeofnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxeofnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxeofnumFieldRxeofnumShift = 0
	RegisterRxeofnumFieldRxeofnumMask  = 0xffffffff
)

func (r *RegisterRxeofnumType) GetRxeofnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxeofnumFieldRxeofnumMask) >> RegisterRxeofnumFieldRxeofnumShift)
}

func (r *RegisterRxeofnumType) SetRxeofnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxeofnumFieldRxeofnumMask)|(uint32(value)<<RegisterRxeofnumFieldRxeofnumShift))
}

type RegisterConfsigledataType uint32

func (r *RegisterConfsigledataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfsigledataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfsigledataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfsigledataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfsigledataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfsigledataFieldSigledataShift = 0
	RegisterConfsigledataFieldSigledataMask  = 0xffffffff
)

func (r *RegisterConfsigledataType) GetSigledata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterConfsigledataFieldSigledataMask) >> RegisterConfsigledataFieldSigledataShift)
}

func (r *RegisterConfsigledataType) SetSigledata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfsigledataFieldSigledataMask)|(uint32(value)<<RegisterConfsigledataFieldSigledataShift))
}

type RegisterConfchanType uint32

func (r *RegisterConfchanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfchanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfchanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfchanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfchanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfchanFieldTxchanmodShift = 0
	RegisterConfchanFieldTxchanmodMask  = 0x7
)

func (r *RegisterConfchanType) GetTxchanmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfchanFieldTxchanmodMask) >> RegisterConfchanFieldTxchanmodShift)
}

func (r *RegisterConfchanType) SetTxchanmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfchanFieldTxchanmodMask)|(uint32(value)<<RegisterConfchanFieldTxchanmodShift))
}

const (
	RegisterConfchanFieldRxchanmodShift = 3
	RegisterConfchanFieldRxchanmodMask  = 0x18
)

func (r *RegisterConfchanType) GetRxchanmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfchanFieldRxchanmodMask) >> RegisterConfchanFieldRxchanmodShift)
}

func (r *RegisterConfchanType) SetRxchanmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfchanFieldRxchanmodMask)|(uint32(value)<<RegisterConfchanFieldRxchanmodShift))
}

type RegisterOutlinkType uint32

func (r *RegisterOutlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkFieldOutlinkaddrShift = 0
	RegisterOutlinkFieldOutlinkaddrMask  = 0xfffff
)

func (r *RegisterOutlinkType) GetOutlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkaddrMask) >> RegisterOutlinkFieldOutlinkaddrShift)
}

func (r *RegisterOutlinkType) SetOutlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkaddrMask)|(uint32(value)<<RegisterOutlinkFieldOutlinkaddrShift))
}

const (
	RegisterOutlinkFieldOutlinkstopShift = 28
	RegisterOutlinkFieldOutlinkstopMask  = 0x10000000
)

func (r *RegisterOutlinkType) GetOutlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkstopMask) != 0
}

func (r *RegisterOutlinkType) SetOutlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkstopMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkstartShift = 29
	RegisterOutlinkFieldOutlinkstartMask  = 0x20000000
)

func (r *RegisterOutlinkType) GetOutlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkstartMask) != 0
}

func (r *RegisterOutlinkType) SetOutlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkstartMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkrestartShift = 30
	RegisterOutlinkFieldOutlinkrestartMask  = 0x40000000
)

func (r *RegisterOutlinkType) GetOutlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkrestartMask) != 0
}

func (r *RegisterOutlinkType) SetOutlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkFieldOutlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkFieldOutlinkrestartMask)
	}
}

const (
	RegisterOutlinkFieldOutlinkparkShift = 31
	RegisterOutlinkFieldOutlinkparkMask  = 0x80000000
)

func (r *RegisterOutlinkType) GetOutlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkFieldOutlinkparkMask) != 0
}

type RegisterInlinkType uint32

func (r *RegisterInlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkFieldInlinkaddrShift = 0
	RegisterInlinkFieldInlinkaddrMask  = 0xfffff
)

func (r *RegisterInlinkType) GetInlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkaddrMask) >> RegisterInlinkFieldInlinkaddrShift)
}

func (r *RegisterInlinkType) SetInlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkaddrMask)|(uint32(value)<<RegisterInlinkFieldInlinkaddrShift))
}

const (
	RegisterInlinkFieldInlinkstopShift = 28
	RegisterInlinkFieldInlinkstopMask  = 0x10000000
)

func (r *RegisterInlinkType) GetInlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkstopMask) != 0
}

func (r *RegisterInlinkType) SetInlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkstopMask)
	}
}

const (
	RegisterInlinkFieldInlinkstartShift = 29
	RegisterInlinkFieldInlinkstartMask  = 0x20000000
)

func (r *RegisterInlinkType) GetInlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkstartMask) != 0
}

func (r *RegisterInlinkType) SetInlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkstartMask)
	}
}

const (
	RegisterInlinkFieldInlinkrestartShift = 30
	RegisterInlinkFieldInlinkrestartMask  = 0x40000000
)

func (r *RegisterInlinkType) GetInlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkrestartMask) != 0
}

func (r *RegisterInlinkType) SetInlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkFieldInlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkFieldInlinkrestartMask)
	}
}

const (
	RegisterInlinkFieldInlinkparkShift = 31
	RegisterInlinkFieldInlinkparkMask  = 0x80000000
)

func (r *RegisterInlinkType) GetInlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkFieldInlinkparkMask) != 0
}

type RegisterOuteofdesaddrType uint32

func (r *RegisterOuteofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofdesaddrFieldOuteofdesaddrShift = 0
	RegisterOuteofdesaddrFieldOuteofdesaddrMask  = 0xffffffff
)

func (r *RegisterOuteofdesaddrType) GetOuteofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofdesaddrFieldOuteofdesaddrMask) >> RegisterOuteofdesaddrFieldOuteofdesaddrShift)
}

type RegisterIneofdesaddrType uint32

func (r *RegisterIneofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIneofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIneofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIneofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIneofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIneofdesaddrFieldInsuceofdesaddrShift = 0
	RegisterIneofdesaddrFieldInsuceofdesaddrMask  = 0xffffffff
)

func (r *RegisterIneofdesaddrType) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIneofdesaddrFieldInsuceofdesaddrMask) >> RegisterIneofdesaddrFieldInsuceofdesaddrShift)
}

type RegisterOuteofbfrdesaddrType uint32

func (r *RegisterOuteofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrMask  = 0xffffffff
)

func (r *RegisterOuteofbfrdesaddrType) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrFieldOuteofbfrdesaddrShift)
}

type RegisterAhbtestType uint32

func (r *RegisterAhbtestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbtestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbtestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbtestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbtestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbtestFieldAhbtestmodeShift = 0
	RegisterAhbtestFieldAhbtestmodeMask  = 0x7
)

func (r *RegisterAhbtestType) GetAhbtestmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestmodeMask) >> RegisterAhbtestFieldAhbtestmodeShift)
}

func (r *RegisterAhbtestType) SetAhbtestmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestmodeMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestmodeShift))
}

const (
	RegisterAhbtestFieldAhbtestaddrShift = 4
	RegisterAhbtestFieldAhbtestaddrMask  = 0x30
)

func (r *RegisterAhbtestType) GetAhbtestaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestaddrMask) >> RegisterAhbtestFieldAhbtestaddrShift)
}

func (r *RegisterAhbtestType) SetAhbtestaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestaddrMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestaddrShift))
}

type RegisterInlinkdscrType uint32

func (r *RegisterInlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrFieldInlinkdscrShift = 0
	RegisterInlinkdscrFieldInlinkdscrMask  = 0xffffffff
)

func (r *RegisterInlinkdscrType) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrFieldInlinkdscrMask) >> RegisterInlinkdscrFieldInlinkdscrShift)
}

type RegisterInlinkdscrbf0Type uint32

func (r *RegisterInlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf0FieldInlinkdscrbf0Shift = 0
	RegisterInlinkdscrbf0FieldInlinkdscrbf0Mask  = 0xffffffff
)

func (r *RegisterInlinkdscrbf0Type) GetInlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf0FieldInlinkdscrbf0Mask) >> RegisterInlinkdscrbf0FieldInlinkdscrbf0Shift)
}

type RegisterInlinkdscrbf1Type uint32

func (r *RegisterInlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkdscrbf1FieldInlinkdscrbf1Shift = 0
	RegisterInlinkdscrbf1FieldInlinkdscrbf1Mask  = 0xffffffff
)

func (r *RegisterInlinkdscrbf1Type) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkdscrbf1FieldInlinkdscrbf1Mask) >> RegisterInlinkdscrbf1FieldInlinkdscrbf1Shift)
}

type RegisterOutlinkdscrType uint32

func (r *RegisterOutlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrFieldOutlinkdscrShift = 0
	RegisterOutlinkdscrFieldOutlinkdscrMask  = 0xffffffff
)

func (r *RegisterOutlinkdscrType) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrFieldOutlinkdscrMask) >> RegisterOutlinkdscrFieldOutlinkdscrShift)
}

type RegisterOutlinkdscrbf0Type uint32

func (r *RegisterOutlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Shift = 0
	RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Mask  = 0xffffffff
)

func (r *RegisterOutlinkdscrbf0Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Mask) >> RegisterOutlinkdscrbf0FieldOutlinkdscrbf0Shift)
}

type RegisterOutlinkdscrbf1Type uint32

func (r *RegisterOutlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Shift = 0
	RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Mask  = 0xffffffff
)

func (r *RegisterOutlinkdscrbf1Type) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Mask) >> RegisterOutlinkdscrbf1FieldOutlinkdscrbf1Shift)
}

type RegisterLcconfType uint32

func (r *RegisterLcconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcconfFieldInrstShift = 0
	RegisterLcconfFieldInrstMask  = 0x1
)

func (r *RegisterLcconfType) GetInrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldInrstMask) != 0
}

func (r *RegisterLcconfType) SetInrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldInrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldInrstMask)
	}
}

const (
	RegisterLcconfFieldOutrstShift = 1
	RegisterLcconfFieldOutrstMask  = 0x2
)

func (r *RegisterLcconfType) GetOutrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutrstMask) != 0
}

func (r *RegisterLcconfType) SetOutrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutrstMask)
	}
}

const (
	RegisterLcconfFieldAhbmfiforstShift = 2
	RegisterLcconfFieldAhbmfiforstMask  = 0x4
)

func (r *RegisterLcconfType) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldAhbmfiforstMask) != 0
}

func (r *RegisterLcconfType) SetAhbmfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldAhbmfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldAhbmfiforstMask)
	}
}

const (
	RegisterLcconfFieldAhbmrstShift = 3
	RegisterLcconfFieldAhbmrstMask  = 0x8
)

func (r *RegisterLcconfType) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldAhbmrstMask) != 0
}

func (r *RegisterLcconfType) SetAhbmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldAhbmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldAhbmrstMask)
	}
}

const (
	RegisterLcconfFieldOutlooptestShift = 4
	RegisterLcconfFieldOutlooptestMask  = 0x10
)

func (r *RegisterLcconfType) GetOutlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutlooptestMask) != 0
}

func (r *RegisterLcconfType) SetOutlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutlooptestMask)
	}
}

const (
	RegisterLcconfFieldInlooptestShift = 5
	RegisterLcconfFieldInlooptestMask  = 0x20
)

func (r *RegisterLcconfType) GetInlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldInlooptestMask) != 0
}

func (r *RegisterLcconfType) SetInlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldInlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldInlooptestMask)
	}
}

const (
	RegisterLcconfFieldOutautowrbackShift = 6
	RegisterLcconfFieldOutautowrbackMask  = 0x40
)

func (r *RegisterLcconfType) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutautowrbackMask) != 0
}

func (r *RegisterLcconfType) SetOutautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutautowrbackMask)
	}
}

const (
	RegisterLcconfFieldOutnorestartclrShift = 7
	RegisterLcconfFieldOutnorestartclrMask  = 0x80
)

func (r *RegisterLcconfType) GetOutnorestartclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutnorestartclrMask) != 0
}

func (r *RegisterLcconfType) SetOutnorestartclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutnorestartclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutnorestartclrMask)
	}
}

const (
	RegisterLcconfFieldOuteofmodeShift = 8
	RegisterLcconfFieldOuteofmodeMask  = 0x100
)

func (r *RegisterLcconfType) GetOuteofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOuteofmodeMask) != 0
}

func (r *RegisterLcconfType) SetOuteofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOuteofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOuteofmodeMask)
	}
}

const (
	RegisterLcconfFieldOutdscrburstenShift = 9
	RegisterLcconfFieldOutdscrburstenMask  = 0x200
)

func (r *RegisterLcconfType) GetOutdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutdscrburstenMask) != 0
}

func (r *RegisterLcconfType) SetOutdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutdscrburstenMask)
	}
}

const (
	RegisterLcconfFieldIndscrburstenShift = 10
	RegisterLcconfFieldIndscrburstenMask  = 0x400
)

func (r *RegisterLcconfType) GetIndscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldIndscrburstenMask) != 0
}

func (r *RegisterLcconfType) SetIndscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldIndscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldIndscrburstenMask)
	}
}

const (
	RegisterLcconfFieldOutdataburstenShift = 11
	RegisterLcconfFieldOutdataburstenMask  = 0x800
)

func (r *RegisterLcconfType) GetOutdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldOutdataburstenMask) != 0
}

func (r *RegisterLcconfType) SetOutdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldOutdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldOutdataburstenMask)
	}
}

const (
	RegisterLcconfFieldCheckownerShift = 12
	RegisterLcconfFieldCheckownerMask  = 0x1000
)

func (r *RegisterLcconfType) GetCheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldCheckownerMask) != 0
}

func (r *RegisterLcconfType) SetCheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldCheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldCheckownerMask)
	}
}

const (
	RegisterLcconfFieldMemtransenShift = 13
	RegisterLcconfFieldMemtransenMask  = 0x2000
)

func (r *RegisterLcconfType) GetMemtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLcconfFieldMemtransenMask) != 0
}

func (r *RegisterLcconfType) SetMemtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLcconfFieldMemtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLcconfFieldMemtransenMask)
	}
}

type RegisterOutfifopushType uint32

func (r *RegisterOutfifopushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifopushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifopushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifopushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifopushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifopushFieldOutfifowdataShift = 0
	RegisterOutfifopushFieldOutfifowdataMask  = 0x1ff
)

func (r *RegisterOutfifopushType) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifopushFieldOutfifowdataMask) >> RegisterOutfifopushFieldOutfifowdataShift)
}

func (r *RegisterOutfifopushType) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutfifopushFieldOutfifowdataMask)|(uint32(value)<<RegisterOutfifopushFieldOutfifowdataShift))
}

const (
	RegisterOutfifopushFieldOutfifopushShift = 16
	RegisterOutfifopushFieldOutfifopushMask  = 0x10000
)

func (r *RegisterOutfifopushType) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifopushFieldOutfifopushMask) != 0
}

func (r *RegisterOutfifopushType) SetOutfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutfifopushFieldOutfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutfifopushFieldOutfifopushMask)
	}
}

type RegisterInfifopopType uint32

func (r *RegisterInfifopopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifopopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifopopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifopopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifopopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifopopFieldInfifordataShift = 0
	RegisterInfifopopFieldInfifordataMask  = 0xfff
)

func (r *RegisterInfifopopType) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInfifopopFieldInfifordataMask) >> RegisterInfifopopFieldInfifordataShift)
}

const (
	RegisterInfifopopFieldInfifopopShift = 16
	RegisterInfifopopFieldInfifopopMask  = 0x10000
)

func (r *RegisterInfifopopType) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifopopFieldInfifopopMask) != 0
}

func (r *RegisterInfifopopType) SetInfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInfifopopFieldInfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInfifopopFieldInfifopopMask)
	}
}

type RegisterLcstate0Type uint32

func (r *RegisterLcstate0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcstate0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcstate0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcstate0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcstate0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcstate0FieldLcstate0Shift = 0
	RegisterLcstate0FieldLcstate0Mask  = 0xffffffff
)

func (r *RegisterLcstate0Type) GetLcstate0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate0FieldLcstate0Mask) >> RegisterLcstate0FieldLcstate0Shift)
}

type RegisterLcstate1Type uint32

func (r *RegisterLcstate1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcstate1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcstate1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcstate1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcstate1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcstate1FieldLcstate1Shift = 0
	RegisterLcstate1FieldLcstate1Mask  = 0xffffffff
)

func (r *RegisterLcstate1Type) GetLcstate1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLcstate1FieldLcstate1Mask) >> RegisterLcstate1FieldLcstate1Shift)
}

type RegisterLchungconfType uint32

func (r *RegisterLchungconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLchungconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLchungconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLchungconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLchungconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLchungconfFieldLcfifotimeoutShift = 0
	RegisterLchungconfFieldLcfifotimeoutMask  = 0xff
)

func (r *RegisterLchungconfType) GetLcfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutMask) >> RegisterLchungconfFieldLcfifotimeoutShift)
}

func (r *RegisterLchungconfType) SetLcfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutshiftShift = 8
	RegisterLchungconfFieldLcfifotimeoutshiftMask  = 0x700
)

func (r *RegisterLchungconfType) GetLcfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutshiftMask) >> RegisterLchungconfFieldLcfifotimeoutshiftShift)
}

func (r *RegisterLchungconfType) SetLcfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutshiftMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutshiftShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutenaShift = 11
	RegisterLchungconfFieldLcfifotimeoutenaMask  = 0x800
)

func (r *RegisterLchungconfType) GetLcfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutenaMask) != 0
}

func (r *RegisterLchungconfType) SetLcfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLchungconfFieldLcfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutenaMask)
	}
}

type RegisterCvsdconf0Type uint32

func (r *RegisterCvsdconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCvsdconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCvsdconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCvsdconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCvsdconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCvsdconf0FieldCvsdymaxShift = 0
	RegisterCvsdconf0FieldCvsdymaxMask  = 0xffff
)

func (r *RegisterCvsdconf0Type) GetCvsdymax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf0FieldCvsdymaxMask) >> RegisterCvsdconf0FieldCvsdymaxShift)
}

func (r *RegisterCvsdconf0Type) SetCvsdymax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf0FieldCvsdymaxMask)|(uint32(value)<<RegisterCvsdconf0FieldCvsdymaxShift))
}

const (
	RegisterCvsdconf0FieldCvsdyminShift = 16
	RegisterCvsdconf0FieldCvsdyminMask  = 0xffff0000
)

func (r *RegisterCvsdconf0Type) GetCvsdymin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf0FieldCvsdyminMask) >> RegisterCvsdconf0FieldCvsdyminShift)
}

func (r *RegisterCvsdconf0Type) SetCvsdymin(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf0FieldCvsdyminMask)|(uint32(value)<<RegisterCvsdconf0FieldCvsdyminShift))
}

type RegisterCvsdconf1Type uint32

func (r *RegisterCvsdconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCvsdconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCvsdconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCvsdconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCvsdconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCvsdconf1FieldCvsdsigmamaxShift = 0
	RegisterCvsdconf1FieldCvsdsigmamaxMask  = 0xffff
)

func (r *RegisterCvsdconf1Type) GetCvsdsigmamax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf1FieldCvsdsigmamaxMask) >> RegisterCvsdconf1FieldCvsdsigmamaxShift)
}

func (r *RegisterCvsdconf1Type) SetCvsdsigmamax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf1FieldCvsdsigmamaxMask)|(uint32(value)<<RegisterCvsdconf1FieldCvsdsigmamaxShift))
}

const (
	RegisterCvsdconf1FieldCvsdsigmaminShift = 16
	RegisterCvsdconf1FieldCvsdsigmaminMask  = 0xffff0000
)

func (r *RegisterCvsdconf1Type) GetCvsdsigmamin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf1FieldCvsdsigmaminMask) >> RegisterCvsdconf1FieldCvsdsigmaminShift)
}

func (r *RegisterCvsdconf1Type) SetCvsdsigmamin(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf1FieldCvsdsigmaminMask)|(uint32(value)<<RegisterCvsdconf1FieldCvsdsigmaminShift))
}

type RegisterCvsdconf2Type uint32

func (r *RegisterCvsdconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCvsdconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCvsdconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCvsdconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCvsdconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCvsdconf2FieldCvsdkShift = 0
	RegisterCvsdconf2FieldCvsdkMask  = 0x7
)

func (r *RegisterCvsdconf2Type) GetCvsdk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf2FieldCvsdkMask) >> RegisterCvsdconf2FieldCvsdkShift)
}

func (r *RegisterCvsdconf2Type) SetCvsdk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf2FieldCvsdkMask)|(uint32(value)<<RegisterCvsdconf2FieldCvsdkShift))
}

const (
	RegisterCvsdconf2FieldCvsdjShift = 3
	RegisterCvsdconf2FieldCvsdjMask  = 0x38
)

func (r *RegisterCvsdconf2Type) GetCvsdj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf2FieldCvsdjMask) >> RegisterCvsdconf2FieldCvsdjShift)
}

func (r *RegisterCvsdconf2Type) SetCvsdj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf2FieldCvsdjMask)|(uint32(value)<<RegisterCvsdconf2FieldCvsdjShift))
}

const (
	RegisterCvsdconf2FieldCvsdbetaShift = 6
	RegisterCvsdconf2FieldCvsdbetaMask  = 0xffc0
)

func (r *RegisterCvsdconf2Type) GetCvsdbeta() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf2FieldCvsdbetaMask) >> RegisterCvsdconf2FieldCvsdbetaShift)
}

func (r *RegisterCvsdconf2Type) SetCvsdbeta(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf2FieldCvsdbetaMask)|(uint32(value)<<RegisterCvsdconf2FieldCvsdbetaShift))
}

const (
	RegisterCvsdconf2FieldCvsdhShift = 16
	RegisterCvsdconf2FieldCvsdhMask  = 0x70000
)

func (r *RegisterCvsdconf2Type) GetCvsdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCvsdconf2FieldCvsdhMask) >> RegisterCvsdconf2FieldCvsdhShift)
}

func (r *RegisterCvsdconf2Type) SetCvsdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCvsdconf2FieldCvsdhMask)|(uint32(value)<<RegisterCvsdconf2FieldCvsdhShift))
}

type RegisterPlcconf0Type uint32

func (r *RegisterPlcconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlcconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlcconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlcconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlcconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlcconf0FieldGoodpackmaxShift = 0
	RegisterPlcconf0FieldGoodpackmaxMask  = 0x3f
)

func (r *RegisterPlcconf0Type) GetGoodpackmax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldGoodpackmaxMask) >> RegisterPlcconf0FieldGoodpackmaxShift)
}

func (r *RegisterPlcconf0Type) SetGoodpackmax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldGoodpackmaxMask)|(uint32(value)<<RegisterPlcconf0FieldGoodpackmaxShift))
}

const (
	RegisterPlcconf0FieldNerrsegShift = 6
	RegisterPlcconf0FieldNerrsegMask  = 0x1c0
)

func (r *RegisterPlcconf0Type) GetNerrseg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldNerrsegMask) >> RegisterPlcconf0FieldNerrsegShift)
}

func (r *RegisterPlcconf0Type) SetNerrseg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldNerrsegMask)|(uint32(value)<<RegisterPlcconf0FieldNerrsegShift))
}

const (
	RegisterPlcconf0FieldShiftrateShift = 9
	RegisterPlcconf0FieldShiftrateMask  = 0xe00
)

func (r *RegisterPlcconf0Type) GetShiftrate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldShiftrateMask) >> RegisterPlcconf0FieldShiftrateShift)
}

func (r *RegisterPlcconf0Type) SetShiftrate(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldShiftrateMask)|(uint32(value)<<RegisterPlcconf0FieldShiftrateShift))
}

const (
	RegisterPlcconf0FieldMaxslidesampleShift = 12
	RegisterPlcconf0FieldMaxslidesampleMask  = 0xff000
)

func (r *RegisterPlcconf0Type) GetMaxslidesample() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldMaxslidesampleMask) >> RegisterPlcconf0FieldMaxslidesampleShift)
}

func (r *RegisterPlcconf0Type) SetMaxslidesample(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldMaxslidesampleMask)|(uint32(value)<<RegisterPlcconf0FieldMaxslidesampleShift))
}

const (
	RegisterPlcconf0FieldPacklen8kShift = 20
	RegisterPlcconf0FieldPacklen8kMask  = 0x1f00000
)

func (r *RegisterPlcconf0Type) GetPacklen8k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldPacklen8kMask) >> RegisterPlcconf0FieldPacklen8kShift)
}

func (r *RegisterPlcconf0Type) SetPacklen8k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldPacklen8kMask)|(uint32(value)<<RegisterPlcconf0FieldPacklen8kShift))
}

const (
	RegisterPlcconf0FieldNminerrShift = 25
	RegisterPlcconf0FieldNminerrMask  = 0xe000000
)

func (r *RegisterPlcconf0Type) GetNminerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf0FieldNminerrMask) >> RegisterPlcconf0FieldNminerrShift)
}

func (r *RegisterPlcconf0Type) SetNminerr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf0FieldNminerrMask)|(uint32(value)<<RegisterPlcconf0FieldNminerrShift))
}

type RegisterPlcconf1Type uint32

func (r *RegisterPlcconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlcconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlcconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlcconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlcconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlcconf1FieldBadcefattenparaShift = 0
	RegisterPlcconf1FieldBadcefattenparaMask  = 0xff
)

func (r *RegisterPlcconf1Type) GetBadcefattenpara() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf1FieldBadcefattenparaMask) >> RegisterPlcconf1FieldBadcefattenparaShift)
}

func (r *RegisterPlcconf1Type) SetBadcefattenpara(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf1FieldBadcefattenparaMask)|(uint32(value)<<RegisterPlcconf1FieldBadcefattenparaShift))
}

const (
	RegisterPlcconf1FieldBadcefattenparashiftShift = 8
	RegisterPlcconf1FieldBadcefattenparashiftMask  = 0xf00
)

func (r *RegisterPlcconf1Type) GetBadcefattenparashift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf1FieldBadcefattenparashiftMask) >> RegisterPlcconf1FieldBadcefattenparashiftShift)
}

func (r *RegisterPlcconf1Type) SetBadcefattenparashift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf1FieldBadcefattenparashiftMask)|(uint32(value)<<RegisterPlcconf1FieldBadcefattenparashiftShift))
}

const (
	RegisterPlcconf1FieldBadolawin2parashiftShift = 12
	RegisterPlcconf1FieldBadolawin2parashiftMask  = 0xf000
)

func (r *RegisterPlcconf1Type) GetBadolawin2parashift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf1FieldBadolawin2parashiftMask) >> RegisterPlcconf1FieldBadolawin2parashiftShift)
}

func (r *RegisterPlcconf1Type) SetBadolawin2parashift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf1FieldBadolawin2parashiftMask)|(uint32(value)<<RegisterPlcconf1FieldBadolawin2parashiftShift))
}

const (
	RegisterPlcconf1FieldBadolawin2paraShift = 16
	RegisterPlcconf1FieldBadolawin2paraMask  = 0xff0000
)

func (r *RegisterPlcconf1Type) GetBadolawin2para() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf1FieldBadolawin2paraMask) >> RegisterPlcconf1FieldBadolawin2paraShift)
}

func (r *RegisterPlcconf1Type) SetBadolawin2para(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf1FieldBadolawin2paraMask)|(uint32(value)<<RegisterPlcconf1FieldBadolawin2paraShift))
}

const (
	RegisterPlcconf1FieldSlidewinlenShift = 24
	RegisterPlcconf1FieldSlidewinlenMask  = 0xff000000
)

func (r *RegisterPlcconf1Type) GetSlidewinlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf1FieldSlidewinlenMask) >> RegisterPlcconf1FieldSlidewinlenShift)
}

func (r *RegisterPlcconf1Type) SetSlidewinlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf1FieldSlidewinlenMask)|(uint32(value)<<RegisterPlcconf1FieldSlidewinlenShift))
}

type RegisterPlcconf2Type uint32

func (r *RegisterPlcconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlcconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlcconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlcconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlcconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlcconf2FieldCvsdsegmodShift = 0
	RegisterPlcconf2FieldCvsdsegmodMask  = 0x3
)

func (r *RegisterPlcconf2Type) GetCvsdsegmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf2FieldCvsdsegmodMask) >> RegisterPlcconf2FieldCvsdsegmodShift)
}

func (r *RegisterPlcconf2Type) SetCvsdsegmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf2FieldCvsdsegmodMask)|(uint32(value)<<RegisterPlcconf2FieldCvsdsegmodShift))
}

const (
	RegisterPlcconf2FieldMinperiodShift = 2
	RegisterPlcconf2FieldMinperiodMask  = 0x7c
)

func (r *RegisterPlcconf2Type) GetMinperiod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPlcconf2FieldMinperiodMask) >> RegisterPlcconf2FieldMinperiodShift)
}

func (r *RegisterPlcconf2Type) SetMinperiod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPlcconf2FieldMinperiodMask)|(uint32(value)<<RegisterPlcconf2FieldMinperiodShift))
}

type RegisterEscoconf0Type uint32

func (r *RegisterEscoconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEscoconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEscoconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEscoconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEscoconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEscoconf0FieldEscoenShift = 0
	RegisterEscoconf0FieldEscoenMask  = 0x1
)

func (r *RegisterEscoconf0Type) GetEscoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldEscoenMask) != 0
}

func (r *RegisterEscoconf0Type) SetEscoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldEscoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldEscoenMask)
	}
}

const (
	RegisterEscoconf0FieldEscochanmodShift = 1
	RegisterEscoconf0FieldEscochanmodMask  = 0x2
)

func (r *RegisterEscoconf0Type) GetEscochanmod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldEscochanmodMask) != 0
}

func (r *RegisterEscoconf0Type) SetEscochanmod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldEscochanmodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldEscochanmodMask)
	}
}

const (
	RegisterEscoconf0FieldEscocvsddecpackerrShift = 2
	RegisterEscoconf0FieldEscocvsddecpackerrMask  = 0x4
)

func (r *RegisterEscoconf0Type) GetEscocvsddecpackerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldEscocvsddecpackerrMask) != 0
}

func (r *RegisterEscoconf0Type) SetEscocvsddecpackerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldEscocvsddecpackerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldEscocvsddecpackerrMask)
	}
}

const (
	RegisterEscoconf0FieldEscocvsdpacklen8kShift = 3
	RegisterEscoconf0FieldEscocvsdpacklen8kMask  = 0xf8
)

func (r *RegisterEscoconf0Type) GetEscocvsdpacklen8k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldEscocvsdpacklen8kMask) >> RegisterEscoconf0FieldEscocvsdpacklen8kShift)
}

func (r *RegisterEscoconf0Type) SetEscocvsdpacklen8k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldEscocvsdpacklen8kMask)|(uint32(value)<<RegisterEscoconf0FieldEscocvsdpacklen8kShift))
}

const (
	RegisterEscoconf0FieldEscocvsdinfenShift = 8
	RegisterEscoconf0FieldEscocvsdinfenMask  = 0x100
)

func (r *RegisterEscoconf0Type) GetEscocvsdinfen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldEscocvsdinfenMask) != 0
}

func (r *RegisterEscoconf0Type) SetEscocvsdinfen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldEscocvsdinfenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldEscocvsdinfenMask)
	}
}

const (
	RegisterEscoconf0FieldCvsddecstartShift = 9
	RegisterEscoconf0FieldCvsddecstartMask  = 0x200
)

func (r *RegisterEscoconf0Type) GetCvsddecstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldCvsddecstartMask) != 0
}

func (r *RegisterEscoconf0Type) SetCvsddecstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldCvsddecstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldCvsddecstartMask)
	}
}

const (
	RegisterEscoconf0FieldCvsddecresetShift = 10
	RegisterEscoconf0FieldCvsddecresetMask  = 0x400
)

func (r *RegisterEscoconf0Type) GetCvsddecreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldCvsddecresetMask) != 0
}

func (r *RegisterEscoconf0Type) SetCvsddecreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldCvsddecresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldCvsddecresetMask)
	}
}

const (
	RegisterEscoconf0FieldPlcenShift = 11
	RegisterEscoconf0FieldPlcenMask  = 0x800
)

func (r *RegisterEscoconf0Type) GetPlcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldPlcenMask) != 0
}

func (r *RegisterEscoconf0Type) SetPlcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldPlcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldPlcenMask)
	}
}

const (
	RegisterEscoconf0FieldPlc2dmaenShift = 12
	RegisterEscoconf0FieldPlc2dmaenMask  = 0x1000
)

func (r *RegisterEscoconf0Type) GetPlc2dmaen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEscoconf0FieldPlc2dmaenMask) != 0
}

func (r *RegisterEscoconf0Type) SetPlc2dmaen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEscoconf0FieldPlc2dmaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEscoconf0FieldPlc2dmaenMask)
	}
}

type RegisterScoconf0Type uint32

func (r *RegisterScoconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScoconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScoconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScoconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScoconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScoconf0FieldScowithi2senShift = 0
	RegisterScoconf0FieldScowithi2senMask  = 0x1
)

func (r *RegisterScoconf0Type) GetScowithi2sen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScoconf0FieldScowithi2senMask) != 0
}

func (r *RegisterScoconf0Type) SetScowithi2sen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScoconf0FieldScowithi2senMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScoconf0FieldScowithi2senMask)
	}
}

const (
	RegisterScoconf0FieldSconoi2senShift = 1
	RegisterScoconf0FieldSconoi2senMask  = 0x2
)

func (r *RegisterScoconf0Type) GetSconoi2sen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScoconf0FieldSconoi2senMask) != 0
}

func (r *RegisterScoconf0Type) SetSconoi2sen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScoconf0FieldSconoi2senMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScoconf0FieldSconoi2senMask)
	}
}

const (
	RegisterScoconf0FieldCvsdencstartShift = 2
	RegisterScoconf0FieldCvsdencstartMask  = 0x4
)

func (r *RegisterScoconf0Type) GetCvsdencstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScoconf0FieldCvsdencstartMask) != 0
}

func (r *RegisterScoconf0Type) SetCvsdencstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScoconf0FieldCvsdencstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScoconf0FieldCvsdencstartMask)
	}
}

const (
	RegisterScoconf0FieldCvsdencresetShift = 3
	RegisterScoconf0FieldCvsdencresetMask  = 0x8
)

func (r *RegisterScoconf0Type) GetCvsdencreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScoconf0FieldCvsdencresetMask) != 0
}

func (r *RegisterScoconf0Type) SetCvsdencreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScoconf0FieldCvsdencresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScoconf0FieldCvsdencresetMask)
	}
}

type RegisterConf1Type uint32

func (r *RegisterConf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf1FieldTxpcmconfShift = 0
	RegisterConf1FieldTxpcmconfMask  = 0x7
)

func (r *RegisterConf1Type) GetTxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxpcmconfMask) >> RegisterConf1FieldTxpcmconfShift)
}

func (r *RegisterConf1Type) SetTxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxpcmconfMask)|(uint32(value)<<RegisterConf1FieldTxpcmconfShift))
}

const (
	RegisterConf1FieldTxpcmbypassShift = 3
	RegisterConf1FieldTxpcmbypassMask  = 0x8
)

func (r *RegisterConf1Type) GetTxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxpcmbypassMask) != 0
}

func (r *RegisterConf1Type) SetTxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxpcmbypassMask)
	}
}

const (
	RegisterConf1FieldRxpcmconfShift = 4
	RegisterConf1FieldRxpcmconfMask  = 0x70
)

func (r *RegisterConf1Type) GetRxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxpcmconfMask) >> RegisterConf1FieldRxpcmconfShift)
}

func (r *RegisterConf1Type) SetRxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxpcmconfMask)|(uint32(value)<<RegisterConf1FieldRxpcmconfShift))
}

const (
	RegisterConf1FieldRxpcmbypassShift = 7
	RegisterConf1FieldRxpcmbypassMask  = 0x80
)

func (r *RegisterConf1Type) GetRxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxpcmbypassMask) != 0
}

func (r *RegisterConf1Type) SetRxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldRxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxpcmbypassMask)
	}
}

const (
	RegisterConf1FieldTxstopenShift = 8
	RegisterConf1FieldTxstopenMask  = 0x100
)

func (r *RegisterConf1Type) GetTxstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxstopenMask) != 0
}

func (r *RegisterConf1Type) SetTxstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxstopenMask)
	}
}

const (
	RegisterConf1FieldTxzerosrmenShift = 9
	RegisterConf1FieldTxzerosrmenMask  = 0x200
)

func (r *RegisterConf1Type) GetTxzerosrmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxzerosrmenMask) != 0
}

func (r *RegisterConf1Type) SetTxzerosrmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldTxzerosrmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxzerosrmenMask)
	}
}

type RegisterPdconfType uint32

func (r *RegisterPdconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdconfFieldFifoforcepdShift = 0
	RegisterPdconfFieldFifoforcepdMask  = 0x1
)

func (r *RegisterPdconfType) GetFifoforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldFifoforcepdMask) != 0
}

func (r *RegisterPdconfType) SetFifoforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldFifoforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldFifoforcepdMask)
	}
}

const (
	RegisterPdconfFieldFifoforcepuShift = 1
	RegisterPdconfFieldFifoforcepuMask  = 0x2
)

func (r *RegisterPdconfType) GetFifoforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldFifoforcepuMask) != 0
}

func (r *RegisterPdconfType) SetFifoforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldFifoforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldFifoforcepuMask)
	}
}

const (
	RegisterPdconfFieldPlcmemforcepdShift = 2
	RegisterPdconfFieldPlcmemforcepdMask  = 0x4
)

func (r *RegisterPdconfType) GetPlcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldPlcmemforcepdMask) != 0
}

func (r *RegisterPdconfType) SetPlcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldPlcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldPlcmemforcepdMask)
	}
}

const (
	RegisterPdconfFieldPlcmemforcepuShift = 3
	RegisterPdconfFieldPlcmemforcepuMask  = 0x8
)

func (r *RegisterPdconfType) GetPlcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldPlcmemforcepuMask) != 0
}

func (r *RegisterPdconfType) SetPlcmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldPlcmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldPlcmemforcepuMask)
	}
}

type RegisterConf2Type uint32

func (r *RegisterConf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf2FieldCameraenShift = 0
	RegisterConf2FieldCameraenMask  = 0x1
)

func (r *RegisterConf2Type) GetCameraen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldCameraenMask) != 0
}

func (r *RegisterConf2Type) SetCameraen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldCameraenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldCameraenMask)
	}
}

const (
	RegisterConf2FieldLcdtxwrx2enShift = 1
	RegisterConf2FieldLcdtxwrx2enMask  = 0x2
)

func (r *RegisterConf2Type) GetLcdtxwrx2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdtxwrx2enMask) != 0
}

func (r *RegisterConf2Type) SetLcdtxwrx2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdtxwrx2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdtxwrx2enMask)
	}
}

const (
	RegisterConf2FieldLcdtxsdx2enShift = 2
	RegisterConf2FieldLcdtxsdx2enMask  = 0x4
)

func (r *RegisterConf2Type) GetLcdtxsdx2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdtxsdx2enMask) != 0
}

func (r *RegisterConf2Type) SetLcdtxsdx2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdtxsdx2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdtxsdx2enMask)
	}
}

const (
	RegisterConf2FieldDataenabletestenShift = 3
	RegisterConf2FieldDataenabletestenMask  = 0x8
)

func (r *RegisterConf2Type) GetDataenabletesten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldDataenabletestenMask) != 0
}

func (r *RegisterConf2Type) SetDataenabletesten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldDataenabletestenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldDataenabletestenMask)
	}
}

const (
	RegisterConf2FieldDataenableShift = 4
	RegisterConf2FieldDataenableMask  = 0x10
)

func (r *RegisterConf2Type) GetDataenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldDataenableMask) != 0
}

func (r *RegisterConf2Type) SetDataenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldDataenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldDataenableMask)
	}
}

const (
	RegisterConf2FieldLcdenShift = 5
	RegisterConf2FieldLcdenMask  = 0x20
)

func (r *RegisterConf2Type) GetLcden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldLcdenMask) != 0
}

func (r *RegisterConf2Type) SetLcden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldLcdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldLcdenMask)
	}
}

const (
	RegisterConf2FieldExtadcstartenShift = 6
	RegisterConf2FieldExtadcstartenMask  = 0x40
)

func (r *RegisterConf2Type) GetExtadcstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldExtadcstartenMask) != 0
}

func (r *RegisterConf2Type) SetExtadcstarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldExtadcstartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldExtadcstartenMask)
	}
}

const (
	RegisterConf2FieldIntervalidenShift = 7
	RegisterConf2FieldIntervalidenMask  = 0x80
)

func (r *RegisterConf2Type) GetIntervaliden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf2FieldIntervalidenMask) != 0
}

func (r *RegisterConf2Type) SetIntervaliden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf2FieldIntervalidenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf2FieldIntervalidenMask)
	}
}

type RegisterClkmconfType uint32

func (r *RegisterClkmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkmconfFieldClkmdivnumShift = 0
	RegisterClkmconfFieldClkmdivnumMask  = 0xff
)

func (r *RegisterClkmconfType) GetClkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivnumMask) >> RegisterClkmconfFieldClkmdivnumShift)
}

func (r *RegisterClkmconfType) SetClkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivnumMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivnumShift))
}

const (
	RegisterClkmconfFieldClkmdivbShift = 8
	RegisterClkmconfFieldClkmdivbMask  = 0x3f00
)

func (r *RegisterClkmconfType) GetClkmdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivbMask) >> RegisterClkmconfFieldClkmdivbShift)
}

func (r *RegisterClkmconfType) SetClkmdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivbMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivbShift))
}

const (
	RegisterClkmconfFieldClkmdivaShift = 14
	RegisterClkmconfFieldClkmdivaMask  = 0xfc000
)

func (r *RegisterClkmconfType) GetClkmdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivaMask) >> RegisterClkmconfFieldClkmdivaShift)
}

func (r *RegisterClkmconfType) SetClkmdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivaMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivaShift))
}

const (
	RegisterClkmconfFieldClkenShift = 20
	RegisterClkmconfFieldClkenMask  = 0x100000
)

func (r *RegisterClkmconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkenMask) != 0
}

func (r *RegisterClkmconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkmconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkenMask)
	}
}

const (
	RegisterClkmconfFieldClkaenaShift = 21
	RegisterClkmconfFieldClkaenaMask  = 0x200000
)

func (r *RegisterClkmconfType) GetClkaena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkaenaMask) != 0
}

func (r *RegisterClkmconfType) SetClkaena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkmconfFieldClkaenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkaenaMask)
	}
}

type RegisterSamplerateconfType uint32

func (r *RegisterSamplerateconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamplerateconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamplerateconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamplerateconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamplerateconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamplerateconfFieldTxbckdivnumShift = 0
	RegisterSamplerateconfFieldTxbckdivnumMask  = 0x3f
)

func (r *RegisterSamplerateconfType) GetTxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldTxbckdivnumMask) >> RegisterSamplerateconfFieldTxbckdivnumShift)
}

func (r *RegisterSamplerateconfType) SetTxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldTxbckdivnumMask)|(uint32(value)<<RegisterSamplerateconfFieldTxbckdivnumShift))
}

const (
	RegisterSamplerateconfFieldRxbckdivnumShift = 6
	RegisterSamplerateconfFieldRxbckdivnumMask  = 0xfc0
)

func (r *RegisterSamplerateconfType) GetRxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldRxbckdivnumMask) >> RegisterSamplerateconfFieldRxbckdivnumShift)
}

func (r *RegisterSamplerateconfType) SetRxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldRxbckdivnumMask)|(uint32(value)<<RegisterSamplerateconfFieldRxbckdivnumShift))
}

const (
	RegisterSamplerateconfFieldTxbitsmodShift = 12
	RegisterSamplerateconfFieldTxbitsmodMask  = 0x3f000
)

func (r *RegisterSamplerateconfType) GetTxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldTxbitsmodMask) >> RegisterSamplerateconfFieldTxbitsmodShift)
}

func (r *RegisterSamplerateconfType) SetTxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldTxbitsmodMask)|(uint32(value)<<RegisterSamplerateconfFieldTxbitsmodShift))
}

const (
	RegisterSamplerateconfFieldRxbitsmodShift = 18
	RegisterSamplerateconfFieldRxbitsmodMask  = 0xfc0000
)

func (r *RegisterSamplerateconfType) GetRxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSamplerateconfFieldRxbitsmodMask) >> RegisterSamplerateconfFieldRxbitsmodShift)
}

func (r *RegisterSamplerateconfType) SetRxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamplerateconfFieldRxbitsmodMask)|(uint32(value)<<RegisterSamplerateconfFieldRxbitsmodShift))
}

type RegisterPdmconfType uint32

func (r *RegisterPdmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdmconfFieldTxpdmenShift = 0
	RegisterPdmconfFieldTxpdmenMask  = 0x1
)

func (r *RegisterPdmconfType) GetTxpdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmenMask) != 0
}

func (r *RegisterPdmconfType) SetTxpdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldTxpdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmenMask)
	}
}

const (
	RegisterPdmconfFieldRxpdmenShift = 1
	RegisterPdmconfFieldRxpdmenMask  = 0x2
)

func (r *RegisterPdmconfType) GetRxpdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldRxpdmenMask) != 0
}

func (r *RegisterPdmconfType) SetRxpdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldRxpdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldRxpdmenMask)
	}
}

const (
	RegisterPdmconfFieldPcm2pdmconvenShift = 2
	RegisterPdmconfFieldPcm2pdmconvenMask  = 0x4
)

func (r *RegisterPdmconfType) GetPcm2pdmconven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldPcm2pdmconvenMask) != 0
}

func (r *RegisterPdmconfType) SetPcm2pdmconven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldPcm2pdmconvenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldPcm2pdmconvenMask)
	}
}

const (
	RegisterPdmconfFieldPdm2pcmconvenShift = 3
	RegisterPdmconfFieldPdm2pcmconvenMask  = 0x8
)

func (r *RegisterPdmconfType) GetPdm2pcmconven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldPdm2pcmconvenMask) != 0
}

func (r *RegisterPdmconfType) SetPdm2pcmconven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldPdm2pcmconvenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldPdm2pcmconvenMask)
	}
}

const (
	RegisterPdmconfFieldTxpdmsincosr2Shift = 4
	RegisterPdmconfFieldTxpdmsincosr2Mask  = 0xf0
)

func (r *RegisterPdmconfType) GetTxpdmsincosr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmsincosr2Mask) >> RegisterPdmconfFieldTxpdmsincosr2Shift)
}

func (r *RegisterPdmconfType) SetTxpdmsincosr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmsincosr2Mask)|(uint32(value)<<RegisterPdmconfFieldTxpdmsincosr2Shift))
}

const (
	RegisterPdmconfFieldTxpdmprescaleShift = 8
	RegisterPdmconfFieldTxpdmprescaleMask  = 0xff00
)

func (r *RegisterPdmconfType) GetTxpdmprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmprescaleMask) >> RegisterPdmconfFieldTxpdmprescaleShift)
}

func (r *RegisterPdmconfType) SetTxpdmprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmprescaleMask)|(uint32(value)<<RegisterPdmconfFieldTxpdmprescaleShift))
}

const (
	RegisterPdmconfFieldTxpdmhpinshiftShift = 16
	RegisterPdmconfFieldTxpdmhpinshiftMask  = 0x30000
)

func (r *RegisterPdmconfType) GetTxpdmhpinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmhpinshiftMask) >> RegisterPdmconfFieldTxpdmhpinshiftShift)
}

func (r *RegisterPdmconfType) SetTxpdmhpinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmhpinshiftMask)|(uint32(value)<<RegisterPdmconfFieldTxpdmhpinshiftShift))
}

const (
	RegisterPdmconfFieldTxpdmlpinshiftShift = 18
	RegisterPdmconfFieldTxpdmlpinshiftMask  = 0xc0000
)

func (r *RegisterPdmconfType) GetTxpdmlpinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmlpinshiftMask) >> RegisterPdmconfFieldTxpdmlpinshiftShift)
}

func (r *RegisterPdmconfType) SetTxpdmlpinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmlpinshiftMask)|(uint32(value)<<RegisterPdmconfFieldTxpdmlpinshiftShift))
}

const (
	RegisterPdmconfFieldTxpdmsincinshiftShift = 20
	RegisterPdmconfFieldTxpdmsincinshiftMask  = 0x300000
)

func (r *RegisterPdmconfType) GetTxpdmsincinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmsincinshiftMask) >> RegisterPdmconfFieldTxpdmsincinshiftShift)
}

func (r *RegisterPdmconfType) SetTxpdmsincinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmsincinshiftMask)|(uint32(value)<<RegisterPdmconfFieldTxpdmsincinshiftShift))
}

const (
	RegisterPdmconfFieldTxpdmsigmadeltainshiftShift = 22
	RegisterPdmconfFieldTxpdmsigmadeltainshiftMask  = 0xc00000
)

func (r *RegisterPdmconfType) GetTxpdmsigmadeltainshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmsigmadeltainshiftMask) >> RegisterPdmconfFieldTxpdmsigmadeltainshiftShift)
}

func (r *RegisterPdmconfType) SetTxpdmsigmadeltainshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmsigmadeltainshiftMask)|(uint32(value)<<RegisterPdmconfFieldTxpdmsigmadeltainshiftShift))
}

const (
	RegisterPdmconfFieldRxpdmsincdsr16enShift = 24
	RegisterPdmconfFieldRxpdmsincdsr16enMask  = 0x1000000
)

func (r *RegisterPdmconfType) GetRxpdmsincdsr16en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldRxpdmsincdsr16enMask) != 0
}

func (r *RegisterPdmconfType) SetRxpdmsincdsr16en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldRxpdmsincdsr16enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldRxpdmsincdsr16enMask)
	}
}

const (
	RegisterPdmconfFieldTxpdmhpbypassShift = 25
	RegisterPdmconfFieldTxpdmhpbypassMask  = 0x2000000
)

func (r *RegisterPdmconfType) GetTxpdmhpbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdmconfFieldTxpdmhpbypassMask) != 0
}

func (r *RegisterPdmconfType) SetTxpdmhpbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdmconfFieldTxpdmhpbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdmconfFieldTxpdmhpbypassMask)
	}
}

type RegisterPdmfreqconfType uint32

func (r *RegisterPdmfreqconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdmfreqconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdmfreqconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdmfreqconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdmfreqconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdmfreqconfFieldTxpdmfsShift = 0
	RegisterPdmfreqconfFieldTxpdmfsMask  = 0x3ff
)

func (r *RegisterPdmfreqconfType) GetTxpdmfs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPdmfreqconfFieldTxpdmfsMask) >> RegisterPdmfreqconfFieldTxpdmfsShift)
}

func (r *RegisterPdmfreqconfType) SetTxpdmfs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmfreqconfFieldTxpdmfsMask)|(uint32(value)<<RegisterPdmfreqconfFieldTxpdmfsShift))
}

const (
	RegisterPdmfreqconfFieldTxpdmfpShift = 10
	RegisterPdmfreqconfFieldTxpdmfpMask  = 0xffc00
)

func (r *RegisterPdmfreqconfType) GetTxpdmfp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPdmfreqconfFieldTxpdmfpMask) >> RegisterPdmfreqconfFieldTxpdmfpShift)
}

func (r *RegisterPdmfreqconfType) SetTxpdmfp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPdmfreqconfFieldTxpdmfpMask)|(uint32(value)<<RegisterPdmfreqconfFieldTxpdmfpShift))
}

type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStateFieldTxidleShift = 0
	RegisterStateFieldTxidleMask  = 0x1
)

func (r *RegisterStateType) GetTxidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldTxidleMask) != 0
}

const (
	RegisterStateFieldTxfiforesetbackShift = 1
	RegisterStateFieldTxfiforesetbackMask  = 0x2
)

func (r *RegisterStateType) GetTxfiforesetback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldTxfiforesetbackMask) != 0
}

const (
	RegisterStateFieldRxfiforesetbackShift = 2
	RegisterStateFieldRxfiforesetbackMask  = 0x4
)

func (r *RegisterStateType) GetRxfiforesetback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldRxfiforesetbackMask) != 0
}

type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldI2sdateShift = 0
	RegisterDateFieldI2sdateMask  = 0xffffffff
)

func (r *RegisterDateType) GetI2sdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldI2sdateMask) >> RegisterDateFieldI2sdateShift)
}

func (r *RegisterDateType) SetI2sdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldI2sdateMask)|(uint32(value)<<RegisterDateFieldI2sdateShift))
}
