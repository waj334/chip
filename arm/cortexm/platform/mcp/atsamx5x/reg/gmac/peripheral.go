//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package gmac

import (
	"unsafe"
	"volatile"
)

var (
	Gmac = (*_gmac)(unsafe.Pointer(uintptr(0x42000800)))
)

type _gmac struct {
	Ncr       RegisterNcrType
	Ncfgr     RegisterNcfgrType
	Nsr       RegisterNsrType
	Ur        RegisterUrType
	Dcfgr     RegisterDcfgrType
	Tsr       RegisterTsrType
	Rbqb      RegisterRbqbType
	Tbqb      RegisterTbqbType
	Rsr       RegisterRsrType
	Isr       RegisterIsrType
	Ier       RegisterIerType
	Idr       RegisterIdrType
	Imr       RegisterImrType
	Man       RegisterManType
	Rpq       RegisterRpqType
	Tpq       RegisterTpqType
	Tpsf      RegisterTpsfType
	Rpsf      RegisterRpsfType
	Rjfml     RegisterRjfmlType
	_         [52]byte
	Hrb       RegisterHrbType
	Hrt       RegisterHrtType
	Sa        [4]_subSa
	Tidm      [4]RegisterTidmType
	Wol       RegisterWolType
	Ipgs      RegisterIpgsType
	Svlan     RegisterSvlanType
	Tpfcp     RegisterTpfcpType
	Samb1     RegisterSamb1Type
	Samt1     RegisterSamt1Type
	_         [12]byte
	Nsc       RegisterNscType
	Scl       RegisterSclType
	Sch       RegisterSchType
	Eftsh     RegisterEftshType
	Efrsh     RegisterEfrshType
	Peftsh    RegisterPeftshType
	Pefrsh    RegisterPefrshType
	_         [8]byte
	Otlo      RegisterOtloType
	Othi      RegisterOthiType
	Ft        RegisterFtType
	Bcft      RegisterBcftType
	Mft       RegisterMftType
	Pft       RegisterPftType
	Bft64     RegisterBft64Type
	Tbft127   RegisterTbft127Type
	Tbft255   RegisterTbft255Type
	Tbft511   RegisterTbft511Type
	Tbft1023  RegisterTbft1023Type
	Tbft1518  RegisterTbft1518Type
	Gtbft1518 RegisterGtbft1518Type
	Tur       RegisterTurType
	Scf       RegisterScfType
	Mcf       RegisterMcfType
	Ec        RegisterEcType
	Lc        RegisterLcType
	Dtf       RegisterDtfType
	Cse       RegisterCseType
	Orlo      RegisterOrloType
	Orhi      RegisterOrhiType
	Fr        RegisterFrType
	Bcfr      RegisterBcfrType
	Mfr       RegisterMfrType
	Pfr       RegisterPfrType
	Bfr64     RegisterBfr64Type
	Tbfr127   RegisterTbfr127Type
	Tbfr255   RegisterTbfr255Type
	Tbfr511   RegisterTbfr511Type
	Tbfr1023  RegisterTbfr1023Type
	Tbfr1518  RegisterTbfr1518Type
	Tmxbfr    RegisterTmxbfrType
	Ufr       RegisterUfrType
	Ofr       RegisterOfrType
	Jr        RegisterJrType
	Fcse      RegisterFcseType
	Lffe      RegisterLffeType
	Rse       RegisterRseType
	Ae        RegisterAeType
	Rre       RegisterRreType
	Roe       RegisterRoeType
	Ihce      RegisterIhceType
	Tce       RegisterTceType
	Uce       RegisterUceType
	_         [8]byte
	Tisubn    RegisterTisubnType
	Tsh       RegisterTshType
	_         [4]byte
	Tsssl     RegisterTssslType
	Tssn      RegisterTssnType
	Tsl       RegisterTslType
	Tn        RegisterTnType
	Ta        RegisterTaType
	Ti        RegisterTiType
	Eftsl     RegisterEftslType
	Eftn      RegisterEftnType
	Efrsl     RegisterEfrslType
	Efrn      RegisterEfrnType
	Peftsl    RegisterPeftslType
	Peftn     RegisterPeftnType
	Pefrsl    RegisterPefrslType
	Pefrn     RegisterPefrnType
	_         [112]byte
	Rlpitr    RegisterRlpitrType
	Rlpiti    RegisterRlpitiType
	Tlpitr    RegisterTlpitrType
	Tlpiti    RegisterTlpitiType
}

type _subSa struct {
	Sab RegisterSabType
	Sat RegisterSatType
}

// RegisterNcrType Network Control Register
type RegisterNcrType uint32

func (r *RegisterNcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNcrFieldLblShift = 1
	RegisterNcrFieldLblMask  = 0x2
)

// GetLbl Loop Back Local
func (r *RegisterNcrType) GetLbl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldLblMask) != 0
}

// SetLbl Loop Back Local
func (r *RegisterNcrType) SetLbl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldLblMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldLblMask)
	}
}

const (
	RegisterNcrFieldRxenShift = 2
	RegisterNcrFieldRxenMask  = 0x4
)

// GetRxen Receive Enable
func (r *RegisterNcrType) GetRxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldRxenMask) != 0
}

// SetRxen Receive Enable
func (r *RegisterNcrType) SetRxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldRxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldRxenMask)
	}
}

const (
	RegisterNcrFieldTxenShift = 3
	RegisterNcrFieldTxenMask  = 0x8
)

// GetTxen Transmit Enable
func (r *RegisterNcrType) GetTxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldTxenMask) != 0
}

// SetTxen Transmit Enable
func (r *RegisterNcrType) SetTxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldTxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldTxenMask)
	}
}

const (
	RegisterNcrFieldMpeShift = 4
	RegisterNcrFieldMpeMask  = 0x10
)

// GetMpe Management Port Enable
func (r *RegisterNcrType) GetMpe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldMpeMask) != 0
}

// SetMpe Management Port Enable
func (r *RegisterNcrType) SetMpe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldMpeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldMpeMask)
	}
}

const (
	RegisterNcrFieldClrstatShift = 5
	RegisterNcrFieldClrstatMask  = 0x20
)

// GetClrstat Clear Statistics Registers
func (r *RegisterNcrType) GetClrstat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldClrstatMask) != 0
}

// SetClrstat Clear Statistics Registers
func (r *RegisterNcrType) SetClrstat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldClrstatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldClrstatMask)
	}
}

const (
	RegisterNcrFieldIncstatShift = 6
	RegisterNcrFieldIncstatMask  = 0x40
)

// GetIncstat Increment Statistics Registers
func (r *RegisterNcrType) GetIncstat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldIncstatMask) != 0
}

// SetIncstat Increment Statistics Registers
func (r *RegisterNcrType) SetIncstat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldIncstatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldIncstatMask)
	}
}

const (
	RegisterNcrFieldWestatShift = 7
	RegisterNcrFieldWestatMask  = 0x80
)

// GetWestat Write Enable for Statistics Registers
func (r *RegisterNcrType) GetWestat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldWestatMask) != 0
}

// SetWestat Write Enable for Statistics Registers
func (r *RegisterNcrType) SetWestat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldWestatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldWestatMask)
	}
}

const (
	RegisterNcrFieldBpShift = 8
	RegisterNcrFieldBpMask  = 0x100
)

// GetBp Back pressure
func (r *RegisterNcrType) GetBp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldBpMask) != 0
}

// SetBp Back pressure
func (r *RegisterNcrType) SetBp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldBpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldBpMask)
	}
}

const (
	RegisterNcrFieldTstartShift = 9
	RegisterNcrFieldTstartMask  = 0x200
)

// GetTstart Start Transmission
func (r *RegisterNcrType) GetTstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldTstartMask) != 0
}

// SetTstart Start Transmission
func (r *RegisterNcrType) SetTstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldTstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldTstartMask)
	}
}

const (
	RegisterNcrFieldThaltShift = 10
	RegisterNcrFieldThaltMask  = 0x400
)

// GetThalt Transmit Halt
func (r *RegisterNcrType) GetThalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldThaltMask) != 0
}

// SetThalt Transmit Halt
func (r *RegisterNcrType) SetThalt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldThaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldThaltMask)
	}
}

const (
	RegisterNcrFieldTxpfShift = 11
	RegisterNcrFieldTxpfMask  = 0x800
)

// GetTxpf Transmit Pause Frame
func (r *RegisterNcrType) GetTxpf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldTxpfMask) != 0
}

// SetTxpf Transmit Pause Frame
func (r *RegisterNcrType) SetTxpf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldTxpfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldTxpfMask)
	}
}

const (
	RegisterNcrFieldTxzqpfShift = 12
	RegisterNcrFieldTxzqpfMask  = 0x1000
)

// GetTxzqpf Transmit Zero Quantum Pause Frame
func (r *RegisterNcrType) GetTxzqpf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldTxzqpfMask) != 0
}

// SetTxzqpf Transmit Zero Quantum Pause Frame
func (r *RegisterNcrType) SetTxzqpf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldTxzqpfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldTxzqpfMask)
	}
}

const (
	RegisterNcrFieldSrtsmShift = 15
	RegisterNcrFieldSrtsmMask  = 0x8000
)

// GetSrtsm Store Receive Time Stamp to Memory
func (r *RegisterNcrType) GetSrtsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldSrtsmMask) != 0
}

// SetSrtsm Store Receive Time Stamp to Memory
func (r *RegisterNcrType) SetSrtsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldSrtsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldSrtsmMask)
	}
}

const (
	RegisterNcrFieldEnpbprShift = 16
	RegisterNcrFieldEnpbprMask  = 0x10000
)

// GetEnpbpr Enable PFC Priority-based Pause Reception
func (r *RegisterNcrType) GetEnpbpr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldEnpbprMask) != 0
}

// SetEnpbpr Enable PFC Priority-based Pause Reception
func (r *RegisterNcrType) SetEnpbpr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldEnpbprMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldEnpbprMask)
	}
}

const (
	RegisterNcrFieldTxpbpfShift = 17
	RegisterNcrFieldTxpbpfMask  = 0x20000
)

// GetTxpbpf Transmit PFC Priority-based Pause Frame
func (r *RegisterNcrType) GetTxpbpf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldTxpbpfMask) != 0
}

// SetTxpbpf Transmit PFC Priority-based Pause Frame
func (r *RegisterNcrType) SetTxpbpf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldTxpbpfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldTxpbpfMask)
	}
}

const (
	RegisterNcrFieldFnpShift = 18
	RegisterNcrFieldFnpMask  = 0x40000
)

// GetFnp Flush Next Packet
func (r *RegisterNcrType) GetFnp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldFnpMask) != 0
}

// SetFnp Flush Next Packet
func (r *RegisterNcrType) SetFnp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldFnpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldFnpMask)
	}
}

const (
	RegisterNcrFieldLpiShift = 19
	RegisterNcrFieldLpiMask  = 0x80000
)

// GetLpi Low Power Idle Enable
func (r *RegisterNcrType) GetLpi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcrFieldLpiMask) != 0
}

// SetLpi Low Power Idle Enable
func (r *RegisterNcrType) SetLpi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcrFieldLpiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcrFieldLpiMask)
	}
}

// RegisterNcfgrType Network Configuration Register
type RegisterNcfgrType uint32

func (r *RegisterNcfgrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNcfgrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNcfgrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNcfgrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNcfgrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNcfgrFieldSpdShift = 0
	RegisterNcfgrFieldSpdMask  = 0x1
)

// GetSpd Speed
func (r *RegisterNcfgrType) GetSpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldSpdMask) != 0
}

// SetSpd Speed
func (r *RegisterNcfgrType) SetSpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldSpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldSpdMask)
	}
}

const (
	RegisterNcfgrFieldFdShift = 1
	RegisterNcfgrFieldFdMask  = 0x2
)

// GetFd Full Duplex
func (r *RegisterNcfgrType) GetFd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldFdMask) != 0
}

// SetFd Full Duplex
func (r *RegisterNcfgrType) SetFd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldFdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldFdMask)
	}
}

const (
	RegisterNcfgrFieldDnvlanShift = 2
	RegisterNcfgrFieldDnvlanMask  = 0x4
)

// GetDnvlan Discard Non-VLAN FRAMES
func (r *RegisterNcfgrType) GetDnvlan() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldDnvlanMask) != 0
}

// SetDnvlan Discard Non-VLAN FRAMES
func (r *RegisterNcfgrType) SetDnvlan(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldDnvlanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldDnvlanMask)
	}
}

const (
	RegisterNcfgrFieldJframeShift = 3
	RegisterNcfgrFieldJframeMask  = 0x8
)

// GetJframe Jumbo Frame Size
func (r *RegisterNcfgrType) GetJframe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldJframeMask) != 0
}

// SetJframe Jumbo Frame Size
func (r *RegisterNcfgrType) SetJframe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldJframeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldJframeMask)
	}
}

const (
	RegisterNcfgrFieldCafShift = 4
	RegisterNcfgrFieldCafMask  = 0x10
)

// GetCaf Copy All Frames
func (r *RegisterNcfgrType) GetCaf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldCafMask) != 0
}

// SetCaf Copy All Frames
func (r *RegisterNcfgrType) SetCaf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldCafMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldCafMask)
	}
}

const (
	RegisterNcfgrFieldNbcShift = 5
	RegisterNcfgrFieldNbcMask  = 0x20
)

// GetNbc No Broadcast
func (r *RegisterNcfgrType) GetNbc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldNbcMask) != 0
}

// SetNbc No Broadcast
func (r *RegisterNcfgrType) SetNbc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldNbcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldNbcMask)
	}
}

const (
	RegisterNcfgrFieldMtihenShift = 6
	RegisterNcfgrFieldMtihenMask  = 0x40
)

