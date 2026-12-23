//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package slc

import (
	"unsafe"
	"volatile"
)

var (
	Slc = (*_slc)(unsafe.Pointer(uintptr(0x3ff58000)))
)

type _slc struct {
	Conf0             RegisterConf0Type
	N0intraw          Register0intrawType
	N0intst           Register0intstType
	N0intena          Register0intenaType
	N0intclr          Register0intclrType
	N1intraw          Register1intrawType
	N1intst           Register1intstType
	N1intena          Register1intenaType
	N1intclr          Register1intclrType
	Rxstatus          RegisterRxstatusType
	N0rxfifopush      Register0rxfifopushType
	N1rxfifopush      Register1rxfifopushType
	Txstatus          RegisterTxstatusType
	N0txfifopop       Register0txfifopopType
	N1txfifopop       Register1txfifopopType
	N0rxlink          Register0rxlinkType
	N0txlink          Register0txlinkType
	N1rxlink          Register1rxlinkType
	N1txlink          Register1txlinkType
	Intvectohost      RegisterIntvectohostType
	N0token0          Register0token0Type
	N0token1          Register0token1Type
	N1token0          Register1token0Type
	N1token1          Register1token1Type
	Conf1             RegisterConf1Type
	N0state0          Register0state0Type
	N0state1          Register0state1Type
	N1state0          Register1state0Type
	N1state1          Register1state1Type
	Bridgeconf        RegisterBridgeconfType
	N0toeofdesaddr    Register0toeofdesaddrType
	N0txeofdesaddr    Register0txeofdesaddrType
	N0toeofbfrdesaddr Register0toeofbfrdesaddrType
	N1toeofdesaddr    Register1toeofdesaddrType
	N1txeofdesaddr    Register1txeofdesaddrType
	N1toeofbfrdesaddr Register1toeofbfrdesaddrType
	Ahbtest           RegisterAhbtestType
	Sdiost            RegisterSdiostType
	Rxdscrconf        RegisterRxdscrconfType
	N0txlinkdscr      Register0txlinkdscrType
	N0txlinkdscrbf0   Register0txlinkdscrbf0Type
	N0txlinkdscrbf1   Register0txlinkdscrbf1Type
	N0rxlinkdscr      Register0rxlinkdscrType
	N0rxlinkdscrbf0   Register0rxlinkdscrbf0Type
	N0rxlinkdscrbf1   Register0rxlinkdscrbf1Type
	N1txlinkdscr      Register1txlinkdscrType
	N1txlinkdscrbf0   Register1txlinkdscrbf0Type
	N1txlinkdscrbf1   Register1txlinkdscrbf1Type
	N1rxlinkdscr      Register1rxlinkdscrType
	N1rxlinkdscrbf0   Register1rxlinkdscrbf0Type
	N1rxlinkdscrbf1   Register1rxlinkdscrbf1Type
	N0txerreofdesaddr Register0txerreofdesaddrType
	N1txerreofdesaddr Register1txerreofdesaddrType
	Tokenlat          RegisterTokenlatType
	Txdscrconf        RegisterTxdscrconfType
	Cmdinfor0         RegisterCmdinfor0Type
	Cmdinfor1         RegisterCmdinfor1Type
	N0lenconf         Register0lenconfType
	N0length          Register0lengthType
	N0txpkthdscr      Register0txpkthdscrType
	N0txpktedscr      Register0txpktedscrType
	N0rxpkthdscr      Register0rxpkthdscrType
	N0rxpktedscr      Register0rxpktedscrType
	N0txpktuhdscr     Register0txpktuhdscrType
	N0txpktuedscr     Register0txpktuedscrType
	N0rxpktuhdscr     Register0rxpktuhdscrType
	N0rxpktuedscr     Register0rxpktuedscrType
	_                 [8]byte
	Seqposition       RegisterSeqpositionType
	N0dscrrecconf     Register0dscrrecconfType
	Sdiocrcst0        RegisterSdiocrcst0Type
	Sdiocrcst1        RegisterSdiocrcst1Type
	N0eofstartdes     Register0eofstartdesType
	N0pushdscraddr    Register0pushdscraddrType
	N0donedscraddr    Register0donedscraddrType
	N0substartdes     Register0substartdesType
	N0dscrcnt         Register0dscrcntType
	N0lenlimconf      Register0lenlimconfType
	N0intst1          Register0intst1Type
	N0intena1         Register0intena1Type
	N1intst1          Register1intst1Type
	N1intena1         Register1intena1Type
	_                 [172]byte
	Date              RegisterDateType
	Id                RegisterIdType
}

type RegisterConf0Type uint32

func (r *RegisterConf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf0FieldSlc0txrstShift = 0
	RegisterConf0FieldSlc0txrstMask  = 0x1
)

func (r *RegisterConf0Type) GetSlc0txrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0txrstMask) != 0
}

func (r *RegisterConf0Type) SetSlc0txrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0txrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0txrstMask)
	}
}

const (
	RegisterConf0FieldSlc0rxrstShift = 1
	RegisterConf0FieldSlc0rxrstMask  = 0x2
)

func (r *RegisterConf0Type) GetSlc0rxrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxrstMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxrstMask)
	}
}

const (
	RegisterConf0FieldAhbmfiforstShift = 2
	RegisterConf0FieldAhbmfiforstMask  = 0x4
)

func (r *RegisterConf0Type) GetAhbmfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldAhbmfiforstMask) != 0
}

func (r *RegisterConf0Type) SetAhbmfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldAhbmfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldAhbmfiforstMask)
	}
}

const (
	RegisterConf0FieldAhbmrstShift = 3
	RegisterConf0FieldAhbmrstMask  = 0x8
)

func (r *RegisterConf0Type) GetAhbmrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldAhbmrstMask) != 0
}

func (r *RegisterConf0Type) SetAhbmrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldAhbmrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldAhbmrstMask)
	}
}

const (
	RegisterConf0FieldSlc0txlooptestShift = 4
	RegisterConf0FieldSlc0txlooptestMask  = 0x10
)

func (r *RegisterConf0Type) GetSlc0txlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0txlooptestMask) != 0
}

func (r *RegisterConf0Type) SetSlc0txlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0txlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0txlooptestMask)
	}
}

const (
	RegisterConf0FieldSlc0rxlooptestShift = 5
	RegisterConf0FieldSlc0rxlooptestMask  = 0x20
)

func (r *RegisterConf0Type) GetSlc0rxlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxlooptestMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxlooptestMask)
	}
}

const (
	RegisterConf0FieldSlc0rxautowrbackShift = 6
	RegisterConf0FieldSlc0rxautowrbackMask  = 0x40
)

func (r *RegisterConf0Type) GetSlc0rxautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxautowrbackMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxautowrbackMask)
	}
}

const (
	RegisterConf0FieldSlc0rxnorestartclrShift = 7
	RegisterConf0FieldSlc0rxnorestartclrMask  = 0x80
)

func (r *RegisterConf0Type) GetSlc0rxnorestartclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxnorestartclrMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxnorestartclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxnorestartclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxnorestartclrMask)
	}
}

const (
	RegisterConf0FieldSlc0rxdscrburstenShift = 8
	RegisterConf0FieldSlc0rxdscrburstenMask  = 0x100
)

func (r *RegisterConf0Type) GetSlc0rxdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxdscrburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxdscrburstenMask)
	}
}

const (
	RegisterConf0FieldSlc0rxdataburstenShift = 9
	RegisterConf0FieldSlc0rxdataburstenMask  = 0x200
)

func (r *RegisterConf0Type) GetSlc0rxdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxdataburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxdataburstenMask)
	}
}

const (
	RegisterConf0FieldSlc0rxlinkautoretShift = 10
	RegisterConf0FieldSlc0rxlinkautoretMask  = 0x400
)

func (r *RegisterConf0Type) GetSlc0rxlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0rxlinkautoretMask) != 0
}

func (r *RegisterConf0Type) SetSlc0rxlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0rxlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0rxlinkautoretMask)
	}
}

const (
	RegisterConf0FieldSlc0txlinkautoretShift = 11
	RegisterConf0FieldSlc0txlinkautoretMask  = 0x800
)

func (r *RegisterConf0Type) GetSlc0txlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0txlinkautoretMask) != 0
}

func (r *RegisterConf0Type) SetSlc0txlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0txlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0txlinkautoretMask)
	}
}

const (
	RegisterConf0FieldSlc0txdscrburstenShift = 12
	RegisterConf0FieldSlc0txdscrburstenMask  = 0x1000
)

func (r *RegisterConf0Type) GetSlc0txdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0txdscrburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc0txdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0txdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0txdscrburstenMask)
	}
}

const (
	RegisterConf0FieldSlc0txdataburstenShift = 13
	RegisterConf0FieldSlc0txdataburstenMask  = 0x2000
)

func (r *RegisterConf0Type) GetSlc0txdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0txdataburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc0txdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0txdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0txdataburstenMask)
	}
}

const (
	RegisterConf0FieldSlc0tokenautoclrShift = 14
	RegisterConf0FieldSlc0tokenautoclrMask  = 0x4000
)

func (r *RegisterConf0Type) GetSlc0tokenautoclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0tokenautoclrMask) != 0
}

func (r *RegisterConf0Type) SetSlc0tokenautoclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0tokenautoclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0tokenautoclrMask)
	}
}

const (
	RegisterConf0FieldSlc0tokenselShift = 15
	RegisterConf0FieldSlc0tokenselMask  = 0x8000
)

func (r *RegisterConf0Type) GetSlc0tokensel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0tokenselMask) != 0
}

func (r *RegisterConf0Type) SetSlc0tokensel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0tokenselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0tokenselMask)
	}
}

const (
	RegisterConf0FieldSlc1txrstShift = 16
	RegisterConf0FieldSlc1txrstMask  = 0x10000
)

func (r *RegisterConf0Type) GetSlc1txrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1txrstMask) != 0
}

func (r *RegisterConf0Type) SetSlc1txrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1txrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1txrstMask)
	}
}

const (
	RegisterConf0FieldSlc1rxrstShift = 17
	RegisterConf0FieldSlc1rxrstMask  = 0x20000
)

func (r *RegisterConf0Type) GetSlc1rxrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxrstMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxrstMask)
	}
}

const (
	RegisterConf0FieldSlc0wrretrymaskenShift = 18
	RegisterConf0FieldSlc0wrretrymaskenMask  = 0x40000
)

func (r *RegisterConf0Type) GetSlc0wrretrymasken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc0wrretrymaskenMask) != 0
}

func (r *RegisterConf0Type) SetSlc0wrretrymasken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc0wrretrymaskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc0wrretrymaskenMask)
	}
}

const (
	RegisterConf0FieldSlc1wrretrymaskenShift = 19
	RegisterConf0FieldSlc1wrretrymaskenMask  = 0x80000
)

func (r *RegisterConf0Type) GetSlc1wrretrymasken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1wrretrymaskenMask) != 0
}

func (r *RegisterConf0Type) SetSlc1wrretrymasken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1wrretrymaskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1wrretrymaskenMask)
	}
}

const (
	RegisterConf0FieldSlc1txlooptestShift = 20
	RegisterConf0FieldSlc1txlooptestMask  = 0x100000
)

func (r *RegisterConf0Type) GetSlc1txlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1txlooptestMask) != 0
}

func (r *RegisterConf0Type) SetSlc1txlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1txlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1txlooptestMask)
	}
}

const (
	RegisterConf0FieldSlc1rxlooptestShift = 21
	RegisterConf0FieldSlc1rxlooptestMask  = 0x200000
)

func (r *RegisterConf0Type) GetSlc1rxlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxlooptestMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxlooptestMask)
	}
}

const (
	RegisterConf0FieldSlc1rxautowrbackShift = 22
	RegisterConf0FieldSlc1rxautowrbackMask  = 0x400000
)

func (r *RegisterConf0Type) GetSlc1rxautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxautowrbackMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxautowrbackMask)
	}
}

const (
	RegisterConf0FieldSlc1rxnorestartclrShift = 23
	RegisterConf0FieldSlc1rxnorestartclrMask  = 0x800000
)

func (r *RegisterConf0Type) GetSlc1rxnorestartclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxnorestartclrMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxnorestartclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxnorestartclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxnorestartclrMask)
	}
}

const (
	RegisterConf0FieldSlc1rxdscrburstenShift = 24
	RegisterConf0FieldSlc1rxdscrburstenMask  = 0x1000000
)

func (r *RegisterConf0Type) GetSlc1rxdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxdscrburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxdscrburstenMask)
	}
}

const (
	RegisterConf0FieldSlc1rxdataburstenShift = 25
	RegisterConf0FieldSlc1rxdataburstenMask  = 0x2000000
)

func (r *RegisterConf0Type) GetSlc1rxdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxdataburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxdataburstenMask)
	}
}

const (
	RegisterConf0FieldSlc1rxlinkautoretShift = 26
	RegisterConf0FieldSlc1rxlinkautoretMask  = 0x4000000
)

func (r *RegisterConf0Type) GetSlc1rxlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1rxlinkautoretMask) != 0
}

func (r *RegisterConf0Type) SetSlc1rxlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1rxlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1rxlinkautoretMask)
	}
}

const (
	RegisterConf0FieldSlc1txlinkautoretShift = 27
	RegisterConf0FieldSlc1txlinkautoretMask  = 0x8000000
)

func (r *RegisterConf0Type) GetSlc1txlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1txlinkautoretMask) != 0
}

func (r *RegisterConf0Type) SetSlc1txlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1txlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1txlinkautoretMask)
	}
}

const (
	RegisterConf0FieldSlc1txdscrburstenShift = 28
	RegisterConf0FieldSlc1txdscrburstenMask  = 0x10000000
)

func (r *RegisterConf0Type) GetSlc1txdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1txdscrburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc1txdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1txdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1txdscrburstenMask)
	}
}

const (
	RegisterConf0FieldSlc1txdataburstenShift = 29
	RegisterConf0FieldSlc1txdataburstenMask  = 0x20000000
)

func (r *RegisterConf0Type) GetSlc1txdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1txdataburstenMask) != 0
}

func (r *RegisterConf0Type) SetSlc1txdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1txdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1txdataburstenMask)
	}
}

const (
	RegisterConf0FieldSlc1tokenautoclrShift = 30
	RegisterConf0FieldSlc1tokenautoclrMask  = 0x40000000
)

func (r *RegisterConf0Type) GetSlc1tokenautoclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1tokenautoclrMask) != 0
}

func (r *RegisterConf0Type) SetSlc1tokenautoclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1tokenautoclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1tokenautoclrMask)
	}
}

const (
	RegisterConf0FieldSlc1tokenselShift = 31
	RegisterConf0FieldSlc1tokenselMask  = 0x80000000
)

func (r *RegisterConf0Type) GetSlc1tokensel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSlc1tokenselMask) != 0
}

func (r *RegisterConf0Type) SetSlc1tokensel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSlc1tokenselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSlc1tokenselMask)
	}
}

type Register0intrawType uint32

func (r *Register0intrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intrawFieldFrhostbit0intrawShift = 0
	Register0intrawFieldFrhostbit0intrawMask  = 0x1
)

func (r *Register0intrawType) GetFrhostbit0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit0intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit1intrawShift = 1
	Register0intrawFieldFrhostbit1intrawMask  = 0x2
)

func (r *Register0intrawType) GetFrhostbit1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit1intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit2intrawShift = 2
	Register0intrawFieldFrhostbit2intrawMask  = 0x4
)

func (r *Register0intrawType) GetFrhostbit2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit2intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit3intrawShift = 3
	Register0intrawFieldFrhostbit3intrawMask  = 0x8
)

func (r *Register0intrawType) GetFrhostbit3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit3intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit4intrawShift = 4
	Register0intrawFieldFrhostbit4intrawMask  = 0x10
)

func (r *Register0intrawType) GetFrhostbit4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit4intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit5intrawShift = 5
	Register0intrawFieldFrhostbit5intrawMask  = 0x20
)

func (r *Register0intrawType) GetFrhostbit5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit5intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit6intrawShift = 6
	Register0intrawFieldFrhostbit6intrawMask  = 0x40
)

func (r *Register0intrawType) GetFrhostbit6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit6intrawMask) != 0
}

const (
	Register0intrawFieldFrhostbit7intrawShift = 7
	Register0intrawFieldFrhostbit7intrawMask  = 0x80
)

func (r *Register0intrawType) GetFrhostbit7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldFrhostbit7intrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxstartintrawShift = 8
	Register0intrawFieldSlc0rxstartintrawMask  = 0x100
)

func (r *Register0intrawType) GetSlc0rxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxstartintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txstartintrawShift = 9
	Register0intrawFieldSlc0txstartintrawMask  = 0x200
)

func (r *Register0intrawType) GetSlc0txstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txstartintrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxudfintrawShift = 10
	Register0intrawFieldSlc0rxudfintrawMask  = 0x400
)

func (r *Register0intrawType) GetSlc0rxudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxudfintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txovfintrawShift = 11
	Register0intrawFieldSlc0txovfintrawMask  = 0x800
)

func (r *Register0intrawType) GetSlc0txovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txovfintrawMask) != 0
}

const (
	Register0intrawFieldSlc0token01to0intrawShift = 12
	Register0intrawFieldSlc0token01to0intrawMask  = 0x1000
)

func (r *Register0intrawType) GetSlc0token01to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0token01to0intrawMask) != 0
}

const (
	Register0intrawFieldSlc0token11to0intrawShift = 13
	Register0intrawFieldSlc0token11to0intrawMask  = 0x2000
)

func (r *Register0intrawType) GetSlc0token11to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0token11to0intrawMask) != 0
}

const (
	Register0intrawFieldSlc0txdoneintrawShift = 14
	Register0intrawFieldSlc0txdoneintrawMask  = 0x4000
)

func (r *Register0intrawType) GetSlc0txdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txdoneintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txsuceofintrawShift = 15
	Register0intrawFieldSlc0txsuceofintrawMask  = 0x8000
)

func (r *Register0intrawType) GetSlc0txsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txsuceofintrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxdoneintrawShift = 16
	Register0intrawFieldSlc0rxdoneintrawMask  = 0x10000
)

func (r *Register0intrawType) GetSlc0rxdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxdoneintrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxeofintrawShift = 17
	Register0intrawFieldSlc0rxeofintrawMask  = 0x20000
)

func (r *Register0intrawType) GetSlc0rxeofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxeofintrawMask) != 0
}

const (
	Register0intrawFieldSlc0tohostintrawShift = 18
	Register0intrawFieldSlc0tohostintrawMask  = 0x40000
)

func (r *Register0intrawType) GetSlc0tohostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0tohostintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txdscrerrintrawShift = 19
	Register0intrawFieldSlc0txdscrerrintrawMask  = 0x80000
)

func (r *Register0intrawType) GetSlc0txdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txdscrerrintrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxdscrerrintrawShift = 20
	Register0intrawFieldSlc0rxdscrerrintrawMask  = 0x100000
)

func (r *Register0intrawType) GetSlc0rxdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxdscrerrintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txdscremptyintrawShift = 21
	Register0intrawFieldSlc0txdscremptyintrawMask  = 0x200000
)

func (r *Register0intrawType) GetSlc0txdscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txdscremptyintrawMask) != 0
}

const (
	Register0intrawFieldSlc0hostrdackintrawShift = 22
	Register0intrawFieldSlc0hostrdackintrawMask  = 0x400000
)

func (r *Register0intrawType) GetSlc0hostrdackintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0hostrdackintrawMask) != 0
}

const (
	Register0intrawFieldSlc0wrretrydoneintrawShift = 23
	Register0intrawFieldSlc0wrretrydoneintrawMask  = 0x800000
)