// GetMtihen Multicast Hash Enable
func (r *RegisterNcfgrType) GetMtihen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldMtihenMask) != 0
}

// SetMtihen Multicast Hash Enable
func (r *RegisterNcfgrType) SetMtihen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldMtihenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldMtihenMask)
	}
}

const (
	RegisterNcfgrFieldUnihenShift = 7
	RegisterNcfgrFieldUnihenMask  = 0x80
)

// GetUnihen Unicast Hash Enable
func (r *RegisterNcfgrType) GetUnihen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldUnihenMask) != 0
}

// SetUnihen Unicast Hash Enable
func (r *RegisterNcfgrType) SetUnihen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldUnihenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldUnihenMask)
	}
}

const (
	RegisterNcfgrFieldMaxfsShift = 8
	RegisterNcfgrFieldMaxfsMask  = 0x100
)

// GetMaxfs 1536 Maximum Frame Size
func (r *RegisterNcfgrType) GetMaxfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldMaxfsMask) != 0
}

// SetMaxfs 1536 Maximum Frame Size
func (r *RegisterNcfgrType) SetMaxfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldMaxfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldMaxfsMask)
	}
}

const (
	RegisterNcfgrFieldRtyShift = 12
	RegisterNcfgrFieldRtyMask  = 0x1000
)

// GetRty Retry Test
func (r *RegisterNcfgrType) GetRty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldRtyMask) != 0
}

// SetRty Retry Test
func (r *RegisterNcfgrType) SetRty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldRtyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldRtyMask)
	}
}

const (
	RegisterNcfgrFieldPenShift = 13
	RegisterNcfgrFieldPenMask  = 0x2000
)

// GetPen Pause Enable
func (r *RegisterNcfgrType) GetPen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldPenMask) != 0
}

// SetPen Pause Enable
func (r *RegisterNcfgrType) SetPen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldPenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldPenMask)
	}
}

const (
	RegisterNcfgrFieldRxbufoShift = 14
	RegisterNcfgrFieldRxbufoMask  = 0xc000
)

// GetRxbufo Receive Buffer Offset
func (r *RegisterNcfgrType) GetRxbufo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldRxbufoMask) >> RegisterNcfgrFieldRxbufoShift)
}

// SetRxbufo Receive Buffer Offset
func (r *RegisterNcfgrType) SetRxbufo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldRxbufoMask)|(uint32(value)<<RegisterNcfgrFieldRxbufoShift))
}

const (
	RegisterNcfgrFieldLferdShift = 16
	RegisterNcfgrFieldLferdMask  = 0x10000
)

// GetLferd Length Field Error Frame Discard
func (r *RegisterNcfgrType) GetLferd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldLferdMask) != 0
}

// SetLferd Length Field Error Frame Discard
func (r *RegisterNcfgrType) SetLferd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldLferdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldLferdMask)
	}
}

const (
	RegisterNcfgrFieldRfcsShift = 17
	RegisterNcfgrFieldRfcsMask  = 0x20000
)

// GetRfcs Remove FCS
func (r *RegisterNcfgrType) GetRfcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldRfcsMask) != 0
}

// SetRfcs Remove FCS
func (r *RegisterNcfgrType) SetRfcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldRfcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldRfcsMask)
	}
}

const (
	RegisterNcfgrFieldClkShift = 18
	RegisterNcfgrFieldClkMask  = 0x1c0000
)

// GetClk MDC CLock Division
func (r *RegisterNcfgrType) GetClk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldClkMask) >> RegisterNcfgrFieldClkShift)
}

// SetClk MDC CLock Division
func (r *RegisterNcfgrType) SetClk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldClkMask)|(uint32(value)<<RegisterNcfgrFieldClkShift))
}

const (
	RegisterNcfgrFieldDbwShift = 21
	RegisterNcfgrFieldDbwMask  = 0x600000
)

// GetDbw Data Bus Width
func (r *RegisterNcfgrType) GetDbw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldDbwMask) >> RegisterNcfgrFieldDbwShift)
}

// SetDbw Data Bus Width
func (r *RegisterNcfgrType) SetDbw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldDbwMask)|(uint32(value)<<RegisterNcfgrFieldDbwShift))
}

const (
	RegisterNcfgrFieldDcpfShift = 23
	RegisterNcfgrFieldDcpfMask  = 0x800000
)

// GetDcpf Disable Copy of Pause Frames
func (r *RegisterNcfgrType) GetDcpf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldDcpfMask) != 0
}

// SetDcpf Disable Copy of Pause Frames
func (r *RegisterNcfgrType) SetDcpf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldDcpfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldDcpfMask)
	}
}

const (
	RegisterNcfgrFieldRxcoenShift = 24
	RegisterNcfgrFieldRxcoenMask  = 0x1000000
)

// GetRxcoen Receive Checksum Offload Enable
func (r *RegisterNcfgrType) GetRxcoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldRxcoenMask) != 0
}

// SetRxcoen Receive Checksum Offload Enable
func (r *RegisterNcfgrType) SetRxcoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldRxcoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldRxcoenMask)
	}
}

const (
	RegisterNcfgrFieldEfrhdShift = 25
	RegisterNcfgrFieldEfrhdMask  = 0x2000000
)

// GetEfrhd Enable Frames Received in Half Duplex
func (r *RegisterNcfgrType) GetEfrhd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldEfrhdMask) != 0
}

// SetEfrhd Enable Frames Received in Half Duplex
func (r *RegisterNcfgrType) SetEfrhd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldEfrhdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldEfrhdMask)
	}
}

const (
	RegisterNcfgrFieldIrxfcsShift = 26
	RegisterNcfgrFieldIrxfcsMask  = 0x4000000
)

// GetIrxfcs Ignore RX FCS
func (r *RegisterNcfgrType) GetIrxfcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldIrxfcsMask) != 0
}

// SetIrxfcs Ignore RX FCS
func (r *RegisterNcfgrType) SetIrxfcs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldIrxfcsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldIrxfcsMask)
	}
}

const (
	RegisterNcfgrFieldIpgsenShift = 28
	RegisterNcfgrFieldIpgsenMask  = 0x10000000
)

// GetIpgsen IP Stretch Enable
func (r *RegisterNcfgrType) GetIpgsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldIpgsenMask) != 0
}

// SetIpgsen IP Stretch Enable
func (r *RegisterNcfgrType) SetIpgsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldIpgsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldIpgsenMask)
	}
}

const (
	RegisterNcfgrFieldRxbpShift = 29
	RegisterNcfgrFieldRxbpMask  = 0x20000000
)

// GetRxbp Receive Bad Preamble
func (r *RegisterNcfgrType) GetRxbp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldRxbpMask) != 0
}

// SetRxbp Receive Bad Preamble
func (r *RegisterNcfgrType) SetRxbp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldRxbpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldRxbpMask)
	}
}

const (
	RegisterNcfgrFieldIrxerShift = 30
	RegisterNcfgrFieldIrxerMask  = 0x40000000
)

// GetIrxer Ignore IPG GRXER
func (r *RegisterNcfgrType) GetIrxer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNcfgrFieldIrxerMask) != 0
}

// SetIrxer Ignore IPG GRXER
func (r *RegisterNcfgrType) SetIrxer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNcfgrFieldIrxerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNcfgrFieldIrxerMask)
	}
}

// RegisterNsrType Network Status Register
type RegisterNsrType uint32

func (r *RegisterNsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNsrFieldMdioShift = 1
	RegisterNsrFieldMdioMask  = 0x2
)

// GetMdio MDIO Input Status
func (r *RegisterNsrType) GetMdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsrFieldMdioMask) != 0
}

const (
	RegisterNsrFieldIdleShift = 2
	RegisterNsrFieldIdleMask  = 0x4
)

// GetIdle PHY Management Logic Idle
func (r *RegisterNsrType) GetIdle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsrFieldIdleMask) != 0
}

// RegisterUrType User Register
type RegisterUrType uint32

func (r *RegisterUrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUrFieldMiiShift = 0
	RegisterUrFieldMiiMask  = 0x1
)

// GetMii MII Mode
func (r *RegisterUrType) GetMii() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUrFieldMiiMask) != 0
}

// SetMii MII Mode
func (r *RegisterUrType) SetMii(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUrFieldMiiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUrFieldMiiMask)
	}
}

// RegisterDcfgrType DMA Configuration Register
type RegisterDcfgrType uint32

func (r *RegisterDcfgrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcfgrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcfgrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcfgrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcfgrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcfgrFieldFbldoShift = 0
	RegisterDcfgrFieldFbldoMask  = 0x1f
)

// GetFbldo Fixed Burst Length for DMA Data Operations:
func (r *RegisterDcfgrType) GetFbldo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldFbldoMask) >> RegisterDcfgrFieldFbldoShift)
}

// SetFbldo Fixed Burst Length for DMA Data Operations:
func (r *RegisterDcfgrType) SetFbldo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldFbldoMask)|(uint32(value)<<RegisterDcfgrFieldFbldoShift))
}

const (
	RegisterDcfgrFieldEsmaShift = 6
	RegisterDcfgrFieldEsmaMask  = 0x40
)

// GetEsma Endian Swap Mode Enable for Management Descriptor Accesses
func (r *RegisterDcfgrType) GetEsma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldEsmaMask) != 0
}

// SetEsma Endian Swap Mode Enable for Management Descriptor Accesses
func (r *RegisterDcfgrType) SetEsma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgrFieldEsmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldEsmaMask)
	}
}

const (
	RegisterDcfgrFieldEspaShift = 7
	RegisterDcfgrFieldEspaMask  = 0x80
)

// GetEspa Endian Swap Mode Enable for Packet Data Accesses
func (r *RegisterDcfgrType) GetEspa() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldEspaMask) != 0
}

// SetEspa Endian Swap Mode Enable for Packet Data Accesses
func (r *RegisterDcfgrType) SetEspa(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgrFieldEspaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldEspaMask)
	}
}

const (
	RegisterDcfgrFieldRxbmsShift = 8
	RegisterDcfgrFieldRxbmsMask  = 0x300
)

// GetRxbms Receiver Packet Buffer Memory Size Select
func (r *RegisterDcfgrType) GetRxbms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldRxbmsMask) >> RegisterDcfgrFieldRxbmsShift)
}

// SetRxbms Receiver Packet Buffer Memory Size Select
func (r *RegisterDcfgrType) SetRxbms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldRxbmsMask)|(uint32(value)<<RegisterDcfgrFieldRxbmsShift))
}

const (
	RegisterDcfgrFieldTxpbmsShift = 10
	RegisterDcfgrFieldTxpbmsMask  = 0x400
)

// GetTxpbms Transmitter Packet Buffer Memory Size Select
func (r *RegisterDcfgrType) GetTxpbms() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldTxpbmsMask) != 0
}

// SetTxpbms Transmitter Packet Buffer Memory Size Select
func (r *RegisterDcfgrType) SetTxpbms(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgrFieldTxpbmsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldTxpbmsMask)
	}
}

const (
	RegisterDcfgrFieldTxcoenShift = 11
	RegisterDcfgrFieldTxcoenMask  = 0x800
)

// GetTxcoen Transmitter Checksum Generation Offload Enable
func (r *RegisterDcfgrType) GetTxcoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldTxcoenMask) != 0
}

// SetTxcoen Transmitter Checksum Generation Offload Enable
func (r *RegisterDcfgrType) SetTxcoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgrFieldTxcoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldTxcoenMask)
	}
}

const (
	RegisterDcfgrFieldDrbsShift = 16
	RegisterDcfgrFieldDrbsMask  = 0xff0000
)

// GetDrbs DMA Receive Buffer Size
func (r *RegisterDcfgrType) GetDrbs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldDrbsMask) >> RegisterDcfgrFieldDrbsShift)
}

// SetDrbs DMA Receive Buffer Size
func (r *RegisterDcfgrType) SetDrbs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldDrbsMask)|(uint32(value)<<RegisterDcfgrFieldDrbsShift))
}

const (
	RegisterDcfgrFieldDdrpShift = 24
	RegisterDcfgrFieldDdrpMask  = 0x1000000
)

// GetDdrp DMA Discard Receive Packets
func (r *RegisterDcfgrType) GetDdrp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcfgrFieldDdrpMask) != 0
}

// SetDdrp DMA Discard Receive Packets
func (r *RegisterDcfgrType) SetDdrp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcfgrFieldDdrpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcfgrFieldDdrpMask)
	}
}

// RegisterTsrType Transmit Status Register
type RegisterTsrType uint32

func (r *RegisterTsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTsrFieldUbrShift = 0
	RegisterTsrFieldUbrMask  = 0x1
)

// GetUbr Used Bit Read
func (r *RegisterTsrType) GetUbr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldUbrMask) != 0
}

// SetUbr Used Bit Read
func (r *RegisterTsrType) SetUbr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldUbrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldUbrMask)
	}
}

const (
	RegisterTsrFieldColShift = 1
	RegisterTsrFieldColMask  = 0x2
)

// GetCol Collision Occurred
func (r *RegisterTsrType) GetCol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldColMask) != 0
}

// SetCol Collision Occurred
func (r *RegisterTsrType) SetCol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldColMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldColMask)
	}
}

const (
	RegisterTsrFieldRleShift = 2
	RegisterTsrFieldRleMask  = 0x4
)

// GetRle Retry Limit Exceeded
func (r *RegisterTsrType) GetRle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldRleMask) != 0
}

// SetRle Retry Limit Exceeded
func (r *RegisterTsrType) SetRle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldRleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldRleMask)
	}
}

const (
	RegisterTsrFieldTxgoShift = 3
	RegisterTsrFieldTxgoMask  = 0x8
)

// GetTxgo Transmit Go
func (r *RegisterTsrType) GetTxgo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldTxgoMask) != 0
}

// SetTxgo Transmit Go
func (r *RegisterTsrType) SetTxgo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldTxgoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldTxgoMask)
	}
}