func (r *Register0intrawType) GetSlc0wrretrydoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0wrretrydoneintrawMask) != 0
}

const (
	Register0intrawFieldSlc0txerreofintrawShift = 24
	Register0intrawFieldSlc0txerreofintrawMask  = 0x1000000
)

func (r *Register0intrawType) GetSlc0txerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0txerreofintrawMask) != 0
}

const (
	Register0intrawFieldCmddtcintrawShift = 25
	Register0intrawFieldCmddtcintrawMask  = 0x2000000
)

func (r *Register0intrawType) GetCmddtcintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldCmddtcintrawMask) != 0
}

const (
	Register0intrawFieldSlc0rxquickeofintrawShift = 26
	Register0intrawFieldSlc0rxquickeofintrawMask  = 0x4000000
)

func (r *Register0intrawType) GetSlc0rxquickeofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intrawFieldSlc0rxquickeofintrawMask) != 0
}

type Register0intstType uint32

func (r *Register0intstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intstFieldFrhostbit0intstShift = 0
	Register0intstFieldFrhostbit0intstMask  = 0x1
)

func (r *Register0intstType) GetFrhostbit0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit0intstMask) != 0
}

const (
	Register0intstFieldFrhostbit1intstShift = 1
	Register0intstFieldFrhostbit1intstMask  = 0x2
)

func (r *Register0intstType) GetFrhostbit1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit1intstMask) != 0
}

const (
	Register0intstFieldFrhostbit2intstShift = 2
	Register0intstFieldFrhostbit2intstMask  = 0x4
)

func (r *Register0intstType) GetFrhostbit2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit2intstMask) != 0
}

const (
	Register0intstFieldFrhostbit3intstShift = 3
	Register0intstFieldFrhostbit3intstMask  = 0x8
)

func (r *Register0intstType) GetFrhostbit3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit3intstMask) != 0
}

const (
	Register0intstFieldFrhostbit4intstShift = 4
	Register0intstFieldFrhostbit4intstMask  = 0x10
)

func (r *Register0intstType) GetFrhostbit4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit4intstMask) != 0
}

const (
	Register0intstFieldFrhostbit5intstShift = 5
	Register0intstFieldFrhostbit5intstMask  = 0x20
)

func (r *Register0intstType) GetFrhostbit5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit5intstMask) != 0
}

const (
	Register0intstFieldFrhostbit6intstShift = 6
	Register0intstFieldFrhostbit6intstMask  = 0x40
)

func (r *Register0intstType) GetFrhostbit6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit6intstMask) != 0
}

const (
	Register0intstFieldFrhostbit7intstShift = 7
	Register0intstFieldFrhostbit7intstMask  = 0x80
)

func (r *Register0intstType) GetFrhostbit7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldFrhostbit7intstMask) != 0
}

const (
	Register0intstFieldSlc0rxstartintstShift = 8
	Register0intstFieldSlc0rxstartintstMask  = 0x100
)

func (r *Register0intstType) GetSlc0rxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxstartintstMask) != 0
}

const (
	Register0intstFieldSlc0txstartintstShift = 9
	Register0intstFieldSlc0txstartintstMask  = 0x200
)

func (r *Register0intstType) GetSlc0txstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txstartintstMask) != 0
}

const (
	Register0intstFieldSlc0rxudfintstShift = 10
	Register0intstFieldSlc0rxudfintstMask  = 0x400
)

func (r *Register0intstType) GetSlc0rxudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxudfintstMask) != 0
}

const (
	Register0intstFieldSlc0txovfintstShift = 11
	Register0intstFieldSlc0txovfintstMask  = 0x800
)

func (r *Register0intstType) GetSlc0txovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txovfintstMask) != 0
}

const (
	Register0intstFieldSlc0token01to0intstShift = 12
	Register0intstFieldSlc0token01to0intstMask  = 0x1000
)

func (r *Register0intstType) GetSlc0token01to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0token01to0intstMask) != 0
}

const (
	Register0intstFieldSlc0token11to0intstShift = 13
	Register0intstFieldSlc0token11to0intstMask  = 0x2000
)

func (r *Register0intstType) GetSlc0token11to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0token11to0intstMask) != 0
}

const (
	Register0intstFieldSlc0txdoneintstShift = 14
	Register0intstFieldSlc0txdoneintstMask  = 0x4000
)

func (r *Register0intstType) GetSlc0txdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txdoneintstMask) != 0
}

const (
	Register0intstFieldSlc0txsuceofintstShift = 15
	Register0intstFieldSlc0txsuceofintstMask  = 0x8000
)

func (r *Register0intstType) GetSlc0txsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txsuceofintstMask) != 0
}

const (
	Register0intstFieldSlc0rxdoneintstShift = 16
	Register0intstFieldSlc0rxdoneintstMask  = 0x10000
)

func (r *Register0intstType) GetSlc0rxdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxdoneintstMask) != 0
}

const (
	Register0intstFieldSlc0rxeofintstShift = 17
	Register0intstFieldSlc0rxeofintstMask  = 0x20000
)

func (r *Register0intstType) GetSlc0rxeofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxeofintstMask) != 0
}

const (
	Register0intstFieldSlc0tohostintstShift = 18
	Register0intstFieldSlc0tohostintstMask  = 0x40000
)

func (r *Register0intstType) GetSlc0tohostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0tohostintstMask) != 0
}

const (
	Register0intstFieldSlc0txdscrerrintstShift = 19
	Register0intstFieldSlc0txdscrerrintstMask  = 0x80000
)

func (r *Register0intstType) GetSlc0txdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txdscrerrintstMask) != 0
}

const (
	Register0intstFieldSlc0rxdscrerrintstShift = 20
	Register0intstFieldSlc0rxdscrerrintstMask  = 0x100000
)

func (r *Register0intstType) GetSlc0rxdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxdscrerrintstMask) != 0
}

const (
	Register0intstFieldSlc0txdscremptyintstShift = 21
	Register0intstFieldSlc0txdscremptyintstMask  = 0x200000
)

func (r *Register0intstType) GetSlc0txdscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txdscremptyintstMask) != 0
}

const (
	Register0intstFieldSlc0hostrdackintstShift = 22
	Register0intstFieldSlc0hostrdackintstMask  = 0x400000
)

func (r *Register0intstType) GetSlc0hostrdackintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0hostrdackintstMask) != 0
}

const (
	Register0intstFieldSlc0wrretrydoneintstShift = 23
	Register0intstFieldSlc0wrretrydoneintstMask  = 0x800000
)

func (r *Register0intstType) GetSlc0wrretrydoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0wrretrydoneintstMask) != 0
}

const (
	Register0intstFieldSlc0txerreofintstShift = 24
	Register0intstFieldSlc0txerreofintstMask  = 0x1000000
)

func (r *Register0intstType) GetSlc0txerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0txerreofintstMask) != 0
}

const (
	Register0intstFieldCmddtcintstShift = 25
	Register0intstFieldCmddtcintstMask  = 0x2000000
)

func (r *Register0intstType) GetCmddtcintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldCmddtcintstMask) != 0
}

const (
	Register0intstFieldSlc0rxquickeofintstShift = 26
	Register0intstFieldSlc0rxquickeofintstMask  = 0x4000000
)

func (r *Register0intstType) GetSlc0rxquickeofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intstFieldSlc0rxquickeofintstMask) != 0
}

type Register0intenaType uint32

func (r *Register0intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intenaFieldFrhostbit0intenaShift = 0
	Register0intenaFieldFrhostbit0intenaMask  = 0x1
)

func (r *Register0intenaType) GetFrhostbit0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit0intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit0intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit1intenaShift = 1
	Register0intenaFieldFrhostbit1intenaMask  = 0x2
)

func (r *Register0intenaType) GetFrhostbit1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit1intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit1intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit2intenaShift = 2
	Register0intenaFieldFrhostbit2intenaMask  = 0x4
)

func (r *Register0intenaType) GetFrhostbit2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit2intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit2intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit3intenaShift = 3
	Register0intenaFieldFrhostbit3intenaMask  = 0x8
)

func (r *Register0intenaType) GetFrhostbit3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit3intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit3intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit4intenaShift = 4
	Register0intenaFieldFrhostbit4intenaMask  = 0x10
)

func (r *Register0intenaType) GetFrhostbit4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit4intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit4intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit5intenaShift = 5
	Register0intenaFieldFrhostbit5intenaMask  = 0x20
)

func (r *Register0intenaType) GetFrhostbit5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit5intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit5intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit6intenaShift = 6
	Register0intenaFieldFrhostbit6intenaMask  = 0x40
)

func (r *Register0intenaType) GetFrhostbit6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit6intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit6intenaMask)
	}
}

const (
	Register0intenaFieldFrhostbit7intenaShift = 7
	Register0intenaFieldFrhostbit7intenaMask  = 0x80
)

func (r *Register0intenaType) GetFrhostbit7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldFrhostbit7intenaMask) != 0
}

func (r *Register0intenaType) SetFrhostbit7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldFrhostbit7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldFrhostbit7intenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxstartintenaShift = 8
	Register0intenaFieldSlc0rxstartintenaMask  = 0x100
)

func (r *Register0intenaType) GetSlc0rxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxstartintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxstartintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txstartintenaShift = 9
	Register0intenaFieldSlc0txstartintenaMask  = 0x200
)

func (r *Register0intenaType) GetSlc0txstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txstartintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txstartintenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxudfintenaShift = 10
	Register0intenaFieldSlc0rxudfintenaMask  = 0x400
)

func (r *Register0intenaType) GetSlc0rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxudfintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxudfintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txovfintenaShift = 11
	Register0intenaFieldSlc0txovfintenaMask  = 0x800
)

func (r *Register0intenaType) GetSlc0txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txovfintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txovfintenaMask)
	}
}

const (
	Register0intenaFieldSlc0token01to0intenaShift = 12
	Register0intenaFieldSlc0token01to0intenaMask  = 0x1000
)

func (r *Register0intenaType) GetSlc0token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0token01to0intenaMask) != 0
}

func (r *Register0intenaType) SetSlc0token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0token01to0intenaMask)
	}
}

const (
	Register0intenaFieldSlc0token11to0intenaShift = 13
	Register0intenaFieldSlc0token11to0intenaMask  = 0x2000
)

func (r *Register0intenaType) GetSlc0token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0token11to0intenaMask) != 0
}

func (r *Register0intenaType) SetSlc0token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0token11to0intenaMask)
	}
}

const (
	Register0intenaFieldSlc0txdoneintenaShift = 14
	Register0intenaFieldSlc0txdoneintenaMask  = 0x4000
)

func (r *Register0intenaType) GetSlc0txdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txdoneintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txdoneintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txsuceofintenaShift = 15
	Register0intenaFieldSlc0txsuceofintenaMask  = 0x8000
)

func (r *Register0intenaType) GetSlc0txsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txsuceofintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txsuceofintenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxdoneintenaShift = 16
	Register0intenaFieldSlc0rxdoneintenaMask  = 0x10000
)

func (r *Register0intenaType) GetSlc0rxdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxdoneintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxdoneintenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxeofintenaShift = 17
	Register0intenaFieldSlc0rxeofintenaMask  = 0x20000
)

func (r *Register0intenaType) GetSlc0rxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxeofintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxeofintenaMask)
	}
}

const (
	Register0intenaFieldSlc0tohostintenaShift = 18
	Register0intenaFieldSlc0tohostintenaMask  = 0x40000
)

func (r *Register0intenaType) GetSlc0tohostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0tohostintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0tohostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0tohostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0tohostintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txdscrerrintenaShift = 19
	Register0intenaFieldSlc0txdscrerrintenaMask  = 0x80000
)

func (r *Register0intenaType) GetSlc0txdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txdscrerrintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txdscrerrintenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxdscrerrintenaShift = 20
	Register0intenaFieldSlc0rxdscrerrintenaMask  = 0x100000
)

func (r *Register0intenaType) GetSlc0rxdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxdscrerrintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxdscrerrintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txdscremptyintenaShift = 21
	Register0intenaFieldSlc0txdscremptyintenaMask  = 0x200000
)

func (r *Register0intenaType) GetSlc0txdscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txdscremptyintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txdscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txdscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txdscremptyintenaMask)
	}
}

const (
	Register0intenaFieldSlc0hostrdackintenaShift = 22
	Register0intenaFieldSlc0hostrdackintenaMask  = 0x400000
)

func (r *Register0intenaType) GetSlc0hostrdackintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0hostrdackintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0hostrdackintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0hostrdackintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0hostrdackintenaMask)
	}
}

const (
	Register0intenaFieldSlc0wrretrydoneintenaShift = 23
	Register0intenaFieldSlc0wrretrydoneintenaMask  = 0x800000
)

func (r *Register0intenaType) GetSlc0wrretrydoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0wrretrydoneintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0wrretrydoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0wrretrydoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0wrretrydoneintenaMask)
	}
}

const (
	Register0intenaFieldSlc0txerreofintenaShift = 24
	Register0intenaFieldSlc0txerreofintenaMask  = 0x1000000
)

func (r *Register0intenaType) GetSlc0txerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0txerreofintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0txerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0txerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0txerreofintenaMask)
	}
}

const (
	Register0intenaFieldCmddtcintenaShift = 25
	Register0intenaFieldCmddtcintenaMask  = 0x2000000
)

func (r *Register0intenaType) GetCmddtcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldCmddtcintenaMask) != 0
}

func (r *Register0intenaType) SetCmddtcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldCmddtcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldCmddtcintenaMask)
	}
}

const (
	Register0intenaFieldSlc0rxquickeofintenaShift = 26
	Register0intenaFieldSlc0rxquickeofintenaMask  = 0x4000000
)

func (r *Register0intenaType) GetSlc0rxquickeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intenaFieldSlc0rxquickeofintenaMask) != 0
}

func (r *Register0intenaType) SetSlc0rxquickeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intenaFieldSlc0rxquickeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intenaFieldSlc0rxquickeofintenaMask)
	}
}

type Register0intclrType uint32

func (r *Register0intclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intclrFieldFrhostbit0intclrShift = 0
	Register0intclrFieldFrhostbit0intclrMask  = 0x1
)

func (r *Register0intclrType) SetFrhostbit0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit0intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit1intclrShift = 1
	Register0intclrFieldFrhostbit1intclrMask  = 0x2
)

func (r *Register0intclrType) SetFrhostbit1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit1intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit2intclrShift = 2
	Register0intclrFieldFrhostbit2intclrMask  = 0x4
)

func (r *Register0intclrType) SetFrhostbit2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit2intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit3intclrShift = 3
	Register0intclrFieldFrhostbit3intclrMask  = 0x8
)

func (r *Register0intclrType) SetFrhostbit3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit3intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit4intclrShift = 4
	Register0intclrFieldFrhostbit4intclrMask  = 0x10
)

func (r *Register0intclrType) SetFrhostbit4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit4intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit5intclrShift = 5
	Register0intclrFieldFrhostbit5intclrMask  = 0x20
)

func (r *Register0intclrType) SetFrhostbit5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit5intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit6intclrShift = 6
	Register0intclrFieldFrhostbit6intclrMask  = 0x40
)

func (r *Register0intclrType) SetFrhostbit6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit6intclrMask)
	}
}

const (
	Register0intclrFieldFrhostbit7intclrShift = 7
	Register0intclrFieldFrhostbit7intclrMask  = 0x80
)

func (r *Register0intclrType) SetFrhostbit7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldFrhostbit7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldFrhostbit7intclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxstartintclrShift = 8
	Register0intclrFieldSlc0rxstartintclrMask  = 0x100
)

func (r *Register0intclrType) SetSlc0rxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxstartintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txstartintclrShift = 9
	Register0intclrFieldSlc0txstartintclrMask  = 0x200
)

func (r *Register0intclrType) SetSlc0txstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txstartintclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxudfintclrShift = 10
	Register0intclrFieldSlc0rxudfintclrMask  = 0x400
)

func (r *Register0intclrType) SetSlc0rxudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxudfintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txovfintclrShift = 11
	Register0intclrFieldSlc0txovfintclrMask  = 0x800
)

func (r *Register0intclrType) SetSlc0txovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txovfintclrMask)
	}
}

const (
	Register0intclrFieldSlc0token01to0intclrShift = 12
	Register0intclrFieldSlc0token01to0intclrMask  = 0x1000
)

func (r *Register0intclrType) SetSlc0token01to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0token01to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0token01to0intclrMask)
	}
}

const (
	Register0intclrFieldSlc0token11to0intclrShift = 13
	Register0intclrFieldSlc0token11to0intclrMask  = 0x2000
)

func (r *Register0intclrType) SetSlc0token11to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0token11to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0token11to0intclrMask)
	}
}

const (
	Register0intclrFieldSlc0txdoneintclrShift = 14
	Register0intclrFieldSlc0txdoneintclrMask  = 0x4000
)

func (r *Register0intclrType) SetSlc0txdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txdoneintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txsuceofintclrShift = 15
	Register0intclrFieldSlc0txsuceofintclrMask  = 0x8000
)

func (r *Register0intclrType) SetSlc0txsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txsuceofintclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxdoneintclrShift = 16
	Register0intclrFieldSlc0rxdoneintclrMask  = 0x10000
)

func (r *Register0intclrType) SetSlc0rxdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxdoneintclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxeofintclrShift = 17
	Register0intclrFieldSlc0rxeofintclrMask  = 0x20000
)

func (r *Register0intclrType) SetSlc0rxeofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxeofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxeofintclrMask)
	}
}

const (
	Register0intclrFieldSlc0tohostintclrShift = 18
	Register0intclrFieldSlc0tohostintclrMask  = 0x40000
)

func (r *Register0intclrType) SetSlc0tohostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0tohostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0tohostintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txdscrerrintclrShift = 19
	Register0intclrFieldSlc0txdscrerrintclrMask  = 0x80000
)

func (r *Register0intclrType) SetSlc0txdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txdscrerrintclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxdscrerrintclrShift = 20
	Register0intclrFieldSlc0rxdscrerrintclrMask  = 0x100000
)

func (r *Register0intclrType) SetSlc0rxdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxdscrerrintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txdscremptyintclrShift = 21
	Register0intclrFieldSlc0txdscremptyintclrMask  = 0x200000
)

func (r *Register0intclrType) SetSlc0txdscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txdscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txdscremptyintclrMask)
	}
}

const (
	Register0intclrFieldSlc0hostrdackintclrShift = 22
	Register0intclrFieldSlc0hostrdackintclrMask  = 0x400000
)

func (r *Register0intclrType) SetSlc0hostrdackintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0hostrdackintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0hostrdackintclrMask)
	}
}

const (
	Register0intclrFieldSlc0wrretrydoneintclrShift = 23
	Register0intclrFieldSlc0wrretrydoneintclrMask  = 0x800000
)

func (r *Register0intclrType) SetSlc0wrretrydoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0wrretrydoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0wrretrydoneintclrMask)
	}
}

const (
	Register0intclrFieldSlc0txerreofintclrShift = 24
	Register0intclrFieldSlc0txerreofintclrMask  = 0x1000000
)

func (r *Register0intclrType) SetSlc0txerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0txerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0txerreofintclrMask)
	}
}

const (
	Register0intclrFieldCmddtcintclrShift = 25
	Register0intclrFieldCmddtcintclrMask  = 0x2000000
)

func (r *Register0intclrType) SetCmddtcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldCmddtcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldCmddtcintclrMask)
	}
}

const (
	Register0intclrFieldSlc0rxquickeofintclrShift = 26
	Register0intclrFieldSlc0rxquickeofintclrMask  = 0x4000000
)