const (
	RegisterTsrFieldTfcShift = 4
	RegisterTsrFieldTfcMask  = 0x10
)

// GetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterTsrType) GetTfc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldTfcMask) != 0
}

// SetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterTsrType) SetTfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldTfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldTfcMask)
	}
}

const (
	RegisterTsrFieldTxcompShift = 5
	RegisterTsrFieldTxcompMask  = 0x20
)

// GetTxcomp Transmit Complete
func (r *RegisterTsrType) GetTxcomp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldTxcompMask) != 0
}

// SetTxcomp Transmit Complete
func (r *RegisterTsrType) SetTxcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldTxcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldTxcompMask)
	}
}

const (
	RegisterTsrFieldUndShift = 6
	RegisterTsrFieldUndMask  = 0x40
)

// GetUnd Transmit Underrun
func (r *RegisterTsrType) GetUnd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldUndMask) != 0
}

// SetUnd Transmit Underrun
func (r *RegisterTsrType) SetUnd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldUndMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldUndMask)
	}
}

const (
	RegisterTsrFieldHrespShift = 8
	RegisterTsrFieldHrespMask  = 0x100
)

// GetHresp HRESP Not OK
func (r *RegisterTsrType) GetHresp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsrFieldHrespMask) != 0
}

// SetHresp HRESP Not OK
func (r *RegisterTsrType) SetHresp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsrFieldHrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsrFieldHrespMask)
	}
}

// RegisterRbqbType Receive Buffer Queue Base Address
type RegisterRbqbType uint32

func (r *RegisterRbqbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRbqbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRbqbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRbqbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRbqbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRbqbFieldAddrShift = 2
	RegisterRbqbFieldAddrMask  = 0xfffffffc
)

// GetAddr Receive Buffer Queue Base Address
func (r *RegisterRbqbType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRbqbFieldAddrMask) >> RegisterRbqbFieldAddrShift)
}

// SetAddr Receive Buffer Queue Base Address
func (r *RegisterRbqbType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRbqbFieldAddrMask)|(uint32(value)<<RegisterRbqbFieldAddrShift))
}

// RegisterTbqbType Transmit Buffer Queue Base Address
type RegisterTbqbType uint32

func (r *RegisterTbqbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbqbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbqbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbqbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbqbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbqbFieldAddrShift = 2
	RegisterTbqbFieldAddrMask  = 0xfffffffc
)

// GetAddr Transmit Buffer Queue Base Address
func (r *RegisterTbqbType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbqbFieldAddrMask) >> RegisterTbqbFieldAddrShift)
}

// SetAddr Transmit Buffer Queue Base Address
func (r *RegisterTbqbType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTbqbFieldAddrMask)|(uint32(value)<<RegisterTbqbFieldAddrShift))
}

// RegisterRsrType Receive Status Register
type RegisterRsrType uint32

func (r *RegisterRsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsrFieldBnaShift = 0
	RegisterRsrFieldBnaMask  = 0x1
)

// GetBna Buffer Not Available
func (r *RegisterRsrType) GetBna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldBnaMask) != 0
}

// SetBna Buffer Not Available
func (r *RegisterRsrType) SetBna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsrFieldBnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsrFieldBnaMask)
	}
}

const (
	RegisterRsrFieldRecShift = 1
	RegisterRsrFieldRecMask  = 0x2
)

// GetRec Frame Received
func (r *RegisterRsrType) GetRec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldRecMask) != 0
}

// SetRec Frame Received
func (r *RegisterRsrType) SetRec(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsrFieldRecMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsrFieldRecMask)
	}
}

const (
	RegisterRsrFieldRxovrShift = 2
	RegisterRsrFieldRxovrMask  = 0x4
)

// GetRxovr Receive Overrun
func (r *RegisterRsrType) GetRxovr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldRxovrMask) != 0
}

// SetRxovr Receive Overrun
func (r *RegisterRsrType) SetRxovr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsrFieldRxovrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsrFieldRxovrMask)
	}
}

const (
	RegisterRsrFieldHnoShift = 3
	RegisterRsrFieldHnoMask  = 0x8
)

// GetHno HRESP Not OK
func (r *RegisterRsrType) GetHno() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsrFieldHnoMask) != 0
}

// SetHno HRESP Not OK
func (r *RegisterRsrType) SetHno(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsrFieldHnoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsrFieldHnoMask)
	}
}

// RegisterIsrType Interrupt Status Register
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldMfsShift = 0
	RegisterIsrFieldMfsMask  = 0x1
)

// GetMfs Management Frame Sent
func (r *RegisterIsrType) GetMfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldMfsMask) != 0
}

// SetMfs Management Frame Sent
func (r *RegisterIsrType) SetMfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldMfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldMfsMask)
	}
}

const (
	RegisterIsrFieldRcompShift = 1
	RegisterIsrFieldRcompMask  = 0x2
)

// GetRcomp Receive Complete
func (r *RegisterIsrType) GetRcomp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRcompMask) != 0
}

// SetRcomp Receive Complete
func (r *RegisterIsrType) SetRcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldRcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldRcompMask)
	}
}

const (
	RegisterIsrFieldRxubrShift = 2
	RegisterIsrFieldRxubrMask  = 0x4
)

// GetRxubr RX Used Bit Read
func (r *RegisterIsrType) GetRxubr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRxubrMask) != 0
}

// SetRxubr RX Used Bit Read
func (r *RegisterIsrType) SetRxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldRxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldRxubrMask)
	}
}

const (
	RegisterIsrFieldTxubrShift = 3
	RegisterIsrFieldTxubrMask  = 0x8
)

// GetTxubr TX Used Bit Read
func (r *RegisterIsrType) GetTxubr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTxubrMask) != 0
}

// SetTxubr TX Used Bit Read
func (r *RegisterIsrType) SetTxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTxubrMask)
	}
}

const (
	RegisterIsrFieldTurShift = 4
	RegisterIsrFieldTurMask  = 0x10
)

// GetTur Transmit Underrun
func (r *RegisterIsrType) GetTur() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTurMask) != 0
}

// SetTur Transmit Underrun
func (r *RegisterIsrType) SetTur(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTurMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTurMask)
	}
}

const (
	RegisterIsrFieldRlexShift = 5
	RegisterIsrFieldRlexMask  = 0x20
)

// GetRlex Retry Limit Exceeded
func (r *RegisterIsrType) GetRlex() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRlexMask) != 0
}

// SetRlex Retry Limit Exceeded
func (r *RegisterIsrType) SetRlex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldRlexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldRlexMask)
	}
}

const (
	RegisterIsrFieldTfcShift = 6
	RegisterIsrFieldTfcMask  = 0x40
)

// GetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterIsrType) GetTfc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTfcMask) != 0
}

// SetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterIsrType) SetTfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTfcMask)
	}
}

const (
	RegisterIsrFieldTcompShift = 7
	RegisterIsrFieldTcompMask  = 0x80
)

// GetTcomp Transmit Complete
func (r *RegisterIsrType) GetTcomp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTcompMask) != 0
}

// SetTcomp Transmit Complete
func (r *RegisterIsrType) SetTcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTcompMask)
	}
}

const (
	RegisterIsrFieldRovrShift = 10
	RegisterIsrFieldRovrMask  = 0x400
)

// GetRovr Receive Overrun
func (r *RegisterIsrType) GetRovr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldRovrMask) != 0
}

// SetRovr Receive Overrun
func (r *RegisterIsrType) SetRovr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldRovrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldRovrMask)
	}
}

const (
	RegisterIsrFieldHrespShift = 11
	RegisterIsrFieldHrespMask  = 0x800
)

// GetHresp HRESP Not OK
func (r *RegisterIsrType) GetHresp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldHrespMask) != 0
}

// SetHresp HRESP Not OK
func (r *RegisterIsrType) SetHresp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldHrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldHrespMask)
	}
}

const (
	RegisterIsrFieldPfnzShift = 12
	RegisterIsrFieldPfnzMask  = 0x1000
)

// GetPfnz Pause Frame with Non-zero Pause Quantum Received
func (r *RegisterIsrType) GetPfnz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPfnzMask) != 0
}

// SetPfnz Pause Frame with Non-zero Pause Quantum Received
func (r *RegisterIsrType) SetPfnz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPfnzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPfnzMask)
	}
}

const (
	RegisterIsrFieldPtzShift = 13
	RegisterIsrFieldPtzMask  = 0x2000
)

// GetPtz Pause Time Zero
func (r *RegisterIsrType) GetPtz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPtzMask) != 0
}

// SetPtz Pause Time Zero
func (r *RegisterIsrType) SetPtz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPtzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPtzMask)
	}
}

const (
	RegisterIsrFieldPftrShift = 14
	RegisterIsrFieldPftrMask  = 0x4000
)

// GetPftr Pause Frame Transmitted
func (r *RegisterIsrType) GetPftr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPftrMask) != 0
}

// SetPftr Pause Frame Transmitted
func (r *RegisterIsrType) SetPftr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPftrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPftrMask)
	}
}

const (
	RegisterIsrFieldDrqfrShift = 18
	RegisterIsrFieldDrqfrMask  = 0x40000
)

// GetDrqfr PTP Delay Request Frame Received
func (r *RegisterIsrType) GetDrqfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldDrqfrMask) != 0
}

// SetDrqfr PTP Delay Request Frame Received
func (r *RegisterIsrType) SetDrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldDrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldDrqfrMask)
	}
}

const (
	RegisterIsrFieldSfrShift = 19
	RegisterIsrFieldSfrMask  = 0x80000
)

// GetSfr PTP Sync Frame Received
func (r *RegisterIsrType) GetSfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldSfrMask) != 0
}

// SetSfr PTP Sync Frame Received
func (r *RegisterIsrType) SetSfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldSfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldSfrMask)
	}
}

const (
	RegisterIsrFieldDrqftShift = 20
	RegisterIsrFieldDrqftMask  = 0x100000
)

// GetDrqft PTP Delay Request Frame Transmitted
func (r *RegisterIsrType) GetDrqft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldDrqftMask) != 0
}

// SetDrqft PTP Delay Request Frame Transmitted
func (r *RegisterIsrType) SetDrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldDrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldDrqftMask)
	}
}

const (
	RegisterIsrFieldSftShift = 21
	RegisterIsrFieldSftMask  = 0x200000
)

// GetSft PTP Sync Frame Transmitted
func (r *RegisterIsrType) GetSft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldSftMask) != 0
}

// SetSft PTP Sync Frame Transmitted
func (r *RegisterIsrType) SetSft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldSftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldSftMask)
	}
}

const (
	RegisterIsrFieldPdrqfrShift = 22
	RegisterIsrFieldPdrqfrMask  = 0x400000
)

// GetPdrqfr PDelay Request Frame Received
func (r *RegisterIsrType) GetPdrqfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPdrqfrMask) != 0
}

// SetPdrqfr PDelay Request Frame Received
func (r *RegisterIsrType) SetPdrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPdrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPdrqfrMask)
	}
}

const (
	RegisterIsrFieldPdrsfrShift = 23
	RegisterIsrFieldPdrsfrMask  = 0x800000
)

// GetPdrsfr PDelay Response Frame Received
func (r *RegisterIsrType) GetPdrsfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPdrsfrMask) != 0
}

// SetPdrsfr PDelay Response Frame Received
func (r *RegisterIsrType) SetPdrsfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPdrsfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPdrsfrMask)
	}
}

const (
	RegisterIsrFieldPdrqftShift = 24
	RegisterIsrFieldPdrqftMask  = 0x1000000
)

// GetPdrqft PDelay Request Frame Transmitted
func (r *RegisterIsrType) GetPdrqft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPdrqftMask) != 0
}

// SetPdrqft PDelay Request Frame Transmitted
func (r *RegisterIsrType) SetPdrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPdrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPdrqftMask)
	}
}

const (
	RegisterIsrFieldPdrsftShift = 25
	RegisterIsrFieldPdrsftMask  = 0x2000000
)

// GetPdrsft PDelay Response Frame Transmitted
func (r *RegisterIsrType) GetPdrsft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldPdrsftMask) != 0
}

// SetPdrsft PDelay Response Frame Transmitted
func (r *RegisterIsrType) SetPdrsft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldPdrsftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldPdrsftMask)
	}
}

const (
	RegisterIsrFieldSriShift = 26
	RegisterIsrFieldSriMask  = 0x4000000
)

// GetSri TSU Seconds Register Increment
func (r *RegisterIsrType) GetSri() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldSriMask) != 0
}

// SetSri TSU Seconds Register Increment
func (r *RegisterIsrType) SetSri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldSriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldSriMask)
	}
}

const (
	RegisterIsrFieldWolShift = 28
	RegisterIsrFieldWolMask  = 0x10000000
)

// GetWol Wake On LAN
func (r *RegisterIsrType) GetWol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldWolMask) != 0
}

// SetWol Wake On LAN
func (r *RegisterIsrType) SetWol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldWolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldWolMask)
	}
}

const (
	RegisterIsrFieldTsucmpShift = 29
	RegisterIsrFieldTsucmpMask  = 0x20000000
)

// GetTsucmp Tsu timer comparison
func (r *RegisterIsrType) GetTsucmp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldTsucmpMask) != 0
}

// SetTsucmp Tsu timer comparison
func (r *RegisterIsrType) SetTsucmp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsrFieldTsucmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsrFieldTsucmpMask)
	}
}

// RegisterIerType Interrupt Enable Register
type RegisterIerType uint32

func (r *RegisterIerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIerFieldMfsShift = 0
	RegisterIerFieldMfsMask  = 0x1
)

// SetMfs Management Frame Sent
func (r *RegisterIerType) SetMfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldMfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldMfsMask)
	}
}

const (
	RegisterIerFieldRcompShift = 1
	RegisterIerFieldRcompMask  = 0x2
)

// SetRcomp Receive Complete
func (r *RegisterIerType) SetRcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRcompMask)
	}
}

const (
	RegisterIerFieldRxubrShift = 2
	RegisterIerFieldRxubrMask  = 0x4
)

// SetRxubr RX Used Bit Read
func (r *RegisterIerType) SetRxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRxubrMask)
	}
}

const (
	RegisterIerFieldTxubrShift = 3
	RegisterIerFieldTxubrMask  = 0x8
)

// SetTxubr TX Used Bit Read
func (r *RegisterIerType) SetTxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTxubrMask)
	}
}

const (
	RegisterIerFieldTurShift = 4
	RegisterIerFieldTurMask  = 0x10
)

// SetTur Transmit Underrun
func (r *RegisterIerType) SetTur(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTurMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTurMask)
	}
}

const (
	RegisterIerFieldRlexShift = 5
	RegisterIerFieldRlexMask  = 0x20
)

// SetRlex Retry Limit Exceeded or Late Collision
func (r *RegisterIerType) SetRlex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRlexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRlexMask)
	}
}

const (
	RegisterIerFieldTfcShift = 6
	RegisterIerFieldTfcMask  = 0x40
)

// SetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterIerType) SetTfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTfcMask)
	}
}

const (
	RegisterIerFieldTcompShift = 7
	RegisterIerFieldTcompMask  = 0x80
)

// SetTcomp Transmit Complete
func (r *RegisterIerType) SetTcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTcompMask)
	}
}

const (
	RegisterIerFieldRovrShift = 10
	RegisterIerFieldRovrMask  = 0x400
)

// SetRovr Receive Overrun
func (r *RegisterIerType) SetRovr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldRovrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldRovrMask)
	}
}

const (
	RegisterIerFieldHrespShift = 11
	RegisterIerFieldHrespMask  = 0x800
)

// SetHresp HRESP Not OK
func (r *RegisterIerType) SetHresp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldHrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldHrespMask)
	}
}

const (
	RegisterIerFieldPfnzShift = 12
	RegisterIerFieldPfnzMask  = 0x1000
)

// SetPfnz Pause Frame with Non-zero Pause Quantum Received
func (r *RegisterIerType) SetPfnz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPfnzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPfnzMask)
	}
}

const (
	RegisterIerFieldPtzShift = 13
	RegisterIerFieldPtzMask  = 0x2000
)

// SetPtz Pause Time Zero
func (r *RegisterIerType) SetPtz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPtzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPtzMask)
	}
}

const (
	RegisterIerFieldPftrShift = 14
	RegisterIerFieldPftrMask  = 0x4000
)

// SetPftr Pause Frame Transmitted
func (r *RegisterIerType) SetPftr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPftrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPftrMask)
	}
}

const (
	RegisterIerFieldExintShift = 15
	RegisterIerFieldExintMask  = 0x8000
)

// SetExint External Interrupt
func (r *RegisterIerType) SetExint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldExintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldExintMask)
	}
}

const (
	RegisterIerFieldDrqfrShift = 18
	RegisterIerFieldDrqfrMask  = 0x40000
)

// SetDrqfr PTP Delay Request Frame Received
func (r *RegisterIerType) SetDrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldDrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldDrqfrMask)
	}
}

const (
	RegisterIerFieldSfrShift = 19
	RegisterIerFieldSfrMask  = 0x80000
)

// SetSfr PTP Sync Frame Received
func (r *RegisterIerType) SetSfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldSfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldSfrMask)
	}
}

const (
	RegisterIerFieldDrqftShift = 20
	RegisterIerFieldDrqftMask  = 0x100000
)

// SetDrqft PTP Delay Request Frame Transmitted
func (r *RegisterIerType) SetDrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldDrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldDrqftMask)
	}
}

const (
	RegisterIerFieldSftShift = 21
	RegisterIerFieldSftMask  = 0x200000
)

// SetSft PTP Sync Frame Transmitted
func (r *RegisterIerType) SetSft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldSftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldSftMask)
	}
}

const (
	RegisterIerFieldPdrqfrShift = 22
	RegisterIerFieldPdrqfrMask  = 0x400000
)

// SetPdrqfr PDelay Request Frame Received
func (r *RegisterIerType) SetPdrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPdrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPdrqfrMask)
	}
}

const (
	RegisterIerFieldPdrsfrShift = 23
	RegisterIerFieldPdrsfrMask  = 0x800000
)

// SetPdrsfr PDelay Response Frame Received
func (r *RegisterIerType) SetPdrsfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPdrsfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPdrsfrMask)
	}
}

const (
	RegisterIerFieldPdrqftShift = 24
	RegisterIerFieldPdrqftMask  = 0x1000000
)

// SetPdrqft PDelay Request Frame Transmitted
func (r *RegisterIerType) SetPdrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPdrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPdrqftMask)
	}
}

const (
	RegisterIerFieldPdrsftShift = 25
	RegisterIerFieldPdrsftMask  = 0x2000000
)

// SetPdrsft PDelay Response Frame Transmitted
func (r *RegisterIerType) SetPdrsft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldPdrsftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldPdrsftMask)
	}
}

const (
	RegisterIerFieldSriShift = 26
	RegisterIerFieldSriMask  = 0x4000000
)

// SetSri TSU Seconds Register Increment
func (r *RegisterIerType) SetSri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldSriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldSriMask)
	}
}

const (
	RegisterIerFieldWolShift = 28
	RegisterIerFieldWolMask  = 0x10000000
)

// SetWol Wake On LAN
func (r *RegisterIerType) SetWol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldWolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldWolMask)
	}
}

const (
	RegisterIerFieldTsucmpShift = 29
	RegisterIerFieldTsucmpMask  = 0x20000000
)

// SetTsucmp Tsu timer comparison
func (r *RegisterIerType) SetTsucmp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldTsucmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldTsucmpMask)
	}
}

// RegisterIdrType Interrupt Disable Register
type RegisterIdrType uint32

func (r *RegisterIdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdrFieldMfsShift = 0
	RegisterIdrFieldMfsMask  = 0x1
)

// SetMfs Management Frame Sent
func (r *RegisterIdrType) SetMfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldMfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldMfsMask)
	}
}

const (
	RegisterIdrFieldRcompShift = 1
	RegisterIdrFieldRcompMask  = 0x2
)

// SetRcomp Receive Complete
func (r *RegisterIdrType) SetRcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldRcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRcompMask)
	}
}

const (
	RegisterIdrFieldRxubrShift = 2
	RegisterIdrFieldRxubrMask  = 0x4
)

// SetRxubr RX Used Bit Read
func (r *RegisterIdrType) SetRxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldRxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRxubrMask)
	}
}

const (
	RegisterIdrFieldTxubrShift = 3
	RegisterIdrFieldTxubrMask  = 0x8
)

// SetTxubr TX Used Bit Read
func (r *RegisterIdrType) SetTxubr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldTxubrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldTxubrMask)
	}
}

const (
	RegisterIdrFieldTurShift = 4
	RegisterIdrFieldTurMask  = 0x10
)

// SetTur Transmit Underrun
func (r *RegisterIdrType) SetTur(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldTurMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldTurMask)
	}
}

const (
	RegisterIdrFieldRlexShift = 5
	RegisterIdrFieldRlexMask  = 0x20
)

// SetRlex Retry Limit Exceeded or Late Collision
func (r *RegisterIdrType) SetRlex(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldRlexMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRlexMask)
	}
}

const (
	RegisterIdrFieldTfcShift = 6
	RegisterIdrFieldTfcMask  = 0x40
)

// SetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterIdrType) SetTfc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldTfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldTfcMask)
	}
}

const (
	RegisterIdrFieldTcompShift = 7
	RegisterIdrFieldTcompMask  = 0x80
)

// SetTcomp Transmit Complete
func (r *RegisterIdrType) SetTcomp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldTcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldTcompMask)
	}
}

const (
	RegisterIdrFieldRovrShift = 10
	RegisterIdrFieldRovrMask  = 0x400
)

// SetRovr Receive Overrun
func (r *RegisterIdrType) SetRovr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldRovrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldRovrMask)
	}
}

const (
	RegisterIdrFieldHrespShift = 11
	RegisterIdrFieldHrespMask  = 0x800
)

// SetHresp HRESP Not OK
func (r *RegisterIdrType) SetHresp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldHrespMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldHrespMask)
	}
}

const (
	RegisterIdrFieldPfnzShift = 12
	RegisterIdrFieldPfnzMask  = 0x1000
)

// SetPfnz Pause Frame with Non-zero Pause Quantum Received
func (r *RegisterIdrType) SetPfnz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPfnzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPfnzMask)
	}
}

const (
	RegisterIdrFieldPtzShift = 13
	RegisterIdrFieldPtzMask  = 0x2000
)

// SetPtz Pause Time Zero
func (r *RegisterIdrType) SetPtz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPtzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPtzMask)
	}
}

const (
	RegisterIdrFieldPftrShift = 14
	RegisterIdrFieldPftrMask  = 0x4000
)

// SetPftr Pause Frame Transmitted
func (r *RegisterIdrType) SetPftr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPftrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPftrMask)
	}
}

const (
	RegisterIdrFieldExintShift = 15
	RegisterIdrFieldExintMask  = 0x8000
)

// SetExint External Interrupt
func (r *RegisterIdrType) SetExint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldExintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldExintMask)
	}
}

const (
	RegisterIdrFieldDrqfrShift = 18
	RegisterIdrFieldDrqfrMask  = 0x40000
)

// SetDrqfr PTP Delay Request Frame Received
func (r *RegisterIdrType) SetDrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldDrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldDrqfrMask)
	}
}

const (
	RegisterIdrFieldSfrShift = 19
	RegisterIdrFieldSfrMask  = 0x80000
)

// SetSfr PTP Sync Frame Received
func (r *RegisterIdrType) SetSfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldSfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldSfrMask)
	}
}

const (
	RegisterIdrFieldDrqftShift = 20
	RegisterIdrFieldDrqftMask  = 0x100000
)

// SetDrqft PTP Delay Request Frame Transmitted
func (r *RegisterIdrType) SetDrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldDrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldDrqftMask)
	}
}

const (
	RegisterIdrFieldSftShift = 21
	RegisterIdrFieldSftMask  = 0x200000
)

// SetSft PTP Sync Frame Transmitted
func (r *RegisterIdrType) SetSft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldSftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldSftMask)
	}
}

const (
	RegisterIdrFieldPdrqfrShift = 22
	RegisterIdrFieldPdrqfrMask  = 0x400000
)

// SetPdrqfr PDelay Request Frame Received
func (r *RegisterIdrType) SetPdrqfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPdrqfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPdrqfrMask)
	}
}

const (
	RegisterIdrFieldPdrsfrShift = 23
	RegisterIdrFieldPdrsfrMask  = 0x800000
)

// SetPdrsfr PDelay Response Frame Received
func (r *RegisterIdrType) SetPdrsfr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPdrsfrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPdrsfrMask)
	}
}

const (
	RegisterIdrFieldPdrqftShift = 24
	RegisterIdrFieldPdrqftMask  = 0x1000000
)

// SetPdrqft PDelay Request Frame Transmitted
func (r *RegisterIdrType) SetPdrqft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPdrqftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPdrqftMask)
	}
}

const (
	RegisterIdrFieldPdrsftShift = 25
	RegisterIdrFieldPdrsftMask  = 0x2000000
)

// SetPdrsft PDelay Response Frame Transmitted
func (r *RegisterIdrType) SetPdrsft(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldPdrsftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldPdrsftMask)
	}
}

const (
	RegisterIdrFieldSriShift = 26
	RegisterIdrFieldSriMask  = 0x4000000
)

// SetSri TSU Seconds Register Increment
func (r *RegisterIdrType) SetSri(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldSriMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldSriMask)
	}
}

const (
	RegisterIdrFieldWolShift = 28
	RegisterIdrFieldWolMask  = 0x10000000
)

// SetWol Wake On LAN
func (r *RegisterIdrType) SetWol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldWolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldWolMask)
	}
}

const (
	RegisterIdrFieldTsucmpShift = 29
	RegisterIdrFieldTsucmpMask  = 0x20000000
)

// SetTsucmp Tsu timer comparison
func (r *RegisterIdrType) SetTsucmp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldTsucmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldTsucmpMask)
	}
}

// RegisterImrType Interrupt Mask Register
type RegisterImrType uint32

func (r *RegisterImrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldMfsShift = 0
	RegisterImrFieldMfsMask  = 0x1
)

// GetMfs Management Frame Sent
func (r *RegisterImrType) GetMfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldMfsMask) != 0
}

const (
	RegisterImrFieldRcompShift = 1
	RegisterImrFieldRcompMask  = 0x2
)

// GetRcomp Receive Complete
func (r *RegisterImrType) GetRcomp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRcompMask) != 0
}

const (
	RegisterImrFieldRxubrShift = 2
	RegisterImrFieldRxubrMask  = 0x4
)

// GetRxubr RX Used Bit Read
func (r *RegisterImrType) GetRxubr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRxubrMask) != 0
}

const (
	RegisterImrFieldTxubrShift = 3
	RegisterImrFieldTxubrMask  = 0x8
)

// GetTxubr TX Used Bit Read
func (r *RegisterImrType) GetTxubr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTxubrMask) != 0
}

const (
	RegisterImrFieldTurShift = 4
	RegisterImrFieldTurMask  = 0x10
)

// GetTur Transmit Underrun
func (r *RegisterImrType) GetTur() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTurMask) != 0
}

const (
	RegisterImrFieldRlexShift = 5
	RegisterImrFieldRlexMask  = 0x20
)

// GetRlex Retry Limit Exceeded
func (r *RegisterImrType) GetRlex() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRlexMask) != 0
}