func (r *Register0intclrType) SetSlc0rxquickeofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intclrFieldSlc0rxquickeofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intclrFieldSlc0rxquickeofintclrMask)
	}
}

type Register1intrawType uint32

func (r *Register1intrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intrawFieldFrhostbit8intrawShift = 0
	Register1intrawFieldFrhostbit8intrawMask  = 0x1
)

func (r *Register1intrawType) GetFrhostbit8intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit8intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit9intrawShift = 1
	Register1intrawFieldFrhostbit9intrawMask  = 0x2
)

func (r *Register1intrawType) GetFrhostbit9intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit9intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit10intrawShift = 2
	Register1intrawFieldFrhostbit10intrawMask  = 0x4
)

func (r *Register1intrawType) GetFrhostbit10intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit10intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit11intrawShift = 3
	Register1intrawFieldFrhostbit11intrawMask  = 0x8
)

func (r *Register1intrawType) GetFrhostbit11intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit11intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit12intrawShift = 4
	Register1intrawFieldFrhostbit12intrawMask  = 0x10
)

func (r *Register1intrawType) GetFrhostbit12intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit12intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit13intrawShift = 5
	Register1intrawFieldFrhostbit13intrawMask  = 0x20
)

func (r *Register1intrawType) GetFrhostbit13intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit13intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit14intrawShift = 6
	Register1intrawFieldFrhostbit14intrawMask  = 0x40
)

func (r *Register1intrawType) GetFrhostbit14intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit14intrawMask) != 0
}

const (
	Register1intrawFieldFrhostbit15intrawShift = 7
	Register1intrawFieldFrhostbit15intrawMask  = 0x80
)

func (r *Register1intrawType) GetFrhostbit15intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldFrhostbit15intrawMask) != 0
}

const (
	Register1intrawFieldSlc1rxstartintrawShift = 8
	Register1intrawFieldSlc1rxstartintrawMask  = 0x100
)

func (r *Register1intrawType) GetSlc1rxstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1rxstartintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txstartintrawShift = 9
	Register1intrawFieldSlc1txstartintrawMask  = 0x200
)

func (r *Register1intrawType) GetSlc1txstartintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txstartintrawMask) != 0
}

const (
	Register1intrawFieldSlc1rxudfintrawShift = 10
	Register1intrawFieldSlc1rxudfintrawMask  = 0x400
)

func (r *Register1intrawType) GetSlc1rxudfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1rxudfintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txovfintrawShift = 11
	Register1intrawFieldSlc1txovfintrawMask  = 0x800
)

func (r *Register1intrawType) GetSlc1txovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txovfintrawMask) != 0
}

const (
	Register1intrawFieldSlc1token01to0intrawShift = 12
	Register1intrawFieldSlc1token01to0intrawMask  = 0x1000
)

func (r *Register1intrawType) GetSlc1token01to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1token01to0intrawMask) != 0
}

const (
	Register1intrawFieldSlc1token11to0intrawShift = 13
	Register1intrawFieldSlc1token11to0intrawMask  = 0x2000
)

func (r *Register1intrawType) GetSlc1token11to0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1token11to0intrawMask) != 0
}

const (
	Register1intrawFieldSlc1txdoneintrawShift = 14
	Register1intrawFieldSlc1txdoneintrawMask  = 0x4000
)

func (r *Register1intrawType) GetSlc1txdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txdoneintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txsuceofintrawShift = 15
	Register1intrawFieldSlc1txsuceofintrawMask  = 0x8000
)

func (r *Register1intrawType) GetSlc1txsuceofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txsuceofintrawMask) != 0
}

const (
	Register1intrawFieldSlc1rxdoneintrawShift = 16
	Register1intrawFieldSlc1rxdoneintrawMask  = 0x10000
)

func (r *Register1intrawType) GetSlc1rxdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1rxdoneintrawMask) != 0
}

const (
	Register1intrawFieldSlc1rxeofintrawShift = 17
	Register1intrawFieldSlc1rxeofintrawMask  = 0x20000
)

func (r *Register1intrawType) GetSlc1rxeofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1rxeofintrawMask) != 0
}

const (
	Register1intrawFieldSlc1tohostintrawShift = 18
	Register1intrawFieldSlc1tohostintrawMask  = 0x40000
)

func (r *Register1intrawType) GetSlc1tohostintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1tohostintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txdscrerrintrawShift = 19
	Register1intrawFieldSlc1txdscrerrintrawMask  = 0x80000
)

func (r *Register1intrawType) GetSlc1txdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txdscrerrintrawMask) != 0
}

const (
	Register1intrawFieldSlc1rxdscrerrintrawShift = 20
	Register1intrawFieldSlc1rxdscrerrintrawMask  = 0x100000
)

func (r *Register1intrawType) GetSlc1rxdscrerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1rxdscrerrintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txdscremptyintrawShift = 21
	Register1intrawFieldSlc1txdscremptyintrawMask  = 0x200000
)

func (r *Register1intrawType) GetSlc1txdscremptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txdscremptyintrawMask) != 0
}

const (
	Register1intrawFieldSlc1hostrdackintrawShift = 22
	Register1intrawFieldSlc1hostrdackintrawMask  = 0x400000
)

func (r *Register1intrawType) GetSlc1hostrdackintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1hostrdackintrawMask) != 0
}

const (
	Register1intrawFieldSlc1wrretrydoneintrawShift = 23
	Register1intrawFieldSlc1wrretrydoneintrawMask  = 0x800000
)

func (r *Register1intrawType) GetSlc1wrretrydoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1wrretrydoneintrawMask) != 0
}

const (
	Register1intrawFieldSlc1txerreofintrawShift = 24
	Register1intrawFieldSlc1txerreofintrawMask  = 0x1000000
)

func (r *Register1intrawType) GetSlc1txerreofintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intrawFieldSlc1txerreofintrawMask) != 0
}

type Register1intstType uint32

func (r *Register1intstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intstFieldFrhostbit8intstShift = 0
	Register1intstFieldFrhostbit8intstMask  = 0x1
)

func (r *Register1intstType) GetFrhostbit8intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit8intstMask) != 0
}

const (
	Register1intstFieldFrhostbit9intstShift = 1
	Register1intstFieldFrhostbit9intstMask  = 0x2
)

func (r *Register1intstType) GetFrhostbit9intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit9intstMask) != 0
}

const (
	Register1intstFieldFrhostbit10intstShift = 2
	Register1intstFieldFrhostbit10intstMask  = 0x4
)

func (r *Register1intstType) GetFrhostbit10intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit10intstMask) != 0
}

const (
	Register1intstFieldFrhostbit11intstShift = 3
	Register1intstFieldFrhostbit11intstMask  = 0x8
)

func (r *Register1intstType) GetFrhostbit11intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit11intstMask) != 0
}

const (
	Register1intstFieldFrhostbit12intstShift = 4
	Register1intstFieldFrhostbit12intstMask  = 0x10
)

func (r *Register1intstType) GetFrhostbit12intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit12intstMask) != 0
}

const (
	Register1intstFieldFrhostbit13intstShift = 5
	Register1intstFieldFrhostbit13intstMask  = 0x20
)

func (r *Register1intstType) GetFrhostbit13intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit13intstMask) != 0
}

const (
	Register1intstFieldFrhostbit14intstShift = 6
	Register1intstFieldFrhostbit14intstMask  = 0x40
)

func (r *Register1intstType) GetFrhostbit14intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit14intstMask) != 0
}

const (
	Register1intstFieldFrhostbit15intstShift = 7
	Register1intstFieldFrhostbit15intstMask  = 0x80
)

func (r *Register1intstType) GetFrhostbit15intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldFrhostbit15intstMask) != 0
}

const (
	Register1intstFieldSlc1rxstartintstShift = 8
	Register1intstFieldSlc1rxstartintstMask  = 0x100
)

func (r *Register1intstType) GetSlc1rxstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1rxstartintstMask) != 0
}

const (
	Register1intstFieldSlc1txstartintstShift = 9
	Register1intstFieldSlc1txstartintstMask  = 0x200
)

func (r *Register1intstType) GetSlc1txstartintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txstartintstMask) != 0
}

const (
	Register1intstFieldSlc1rxudfintstShift = 10
	Register1intstFieldSlc1rxudfintstMask  = 0x400
)

func (r *Register1intstType) GetSlc1rxudfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1rxudfintstMask) != 0
}

const (
	Register1intstFieldSlc1txovfintstShift = 11
	Register1intstFieldSlc1txovfintstMask  = 0x800
)

func (r *Register1intstType) GetSlc1txovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txovfintstMask) != 0
}

const (
	Register1intstFieldSlc1token01to0intstShift = 12
	Register1intstFieldSlc1token01to0intstMask  = 0x1000
)

func (r *Register1intstType) GetSlc1token01to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1token01to0intstMask) != 0
}

const (
	Register1intstFieldSlc1token11to0intstShift = 13
	Register1intstFieldSlc1token11to0intstMask  = 0x2000
)

func (r *Register1intstType) GetSlc1token11to0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1token11to0intstMask) != 0
}

const (
	Register1intstFieldSlc1txdoneintstShift = 14
	Register1intstFieldSlc1txdoneintstMask  = 0x4000
)

func (r *Register1intstType) GetSlc1txdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txdoneintstMask) != 0
}

const (
	Register1intstFieldSlc1txsuceofintstShift = 15
	Register1intstFieldSlc1txsuceofintstMask  = 0x8000
)

func (r *Register1intstType) GetSlc1txsuceofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txsuceofintstMask) != 0
}

const (
	Register1intstFieldSlc1rxdoneintstShift = 16
	Register1intstFieldSlc1rxdoneintstMask  = 0x10000
)

func (r *Register1intstType) GetSlc1rxdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1rxdoneintstMask) != 0
}

const (
	Register1intstFieldSlc1rxeofintstShift = 17
	Register1intstFieldSlc1rxeofintstMask  = 0x20000
)

func (r *Register1intstType) GetSlc1rxeofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1rxeofintstMask) != 0
}

const (
	Register1intstFieldSlc1tohostintstShift = 18
	Register1intstFieldSlc1tohostintstMask  = 0x40000
)

func (r *Register1intstType) GetSlc1tohostintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1tohostintstMask) != 0
}

const (
	Register1intstFieldSlc1txdscrerrintstShift = 19
	Register1intstFieldSlc1txdscrerrintstMask  = 0x80000
)

func (r *Register1intstType) GetSlc1txdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txdscrerrintstMask) != 0
}

const (
	Register1intstFieldSlc1rxdscrerrintstShift = 20
	Register1intstFieldSlc1rxdscrerrintstMask  = 0x100000
)

func (r *Register1intstType) GetSlc1rxdscrerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1rxdscrerrintstMask) != 0
}

const (
	Register1intstFieldSlc1txdscremptyintstShift = 21
	Register1intstFieldSlc1txdscremptyintstMask  = 0x200000
)

func (r *Register1intstType) GetSlc1txdscremptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txdscremptyintstMask) != 0
}

const (
	Register1intstFieldSlc1hostrdackintstShift = 22
	Register1intstFieldSlc1hostrdackintstMask  = 0x400000
)

func (r *Register1intstType) GetSlc1hostrdackintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1hostrdackintstMask) != 0
}

const (
	Register1intstFieldSlc1wrretrydoneintstShift = 23
	Register1intstFieldSlc1wrretrydoneintstMask  = 0x800000
)

func (r *Register1intstType) GetSlc1wrretrydoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1wrretrydoneintstMask) != 0
}

const (
	Register1intstFieldSlc1txerreofintstShift = 24
	Register1intstFieldSlc1txerreofintstMask  = 0x1000000
)

func (r *Register1intstType) GetSlc1txerreofintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intstFieldSlc1txerreofintstMask) != 0
}

type Register1intenaType uint32

func (r *Register1intenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intenaFieldFrhostbit8intenaShift = 0
	Register1intenaFieldFrhostbit8intenaMask  = 0x1
)

func (r *Register1intenaType) GetFrhostbit8intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit8intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit8intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit8intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit8intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit9intenaShift = 1
	Register1intenaFieldFrhostbit9intenaMask  = 0x2
)

func (r *Register1intenaType) GetFrhostbit9intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit9intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit9intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit9intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit9intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit10intenaShift = 2
	Register1intenaFieldFrhostbit10intenaMask  = 0x4
)

func (r *Register1intenaType) GetFrhostbit10intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit10intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit10intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit10intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit10intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit11intenaShift = 3
	Register1intenaFieldFrhostbit11intenaMask  = 0x8
)

func (r *Register1intenaType) GetFrhostbit11intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit11intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit11intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit11intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit11intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit12intenaShift = 4
	Register1intenaFieldFrhostbit12intenaMask  = 0x10
)

func (r *Register1intenaType) GetFrhostbit12intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit12intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit12intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit12intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit12intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit13intenaShift = 5
	Register1intenaFieldFrhostbit13intenaMask  = 0x20
)

func (r *Register1intenaType) GetFrhostbit13intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit13intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit13intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit13intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit13intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit14intenaShift = 6
	Register1intenaFieldFrhostbit14intenaMask  = 0x40
)

func (r *Register1intenaType) GetFrhostbit14intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit14intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit14intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit14intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit14intenaMask)
	}
}

const (
	Register1intenaFieldFrhostbit15intenaShift = 7
	Register1intenaFieldFrhostbit15intenaMask  = 0x80
)

func (r *Register1intenaType) GetFrhostbit15intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldFrhostbit15intenaMask) != 0
}

func (r *Register1intenaType) SetFrhostbit15intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldFrhostbit15intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldFrhostbit15intenaMask)
	}
}

const (
	Register1intenaFieldSlc1rxstartintenaShift = 8
	Register1intenaFieldSlc1rxstartintenaMask  = 0x100
)

func (r *Register1intenaType) GetSlc1rxstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1rxstartintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1rxstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1rxstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1rxstartintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txstartintenaShift = 9
	Register1intenaFieldSlc1txstartintenaMask  = 0x200
)

func (r *Register1intenaType) GetSlc1txstartintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txstartintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txstartintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txstartintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txstartintenaMask)
	}
}

const (
	Register1intenaFieldSlc1rxudfintenaShift = 10
	Register1intenaFieldSlc1rxudfintenaMask  = 0x400
)

func (r *Register1intenaType) GetSlc1rxudfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1rxudfintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1rxudfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1rxudfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1rxudfintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txovfintenaShift = 11
	Register1intenaFieldSlc1txovfintenaMask  = 0x800
)

func (r *Register1intenaType) GetSlc1txovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txovfintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txovfintenaMask)
	}
}

const (
	Register1intenaFieldSlc1token01to0intenaShift = 12
	Register1intenaFieldSlc1token01to0intenaMask  = 0x1000
)

func (r *Register1intenaType) GetSlc1token01to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1token01to0intenaMask) != 0
}

func (r *Register1intenaType) SetSlc1token01to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1token01to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1token01to0intenaMask)
	}
}

const (
	Register1intenaFieldSlc1token11to0intenaShift = 13
	Register1intenaFieldSlc1token11to0intenaMask  = 0x2000
)

func (r *Register1intenaType) GetSlc1token11to0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1token11to0intenaMask) != 0
}

func (r *Register1intenaType) SetSlc1token11to0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1token11to0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1token11to0intenaMask)
	}
}

const (
	Register1intenaFieldSlc1txdoneintenaShift = 14
	Register1intenaFieldSlc1txdoneintenaMask  = 0x4000
)

func (r *Register1intenaType) GetSlc1txdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txdoneintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txdoneintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txsuceofintenaShift = 15
	Register1intenaFieldSlc1txsuceofintenaMask  = 0x8000
)

func (r *Register1intenaType) GetSlc1txsuceofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txsuceofintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txsuceofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txsuceofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txsuceofintenaMask)
	}
}

const (
	Register1intenaFieldSlc1rxdoneintenaShift = 16
	Register1intenaFieldSlc1rxdoneintenaMask  = 0x10000
)

func (r *Register1intenaType) GetSlc1rxdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1rxdoneintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1rxdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1rxdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1rxdoneintenaMask)
	}
}

const (
	Register1intenaFieldSlc1rxeofintenaShift = 17
	Register1intenaFieldSlc1rxeofintenaMask  = 0x20000
)

func (r *Register1intenaType) GetSlc1rxeofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1rxeofintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1rxeofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1rxeofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1rxeofintenaMask)
	}
}

const (
	Register1intenaFieldSlc1tohostintenaShift = 18
	Register1intenaFieldSlc1tohostintenaMask  = 0x40000
)

func (r *Register1intenaType) GetSlc1tohostintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1tohostintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1tohostintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1tohostintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1tohostintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txdscrerrintenaShift = 19
	Register1intenaFieldSlc1txdscrerrintenaMask  = 0x80000
)

func (r *Register1intenaType) GetSlc1txdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txdscrerrintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txdscrerrintenaMask)
	}
}

const (
	Register1intenaFieldSlc1rxdscrerrintenaShift = 20
	Register1intenaFieldSlc1rxdscrerrintenaMask  = 0x100000
)

func (r *Register1intenaType) GetSlc1rxdscrerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1rxdscrerrintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1rxdscrerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1rxdscrerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1rxdscrerrintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txdscremptyintenaShift = 21
	Register1intenaFieldSlc1txdscremptyintenaMask  = 0x200000
)

func (r *Register1intenaType) GetSlc1txdscremptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txdscremptyintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txdscremptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txdscremptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txdscremptyintenaMask)
	}
}

const (
	Register1intenaFieldSlc1hostrdackintenaShift = 22
	Register1intenaFieldSlc1hostrdackintenaMask  = 0x400000
)

func (r *Register1intenaType) GetSlc1hostrdackintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1hostrdackintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1hostrdackintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1hostrdackintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1hostrdackintenaMask)
	}
}

const (
	Register1intenaFieldSlc1wrretrydoneintenaShift = 23
	Register1intenaFieldSlc1wrretrydoneintenaMask  = 0x800000
)

func (r *Register1intenaType) GetSlc1wrretrydoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1wrretrydoneintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1wrretrydoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1wrretrydoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1wrretrydoneintenaMask)
	}
}

const (
	Register1intenaFieldSlc1txerreofintenaShift = 24
	Register1intenaFieldSlc1txerreofintenaMask  = 0x1000000
)

func (r *Register1intenaType) GetSlc1txerreofintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intenaFieldSlc1txerreofintenaMask) != 0
}

func (r *Register1intenaType) SetSlc1txerreofintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intenaFieldSlc1txerreofintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intenaFieldSlc1txerreofintenaMask)
	}
}

type Register1intclrType uint32

func (r *Register1intclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intclrFieldFrhostbit8intclrShift = 0
	Register1intclrFieldFrhostbit8intclrMask  = 0x1
)

func (r *Register1intclrType) SetFrhostbit8intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit8intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit8intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit9intclrShift = 1
	Register1intclrFieldFrhostbit9intclrMask  = 0x2
)

func (r *Register1intclrType) SetFrhostbit9intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit9intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit9intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit10intclrShift = 2
	Register1intclrFieldFrhostbit10intclrMask  = 0x4
)

func (r *Register1intclrType) SetFrhostbit10intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit10intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit10intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit11intclrShift = 3
	Register1intclrFieldFrhostbit11intclrMask  = 0x8
)

func (r *Register1intclrType) SetFrhostbit11intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit11intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit11intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit12intclrShift = 4
	Register1intclrFieldFrhostbit12intclrMask  = 0x10
)

func (r *Register1intclrType) SetFrhostbit12intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit12intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit12intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit13intclrShift = 5
	Register1intclrFieldFrhostbit13intclrMask  = 0x20
)