const (
	RegisterImrFieldTfcShift = 6
	RegisterImrFieldTfcMask  = 0x40
)

// GetTfc Transmit Frame Corruption Due to AHB Error
func (r *RegisterImrType) GetTfc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTfcMask) != 0
}

const (
	RegisterImrFieldTcompShift = 7
	RegisterImrFieldTcompMask  = 0x80
)

// GetTcomp Transmit Complete
func (r *RegisterImrType) GetTcomp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTcompMask) != 0
}

const (
	RegisterImrFieldRovrShift = 10
	RegisterImrFieldRovrMask  = 0x400
)

// GetRovr Receive Overrun
func (r *RegisterImrType) GetRovr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldRovrMask) != 0
}

const (
	RegisterImrFieldHrespShift = 11
	RegisterImrFieldHrespMask  = 0x800
)

// GetHresp HRESP Not OK
func (r *RegisterImrType) GetHresp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldHrespMask) != 0
}

const (
	RegisterImrFieldPfnzShift = 12
	RegisterImrFieldPfnzMask  = 0x1000
)

// GetPfnz Pause Frame with Non-zero Pause Quantum Received
func (r *RegisterImrType) GetPfnz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPfnzMask) != 0
}

const (
	RegisterImrFieldPtzShift = 13
	RegisterImrFieldPtzMask  = 0x2000
)

// GetPtz Pause Time Zero
func (r *RegisterImrType) GetPtz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPtzMask) != 0
}

const (
	RegisterImrFieldPftrShift = 14
	RegisterImrFieldPftrMask  = 0x4000
)

// GetPftr Pause Frame Transmitted
func (r *RegisterImrType) GetPftr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPftrMask) != 0
}

const (
	RegisterImrFieldExintShift = 15
	RegisterImrFieldExintMask  = 0x8000
)

// GetExint External Interrupt
func (r *RegisterImrType) GetExint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldExintMask) != 0
}

const (
	RegisterImrFieldDrqfrShift = 18
	RegisterImrFieldDrqfrMask  = 0x40000
)

// GetDrqfr PTP Delay Request Frame Received
func (r *RegisterImrType) GetDrqfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldDrqfrMask) != 0
}

const (
	RegisterImrFieldSfrShift = 19
	RegisterImrFieldSfrMask  = 0x80000
)

// GetSfr PTP Sync Frame Received
func (r *RegisterImrType) GetSfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldSfrMask) != 0
}

const (
	RegisterImrFieldDrqftShift = 20
	RegisterImrFieldDrqftMask  = 0x100000
)

// GetDrqft PTP Delay Request Frame Transmitted
func (r *RegisterImrType) GetDrqft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldDrqftMask) != 0
}

const (
	RegisterImrFieldSftShift = 21
	RegisterImrFieldSftMask  = 0x200000
)

// GetSft PTP Sync Frame Transmitted
func (r *RegisterImrType) GetSft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldSftMask) != 0
}

const (
	RegisterImrFieldPdrqfrShift = 22
	RegisterImrFieldPdrqfrMask  = 0x400000
)

// GetPdrqfr PDelay Request Frame Received
func (r *RegisterImrType) GetPdrqfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPdrqfrMask) != 0
}

const (
	RegisterImrFieldPdrsfrShift = 23
	RegisterImrFieldPdrsfrMask  = 0x800000
)

// GetPdrsfr PDelay Response Frame Received
func (r *RegisterImrType) GetPdrsfr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPdrsfrMask) != 0
}

const (
	RegisterImrFieldPdrqftShift = 24
	RegisterImrFieldPdrqftMask  = 0x1000000
)

// GetPdrqft PDelay Request Frame Transmitted
func (r *RegisterImrType) GetPdrqft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPdrqftMask) != 0
}

const (
	RegisterImrFieldPdrsftShift = 25
	RegisterImrFieldPdrsftMask  = 0x2000000
)

// GetPdrsft PDelay Response Frame Transmitted
func (r *RegisterImrType) GetPdrsft() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldPdrsftMask) != 0
}

const (
	RegisterImrFieldSriShift = 26
	RegisterImrFieldSriMask  = 0x4000000
)

// GetSri TSU Seconds Register Increment
func (r *RegisterImrType) GetSri() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldSriMask) != 0
}

const (
	RegisterImrFieldWolShift = 28
	RegisterImrFieldWolMask  = 0x10000000
)

// GetWol Wake On Lan
func (r *RegisterImrType) GetWol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldWolMask) != 0
}

const (
	RegisterImrFieldTsucmpShift = 29
	RegisterImrFieldTsucmpMask  = 0x20000000
)

// GetTsucmp Tsu timer comparison
func (r *RegisterImrType) GetTsucmp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldTsucmpMask) != 0
}

// RegisterManType PHY Maintenance Register
type RegisterManType uint32

func (r *RegisterManType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterManType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterManType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterManType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterManType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterManFieldDataShift = 0
	RegisterManFieldDataMask  = 0xffff
)

// GetData PHY Data
func (r *RegisterManType) GetData() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterManFieldDataMask) >> RegisterManFieldDataShift)
}

// SetData PHY Data
func (r *RegisterManType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterManFieldDataMask)|(uint32(value)<<RegisterManFieldDataShift))
}

const (
	RegisterManFieldWtnShift = 16
	RegisterManFieldWtnMask  = 0x30000
)

// GetWtn Write Ten
func (r *RegisterManType) GetWtn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterManFieldWtnMask) >> RegisterManFieldWtnShift)
}

// SetWtn Write Ten
func (r *RegisterManType) SetWtn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterManFieldWtnMask)|(uint32(value)<<RegisterManFieldWtnShift))
}

const (
	RegisterManFieldRegaShift = 18
	RegisterManFieldRegaMask  = 0x7c0000
)

// GetRega Register Address
func (r *RegisterManType) GetRega() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterManFieldRegaMask) >> RegisterManFieldRegaShift)
}

// SetRega Register Address
func (r *RegisterManType) SetRega(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterManFieldRegaMask)|(uint32(value)<<RegisterManFieldRegaShift))
}

const (
	RegisterManFieldPhyaShift = 23
	RegisterManFieldPhyaMask  = 0xf800000
)

// GetPhya PHY Address
func (r *RegisterManType) GetPhya() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterManFieldPhyaMask) >> RegisterManFieldPhyaShift)
}

// SetPhya PHY Address
func (r *RegisterManType) SetPhya(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterManFieldPhyaMask)|(uint32(value)<<RegisterManFieldPhyaShift))
}

const (
	RegisterManFieldOpShift = 28
	RegisterManFieldOpMask  = 0x30000000
)

// GetOp Operation
func (r *RegisterManType) GetOp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterManFieldOpMask) >> RegisterManFieldOpShift)
}

// SetOp Operation
func (r *RegisterManType) SetOp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterManFieldOpMask)|(uint32(value)<<RegisterManFieldOpShift))
}

const (
	RegisterManFieldClttoShift = 30
	RegisterManFieldClttoMask  = 0x40000000
)

// GetCltto Clause 22 Operation
func (r *RegisterManType) GetCltto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterManFieldClttoMask) != 0
}

// SetCltto Clause 22 Operation
func (r *RegisterManType) SetCltto(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterManFieldClttoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterManFieldClttoMask)
	}
}

const (
	RegisterManFieldWzoShift = 31
	RegisterManFieldWzoMask  = 0x80000000
)

// GetWzo Write ZERO
func (r *RegisterManType) GetWzo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterManFieldWzoMask) != 0
}

// SetWzo Write ZERO
func (r *RegisterManType) SetWzo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterManFieldWzoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterManFieldWzoMask)
	}
}

// RegisterRpqType Received Pause Quantum Register
type RegisterRpqType uint32

func (r *RegisterRpqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRpqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRpqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRpqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRpqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRpqFieldRpqShift = 0
	RegisterRpqFieldRpqMask  = 0xffff
)

// GetRpq Received Pause Quantum
func (r *RegisterRpqType) GetRpq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRpqFieldRpqMask) >> RegisterRpqFieldRpqShift)
}

// RegisterTpqType Transmit Pause Quantum Register
type RegisterTpqType uint32

func (r *RegisterTpqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTpqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTpqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTpqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTpqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTpqFieldTpqShift = 0
	RegisterTpqFieldTpqMask  = 0xffff
)

// GetTpq Transmit Pause Quantum
func (r *RegisterTpqType) GetTpq() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTpqFieldTpqMask) >> RegisterTpqFieldTpqShift)
}

// SetTpq Transmit Pause Quantum
func (r *RegisterTpqType) SetTpq(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTpqFieldTpqMask)|(uint32(value)<<RegisterTpqFieldTpqShift))
}

// RegisterTpsfType TX partial store and forward Register
type RegisterTpsfType uint32

func (r *RegisterTpsfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTpsfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTpsfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTpsfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTpsfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTpsfFieldTpb1adrShift = 0
	RegisterTpsfFieldTpb1adrMask  = 0x3ff
)

// GetTpb1adr TX packet buffer address
func (r *RegisterTpsfType) GetTpb1adr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTpsfFieldTpb1adrMask) >> RegisterTpsfFieldTpb1adrShift)
}

// SetTpb1adr TX packet buffer address
func (r *RegisterTpsfType) SetTpb1adr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTpsfFieldTpb1adrMask)|(uint32(value)<<RegisterTpsfFieldTpb1adrShift))
}

const (
	RegisterTpsfFieldEntxpShift = 31
	RegisterTpsfFieldEntxpMask  = 0x80000000
)

// GetEntxp Enable TX partial store and forward operation
func (r *RegisterTpsfType) GetEntxp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTpsfFieldEntxpMask) != 0
}

// SetEntxp Enable TX partial store and forward operation
func (r *RegisterTpsfType) SetEntxp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTpsfFieldEntxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTpsfFieldEntxpMask)
	}
}

// RegisterRpsfType RX partial store and forward Register
type RegisterRpsfType uint32

func (r *RegisterRpsfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRpsfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRpsfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRpsfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRpsfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRpsfFieldRpb1adrShift = 0
	RegisterRpsfFieldRpb1adrMask  = 0x3ff
)

// GetRpb1adr RX packet buffer address
func (r *RegisterRpsfType) GetRpb1adr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRpsfFieldRpb1adrMask) >> RegisterRpsfFieldRpb1adrShift)
}

// SetRpb1adr RX packet buffer address
func (r *RegisterRpsfType) SetRpb1adr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRpsfFieldRpb1adrMask)|(uint32(value)<<RegisterRpsfFieldRpb1adrShift))
}

const (
	RegisterRpsfFieldEnrxpShift = 31
	RegisterRpsfFieldEnrxpMask  = 0x80000000
)

// GetEnrxp Enable RX partial store and forward operation
func (r *RegisterRpsfType) GetEnrxp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRpsfFieldEnrxpMask) != 0
}

// SetEnrxp Enable RX partial store and forward operation
func (r *RegisterRpsfType) SetEnrxp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRpsfFieldEnrxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRpsfFieldEnrxpMask)
	}
}

// RegisterRjfmlType RX Jumbo Frame Max Length Register
type RegisterRjfmlType uint32

func (r *RegisterRjfmlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRjfmlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRjfmlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRjfmlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRjfmlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRjfmlFieldFmlShift = 0
	RegisterRjfmlFieldFmlMask  = 0x3fff
)

// GetFml Frame Max Length
func (r *RegisterRjfmlType) GetFml() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRjfmlFieldFmlMask) >> RegisterRjfmlFieldFmlShift)
}

// SetFml Frame Max Length
func (r *RegisterRjfmlType) SetFml(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRjfmlFieldFmlMask)|(uint32(value)<<RegisterRjfmlFieldFmlShift))
}

// RegisterHrbType Hash Register Bottom [31:0]
type RegisterHrbType uint32

func (r *RegisterHrbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHrbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHrbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHrbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHrbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHrbFieldAddrShift = 0
	RegisterHrbFieldAddrMask  = 0xffffffff
)

// GetAddr Hash Address
func (r *RegisterHrbType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHrbFieldAddrMask) >> RegisterHrbFieldAddrShift)
}

// SetAddr Hash Address
func (r *RegisterHrbType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHrbFieldAddrMask)|(uint32(value)<<RegisterHrbFieldAddrShift))
}

// RegisterHrtType Hash Register Top [63:32]
type RegisterHrtType uint32

func (r *RegisterHrtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHrtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHrtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHrtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHrtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHrtFieldAddrShift = 0
	RegisterHrtFieldAddrMask  = 0xffffffff
)

// GetAddr Hash Address
func (r *RegisterHrtType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHrtFieldAddrMask) >> RegisterHrtFieldAddrShift)
}

// SetAddr Hash Address
func (r *RegisterHrtType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHrtFieldAddrMask)|(uint32(value)<<RegisterHrtFieldAddrShift))
}

// RegisterTidmType Type ID Match Register
type RegisterTidmType uint32

func (r *RegisterTidmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTidmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTidmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTidmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTidmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTidmFieldTidShift = 0
	RegisterTidmFieldTidMask  = 0xffff
)

// GetTid Type ID Match 1
func (r *RegisterTidmType) GetTid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTidmFieldTidMask) >> RegisterTidmFieldTidShift)
}

// SetTid Type ID Match 1
func (r *RegisterTidmType) SetTid(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTidmFieldTidMask)|(uint32(value)<<RegisterTidmFieldTidShift))
}

// RegisterWolType Wake on LAN
type RegisterWolType uint32

func (r *RegisterWolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWolFieldIpShift = 0
	RegisterWolFieldIpMask  = 0xffff
)

// GetIp IP address
func (r *RegisterWolType) GetIp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWolFieldIpMask) >> RegisterWolFieldIpShift)
}

// SetIp IP address
func (r *RegisterWolType) SetIp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWolFieldIpMask)|(uint32(value)<<RegisterWolFieldIpShift))
}