func (r *Register1intclrType) SetFrhostbit13intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit13intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit13intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit14intclrShift = 6
	Register1intclrFieldFrhostbit14intclrMask  = 0x40
)

func (r *Register1intclrType) SetFrhostbit14intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit14intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit14intclrMask)
	}
}

const (
	Register1intclrFieldFrhostbit15intclrShift = 7
	Register1intclrFieldFrhostbit15intclrMask  = 0x80
)

func (r *Register1intclrType) SetFrhostbit15intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldFrhostbit15intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldFrhostbit15intclrMask)
	}
}

const (
	Register1intclrFieldSlc1rxstartintclrShift = 8
	Register1intclrFieldSlc1rxstartintclrMask  = 0x100
)

func (r *Register1intclrType) SetSlc1rxstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1rxstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1rxstartintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txstartintclrShift = 9
	Register1intclrFieldSlc1txstartintclrMask  = 0x200
)

func (r *Register1intclrType) SetSlc1txstartintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txstartintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txstartintclrMask)
	}
}

const (
	Register1intclrFieldSlc1rxudfintclrShift = 10
	Register1intclrFieldSlc1rxudfintclrMask  = 0x400
)

func (r *Register1intclrType) SetSlc1rxudfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1rxudfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1rxudfintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txovfintclrShift = 11
	Register1intclrFieldSlc1txovfintclrMask  = 0x800
)

func (r *Register1intclrType) SetSlc1txovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txovfintclrMask)
	}
}

const (
	Register1intclrFieldSlc1token01to0intclrShift = 12
	Register1intclrFieldSlc1token01to0intclrMask  = 0x1000
)

func (r *Register1intclrType) SetSlc1token01to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1token01to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1token01to0intclrMask)
	}
}

const (
	Register1intclrFieldSlc1token11to0intclrShift = 13
	Register1intclrFieldSlc1token11to0intclrMask  = 0x2000
)

func (r *Register1intclrType) SetSlc1token11to0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1token11to0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1token11to0intclrMask)
	}
}

const (
	Register1intclrFieldSlc1txdoneintclrShift = 14
	Register1intclrFieldSlc1txdoneintclrMask  = 0x4000
)

func (r *Register1intclrType) SetSlc1txdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txdoneintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txsuceofintclrShift = 15
	Register1intclrFieldSlc1txsuceofintclrMask  = 0x8000
)

func (r *Register1intclrType) SetSlc1txsuceofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txsuceofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txsuceofintclrMask)
	}
}

const (
	Register1intclrFieldSlc1rxdoneintclrShift = 16
	Register1intclrFieldSlc1rxdoneintclrMask  = 0x10000
)

func (r *Register1intclrType) SetSlc1rxdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1rxdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1rxdoneintclrMask)
	}
}

const (
	Register1intclrFieldSlc1rxeofintclrShift = 17
	Register1intclrFieldSlc1rxeofintclrMask  = 0x20000
)

func (r *Register1intclrType) SetSlc1rxeofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1rxeofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1rxeofintclrMask)
	}
}

const (
	Register1intclrFieldSlc1tohostintclrShift = 18
	Register1intclrFieldSlc1tohostintclrMask  = 0x40000
)

func (r *Register1intclrType) SetSlc1tohostintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1tohostintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1tohostintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txdscrerrintclrShift = 19
	Register1intclrFieldSlc1txdscrerrintclrMask  = 0x80000
)

func (r *Register1intclrType) SetSlc1txdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txdscrerrintclrMask)
	}
}

const (
	Register1intclrFieldSlc1rxdscrerrintclrShift = 20
	Register1intclrFieldSlc1rxdscrerrintclrMask  = 0x100000
)

func (r *Register1intclrType) SetSlc1rxdscrerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1rxdscrerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1rxdscrerrintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txdscremptyintclrShift = 21
	Register1intclrFieldSlc1txdscremptyintclrMask  = 0x200000
)

func (r *Register1intclrType) SetSlc1txdscremptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txdscremptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txdscremptyintclrMask)
	}
}

const (
	Register1intclrFieldSlc1hostrdackintclrShift = 22
	Register1intclrFieldSlc1hostrdackintclrMask  = 0x400000
)

func (r *Register1intclrType) SetSlc1hostrdackintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1hostrdackintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1hostrdackintclrMask)
	}
}

const (
	Register1intclrFieldSlc1wrretrydoneintclrShift = 23
	Register1intclrFieldSlc1wrretrydoneintclrMask  = 0x800000
)

func (r *Register1intclrType) SetSlc1wrretrydoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1wrretrydoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1wrretrydoneintclrMask)
	}
}

const (
	Register1intclrFieldSlc1txerreofintclrShift = 24
	Register1intclrFieldSlc1txerreofintclrMask  = 0x1000000
)

func (r *Register1intclrType) SetSlc1txerreofintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intclrFieldSlc1txerreofintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intclrFieldSlc1txerreofintclrMask)
	}
}

type RegisterRxstatusType uint32

func (r *RegisterRxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxstatusFieldSlc0rxfullShift = 0
	RegisterRxstatusFieldSlc0rxfullMask  = 0x1
)

func (r *RegisterRxstatusType) GetSlc0rxfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxstatusFieldSlc0rxfullMask) != 0
}

const (
	RegisterRxstatusFieldSlc0rxemptyShift = 1
	RegisterRxstatusFieldSlc0rxemptyMask  = 0x2
)

func (r *RegisterRxstatusType) GetSlc0rxempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxstatusFieldSlc0rxemptyMask) != 0
}

const (
	RegisterRxstatusFieldSlc1rxfullShift = 16
	RegisterRxstatusFieldSlc1rxfullMask  = 0x10000
)

func (r *RegisterRxstatusType) GetSlc1rxfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxstatusFieldSlc1rxfullMask) != 0
}

const (
	RegisterRxstatusFieldSlc1rxemptyShift = 17
	RegisterRxstatusFieldSlc1rxemptyMask  = 0x20000
)

func (r *RegisterRxstatusType) GetSlc1rxempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxstatusFieldSlc1rxemptyMask) != 0
}

type Register0rxfifopushType uint32

func (r *Register0rxfifopushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxfifopushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxfifopushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxfifopushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxfifopushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxfifopushFieldSlc0rxfifowdataShift = 0
	Register0rxfifopushFieldSlc0rxfifowdataMask  = 0x1ff
)

func (r *Register0rxfifopushType) GetSlc0rxfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0rxfifopushFieldSlc0rxfifowdataMask) >> Register0rxfifopushFieldSlc0rxfifowdataShift)
}

func (r *Register0rxfifopushType) SetSlc0rxfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0rxfifopushFieldSlc0rxfifowdataMask)|(uint32(value)<<Register0rxfifopushFieldSlc0rxfifowdataShift))
}

const (
	Register0rxfifopushFieldSlc0rxfifopushShift = 16
	Register0rxfifopushFieldSlc0rxfifopushMask  = 0x10000
)

func (r *Register0rxfifopushType) GetSlc0rxfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0rxfifopushFieldSlc0rxfifopushMask) != 0
}

func (r *Register0rxfifopushType) SetSlc0rxfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0rxfifopushFieldSlc0rxfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0rxfifopushFieldSlc0rxfifopushMask)
	}
}

type Register1rxfifopushType uint32

func (r *Register1rxfifopushType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1rxfifopushType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1rxfifopushType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1rxfifopushType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1rxfifopushType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1rxfifopushFieldSlc1rxfifowdataShift = 0
	Register1rxfifopushFieldSlc1rxfifowdataMask  = 0x1ff
)

func (r *Register1rxfifopushType) GetSlc1rxfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register1rxfifopushFieldSlc1rxfifowdataMask) >> Register1rxfifopushFieldSlc1rxfifowdataShift)
}

func (r *Register1rxfifopushType) SetSlc1rxfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register1rxfifopushFieldSlc1rxfifowdataMask)|(uint32(value)<<Register1rxfifopushFieldSlc1rxfifowdataShift))
}

const (
	Register1rxfifopushFieldSlc1rxfifopushShift = 16
	Register1rxfifopushFieldSlc1rxfifopushMask  = 0x10000
)

func (r *Register1rxfifopushType) GetSlc1rxfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxfifopushFieldSlc1rxfifopushMask) != 0
}

func (r *Register1rxfifopushType) SetSlc1rxfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1rxfifopushFieldSlc1rxfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1rxfifopushFieldSlc1rxfifopushMask)
	}
}

type RegisterTxstatusType uint32

func (r *RegisterTxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxstatusFieldSlc0txfullShift = 0
	RegisterTxstatusFieldSlc0txfullMask  = 0x1
)

func (r *RegisterTxstatusType) GetSlc0txfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxstatusFieldSlc0txfullMask) != 0
}

const (
	RegisterTxstatusFieldSlc0txemptyShift = 1
	RegisterTxstatusFieldSlc0txemptyMask  = 0x2
)

func (r *RegisterTxstatusType) GetSlc0txempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxstatusFieldSlc0txemptyMask) != 0
}

const (
	RegisterTxstatusFieldSlc1txfullShift = 16
	RegisterTxstatusFieldSlc1txfullMask  = 0x10000
)

func (r *RegisterTxstatusType) GetSlc1txfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxstatusFieldSlc1txfullMask) != 0
}

const (
	RegisterTxstatusFieldSlc1txemptyShift = 17
	RegisterTxstatusFieldSlc1txemptyMask  = 0x20000
)

func (r *RegisterTxstatusType) GetSlc1txempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxstatusFieldSlc1txemptyMask) != 0
}

type Register0txfifopopType uint32

func (r *Register0txfifopopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txfifopopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txfifopopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txfifopopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txfifopopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txfifopopFieldSlc0txfifordataShift = 0
	Register0txfifopopFieldSlc0txfifordataMask  = 0x7ff
)

func (r *Register0txfifopopType) GetSlc0txfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0txfifopopFieldSlc0txfifordataMask) >> Register0txfifopopFieldSlc0txfifordataShift)
}

const (
	Register0txfifopopFieldSlc0txfifopopShift = 16
	Register0txfifopopFieldSlc0txfifopopMask  = 0x10000
)

func (r *Register0txfifopopType) GetSlc0txfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0txfifopopFieldSlc0txfifopopMask) != 0
}

func (r *Register0txfifopopType) SetSlc0txfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0txfifopopFieldSlc0txfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0txfifopopFieldSlc0txfifopopMask)
	}
}

type Register1txfifopopType uint32

func (r *Register1txfifopopType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txfifopopType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txfifopopType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txfifopopType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txfifopopType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txfifopopFieldSlc1txfifordataShift = 0
	Register1txfifopopFieldSlc1txfifordataMask  = 0x7ff
)

func (r *Register1txfifopopType) GetSlc1txfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register1txfifopopFieldSlc1txfifordataMask) >> Register1txfifopopFieldSlc1txfifordataShift)
}

const (
	Register1txfifopopFieldSlc1txfifopopShift = 16
	Register1txfifopopFieldSlc1txfifopopMask  = 0x10000
)

func (r *Register1txfifopopType) GetSlc1txfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1txfifopopFieldSlc1txfifopopMask) != 0
}

func (r *Register1txfifopopType) SetSlc1txfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1txfifopopFieldSlc1txfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1txfifopopFieldSlc1txfifopopMask)
	}
}

type Register0rxlinkType uint32

func (r *Register0rxlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxlinkFieldSlc0rxlinkaddrShift = 0
	Register0rxlinkFieldSlc0rxlinkaddrMask  = 0xfffff
)

func (r *Register0rxlinkType) GetSlc0rxlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxlinkFieldSlc0rxlinkaddrMask) >> Register0rxlinkFieldSlc0rxlinkaddrShift)
}

func (r *Register0rxlinkType) SetSlc0rxlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0rxlinkFieldSlc0rxlinkaddrMask)|(uint32(value)<<Register0rxlinkFieldSlc0rxlinkaddrShift))
}

const (
	Register0rxlinkFieldSlc0rxlinkstopShift = 28
	Register0rxlinkFieldSlc0rxlinkstopMask  = 0x10000000
)

func (r *Register0rxlinkType) GetSlc0rxlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0rxlinkFieldSlc0rxlinkstopMask) != 0
}

func (r *Register0rxlinkType) SetSlc0rxlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0rxlinkFieldSlc0rxlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0rxlinkFieldSlc0rxlinkstopMask)
	}
}

const (
	Register0rxlinkFieldSlc0rxlinkstartShift = 29
	Register0rxlinkFieldSlc0rxlinkstartMask  = 0x20000000
)

func (r *Register0rxlinkType) GetSlc0rxlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0rxlinkFieldSlc0rxlinkstartMask) != 0
}

func (r *Register0rxlinkType) SetSlc0rxlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0rxlinkFieldSlc0rxlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0rxlinkFieldSlc0rxlinkstartMask)
	}
}

const (
	Register0rxlinkFieldSlc0rxlinkrestartShift = 30
	Register0rxlinkFieldSlc0rxlinkrestartMask  = 0x40000000
)

func (r *Register0rxlinkType) GetSlc0rxlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0rxlinkFieldSlc0rxlinkrestartMask) != 0
}

func (r *Register0rxlinkType) SetSlc0rxlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0rxlinkFieldSlc0rxlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0rxlinkFieldSlc0rxlinkrestartMask)
	}
}

const (
	Register0rxlinkFieldSlc0rxlinkparkShift = 31
	Register0rxlinkFieldSlc0rxlinkparkMask  = 0x80000000
)

func (r *Register0rxlinkType) GetSlc0rxlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0rxlinkFieldSlc0rxlinkparkMask) != 0
}

type Register0txlinkType uint32

func (r *Register0txlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txlinkFieldSlc0txlinkaddrShift = 0
	Register0txlinkFieldSlc0txlinkaddrMask  = 0xfffff
)

func (r *Register0txlinkType) GetSlc0txlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txlinkFieldSlc0txlinkaddrMask) >> Register0txlinkFieldSlc0txlinkaddrShift)
}

func (r *Register0txlinkType) SetSlc0txlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0txlinkFieldSlc0txlinkaddrMask)|(uint32(value)<<Register0txlinkFieldSlc0txlinkaddrShift))
}

const (
	Register0txlinkFieldSlc0txlinkstopShift = 28
	Register0txlinkFieldSlc0txlinkstopMask  = 0x10000000
)

func (r *Register0txlinkType) GetSlc0txlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0txlinkFieldSlc0txlinkstopMask) != 0
}

func (r *Register0txlinkType) SetSlc0txlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0txlinkFieldSlc0txlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0txlinkFieldSlc0txlinkstopMask)
	}
}

const (
	Register0txlinkFieldSlc0txlinkstartShift = 29
	Register0txlinkFieldSlc0txlinkstartMask  = 0x20000000
)

func (r *Register0txlinkType) GetSlc0txlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0txlinkFieldSlc0txlinkstartMask) != 0
}

func (r *Register0txlinkType) SetSlc0txlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0txlinkFieldSlc0txlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0txlinkFieldSlc0txlinkstartMask)
	}
}

const (
	Register0txlinkFieldSlc0txlinkrestartShift = 30
	Register0txlinkFieldSlc0txlinkrestartMask  = 0x40000000
)

func (r *Register0txlinkType) GetSlc0txlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0txlinkFieldSlc0txlinkrestartMask) != 0
}

func (r *Register0txlinkType) SetSlc0txlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0txlinkFieldSlc0txlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0txlinkFieldSlc0txlinkrestartMask)
	}
}

const (
	Register0txlinkFieldSlc0txlinkparkShift = 31
	Register0txlinkFieldSlc0txlinkparkMask  = 0x80000000
)

func (r *Register0txlinkType) GetSlc0txlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0txlinkFieldSlc0txlinkparkMask) != 0
}

type Register1rxlinkType uint32

func (r *Register1rxlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1rxlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1rxlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1rxlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1rxlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1rxlinkFieldSlc1rxlinkaddrShift = 0
	Register1rxlinkFieldSlc1rxlinkaddrMask  = 0xfffff
)

func (r *Register1rxlinkType) GetSlc1rxlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1rxlinkaddrMask) >> Register1rxlinkFieldSlc1rxlinkaddrShift)
}

func (r *Register1rxlinkType) SetSlc1rxlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register1rxlinkFieldSlc1rxlinkaddrMask)|(uint32(value)<<Register1rxlinkFieldSlc1rxlinkaddrShift))
}

const (
	Register1rxlinkFieldSlc1btpacketShift = 20
	Register1rxlinkFieldSlc1btpacketMask  = 0x100000
)

func (r *Register1rxlinkType) GetSlc1btpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1btpacketMask) != 0
}

func (r *Register1rxlinkType) SetSlc1btpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1rxlinkFieldSlc1btpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1rxlinkFieldSlc1btpacketMask)
	}
}

const (
	Register1rxlinkFieldSlc1rxlinkstopShift = 28
	Register1rxlinkFieldSlc1rxlinkstopMask  = 0x10000000
)

func (r *Register1rxlinkType) GetSlc1rxlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1rxlinkstopMask) != 0
}

func (r *Register1rxlinkType) SetSlc1rxlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1rxlinkFieldSlc1rxlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1rxlinkFieldSlc1rxlinkstopMask)
	}
}

const (
	Register1rxlinkFieldSlc1rxlinkstartShift = 29
	Register1rxlinkFieldSlc1rxlinkstartMask  = 0x20000000
)

func (r *Register1rxlinkType) GetSlc1rxlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1rxlinkstartMask) != 0
}

func (r *Register1rxlinkType) SetSlc1rxlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1rxlinkFieldSlc1rxlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1rxlinkFieldSlc1rxlinkstartMask)
	}
}

const (
	Register1rxlinkFieldSlc1rxlinkrestartShift = 30
	Register1rxlinkFieldSlc1rxlinkrestartMask  = 0x40000000
)

func (r *Register1rxlinkType) GetSlc1rxlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1rxlinkrestartMask) != 0
}

func (r *Register1rxlinkType) SetSlc1rxlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1rxlinkFieldSlc1rxlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1rxlinkFieldSlc1rxlinkrestartMask)
	}
}

const (
	Register1rxlinkFieldSlc1rxlinkparkShift = 31
	Register1rxlinkFieldSlc1rxlinkparkMask  = 0x80000000
)

func (r *Register1rxlinkType) GetSlc1rxlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1rxlinkFieldSlc1rxlinkparkMask) != 0
}

type Register1txlinkType uint32

func (r *Register1txlinkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txlinkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txlinkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txlinkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txlinkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txlinkFieldSlc1txlinkaddrShift = 0
	Register1txlinkFieldSlc1txlinkaddrMask  = 0xfffff
)

func (r *Register1txlinkType) GetSlc1txlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txlinkFieldSlc1txlinkaddrMask) >> Register1txlinkFieldSlc1txlinkaddrShift)
}

func (r *Register1txlinkType) SetSlc1txlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register1txlinkFieldSlc1txlinkaddrMask)|(uint32(value)<<Register1txlinkFieldSlc1txlinkaddrShift))
}

const (
	Register1txlinkFieldSlc1txlinkstopShift = 28
	Register1txlinkFieldSlc1txlinkstopMask  = 0x10000000
)

func (r *Register1txlinkType) GetSlc1txlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1txlinkFieldSlc1txlinkstopMask) != 0
}

func (r *Register1txlinkType) SetSlc1txlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1txlinkFieldSlc1txlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1txlinkFieldSlc1txlinkstopMask)
	}
}

const (
	Register1txlinkFieldSlc1txlinkstartShift = 29
	Register1txlinkFieldSlc1txlinkstartMask  = 0x20000000
)