const (
	RegisterWolFieldMagShift = 16
	RegisterWolFieldMagMask  = 0x10000
)

// GetMag Event enable
func (r *RegisterWolType) GetMag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWolFieldMagMask) != 0
}

// SetMag Event enable
func (r *RegisterWolType) SetMag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWolFieldMagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWolFieldMagMask)
	}
}

const (
	RegisterWolFieldArpShift = 17
	RegisterWolFieldArpMask  = 0x20000
)

// GetArp LAN ARP req
func (r *RegisterWolType) GetArp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWolFieldArpMask) != 0
}

// SetArp LAN ARP req
func (r *RegisterWolType) SetArp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWolFieldArpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWolFieldArpMask)
	}
}

const (
	RegisterWolFieldSa1Shift = 18
	RegisterWolFieldSa1Mask  = 0x40000
)

// GetSa1 WOL specific address reg 1
func (r *RegisterWolType) GetSa1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWolFieldSa1Mask) != 0
}

// SetSa1 WOL specific address reg 1
func (r *RegisterWolType) SetSa1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWolFieldSa1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWolFieldSa1Mask)
	}
}

const (
	RegisterWolFieldMtiShift = 19
	RegisterWolFieldMtiMask  = 0x80000
)

// GetMti WOL LAN multicast
func (r *RegisterWolType) GetMti() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWolFieldMtiMask) != 0
}

// SetMti WOL LAN multicast
func (r *RegisterWolType) SetMti(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWolFieldMtiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWolFieldMtiMask)
	}
}

// RegisterIpgsType IPG Stretch Register
type RegisterIpgsType uint32

func (r *RegisterIpgsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIpgsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIpgsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIpgsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIpgsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIpgsFieldFlShift = 0
	RegisterIpgsFieldFlMask  = 0xffff
)

// GetFl Frame Length
func (r *RegisterIpgsType) GetFl() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIpgsFieldFlMask) >> RegisterIpgsFieldFlShift)
}

// SetFl Frame Length
func (r *RegisterIpgsType) SetFl(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpgsFieldFlMask)|(uint32(value)<<RegisterIpgsFieldFlShift))
}

// RegisterSvlanType Stacked VLAN Register
type RegisterSvlanType uint32

func (r *RegisterSvlanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSvlanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSvlanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSvlanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSvlanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSvlanFieldVlantypeShift = 0
	RegisterSvlanFieldVlantypeMask  = 0xffff
)

// GetVlantype User Defined VLAN_TYPE Field
func (r *RegisterSvlanType) GetVlantype() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSvlanFieldVlantypeMask) >> RegisterSvlanFieldVlantypeShift)
}

// SetVlantype User Defined VLAN_TYPE Field
func (r *RegisterSvlanType) SetVlantype(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSvlanFieldVlantypeMask)|(uint32(value)<<RegisterSvlanFieldVlantypeShift))
}

const (
	RegisterSvlanFieldEsvlanShift = 31
	RegisterSvlanFieldEsvlanMask  = 0x80000000
)

// GetEsvlan Enable Stacked VLAN Processing Mode
func (r *RegisterSvlanType) GetEsvlan() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSvlanFieldEsvlanMask) != 0
}

// SetEsvlan Enable Stacked VLAN Processing Mode
func (r *RegisterSvlanType) SetEsvlan(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSvlanFieldEsvlanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSvlanFieldEsvlanMask)
	}
}

// RegisterTpfcpType Transmit PFC Pause Register
type RegisterTpfcpType uint32

func (r *RegisterTpfcpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTpfcpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTpfcpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTpfcpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTpfcpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTpfcpFieldPevShift = 0
	RegisterTpfcpFieldPevMask  = 0xff
)

// GetPev Priority Enable Vector
func (r *RegisterTpfcpType) GetPev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTpfcpFieldPevMask) >> RegisterTpfcpFieldPevShift)
}

// SetPev Priority Enable Vector
func (r *RegisterTpfcpType) SetPev(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTpfcpFieldPevMask)|(uint32(value)<<RegisterTpfcpFieldPevShift))
}

const (
	RegisterTpfcpFieldPqShift = 8
	RegisterTpfcpFieldPqMask  = 0xff00
)

// GetPq Pause Quantum
func (r *RegisterTpfcpType) GetPq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTpfcpFieldPqMask) >> RegisterTpfcpFieldPqShift)
}

// SetPq Pause Quantum
func (r *RegisterTpfcpType) SetPq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTpfcpFieldPqMask)|(uint32(value)<<RegisterTpfcpFieldPqShift))
}

// RegisterSamb1Type Specific Address 1 Mask Bottom [31:0] Register
type RegisterSamb1Type uint32

func (r *RegisterSamb1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamb1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamb1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamb1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamb1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamb1FieldAddrShift = 0
	RegisterSamb1FieldAddrMask  = 0xffffffff
)

// GetAddr Specific Address 1 Mask
func (r *RegisterSamb1Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSamb1FieldAddrMask) >> RegisterSamb1FieldAddrShift)
}

// SetAddr Specific Address 1 Mask
func (r *RegisterSamb1Type) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamb1FieldAddrMask)|(uint32(value)<<RegisterSamb1FieldAddrShift))
}

// RegisterSamt1Type Specific Address 1 Mask Top [47:32] Register
type RegisterSamt1Type uint32

func (r *RegisterSamt1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSamt1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSamt1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSamt1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSamt1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSamt1FieldAddrShift = 0
	RegisterSamt1FieldAddrMask  = 0xffff
)

// GetAddr Specific Address 1 Mask
func (r *RegisterSamt1Type) GetAddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSamt1FieldAddrMask) >> RegisterSamt1FieldAddrShift)
}

// SetAddr Specific Address 1 Mask
func (r *RegisterSamt1Type) SetAddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSamt1FieldAddrMask)|(uint32(value)<<RegisterSamt1FieldAddrShift))
}

// RegisterNscType Tsu timer comparison nanoseconds Register
type RegisterNscType uint32

func (r *RegisterNscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNscFieldNanosecShift = 0
	RegisterNscFieldNanosecMask  = 0x1fffff
)

// GetNanosec 1588 Timer Nanosecond comparison value
func (r *RegisterNscType) GetNanosec() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNscFieldNanosecMask) >> RegisterNscFieldNanosecShift)
}

// SetNanosec 1588 Timer Nanosecond comparison value
func (r *RegisterNscType) SetNanosec(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNscFieldNanosecMask)|(uint32(value)<<RegisterNscFieldNanosecShift))
}

// RegisterSclType Tsu timer second comparison Register
type RegisterSclType uint32

func (r *RegisterSclType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSclType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSclType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSclType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSclType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSclFieldSecShift = 0
	RegisterSclFieldSecMask  = 0xffffffff
)

// GetSec 1588 Timer Second comparison value
func (r *RegisterSclType) GetSec() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSclFieldSecMask) >> RegisterSclFieldSecShift)
}

// SetSec 1588 Timer Second comparison value
func (r *RegisterSclType) SetSec(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSclFieldSecMask)|(uint32(value)<<RegisterSclFieldSecShift))
}

// RegisterSchType Tsu timer second comparison Register
type RegisterSchType uint32

func (r *RegisterSchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSchFieldSecShift = 0
	RegisterSchFieldSecMask  = 0xffff
)

// GetSec 1588 Timer Second comparison value
func (r *RegisterSchType) GetSec() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSchFieldSecMask) >> RegisterSchFieldSecShift)
}

// SetSec 1588 Timer Second comparison value
func (r *RegisterSchType) SetSec(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSchFieldSecMask)|(uint32(value)<<RegisterSchFieldSecShift))
}

// RegisterEftshType PTP Event Frame Transmitted Seconds High Register
type RegisterEftshType uint32

func (r *RegisterEftshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEftshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEftshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEftshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEftshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEftshFieldRudShift = 0
	RegisterEftshFieldRudMask  = 0xffff
)

// GetRud Register Update
func (r *RegisterEftshType) GetRud() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEftshFieldRudMask) >> RegisterEftshFieldRudShift)
}

// RegisterEfrshType PTP Event Frame Received Seconds High Register
type RegisterEfrshType uint32

func (r *RegisterEfrshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEfrshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEfrshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEfrshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEfrshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEfrshFieldRudShift = 0
	RegisterEfrshFieldRudMask  = 0xffff
)

// GetRud Register Update
func (r *RegisterEfrshType) GetRud() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEfrshFieldRudMask) >> RegisterEfrshFieldRudShift)
}

// RegisterPeftshType PTP Peer Event Frame Transmitted Seconds High Register
type RegisterPeftshType uint32

func (r *RegisterPeftshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeftshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeftshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeftshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeftshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeftshFieldRudShift = 0
	RegisterPeftshFieldRudMask  = 0xffff
)

// GetRud Register Update
func (r *RegisterPeftshType) GetRud() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPeftshFieldRudMask) >> RegisterPeftshFieldRudShift)
}

// RegisterPefrshType PTP Peer Event Frame Received Seconds High Register
type RegisterPefrshType uint32

func (r *RegisterPefrshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPefrshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPefrshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPefrshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPefrshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPefrshFieldRudShift = 0
	RegisterPefrshFieldRudMask  = 0xffff
)

// GetRud Register Update
func (r *RegisterPefrshType) GetRud() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPefrshFieldRudMask) >> RegisterPefrshFieldRudShift)
}

// RegisterOtloType Octets Transmitted [31:0] Register
type RegisterOtloType uint32

func (r *RegisterOtloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtloFieldTxoShift = 0
	RegisterOtloFieldTxoMask  = 0xffffffff
)

// GetTxo Transmitted Octets
func (r *RegisterOtloType) GetTxo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtloFieldTxoMask) >> RegisterOtloFieldTxoShift)
}

// RegisterOthiType Octets Transmitted [47:32] Register
type RegisterOthiType uint32

func (r *RegisterOthiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOthiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOthiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOthiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOthiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOthiFieldTxoShift = 0
	RegisterOthiFieldTxoMask  = 0xffff
)

// GetTxo Transmitted Octets
func (r *RegisterOthiType) GetTxo() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOthiFieldTxoMask) >> RegisterOthiFieldTxoShift)
}

// RegisterFtType Frames Transmitted Register
type RegisterFtType uint32

func (r *RegisterFtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFtFieldFtxShift = 0
	RegisterFtFieldFtxMask  = 0xffffffff
)

// GetFtx Frames Transmitted without Error
func (r *RegisterFtType) GetFtx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFtFieldFtxMask) >> RegisterFtFieldFtxShift)
}

// RegisterBcftType Broadcast Frames Transmitted Register
type RegisterBcftType uint32

func (r *RegisterBcftType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBcftType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBcftType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBcftType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBcftType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBcftFieldBftxShift = 0
	RegisterBcftFieldBftxMask  = 0xffffffff
)

// GetBftx Broadcast Frames Transmitted without Error
func (r *RegisterBcftType) GetBftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBcftFieldBftxMask) >> RegisterBcftFieldBftxShift)
}

// RegisterMftType Multicast Frames Transmitted Register
type RegisterMftType uint32

func (r *RegisterMftType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMftType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMftType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMftType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMftType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMftFieldMftxShift = 0
	RegisterMftFieldMftxMask  = 0xffffffff
)

// GetMftx Multicast Frames Transmitted without Error
func (r *RegisterMftType) GetMftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMftFieldMftxMask) >> RegisterMftFieldMftxShift)
}

// RegisterPftType Pause Frames Transmitted Register
type RegisterPftType uint32

func (r *RegisterPftType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPftType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPftType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPftType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPftType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPftFieldPftxShift = 0
	RegisterPftFieldPftxMask  = 0xffff
)

// GetPftx Pause Frames Transmitted Register
func (r *RegisterPftType) GetPftx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPftFieldPftxMask) >> RegisterPftFieldPftxShift)
}

// RegisterBft64Type 64 Byte Frames Transmitted Register
type RegisterBft64Type uint32

func (r *RegisterBft64Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBft64Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBft64Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBft64Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBft64Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBft64FieldNftxShift = 0
	RegisterBft64FieldNftxMask  = 0xffffffff
)

// GetNftx 64 Byte Frames Transmitted without Error
func (r *RegisterBft64Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBft64FieldNftxMask) >> RegisterBft64FieldNftxShift)
}

// RegisterTbft127Type 65 to 127 Byte Frames Transmitted Register
type RegisterTbft127Type uint32

func (r *RegisterTbft127Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbft127Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbft127Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbft127Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbft127Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbft127FieldNftxShift = 0
	RegisterTbft127FieldNftxMask  = 0xffffffff
)

// GetNftx 65 to 127 Byte Frames Transmitted without Error
func (r *RegisterTbft127Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbft127FieldNftxMask) >> RegisterTbft127FieldNftxShift)
}

// RegisterTbft255Type 128 to 255 Byte Frames Transmitted Register
type RegisterTbft255Type uint32

func (r *RegisterTbft255Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbft255Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbft255Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbft255Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbft255Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbft255FieldNftxShift = 0
	RegisterTbft255FieldNftxMask  = 0xffffffff
)

// GetNftx 128 to 255 Byte Frames Transmitted without Error
func (r *RegisterTbft255Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbft255FieldNftxMask) >> RegisterTbft255FieldNftxShift)
}

// RegisterTbft511Type 256 to 511 Byte Frames Transmitted Register
type RegisterTbft511Type uint32

func (r *RegisterTbft511Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbft511Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbft511Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbft511Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbft511Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbft511FieldNftxShift = 0
	RegisterTbft511FieldNftxMask  = 0xffffffff
)

// GetNftx 256 to 511 Byte Frames Transmitted without Error
func (r *RegisterTbft511Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbft511FieldNftxMask) >> RegisterTbft511FieldNftxShift)
}

// RegisterTbft1023Type 512 to 1023 Byte Frames Transmitted Register
type RegisterTbft1023Type uint32

func (r *RegisterTbft1023Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbft1023Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbft1023Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbft1023Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbft1023Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbft1023FieldNftxShift = 0
	RegisterTbft1023FieldNftxMask  = 0xffffffff
)

// GetNftx 512 to 1023 Byte Frames Transmitted without Error
func (r *RegisterTbft1023Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbft1023FieldNftxMask) >> RegisterTbft1023FieldNftxShift)
}

// RegisterTbft1518Type 1024 to 1518 Byte Frames Transmitted Register
type RegisterTbft1518Type uint32

func (r *RegisterTbft1518Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbft1518Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbft1518Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbft1518Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbft1518Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbft1518FieldNftxShift = 0
	RegisterTbft1518FieldNftxMask  = 0xffffffff
)

// GetNftx 1024 to 1518 Byte Frames Transmitted without Error
func (r *RegisterTbft1518Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbft1518FieldNftxMask) >> RegisterTbft1518FieldNftxShift)
}

// RegisterGtbft1518Type Greater Than 1518 Byte Frames Transmitted Register
type RegisterGtbft1518Type uint32

func (r *RegisterGtbft1518Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGtbft1518Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGtbft1518Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGtbft1518Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGtbft1518Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGtbft1518FieldNftxShift = 0
	RegisterGtbft1518FieldNftxMask  = 0xffffffff
)

// GetNftx Greater than 1518 Byte Frames Transmitted without Error
func (r *RegisterGtbft1518Type) GetNftx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGtbft1518FieldNftxMask) >> RegisterGtbft1518FieldNftxShift)
}

// RegisterTurType Transmit Underruns Register
type RegisterTurType uint32

func (r *RegisterTurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTurFieldTxunrShift = 0
	RegisterTurFieldTxunrMask  = 0x3ff
)

// GetTxunr Transmit Underruns
func (r *RegisterTurType) GetTxunr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTurFieldTxunrMask) >> RegisterTurFieldTxunrShift)
}

// RegisterScfType Single Collision Frames Register
type RegisterScfType uint32

func (r *RegisterScfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScfFieldScolShift = 0
	RegisterScfFieldScolMask  = 0x3ffff
)

// GetScol Single Collision
func (r *RegisterScfType) GetScol() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScfFieldScolMask) >> RegisterScfFieldScolShift)
}

// RegisterMcfType Multiple Collision Frames Register
type RegisterMcfType uint32

func (r *RegisterMcfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMcfFieldMcolShift = 0
	RegisterMcfFieldMcolMask  = 0x3ffff
)

// GetMcol Multiple Collision
func (r *RegisterMcfType) GetMcol() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMcfFieldMcolMask) >> RegisterMcfFieldMcolShift)
}

// RegisterEcType Excessive Collisions Register
type RegisterEcType uint32

func (r *RegisterEcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEcFieldXcolShift = 0
	RegisterEcFieldXcolMask  = 0x3ff
)

// GetXcol Excessive Collisions
func (r *RegisterEcType) GetXcol() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEcFieldXcolMask) >> RegisterEcFieldXcolShift)
}

// RegisterLcType Late Collisions Register
type RegisterLcType uint32

func (r *RegisterLcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcFieldLcolShift = 0
	RegisterLcFieldLcolMask  = 0x3ff
)

// GetLcol Late Collisions
func (r *RegisterLcType) GetLcol() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLcFieldLcolMask) >> RegisterLcFieldLcolShift)
}

// RegisterDtfType Deferred Transmission Frames Register
type RegisterDtfType uint32

func (r *RegisterDtfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtfFieldDeftShift = 0
	RegisterDtfFieldDeftMask  = 0x3ffff
)

// GetDeft Deferred Transmission
func (r *RegisterDtfType) GetDeft() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDtfFieldDeftMask) >> RegisterDtfFieldDeftShift)
}

// RegisterCseType Carrier Sense Errors Register
type RegisterCseType uint32

func (r *RegisterCseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCseFieldCsrShift = 0
	RegisterCseFieldCsrMask  = 0x3ff
)

// GetCsr Carrier Sense Error
func (r *RegisterCseType) GetCsr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCseFieldCsrMask) >> RegisterCseFieldCsrShift)
}

// RegisterOrloType Octets Received [31:0] Received
type RegisterOrloType uint32

func (r *RegisterOrloType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOrloType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOrloType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOrloType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOrloType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOrloFieldRxoShift = 0
	RegisterOrloFieldRxoMask  = 0xffffffff
)

// GetRxo Received Octets
func (r *RegisterOrloType) GetRxo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOrloFieldRxoMask) >> RegisterOrloFieldRxoShift)
}

// RegisterOrhiType Octets Received [47:32] Received
type RegisterOrhiType uint32

func (r *RegisterOrhiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOrhiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOrhiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOrhiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOrhiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOrhiFieldRxoShift = 0
	RegisterOrhiFieldRxoMask  = 0xffff
)

// GetRxo Received Octets
func (r *RegisterOrhiType) GetRxo() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOrhiFieldRxoMask) >> RegisterOrhiFieldRxoShift)
}

// RegisterFrType Frames Received Register
type RegisterFrType uint32

func (r *RegisterFrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrFieldFrxShift = 0
	RegisterFrFieldFrxMask  = 0xffffffff
)

// GetFrx Frames Received without Error
func (r *RegisterFrType) GetFrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFrFieldFrxMask) >> RegisterFrFieldFrxShift)
}

// RegisterBcfrType Broadcast Frames Received Register
type RegisterBcfrType uint32

func (r *RegisterBcfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBcfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBcfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBcfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBcfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBcfrFieldBfrxShift = 0
	RegisterBcfrFieldBfrxMask  = 0xffffffff
)

// GetBfrx Broadcast Frames Received without Error
func (r *RegisterBcfrType) GetBfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBcfrFieldBfrxMask) >> RegisterBcfrFieldBfrxShift)
}

// RegisterMfrType Multicast Frames Received Register
type RegisterMfrType uint32

func (r *RegisterMfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMfrFieldMfrxShift = 0
	RegisterMfrFieldMfrxMask  = 0xffffffff
)

// GetMfrx Multicast Frames Received without Error
func (r *RegisterMfrType) GetMfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMfrFieldMfrxMask) >> RegisterMfrFieldMfrxShift)
}

// RegisterPfrType Pause Frames Received Register
type RegisterPfrType uint32

func (r *RegisterPfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfrFieldPfrxShift = 0
	RegisterPfrFieldPfrxMask  = 0xffff
)

// GetPfrx Pause Frames Received Register
func (r *RegisterPfrType) GetPfrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPfrFieldPfrxMask) >> RegisterPfrFieldPfrxShift)
}

// RegisterBfr64Type 64 Byte Frames Received Register
type RegisterBfr64Type uint32

func (r *RegisterBfr64Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBfr64Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBfr64Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBfr64Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBfr64Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBfr64FieldNfrxShift = 0
	RegisterBfr64FieldNfrxMask  = 0xffffffff
)

// GetNfrx 64 Byte Frames Received without Error
func (r *RegisterBfr64Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBfr64FieldNfrxMask) >> RegisterBfr64FieldNfrxShift)
}

// RegisterTbfr127Type 65 to 127 Byte Frames Received Register
type RegisterTbfr127Type uint32

func (r *RegisterTbfr127Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbfr127Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbfr127Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbfr127Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbfr127Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbfr127FieldNfrxShift = 0
	RegisterTbfr127FieldNfrxMask  = 0xffffffff
)

// GetNfrx 65 to 127 Byte Frames Received without Error
func (r *RegisterTbfr127Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbfr127FieldNfrxMask) >> RegisterTbfr127FieldNfrxShift)
}

// RegisterTbfr255Type 128 to 255 Byte Frames Received Register
type RegisterTbfr255Type uint32

func (r *RegisterTbfr255Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbfr255Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbfr255Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbfr255Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbfr255Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbfr255FieldNfrxShift = 0
	RegisterTbfr255FieldNfrxMask  = 0xffffffff
)

// GetNfrx 128 to 255 Byte Frames Received without Error
func (r *RegisterTbfr255Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbfr255FieldNfrxMask) >> RegisterTbfr255FieldNfrxShift)
}

// RegisterTbfr511Type 256 to 511Byte Frames Received Register
type RegisterTbfr511Type uint32

func (r *RegisterTbfr511Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbfr511Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbfr511Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbfr511Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbfr511Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbfr511FieldNfrxShift = 0
	RegisterTbfr511FieldNfrxMask  = 0xffffffff
)

// GetNfrx 256 to 511 Byte Frames Received without Error
func (r *RegisterTbfr511Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbfr511FieldNfrxMask) >> RegisterTbfr511FieldNfrxShift)
}

// RegisterTbfr1023Type 512 to 1023 Byte Frames Received Register
type RegisterTbfr1023Type uint32

func (r *RegisterTbfr1023Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbfr1023Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbfr1023Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbfr1023Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbfr1023Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbfr1023FieldNfrxShift = 0
	RegisterTbfr1023FieldNfrxMask  = 0xffffffff
)

// GetNfrx 512 to 1023 Byte Frames Received without Error
func (r *RegisterTbfr1023Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbfr1023FieldNfrxMask) >> RegisterTbfr1023FieldNfrxShift)
}

// RegisterTbfr1518Type 1024 to 1518 Byte Frames Received Register
type RegisterTbfr1518Type uint32

func (r *RegisterTbfr1518Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbfr1518Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbfr1518Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbfr1518Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbfr1518Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbfr1518FieldNfrxShift = 0
	RegisterTbfr1518FieldNfrxMask  = 0xffffffff
)

// GetNfrx 1024 to 1518 Byte Frames Received without Error
func (r *RegisterTbfr1518Type) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTbfr1518FieldNfrxMask) >> RegisterTbfr1518FieldNfrxShift)
}

// RegisterTmxbfrType 1519 to Maximum Byte Frames Received Register
type RegisterTmxbfrType uint32

func (r *RegisterTmxbfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmxbfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmxbfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmxbfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmxbfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmxbfrFieldNfrxShift = 0
	RegisterTmxbfrFieldNfrxMask  = 0xffffffff
)

// GetNfrx 1519 to Maximum Byte Frames Received without Error
func (r *RegisterTmxbfrType) GetNfrx() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmxbfrFieldNfrxMask) >> RegisterTmxbfrFieldNfrxShift)
}

// RegisterUfrType Undersize Frames Received Register
type RegisterUfrType uint32

func (r *RegisterUfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUfrFieldUfrxShift = 0
	RegisterUfrFieldUfrxMask  = 0x3ff
)

// GetUfrx Undersize Frames Received
func (r *RegisterUfrType) GetUfrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUfrFieldUfrxMask) >> RegisterUfrFieldUfrxShift)
}

// RegisterOfrType Oversize Frames Received Register
type RegisterOfrType uint32

func (r *RegisterOfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOfrFieldOfrxShift = 0
	RegisterOfrFieldOfrxMask  = 0x3ff
)

// GetOfrx Oversized Frames Received
func (r *RegisterOfrType) GetOfrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOfrFieldOfrxMask) >> RegisterOfrFieldOfrxShift)
}

// RegisterJrType Jabbers Received Register
type RegisterJrType uint32

func (r *RegisterJrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJrFieldJrxShift = 0
	RegisterJrFieldJrxMask  = 0x3ff
)

// GetJrx Jabbers Received
func (r *RegisterJrType) GetJrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterJrFieldJrxMask) >> RegisterJrFieldJrxShift)
}

// RegisterFcseType Frame Check Sequence Errors Register
type RegisterFcseType uint32

func (r *RegisterFcseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFcseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFcseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFcseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFcseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFcseFieldFckrShift = 0
	RegisterFcseFieldFckrMask  = 0x3ff
)

// GetFckr Frame Check Sequence Errors
func (r *RegisterFcseType) GetFckr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFcseFieldFckrMask) >> RegisterFcseFieldFckrShift)
}

// RegisterLffeType Length Field Frame Errors Register
type RegisterLffeType uint32

func (r *RegisterLffeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLffeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLffeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLffeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLffeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLffeFieldLferShift = 0
	RegisterLffeFieldLferMask  = 0x3ff
)

// GetLfer Length Field Frame Errors
func (r *RegisterLffeType) GetLfer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLffeFieldLferMask) >> RegisterLffeFieldLferShift)
}

// RegisterRseType Receive Symbol Errors Register
type RegisterRseType uint32

func (r *RegisterRseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRseFieldRxseShift = 0
	RegisterRseFieldRxseMask  = 0x3ff
)

// GetRxse Receive Symbol Errors
func (r *RegisterRseType) GetRxse() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRseFieldRxseMask) >> RegisterRseFieldRxseShift)
}

// RegisterAeType Alignment Errors Register
type RegisterAeType uint32

func (r *RegisterAeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAeFieldAerShift = 0
	RegisterAeFieldAerMask  = 0x3ff
)

// GetAer Alignment Errors
func (r *RegisterAeType) GetAer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAeFieldAerMask) >> RegisterAeFieldAerShift)
}

// RegisterRreType Receive Resource Errors Register
type RegisterRreType uint32

func (r *RegisterRreType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRreType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRreType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRreType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRreType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRreFieldRxrerShift = 0
	RegisterRreFieldRxrerMask  = 0x3ffff
)

// GetRxrer Receive Resource Errors
func (r *RegisterRreType) GetRxrer() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRreFieldRxrerMask) >> RegisterRreFieldRxrerShift)
}

// RegisterRoeType Receive Overrun Register
type RegisterRoeType uint32

func (r *RegisterRoeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRoeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRoeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRoeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRoeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRoeFieldRxovrShift = 0
	RegisterRoeFieldRxovrMask  = 0x3ff
)

// GetRxovr Receive Overruns
func (r *RegisterRoeType) GetRxovr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRoeFieldRxovrMask) >> RegisterRoeFieldRxovrShift)
}

// RegisterIhceType IP Header Checksum Errors Register
type RegisterIhceType uint32