func (r *Register1txlinkType) GetSlc1txlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1txlinkFieldSlc1txlinkstartMask) != 0
}

func (r *Register1txlinkType) SetSlc1txlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1txlinkFieldSlc1txlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1txlinkFieldSlc1txlinkstartMask)
	}
}

const (
	Register1txlinkFieldSlc1txlinkrestartShift = 30
	Register1txlinkFieldSlc1txlinkrestartMask  = 0x40000000
)

func (r *Register1txlinkType) GetSlc1txlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1txlinkFieldSlc1txlinkrestartMask) != 0
}

func (r *Register1txlinkType) SetSlc1txlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1txlinkFieldSlc1txlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1txlinkFieldSlc1txlinkrestartMask)
	}
}

const (
	Register1txlinkFieldSlc1txlinkparkShift = 31
	Register1txlinkFieldSlc1txlinkparkMask  = 0x80000000
)

func (r *Register1txlinkType) GetSlc1txlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1txlinkFieldSlc1txlinkparkMask) != 0
}

type RegisterIntvectohostType uint32

func (r *RegisterIntvectohostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntvectohostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntvectohostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntvectohostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntvectohostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntvectohostFieldSlc0tohostintvecShift = 0
	RegisterIntvectohostFieldSlc0tohostintvecMask  = 0xff
)

func (r *RegisterIntvectohostType) SetSlc0tohostintvec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntvectohostFieldSlc0tohostintvecMask)|(uint32(value)<<RegisterIntvectohostFieldSlc0tohostintvecShift))
}

const (
	RegisterIntvectohostFieldSlc1tohostintvecShift = 16
	RegisterIntvectohostFieldSlc1tohostintvecMask  = 0xff0000
)

func (r *RegisterIntvectohostType) SetSlc1tohostintvec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntvectohostFieldSlc1tohostintvecMask)|(uint32(value)<<RegisterIntvectohostFieldSlc1tohostintvecShift))
}

type Register0token0Type uint32

func (r *Register0token0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0token0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0token0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0token0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0token0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0token0FieldSlc0token0wdataShift = 0
	Register0token0FieldSlc0token0wdataMask  = 0xfff
)

func (r *Register0token0Type) SetSlc0token0wdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0token0FieldSlc0token0wdataMask)|(uint32(value)<<Register0token0FieldSlc0token0wdataShift))
}

const (
	Register0token0FieldSlc0token0wrShift = 12
	Register0token0FieldSlc0token0wrMask  = 0x1000
)

func (r *Register0token0Type) SetSlc0token0wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token0FieldSlc0token0wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token0FieldSlc0token0wrMask)
	}
}

const (
	Register0token0FieldSlc0token0incShift = 13
	Register0token0FieldSlc0token0incMask  = 0x2000
)

func (r *Register0token0Type) SetSlc0token0inc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token0FieldSlc0token0incMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token0FieldSlc0token0incMask)
	}
}

const (
	Register0token0FieldSlc0token0incmoreShift = 14
	Register0token0FieldSlc0token0incmoreMask  = 0x4000
)

func (r *Register0token0Type) SetSlc0token0incmore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token0FieldSlc0token0incmoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token0FieldSlc0token0incmoreMask)
	}
}

const (
	Register0token0FieldSlc0token0Shift = 16
	Register0token0FieldSlc0token0Mask  = 0xfff0000
)

func (r *Register0token0Type) GetSlc0token0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0token0FieldSlc0token0Mask) >> Register0token0FieldSlc0token0Shift)
}

type Register0token1Type uint32

func (r *Register0token1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0token1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0token1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0token1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0token1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0token1FieldSlc0token1wdataShift = 0
	Register0token1FieldSlc0token1wdataMask  = 0xfff
)

func (r *Register0token1Type) SetSlc0token1wdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0token1FieldSlc0token1wdataMask)|(uint32(value)<<Register0token1FieldSlc0token1wdataShift))
}

const (
	Register0token1FieldSlc0token1wrShift = 12
	Register0token1FieldSlc0token1wrMask  = 0x1000
)

func (r *Register0token1Type) SetSlc0token1wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token1FieldSlc0token1wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token1FieldSlc0token1wrMask)
	}
}

const (
	Register0token1FieldSlc0token1incShift = 13
	Register0token1FieldSlc0token1incMask  = 0x2000
)

func (r *Register0token1Type) SetSlc0token1inc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token1FieldSlc0token1incMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token1FieldSlc0token1incMask)
	}
}

const (
	Register0token1FieldSlc0token1incmoreShift = 14
	Register0token1FieldSlc0token1incmoreMask  = 0x4000
)

func (r *Register0token1Type) SetSlc0token1incmore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0token1FieldSlc0token1incmoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0token1FieldSlc0token1incmoreMask)
	}
}

const (
	Register0token1FieldSlc0token1Shift = 16
	Register0token1FieldSlc0token1Mask  = 0xfff0000
)

func (r *Register0token1Type) GetSlc0token1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0token1FieldSlc0token1Mask) >> Register0token1FieldSlc0token1Shift)
}

type Register1token0Type uint32

func (r *Register1token0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1token0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1token0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1token0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1token0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1token0FieldSlc1token0wdataShift = 0
	Register1token0FieldSlc1token0wdataMask  = 0xfff
)

func (r *Register1token0Type) SetSlc1token0wdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register1token0FieldSlc1token0wdataMask)|(uint32(value)<<Register1token0FieldSlc1token0wdataShift))
}

const (
	Register1token0FieldSlc1token0wrShift = 12
	Register1token0FieldSlc1token0wrMask  = 0x1000
)

func (r *Register1token0Type) SetSlc1token0wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token0FieldSlc1token0wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token0FieldSlc1token0wrMask)
	}
}

const (
	Register1token0FieldSlc1token0incShift = 13
	Register1token0FieldSlc1token0incMask  = 0x2000
)

func (r *Register1token0Type) SetSlc1token0inc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token0FieldSlc1token0incMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token0FieldSlc1token0incMask)
	}
}

const (
	Register1token0FieldSlc1token0incmoreShift = 14
	Register1token0FieldSlc1token0incmoreMask  = 0x4000
)

func (r *Register1token0Type) SetSlc1token0incmore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token0FieldSlc1token0incmoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token0FieldSlc1token0incmoreMask)
	}
}

const (
	Register1token0FieldSlc1token0Shift = 16
	Register1token0FieldSlc1token0Mask  = 0xfff0000
)

func (r *Register1token0Type) GetSlc1token0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register1token0FieldSlc1token0Mask) >> Register1token0FieldSlc1token0Shift)
}

type Register1token1Type uint32

func (r *Register1token1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1token1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1token1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1token1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1token1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1token1FieldSlc1token1wdataShift = 0
	Register1token1FieldSlc1token1wdataMask  = 0xfff
)

func (r *Register1token1Type) SetSlc1token1wdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register1token1FieldSlc1token1wdataMask)|(uint32(value)<<Register1token1FieldSlc1token1wdataShift))
}

const (
	Register1token1FieldSlc1token1wrShift = 12
	Register1token1FieldSlc1token1wrMask  = 0x1000
)

func (r *Register1token1Type) SetSlc1token1wr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token1FieldSlc1token1wrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token1FieldSlc1token1wrMask)
	}
}

const (
	Register1token1FieldSlc1token1incShift = 13
	Register1token1FieldSlc1token1incMask  = 0x2000
)

func (r *Register1token1Type) SetSlc1token1inc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token1FieldSlc1token1incMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token1FieldSlc1token1incMask)
	}
}

const (
	Register1token1FieldSlc1token1incmoreShift = 14
	Register1token1FieldSlc1token1incmoreMask  = 0x4000
)

func (r *Register1token1Type) SetSlc1token1incmore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1token1FieldSlc1token1incmoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1token1FieldSlc1token1incmoreMask)
	}
}

const (
	Register1token1FieldSlc1token1Shift = 16
	Register1token1FieldSlc1token1Mask  = 0xfff0000
)

func (r *Register1token1Type) GetSlc1token1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register1token1FieldSlc1token1Mask) >> Register1token1FieldSlc1token1Shift)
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
	RegisterConf1FieldSlc0checkownerShift = 0
	RegisterConf1FieldSlc0checkownerMask  = 0x1
)

func (r *RegisterConf1Type) GetSlc0checkowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0checkownerMask) != 0
}

func (r *RegisterConf1Type) SetSlc0checkowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0checkownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0checkownerMask)
	}
}

const (
	RegisterConf1FieldSlc0txchecksumenShift = 1
	RegisterConf1FieldSlc0txchecksumenMask  = 0x2
)

func (r *RegisterConf1Type) GetSlc0txchecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0txchecksumenMask) != 0
}

func (r *RegisterConf1Type) SetSlc0txchecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0txchecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0txchecksumenMask)
	}
}

const (
	RegisterConf1FieldSlc0rxchecksumenShift = 2
	RegisterConf1FieldSlc0rxchecksumenMask  = 0x4
)

func (r *RegisterConf1Type) GetSlc0rxchecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0rxchecksumenMask) != 0
}

func (r *RegisterConf1Type) SetSlc0rxchecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0rxchecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0rxchecksumenMask)
	}
}

const (
	RegisterConf1FieldCmdholdenShift = 3
	RegisterConf1FieldCmdholdenMask  = 0x8
)

func (r *RegisterConf1Type) GetCmdholden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldCmdholdenMask) != 0
}

func (r *RegisterConf1Type) SetCmdholden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldCmdholdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldCmdholdenMask)
	}
}

const (
	RegisterConf1FieldSlc0lenautoclrShift = 4
	RegisterConf1FieldSlc0lenautoclrMask  = 0x10
)

func (r *RegisterConf1Type) GetSlc0lenautoclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0lenautoclrMask) != 0
}

func (r *RegisterConf1Type) SetSlc0lenautoclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0lenautoclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0lenautoclrMask)
	}
}

const (
	RegisterConf1FieldSlc0txstitchenShift = 5
	RegisterConf1FieldSlc0txstitchenMask  = 0x20
)

func (r *RegisterConf1Type) GetSlc0txstitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0txstitchenMask) != 0
}

func (r *RegisterConf1Type) SetSlc0txstitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0txstitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0txstitchenMask)
	}
}

const (
	RegisterConf1FieldSlc0rxstitchenShift = 6
	RegisterConf1FieldSlc0rxstitchenMask  = 0x40
)

func (r *RegisterConf1Type) GetSlc0rxstitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc0rxstitchenMask) != 0
}

func (r *RegisterConf1Type) SetSlc0rxstitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc0rxstitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc0rxstitchenMask)
	}
}

const (
	RegisterConf1FieldSlc1checkownerShift = 16
	RegisterConf1FieldSlc1checkownerMask  = 0x10000
)

func (r *RegisterConf1Type) GetSlc1checkowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc1checkownerMask) != 0
}

func (r *RegisterConf1Type) SetSlc1checkowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc1checkownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc1checkownerMask)
	}
}

const (
	RegisterConf1FieldSlc1txchecksumenShift = 17
	RegisterConf1FieldSlc1txchecksumenMask  = 0x20000
)

func (r *RegisterConf1Type) GetSlc1txchecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc1txchecksumenMask) != 0
}

func (r *RegisterConf1Type) SetSlc1txchecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc1txchecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc1txchecksumenMask)
	}
}

const (
	RegisterConf1FieldSlc1rxchecksumenShift = 18
	RegisterConf1FieldSlc1rxchecksumenMask  = 0x40000
)

func (r *RegisterConf1Type) GetSlc1rxchecksumen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc1rxchecksumenMask) != 0
}

func (r *RegisterConf1Type) SetSlc1rxchecksumen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc1rxchecksumenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc1rxchecksumenMask)
	}
}

const (
	RegisterConf1FieldHostintlevelselShift = 19
	RegisterConf1FieldHostintlevelselMask  = 0x80000
)

func (r *RegisterConf1Type) GetHostintlevelsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldHostintlevelselMask) != 0
}

func (r *RegisterConf1Type) SetHostintlevelsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldHostintlevelselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldHostintlevelselMask)
	}
}

const (
	RegisterConf1FieldSlc1txstitchenShift = 20
	RegisterConf1FieldSlc1txstitchenMask  = 0x100000
)

func (r *RegisterConf1Type) GetSlc1txstitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc1txstitchenMask) != 0
}

func (r *RegisterConf1Type) SetSlc1txstitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc1txstitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc1txstitchenMask)
	}
}

const (
	RegisterConf1FieldSlc1rxstitchenShift = 21
	RegisterConf1FieldSlc1rxstitchenMask  = 0x200000
)

func (r *RegisterConf1Type) GetSlc1rxstitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldSlc1rxstitchenMask) != 0
}

func (r *RegisterConf1Type) SetSlc1rxstitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldSlc1rxstitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldSlc1rxstitchenMask)
	}
}

const (
	RegisterConf1FieldClkenShift = 22
	RegisterConf1FieldClkenMask  = 0x400000
)

func (r *RegisterConf1Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldClkenMask) != 0
}

func (r *RegisterConf1Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldClkenMask)
	}
}

type Register0state0Type uint32

func (r *Register0state0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0state0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0state0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0state0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0state0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0state0FieldSlc0state0Shift = 0
	Register0state0FieldSlc0state0Mask  = 0xffffffff
)

func (r *Register0state0Type) GetSlc0state0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0state0FieldSlc0state0Mask) >> Register0state0FieldSlc0state0Shift)
}

type Register0state1Type uint32

func (r *Register0state1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0state1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0state1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0state1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0state1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0state1FieldSlc0state1Shift = 0
	Register0state1FieldSlc0state1Mask  = 0xffffffff
)

func (r *Register0state1Type) GetSlc0state1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0state1FieldSlc0state1Mask) >> Register0state1FieldSlc0state1Shift)
}

type Register1state0Type uint32

func (r *Register1state0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1state0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1state0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1state0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1state0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1state0FieldSlc1state0Shift = 0
	Register1state0FieldSlc1state0Mask  = 0xffffffff
)

func (r *Register1state0Type) GetSlc1state0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1state0FieldSlc1state0Mask) >> Register1state0FieldSlc1state0Shift)
}

type Register1state1Type uint32

func (r *Register1state1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1state1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1state1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1state1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1state1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1state1FieldSlc1state1Shift = 0
	Register1state1FieldSlc1state1Mask  = 0xffffffff
)

func (r *Register1state1Type) GetSlc1state1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1state1FieldSlc1state1Mask) >> Register1state1FieldSlc1state1Shift)
}

type RegisterBridgeconfType uint32

func (r *RegisterBridgeconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBridgeconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBridgeconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBridgeconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBridgeconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBridgeconfFieldTxeofenaShift = 0
	RegisterBridgeconfFieldTxeofenaMask  = 0x3f
)

func (r *RegisterBridgeconfType) GetTxeofena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldTxeofenaMask) >> RegisterBridgeconfFieldTxeofenaShift)
}

func (r *RegisterBridgeconfType) SetTxeofena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldTxeofenaMask)|(uint32(value)<<RegisterBridgeconfFieldTxeofenaShift))
}

const (
	RegisterBridgeconfFieldFifomapenaShift = 8
	RegisterBridgeconfFieldFifomapenaMask  = 0xf00
)

func (r *RegisterBridgeconfType) GetFifomapena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldFifomapenaMask) >> RegisterBridgeconfFieldFifomapenaShift)
}

func (r *RegisterBridgeconfType) SetFifomapena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldFifomapenaMask)|(uint32(value)<<RegisterBridgeconfFieldFifomapenaShift))
}

const (
	RegisterBridgeconfFieldSlc0txdummymodeShift = 12
	RegisterBridgeconfFieldSlc0txdummymodeMask  = 0x1000
)

func (r *RegisterBridgeconfType) GetSlc0txdummymode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldSlc0txdummymodeMask) != 0
}

func (r *RegisterBridgeconfType) SetSlc0txdummymode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBridgeconfFieldSlc0txdummymodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldSlc0txdummymodeMask)
	}
}

const (
	RegisterBridgeconfFieldHdamap128kShift = 13
	RegisterBridgeconfFieldHdamap128kMask  = 0x2000
)

func (r *RegisterBridgeconfType) GetHdamap128k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldHdamap128kMask) != 0
}

func (r *RegisterBridgeconfType) SetHdamap128k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBridgeconfFieldHdamap128kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldHdamap128kMask)
	}
}

const (
	RegisterBridgeconfFieldSlc1txdummymodeShift = 14
	RegisterBridgeconfFieldSlc1txdummymodeMask  = 0x4000
)

func (r *RegisterBridgeconfType) GetSlc1txdummymode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldSlc1txdummymodeMask) != 0
}

func (r *RegisterBridgeconfType) SetSlc1txdummymode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBridgeconfFieldSlc1txdummymodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldSlc1txdummymodeMask)
	}
}

const (
	RegisterBridgeconfFieldTxpushidlenumShift = 16
	RegisterBridgeconfFieldTxpushidlenumMask  = 0xffff0000
)

func (r *RegisterBridgeconfType) GetTxpushidlenum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBridgeconfFieldTxpushidlenumMask) >> RegisterBridgeconfFieldTxpushidlenumShift)
}

func (r *RegisterBridgeconfType) SetTxpushidlenum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBridgeconfFieldTxpushidlenumMask)|(uint32(value)<<RegisterBridgeconfFieldTxpushidlenumShift))
}

type Register0toeofdesaddrType uint32

func (r *Register0toeofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0toeofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0toeofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0toeofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0toeofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0toeofdesaddrFieldSlc0toeofdesaddrShift = 0
	Register0toeofdesaddrFieldSlc0toeofdesaddrMask  = 0xffffffff
)

func (r *Register0toeofdesaddrType) GetSlc0toeofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0toeofdesaddrFieldSlc0toeofdesaddrMask) >> Register0toeofdesaddrFieldSlc0toeofdesaddrShift)
}

type Register0txeofdesaddrType uint32

func (r *Register0txeofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txeofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txeofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txeofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txeofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txeofdesaddrFieldSlc0txsuceofdesaddrShift = 0
	Register0txeofdesaddrFieldSlc0txsuceofdesaddrMask  = 0xffffffff
)

func (r *Register0txeofdesaddrType) GetSlc0txsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txeofdesaddrFieldSlc0txsuceofdesaddrMask) >> Register0txeofdesaddrFieldSlc0txsuceofdesaddrShift)
}

type Register0toeofbfrdesaddrType uint32

func (r *Register0toeofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0toeofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0toeofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0toeofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0toeofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0toeofbfrdesaddrFieldSlc0toeofbfrdesaddrShift = 0
	Register0toeofbfrdesaddrFieldSlc0toeofbfrdesaddrMask  = 0xffffffff
)

func (r *Register0toeofbfrdesaddrType) GetSlc0toeofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0toeofbfrdesaddrFieldSlc0toeofbfrdesaddrMask) >> Register0toeofbfrdesaddrFieldSlc0toeofbfrdesaddrShift)
}

type Register1toeofdesaddrType uint32

func (r *Register1toeofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1toeofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1toeofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1toeofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1toeofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1toeofdesaddrFieldSlc1toeofdesaddrShift = 0
	Register1toeofdesaddrFieldSlc1toeofdesaddrMask  = 0xffffffff
)

func (r *Register1toeofdesaddrType) GetSlc1toeofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1toeofdesaddrFieldSlc1toeofdesaddrMask) >> Register1toeofdesaddrFieldSlc1toeofdesaddrShift)
}

type Register1txeofdesaddrType uint32