func (r *RegisterIhceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIhceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIhceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIhceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIhceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIhceFieldHckerShift = 0
	RegisterIhceFieldHckerMask  = 0xff
)

// GetHcker IP Header Checksum Errors
func (r *RegisterIhceType) GetHcker() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIhceFieldHckerMask) >> RegisterIhceFieldHckerShift)
}

// RegisterTceType TCP Checksum Errors Register
type RegisterTceType uint32

func (r *RegisterTceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTceFieldTckerShift = 0
	RegisterTceFieldTckerMask  = 0xff
)

// GetTcker TCP Checksum Errors
func (r *RegisterTceType) GetTcker() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTceFieldTckerMask) >> RegisterTceFieldTckerShift)
}

// RegisterUceType UDP Checksum Errors Register
type RegisterUceType uint32

func (r *RegisterUceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUceFieldUckerShift = 0
	RegisterUceFieldUckerMask  = 0xff
)

// GetUcker UDP Checksum Errors
func (r *RegisterUceType) GetUcker() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUceFieldUckerMask) >> RegisterUceFieldUckerShift)
}

// RegisterTisubnType 1588 Timer Increment [15:0] Sub-Nanoseconds Register
type RegisterTisubnType uint32

func (r *RegisterTisubnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTisubnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTisubnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTisubnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTisubnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTisubnFieldLsbtirShift = 0
	RegisterTisubnFieldLsbtirMask  = 0xffff
)

// GetLsbtir Lower Significant Bits of Timer Increment
func (r *RegisterTisubnType) GetLsbtir() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTisubnFieldLsbtirMask) >> RegisterTisubnFieldLsbtirShift)
}

// SetLsbtir Lower Significant Bits of Timer Increment
func (r *RegisterTisubnType) SetLsbtir(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTisubnFieldLsbtirMask)|(uint32(value)<<RegisterTisubnFieldLsbtirShift))
}

// RegisterTshType 1588 Timer Seconds High [15:0] Register
type RegisterTshType uint32

func (r *RegisterTshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTshFieldTcsShift = 0
	RegisterTshFieldTcsMask  = 0xffff
)

// GetTcs Timer Count in Seconds
func (r *RegisterTshType) GetTcs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTshFieldTcsMask) >> RegisterTshFieldTcsShift)
}

// SetTcs Timer Count in Seconds
func (r *RegisterTshType) SetTcs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTshFieldTcsMask)|(uint32(value)<<RegisterTshFieldTcsShift))
}

// RegisterTssslType 1588 Timer Sync Strobe Seconds [31:0] Register
type RegisterTssslType uint32

func (r *RegisterTssslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTssslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTssslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTssslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTssslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTssslFieldVtsShift = 0
	RegisterTssslFieldVtsMask  = 0xffffffff
)

// GetVts Value of Timer Seconds Register Capture
func (r *RegisterTssslType) GetVts() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTssslFieldVtsMask) >> RegisterTssslFieldVtsShift)
}

// SetVts Value of Timer Seconds Register Capture
func (r *RegisterTssslType) SetVts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTssslFieldVtsMask)|(uint32(value)<<RegisterTssslFieldVtsShift))
}

// RegisterTssnType 1588 Timer Sync Strobe Nanoseconds Register
type RegisterTssnType uint32

func (r *RegisterTssnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTssnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTssnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTssnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTssnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTssnFieldVtnShift = 0
	RegisterTssnFieldVtnMask  = 0x3fffffff
)

// GetVtn Value Timer Nanoseconds Register Capture
func (r *RegisterTssnType) GetVtn() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTssnFieldVtnMask) >> RegisterTssnFieldVtnShift)
}

// SetVtn Value Timer Nanoseconds Register Capture
func (r *RegisterTssnType) SetVtn(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTssnFieldVtnMask)|(uint32(value)<<RegisterTssnFieldVtnShift))
}

// RegisterTslType 1588 Timer Seconds [31:0] Register
type RegisterTslType uint32

func (r *RegisterTslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTslFieldTcsShift = 0
	RegisterTslFieldTcsMask  = 0xffffffff
)

// GetTcs Timer Count in Seconds
func (r *RegisterTslType) GetTcs() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTslFieldTcsMask) >> RegisterTslFieldTcsShift)
}

// SetTcs Timer Count in Seconds
func (r *RegisterTslType) SetTcs(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTslFieldTcsMask)|(uint32(value)<<RegisterTslFieldTcsShift))
}

// RegisterTnType 1588 Timer Nanoseconds Register
type RegisterTnType uint32

func (r *RegisterTnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTnFieldTnsShift = 0
	RegisterTnFieldTnsMask  = 0x3fffffff
)

// GetTns Timer Count in Nanoseconds
func (r *RegisterTnType) GetTns() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTnFieldTnsMask) >> RegisterTnFieldTnsShift)
}

// SetTns Timer Count in Nanoseconds
func (r *RegisterTnType) SetTns(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTnFieldTnsMask)|(uint32(value)<<RegisterTnFieldTnsShift))
}

// RegisterTaType 1588 Timer Adjust Register
type RegisterTaType uint32

func (r *RegisterTaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTaFieldItdtShift = 0
	RegisterTaFieldItdtMask  = 0x3fffffff
)

// SetItdt Increment/Decrement
func (r *RegisterTaType) SetItdt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTaFieldItdtMask)|(uint32(value)<<RegisterTaFieldItdtShift))
}

const (
	RegisterTaFieldAdjShift = 31
	RegisterTaFieldAdjMask  = 0x80000000
)

// SetAdj Adjust 1588 Timer
func (r *RegisterTaType) SetAdj(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaFieldAdjMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaFieldAdjMask)
	}
}

// RegisterTiType 1588 Timer Increment Register
type RegisterTiType uint32

func (r *RegisterTiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTiFieldCnsShift = 0
	RegisterTiFieldCnsMask  = 0xff
)

// GetCns Count Nanoseconds
func (r *RegisterTiType) GetCns() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTiFieldCnsMask) >> RegisterTiFieldCnsShift)
}

// SetCns Count Nanoseconds
func (r *RegisterTiType) SetCns(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTiFieldCnsMask)|(uint32(value)<<RegisterTiFieldCnsShift))
}

const (
	RegisterTiFieldAcnsShift = 8
	RegisterTiFieldAcnsMask  = 0xff00
)

// GetAcns Alternative Count Nanoseconds
func (r *RegisterTiType) GetAcns() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTiFieldAcnsMask) >> RegisterTiFieldAcnsShift)
}

// SetAcns Alternative Count Nanoseconds
func (r *RegisterTiType) SetAcns(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTiFieldAcnsMask)|(uint32(value)<<RegisterTiFieldAcnsShift))
}

const (
	RegisterTiFieldNitShift = 16
	RegisterTiFieldNitMask  = 0xff0000
)

// GetNit Number of Increments
func (r *RegisterTiType) GetNit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTiFieldNitMask) >> RegisterTiFieldNitShift)
}

// SetNit Number of Increments
func (r *RegisterTiType) SetNit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTiFieldNitMask)|(uint32(value)<<RegisterTiFieldNitShift))
}

// RegisterEftslType PTP Event Frame Transmitted Seconds Low Register
type RegisterEftslType uint32

func (r *RegisterEftslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEftslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEftslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEftslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEftslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEftslFieldRudShift = 0
	RegisterEftslFieldRudMask  = 0xffffffff
)

// GetRud Register Update
func (r *RegisterEftslType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEftslFieldRudMask) >> RegisterEftslFieldRudShift)
}

// RegisterEftnType PTP Event Frame Transmitted Nanoseconds
type RegisterEftnType uint32

func (r *RegisterEftnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEftnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEftnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEftnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEftnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEftnFieldRudShift = 0
	RegisterEftnFieldRudMask  = 0x3fffffff
)

// GetRud Register Update
func (r *RegisterEftnType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEftnFieldRudMask) >> RegisterEftnFieldRudShift)
}

// RegisterEfrslType PTP Event Frame Received Seconds Low Register
type RegisterEfrslType uint32

func (r *RegisterEfrslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEfrslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEfrslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEfrslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEfrslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEfrslFieldRudShift = 0
	RegisterEfrslFieldRudMask  = 0xffffffff
)

// GetRud Register Update
func (r *RegisterEfrslType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEfrslFieldRudMask) >> RegisterEfrslFieldRudShift)
}

// RegisterEfrnType PTP Event Frame Received Nanoseconds
type RegisterEfrnType uint32

func (r *RegisterEfrnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEfrnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEfrnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEfrnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEfrnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEfrnFieldRudShift = 0
	RegisterEfrnFieldRudMask  = 0x3fffffff
)

// GetRud Register Update
func (r *RegisterEfrnType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEfrnFieldRudMask) >> RegisterEfrnFieldRudShift)
}

// RegisterPeftslType PTP Peer Event Frame Transmitted Seconds Low Register
type RegisterPeftslType uint32

func (r *RegisterPeftslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeftslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeftslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeftslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeftslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeftslFieldRudShift = 0
	RegisterPeftslFieldRudMask  = 0xffffffff
)

// GetRud Register Update
func (r *RegisterPeftslType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPeftslFieldRudMask) >> RegisterPeftslFieldRudShift)
}

// RegisterPeftnType PTP Peer Event Frame Transmitted Nanoseconds
type RegisterPeftnType uint32

func (r *RegisterPeftnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeftnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeftnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeftnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeftnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeftnFieldRudShift = 0
	RegisterPeftnFieldRudMask  = 0x3fffffff
)

// GetRud Register Update
func (r *RegisterPeftnType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPeftnFieldRudMask) >> RegisterPeftnFieldRudShift)
}

// RegisterPefrslType PTP Peer Event Frame Received Seconds Low Register
type RegisterPefrslType uint32

func (r *RegisterPefrslType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPefrslType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPefrslType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPefrslType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPefrslType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPefrslFieldRudShift = 0
	RegisterPefrslFieldRudMask  = 0xffffffff
)

// GetRud Register Update
func (r *RegisterPefrslType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPefrslFieldRudMask) >> RegisterPefrslFieldRudShift)
}

// RegisterPefrnType PTP Peer Event Frame Received Nanoseconds
type RegisterPefrnType uint32

func (r *RegisterPefrnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPefrnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPefrnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPefrnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPefrnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPefrnFieldRudShift = 0
	RegisterPefrnFieldRudMask  = 0x3fffffff
)

// GetRud Register Update
func (r *RegisterPefrnType) GetRud() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPefrnFieldRudMask) >> RegisterPefrnFieldRudShift)
}

// RegisterRlpitrType Receive LPI transition Register
type RegisterRlpitrType uint32

func (r *RegisterRlpitrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRlpitrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRlpitrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRlpitrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRlpitrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRlpitrFieldRlpitrShift = 0
	RegisterRlpitrFieldRlpitrMask  = 0xffff
)

// GetRlpitr Count number of times transition from rx normal idle to low power idle
func (r *RegisterRlpitrType) GetRlpitr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRlpitrFieldRlpitrMask) >> RegisterRlpitrFieldRlpitrShift)
}

// RegisterRlpitiType Receive LPI Time Register
type RegisterRlpitiType uint32

func (r *RegisterRlpitiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRlpitiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRlpitiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRlpitiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRlpitiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRlpitiFieldRlpitiShift = 0
	RegisterRlpitiFieldRlpitiMask  = 0xffffff
)

// GetRlpiti Increment once over 16 ahb clock when LPI indication bit 20 is set in rx mode
func (r *RegisterRlpitiType) GetRlpiti() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRlpitiFieldRlpitiMask) >> RegisterRlpitiFieldRlpitiShift)
}

// RegisterTlpitrType Receive LPI transition Register
type RegisterTlpitrType uint32

func (r *RegisterTlpitrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTlpitrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTlpitrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTlpitrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTlpitrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTlpitrFieldTlpitrShift = 0
	RegisterTlpitrFieldTlpitrMask  = 0xffff
)

// GetTlpitr Count number of times enable LPI tx bit 20 goes from low to high
func (r *RegisterTlpitrType) GetTlpitr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTlpitrFieldTlpitrMask) >> RegisterTlpitrFieldTlpitrShift)
}

// RegisterTlpitiType Receive LPI Time Register
type RegisterTlpitiType uint32

func (r *RegisterTlpitiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTlpitiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTlpitiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTlpitiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTlpitiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTlpitiFieldTlpitiShift = 0
	RegisterTlpitiFieldTlpitiMask  = 0xffffff
)

// GetTlpiti Increment once over 16 ahb clock when LPI indication bit 20 is set in tx mode
func (r *RegisterTlpitiType) GetTlpiti() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTlpitiFieldTlpitiMask) >> RegisterTlpitiFieldTlpitiShift)
}

// RegisterSabType Specific Address Bottom [31:0] Register
type RegisterSabType uint32

func (r *RegisterSabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSabFieldAddrShift = 0
	RegisterSabFieldAddrMask  = 0xffffffff
)

// GetAddr Specific Address 1
func (r *RegisterSabType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSabFieldAddrMask) >> RegisterSabFieldAddrShift)
}

// SetAddr Specific Address 1
func (r *RegisterSabType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSabFieldAddrMask)|(uint32(value)<<RegisterSabFieldAddrShift))
}

// RegisterSatType Specific Address Top [47:32] Register
type RegisterSatType uint32

func (r *RegisterSatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSatFieldAddrShift = 0
	RegisterSatFieldAddrMask  = 0xffff
)

// GetAddr Specific Address 1
func (r *RegisterSatType) GetAddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSatFieldAddrMask) >> RegisterSatFieldAddrShift)
}

// SetAddr Specific Address 1
func (r *RegisterSatType) SetAddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSatFieldAddrMask)|(uint32(value)<<RegisterSatFieldAddrShift))
}