func (r *Register1txeofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txeofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txeofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txeofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txeofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txeofdesaddrFieldSlc1txsuceofdesaddrShift = 0
	Register1txeofdesaddrFieldSlc1txsuceofdesaddrMask  = 0xffffffff
)

func (r *Register1txeofdesaddrType) GetSlc1txsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txeofdesaddrFieldSlc1txsuceofdesaddrMask) >> Register1txeofdesaddrFieldSlc1txsuceofdesaddrShift)
}

type Register1toeofbfrdesaddrType uint32

func (r *Register1toeofbfrdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1toeofbfrdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1toeofbfrdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1toeofbfrdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1toeofbfrdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1toeofbfrdesaddrFieldSlc1toeofbfrdesaddrShift = 0
	Register1toeofbfrdesaddrFieldSlc1toeofbfrdesaddrMask  = 0xffffffff
)

func (r *Register1toeofbfrdesaddrType) GetSlc1toeofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1toeofbfrdesaddrFieldSlc1toeofbfrdesaddrMask) >> Register1toeofbfrdesaddrFieldSlc1toeofbfrdesaddrShift)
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

type RegisterSdiostType uint32

func (r *RegisterSdiostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdiostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdiostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdiostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdiostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdiostFieldCmdstShift = 0
	RegisterSdiostFieldCmdstMask  = 0x7
)

func (r *RegisterSdiostType) GetCmdst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldCmdstMask) >> RegisterSdiostFieldCmdstShift)
}

const (
	RegisterSdiostFieldFuncstShift = 4
	RegisterSdiostFieldFuncstMask  = 0xf0
)

func (r *RegisterSdiostType) GetFuncst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldFuncstMask) >> RegisterSdiostFieldFuncstShift)
}

const (
	RegisterSdiostFieldSdiowakeupShift = 8
	RegisterSdiostFieldSdiowakeupMask  = 0x100
)

func (r *RegisterSdiostType) GetSdiowakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldSdiowakeupMask) != 0
}

const (
	RegisterSdiostFieldBusstShift = 12
	RegisterSdiostFieldBusstMask  = 0x7000
)

func (r *RegisterSdiostType) GetBusst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldBusstMask) >> RegisterSdiostFieldBusstShift)
}

const (
	RegisterSdiostFieldFunc1accstateShift = 16
	RegisterSdiostFieldFunc1accstateMask  = 0x1f0000
)

func (r *RegisterSdiostType) GetFunc1accstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldFunc1accstateMask) >> RegisterSdiostFieldFunc1accstateShift)
}

const (
	RegisterSdiostFieldFunc2accstateShift = 24
	RegisterSdiostFieldFunc2accstateMask  = 0x1f000000
)

func (r *RegisterSdiostType) GetFunc2accstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiostFieldFunc2accstateMask) >> RegisterSdiostFieldFunc2accstateShift)
}

type RegisterRxdscrconfType uint32

func (r *RegisterRxdscrconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdscrconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdscrconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdscrconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdscrconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdscrconfFieldSlc0tokennoreplaceShift = 0
	RegisterRxdscrconfFieldSlc0tokennoreplaceMask  = 0x1
)

func (r *RegisterRxdscrconfType) GetSlc0tokennoreplace() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0tokennoreplaceMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc0tokennoreplace(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc0tokennoreplaceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0tokennoreplaceMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc0infornoreplaceShift = 1
	RegisterRxdscrconfFieldSlc0infornoreplaceMask  = 0x2
)

func (r *RegisterRxdscrconfType) GetSlc0infornoreplace() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0infornoreplaceMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc0infornoreplace(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc0infornoreplaceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0infornoreplaceMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc0rxfillmodeShift = 2
	RegisterRxdscrconfFieldSlc0rxfillmodeMask  = 0x4
)

func (r *RegisterRxdscrconfType) GetSlc0rxfillmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0rxfillmodeMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc0rxfillmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc0rxfillmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0rxfillmodeMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc0rxeofmodeShift = 3
	RegisterRxdscrconfFieldSlc0rxeofmodeMask  = 0x8
)

func (r *RegisterRxdscrconfType) GetSlc0rxeofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0rxeofmodeMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc0rxeofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc0rxeofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0rxeofmodeMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc0rxfillenShift = 4
	RegisterRxdscrconfFieldSlc0rxfillenMask  = 0x10
)

func (r *RegisterRxdscrconfType) GetSlc0rxfillen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0rxfillenMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc0rxfillen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc0rxfillenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0rxfillenMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc0rdretrythresholdShift = 5
	RegisterRxdscrconfFieldSlc0rdretrythresholdMask  = 0xffe0
)

func (r *RegisterRxdscrconfType) GetSlc0rdretrythreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc0rdretrythresholdMask) >> RegisterRxdscrconfFieldSlc0rdretrythresholdShift)
}

func (r *RegisterRxdscrconfType) SetSlc0rdretrythreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc0rdretrythresholdMask)|(uint32(value)<<RegisterRxdscrconfFieldSlc0rdretrythresholdShift))
}

const (
	RegisterRxdscrconfFieldSlc1tokennoreplaceShift = 16
	RegisterRxdscrconfFieldSlc1tokennoreplaceMask  = 0x10000
)

func (r *RegisterRxdscrconfType) GetSlc1tokennoreplace() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1tokennoreplaceMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc1tokennoreplace(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc1tokennoreplaceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1tokennoreplaceMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc1infornoreplaceShift = 17
	RegisterRxdscrconfFieldSlc1infornoreplaceMask  = 0x20000
)

func (r *RegisterRxdscrconfType) GetSlc1infornoreplace() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1infornoreplaceMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc1infornoreplace(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc1infornoreplaceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1infornoreplaceMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc1rxfillmodeShift = 18
	RegisterRxdscrconfFieldSlc1rxfillmodeMask  = 0x40000
)

func (r *RegisterRxdscrconfType) GetSlc1rxfillmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1rxfillmodeMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc1rxfillmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc1rxfillmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1rxfillmodeMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc1rxeofmodeShift = 19
	RegisterRxdscrconfFieldSlc1rxeofmodeMask  = 0x80000
)

func (r *RegisterRxdscrconfType) GetSlc1rxeofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1rxeofmodeMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc1rxeofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc1rxeofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1rxeofmodeMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc1rxfillenShift = 20
	RegisterRxdscrconfFieldSlc1rxfillenMask  = 0x100000
)

func (r *RegisterRxdscrconfType) GetSlc1rxfillen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1rxfillenMask) != 0
}

func (r *RegisterRxdscrconfType) SetSlc1rxfillen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxdscrconfFieldSlc1rxfillenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1rxfillenMask)
	}
}

const (
	RegisterRxdscrconfFieldSlc1rdretrythresholdShift = 21
	RegisterRxdscrconfFieldSlc1rdretrythresholdMask  = 0xffe00000
)

func (r *RegisterRxdscrconfType) GetSlc1rdretrythreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxdscrconfFieldSlc1rdretrythresholdMask) >> RegisterRxdscrconfFieldSlc1rdretrythresholdShift)
}

func (r *RegisterRxdscrconfType) SetSlc1rdretrythreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxdscrconfFieldSlc1rdretrythresholdMask)|(uint32(value)<<RegisterRxdscrconfFieldSlc1rdretrythresholdShift))
}

type Register0txlinkdscrType uint32

func (r *Register0txlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txlinkdscrFieldSlc0txlinkdscrShift = 0
	Register0txlinkdscrFieldSlc0txlinkdscrMask  = 0xffffffff
)

func (r *Register0txlinkdscrType) GetSlc0txlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txlinkdscrFieldSlc0txlinkdscrMask) >> Register0txlinkdscrFieldSlc0txlinkdscrShift)
}

type Register0txlinkdscrbf0Type uint32

func (r *Register0txlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txlinkdscrbf0FieldSlc0txlinkdscrbf0Shift = 0
	Register0txlinkdscrbf0FieldSlc0txlinkdscrbf0Mask  = 0xffffffff
)

func (r *Register0txlinkdscrbf0Type) GetSlc0txlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txlinkdscrbf0FieldSlc0txlinkdscrbf0Mask) >> Register0txlinkdscrbf0FieldSlc0txlinkdscrbf0Shift)
}

type Register0txlinkdscrbf1Type uint32

func (r *Register0txlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txlinkdscrbf1FieldSlc0txlinkdscrbf1Shift = 0
	Register0txlinkdscrbf1FieldSlc0txlinkdscrbf1Mask  = 0xffffffff
)

func (r *Register0txlinkdscrbf1Type) GetSlc0txlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txlinkdscrbf1FieldSlc0txlinkdscrbf1Mask) >> Register0txlinkdscrbf1FieldSlc0txlinkdscrbf1Shift)
}

type Register0rxlinkdscrType uint32

func (r *Register0rxlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxlinkdscrFieldSlc0rxlinkdscrShift = 0
	Register0rxlinkdscrFieldSlc0rxlinkdscrMask  = 0xffffffff
)

func (r *Register0rxlinkdscrType) GetSlc0rxlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxlinkdscrFieldSlc0rxlinkdscrMask) >> Register0rxlinkdscrFieldSlc0rxlinkdscrShift)
}

type Register0rxlinkdscrbf0Type uint32

func (r *Register0rxlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxlinkdscrbf0FieldSlc0rxlinkdscrbf0Shift = 0
	Register0rxlinkdscrbf0FieldSlc0rxlinkdscrbf0Mask  = 0xffffffff
)

func (r *Register0rxlinkdscrbf0Type) GetSlc0rxlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxlinkdscrbf0FieldSlc0rxlinkdscrbf0Mask) >> Register0rxlinkdscrbf0FieldSlc0rxlinkdscrbf0Shift)
}

type Register0rxlinkdscrbf1Type uint32

func (r *Register0rxlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxlinkdscrbf1FieldSlc0rxlinkdscrbf1Shift = 0
	Register0rxlinkdscrbf1FieldSlc0rxlinkdscrbf1Mask  = 0xffffffff
)

func (r *Register0rxlinkdscrbf1Type) GetSlc0rxlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxlinkdscrbf1FieldSlc0rxlinkdscrbf1Mask) >> Register0rxlinkdscrbf1FieldSlc0rxlinkdscrbf1Shift)
}

type Register1txlinkdscrType uint32

func (r *Register1txlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txlinkdscrFieldSlc1txlinkdscrShift = 0
	Register1txlinkdscrFieldSlc1txlinkdscrMask  = 0xffffffff
)

func (r *Register1txlinkdscrType) GetSlc1txlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txlinkdscrFieldSlc1txlinkdscrMask) >> Register1txlinkdscrFieldSlc1txlinkdscrShift)
}

type Register1txlinkdscrbf0Type uint32

func (r *Register1txlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txlinkdscrbf0FieldSlc1txlinkdscrbf0Shift = 0
	Register1txlinkdscrbf0FieldSlc1txlinkdscrbf0Mask  = 0xffffffff
)

func (r *Register1txlinkdscrbf0Type) GetSlc1txlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txlinkdscrbf0FieldSlc1txlinkdscrbf0Mask) >> Register1txlinkdscrbf0FieldSlc1txlinkdscrbf0Shift)
}

type Register1txlinkdscrbf1Type uint32

func (r *Register1txlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txlinkdscrbf1FieldSlc1txlinkdscrbf1Shift = 0
	Register1txlinkdscrbf1FieldSlc1txlinkdscrbf1Mask  = 0xffffffff
)

func (r *Register1txlinkdscrbf1Type) GetSlc1txlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txlinkdscrbf1FieldSlc1txlinkdscrbf1Mask) >> Register1txlinkdscrbf1FieldSlc1txlinkdscrbf1Shift)
}

type Register1rxlinkdscrType uint32

func (r *Register1rxlinkdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1rxlinkdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1rxlinkdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1rxlinkdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1rxlinkdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1rxlinkdscrFieldSlc1rxlinkdscrShift = 0
	Register1rxlinkdscrFieldSlc1rxlinkdscrMask  = 0xffffffff
)

func (r *Register1rxlinkdscrType) GetSlc1rxlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1rxlinkdscrFieldSlc1rxlinkdscrMask) >> Register1rxlinkdscrFieldSlc1rxlinkdscrShift)
}

type Register1rxlinkdscrbf0Type uint32

func (r *Register1rxlinkdscrbf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1rxlinkdscrbf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1rxlinkdscrbf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1rxlinkdscrbf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1rxlinkdscrbf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1rxlinkdscrbf0FieldSlc1rxlinkdscrbf0Shift = 0
	Register1rxlinkdscrbf0FieldSlc1rxlinkdscrbf0Mask  = 0xffffffff
)

func (r *Register1rxlinkdscrbf0Type) GetSlc1rxlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1rxlinkdscrbf0FieldSlc1rxlinkdscrbf0Mask) >> Register1rxlinkdscrbf0FieldSlc1rxlinkdscrbf0Shift)
}

type Register1rxlinkdscrbf1Type uint32

func (r *Register1rxlinkdscrbf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1rxlinkdscrbf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1rxlinkdscrbf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1rxlinkdscrbf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1rxlinkdscrbf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1rxlinkdscrbf1FieldSlc1rxlinkdscrbf1Shift = 0
	Register1rxlinkdscrbf1FieldSlc1rxlinkdscrbf1Mask  = 0xffffffff
)

func (r *Register1rxlinkdscrbf1Type) GetSlc1rxlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1rxlinkdscrbf1FieldSlc1rxlinkdscrbf1Mask) >> Register1rxlinkdscrbf1FieldSlc1rxlinkdscrbf1Shift)
}

type Register0txerreofdesaddrType uint32

func (r *Register0txerreofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txerreofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txerreofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txerreofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txerreofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txerreofdesaddrFieldSlc0txerreofdesaddrShift = 0
	Register0txerreofdesaddrFieldSlc0txerreofdesaddrMask  = 0xffffffff
)

func (r *Register0txerreofdesaddrType) GetSlc0txerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txerreofdesaddrFieldSlc0txerreofdesaddrMask) >> Register0txerreofdesaddrFieldSlc0txerreofdesaddrShift)
}

type Register1txerreofdesaddrType uint32

func (r *Register1txerreofdesaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1txerreofdesaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1txerreofdesaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1txerreofdesaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1txerreofdesaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1txerreofdesaddrFieldSlc1txerreofdesaddrShift = 0
	Register1txerreofdesaddrFieldSlc1txerreofdesaddrMask  = 0xffffffff
)

func (r *Register1txerreofdesaddrType) GetSlc1txerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register1txerreofdesaddrFieldSlc1txerreofdesaddrMask) >> Register1txerreofdesaddrFieldSlc1txerreofdesaddrShift)
}

type RegisterTokenlatType uint32

func (r *RegisterTokenlatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTokenlatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTokenlatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTokenlatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTokenlatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTokenlatFieldSlc0tokenShift = 0
	RegisterTokenlatFieldSlc0tokenMask  = 0xfff
)

func (r *RegisterTokenlatType) GetSlc0token() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTokenlatFieldSlc0tokenMask) >> RegisterTokenlatFieldSlc0tokenShift)
}

const (
	RegisterTokenlatFieldSlc1tokenShift = 16
	RegisterTokenlatFieldSlc1tokenMask  = 0xfff0000
)

func (r *RegisterTokenlatType) GetSlc1token() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTokenlatFieldSlc1tokenMask) >> RegisterTokenlatFieldSlc1tokenShift)
}

type RegisterTxdscrconfType uint32

func (r *RegisterTxdscrconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxdscrconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxdscrconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxdscrconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxdscrconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxdscrconfFieldWrretrythresholdShift = 0
	RegisterTxdscrconfFieldWrretrythresholdMask  = 0x7ff
)

func (r *RegisterTxdscrconfType) GetWrretrythreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxdscrconfFieldWrretrythresholdMask) >> RegisterTxdscrconfFieldWrretrythresholdShift)
}

func (r *RegisterTxdscrconfType) SetWrretrythreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxdscrconfFieldWrretrythresholdMask)|(uint32(value)<<RegisterTxdscrconfFieldWrretrythresholdShift))
}

type RegisterCmdinfor0Type uint32

func (r *RegisterCmdinfor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdinfor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdinfor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdinfor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdinfor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdinfor0FieldCmdcontent0Shift = 0
	RegisterCmdinfor0FieldCmdcontent0Mask  = 0xffffffff
)

func (r *RegisterCmdinfor0Type) GetCmdcontent0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdinfor0FieldCmdcontent0Mask) >> RegisterCmdinfor0FieldCmdcontent0Shift)
}

type RegisterCmdinfor1Type uint32

func (r *RegisterCmdinfor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdinfor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdinfor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdinfor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdinfor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdinfor1FieldCmdcontent1Shift = 0
	RegisterCmdinfor1FieldCmdcontent1Mask  = 0xffffffff
)

func (r *RegisterCmdinfor1Type) GetCmdcontent1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdinfor1FieldCmdcontent1Mask) >> RegisterCmdinfor1FieldCmdcontent1Shift)
}

type Register0lenconfType uint32

func (r *Register0lenconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0lenconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0lenconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0lenconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0lenconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0lenconfFieldSlc0lenwdataShift = 0
	Register0lenconfFieldSlc0lenwdataMask  = 0xfffff
)

func (r *Register0lenconfType) SetSlc0lenwdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0lenwdataMask)|(uint32(value)<<Register0lenconfFieldSlc0lenwdataShift))
}

const (
	Register0lenconfFieldSlc0lenwrShift = 20
	Register0lenconfFieldSlc0lenwrMask  = 0x100000
)

func (r *Register0lenconfType) SetSlc0lenwr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0lenwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0lenwrMask)
	}
}

const (
	Register0lenconfFieldSlc0lenincShift = 21
	Register0lenconfFieldSlc0lenincMask  = 0x200000
)

func (r *Register0lenconfType) SetSlc0leninc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0lenincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0lenincMask)
	}
}

const (
	Register0lenconfFieldSlc0lenincmoreShift = 22
	Register0lenconfFieldSlc0lenincmoreMask  = 0x400000
)

func (r *Register0lenconfType) SetSlc0lenincmore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0lenincmoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0lenincmoreMask)
	}
}

const (
	Register0lenconfFieldSlc0rxpacketloadenShift = 23
	Register0lenconfFieldSlc0rxpacketloadenMask  = 0x800000
)

func (r *Register0lenconfType) GetSlc0rxpacketloaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0lenconfFieldSlc0rxpacketloadenMask) != 0
}

func (r *Register0lenconfType) SetSlc0rxpacketloaden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0rxpacketloadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0rxpacketloadenMask)
	}
}

const (
	Register0lenconfFieldSlc0txpacketloadenShift = 24
	Register0lenconfFieldSlc0txpacketloadenMask  = 0x1000000
)

func (r *Register0lenconfType) GetSlc0txpacketloaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0lenconfFieldSlc0txpacketloadenMask) != 0
}

func (r *Register0lenconfType) SetSlc0txpacketloaden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0txpacketloadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0txpacketloadenMask)
	}
}

const (
	Register0lenconfFieldSlc0rxgetuseddscrShift = 25
	Register0lenconfFieldSlc0rxgetuseddscrMask  = 0x2000000
)

func (r *Register0lenconfType) SetSlc0rxgetuseddscr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0rxgetuseddscrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0rxgetuseddscrMask)
	}
}

const (
	Register0lenconfFieldSlc0txgetuseddscrShift = 26
	Register0lenconfFieldSlc0txgetuseddscrMask  = 0x4000000
)

func (r *Register0lenconfType) SetSlc0txgetuseddscr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0lenconfFieldSlc0txgetuseddscrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0lenconfFieldSlc0txgetuseddscrMask)
	}
}

const (
	Register0lenconfFieldSlc0rxnewpktindShift = 27
	Register0lenconfFieldSlc0rxnewpktindMask  = 0x8000000
)

func (r *Register0lenconfType) GetSlc0rxnewpktind() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0lenconfFieldSlc0rxnewpktindMask) != 0
}

const (
	Register0lenconfFieldSlc0txnewpktindShift = 28
	Register0lenconfFieldSlc0txnewpktindMask  = 0x10000000
)

func (r *Register0lenconfType) GetSlc0txnewpktind() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0lenconfFieldSlc0txnewpktindMask) != 0
}

type Register0lengthType uint32

func (r *Register0lengthType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0lengthType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0lengthType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0lengthType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0lengthType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0lengthFieldSlc0lenShift = 0
	Register0lengthFieldSlc0lenMask  = 0xfffff
)

func (r *Register0lengthType) GetSlc0len() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0lengthFieldSlc0lenMask) >> Register0lengthFieldSlc0lenShift)
}

type Register0txpkthdscrType uint32

func (r *Register0txpkthdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txpkthdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txpkthdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txpkthdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txpkthdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txpkthdscrFieldSlc0txpkthdscraddrShift = 0
	Register0txpkthdscrFieldSlc0txpkthdscraddrMask  = 0xffffffff
)

func (r *Register0txpkthdscrType) GetSlc0txpkthdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txpkthdscrFieldSlc0txpkthdscraddrMask) >> Register0txpkthdscrFieldSlc0txpkthdscraddrShift)
}

func (r *Register0txpkthdscrType) SetSlc0txpkthdscraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0txpkthdscrFieldSlc0txpkthdscraddrMask)|(uint32(value)<<Register0txpkthdscrFieldSlc0txpkthdscraddrShift))
}

type Register0txpktedscrType uint32

func (r *Register0txpktedscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txpktedscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txpktedscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txpktedscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txpktedscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txpktedscrFieldSlc0txpktedscraddrShift = 0
	Register0txpktedscrFieldSlc0txpktedscraddrMask  = 0xffffffff
)

func (r *Register0txpktedscrType) GetSlc0txpktedscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txpktedscrFieldSlc0txpktedscraddrMask) >> Register0txpktedscrFieldSlc0txpktedscraddrShift)
}

func (r *Register0txpktedscrType) SetSlc0txpktedscraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0txpktedscrFieldSlc0txpktedscraddrMask)|(uint32(value)<<Register0txpktedscrFieldSlc0txpktedscraddrShift))
}

type Register0rxpkthdscrType uint32

func (r *Register0rxpkthdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxpkthdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxpkthdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxpkthdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxpkthdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxpkthdscrFieldSlc0rxpkthdscraddrShift = 0
	Register0rxpkthdscrFieldSlc0rxpkthdscraddrMask  = 0xffffffff
)

func (r *Register0rxpkthdscrType) GetSlc0rxpkthdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxpkthdscrFieldSlc0rxpkthdscraddrMask) >> Register0rxpkthdscrFieldSlc0rxpkthdscraddrShift)
}

func (r *Register0rxpkthdscrType) SetSlc0rxpkthdscraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0rxpkthdscrFieldSlc0rxpkthdscraddrMask)|(uint32(value)<<Register0rxpkthdscrFieldSlc0rxpkthdscraddrShift))
}

type Register0rxpktedscrType uint32

func (r *Register0rxpktedscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxpktedscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxpktedscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxpktedscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxpktedscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxpktedscrFieldSlc0rxpktedscraddrShift = 0
	Register0rxpktedscrFieldSlc0rxpktedscraddrMask  = 0xffffffff
)

func (r *Register0rxpktedscrType) GetSlc0rxpktedscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxpktedscrFieldSlc0rxpktedscraddrMask) >> Register0rxpktedscrFieldSlc0rxpktedscraddrShift)
}

func (r *Register0rxpktedscrType) SetSlc0rxpktedscraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0rxpktedscrFieldSlc0rxpktedscraddrMask)|(uint32(value)<<Register0rxpktedscrFieldSlc0rxpktedscraddrShift))
}

type Register0txpktuhdscrType uint32

func (r *Register0txpktuhdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txpktuhdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txpktuhdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txpktuhdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txpktuhdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txpktuhdscrFieldSlc0txpktstartdscraddrShift = 0
	Register0txpktuhdscrFieldSlc0txpktstartdscraddrMask  = 0xffffffff
)

func (r *Register0txpktuhdscrType) GetSlc0txpktstartdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txpktuhdscrFieldSlc0txpktstartdscraddrMask) >> Register0txpktuhdscrFieldSlc0txpktstartdscraddrShift)
}

type Register0txpktuedscrType uint32

func (r *Register0txpktuedscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0txpktuedscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0txpktuedscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0txpktuedscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0txpktuedscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0txpktuedscrFieldSlc0txpktenddscraddrShift = 0
	Register0txpktuedscrFieldSlc0txpktenddscraddrMask  = 0xffffffff
)

func (r *Register0txpktuedscrType) GetSlc0txpktenddscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0txpktuedscrFieldSlc0txpktenddscraddrMask) >> Register0txpktuedscrFieldSlc0txpktenddscraddrShift)
}

type Register0rxpktuhdscrType uint32

func (r *Register0rxpktuhdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxpktuhdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxpktuhdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxpktuhdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxpktuhdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxpktuhdscrFieldSlc0rxpktstartdscraddrShift = 0
	Register0rxpktuhdscrFieldSlc0rxpktstartdscraddrMask  = 0xffffffff
)

func (r *Register0rxpktuhdscrType) GetSlc0rxpktstartdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxpktuhdscrFieldSlc0rxpktstartdscraddrMask) >> Register0rxpktuhdscrFieldSlc0rxpktstartdscraddrShift)
}

type Register0rxpktuedscrType uint32

func (r *Register0rxpktuedscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0rxpktuedscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0rxpktuedscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0rxpktuedscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0rxpktuedscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0rxpktuedscrFieldSlc0rxpktenddscraddrShift = 0
	Register0rxpktuedscrFieldSlc0rxpktenddscraddrMask  = 0xffffffff
)

func (r *Register0rxpktuedscrType) GetSlc0rxpktenddscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0rxpktuedscrFieldSlc0rxpktenddscraddrMask) >> Register0rxpktuedscrFieldSlc0rxpktenddscraddrShift)
}

type RegisterSeqpositionType uint32

func (r *RegisterSeqpositionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSeqpositionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSeqpositionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSeqpositionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSeqpositionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSeqpositionFieldSlc0seqpositionShift = 0
	RegisterSeqpositionFieldSlc0seqpositionMask  = 0xff
)

func (r *RegisterSeqpositionType) GetSlc0seqposition() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSeqpositionFieldSlc0seqpositionMask) >> RegisterSeqpositionFieldSlc0seqpositionShift)
}

func (r *RegisterSeqpositionType) SetSlc0seqposition(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSeqpositionFieldSlc0seqpositionMask)|(uint32(value)<<RegisterSeqpositionFieldSlc0seqpositionShift))
}

const (
	RegisterSeqpositionFieldSlc1seqpositionShift = 8
	RegisterSeqpositionFieldSlc1seqpositionMask  = 0xff00
)

func (r *RegisterSeqpositionType) GetSlc1seqposition() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSeqpositionFieldSlc1seqpositionMask) >> RegisterSeqpositionFieldSlc1seqpositionShift)
}

func (r *RegisterSeqpositionType) SetSlc1seqposition(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSeqpositionFieldSlc1seqpositionMask)|(uint32(value)<<RegisterSeqpositionFieldSlc1seqpositionShift))
}

type Register0dscrrecconfType uint32

func (r *Register0dscrrecconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0dscrrecconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0dscrrecconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0dscrrecconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0dscrrecconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0dscrrecconfFieldSlc0rxdscrreclimShift = 0
	Register0dscrrecconfFieldSlc0rxdscrreclimMask  = 0x3ff
)

func (r *Register0dscrrecconfType) GetSlc0rxdscrreclim() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0dscrrecconfFieldSlc0rxdscrreclimMask) >> Register0dscrrecconfFieldSlc0rxdscrreclimShift)
}

func (r *Register0dscrrecconfType) SetSlc0rxdscrreclim(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0dscrrecconfFieldSlc0rxdscrreclimMask)|(uint32(value)<<Register0dscrrecconfFieldSlc0rxdscrreclimShift))
}

type RegisterSdiocrcst0Type uint32

func (r *RegisterSdiocrcst0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdiocrcst0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdiocrcst0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdiocrcst0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdiocrcst0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdiocrcst0FieldDat0crcerrcntShift = 0
	RegisterSdiocrcst0FieldDat0crcerrcntMask  = 0xff
)

func (r *RegisterSdiocrcst0Type) GetDat0crcerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst0FieldDat0crcerrcntMask) >> RegisterSdiocrcst0FieldDat0crcerrcntShift)
}

const (
	RegisterSdiocrcst0FieldDat1crcerrcntShift = 8
	RegisterSdiocrcst0FieldDat1crcerrcntMask  = 0xff00
)

func (r *RegisterSdiocrcst0Type) GetDat1crcerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst0FieldDat1crcerrcntMask) >> RegisterSdiocrcst0FieldDat1crcerrcntShift)
}

const (
	RegisterSdiocrcst0FieldDat2crcerrcntShift = 16
	RegisterSdiocrcst0FieldDat2crcerrcntMask  = 0xff0000
)

func (r *RegisterSdiocrcst0Type) GetDat2crcerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst0FieldDat2crcerrcntMask) >> RegisterSdiocrcst0FieldDat2crcerrcntShift)
}

const (
	RegisterSdiocrcst0FieldDat3crcerrcntShift = 24
	RegisterSdiocrcst0FieldDat3crcerrcntMask  = 0xff000000
)

func (r *RegisterSdiocrcst0Type) GetDat3crcerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst0FieldDat3crcerrcntMask) >> RegisterSdiocrcst0FieldDat3crcerrcntShift)
}

type RegisterSdiocrcst1Type uint32

func (r *RegisterSdiocrcst1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdiocrcst1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdiocrcst1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdiocrcst1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdiocrcst1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdiocrcst1FieldCmdcrcerrcntShift = 0
	RegisterSdiocrcst1FieldCmdcrcerrcntMask  = 0xff
)

func (r *RegisterSdiocrcst1Type) GetCmdcrcerrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst1FieldCmdcrcerrcntMask) >> RegisterSdiocrcst1FieldCmdcrcerrcntShift)
}

const (
	RegisterSdiocrcst1FieldErrcntclrShift = 31
	RegisterSdiocrcst1FieldErrcntclrMask  = 0x80000000
)

func (r *RegisterSdiocrcst1Type) GetErrcntclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdiocrcst1FieldErrcntclrMask) != 0
}

func (r *RegisterSdiocrcst1Type) SetErrcntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdiocrcst1FieldErrcntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdiocrcst1FieldErrcntclrMask)
	}
}

type Register0eofstartdesType uint32

func (r *Register0eofstartdesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0eofstartdesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0eofstartdesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0eofstartdesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0eofstartdesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0eofstartdesFieldSlc0eofstartdesaddrShift = 0
	Register0eofstartdesFieldSlc0eofstartdesaddrMask  = 0xffffffff
)

func (r *Register0eofstartdesType) GetSlc0eofstartdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0eofstartdesFieldSlc0eofstartdesaddrMask) >> Register0eofstartdesFieldSlc0eofstartdesaddrShift)
}

type Register0pushdscraddrType uint32

func (r *Register0pushdscraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0pushdscraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0pushdscraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0pushdscraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0pushdscraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0pushdscraddrFieldSlc0rxpushdscraddrShift = 0
	Register0pushdscraddrFieldSlc0rxpushdscraddrMask  = 0xffffffff
)

func (r *Register0pushdscraddrType) GetSlc0rxpushdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0pushdscraddrFieldSlc0rxpushdscraddrMask) >> Register0pushdscraddrFieldSlc0rxpushdscraddrShift)
}

type Register0donedscraddrType uint32

func (r *Register0donedscraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0donedscraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0donedscraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0donedscraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0donedscraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0donedscraddrFieldSlc0rxdonedscraddrShift = 0
	Register0donedscraddrFieldSlc0rxdonedscraddrMask  = 0xffffffff
)

func (r *Register0donedscraddrType) GetSlc0rxdonedscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0donedscraddrFieldSlc0rxdonedscraddrMask) >> Register0donedscraddrFieldSlc0rxdonedscraddrShift)
}

type Register0substartdesType uint32

func (r *Register0substartdesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0substartdesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0substartdesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0substartdesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0substartdesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0substartdesFieldSlc0subpacstartdscraddrShift = 0
	Register0substartdesFieldSlc0subpacstartdscraddrMask  = 0xffffffff
)

func (r *Register0substartdesType) GetSlc0subpacstartdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0substartdesFieldSlc0subpacstartdscraddrMask) >> Register0substartdesFieldSlc0subpacstartdscraddrShift)
}

type Register0dscrcntType uint32

func (r *Register0dscrcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0dscrcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0dscrcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0dscrcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0dscrcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0dscrcntFieldSlc0rxdscrcntlatShift = 0
	Register0dscrcntFieldSlc0rxdscrcntlatMask  = 0x3ff
)

func (r *Register0dscrcntType) GetSlc0rxdscrcntlat() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & Register0dscrcntFieldSlc0rxdscrcntlatMask) >> Register0dscrcntFieldSlc0rxdscrcntlatShift)
}

const (
	Register0dscrcntFieldSlc0rxgeteofoccShift = 16
	Register0dscrcntFieldSlc0rxgeteofoccMask  = 0x10000
)

func (r *Register0dscrcntType) GetSlc0rxgeteofocc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0dscrcntFieldSlc0rxgeteofoccMask) != 0
}

type Register0lenlimconfType uint32

func (r *Register0lenlimconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0lenlimconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0lenlimconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0lenlimconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0lenlimconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0lenlimconfFieldSlc0lenlimShift = 0
	Register0lenlimconfFieldSlc0lenlimMask  = 0xfffff
)

func (r *Register0lenlimconfType) GetSlc0lenlim() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & Register0lenlimconfFieldSlc0lenlimMask) >> Register0lenlimconfFieldSlc0lenlimShift)
}

func (r *Register0lenlimconfType) SetSlc0lenlim(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^Register0lenlimconfFieldSlc0lenlimMask)|(uint32(value)<<Register0lenlimconfFieldSlc0lenlimShift))
}

type Register0intst1Type uint32

func (r *Register0intst1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intst1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intst1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intst1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intst1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intst1FieldFrhostbit0intst1Shift = 0
	Register0intst1FieldFrhostbit0intst1Mask  = 0x1
)

func (r *Register0intst1Type) GetFrhostbit0intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit0intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit1intst1Shift = 1
	Register0intst1FieldFrhostbit1intst1Mask  = 0x2
)

func (r *Register0intst1Type) GetFrhostbit1intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit1intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit2intst1Shift = 2
	Register0intst1FieldFrhostbit2intst1Mask  = 0x4
)

func (r *Register0intst1Type) GetFrhostbit2intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit2intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit3intst1Shift = 3
	Register0intst1FieldFrhostbit3intst1Mask  = 0x8
)

func (r *Register0intst1Type) GetFrhostbit3intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit3intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit4intst1Shift = 4
	Register0intst1FieldFrhostbit4intst1Mask  = 0x10
)

func (r *Register0intst1Type) GetFrhostbit4intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit4intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit5intst1Shift = 5
	Register0intst1FieldFrhostbit5intst1Mask  = 0x20
)

func (r *Register0intst1Type) GetFrhostbit5intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit5intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit6intst1Shift = 6
	Register0intst1FieldFrhostbit6intst1Mask  = 0x40
)

func (r *Register0intst1Type) GetFrhostbit6intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit6intst1Mask) != 0
}

const (
	Register0intst1FieldFrhostbit7intst1Shift = 7
	Register0intst1FieldFrhostbit7intst1Mask  = 0x80
)

func (r *Register0intst1Type) GetFrhostbit7intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldFrhostbit7intst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxstartintst1Shift = 8
	Register0intst1FieldSlc0rxstartintst1Mask  = 0x100
)

func (r *Register0intst1Type) GetSlc0rxstartintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxstartintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txstartintst1Shift = 9
	Register0intst1FieldSlc0txstartintst1Mask  = 0x200
)

func (r *Register0intst1Type) GetSlc0txstartintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txstartintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxudfintst1Shift = 10
	Register0intst1FieldSlc0rxudfintst1Mask  = 0x400
)

func (r *Register0intst1Type) GetSlc0rxudfintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxudfintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txovfintst1Shift = 11
	Register0intst1FieldSlc0txovfintst1Mask  = 0x800
)

func (r *Register0intst1Type) GetSlc0txovfintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txovfintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0token01to0intst1Shift = 12
	Register0intst1FieldSlc0token01to0intst1Mask  = 0x1000
)

func (r *Register0intst1Type) GetSlc0token01to0intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0token01to0intst1Mask) != 0
}

const (
	Register0intst1FieldSlc0token11to0intst1Shift = 13
	Register0intst1FieldSlc0token11to0intst1Mask  = 0x2000
)

func (r *Register0intst1Type) GetSlc0token11to0intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0token11to0intst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txdoneintst1Shift = 14
	Register0intst1FieldSlc0txdoneintst1Mask  = 0x4000
)

func (r *Register0intst1Type) GetSlc0txdoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txdoneintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txsuceofintst1Shift = 15
	Register0intst1FieldSlc0txsuceofintst1Mask  = 0x8000
)

func (r *Register0intst1Type) GetSlc0txsuceofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txsuceofintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxdoneintst1Shift = 16
	Register0intst1FieldSlc0rxdoneintst1Mask  = 0x10000
)

func (r *Register0intst1Type) GetSlc0rxdoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxdoneintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxeofintst1Shift = 17
	Register0intst1FieldSlc0rxeofintst1Mask  = 0x20000
)

func (r *Register0intst1Type) GetSlc0rxeofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxeofintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0tohostintst1Shift = 18
	Register0intst1FieldSlc0tohostintst1Mask  = 0x40000
)

func (r *Register0intst1Type) GetSlc0tohostintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0tohostintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txdscrerrintst1Shift = 19
	Register0intst1FieldSlc0txdscrerrintst1Mask  = 0x80000
)

func (r *Register0intst1Type) GetSlc0txdscrerrintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txdscrerrintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxdscrerrintst1Shift = 20
	Register0intst1FieldSlc0rxdscrerrintst1Mask  = 0x100000
)

func (r *Register0intst1Type) GetSlc0rxdscrerrintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxdscrerrintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txdscremptyintst1Shift = 21
	Register0intst1FieldSlc0txdscremptyintst1Mask  = 0x200000
)

func (r *Register0intst1Type) GetSlc0txdscremptyintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txdscremptyintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0hostrdackintst1Shift = 22
	Register0intst1FieldSlc0hostrdackintst1Mask  = 0x400000
)

func (r *Register0intst1Type) GetSlc0hostrdackintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0hostrdackintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0wrretrydoneintst1Shift = 23
	Register0intst1FieldSlc0wrretrydoneintst1Mask  = 0x800000
)

func (r *Register0intst1Type) GetSlc0wrretrydoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0wrretrydoneintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0txerreofintst1Shift = 24
	Register0intst1FieldSlc0txerreofintst1Mask  = 0x1000000
)

func (r *Register0intst1Type) GetSlc0txerreofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0txerreofintst1Mask) != 0
}

const (
	Register0intst1FieldCmddtcintst1Shift = 25
	Register0intst1FieldCmddtcintst1Mask  = 0x2000000
)

func (r *Register0intst1Type) GetCmddtcintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldCmddtcintst1Mask) != 0
}

const (
	Register0intst1FieldSlc0rxquickeofintst1Shift = 26
	Register0intst1FieldSlc0rxquickeofintst1Mask  = 0x4000000
)

func (r *Register0intst1Type) GetSlc0rxquickeofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intst1FieldSlc0rxquickeofintst1Mask) != 0
}

type Register0intena1Type uint32

func (r *Register0intena1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register0intena1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register0intena1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register0intena1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register0intena1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register0intena1FieldFrhostbit0intena1Shift = 0
	Register0intena1FieldFrhostbit0intena1Mask  = 0x1
)

func (r *Register0intena1Type) GetFrhostbit0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit0intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit0intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit1intena1Shift = 1
	Register0intena1FieldFrhostbit1intena1Mask  = 0x2
)

func (r *Register0intena1Type) GetFrhostbit1intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit1intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit1intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit1intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit1intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit2intena1Shift = 2
	Register0intena1FieldFrhostbit2intena1Mask  = 0x4
)

func (r *Register0intena1Type) GetFrhostbit2intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit2intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit2intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit2intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit2intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit3intena1Shift = 3
	Register0intena1FieldFrhostbit3intena1Mask  = 0x8
)

func (r *Register0intena1Type) GetFrhostbit3intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit3intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit3intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit3intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit3intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit4intena1Shift = 4
	Register0intena1FieldFrhostbit4intena1Mask  = 0x10
)

func (r *Register0intena1Type) GetFrhostbit4intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit4intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit4intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit4intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit4intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit5intena1Shift = 5
	Register0intena1FieldFrhostbit5intena1Mask  = 0x20
)

func (r *Register0intena1Type) GetFrhostbit5intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit5intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit5intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit5intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit5intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit6intena1Shift = 6
	Register0intena1FieldFrhostbit6intena1Mask  = 0x40
)

func (r *Register0intena1Type) GetFrhostbit6intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit6intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit6intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit6intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit6intena1Mask)
	}
}

const (
	Register0intena1FieldFrhostbit7intena1Shift = 7
	Register0intena1FieldFrhostbit7intena1Mask  = 0x80
)

func (r *Register0intena1Type) GetFrhostbit7intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldFrhostbit7intena1Mask) != 0
}

func (r *Register0intena1Type) SetFrhostbit7intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldFrhostbit7intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldFrhostbit7intena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxstartintena1Shift = 8
	Register0intena1FieldSlc0rxstartintena1Mask  = 0x100
)

func (r *Register0intena1Type) GetSlc0rxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxstartintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxstartintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txstartintena1Shift = 9
	Register0intena1FieldSlc0txstartintena1Mask  = 0x200
)

func (r *Register0intena1Type) GetSlc0txstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txstartintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txstartintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxudfintena1Shift = 10
	Register0intena1FieldSlc0rxudfintena1Mask  = 0x400
)

func (r *Register0intena1Type) GetSlc0rxudfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxudfintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxudfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxudfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxudfintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txovfintena1Shift = 11
	Register0intena1FieldSlc0txovfintena1Mask  = 0x800
)

func (r *Register0intena1Type) GetSlc0txovfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txovfintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txovfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txovfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txovfintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0token01to0intena1Shift = 12
	Register0intena1FieldSlc0token01to0intena1Mask  = 0x1000
)

func (r *Register0intena1Type) GetSlc0token01to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0token01to0intena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0token01to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0token01to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0token01to0intena1Mask)
	}
}

const (
	Register0intena1FieldSlc0token11to0intena1Shift = 13
	Register0intena1FieldSlc0token11to0intena1Mask  = 0x2000
)

func (r *Register0intena1Type) GetSlc0token11to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0token11to0intena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0token11to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0token11to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0token11to0intena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txdoneintena1Shift = 14
	Register0intena1FieldSlc0txdoneintena1Mask  = 0x4000
)

func (r *Register0intena1Type) GetSlc0txdoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txdoneintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txdoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txdoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txdoneintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txsuceofintena1Shift = 15
	Register0intena1FieldSlc0txsuceofintena1Mask  = 0x8000
)

func (r *Register0intena1Type) GetSlc0txsuceofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txsuceofintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txsuceofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txsuceofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txsuceofintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxdoneintena1Shift = 16
	Register0intena1FieldSlc0rxdoneintena1Mask  = 0x10000
)

func (r *Register0intena1Type) GetSlc0rxdoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxdoneintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxdoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxdoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxdoneintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxeofintena1Shift = 17
	Register0intena1FieldSlc0rxeofintena1Mask  = 0x20000
)

func (r *Register0intena1Type) GetSlc0rxeofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxeofintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxeofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxeofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxeofintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0tohostintena1Shift = 18
	Register0intena1FieldSlc0tohostintena1Mask  = 0x40000
)

func (r *Register0intena1Type) GetSlc0tohostintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0tohostintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0tohostintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0tohostintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0tohostintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txdscrerrintena1Shift = 19
	Register0intena1FieldSlc0txdscrerrintena1Mask  = 0x80000
)

func (r *Register0intena1Type) GetSlc0txdscrerrintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txdscrerrintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txdscrerrintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txdscrerrintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txdscrerrintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxdscrerrintena1Shift = 20
	Register0intena1FieldSlc0rxdscrerrintena1Mask  = 0x100000
)

func (r *Register0intena1Type) GetSlc0rxdscrerrintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxdscrerrintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxdscrerrintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxdscrerrintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxdscrerrintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txdscremptyintena1Shift = 21
	Register0intena1FieldSlc0txdscremptyintena1Mask  = 0x200000
)

func (r *Register0intena1Type) GetSlc0txdscremptyintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txdscremptyintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txdscremptyintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txdscremptyintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txdscremptyintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0hostrdackintena1Shift = 22
	Register0intena1FieldSlc0hostrdackintena1Mask  = 0x400000
)

func (r *Register0intena1Type) GetSlc0hostrdackintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0hostrdackintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0hostrdackintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0hostrdackintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0hostrdackintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0wrretrydoneintena1Shift = 23
	Register0intena1FieldSlc0wrretrydoneintena1Mask  = 0x800000
)

func (r *Register0intena1Type) GetSlc0wrretrydoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0wrretrydoneintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0wrretrydoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0wrretrydoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0wrretrydoneintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0txerreofintena1Shift = 24
	Register0intena1FieldSlc0txerreofintena1Mask  = 0x1000000
)

func (r *Register0intena1Type) GetSlc0txerreofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0txerreofintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0txerreofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0txerreofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0txerreofintena1Mask)
	}
}

const (
	Register0intena1FieldCmddtcintena1Shift = 25
	Register0intena1FieldCmddtcintena1Mask  = 0x2000000
)

func (r *Register0intena1Type) GetCmddtcintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldCmddtcintena1Mask) != 0
}

func (r *Register0intena1Type) SetCmddtcintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldCmddtcintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldCmddtcintena1Mask)
	}
}

const (
	Register0intena1FieldSlc0rxquickeofintena1Shift = 26
	Register0intena1FieldSlc0rxquickeofintena1Mask  = 0x4000000
)

func (r *Register0intena1Type) GetSlc0rxquickeofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register0intena1FieldSlc0rxquickeofintena1Mask) != 0
}

func (r *Register0intena1Type) SetSlc0rxquickeofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register0intena1FieldSlc0rxquickeofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register0intena1FieldSlc0rxquickeofintena1Mask)
	}
}

type Register1intst1Type uint32

func (r *Register1intst1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intst1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intst1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intst1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intst1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intst1FieldFrhostbit8intst1Shift = 0
	Register1intst1FieldFrhostbit8intst1Mask  = 0x1
)

func (r *Register1intst1Type) GetFrhostbit8intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit8intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit9intst1Shift = 1
	Register1intst1FieldFrhostbit9intst1Mask  = 0x2
)

func (r *Register1intst1Type) GetFrhostbit9intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit9intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit10intst1Shift = 2
	Register1intst1FieldFrhostbit10intst1Mask  = 0x4
)

func (r *Register1intst1Type) GetFrhostbit10intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit10intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit11intst1Shift = 3
	Register1intst1FieldFrhostbit11intst1Mask  = 0x8
)

func (r *Register1intst1Type) GetFrhostbit11intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit11intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit12intst1Shift = 4
	Register1intst1FieldFrhostbit12intst1Mask  = 0x10
)

func (r *Register1intst1Type) GetFrhostbit12intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit12intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit13intst1Shift = 5
	Register1intst1FieldFrhostbit13intst1Mask  = 0x20
)

func (r *Register1intst1Type) GetFrhostbit13intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit13intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit14intst1Shift = 6
	Register1intst1FieldFrhostbit14intst1Mask  = 0x40
)

func (r *Register1intst1Type) GetFrhostbit14intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit14intst1Mask) != 0
}

const (
	Register1intst1FieldFrhostbit15intst1Shift = 7
	Register1intst1FieldFrhostbit15intst1Mask  = 0x80
)

func (r *Register1intst1Type) GetFrhostbit15intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldFrhostbit15intst1Mask) != 0
}

const (
	Register1intst1FieldSlc1rxstartintst1Shift = 8
	Register1intst1FieldSlc1rxstartintst1Mask  = 0x100
)

func (r *Register1intst1Type) GetSlc1rxstartintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1rxstartintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txstartintst1Shift = 9
	Register1intst1FieldSlc1txstartintst1Mask  = 0x200
)

func (r *Register1intst1Type) GetSlc1txstartintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txstartintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1rxudfintst1Shift = 10
	Register1intst1FieldSlc1rxudfintst1Mask  = 0x400
)

func (r *Register1intst1Type) GetSlc1rxudfintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1rxudfintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txovfintst1Shift = 11
	Register1intst1FieldSlc1txovfintst1Mask  = 0x800
)

func (r *Register1intst1Type) GetSlc1txovfintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txovfintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1token01to0intst1Shift = 12
	Register1intst1FieldSlc1token01to0intst1Mask  = 0x1000
)

func (r *Register1intst1Type) GetSlc1token01to0intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1token01to0intst1Mask) != 0
}

const (
	Register1intst1FieldSlc1token11to0intst1Shift = 13
	Register1intst1FieldSlc1token11to0intst1Mask  = 0x2000
)

func (r *Register1intst1Type) GetSlc1token11to0intst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1token11to0intst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txdoneintst1Shift = 14
	Register1intst1FieldSlc1txdoneintst1Mask  = 0x4000
)

func (r *Register1intst1Type) GetSlc1txdoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txdoneintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txsuceofintst1Shift = 15
	Register1intst1FieldSlc1txsuceofintst1Mask  = 0x8000
)

func (r *Register1intst1Type) GetSlc1txsuceofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txsuceofintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1rxdoneintst1Shift = 16
	Register1intst1FieldSlc1rxdoneintst1Mask  = 0x10000
)

func (r *Register1intst1Type) GetSlc1rxdoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1rxdoneintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1rxeofintst1Shift = 17
	Register1intst1FieldSlc1rxeofintst1Mask  = 0x20000
)

func (r *Register1intst1Type) GetSlc1rxeofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1rxeofintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1tohostintst1Shift = 18
	Register1intst1FieldSlc1tohostintst1Mask  = 0x40000
)

func (r *Register1intst1Type) GetSlc1tohostintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1tohostintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txdscrerrintst1Shift = 19
	Register1intst1FieldSlc1txdscrerrintst1Mask  = 0x80000
)

func (r *Register1intst1Type) GetSlc1txdscrerrintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txdscrerrintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1rxdscrerrintst1Shift = 20
	Register1intst1FieldSlc1rxdscrerrintst1Mask  = 0x100000
)

func (r *Register1intst1Type) GetSlc1rxdscrerrintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1rxdscrerrintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txdscremptyintst1Shift = 21
	Register1intst1FieldSlc1txdscremptyintst1Mask  = 0x200000
)

func (r *Register1intst1Type) GetSlc1txdscremptyintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txdscremptyintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1hostrdackintst1Shift = 22
	Register1intst1FieldSlc1hostrdackintst1Mask  = 0x400000
)

func (r *Register1intst1Type) GetSlc1hostrdackintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1hostrdackintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1wrretrydoneintst1Shift = 23
	Register1intst1FieldSlc1wrretrydoneintst1Mask  = 0x800000
)

func (r *Register1intst1Type) GetSlc1wrretrydoneintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1wrretrydoneintst1Mask) != 0
}

const (
	Register1intst1FieldSlc1txerreofintst1Shift = 24
	Register1intst1FieldSlc1txerreofintst1Mask  = 0x1000000
)

func (r *Register1intst1Type) GetSlc1txerreofintst1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intst1FieldSlc1txerreofintst1Mask) != 0
}

type Register1intena1Type uint32

func (r *Register1intena1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *Register1intena1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *Register1intena1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *Register1intena1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *Register1intena1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	Register1intena1FieldFrhostbit8intena1Shift = 0
	Register1intena1FieldFrhostbit8intena1Mask  = 0x1
)

func (r *Register1intena1Type) GetFrhostbit8intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit8intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit8intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit8intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit8intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit9intena1Shift = 1
	Register1intena1FieldFrhostbit9intena1Mask  = 0x2
)

func (r *Register1intena1Type) GetFrhostbit9intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit9intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit9intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit9intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit9intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit10intena1Shift = 2
	Register1intena1FieldFrhostbit10intena1Mask  = 0x4
)

func (r *Register1intena1Type) GetFrhostbit10intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit10intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit10intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit10intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit10intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit11intena1Shift = 3
	Register1intena1FieldFrhostbit11intena1Mask  = 0x8
)

func (r *Register1intena1Type) GetFrhostbit11intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit11intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit11intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit11intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit11intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit12intena1Shift = 4
	Register1intena1FieldFrhostbit12intena1Mask  = 0x10
)

func (r *Register1intena1Type) GetFrhostbit12intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit12intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit12intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit12intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit12intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit13intena1Shift = 5
	Register1intena1FieldFrhostbit13intena1Mask  = 0x20
)

func (r *Register1intena1Type) GetFrhostbit13intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit13intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit13intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit13intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit13intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit14intena1Shift = 6
	Register1intena1FieldFrhostbit14intena1Mask  = 0x40
)

func (r *Register1intena1Type) GetFrhostbit14intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit14intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit14intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit14intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit14intena1Mask)
	}
}

const (
	Register1intena1FieldFrhostbit15intena1Shift = 7
	Register1intena1FieldFrhostbit15intena1Mask  = 0x80
)

func (r *Register1intena1Type) GetFrhostbit15intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldFrhostbit15intena1Mask) != 0
}

func (r *Register1intena1Type) SetFrhostbit15intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldFrhostbit15intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldFrhostbit15intena1Mask)
	}
}

const (
	Register1intena1FieldSlc1rxstartintena1Shift = 8
	Register1intena1FieldSlc1rxstartintena1Mask  = 0x100
)

func (r *Register1intena1Type) GetSlc1rxstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1rxstartintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1rxstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1rxstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1rxstartintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txstartintena1Shift = 9
	Register1intena1FieldSlc1txstartintena1Mask  = 0x200
)

func (r *Register1intena1Type) GetSlc1txstartintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txstartintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txstartintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txstartintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txstartintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1rxudfintena1Shift = 10
	Register1intena1FieldSlc1rxudfintena1Mask  = 0x400
)

func (r *Register1intena1Type) GetSlc1rxudfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1rxudfintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1rxudfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1rxudfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1rxudfintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txovfintena1Shift = 11
	Register1intena1FieldSlc1txovfintena1Mask  = 0x800
)

func (r *Register1intena1Type) GetSlc1txovfintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txovfintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txovfintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txovfintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txovfintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1token01to0intena1Shift = 12
	Register1intena1FieldSlc1token01to0intena1Mask  = 0x1000
)

func (r *Register1intena1Type) GetSlc1token01to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1token01to0intena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1token01to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1token01to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1token01to0intena1Mask)
	}
}

const (
	Register1intena1FieldSlc1token11to0intena1Shift = 13
	Register1intena1FieldSlc1token11to0intena1Mask  = 0x2000
)

func (r *Register1intena1Type) GetSlc1token11to0intena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1token11to0intena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1token11to0intena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1token11to0intena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1token11to0intena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txdoneintena1Shift = 14
	Register1intena1FieldSlc1txdoneintena1Mask  = 0x4000
)

func (r *Register1intena1Type) GetSlc1txdoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txdoneintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txdoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txdoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txdoneintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txsuceofintena1Shift = 15
	Register1intena1FieldSlc1txsuceofintena1Mask  = 0x8000
)

func (r *Register1intena1Type) GetSlc1txsuceofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txsuceofintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txsuceofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txsuceofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txsuceofintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1rxdoneintena1Shift = 16
	Register1intena1FieldSlc1rxdoneintena1Mask  = 0x10000
)

func (r *Register1intena1Type) GetSlc1rxdoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1rxdoneintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1rxdoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1rxdoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1rxdoneintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1rxeofintena1Shift = 17
	Register1intena1FieldSlc1rxeofintena1Mask  = 0x20000
)

func (r *Register1intena1Type) GetSlc1rxeofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1rxeofintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1rxeofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1rxeofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1rxeofintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1tohostintena1Shift = 18
	Register1intena1FieldSlc1tohostintena1Mask  = 0x40000
)

func (r *Register1intena1Type) GetSlc1tohostintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1tohostintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1tohostintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1tohostintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1tohostintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txdscrerrintena1Shift = 19
	Register1intena1FieldSlc1txdscrerrintena1Mask  = 0x80000
)

func (r *Register1intena1Type) GetSlc1txdscrerrintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txdscrerrintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txdscrerrintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txdscrerrintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txdscrerrintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1rxdscrerrintena1Shift = 20
	Register1intena1FieldSlc1rxdscrerrintena1Mask  = 0x100000
)

func (r *Register1intena1Type) GetSlc1rxdscrerrintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1rxdscrerrintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1rxdscrerrintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1rxdscrerrintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1rxdscrerrintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txdscremptyintena1Shift = 21
	Register1intena1FieldSlc1txdscremptyintena1Mask  = 0x200000
)

func (r *Register1intena1Type) GetSlc1txdscremptyintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txdscremptyintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txdscremptyintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txdscremptyintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txdscremptyintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1hostrdackintena1Shift = 22
	Register1intena1FieldSlc1hostrdackintena1Mask  = 0x400000
)

func (r *Register1intena1Type) GetSlc1hostrdackintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1hostrdackintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1hostrdackintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1hostrdackintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1hostrdackintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1wrretrydoneintena1Shift = 23
	Register1intena1FieldSlc1wrretrydoneintena1Mask  = 0x800000
)

func (r *Register1intena1Type) GetSlc1wrretrydoneintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1wrretrydoneintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1wrretrydoneintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1wrretrydoneintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1wrretrydoneintena1Mask)
	}
}

const (
	Register1intena1FieldSlc1txerreofintena1Shift = 24
	Register1intena1FieldSlc1txerreofintena1Mask  = 0x1000000
)

func (r *Register1intena1Type) GetSlc1txerreofintena1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & Register1intena1FieldSlc1txerreofintena1Mask) != 0
}

func (r *Register1intena1Type) SetSlc1txerreofintena1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|Register1intena1FieldSlc1txerreofintena1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^Register1intena1FieldSlc1txerreofintena1Mask)
	}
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
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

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
	RegisterIdFieldIdMask  = 0xffffffff
)

func (r *RegisterIdType) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIdFieldIdMask) >> RegisterIdFieldIdShift)
}

func (r *RegisterIdType) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdFieldIdMask)|(uint32(value)<<RegisterIdFieldIdShift))
}
