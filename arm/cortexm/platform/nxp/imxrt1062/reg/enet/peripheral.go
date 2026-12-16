//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package enet

import (
	"unsafe"
	"volatile"
)

var (
	Enet  = (*_enet)(unsafe.Pointer(uintptr(0x402d8000)))
	Enet2 = (*_enet)(unsafe.Pointer(uintptr(0x402d4000)))
)

type _enet struct {
	_                [4]byte
	Eir              RegisterEirType
	Eimr             RegisterEimrType
	_                [4]byte
	Rdar             RegisterRdarType
	Tdar             RegisterTdarType
	_                [12]byte
	Ecr              RegisterEcrType
	_                [24]byte
	Mmfr             RegisterMmfrType
	Mscr             RegisterMscrType
	_                [28]byte
	Mibc             RegisterMibcType
	_                [28]byte
	Rcr              RegisterRcrType
	_                [60]byte
	Tcr              RegisterTcrType
	_                [28]byte
	Palr             RegisterPalrType
	Paur             RegisterPaurType
	Opd              RegisterOpdType
	Txic             RegisterTxicType
	_                [12]byte
	Rxic             RegisterRxicType
	_                [20]byte
	Iaur             RegisterIaurType
	Ialr             RegisterIalrType
	Gaur             RegisterGaurType
	Galr             RegisterGalrType
	_                [28]byte
	Tfwr             RegisterTfwrType
	_                [56]byte
	Rdsr             RegisterRdsrType
	Tdsr             RegisterTdsrType
	Mrbr             RegisterMrbrType
	_                [4]byte
	Rsfl             RegisterRsflType
	Rsem             RegisterRsemType
	Raem             RegisterRaemType
	Rafl             RegisterRaflType
	Tsem             RegisterTsemType
	Taem             RegisterTaemType
	Tafl             RegisterTaflType
	Tipg             RegisterTipgType
	Ftrl             RegisterFtrlType
	_                [12]byte
	Tacc             RegisterTaccType
	Racc             RegisterRaccType
	_                [56]byte
	Rmontdrop        RegisterRmontdropType
	Rmontpackets     RegisterRmontpacketsType
	Rmontbcpkt       RegisterRmontbcpktType
	Rmontmcpkt       RegisterRmontmcpktType
	Rmontcrcalign    RegisterRmontcrcalignType
	Rmontundersize   RegisterRmontundersizeType
	Rmontoversize    RegisterRmontoversizeType
	Rmontfrag        RegisterRmontfragType
	Rmontjab         RegisterRmontjabType
	Rmontcol         RegisterRmontcolType
	Rmontp64         RegisterRmontp64Type
	Rmontp65to127    RegisterRmontp65to127Type
	Rmontp128to255   RegisterRmontp128to255Type
	Rmontp256to511   RegisterRmontp256to511Type
	Rmontp512to1023  RegisterRmontp512to1023Type
	Rmontp1024to2047 RegisterRmontp1024to2047Type
	Rmontpgte2048    RegisterRmontpgte2048Type
	Rmontoctets      RegisterRmontoctetsType
	Ieeetdrop        RegisterIeeetdropType
	Ieeetframeok     RegisterIeeetframeokType
	Ieeet1col        RegisterIeeet1colType
	Ieeetmcol        RegisterIeeetmcolType
	Ieeetdef         RegisterIeeetdefType
	Ieeetlcol        RegisterIeeetlcolType
	Ieeetexcol       RegisterIeeetexcolType
	Ieeetmacerr      RegisterIeeetmacerrType
	Ieeetcserr       RegisterIeeetcserrType
	Ieeetsqe         RegisterIeeetsqeType
	Ieeetfdxfc       RegisterIeeetfdxfcType
	Ieeetoctetsok    RegisterIeeetoctetsokType
	_                [12]byte
	Rmonrpackets     RegisterRmonrpacketsType
	Rmonrbcpkt       RegisterRmonrbcpktType
	Rmonrmcpkt       RegisterRmonrmcpktType
	Rmonrcrcalign    RegisterRmonrcrcalignType
	Rmonrundersize   RegisterRmonrundersizeType
	Rmonroversize    RegisterRmonroversizeType
	Rmonrfrag        RegisterRmonrfragType
	Rmonrjab         RegisterRmonrjabType
	Rmonrresvd0      RegisterRmonrresvd0Type
	Rmonrp64         RegisterRmonrp64Type
	Rmonrp65to127    RegisterRmonrp65to127Type
	Rmonrp128to255   RegisterRmonrp128to255Type
	Rmonrp256to511   RegisterRmonrp256to511Type
	Rmonrp512to1023  RegisterRmonrp512to1023Type
	Rmonrp1024to2047 RegisterRmonrp1024to2047Type
	Rmonrpgte2048    RegisterRmonrpgte2048Type
	Rmonroctets      RegisterRmonroctetsType
	Ieeerdrop        RegisterIeeerdropType
	Ieeerframeok     RegisterIeeerframeokType
	Ieeercrc         RegisterIeeercrcType
	Ieeeralign       RegisterIeeeralignType
	Ieeermacerr      RegisterIeeermacerrType
	Ieeerfdxfc       RegisterIeeerfdxfcType
	Ieeeroctetsok    RegisterIeeeroctetsokType
	_                [284]byte
	Atcr             RegisterAtcrType
	Atvr             RegisterAtvrType
	Atoff            RegisterAtoffType
	Atper            RegisterAtperType
	Atcor            RegisterAtcorType
	Atinc            RegisterAtincType
	Atstmp           RegisterAtstmpType
	_                [488]byte
	Tgsr             RegisterTgsrType
	Tcsr0            RegisterTcsr0Type
	Tccr0            RegisterTccr0Type
	Tcsr1            RegisterTcsr1Type
	Tccr1            RegisterTccr1Type
	Tcsr2            RegisterTcsr2Type
	Tccr2            RegisterTccr2Type
	Tcsr3            RegisterTcsr3Type
	Tccr3            RegisterTccr3Type
}

// RegisterEirType Interrupt Event Register
type RegisterEirType uint32

func (r *RegisterEirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterEirType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterEirType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterEirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEirFieldTstimerShift = 15
	RegisterEirFieldTstimerMask  = 0x8000
)

// GetTstimer Timestamp Timer
func (r *RegisterEirType) GetTstimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldTstimerMask) != 0
}

// ClearTstimer Timestamp Timer
//
// ClearTstimer clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearTstimer() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldTstimerMask)
}

const (
	RegisterEirFieldTsavailShift = 16
	RegisterEirFieldTsavailMask  = 0x10000
)

// GetTsavail Transmit Timestamp Available
func (r *RegisterEirType) GetTsavail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldTsavailMask) != 0
}

// ClearTsavail Transmit Timestamp Available
//
// ClearTsavail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearTsavail() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldTsavailMask)
}

const (
	RegisterEirFieldWakeupShift = 17
	RegisterEirFieldWakeupMask  = 0x20000
)

// GetWakeup Node Wakeup Request Indication
func (r *RegisterEirType) GetWakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldWakeupMask) != 0
}

// ClearWakeup Node Wakeup Request Indication
//
// ClearWakeup clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearWakeup() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldWakeupMask)
}

const (
	RegisterEirFieldPlrShift = 18
	RegisterEirFieldPlrMask  = 0x40000
)

// GetPlr Payload Receive Error
func (r *RegisterEirType) GetPlr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldPlrMask) != 0
}

// ClearPlr Payload Receive Error
//
// ClearPlr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearPlr() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldPlrMask)
}

const (
	RegisterEirFieldUnShift = 19
	RegisterEirFieldUnMask  = 0x80000
)

// GetUn Transmit FIFO Underrun
func (r *RegisterEirType) GetUn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldUnMask) != 0
}

// ClearUn Transmit FIFO Underrun
//
// ClearUn clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearUn() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldUnMask)
}

const (
	RegisterEirFieldRlShift = 20
	RegisterEirFieldRlMask  = 0x100000
)

// GetRl Collision Retry Limit
func (r *RegisterEirType) GetRl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldRlMask) != 0
}

// ClearRl Collision Retry Limit
//
// ClearRl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearRl() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldRlMask)
}

const (
	RegisterEirFieldLcShift = 21
	RegisterEirFieldLcMask  = 0x200000
)

// GetLc Late Collision
func (r *RegisterEirType) GetLc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldLcMask) != 0
}

// ClearLc Late Collision
//
// ClearLc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearLc() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldLcMask)
}

const (
	RegisterEirFieldEberrShift = 22
	RegisterEirFieldEberrMask  = 0x400000
)

// GetEberr Ethernet Bus Error
func (r *RegisterEirType) GetEberr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldEberrMask) != 0
}

// ClearEberr Ethernet Bus Error
//
// ClearEberr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearEberr() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldEberrMask)
}

const (
	RegisterEirFieldMiiShift = 23
	RegisterEirFieldMiiMask  = 0x800000
)

// GetMii MII Interrupt.
func (r *RegisterEirType) GetMii() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldMiiMask) != 0
}

// ClearMii MII Interrupt.
//
// ClearMii clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearMii() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldMiiMask)
}

const (
	RegisterEirFieldRxbShift = 24
	RegisterEirFieldRxbMask  = 0x1000000
)

// GetRxb Receive Buffer Interrupt
func (r *RegisterEirType) GetRxb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldRxbMask) != 0
}

// ClearRxb Receive Buffer Interrupt
//
// ClearRxb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearRxb() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldRxbMask)
}

const (
	RegisterEirFieldRxfShift = 25
	RegisterEirFieldRxfMask  = 0x2000000
)

// GetRxf Receive Frame Interrupt
func (r *RegisterEirType) GetRxf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldRxfMask) != 0
}

// ClearRxf Receive Frame Interrupt
//
// ClearRxf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearRxf() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldRxfMask)
}

const (
	RegisterEirFieldTxbShift = 26
	RegisterEirFieldTxbMask  = 0x4000000
)

// GetTxb Transmit Buffer Interrupt
func (r *RegisterEirType) GetTxb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldTxbMask) != 0
}

// ClearTxb Transmit Buffer Interrupt
//
// ClearTxb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearTxb() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldTxbMask)
}

const (
	RegisterEirFieldTxfShift = 27
	RegisterEirFieldTxfMask  = 0x8000000
)

// GetTxf Transmit Frame Interrupt
func (r *RegisterEirType) GetTxf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldTxfMask) != 0
}

// ClearTxf Transmit Frame Interrupt
//
// ClearTxf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearTxf() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldTxfMask)
}

const (
	RegisterEirFieldGraShift = 28
	RegisterEirFieldGraMask  = 0x10000000
)

// GetGra Graceful Stop Complete
func (r *RegisterEirType) GetGra() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldGraMask) != 0
}

// ClearGra Graceful Stop Complete
//
// ClearGra clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearGra() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldGraMask)
}

const (
	RegisterEirFieldBabtShift = 29
	RegisterEirFieldBabtMask  = 0x20000000
)

// GetBabt Babbling Transmit Error
func (r *RegisterEirType) GetBabt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldBabtMask) != 0
}

// ClearBabt Babbling Transmit Error
//
// ClearBabt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearBabt() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldBabtMask)
}

const (
	RegisterEirFieldBabrShift = 30
	RegisterEirFieldBabrMask  = 0x40000000
)

// GetBabr Babbling Receive Error
func (r *RegisterEirType) GetBabr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEirFieldBabrMask) != 0
}

// ClearBabr Babbling Receive Error
//
// ClearBabr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterEirType) ClearBabr() {
	volatile.StoreUint32((*uint32)(r), RegisterEirFieldBabrMask)
}

// RegisterEimrType Interrupt Mask Register
type RegisterEimrType uint32

func (r *RegisterEimrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEimrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEimrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEimrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEimrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEimrFieldTstimerShift = 15
	RegisterEimrFieldTstimerMask  = 0x8000
)

// GetTstimer TS_TIMER Interrupt Mask
func (r *RegisterEimrType) GetTstimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldTstimerMask) != 0
}

// SetTstimer TS_TIMER Interrupt Mask
func (r *RegisterEimrType) SetTstimer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldTstimerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldTstimerMask)
	}
}

const (
	RegisterEimrFieldTsavailShift = 16
	RegisterEimrFieldTsavailMask  = 0x10000
)

// GetTsavail TS_AVAIL Interrupt Mask
func (r *RegisterEimrType) GetTsavail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldTsavailMask) != 0
}

// SetTsavail TS_AVAIL Interrupt Mask
func (r *RegisterEimrType) SetTsavail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldTsavailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldTsavailMask)
	}
}

const (
	RegisterEimrFieldWakeupShift = 17
	RegisterEimrFieldWakeupMask  = 0x20000
)

// GetWakeup WAKEUP Interrupt Mask
func (r *RegisterEimrType) GetWakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldWakeupMask) != 0
}

// SetWakeup WAKEUP Interrupt Mask
func (r *RegisterEimrType) SetWakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldWakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldWakeupMask)
	}
}

const (
	RegisterEimrFieldPlrShift = 18
	RegisterEimrFieldPlrMask  = 0x40000
)

// GetPlr PLR Interrupt Mask
func (r *RegisterEimrType) GetPlr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldPlrMask) != 0
}

// SetPlr PLR Interrupt Mask
func (r *RegisterEimrType) SetPlr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldPlrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldPlrMask)
	}
}

const (
	RegisterEimrFieldUnShift = 19
	RegisterEimrFieldUnMask  = 0x80000
)

// GetUn UN Interrupt Mask
func (r *RegisterEimrType) GetUn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldUnMask) != 0
}

// SetUn UN Interrupt Mask
func (r *RegisterEimrType) SetUn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldUnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldUnMask)
	}
}

const (
	RegisterEimrFieldRlShift = 20
	RegisterEimrFieldRlMask  = 0x100000
)

// GetRl RL Interrupt Mask
func (r *RegisterEimrType) GetRl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldRlMask) != 0
}

// SetRl RL Interrupt Mask
func (r *RegisterEimrType) SetRl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldRlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldRlMask)
	}
}

const (
	RegisterEimrFieldLcShift = 21
	RegisterEimrFieldLcMask  = 0x200000
)

// GetLc LC Interrupt Mask
func (r *RegisterEimrType) GetLc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldLcMask) != 0
}

// SetLc LC Interrupt Mask
func (r *RegisterEimrType) SetLc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldLcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldLcMask)
	}
}

const (
	RegisterEimrFieldEberrShift = 22
	RegisterEimrFieldEberrMask  = 0x400000
)

// GetEberr EBERR Interrupt Mask
func (r *RegisterEimrType) GetEberr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldEberrMask) != 0
}

// SetEberr EBERR Interrupt Mask
func (r *RegisterEimrType) SetEberr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldEberrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldEberrMask)
	}
}

const (
	RegisterEimrFieldMiiShift = 23
	RegisterEimrFieldMiiMask  = 0x800000
)

// GetMii MII Interrupt Mask
func (r *RegisterEimrType) GetMii() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldMiiMask) != 0
}

// SetMii MII Interrupt Mask
func (r *RegisterEimrType) SetMii(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldMiiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldMiiMask)
	}
}

const (
	RegisterEimrFieldRxbShift = 24
	RegisterEimrFieldRxbMask  = 0x1000000
)

// GetRxb RXB Interrupt Mask
func (r *RegisterEimrType) GetRxb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldRxbMask) != 0
}

// SetRxb RXB Interrupt Mask
func (r *RegisterEimrType) SetRxb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldRxbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldRxbMask)
	}
}

const (
	RegisterEimrFieldRxfShift = 25
	RegisterEimrFieldRxfMask  = 0x2000000
)

// GetRxf RXF Interrupt Mask
func (r *RegisterEimrType) GetRxf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldRxfMask) != 0
}

// SetRxf RXF Interrupt Mask
func (r *RegisterEimrType) SetRxf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldRxfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldRxfMask)
	}
}

type RegisterEimrFieldTxbEnumType bool

const (
	// RegisterEimrFieldTxbEnumTxb_0 The corresponding interrupt source is masked.
	RegisterEimrFieldTxbEnumTxb_0 RegisterEimrFieldTxbEnumType = false

	// RegisterEimrFieldTxbEnumTxb_1 The corresponding interrupt source is not masked.
	RegisterEimrFieldTxbEnumTxb_1 RegisterEimrFieldTxbEnumType = true

	RegisterEimrFieldTxbShift = 26
	RegisterEimrFieldTxbMask  = 0x4000000
)

// GetTxb TXB Interrupt Mask
func (r *RegisterEimrType) GetTxb() RegisterEimrFieldTxbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldTxbMask) != 0
}

// SetTxb TXB Interrupt Mask
func (r *RegisterEimrType) SetTxb(value RegisterEimrFieldTxbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldTxbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldTxbMask)
	}
}

type RegisterEimrFieldTxfEnumType bool

const (
	// RegisterEimrFieldTxfEnumTxf_0 The corresponding interrupt source is masked.
	RegisterEimrFieldTxfEnumTxf_0 RegisterEimrFieldTxfEnumType = false

	// RegisterEimrFieldTxfEnumTxf_1 The corresponding interrupt source is not masked.
	RegisterEimrFieldTxfEnumTxf_1 RegisterEimrFieldTxfEnumType = true

	RegisterEimrFieldTxfShift = 27
	RegisterEimrFieldTxfMask  = 0x8000000
)

// GetTxf TXF Interrupt Mask
func (r *RegisterEimrType) GetTxf() RegisterEimrFieldTxfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldTxfMask) != 0
}

// SetTxf TXF Interrupt Mask
func (r *RegisterEimrType) SetTxf(value RegisterEimrFieldTxfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldTxfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldTxfMask)
	}
}

type RegisterEimrFieldGraEnumType bool

const (
	// RegisterEimrFieldGraEnumGra_0 The corresponding interrupt source is masked.
	RegisterEimrFieldGraEnumGra_0 RegisterEimrFieldGraEnumType = false

	// RegisterEimrFieldGraEnumGra_1 The corresponding interrupt source is not masked.
	RegisterEimrFieldGraEnumGra_1 RegisterEimrFieldGraEnumType = true

	RegisterEimrFieldGraShift = 28
	RegisterEimrFieldGraMask  = 0x10000000
)

// GetGra GRA Interrupt Mask
func (r *RegisterEimrType) GetGra() RegisterEimrFieldGraEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldGraMask) != 0
}

// SetGra GRA Interrupt Mask
func (r *RegisterEimrType) SetGra(value RegisterEimrFieldGraEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldGraMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldGraMask)
	}
}

type RegisterEimrFieldBabtEnumType bool

const (
	// RegisterEimrFieldBabtEnumBabt_0 The corresponding interrupt source is masked.
	RegisterEimrFieldBabtEnumBabt_0 RegisterEimrFieldBabtEnumType = false

	// RegisterEimrFieldBabtEnumBabt_1 The corresponding interrupt source is not masked.
	RegisterEimrFieldBabtEnumBabt_1 RegisterEimrFieldBabtEnumType = true

	RegisterEimrFieldBabtShift = 29
	RegisterEimrFieldBabtMask  = 0x20000000
)

// GetBabt BABT Interrupt Mask
func (r *RegisterEimrType) GetBabt() RegisterEimrFieldBabtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldBabtMask) != 0
}

// SetBabt BABT Interrupt Mask
func (r *RegisterEimrType) SetBabt(value RegisterEimrFieldBabtEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldBabtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldBabtMask)
	}
}

type RegisterEimrFieldBabrEnumType bool

const (
	// RegisterEimrFieldBabrEnumBabr_0 The corresponding interrupt source is masked.
	RegisterEimrFieldBabrEnumBabr_0 RegisterEimrFieldBabrEnumType = false

	// RegisterEimrFieldBabrEnumBabr_1 The corresponding interrupt source is not masked.
	RegisterEimrFieldBabrEnumBabr_1 RegisterEimrFieldBabrEnumType = true

	RegisterEimrFieldBabrShift = 30
	RegisterEimrFieldBabrMask  = 0x40000000
)

// GetBabr BABR Interrupt Mask
func (r *RegisterEimrType) GetBabr() RegisterEimrFieldBabrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEimrFieldBabrMask) != 0
}

// SetBabr BABR Interrupt Mask
func (r *RegisterEimrType) SetBabr(value RegisterEimrFieldBabrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEimrFieldBabrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEimrFieldBabrMask)
	}
}

// RegisterRdarType Receive Descriptor Active Register
type RegisterRdarType uint32

func (r *RegisterRdarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdarFieldRdarShift = 24
	RegisterRdarFieldRdarMask  = 0x1000000
)

// GetRdar Receive Descriptor Active
func (r *RegisterRdarType) GetRdar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdarFieldRdarMask) != 0
}

// SetRdar Receive Descriptor Active
func (r *RegisterRdarType) SetRdar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRdarFieldRdarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRdarFieldRdarMask)
	}
}

// RegisterTdarType Transmit Descriptor Active Register
type RegisterTdarType uint32

func (r *RegisterTdarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTdarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTdarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTdarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTdarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTdarFieldTdarShift = 24
	RegisterTdarFieldTdarMask  = 0x1000000
)

// GetTdar Transmit Descriptor Active
func (r *RegisterTdarType) GetTdar() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTdarFieldTdarMask) != 0
}

// SetTdar Transmit Descriptor Active
func (r *RegisterTdarType) SetTdar(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTdarFieldTdarMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTdarFieldTdarMask)
	}
}

// RegisterEcrType Ethernet Control Register
type RegisterEcrType uint32

func (r *RegisterEcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEcrFieldResetShift = 0
	RegisterEcrFieldResetMask  = 0x1
)

// GetReset Ethernet MAC Reset
func (r *RegisterEcrType) GetReset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldResetMask) != 0
}

// SetReset Ethernet MAC Reset
func (r *RegisterEcrType) SetReset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldResetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldResetMask)
	}
}

type RegisterEcrFieldEtherenEnumType bool

const (
	// RegisterEcrFieldEtherenEnumEtheren_0 Reception immediately stops and transmission stops after a bad CRC is appended to any currently transmitted frame.
	RegisterEcrFieldEtherenEnumEtheren_0 RegisterEcrFieldEtherenEnumType = false

	// RegisterEcrFieldEtherenEnumEtheren_1 MAC is enabled, and reception and transmission are possible.
	RegisterEcrFieldEtherenEnumEtheren_1 RegisterEcrFieldEtherenEnumType = true

	RegisterEcrFieldEtherenShift = 1
	RegisterEcrFieldEtherenMask  = 0x2
)

// GetEtheren Ethernet Enable
func (r *RegisterEcrType) GetEtheren() RegisterEcrFieldEtherenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldEtherenMask) != 0
}

// SetEtheren Ethernet Enable
func (r *RegisterEcrType) SetEtheren(value RegisterEcrFieldEtherenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldEtherenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldEtherenMask)
	}
}

type RegisterEcrFieldMagicenEnumType bool

const (
	// RegisterEcrFieldMagicenEnumMagicen_0 Magic detection logic disabled.
	RegisterEcrFieldMagicenEnumMagicen_0 RegisterEcrFieldMagicenEnumType = false

	// RegisterEcrFieldMagicenEnumMagicen_1 The MAC core detects magic packets and asserts EIR[WAKEUP] when a frame is detected.
	RegisterEcrFieldMagicenEnumMagicen_1 RegisterEcrFieldMagicenEnumType = true

	RegisterEcrFieldMagicenShift = 2
	RegisterEcrFieldMagicenMask  = 0x4
)

// GetMagicen Magic Packet Detection Enable
func (r *RegisterEcrType) GetMagicen() RegisterEcrFieldMagicenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldMagicenMask) != 0
}

// SetMagicen Magic Packet Detection Enable
func (r *RegisterEcrType) SetMagicen(value RegisterEcrFieldMagicenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldMagicenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldMagicenMask)
	}
}

type RegisterEcrFieldSleepEnumType bool

const (
	// RegisterEcrFieldSleepEnumSleep_0 Normal operating mode.
	RegisterEcrFieldSleepEnumSleep_0 RegisterEcrFieldSleepEnumType = false

	// RegisterEcrFieldSleepEnumSleep_1 Sleep mode.
	RegisterEcrFieldSleepEnumSleep_1 RegisterEcrFieldSleepEnumType = true

	RegisterEcrFieldSleepShift = 3
	RegisterEcrFieldSleepMask  = 0x8
)

// GetSleep Sleep Mode Enable
func (r *RegisterEcrType) GetSleep() RegisterEcrFieldSleepEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldSleepMask) != 0
}

// SetSleep Sleep Mode Enable
func (r *RegisterEcrType) SetSleep(value RegisterEcrFieldSleepEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldSleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldSleepMask)
	}
}

type RegisterEcrFieldEn1588EnumType bool

const (
	// RegisterEcrFieldEn1588EnumEn1588_0 Legacy FEC buffer descriptors and functions enabled.
	RegisterEcrFieldEn1588EnumEn1588_0 RegisterEcrFieldEn1588EnumType = false

	// RegisterEcrFieldEn1588EnumEn1588_1 Enhanced frame time-stamping functions enabled.
	RegisterEcrFieldEn1588EnumEn1588_1 RegisterEcrFieldEn1588EnumType = true

	RegisterEcrFieldEn1588Shift = 4
	RegisterEcrFieldEn1588Mask  = 0x10
)

// GetEn1588 EN1588 Enable
func (r *RegisterEcrType) GetEn1588() RegisterEcrFieldEn1588EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldEn1588Mask) != 0
}

// SetEn1588 EN1588 Enable
func (r *RegisterEcrType) SetEn1588(value RegisterEcrFieldEn1588EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldEn1588Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldEn1588Mask)
	}
}

type RegisterEcrFieldDbgenEnumType bool

const (
	// RegisterEcrFieldDbgenEnumDbgen_0 MAC continues operation in debug mode.
	RegisterEcrFieldDbgenEnumDbgen_0 RegisterEcrFieldDbgenEnumType = false

	// RegisterEcrFieldDbgenEnumDbgen_1 MAC enters hardware freeze mode when the processor is in debug mode.
	RegisterEcrFieldDbgenEnumDbgen_1 RegisterEcrFieldDbgenEnumType = true

	RegisterEcrFieldDbgenShift = 6
	RegisterEcrFieldDbgenMask  = 0x40
)

// GetDbgen Debug Enable
func (r *RegisterEcrType) GetDbgen() RegisterEcrFieldDbgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterEcrType) SetDbgen(value RegisterEcrFieldDbgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldDbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldDbgenMask)
	}
}

type RegisterEcrFieldDbswpEnumType bool

const (
	// RegisterEcrFieldDbswpEnumDbswp_0 The buffer descriptor bytes are not swapped to support big-endian devices.
	RegisterEcrFieldDbswpEnumDbswp_0 RegisterEcrFieldDbswpEnumType = false

	// RegisterEcrFieldDbswpEnumDbswp_1 The buffer descriptor bytes are swapped to support little-endian devices.
	RegisterEcrFieldDbswpEnumDbswp_1 RegisterEcrFieldDbswpEnumType = true

	RegisterEcrFieldDbswpShift = 8
	RegisterEcrFieldDbswpMask  = 0x100
)

// GetDbswp Descriptor Byte Swapping Enable
func (r *RegisterEcrType) GetDbswp() RegisterEcrFieldDbswpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEcrFieldDbswpMask) != 0
}

// SetDbswp Descriptor Byte Swapping Enable
func (r *RegisterEcrType) SetDbswp(value RegisterEcrFieldDbswpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEcrFieldDbswpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEcrFieldDbswpMask)
	}
}

// RegisterMmfrType MII Management Frame Register
type RegisterMmfrType uint32

func (r *RegisterMmfrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmfrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmfrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmfrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmfrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMmfrFieldDataShift = 0
	RegisterMmfrFieldDataMask  = 0xffff
)

// GetData Management Frame Data
func (r *RegisterMmfrType) GetData() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldDataMask) >> RegisterMmfrFieldDataShift)
}

// SetData Management Frame Data
func (r *RegisterMmfrType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldDataMask)|(uint32(value)<<RegisterMmfrFieldDataShift))
}

const (
	RegisterMmfrFieldTaShift = 16
	RegisterMmfrFieldTaMask  = 0x30000
)

// GetTa Turn Around
func (r *RegisterMmfrType) GetTa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldTaMask) >> RegisterMmfrFieldTaShift)
}

// SetTa Turn Around
func (r *RegisterMmfrType) SetTa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldTaMask)|(uint32(value)<<RegisterMmfrFieldTaShift))
}

const (
	RegisterMmfrFieldRaShift = 18
	RegisterMmfrFieldRaMask  = 0x7c0000
)

// GetRa Register Address
func (r *RegisterMmfrType) GetRa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldRaMask) >> RegisterMmfrFieldRaShift)
}

// SetRa Register Address
func (r *RegisterMmfrType) SetRa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldRaMask)|(uint32(value)<<RegisterMmfrFieldRaShift))
}

const (
	RegisterMmfrFieldPaShift = 23
	RegisterMmfrFieldPaMask  = 0xf800000
)

// GetPa PHY Address
func (r *RegisterMmfrType) GetPa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldPaMask) >> RegisterMmfrFieldPaShift)
}

// SetPa PHY Address
func (r *RegisterMmfrType) SetPa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldPaMask)|(uint32(value)<<RegisterMmfrFieldPaShift))
}

const (
	RegisterMmfrFieldOpShift = 28
	RegisterMmfrFieldOpMask  = 0x30000000
)

// GetOp Operation Code
func (r *RegisterMmfrType) GetOp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldOpMask) >> RegisterMmfrFieldOpShift)
}

// SetOp Operation Code
func (r *RegisterMmfrType) SetOp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldOpMask)|(uint32(value)<<RegisterMmfrFieldOpShift))
}

const (
	RegisterMmfrFieldStShift = 30
	RegisterMmfrFieldStMask  = 0xc0000000
)

// GetSt Start Of Frame Delimiter
func (r *RegisterMmfrType) GetSt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMmfrFieldStMask) >> RegisterMmfrFieldStShift)
}

// SetSt Start Of Frame Delimiter
func (r *RegisterMmfrType) SetSt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfrFieldStMask)|(uint32(value)<<RegisterMmfrFieldStShift))
}

// RegisterMscrType MII Speed Control Register
type RegisterMscrType uint32

func (r *RegisterMscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMscrFieldMiispeedShift = 1
	RegisterMscrFieldMiispeedMask  = 0x7e
)

// GetMiispeed MII Speed
func (r *RegisterMscrType) GetMiispeed() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMscrFieldMiispeedMask) >> RegisterMscrFieldMiispeedShift)
}

// SetMiispeed MII Speed
func (r *RegisterMscrType) SetMiispeed(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMscrFieldMiispeedMask)|(uint32(value)<<RegisterMscrFieldMiispeedShift))
}

type RegisterMscrFieldDis_preEnumType bool

const (
	// RegisterMscrFieldDispreEnumDis_pre_0 Preamble enabled.
	RegisterMscrFieldDispreEnumDis_pre_0 RegisterMscrFieldDis_preEnumType = false

	// RegisterMscrFieldDispreEnumDis_pre_1 Preamble (32 ones) is not prepended to the MII management frame.
	RegisterMscrFieldDispreEnumDis_pre_1 RegisterMscrFieldDis_preEnumType = true

	RegisterMscrFieldDispreShift = 7
	RegisterMscrFieldDispreMask  = 0x80
)

// GetDispre Disable Preamble
func (r *RegisterMscrType) GetDispre() RegisterMscrFieldDis_preEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMscrFieldDispreMask) != 0
}

// SetDispre Disable Preamble
func (r *RegisterMscrType) SetDispre(value RegisterMscrFieldDis_preEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMscrFieldDispreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMscrFieldDispreMask)
	}
}

type RegisterMscrFieldHoldtimeEnumType uint8

const (
	// RegisterMscrFieldHoldtimeEnumHoldtime_0 1 internal module clock cycle
	RegisterMscrFieldHoldtimeEnumHoldtime_0 RegisterMscrFieldHoldtimeEnumType = 0x0

	// RegisterMscrFieldHoldtimeEnumHoldtime_1 2 internal module clock cycles
	RegisterMscrFieldHoldtimeEnumHoldtime_1 RegisterMscrFieldHoldtimeEnumType = 0x1

	// RegisterMscrFieldHoldtimeEnumHoldtime_2 3 internal module clock cycles
	RegisterMscrFieldHoldtimeEnumHoldtime_2 RegisterMscrFieldHoldtimeEnumType = 0x2

	// RegisterMscrFieldHoldtimeEnumHoldtime_7 8 internal module clock cycles
	RegisterMscrFieldHoldtimeEnumHoldtime_7 RegisterMscrFieldHoldtimeEnumType = 0x7

	RegisterMscrFieldHoldtimeShift = 8
	RegisterMscrFieldHoldtimeMask  = 0x700
)

// GetHoldtime Hold time On MDIO Output
func (r *RegisterMscrType) GetHoldtime() RegisterMscrFieldHoldtimeEnumType {
	return RegisterMscrFieldHoldtimeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMscrFieldHoldtimeMask) >> RegisterMscrFieldHoldtimeShift)
}

// SetHoldtime Hold time On MDIO Output
func (r *RegisterMscrType) SetHoldtime(value RegisterMscrFieldHoldtimeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMscrFieldHoldtimeMask)|(uint32(value)<<RegisterMscrFieldHoldtimeShift))
}

// RegisterMibcType MIB Control Register
type RegisterMibcType uint32

func (r *RegisterMibcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMibcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMibcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMibcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMibcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMibcFieldMib_clearEnumType bool

const (
	// RegisterMibcFieldMibclearEnumMib_clear_0 See note above.
	RegisterMibcFieldMibclearEnumMib_clear_0 RegisterMibcFieldMib_clearEnumType = false

	// RegisterMibcFieldMibclearEnumMib_clear_1 All statistics counters are reset to 0.
	RegisterMibcFieldMibclearEnumMib_clear_1 RegisterMibcFieldMib_clearEnumType = true

	RegisterMibcFieldMibclearShift = 29
	RegisterMibcFieldMibclearMask  = 0x20000000
)

// GetMibclear MIB Clear
func (r *RegisterMibcType) GetMibclear() RegisterMibcFieldMib_clearEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMibcFieldMibclearMask) != 0
}

// SetMibclear MIB Clear
func (r *RegisterMibcType) SetMibclear(value RegisterMibcFieldMib_clearEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMibcFieldMibclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMibcFieldMibclearMask)
	}
}

type RegisterMibcFieldMib_idleEnumType bool

const (
	// RegisterMibcFieldMibidleEnumMib_idle_0 The MIB block is updating MIB counters.
	RegisterMibcFieldMibidleEnumMib_idle_0 RegisterMibcFieldMib_idleEnumType = false

	// RegisterMibcFieldMibidleEnumMib_idle_1 The MIB block is not currently updating any MIB counters.
	RegisterMibcFieldMibidleEnumMib_idle_1 RegisterMibcFieldMib_idleEnumType = true

	RegisterMibcFieldMibidleShift = 30
	RegisterMibcFieldMibidleMask  = 0x40000000
)

// GetMibidle MIB Idle
func (r *RegisterMibcType) GetMibidle() RegisterMibcFieldMib_idleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMibcFieldMibidleMask) != 0
}

type RegisterMibcFieldMib_disEnumType bool

const (
	// RegisterMibcFieldMibdisEnumMib_dis_0 MIB logic is enabled.
	RegisterMibcFieldMibdisEnumMib_dis_0 RegisterMibcFieldMib_disEnumType = false

	// RegisterMibcFieldMibdisEnumMib_dis_1 MIB logic is disabled. The MIB logic halts and does not update any MIB counters.
	RegisterMibcFieldMibdisEnumMib_dis_1 RegisterMibcFieldMib_disEnumType = true

	RegisterMibcFieldMibdisShift = 31
	RegisterMibcFieldMibdisMask  = 0x80000000
)

// GetMibdis Disable MIB Logic
func (r *RegisterMibcType) GetMibdis() RegisterMibcFieldMib_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMibcFieldMibdisMask) != 0
}

// SetMibdis Disable MIB Logic
func (r *RegisterMibcType) SetMibdis(value RegisterMibcFieldMib_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMibcFieldMibdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMibcFieldMibdisMask)
	}
}

// RegisterRcrType Receive Control Register
type RegisterRcrType uint32

func (r *RegisterRcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRcrFieldLoopEnumType bool

const (
	// RegisterRcrFieldLoopEnumLoop_0 Loopback disabled.
	RegisterRcrFieldLoopEnumLoop_0 RegisterRcrFieldLoopEnumType = false

	// RegisterRcrFieldLoopEnumLoop_1 Transmitted frames are looped back internal to the device and transmit MII output signals are not asserted. DRT must be cleared.
	RegisterRcrFieldLoopEnumLoop_1 RegisterRcrFieldLoopEnumType = true

	RegisterRcrFieldLoopShift = 0
	RegisterRcrFieldLoopMask  = 0x1
)

// GetLoop Internal Loopback
func (r *RegisterRcrType) GetLoop() RegisterRcrFieldLoopEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldLoopMask) != 0
}

// SetLoop Internal Loopback
func (r *RegisterRcrType) SetLoop(value RegisterRcrFieldLoopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldLoopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldLoopMask)
	}
}

type RegisterRcrFieldDrtEnumType bool

const (
	// RegisterRcrFieldDrtEnumDrt_0 Receive path operates independently of transmit (i.e., full-duplex mode). Can also be used to monitor transmit activity in half-duplex mode.
	RegisterRcrFieldDrtEnumDrt_0 RegisterRcrFieldDrtEnumType = false

	// RegisterRcrFieldDrtEnumDrt_1 Disable reception of frames while transmitting. (Normally used for half-duplex mode.)
	RegisterRcrFieldDrtEnumDrt_1 RegisterRcrFieldDrtEnumType = true

	RegisterRcrFieldDrtShift = 1
	RegisterRcrFieldDrtMask  = 0x2
)

// GetDrt Disable Receive On Transmit
func (r *RegisterRcrType) GetDrt() RegisterRcrFieldDrtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldDrtMask) != 0
}

// SetDrt Disable Receive On Transmit
func (r *RegisterRcrType) SetDrt(value RegisterRcrFieldDrtEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldDrtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldDrtMask)
	}
}

type RegisterRcrFieldMii_modeEnumType bool

const (
	// RegisterRcrFieldMiimodeEnumMii_mode_1 MII or RMII mode, as indicated by the RMII_MODE field.
	RegisterRcrFieldMiimodeEnumMii_mode_1 RegisterRcrFieldMii_modeEnumType = true

	RegisterRcrFieldMiimodeShift = 2
	RegisterRcrFieldMiimodeMask  = 0x4
)

// GetMiimode Media Independent Interface Mode
func (r *RegisterRcrType) GetMiimode() RegisterRcrFieldMii_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldMiimodeMask) != 0
}

// SetMiimode Media Independent Interface Mode
func (r *RegisterRcrType) SetMiimode(value RegisterRcrFieldMii_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldMiimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldMiimodeMask)
	}
}

type RegisterRcrFieldPromEnumType bool

const (
	// RegisterRcrFieldPromEnumProm_0 Disabled.
	RegisterRcrFieldPromEnumProm_0 RegisterRcrFieldPromEnumType = false

	// RegisterRcrFieldPromEnumProm_1 Enabled.
	RegisterRcrFieldPromEnumProm_1 RegisterRcrFieldPromEnumType = true

	RegisterRcrFieldPromShift = 3
	RegisterRcrFieldPromMask  = 0x8
)

// GetProm Promiscuous Mode
func (r *RegisterRcrType) GetProm() RegisterRcrFieldPromEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldPromMask) != 0
}

// SetProm Promiscuous Mode
func (r *RegisterRcrType) SetProm(value RegisterRcrFieldPromEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldPromMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldPromMask)
	}
}

const (
	RegisterRcrFieldBcrejShift = 4
	RegisterRcrFieldBcrejMask  = 0x10
)

// GetBcrej Broadcast Frame Reject
func (r *RegisterRcrType) GetBcrej() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldBcrejMask) != 0
}

// SetBcrej Broadcast Frame Reject
func (r *RegisterRcrType) SetBcrej(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldBcrejMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldBcrejMask)
	}
}

const (
	RegisterRcrFieldFceShift = 5
	RegisterRcrFieldFceMask  = 0x20
)

// GetFce Flow Control Enable
func (r *RegisterRcrType) GetFce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldFceMask) != 0
}

// SetFce Flow Control Enable
func (r *RegisterRcrType) SetFce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldFceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldFceMask)
	}
}

type RegisterRcrFieldRmii_modeEnumType bool

const (
	// RegisterRcrFieldRmiimodeEnumRmii_mode_0 MAC configured for MII mode.
	RegisterRcrFieldRmiimodeEnumRmii_mode_0 RegisterRcrFieldRmii_modeEnumType = false

	// RegisterRcrFieldRmiimodeEnumRmii_mode_1 MAC configured for RMII operation.
	RegisterRcrFieldRmiimodeEnumRmii_mode_1 RegisterRcrFieldRmii_modeEnumType = true

	RegisterRcrFieldRmiimodeShift = 8
	RegisterRcrFieldRmiimodeMask  = 0x100
)

// GetRmiimode RMII Mode Enable
func (r *RegisterRcrType) GetRmiimode() RegisterRcrFieldRmii_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldRmiimodeMask) != 0
}

// SetRmiimode RMII Mode Enable
func (r *RegisterRcrType) SetRmiimode(value RegisterRcrFieldRmii_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldRmiimodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldRmiimodeMask)
	}
}

type RegisterRcrFieldRmii_10tEnumType bool

const (
	// RegisterRcrFieldRmii10tEnumRmii_10t_0 100-Mbit/s operation.
	RegisterRcrFieldRmii10tEnumRmii_10t_0 RegisterRcrFieldRmii_10tEnumType = false

	// RegisterRcrFieldRmii10tEnumRmii_10t_1 10-Mbit/s operation.
	RegisterRcrFieldRmii10tEnumRmii_10t_1 RegisterRcrFieldRmii_10tEnumType = true

	RegisterRcrFieldRmii10tShift = 9
	RegisterRcrFieldRmii10tMask  = 0x200
)

// GetRmii10t Enables 10-Mbit/s mode of the RMII .
func (r *RegisterRcrType) GetRmii10t() RegisterRcrFieldRmii_10tEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldRmii10tMask) != 0
}

// SetRmii10t Enables 10-Mbit/s mode of the RMII .
func (r *RegisterRcrType) SetRmii10t(value RegisterRcrFieldRmii_10tEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldRmii10tMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldRmii10tMask)
	}
}

type RegisterRcrFieldPadenEnumType bool

const (
	// RegisterRcrFieldPadenEnumPaden_0 No padding is removed on receive by the MAC.
	RegisterRcrFieldPadenEnumPaden_0 RegisterRcrFieldPadenEnumType = false

	// RegisterRcrFieldPadenEnumPaden_1 Padding is removed from received frames.
	RegisterRcrFieldPadenEnumPaden_1 RegisterRcrFieldPadenEnumType = true

	RegisterRcrFieldPadenShift = 12
	RegisterRcrFieldPadenMask  = 0x1000
)

// GetPaden Enable Frame Padding Remove On Receive
func (r *RegisterRcrType) GetPaden() RegisterRcrFieldPadenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldPadenMask) != 0
}

// SetPaden Enable Frame Padding Remove On Receive
func (r *RegisterRcrType) SetPaden(value RegisterRcrFieldPadenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldPadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldPadenMask)
	}
}

type RegisterRcrFieldPaufwdEnumType bool

const (
	// RegisterRcrFieldPaufwdEnumPaufwd_0 Pause frames are terminated and discarded in the MAC.
	RegisterRcrFieldPaufwdEnumPaufwd_0 RegisterRcrFieldPaufwdEnumType = false

	// RegisterRcrFieldPaufwdEnumPaufwd_1 Pause frames are forwarded to the user application.
	RegisterRcrFieldPaufwdEnumPaufwd_1 RegisterRcrFieldPaufwdEnumType = true

	RegisterRcrFieldPaufwdShift = 13
	RegisterRcrFieldPaufwdMask  = 0x2000
)

// GetPaufwd Terminate/Forward Pause Frames
func (r *RegisterRcrType) GetPaufwd() RegisterRcrFieldPaufwdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldPaufwdMask) != 0
}

// SetPaufwd Terminate/Forward Pause Frames
func (r *RegisterRcrType) SetPaufwd(value RegisterRcrFieldPaufwdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldPaufwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldPaufwdMask)
	}
}

type RegisterRcrFieldCrcfwdEnumType bool

const (
	// RegisterRcrFieldCrcfwdEnumCrcfwd_0 The CRC field of received frames is transmitted to the user application.
	RegisterRcrFieldCrcfwdEnumCrcfwd_0 RegisterRcrFieldCrcfwdEnumType = false

	// RegisterRcrFieldCrcfwdEnumCrcfwd_1 The CRC field is stripped from the frame.
	RegisterRcrFieldCrcfwdEnumCrcfwd_1 RegisterRcrFieldCrcfwdEnumType = true

	RegisterRcrFieldCrcfwdShift = 14
	RegisterRcrFieldCrcfwdMask  = 0x4000
)

// GetCrcfwd Terminate/Forward Received CRC
func (r *RegisterRcrType) GetCrcfwd() RegisterRcrFieldCrcfwdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldCrcfwdMask) != 0
}

// SetCrcfwd Terminate/Forward Received CRC
func (r *RegisterRcrType) SetCrcfwd(value RegisterRcrFieldCrcfwdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldCrcfwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldCrcfwdMask)
	}
}

type RegisterRcrFieldCfenEnumType bool

const (
	// RegisterRcrFieldCfenEnumCfen_0 MAC control frames with any opcode other than 0x0001 (pause frame) are accepted and forwarded to the client interface.
	RegisterRcrFieldCfenEnumCfen_0 RegisterRcrFieldCfenEnumType = false

	// RegisterRcrFieldCfenEnumCfen_1 MAC control frames with any opcode other than 0x0001 (pause frame) are silently discarded.
	RegisterRcrFieldCfenEnumCfen_1 RegisterRcrFieldCfenEnumType = true

	RegisterRcrFieldCfenShift = 15
	RegisterRcrFieldCfenMask  = 0x8000
)

// GetCfen MAC Control Frame Enable
func (r *RegisterRcrType) GetCfen() RegisterRcrFieldCfenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldCfenMask) != 0
}

// SetCfen MAC Control Frame Enable
func (r *RegisterRcrType) SetCfen(value RegisterRcrFieldCfenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldCfenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldCfenMask)
	}
}

const (
	RegisterRcrFieldMaxflShift = 16
	RegisterRcrFieldMaxflMask  = 0x3fff0000
)

// GetMaxfl Maximum Frame Length
func (r *RegisterRcrType) GetMaxfl() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldMaxflMask) >> RegisterRcrFieldMaxflShift)
}

// SetMaxfl Maximum Frame Length
func (r *RegisterRcrType) SetMaxfl(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldMaxflMask)|(uint32(value)<<RegisterRcrFieldMaxflShift))
}

type RegisterRcrFieldNlcEnumType bool

const (
	// RegisterRcrFieldNlcEnumNlc_0 The payload length check is disabled.
	RegisterRcrFieldNlcEnumNlc_0 RegisterRcrFieldNlcEnumType = false

	// RegisterRcrFieldNlcEnumNlc_1 The core checks the frame's payload length with the frame length/type field. Errors are indicated in the EIR[PLR] field.
	RegisterRcrFieldNlcEnumNlc_1 RegisterRcrFieldNlcEnumType = true

	RegisterRcrFieldNlcShift = 30
	RegisterRcrFieldNlcMask  = 0x40000000
)

// GetNlc Payload Length Check Disable
func (r *RegisterRcrType) GetNlc() RegisterRcrFieldNlcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldNlcMask) != 0
}

// SetNlc Payload Length Check Disable
func (r *RegisterRcrType) SetNlc(value RegisterRcrFieldNlcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRcrFieldNlcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRcrFieldNlcMask)
	}
}

const (
	RegisterRcrFieldGrsShift = 31
	RegisterRcrFieldGrsMask  = 0x80000000
)

// GetGrs Graceful Receive Stopped
func (r *RegisterRcrType) GetGrs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRcrFieldGrsMask) != 0
}

// RegisterTcrType Transmit Control Register
type RegisterTcrType uint32

func (r *RegisterTcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTcrFieldGtsShift = 0
	RegisterTcrFieldGtsMask  = 0x1
)

// GetGts Graceful Transmit Stop
func (r *RegisterTcrType) GetGts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldGtsMask) != 0
}

// SetGts Graceful Transmit Stop
func (r *RegisterTcrType) SetGts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldGtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldGtsMask)
	}
}

const (
	RegisterTcrFieldFdenShift = 2
	RegisterTcrFieldFdenMask  = 0x4
)

// GetFden Full-Duplex Enable
func (r *RegisterTcrType) GetFden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldFdenMask) != 0
}

// SetFden Full-Duplex Enable
func (r *RegisterTcrType) SetFden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldFdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldFdenMask)
	}
}

type RegisterTcrFieldTfc_pauseEnumType bool

const (
	// RegisterTcrFieldTfcpauseEnumTfc_pause_0 No PAUSE frame transmitted.
	RegisterTcrFieldTfcpauseEnumTfc_pause_0 RegisterTcrFieldTfc_pauseEnumType = false

	// RegisterTcrFieldTfcpauseEnumTfc_pause_1 The MAC stops transmission of data frames after the current transmission is complete.
	RegisterTcrFieldTfcpauseEnumTfc_pause_1 RegisterTcrFieldTfc_pauseEnumType = true

	RegisterTcrFieldTfcpauseShift = 3
	RegisterTcrFieldTfcpauseMask  = 0x8
)

// GetTfcpause Transmit Frame Control Pause
func (r *RegisterTcrType) GetTfcpause() RegisterTcrFieldTfc_pauseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldTfcpauseMask) != 0
}

// SetTfcpause Transmit Frame Control Pause
func (r *RegisterTcrType) SetTfcpause(value RegisterTcrFieldTfc_pauseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldTfcpauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldTfcpauseMask)
	}
}

const (
	RegisterTcrFieldRfcpauseShift = 4
	RegisterTcrFieldRfcpauseMask  = 0x10
)

// GetRfcpause Receive Frame Control Pause
func (r *RegisterTcrType) GetRfcpause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldRfcpauseMask) != 0
}

type RegisterTcrFieldAddselEnumType uint8

const (
	// RegisterTcrFieldAddselEnumAddsel_0 Node MAC address programmed on PADDR1/2 registers.
	RegisterTcrFieldAddselEnumAddsel_0 RegisterTcrFieldAddselEnumType = 0x0

	RegisterTcrFieldAddselShift = 5
	RegisterTcrFieldAddselMask  = 0xe0
)

// GetAddsel Source MAC Address Select On Transmit
func (r *RegisterTcrType) GetAddsel() RegisterTcrFieldAddselEnumType {
	return RegisterTcrFieldAddselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldAddselMask) >> RegisterTcrFieldAddselShift)
}

// SetAddsel Source MAC Address Select On Transmit
func (r *RegisterTcrType) SetAddsel(value RegisterTcrFieldAddselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldAddselMask)|(uint32(value)<<RegisterTcrFieldAddselShift))
}

type RegisterTcrFieldAddinsEnumType bool

const (
	// RegisterTcrFieldAddinsEnumAddins_0 The source MAC address is not modified by the MAC.
	RegisterTcrFieldAddinsEnumAddins_0 RegisterTcrFieldAddinsEnumType = false

	// RegisterTcrFieldAddinsEnumAddins_1 The MAC overwrites the source MAC address with the programmed MAC address according to ADDSEL.
	RegisterTcrFieldAddinsEnumAddins_1 RegisterTcrFieldAddinsEnumType = true

	RegisterTcrFieldAddinsShift = 8
	RegisterTcrFieldAddinsMask  = 0x100
)

// GetAddins Set MAC Address On Transmit
func (r *RegisterTcrType) GetAddins() RegisterTcrFieldAddinsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldAddinsMask) != 0
}

// SetAddins Set MAC Address On Transmit
func (r *RegisterTcrType) SetAddins(value RegisterTcrFieldAddinsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldAddinsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldAddinsMask)
	}
}

type RegisterTcrFieldCrcfwdEnumType bool

const (
	// RegisterTcrFieldCrcfwdEnumCrcfwd_0 TxBD[TC] controls whether the frame has a CRC from the application.
	RegisterTcrFieldCrcfwdEnumCrcfwd_0 RegisterTcrFieldCrcfwdEnumType = false

	// RegisterTcrFieldCrcfwdEnumCrcfwd_1 The transmitter does not append any CRC to transmitted frames, as it is expecting a frame with CRC from the application.
	RegisterTcrFieldCrcfwdEnumCrcfwd_1 RegisterTcrFieldCrcfwdEnumType = true

	RegisterTcrFieldCrcfwdShift = 9
	RegisterTcrFieldCrcfwdMask  = 0x200
)

// GetCrcfwd Forward Frame From Application With CRC
func (r *RegisterTcrType) GetCrcfwd() RegisterTcrFieldCrcfwdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcrFieldCrcfwdMask) != 0
}

// SetCrcfwd Forward Frame From Application With CRC
func (r *RegisterTcrType) SetCrcfwd(value RegisterTcrFieldCrcfwdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTcrFieldCrcfwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTcrFieldCrcfwdMask)
	}
}

// RegisterPalrType Physical Address Lower Register
type RegisterPalrType uint32

func (r *RegisterPalrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPalrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPalrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPalrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPalrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPalrFieldPaddr1Shift = 0
	RegisterPalrFieldPaddr1Mask  = 0xffffffff
)

// GetPaddr1 Pause Address
func (r *RegisterPalrType) GetPaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPalrFieldPaddr1Mask) >> RegisterPalrFieldPaddr1Shift)
}

// SetPaddr1 Pause Address
func (r *RegisterPalrType) SetPaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPalrFieldPaddr1Mask)|(uint32(value)<<RegisterPalrFieldPaddr1Shift))
}

// RegisterPaurType Physical Address Upper Register
type RegisterPaurType uint32

func (r *RegisterPaurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPaurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPaurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPaurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPaurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPaurFieldTypeShift = 0
	RegisterPaurFieldTypeMask  = 0xffff
)

// GetType Type Field In PAUSE Frames
func (r *RegisterPaurType) GetType() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPaurFieldTypeMask) >> RegisterPaurFieldTypeShift)
}

const (
	RegisterPaurFieldPaddr2Shift = 16
	RegisterPaurFieldPaddr2Mask  = 0xffff0000
)

// GetPaddr2 Bytes 4 (bits 31:24) and 5 (bits 23:16) of the 6-byte individual address used for exact match, and the source address field in PAUSE frames
func (r *RegisterPaurType) GetPaddr2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPaurFieldPaddr2Mask) >> RegisterPaurFieldPaddr2Shift)
}

// SetPaddr2 Bytes 4 (bits 31:24) and 5 (bits 23:16) of the 6-byte individual address used for exact match, and the source address field in PAUSE frames
func (r *RegisterPaurType) SetPaddr2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPaurFieldPaddr2Mask)|(uint32(value)<<RegisterPaurFieldPaddr2Shift))
}

// RegisterOpdType Opcode/Pause Duration Register
type RegisterOpdType uint32

func (r *RegisterOpdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOpdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOpdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOpdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOpdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOpdFieldPausedurShift = 0
	RegisterOpdFieldPausedurMask  = 0xffff
)

// GetPausedur Pause Duration
func (r *RegisterOpdType) GetPausedur() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOpdFieldPausedurMask) >> RegisterOpdFieldPausedurShift)
}

// SetPausedur Pause Duration
func (r *RegisterOpdType) SetPausedur(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOpdFieldPausedurMask)|(uint32(value)<<RegisterOpdFieldPausedurShift))
}

const (
	RegisterOpdFieldOpcodeShift = 16
	RegisterOpdFieldOpcodeMask  = 0xffff0000
)

// GetOpcode Opcode Field In PAUSE Frames
func (r *RegisterOpdType) GetOpcode() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOpdFieldOpcodeMask) >> RegisterOpdFieldOpcodeShift)
}

// RegisterTxicType Transmit Interrupt Coalescing Register
type RegisterTxicType uint32

func (r *RegisterTxicType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxicType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxicType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxicType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxicType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxicFieldIcttShift = 0
	RegisterTxicFieldIcttMask  = 0xffff
)

// GetIctt Interrupt coalescing timer threshold
func (r *RegisterTxicType) GetIctt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxicFieldIcttMask) >> RegisterTxicFieldIcttShift)
}

// SetIctt Interrupt coalescing timer threshold
func (r *RegisterTxicType) SetIctt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxicFieldIcttMask)|(uint32(value)<<RegisterTxicFieldIcttShift))
}

const (
	RegisterTxicFieldIcftShift = 20
	RegisterTxicFieldIcftMask  = 0xff00000
)

// GetIcft Interrupt coalescing frame count threshold
func (r *RegisterTxicType) GetIcft() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxicFieldIcftMask) >> RegisterTxicFieldIcftShift)
}

// SetIcft Interrupt coalescing frame count threshold
func (r *RegisterTxicType) SetIcft(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxicFieldIcftMask)|(uint32(value)<<RegisterTxicFieldIcftShift))
}

type RegisterTxicFieldIccsEnumType bool

const (
	// RegisterTxicFieldIccsEnumIccs_0 Use MII/GMII TX clocks.
	RegisterTxicFieldIccsEnumIccs_0 RegisterTxicFieldIccsEnumType = false

	// RegisterTxicFieldIccsEnumIccs_1 Use ENET system clock.
	RegisterTxicFieldIccsEnumIccs_1 RegisterTxicFieldIccsEnumType = true

	RegisterTxicFieldIccsShift = 30
	RegisterTxicFieldIccsMask  = 0x40000000
)

// GetIccs Interrupt Coalescing Timer Clock Source Select
func (r *RegisterTxicType) GetIccs() RegisterTxicFieldIccsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxicFieldIccsMask) != 0
}

// SetIccs Interrupt Coalescing Timer Clock Source Select
func (r *RegisterTxicType) SetIccs(value RegisterTxicFieldIccsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxicFieldIccsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxicFieldIccsMask)
	}
}

type RegisterTxicFieldIcenEnumType bool

const (
	// RegisterTxicFieldIcenEnumIcen_0 Disable Interrupt coalescing.
	RegisterTxicFieldIcenEnumIcen_0 RegisterTxicFieldIcenEnumType = false

	// RegisterTxicFieldIcenEnumIcen_1 Enable Interrupt coalescing.
	RegisterTxicFieldIcenEnumIcen_1 RegisterTxicFieldIcenEnumType = true

	RegisterTxicFieldIcenShift = 31
	RegisterTxicFieldIcenMask  = 0x80000000
)

// GetIcen Interrupt Coalescing Enable
func (r *RegisterTxicType) GetIcen() RegisterTxicFieldIcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxicFieldIcenMask) != 0
}

// SetIcen Interrupt Coalescing Enable
func (r *RegisterTxicType) SetIcen(value RegisterTxicFieldIcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxicFieldIcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxicFieldIcenMask)
	}
}

// RegisterRxicType Receive Interrupt Coalescing Register
type RegisterRxicType uint32

func (r *RegisterRxicType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxicType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxicType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxicType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxicType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxicFieldIcttShift = 0
	RegisterRxicFieldIcttMask  = 0xffff
)

// GetIctt Interrupt coalescing timer threshold
func (r *RegisterRxicType) GetIctt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxicFieldIcttMask) >> RegisterRxicFieldIcttShift)
}

// SetIctt Interrupt coalescing timer threshold
func (r *RegisterRxicType) SetIctt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxicFieldIcttMask)|(uint32(value)<<RegisterRxicFieldIcttShift))
}

const (
	RegisterRxicFieldIcftShift = 20
	RegisterRxicFieldIcftMask  = 0xff00000
)

// GetIcft Interrupt coalescing frame count threshold
func (r *RegisterRxicType) GetIcft() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxicFieldIcftMask) >> RegisterRxicFieldIcftShift)
}

// SetIcft Interrupt coalescing frame count threshold
func (r *RegisterRxicType) SetIcft(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxicFieldIcftMask)|(uint32(value)<<RegisterRxicFieldIcftShift))
}

type RegisterRxicFieldIccsEnumType bool

const (
	// RegisterRxicFieldIccsEnumIccs_0 Use MII/GMII TX clocks.
	RegisterRxicFieldIccsEnumIccs_0 RegisterRxicFieldIccsEnumType = false

	// RegisterRxicFieldIccsEnumIccs_1 Use ENET system clock.
	RegisterRxicFieldIccsEnumIccs_1 RegisterRxicFieldIccsEnumType = true

	RegisterRxicFieldIccsShift = 30
	RegisterRxicFieldIccsMask  = 0x40000000
)

// GetIccs Interrupt Coalescing Timer Clock Source Select
func (r *RegisterRxicType) GetIccs() RegisterRxicFieldIccsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxicFieldIccsMask) != 0
}

// SetIccs Interrupt Coalescing Timer Clock Source Select
func (r *RegisterRxicType) SetIccs(value RegisterRxicFieldIccsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxicFieldIccsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxicFieldIccsMask)
	}
}

type RegisterRxicFieldIcenEnumType bool

const (
	// RegisterRxicFieldIcenEnumIcen_0 Disable Interrupt coalescing.
	RegisterRxicFieldIcenEnumIcen_0 RegisterRxicFieldIcenEnumType = false

	// RegisterRxicFieldIcenEnumIcen_1 Enable Interrupt coalescing.
	RegisterRxicFieldIcenEnumIcen_1 RegisterRxicFieldIcenEnumType = true

	RegisterRxicFieldIcenShift = 31
	RegisterRxicFieldIcenMask  = 0x80000000
)

// GetIcen Interrupt Coalescing Enable
func (r *RegisterRxicType) GetIcen() RegisterRxicFieldIcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxicFieldIcenMask) != 0
}

// SetIcen Interrupt Coalescing Enable
func (r *RegisterRxicType) SetIcen(value RegisterRxicFieldIcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxicFieldIcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxicFieldIcenMask)
	}
}

// RegisterIaurType Descriptor Individual Upper Address Register
type RegisterIaurType uint32

func (r *RegisterIaurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIaurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIaurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIaurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIaurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIaurFieldIaddr1Shift = 0
	RegisterIaurFieldIaddr1Mask  = 0xffffffff
)

// GetIaddr1 Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address
func (r *RegisterIaurType) GetIaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIaurFieldIaddr1Mask) >> RegisterIaurFieldIaddr1Shift)
}

// SetIaddr1 Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address
func (r *RegisterIaurType) SetIaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIaurFieldIaddr1Mask)|(uint32(value)<<RegisterIaurFieldIaddr1Shift))
}

// RegisterIalrType Descriptor Individual Lower Address Register
type RegisterIalrType uint32

func (r *RegisterIalrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIalrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIalrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIalrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIalrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIalrFieldIaddr2Shift = 0
	RegisterIalrFieldIaddr2Mask  = 0xffffffff
)

// GetIaddr2 Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address
func (r *RegisterIalrType) GetIaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIalrFieldIaddr2Mask) >> RegisterIalrFieldIaddr2Shift)
}

// SetIaddr2 Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a unicast address
func (r *RegisterIalrType) SetIaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIalrFieldIaddr2Mask)|(uint32(value)<<RegisterIalrFieldIaddr2Shift))
}

// RegisterGaurType Descriptor Group Upper Address Register
type RegisterGaurType uint32

func (r *RegisterGaurType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGaurType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGaurType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGaurType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGaurType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGaurFieldGaddr1Shift = 0
	RegisterGaurFieldGaddr1Mask  = 0xffffffff
)

// GetGaddr1 Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address
func (r *RegisterGaurType) GetGaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGaurFieldGaddr1Mask) >> RegisterGaurFieldGaddr1Shift)
}

// SetGaddr1 Contains the upper 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address
func (r *RegisterGaurType) SetGaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGaurFieldGaddr1Mask)|(uint32(value)<<RegisterGaurFieldGaddr1Shift))
}

// RegisterGalrType Descriptor Group Lower Address Register
type RegisterGalrType uint32

func (r *RegisterGalrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGalrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGalrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGalrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGalrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGalrFieldGaddr2Shift = 0
	RegisterGalrFieldGaddr2Mask  = 0xffffffff
)

// GetGaddr2 Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address
func (r *RegisterGalrType) GetGaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGalrFieldGaddr2Mask) >> RegisterGalrFieldGaddr2Shift)
}

// SetGaddr2 Contains the lower 32 bits of the 64-bit hash table used in the address recognition process for receive frames with a multicast address
func (r *RegisterGalrType) SetGaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGalrFieldGaddr2Mask)|(uint32(value)<<RegisterGalrFieldGaddr2Shift))
}

// RegisterTfwrType Transmit FIFO Watermark Register
type RegisterTfwrType uint32

func (r *RegisterTfwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTfwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTfwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTfwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTfwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTfwrFieldTfwrEnumType uint8

const (
	// RegisterTfwrFieldTfwrEnumTfwr_0 64 bytes written.
	RegisterTfwrFieldTfwrEnumTfwr_0 RegisterTfwrFieldTfwrEnumType = 0x0

	// RegisterTfwrFieldTfwrEnumTfwr_1 64 bytes written.
	RegisterTfwrFieldTfwrEnumTfwr_1 RegisterTfwrFieldTfwrEnumType = 0x1

	// RegisterTfwrFieldTfwrEnumTfwr_2 128 bytes written.
	RegisterTfwrFieldTfwrEnumTfwr_2 RegisterTfwrFieldTfwrEnumType = 0x2

	// RegisterTfwrFieldTfwrEnumTfwr_3 192 bytes written.
	RegisterTfwrFieldTfwrEnumTfwr_3 RegisterTfwrFieldTfwrEnumType = 0x3

	// RegisterTfwrFieldTfwrEnumTfwr_31 1984 bytes written.
	RegisterTfwrFieldTfwrEnumTfwr_31 RegisterTfwrFieldTfwrEnumType = 0x1f

	RegisterTfwrFieldTfwrShift = 0
	RegisterTfwrFieldTfwrMask  = 0x3f
)

// GetTfwr Transmit FIFO Write
func (r *RegisterTfwrType) GetTfwr() RegisterTfwrFieldTfwrEnumType {
	return RegisterTfwrFieldTfwrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTfwrFieldTfwrMask) >> RegisterTfwrFieldTfwrShift)
}

// SetTfwr Transmit FIFO Write
func (r *RegisterTfwrType) SetTfwr(value RegisterTfwrFieldTfwrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTfwrFieldTfwrMask)|(uint32(value)<<RegisterTfwrFieldTfwrShift))
}

type RegisterTfwrFieldStrfwdEnumType bool

const (
	// RegisterTfwrFieldStrfwdEnumStrfwd_0 Reset. The transmission start threshold is programmed in TFWR[TFWR].
	RegisterTfwrFieldStrfwdEnumStrfwd_0 RegisterTfwrFieldStrfwdEnumType = false

	// RegisterTfwrFieldStrfwdEnumStrfwd_1 Enabled.
	RegisterTfwrFieldStrfwdEnumStrfwd_1 RegisterTfwrFieldStrfwdEnumType = true

	RegisterTfwrFieldStrfwdShift = 8
	RegisterTfwrFieldStrfwdMask  = 0x100
)

// GetStrfwd Store And Forward Enable
func (r *RegisterTfwrType) GetStrfwd() RegisterTfwrFieldStrfwdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTfwrFieldStrfwdMask) != 0
}

// SetStrfwd Store And Forward Enable
func (r *RegisterTfwrType) SetStrfwd(value RegisterTfwrFieldStrfwdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTfwrFieldStrfwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTfwrFieldStrfwdMask)
	}
}

// RegisterRdsrType Receive Descriptor Ring Start Register
type RegisterRdsrType uint32

func (r *RegisterRdsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsrFieldRdesstartShift = 3
	RegisterRdsrFieldRdesstartMask  = 0xfffffff8
)

// GetRdesstart Pointer to the beginning of the receive buffer descriptor queue.
func (r *RegisterRdsrType) GetRdesstart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsrFieldRdesstartMask) >> RegisterRdsrFieldRdesstartShift)
}

// SetRdesstart Pointer to the beginning of the receive buffer descriptor queue.
func (r *RegisterRdsrType) SetRdesstart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdsrFieldRdesstartMask)|(uint32(value)<<RegisterRdsrFieldRdesstartShift))
}

// RegisterTdsrType Transmit Buffer Descriptor Ring Start Register
type RegisterTdsrType uint32

func (r *RegisterTdsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTdsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTdsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTdsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTdsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTdsrFieldXdesstartShift = 3
	RegisterTdsrFieldXdesstartMask  = 0xfffffff8
)

// GetXdesstart Pointer to the beginning of the transmit buffer descriptor queue.
func (r *RegisterTdsrType) GetXdesstart() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTdsrFieldXdesstartMask) >> RegisterTdsrFieldXdesstartShift)
}

// SetXdesstart Pointer to the beginning of the transmit buffer descriptor queue.
func (r *RegisterTdsrType) SetXdesstart(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTdsrFieldXdesstartMask)|(uint32(value)<<RegisterTdsrFieldXdesstartShift))
}

// RegisterMrbrType Maximum Receive Buffer Size Register
type RegisterMrbrType uint32

func (r *RegisterMrbrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMrbrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMrbrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMrbrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMrbrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMrbrFieldRbufsizeShift = 4
	RegisterMrbrFieldRbufsizeMask  = 0x3ff0
)

// GetRbufsize Receive buffer size in bytes
func (r *RegisterMrbrType) GetRbufsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMrbrFieldRbufsizeMask) >> RegisterMrbrFieldRbufsizeShift)
}

// SetRbufsize Receive buffer size in bytes
func (r *RegisterMrbrType) SetRbufsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMrbrFieldRbufsizeMask)|(uint32(value)<<RegisterMrbrFieldRbufsizeShift))
}

// RegisterRsflType Receive FIFO Section Full Threshold
type RegisterRsflType uint32

func (r *RegisterRsflType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsflType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsflType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsflType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsflType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsflFieldRxsectionfullShift = 0
	RegisterRsflFieldRxsectionfullMask  = 0xff
)

// GetRxsectionfull Value Of Receive FIFO Section Full Threshold
func (r *RegisterRsflType) GetRxsectionfull() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRsflFieldRxsectionfullMask) >> RegisterRsflFieldRxsectionfullShift)
}

// SetRxsectionfull Value Of Receive FIFO Section Full Threshold
func (r *RegisterRsflType) SetRxsectionfull(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRsflFieldRxsectionfullMask)|(uint32(value)<<RegisterRsflFieldRxsectionfullShift))
}

// RegisterRsemType Receive FIFO Section Empty Threshold
type RegisterRsemType uint32

func (r *RegisterRsemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsemFieldRxsectionemptyShift = 0
	RegisterRsemFieldRxsectionemptyMask  = 0xff
)

// GetRxsectionempty Value Of The Receive FIFO Section Empty Threshold
func (r *RegisterRsemType) GetRxsectionempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRsemFieldRxsectionemptyMask) >> RegisterRsemFieldRxsectionemptyShift)
}

// SetRxsectionempty Value Of The Receive FIFO Section Empty Threshold
func (r *RegisterRsemType) SetRxsectionempty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRsemFieldRxsectionemptyMask)|(uint32(value)<<RegisterRsemFieldRxsectionemptyShift))
}

const (
	RegisterRsemFieldStatsectionemptyShift = 16
	RegisterRsemFieldStatsectionemptyMask  = 0x1f0000
)

// GetStatsectionempty RX Status FIFO Section Empty Threshold
func (r *RegisterRsemType) GetStatsectionempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRsemFieldStatsectionemptyMask) >> RegisterRsemFieldStatsectionemptyShift)
}

// SetStatsectionempty RX Status FIFO Section Empty Threshold
func (r *RegisterRsemType) SetStatsectionempty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRsemFieldStatsectionemptyMask)|(uint32(value)<<RegisterRsemFieldStatsectionemptyShift))
}

// RegisterRaemType Receive FIFO Almost Empty Threshold
type RegisterRaemType uint32

func (r *RegisterRaemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRaemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRaemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRaemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRaemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRaemFieldRxalmostemptyShift = 0
	RegisterRaemFieldRxalmostemptyMask  = 0xff
)

// GetRxalmostempty Value Of The Receive FIFO Almost Empty Threshold
func (r *RegisterRaemType) GetRxalmostempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRaemFieldRxalmostemptyMask) >> RegisterRaemFieldRxalmostemptyShift)
}

// SetRxalmostempty Value Of The Receive FIFO Almost Empty Threshold
func (r *RegisterRaemType) SetRxalmostempty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRaemFieldRxalmostemptyMask)|(uint32(value)<<RegisterRaemFieldRxalmostemptyShift))
}

// RegisterRaflType Receive FIFO Almost Full Threshold
type RegisterRaflType uint32

func (r *RegisterRaflType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRaflType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRaflType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRaflType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRaflType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRaflFieldRxalmostfullShift = 0
	RegisterRaflFieldRxalmostfullMask  = 0xff
)

// GetRxalmostfull Value Of The Receive FIFO Almost Full Threshold
func (r *RegisterRaflType) GetRxalmostfull() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRaflFieldRxalmostfullMask) >> RegisterRaflFieldRxalmostfullShift)
}

// SetRxalmostfull Value Of The Receive FIFO Almost Full Threshold
func (r *RegisterRaflType) SetRxalmostfull(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRaflFieldRxalmostfullMask)|(uint32(value)<<RegisterRaflFieldRxalmostfullShift))
}

// RegisterTsemType Transmit FIFO Section Empty Threshold
type RegisterTsemType uint32

func (r *RegisterTsemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTsemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTsemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTsemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTsemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTsemFieldTxsectionemptyShift = 0
	RegisterTsemFieldTxsectionemptyMask  = 0xff
)

// GetTxsectionempty Value Of The Transmit FIFO Section Empty Threshold
func (r *RegisterTsemType) GetTxsectionempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTsemFieldTxsectionemptyMask) >> RegisterTsemFieldTxsectionemptyShift)
}

// SetTxsectionempty Value Of The Transmit FIFO Section Empty Threshold
func (r *RegisterTsemType) SetTxsectionempty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTsemFieldTxsectionemptyMask)|(uint32(value)<<RegisterTsemFieldTxsectionemptyShift))
}

// RegisterTaemType Transmit FIFO Almost Empty Threshold
type RegisterTaemType uint32

func (r *RegisterTaemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTaemFieldTxalmostemptyShift = 0
	RegisterTaemFieldTxalmostemptyMask  = 0xff
)

// GetTxalmostempty Value of Transmit FIFO Almost Empty Threshold
func (r *RegisterTaemType) GetTxalmostempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTaemFieldTxalmostemptyMask) >> RegisterTaemFieldTxalmostemptyShift)
}

// SetTxalmostempty Value of Transmit FIFO Almost Empty Threshold
func (r *RegisterTaemType) SetTxalmostempty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTaemFieldTxalmostemptyMask)|(uint32(value)<<RegisterTaemFieldTxalmostemptyShift))
}

// RegisterTaflType Transmit FIFO Almost Full Threshold
type RegisterTaflType uint32

func (r *RegisterTaflType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaflType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaflType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaflType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaflType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTaflFieldTxalmostfullShift = 0
	RegisterTaflFieldTxalmostfullMask  = 0xff
)

// GetTxalmostfull Value Of The Transmit FIFO Almost Full Threshold
func (r *RegisterTaflType) GetTxalmostfull() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTaflFieldTxalmostfullMask) >> RegisterTaflFieldTxalmostfullShift)
}

// SetTxalmostfull Value Of The Transmit FIFO Almost Full Threshold
func (r *RegisterTaflType) SetTxalmostfull(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTaflFieldTxalmostfullMask)|(uint32(value)<<RegisterTaflFieldTxalmostfullShift))
}

// RegisterTipgType Transmit Inter-Packet Gap
type RegisterTipgType uint32

func (r *RegisterTipgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTipgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTipgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTipgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTipgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTipgFieldIpgShift = 0
	RegisterTipgFieldIpgMask  = 0x1f
)

// GetIpg Transmit Inter-Packet Gap
func (r *RegisterTipgType) GetIpg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTipgFieldIpgMask) >> RegisterTipgFieldIpgShift)
}

// SetIpg Transmit Inter-Packet Gap
func (r *RegisterTipgType) SetIpg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTipgFieldIpgMask)|(uint32(value)<<RegisterTipgFieldIpgShift))
}

// RegisterFtrlType Frame Truncation Length
type RegisterFtrlType uint32

func (r *RegisterFtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFtrlFieldTruncflShift = 0
	RegisterFtrlFieldTruncflMask  = 0x3fff
)

// GetTruncfl Frame Truncation Length
func (r *RegisterFtrlType) GetTruncfl() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFtrlFieldTruncflMask) >> RegisterFtrlFieldTruncflShift)
}

// SetTruncfl Frame Truncation Length
func (r *RegisterFtrlType) SetTruncfl(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFtrlFieldTruncflMask)|(uint32(value)<<RegisterFtrlFieldTruncflShift))
}

// RegisterTaccType Transmit Accelerator Function Configuration
type RegisterTaccType uint32

func (r *RegisterTaccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaccFieldShift16EnumType bool

const (
	// RegisterTaccFieldShift16EnumShift16_0 Disabled.
	RegisterTaccFieldShift16EnumShift16_0 RegisterTaccFieldShift16EnumType = false

	// RegisterTaccFieldShift16EnumShift16_1 Indicates to the transmit data FIFO that the written frames contain two additional octets before the frame data. This means the actual frame begins at bit 16 of the first word written into the FIFO. This function allows putting the frame payload on a 32-bit boundary in memory, as the 14-byte Ethernet header is extended to a 16-byte header.
	RegisterTaccFieldShift16EnumShift16_1 RegisterTaccFieldShift16EnumType = true

	RegisterTaccFieldShift16Shift = 0
	RegisterTaccFieldShift16Mask  = 0x1
)

// GetShift16 TX FIFO Shift-16
func (r *RegisterTaccType) GetShift16() RegisterTaccFieldShift16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTaccFieldShift16Mask) != 0
}

// SetShift16 TX FIFO Shift-16
func (r *RegisterTaccType) SetShift16(value RegisterTaccFieldShift16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaccFieldShift16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaccFieldShift16Mask)
	}
}

type RegisterTaccFieldIpchkEnumType bool

const (
	// RegisterTaccFieldIpchkEnumIpchk_0 Checksum is not inserted.
	RegisterTaccFieldIpchkEnumIpchk_0 RegisterTaccFieldIpchkEnumType = false

	// RegisterTaccFieldIpchkEnumIpchk_1 If an IP frame is transmitted, the checksum is inserted automatically. The IP header checksum field must be cleared. If a non-IP frame is transmitted the frame is not modified.
	RegisterTaccFieldIpchkEnumIpchk_1 RegisterTaccFieldIpchkEnumType = true

	RegisterTaccFieldIpchkShift = 3
	RegisterTaccFieldIpchkMask  = 0x8
)

// GetIpchk Enables insertion of IP header checksum.
func (r *RegisterTaccType) GetIpchk() RegisterTaccFieldIpchkEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTaccFieldIpchkMask) != 0
}

// SetIpchk Enables insertion of IP header checksum.
func (r *RegisterTaccType) SetIpchk(value RegisterTaccFieldIpchkEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaccFieldIpchkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaccFieldIpchkMask)
	}
}

type RegisterTaccFieldProchkEnumType bool

const (
	// RegisterTaccFieldProchkEnumProchk_0 Checksum not inserted.
	RegisterTaccFieldProchkEnumProchk_0 RegisterTaccFieldProchkEnumType = false

	// RegisterTaccFieldProchkEnumProchk_1 If an IP frame with a known protocol is transmitted, the checksum is inserted automatically into the frame. The checksum field must be cleared. The other frames are not modified.
	RegisterTaccFieldProchkEnumProchk_1 RegisterTaccFieldProchkEnumType = true

	RegisterTaccFieldProchkShift = 4
	RegisterTaccFieldProchkMask  = 0x10
)

// GetProchk Enables insertion of protocol checksum.
func (r *RegisterTaccType) GetProchk() RegisterTaccFieldProchkEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTaccFieldProchkMask) != 0
}

// SetProchk Enables insertion of protocol checksum.
func (r *RegisterTaccType) SetProchk(value RegisterTaccFieldProchkEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaccFieldProchkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaccFieldProchkMask)
	}
}

// RegisterRaccType Receive Accelerator Function Configuration
type RegisterRaccType uint32

func (r *RegisterRaccType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRaccType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRaccType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRaccType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRaccType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRaccFieldPadremEnumType bool

const (
	// RegisterRaccFieldPadremEnumPadrem_0 Padding not removed.
	RegisterRaccFieldPadremEnumPadrem_0 RegisterRaccFieldPadremEnumType = false

	// RegisterRaccFieldPadremEnumPadrem_1 Any bytes following the IP payload section of the frame are removed from the frame.
	RegisterRaccFieldPadremEnumPadrem_1 RegisterRaccFieldPadremEnumType = true

	RegisterRaccFieldPadremShift = 0
	RegisterRaccFieldPadremMask  = 0x1
)

// GetPadrem Enable Padding Removal For Short IP Frames
func (r *RegisterRaccType) GetPadrem() RegisterRaccFieldPadremEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaccFieldPadremMask) != 0
}

// SetPadrem Enable Padding Removal For Short IP Frames
func (r *RegisterRaccType) SetPadrem(value RegisterRaccFieldPadremEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaccFieldPadremMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaccFieldPadremMask)
	}
}

type RegisterRaccFieldIpdisEnumType bool

const (
	// RegisterRaccFieldIpdisEnumIpdis_0 Frames with wrong IPv4 header checksum are not discarded.
	RegisterRaccFieldIpdisEnumIpdis_0 RegisterRaccFieldIpdisEnumType = false

	// RegisterRaccFieldIpdisEnumIpdis_1 If an IPv4 frame is received with a mismatching header checksum, the frame is discarded. IPv6 has no header checksum and is not affected by this setting. Discarding is only available when the RX FIFO operates in store and forward mode (RSFL cleared).
	RegisterRaccFieldIpdisEnumIpdis_1 RegisterRaccFieldIpdisEnumType = true

	RegisterRaccFieldIpdisShift = 1
	RegisterRaccFieldIpdisMask  = 0x2
)

// GetIpdis Enable Discard Of Frames With Wrong IPv4 Header Checksum
func (r *RegisterRaccType) GetIpdis() RegisterRaccFieldIpdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaccFieldIpdisMask) != 0
}

// SetIpdis Enable Discard Of Frames With Wrong IPv4 Header Checksum
func (r *RegisterRaccType) SetIpdis(value RegisterRaccFieldIpdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaccFieldIpdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaccFieldIpdisMask)
	}
}

type RegisterRaccFieldProdisEnumType bool

const (
	// RegisterRaccFieldProdisEnumProdis_0 Frames with wrong checksum are not discarded.
	RegisterRaccFieldProdisEnumProdis_0 RegisterRaccFieldProdisEnumType = false

	// RegisterRaccFieldProdisEnumProdis_1 If a TCP/IP, UDP/IP, or ICMP/IP frame is received that has a wrong TCP, UDP, or ICMP checksum, the frame is discarded. Discarding is only available when the RX FIFO operates in store and forward mode (RSFL cleared).
	RegisterRaccFieldProdisEnumProdis_1 RegisterRaccFieldProdisEnumType = true

	RegisterRaccFieldProdisShift = 2
	RegisterRaccFieldProdisMask  = 0x4
)

// GetProdis Enable Discard Of Frames With Wrong Protocol Checksum
func (r *RegisterRaccType) GetProdis() RegisterRaccFieldProdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaccFieldProdisMask) != 0
}

// SetProdis Enable Discard Of Frames With Wrong Protocol Checksum
func (r *RegisterRaccType) SetProdis(value RegisterRaccFieldProdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaccFieldProdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaccFieldProdisMask)
	}
}

type RegisterRaccFieldLinedisEnumType bool

const (
	// RegisterRaccFieldLinedisEnumLinedis_0 Frames with errors are not discarded.
	RegisterRaccFieldLinedisEnumLinedis_0 RegisterRaccFieldLinedisEnumType = false

	// RegisterRaccFieldLinedisEnumLinedis_1 Any frame received with a CRC, length, or PHY error is automatically discarded and not forwarded to the user application interface.
	RegisterRaccFieldLinedisEnumLinedis_1 RegisterRaccFieldLinedisEnumType = true

	RegisterRaccFieldLinedisShift = 6
	RegisterRaccFieldLinedisMask  = 0x40
)

// GetLinedis Enable Discard Of Frames With MAC Layer Errors
func (r *RegisterRaccType) GetLinedis() RegisterRaccFieldLinedisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaccFieldLinedisMask) != 0
}

// SetLinedis Enable Discard Of Frames With MAC Layer Errors
func (r *RegisterRaccType) SetLinedis(value RegisterRaccFieldLinedisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaccFieldLinedisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaccFieldLinedisMask)
	}
}

type RegisterRaccFieldShift16EnumType bool

const (
	// RegisterRaccFieldShift16EnumShift16_0 Disabled.
	RegisterRaccFieldShift16EnumShift16_0 RegisterRaccFieldShift16EnumType = false

	// RegisterRaccFieldShift16EnumShift16_1 Instructs the MAC to write two additional bytes in front of each frame received into the RX FIFO.
	RegisterRaccFieldShift16EnumShift16_1 RegisterRaccFieldShift16EnumType = true

	RegisterRaccFieldShift16Shift = 7
	RegisterRaccFieldShift16Mask  = 0x80
)

// GetShift16 RX FIFO Shift-16
func (r *RegisterRaccType) GetShift16() RegisterRaccFieldShift16EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRaccFieldShift16Mask) != 0
}

// SetShift16 RX FIFO Shift-16
func (r *RegisterRaccType) SetShift16(value RegisterRaccFieldShift16EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRaccFieldShift16Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRaccFieldShift16Mask)
	}
}

// RegisterRmontdropType Reserved Statistic Register
type RegisterRmontdropType uint32

func (r *RegisterRmontdropType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontdropType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontdropType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontdropType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontdropType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRmontpacketsType Tx Packet Count Statistic Register
type RegisterRmontpacketsType uint32

func (r *RegisterRmontpacketsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontpacketsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontpacketsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontpacketsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontpacketsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontpacketsFieldTxpktsShift = 0
	RegisterRmontpacketsFieldTxpktsMask  = 0xffff
)

// GetTxpkts Packet count
func (r *RegisterRmontpacketsType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontpacketsFieldTxpktsMask) >> RegisterRmontpacketsFieldTxpktsShift)
}

// RegisterRmontbcpktType Tx Broadcast Packets Statistic Register
type RegisterRmontbcpktType uint32

func (r *RegisterRmontbcpktType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontbcpktType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontbcpktType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontbcpktType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontbcpktType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontbcpktFieldTxpktsShift = 0
	RegisterRmontbcpktFieldTxpktsMask  = 0xffff
)

// GetTxpkts Broadcast packets
func (r *RegisterRmontbcpktType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontbcpktFieldTxpktsMask) >> RegisterRmontbcpktFieldTxpktsShift)
}

// RegisterRmontmcpktType Tx Multicast Packets Statistic Register
type RegisterRmontmcpktType uint32

func (r *RegisterRmontmcpktType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontmcpktType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontmcpktType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontmcpktType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontmcpktType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontmcpktFieldTxpktsShift = 0
	RegisterRmontmcpktFieldTxpktsMask  = 0xffff
)

// GetTxpkts Multicast packets
func (r *RegisterRmontmcpktType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontmcpktFieldTxpktsMask) >> RegisterRmontmcpktFieldTxpktsShift)
}

// RegisterRmontcrcalignType Tx Packets with CRC/Align Error Statistic Register
type RegisterRmontcrcalignType uint32

func (r *RegisterRmontcrcalignType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontcrcalignType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontcrcalignType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontcrcalignType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontcrcalignType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontcrcalignFieldTxpktsShift = 0
	RegisterRmontcrcalignFieldTxpktsMask  = 0xffff
)

// GetTxpkts Packets with CRC/align error
func (r *RegisterRmontcrcalignType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontcrcalignFieldTxpktsMask) >> RegisterRmontcrcalignFieldTxpktsShift)
}

// RegisterRmontundersizeType Tx Packets Less Than Bytes and Good CRC Statistic Register
type RegisterRmontundersizeType uint32

func (r *RegisterRmontundersizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontundersizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontundersizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontundersizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontundersizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontundersizeFieldTxpktsShift = 0
	RegisterRmontundersizeFieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of transmit packets less than 64 bytes with good CRC
func (r *RegisterRmontundersizeType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontundersizeFieldTxpktsMask) >> RegisterRmontundersizeFieldTxpktsShift)
}

// RegisterRmontoversizeType Tx Packets GT MAX_FL bytes and Good CRC Statistic Register
type RegisterRmontoversizeType uint32

func (r *RegisterRmontoversizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontoversizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontoversizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontoversizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontoversizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontoversizeFieldTxpktsShift = 0
	RegisterRmontoversizeFieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of transmit packets greater than MAX_FL bytes with good CRC
func (r *RegisterRmontoversizeType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontoversizeFieldTxpktsMask) >> RegisterRmontoversizeFieldTxpktsShift)
}

// RegisterRmontfragType Tx Packets Less Than 64 Bytes and Bad CRC Statistic Register
type RegisterRmontfragType uint32

func (r *RegisterRmontfragType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontfragType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontfragType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontfragType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontfragType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontfragFieldTxpktsShift = 0
	RegisterRmontfragFieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of packets less than 64 bytes with bad CRC
func (r *RegisterRmontfragType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontfragFieldTxpktsMask) >> RegisterRmontfragFieldTxpktsShift)
}

// RegisterRmontjabType Tx Packets Greater Than MAX_FL bytes and Bad CRC Statistic Register
type RegisterRmontjabType uint32

func (r *RegisterRmontjabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontjabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontjabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontjabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontjabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontjabFieldTxpktsShift = 0
	RegisterRmontjabFieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of transmit packets greater than MAX_FL bytes and bad CRC
func (r *RegisterRmontjabType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontjabFieldTxpktsMask) >> RegisterRmontjabFieldTxpktsShift)
}

// RegisterRmontcolType Tx Collision Count Statistic Register
type RegisterRmontcolType uint32

func (r *RegisterRmontcolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontcolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontcolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontcolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontcolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontcolFieldTxpktsShift = 0
	RegisterRmontcolFieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of transmit collisions
func (r *RegisterRmontcolType) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontcolFieldTxpktsMask) >> RegisterRmontcolFieldTxpktsShift)
}

// RegisterRmontp64Type Tx 64-Byte Packets Statistic Register
type RegisterRmontp64Type uint32

func (r *RegisterRmontp64Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp64Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp64Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp64Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp64Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp64FieldTxpktsShift = 0
	RegisterRmontp64FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 64-byte transmit packets
func (r *RegisterRmontp64Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp64FieldTxpktsMask) >> RegisterRmontp64FieldTxpktsShift)
}

// RegisterRmontp65to127Type Tx 65- to 127-byte Packets Statistic Register
type RegisterRmontp65to127Type uint32

func (r *RegisterRmontp65to127Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp65to127Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp65to127Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp65to127Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp65to127Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp65to127FieldTxpktsShift = 0
	RegisterRmontp65to127FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 65- to 127-byte transmit packets
func (r *RegisterRmontp65to127Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp65to127FieldTxpktsMask) >> RegisterRmontp65to127FieldTxpktsShift)
}

// RegisterRmontp128to255Type Tx 128- to 255-byte Packets Statistic Register
type RegisterRmontp128to255Type uint32

func (r *RegisterRmontp128to255Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp128to255Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp128to255Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp128to255Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp128to255Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp128to255FieldTxpktsShift = 0
	RegisterRmontp128to255FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 128- to 255-byte transmit packets
func (r *RegisterRmontp128to255Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp128to255FieldTxpktsMask) >> RegisterRmontp128to255FieldTxpktsShift)
}

// RegisterRmontp256to511Type Tx 256- to 511-byte Packets Statistic Register
type RegisterRmontp256to511Type uint32

func (r *RegisterRmontp256to511Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp256to511Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp256to511Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp256to511Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp256to511Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp256to511FieldTxpktsShift = 0
	RegisterRmontp256to511FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 256- to 511-byte transmit packets
func (r *RegisterRmontp256to511Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp256to511FieldTxpktsMask) >> RegisterRmontp256to511FieldTxpktsShift)
}

// RegisterRmontp512to1023Type Tx 512- to 1023-byte Packets Statistic Register
type RegisterRmontp512to1023Type uint32

func (r *RegisterRmontp512to1023Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp512to1023Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp512to1023Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp512to1023Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp512to1023Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp512to1023FieldTxpktsShift = 0
	RegisterRmontp512to1023FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 512- to 1023-byte transmit packets
func (r *RegisterRmontp512to1023Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp512to1023FieldTxpktsMask) >> RegisterRmontp512to1023FieldTxpktsShift)
}

// RegisterRmontp1024to2047Type Tx 1024- to 2047-byte Packets Statistic Register
type RegisterRmontp1024to2047Type uint32

func (r *RegisterRmontp1024to2047Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontp1024to2047Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontp1024to2047Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontp1024to2047Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontp1024to2047Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontp1024to2047FieldTxpktsShift = 0
	RegisterRmontp1024to2047FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of 1024- to 2047-byte transmit packets
func (r *RegisterRmontp1024to2047Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontp1024to2047FieldTxpktsMask) >> RegisterRmontp1024to2047FieldTxpktsShift)
}

// RegisterRmontpgte2048Type Tx Packets Greater Than 2048 Bytes Statistic Register
type RegisterRmontpgte2048Type uint32

func (r *RegisterRmontpgte2048Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontpgte2048Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontpgte2048Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontpgte2048Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontpgte2048Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontpgte2048FieldTxpktsShift = 0
	RegisterRmontpgte2048FieldTxpktsMask  = 0xffff
)

// GetTxpkts Number of transmit packets greater than 2048 bytes
func (r *RegisterRmontpgte2048Type) GetTxpkts() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmontpgte2048FieldTxpktsMask) >> RegisterRmontpgte2048FieldTxpktsShift)
}

// RegisterRmontoctetsType Tx Octets Statistic Register
type RegisterRmontoctetsType uint32

func (r *RegisterRmontoctetsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmontoctetsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmontoctetsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmontoctetsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmontoctetsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmontoctetsFieldTxoctsShift = 0
	RegisterRmontoctetsFieldTxoctsMask  = 0xffffffff
)

// GetTxocts Number of transmit octets
func (r *RegisterRmontoctetsType) GetTxocts() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRmontoctetsFieldTxoctsMask) >> RegisterRmontoctetsFieldTxoctsShift)
}

// RegisterIeeetdropType Reserved Statistic Register
type RegisterIeeetdropType uint32

func (r *RegisterIeeetdropType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetdropType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetdropType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetdropType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetdropType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterIeeetframeokType Frames Transmitted OK Statistic Register
type RegisterIeeetframeokType uint32

func (r *RegisterIeeetframeokType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetframeokType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetframeokType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetframeokType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetframeokType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetframeokFieldCountShift = 0
	RegisterIeeetframeokFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted OK
func (r *RegisterIeeetframeokType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetframeokFieldCountMask) >> RegisterIeeetframeokFieldCountShift)
}

// RegisterIeeet1colType Frames Transmitted with Single Collision Statistic Register
type RegisterIeeet1colType uint32

func (r *RegisterIeeet1colType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeet1colType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeet1colType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeet1colType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeet1colType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeet1colFieldCountShift = 0
	RegisterIeeet1colFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with one collision
func (r *RegisterIeeet1colType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeet1colFieldCountMask) >> RegisterIeeet1colFieldCountShift)
}

// RegisterIeeetmcolType Frames Transmitted with Multiple Collisions Statistic Register
type RegisterIeeetmcolType uint32

func (r *RegisterIeeetmcolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetmcolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetmcolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetmcolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetmcolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetmcolFieldCountShift = 0
	RegisterIeeetmcolFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with multiple collisions
func (r *RegisterIeeetmcolType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetmcolFieldCountMask) >> RegisterIeeetmcolFieldCountShift)
}

// RegisterIeeetdefType Frames Transmitted after Deferral Delay Statistic Register
type RegisterIeeetdefType uint32

func (r *RegisterIeeetdefType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetdefType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetdefType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetdefType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetdefType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetdefFieldCountShift = 0
	RegisterIeeetdefFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with deferral delay
func (r *RegisterIeeetdefType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetdefFieldCountMask) >> RegisterIeeetdefFieldCountShift)
}

// RegisterIeeetlcolType Frames Transmitted with Late Collision Statistic Register
type RegisterIeeetlcolType uint32

func (r *RegisterIeeetlcolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetlcolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetlcolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetlcolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetlcolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetlcolFieldCountShift = 0
	RegisterIeeetlcolFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with late collision
func (r *RegisterIeeetlcolType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetlcolFieldCountMask) >> RegisterIeeetlcolFieldCountShift)
}

// RegisterIeeetexcolType Frames Transmitted with Excessive Collisions Statistic Register
type RegisterIeeetexcolType uint32

func (r *RegisterIeeetexcolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetexcolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetexcolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetexcolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetexcolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetexcolFieldCountShift = 0
	RegisterIeeetexcolFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with excessive collisions
func (r *RegisterIeeetexcolType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetexcolFieldCountMask) >> RegisterIeeetexcolFieldCountShift)
}

// RegisterIeeetmacerrType Frames Transmitted with Tx FIFO Underrun Statistic Register
type RegisterIeeetmacerrType uint32

func (r *RegisterIeeetmacerrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetmacerrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetmacerrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetmacerrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetmacerrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetmacerrFieldCountShift = 0
	RegisterIeeetmacerrFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with transmit FIFO underrun
func (r *RegisterIeeetmacerrType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetmacerrFieldCountMask) >> RegisterIeeetmacerrFieldCountShift)
}

// RegisterIeeetcserrType Frames Transmitted with Carrier Sense Error Statistic Register
type RegisterIeeetcserrType uint32

func (r *RegisterIeeetcserrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetcserrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetcserrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetcserrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetcserrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetcserrFieldCountShift = 0
	RegisterIeeetcserrFieldCountMask  = 0xffff
)

// GetCount Number of frames transmitted with carrier sense error
func (r *RegisterIeeetcserrType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetcserrFieldCountMask) >> RegisterIeeetcserrFieldCountShift)
}

// RegisterIeeetsqeType Reserved Statistic Register
type RegisterIeeetsqeType uint32

func (r *RegisterIeeetsqeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetsqeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetsqeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetsqeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetsqeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetsqeFieldCountShift = 0
	RegisterIeeetsqeFieldCountMask  = 0xffff
)

// GetCount This read-only field is reserved and always has the value 0
func (r *RegisterIeeetsqeType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetsqeFieldCountMask) >> RegisterIeeetsqeFieldCountShift)
}

// RegisterIeeetfdxfcType Flow Control Pause Frames Transmitted Statistic Register
type RegisterIeeetfdxfcType uint32

func (r *RegisterIeeetfdxfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetfdxfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetfdxfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetfdxfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetfdxfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetfdxfcFieldCountShift = 0
	RegisterIeeetfdxfcFieldCountMask  = 0xffff
)

// GetCount Number of flow-control pause frames transmitted
func (r *RegisterIeeetfdxfcType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetfdxfcFieldCountMask) >> RegisterIeeetfdxfcFieldCountShift)
}

// RegisterIeeetoctetsokType Octet Count for Frames Transmitted w/o Error Statistic Register
type RegisterIeeetoctetsokType uint32

func (r *RegisterIeeetoctetsokType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeetoctetsokType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeetoctetsokType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeetoctetsokType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeetoctetsokType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeetoctetsokFieldCountShift = 0
	RegisterIeeetoctetsokFieldCountMask  = 0xffffffff
)

// GetCount Octet count for frames transmitted without error Counts total octets (includes header and FCS fields).
func (r *RegisterIeeetoctetsokType) GetCount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIeeetoctetsokFieldCountMask) >> RegisterIeeetoctetsokFieldCountShift)
}

// RegisterRmonrpacketsType Rx Packet Count Statistic Register
type RegisterRmonrpacketsType uint32

func (r *RegisterRmonrpacketsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrpacketsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrpacketsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrpacketsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrpacketsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrpacketsFieldCountShift = 0
	RegisterRmonrpacketsFieldCountMask  = 0xffff
)

// GetCount Number of packets received
func (r *RegisterRmonrpacketsType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrpacketsFieldCountMask) >> RegisterRmonrpacketsFieldCountShift)
}

// RegisterRmonrbcpktType Rx Broadcast Packets Statistic Register
type RegisterRmonrbcpktType uint32

func (r *RegisterRmonrbcpktType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrbcpktType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrbcpktType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrbcpktType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrbcpktType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrbcpktFieldCountShift = 0
	RegisterRmonrbcpktFieldCountMask  = 0xffff
)

// GetCount Number of receive broadcast packets
func (r *RegisterRmonrbcpktType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrbcpktFieldCountMask) >> RegisterRmonrbcpktFieldCountShift)
}

// RegisterRmonrmcpktType Rx Multicast Packets Statistic Register
type RegisterRmonrmcpktType uint32

func (r *RegisterRmonrmcpktType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrmcpktType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrmcpktType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrmcpktType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrmcpktType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrmcpktFieldCountShift = 0
	RegisterRmonrmcpktFieldCountMask  = 0xffff
)

// GetCount Number of receive multicast packets
func (r *RegisterRmonrmcpktType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrmcpktFieldCountMask) >> RegisterRmonrmcpktFieldCountShift)
}

// RegisterRmonrcrcalignType Rx Packets with CRC/Align Error Statistic Register
type RegisterRmonrcrcalignType uint32

func (r *RegisterRmonrcrcalignType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrcrcalignType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrcrcalignType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrcrcalignType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrcrcalignType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrcrcalignFieldCountShift = 0
	RegisterRmonrcrcalignFieldCountMask  = 0xffff
)

// GetCount Number of receive packets with CRC or align error
func (r *RegisterRmonrcrcalignType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrcrcalignFieldCountMask) >> RegisterRmonrcrcalignFieldCountShift)
}

// RegisterRmonrundersizeType Rx Packets with Less Than 64 Bytes and Good CRC Statistic Register
type RegisterRmonrundersizeType uint32

func (r *RegisterRmonrundersizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrundersizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrundersizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrundersizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrundersizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrundersizeFieldCountShift = 0
	RegisterRmonrundersizeFieldCountMask  = 0xffff
)

// GetCount Number of receive packets with less than 64 bytes and good CRC
func (r *RegisterRmonrundersizeType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrundersizeFieldCountMask) >> RegisterRmonrundersizeFieldCountShift)
}

// RegisterRmonroversizeType Rx Packets Greater Than MAX_FL and Good CRC Statistic Register
type RegisterRmonroversizeType uint32

func (r *RegisterRmonroversizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonroversizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonroversizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonroversizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonroversizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonroversizeFieldCountShift = 0
	RegisterRmonroversizeFieldCountMask  = 0xffff
)

// GetCount Number of receive packets greater than MAX_FL and good CRC
func (r *RegisterRmonroversizeType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonroversizeFieldCountMask) >> RegisterRmonroversizeFieldCountShift)
}

// RegisterRmonrfragType Rx Packets Less Than 64 Bytes and Bad CRC Statistic Register
type RegisterRmonrfragType uint32

func (r *RegisterRmonrfragType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrfragType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrfragType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrfragType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrfragType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrfragFieldCountShift = 0
	RegisterRmonrfragFieldCountMask  = 0xffff
)

// GetCount Number of receive packets with less than 64 bytes and bad CRC
func (r *RegisterRmonrfragType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrfragFieldCountMask) >> RegisterRmonrfragFieldCountShift)
}

// RegisterRmonrjabType Rx Packets Greater Than MAX_FL Bytes and Bad CRC Statistic Register
type RegisterRmonrjabType uint32

func (r *RegisterRmonrjabType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrjabType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrjabType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrjabType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrjabType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrjabFieldCountShift = 0
	RegisterRmonrjabFieldCountMask  = 0xffff
)

// GetCount Number of receive packets greater than MAX_FL and bad CRC
func (r *RegisterRmonrjabType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrjabFieldCountMask) >> RegisterRmonrjabFieldCountShift)
}

// RegisterRmonrresvd0Type Reserved Statistic Register
type RegisterRmonrresvd0Type uint32

func (r *RegisterRmonrresvd0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrresvd0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrresvd0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrresvd0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrresvd0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterRmonrp64Type Rx 64-Byte Packets Statistic Register
type RegisterRmonrp64Type uint32

func (r *RegisterRmonrp64Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp64Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp64Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp64Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp64Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp64FieldCountShift = 0
	RegisterRmonrp64FieldCountMask  = 0xffff
)

// GetCount Number of 64-byte receive packets
func (r *RegisterRmonrp64Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp64FieldCountMask) >> RegisterRmonrp64FieldCountShift)
}

// RegisterRmonrp65to127Type Rx 65- to 127-Byte Packets Statistic Register
type RegisterRmonrp65to127Type uint32

func (r *RegisterRmonrp65to127Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp65to127Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp65to127Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp65to127Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp65to127Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp65to127FieldCountShift = 0
	RegisterRmonrp65to127FieldCountMask  = 0xffff
)

// GetCount Number of 65- to 127-byte recieve packets
func (r *RegisterRmonrp65to127Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp65to127FieldCountMask) >> RegisterRmonrp65to127FieldCountShift)
}

// RegisterRmonrp128to255Type Rx 128- to 255-Byte Packets Statistic Register
type RegisterRmonrp128to255Type uint32

func (r *RegisterRmonrp128to255Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp128to255Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp128to255Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp128to255Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp128to255Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp128to255FieldCountShift = 0
	RegisterRmonrp128to255FieldCountMask  = 0xffff
)

// GetCount Number of 128- to 255-byte recieve packets
func (r *RegisterRmonrp128to255Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp128to255FieldCountMask) >> RegisterRmonrp128to255FieldCountShift)
}

// RegisterRmonrp256to511Type Rx 256- to 511-Byte Packets Statistic Register
type RegisterRmonrp256to511Type uint32

func (r *RegisterRmonrp256to511Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp256to511Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp256to511Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp256to511Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp256to511Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp256to511FieldCountShift = 0
	RegisterRmonrp256to511FieldCountMask  = 0xffff
)

// GetCount Number of 256- to 511-byte recieve packets
func (r *RegisterRmonrp256to511Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp256to511FieldCountMask) >> RegisterRmonrp256to511FieldCountShift)
}

// RegisterRmonrp512to1023Type Rx 512- to 1023-Byte Packets Statistic Register
type RegisterRmonrp512to1023Type uint32

func (r *RegisterRmonrp512to1023Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp512to1023Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp512to1023Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp512to1023Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp512to1023Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp512to1023FieldCountShift = 0
	RegisterRmonrp512to1023FieldCountMask  = 0xffff
)

// GetCount Number of 512- to 1023-byte recieve packets
func (r *RegisterRmonrp512to1023Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp512to1023FieldCountMask) >> RegisterRmonrp512to1023FieldCountShift)
}

// RegisterRmonrp1024to2047Type Rx 1024- to 2047-Byte Packets Statistic Register
type RegisterRmonrp1024to2047Type uint32

func (r *RegisterRmonrp1024to2047Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrp1024to2047Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrp1024to2047Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrp1024to2047Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrp1024to2047Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrp1024to2047FieldCountShift = 0
	RegisterRmonrp1024to2047FieldCountMask  = 0xffff
)

// GetCount Number of 1024- to 2047-byte recieve packets
func (r *RegisterRmonrp1024to2047Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrp1024to2047FieldCountMask) >> RegisterRmonrp1024to2047FieldCountShift)
}

// RegisterRmonrpgte2048Type Rx Packets Greater than 2048 Bytes Statistic Register
type RegisterRmonrpgte2048Type uint32

func (r *RegisterRmonrpgte2048Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonrpgte2048Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonrpgte2048Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonrpgte2048Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonrpgte2048Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonrpgte2048FieldCountShift = 0
	RegisterRmonrpgte2048FieldCountMask  = 0xffff
)

// GetCount Number of greater-than-2048-byte recieve packets
func (r *RegisterRmonrpgte2048Type) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRmonrpgte2048FieldCountMask) >> RegisterRmonrpgte2048FieldCountShift)
}

// RegisterRmonroctetsType Rx Octets Statistic Register
type RegisterRmonroctetsType uint32

func (r *RegisterRmonroctetsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmonroctetsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmonroctetsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmonroctetsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmonroctetsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmonroctetsFieldCountShift = 0
	RegisterRmonroctetsFieldCountMask  = 0xffffffff
)

// GetCount Number of receive octets
func (r *RegisterRmonroctetsType) GetCount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRmonroctetsFieldCountMask) >> RegisterRmonroctetsFieldCountShift)
}

// RegisterIeeerdropType Frames not Counted Correctly Statistic Register
type RegisterIeeerdropType uint32

func (r *RegisterIeeerdropType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeerdropType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeerdropType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeerdropType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeerdropType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeerdropFieldCountShift = 0
	RegisterIeeerdropFieldCountMask  = 0xffff
)

// GetCount Frame count
func (r *RegisterIeeerdropType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeerdropFieldCountMask) >> RegisterIeeerdropFieldCountShift)
}

// RegisterIeeerframeokType Frames Received OK Statistic Register
type RegisterIeeerframeokType uint32

func (r *RegisterIeeerframeokType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeerframeokType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeerframeokType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeerframeokType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeerframeokType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeerframeokFieldCountShift = 0
	RegisterIeeerframeokFieldCountMask  = 0xffff
)

// GetCount Number of frames received OK
func (r *RegisterIeeerframeokType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeerframeokFieldCountMask) >> RegisterIeeerframeokFieldCountShift)
}

// RegisterIeeercrcType Frames Received with CRC Error Statistic Register
type RegisterIeeercrcType uint32

func (r *RegisterIeeercrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeercrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeercrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeercrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeercrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeercrcFieldCountShift = 0
	RegisterIeeercrcFieldCountMask  = 0xffff
)

// GetCount Number of frames received with CRC error
func (r *RegisterIeeercrcType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeercrcFieldCountMask) >> RegisterIeeercrcFieldCountShift)
}

// RegisterIeeeralignType Frames Received with Alignment Error Statistic Register
type RegisterIeeeralignType uint32

func (r *RegisterIeeeralignType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeeralignType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeeralignType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeeralignType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeeralignType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeeralignFieldCountShift = 0
	RegisterIeeeralignFieldCountMask  = 0xffff
)

// GetCount Number of frames received with alignment error
func (r *RegisterIeeeralignType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeeralignFieldCountMask) >> RegisterIeeeralignFieldCountShift)
}

// RegisterIeeermacerrType Receive FIFO Overflow Count Statistic Register
type RegisterIeeermacerrType uint32

func (r *RegisterIeeermacerrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeermacerrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeermacerrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeermacerrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeermacerrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeermacerrFieldCountShift = 0
	RegisterIeeermacerrFieldCountMask  = 0xffff
)

// GetCount Receive FIFO overflow count
func (r *RegisterIeeermacerrType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeermacerrFieldCountMask) >> RegisterIeeermacerrFieldCountShift)
}

// RegisterIeeerfdxfcType Flow Control Pause Frames Received Statistic Register
type RegisterIeeerfdxfcType uint32

func (r *RegisterIeeerfdxfcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeerfdxfcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeerfdxfcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeerfdxfcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeerfdxfcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeerfdxfcFieldCountShift = 0
	RegisterIeeerfdxfcFieldCountMask  = 0xffff
)

// GetCount Number of flow-control pause frames received
func (r *RegisterIeeerfdxfcType) GetCount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIeeerfdxfcFieldCountMask) >> RegisterIeeerfdxfcFieldCountShift)
}

// RegisterIeeeroctetsokType Octet Count for Frames Received without Error Statistic Register
type RegisterIeeeroctetsokType uint32

func (r *RegisterIeeeroctetsokType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIeeeroctetsokType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIeeeroctetsokType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIeeeroctetsokType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIeeeroctetsokType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIeeeroctetsokFieldCountShift = 0
	RegisterIeeeroctetsokFieldCountMask  = 0xffffffff
)

// GetCount Number of octets for frames received without error
func (r *RegisterIeeeroctetsokType) GetCount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIeeeroctetsokFieldCountMask) >> RegisterIeeeroctetsokFieldCountShift)
}

// RegisterAtcrType Adjustable Timer Control Register
type RegisterAtcrType uint32

func (r *RegisterAtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAtcrFieldEnEnumType bool

const (
	// RegisterAtcrFieldEnEnumEn_0 The timer stops at the current value.
	RegisterAtcrFieldEnEnumEn_0 RegisterAtcrFieldEnEnumType = false

	// RegisterAtcrFieldEnEnumEn_1 The timer starts incrementing.
	RegisterAtcrFieldEnEnumEn_1 RegisterAtcrFieldEnEnumType = true

	RegisterAtcrFieldEnShift = 0
	RegisterAtcrFieldEnMask  = 0x1
)

// GetEn Enable Timer
func (r *RegisterAtcrType) GetEn() RegisterAtcrFieldEnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldEnMask) != 0
}

// SetEn Enable Timer
func (r *RegisterAtcrType) SetEn(value RegisterAtcrFieldEnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldEnMask)
	}
}

type RegisterAtcrFieldOffenEnumType bool

const (
	// RegisterAtcrFieldOffenEnumOffen_0 Disable.
	RegisterAtcrFieldOffenEnumOffen_0 RegisterAtcrFieldOffenEnumType = false

	// RegisterAtcrFieldOffenEnumOffen_1 The timer can be reset to zero when the given offset time is reached (offset event). The field is cleared when the offset event is reached, so no further event occurs until the field is set again. The timer offset value must be set before setting this field.
	RegisterAtcrFieldOffenEnumOffen_1 RegisterAtcrFieldOffenEnumType = true

	RegisterAtcrFieldOffenShift = 2
	RegisterAtcrFieldOffenMask  = 0x4
)

// GetOffen Enable One-Shot Offset Event
func (r *RegisterAtcrType) GetOffen() RegisterAtcrFieldOffenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldOffenMask) != 0
}

// SetOffen Enable One-Shot Offset Event
func (r *RegisterAtcrType) SetOffen(value RegisterAtcrFieldOffenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldOffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldOffenMask)
	}
}

type RegisterAtcrFieldOffrstEnumType bool

const (
	// RegisterAtcrFieldOffrstEnumOffrst_0 The timer is not affected and no action occurs, besides clearing OFFEN, when the offset is reached.
	RegisterAtcrFieldOffrstEnumOffrst_0 RegisterAtcrFieldOffrstEnumType = false

	// RegisterAtcrFieldOffrstEnumOffrst_1 If OFFEN is set, the timer resets to zero when the offset setting is reached. The offset event does not cause a timer interrupt.
	RegisterAtcrFieldOffrstEnumOffrst_1 RegisterAtcrFieldOffrstEnumType = true

	RegisterAtcrFieldOffrstShift = 3
	RegisterAtcrFieldOffrstMask  = 0x8
)

// GetOffrst Reset Timer On Offset Event
func (r *RegisterAtcrType) GetOffrst() RegisterAtcrFieldOffrstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldOffrstMask) != 0
}

// SetOffrst Reset Timer On Offset Event
func (r *RegisterAtcrType) SetOffrst(value RegisterAtcrFieldOffrstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldOffrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldOffrstMask)
	}
}

type RegisterAtcrFieldPerenEnumType bool

const (
	// RegisterAtcrFieldPerenEnumPeren_0 Disable.
	RegisterAtcrFieldPerenEnumPeren_0 RegisterAtcrFieldPerenEnumType = false

	// RegisterAtcrFieldPerenEnumPeren_1 A period event interrupt can be generated (EIR[TS_TIMER]) and the event signal output is asserted when the timer wraps around according to the periodic setting ATPER. The timer period value must be set before setting this bit. Not all devices contain the event signal output. See the chip configuration details.
	RegisterAtcrFieldPerenEnumPeren_1 RegisterAtcrFieldPerenEnumType = true

	RegisterAtcrFieldPerenShift = 4
	RegisterAtcrFieldPerenMask  = 0x10
)

// GetPeren Enable Periodical Event
func (r *RegisterAtcrType) GetPeren() RegisterAtcrFieldPerenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldPerenMask) != 0
}

// SetPeren Enable Periodical Event
func (r *RegisterAtcrType) SetPeren(value RegisterAtcrFieldPerenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldPerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldPerenMask)
	}
}

type RegisterAtcrFieldPinperEnumType bool

const (
	// RegisterAtcrFieldPinperEnumPinper_0 Disable.
	RegisterAtcrFieldPinperEnumPinper_0 RegisterAtcrFieldPinperEnumType = false

	// RegisterAtcrFieldPinperEnumPinper_1 Enable.
	RegisterAtcrFieldPinperEnumPinper_1 RegisterAtcrFieldPinperEnumType = true

	RegisterAtcrFieldPinperShift = 7
	RegisterAtcrFieldPinperMask  = 0x80
)

// GetPinper Enables event signal output assertion on period event
func (r *RegisterAtcrType) GetPinper() RegisterAtcrFieldPinperEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldPinperMask) != 0
}

// SetPinper Enables event signal output assertion on period event
func (r *RegisterAtcrType) SetPinper(value RegisterAtcrFieldPinperEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldPinperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldPinperMask)
	}
}

const (
	RegisterAtcrFieldRestartShift = 9
	RegisterAtcrFieldRestartMask  = 0x200
)

// GetRestart Reset Timer
func (r *RegisterAtcrType) GetRestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldRestartMask) != 0
}

// SetRestart Reset Timer
func (r *RegisterAtcrType) SetRestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldRestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldRestartMask)
	}
}

type RegisterAtcrFieldCaptureEnumType bool

const (
	// RegisterAtcrFieldCaptureEnumCapture_0 No effect.
	RegisterAtcrFieldCaptureEnumCapture_0 RegisterAtcrFieldCaptureEnumType = false

	// RegisterAtcrFieldCaptureEnumCapture_1 The current time is captured and can be read from the ATVR register.
	RegisterAtcrFieldCaptureEnumCapture_1 RegisterAtcrFieldCaptureEnumType = true

	RegisterAtcrFieldCaptureShift = 11
	RegisterAtcrFieldCaptureMask  = 0x800
)

// GetCapture Capture Timer Value
func (r *RegisterAtcrType) GetCapture() RegisterAtcrFieldCaptureEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldCaptureMask) != 0
}

// SetCapture Capture Timer Value
func (r *RegisterAtcrType) SetCapture(value RegisterAtcrFieldCaptureEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldCaptureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldCaptureMask)
	}
}

type RegisterAtcrFieldSlaveEnumType bool

const (
	// RegisterAtcrFieldSlaveEnumSlave_0 The timer is active and all configuration fields in this register are relevant.
	RegisterAtcrFieldSlaveEnumSlave_0 RegisterAtcrFieldSlaveEnumType = false

	// RegisterAtcrFieldSlaveEnumSlave_1 The internal timer is disabled and the externally provided timer value is used. All other fields, except CAPTURE, in this register have no effect. CAPTURE can still be used to capture the current timer value.
	RegisterAtcrFieldSlaveEnumSlave_1 RegisterAtcrFieldSlaveEnumType = true

	RegisterAtcrFieldSlaveShift = 13
	RegisterAtcrFieldSlaveMask  = 0x2000
)

// GetSlave Enable Timer Slave Mode
func (r *RegisterAtcrType) GetSlave() RegisterAtcrFieldSlaveEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAtcrFieldSlaveMask) != 0
}

// SetSlave Enable Timer Slave Mode
func (r *RegisterAtcrType) SetSlave(value RegisterAtcrFieldSlaveEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAtcrFieldSlaveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAtcrFieldSlaveMask)
	}
}

// RegisterAtvrType Timer Value Register
type RegisterAtvrType uint32

func (r *RegisterAtvrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtvrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtvrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtvrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtvrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtvrFieldAtimeShift = 0
	RegisterAtvrFieldAtimeMask  = 0xffffffff
)

// GetAtime A write sets the timer
func (r *RegisterAtvrType) GetAtime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtvrFieldAtimeMask) >> RegisterAtvrFieldAtimeShift)
}

// SetAtime A write sets the timer
func (r *RegisterAtvrType) SetAtime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtvrFieldAtimeMask)|(uint32(value)<<RegisterAtvrFieldAtimeShift))
}

// RegisterAtoffType Timer Offset Register
type RegisterAtoffType uint32

func (r *RegisterAtoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtoffFieldOffsetShift = 0
	RegisterAtoffFieldOffsetMask  = 0xffffffff
)

// GetOffset Offset value for one-shot event generation
func (r *RegisterAtoffType) GetOffset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtoffFieldOffsetMask) >> RegisterAtoffFieldOffsetShift)
}

// SetOffset Offset value for one-shot event generation
func (r *RegisterAtoffType) SetOffset(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtoffFieldOffsetMask)|(uint32(value)<<RegisterAtoffFieldOffsetShift))
}

// RegisterAtperType Timer Period Register
type RegisterAtperType uint32

func (r *RegisterAtperType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtperType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtperType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtperType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtperType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtperFieldPeriodShift = 0
	RegisterAtperFieldPeriodMask  = 0xffffffff
)

// GetPeriod Value for generating periodic events
func (r *RegisterAtperType) GetPeriod() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtperFieldPeriodMask) >> RegisterAtperFieldPeriodShift)
}

// SetPeriod Value for generating periodic events
func (r *RegisterAtperType) SetPeriod(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtperFieldPeriodMask)|(uint32(value)<<RegisterAtperFieldPeriodShift))
}

// RegisterAtcorType Timer Correction Register
type RegisterAtcorType uint32

func (r *RegisterAtcorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtcorFieldCorShift = 0
	RegisterAtcorFieldCorMask  = 0x7fffffff
)

// GetCor Correction Counter Wrap-Around Value
func (r *RegisterAtcorType) GetCor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtcorFieldCorMask) >> RegisterAtcorFieldCorShift)
}

// SetCor Correction Counter Wrap-Around Value
func (r *RegisterAtcorType) SetCor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcorFieldCorMask)|(uint32(value)<<RegisterAtcorFieldCorShift))
}

// RegisterAtincType Time-Stamping Clock Period Register
type RegisterAtincType uint32

func (r *RegisterAtincType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtincType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtincType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtincType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtincType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtincFieldIncShift = 0
	RegisterAtincFieldIncMask  = 0x7f
)

// GetInc Clock Period Of The Timestamping Clock (ts_clk) In Nanoseconds
func (r *RegisterAtincType) GetInc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAtincFieldIncMask) >> RegisterAtincFieldIncShift)
}

// SetInc Clock Period Of The Timestamping Clock (ts_clk) In Nanoseconds
func (r *RegisterAtincType) SetInc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtincFieldIncMask)|(uint32(value)<<RegisterAtincFieldIncShift))
}

const (
	RegisterAtincFieldInccorrShift = 8
	RegisterAtincFieldInccorrMask  = 0x7f00
)

// GetInccorr Correction Increment Value
func (r *RegisterAtincType) GetInccorr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAtincFieldInccorrMask) >> RegisterAtincFieldInccorrShift)
}

// SetInccorr Correction Increment Value
func (r *RegisterAtincType) SetInccorr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtincFieldInccorrMask)|(uint32(value)<<RegisterAtincFieldInccorrShift))
}

// RegisterAtstmpType Timestamp of Last Transmitted Frame
type RegisterAtstmpType uint32

func (r *RegisterAtstmpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtstmpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtstmpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtstmpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtstmpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtstmpFieldTimestampShift = 0
	RegisterAtstmpFieldTimestampMask  = 0xffffffff
)

// GetTimestamp Timestamp of the last frame transmitted by the core that had TxBD[TS] set
func (r *RegisterAtstmpType) GetTimestamp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtstmpFieldTimestampMask) >> RegisterAtstmpFieldTimestampShift)
}

// RegisterTgsrType Timer Global Status Register
type RegisterTgsrType uint32

func (r *RegisterTgsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTgsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTgsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTgsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTgsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTgsrFieldTf0EnumType bool

const (
	// RegisterTgsrFieldTf0EnumTf0_0 Timer Flag for Channel 0 is clear
	RegisterTgsrFieldTf0EnumTf0_0 RegisterTgsrFieldTf0EnumType = false

	// RegisterTgsrFieldTf0EnumTf0_1 Timer Flag for Channel 0 is set
	RegisterTgsrFieldTf0EnumTf0_1 RegisterTgsrFieldTf0EnumType = true

	RegisterTgsrFieldTf0Shift = 0
	RegisterTgsrFieldTf0Mask  = 0x1
)

// GetTf0 Copy Of Timer Flag For Channel 0
func (r *RegisterTgsrType) GetTf0() RegisterTgsrFieldTf0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTgsrFieldTf0Mask) != 0
}

// ClearTf0 Copy Of Timer Flag For Channel 0
//
// ClearTf0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTgsrType) ClearTf0() {
	volatile.StoreUint32((*uint32)(r), RegisterTgsrFieldTf0Mask)
}

type RegisterTgsrFieldTf1EnumType bool

const (
	// RegisterTgsrFieldTf1EnumTf1_0 Timer Flag for Channel 1 is clear
	RegisterTgsrFieldTf1EnumTf1_0 RegisterTgsrFieldTf1EnumType = false

	// RegisterTgsrFieldTf1EnumTf1_1 Timer Flag for Channel 1 is set
	RegisterTgsrFieldTf1EnumTf1_1 RegisterTgsrFieldTf1EnumType = true

	RegisterTgsrFieldTf1Shift = 1
	RegisterTgsrFieldTf1Mask  = 0x2
)

// GetTf1 Copy Of Timer Flag For Channel 1
func (r *RegisterTgsrType) GetTf1() RegisterTgsrFieldTf1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTgsrFieldTf1Mask) != 0
}

// ClearTf1 Copy Of Timer Flag For Channel 1
//
// ClearTf1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTgsrType) ClearTf1() {
	volatile.StoreUint32((*uint32)(r), RegisterTgsrFieldTf1Mask)
}

type RegisterTgsrFieldTf2EnumType bool

const (
	// RegisterTgsrFieldTf2EnumTf2_0 Timer Flag for Channel 2 is clear
	RegisterTgsrFieldTf2EnumTf2_0 RegisterTgsrFieldTf2EnumType = false

	// RegisterTgsrFieldTf2EnumTf2_1 Timer Flag for Channel 2 is set
	RegisterTgsrFieldTf2EnumTf2_1 RegisterTgsrFieldTf2EnumType = true

	RegisterTgsrFieldTf2Shift = 2
	RegisterTgsrFieldTf2Mask  = 0x4
)

// GetTf2 Copy Of Timer Flag For Channel 2
func (r *RegisterTgsrType) GetTf2() RegisterTgsrFieldTf2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTgsrFieldTf2Mask) != 0
}

// ClearTf2 Copy Of Timer Flag For Channel 2
//
// ClearTf2 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTgsrType) ClearTf2() {
	volatile.StoreUint32((*uint32)(r), RegisterTgsrFieldTf2Mask)
}

type RegisterTgsrFieldTf3EnumType bool

const (
	// RegisterTgsrFieldTf3EnumTf3_0 Timer Flag for Channel 3 is clear
	RegisterTgsrFieldTf3EnumTf3_0 RegisterTgsrFieldTf3EnumType = false

	// RegisterTgsrFieldTf3EnumTf3_1 Timer Flag for Channel 3 is set
	RegisterTgsrFieldTf3EnumTf3_1 RegisterTgsrFieldTf3EnumType = true

	RegisterTgsrFieldTf3Shift = 3
	RegisterTgsrFieldTf3Mask  = 0x8
)

// GetTf3 Copy Of Timer Flag For Channel 3
func (r *RegisterTgsrType) GetTf3() RegisterTgsrFieldTf3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTgsrFieldTf3Mask) != 0
}

// ClearTf3 Copy Of Timer Flag For Channel 3
//
// ClearTf3 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTgsrType) ClearTf3() {
	volatile.StoreUint32((*uint32)(r), RegisterTgsrFieldTf3Mask)
}

// RegisterTcsr0Type Timer Control Status Register
type RegisterTcsr0Type uint32

func (r *RegisterTcsr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcsr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTcsr0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTcsr0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)&^mask)
}

func (r *RegisterTcsr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcsr0FieldTdreEnumType bool

const (
	// RegisterTcsr0FieldTdreEnumTdre_0 DMA request is disabled
	RegisterTcsr0FieldTdreEnumTdre_0 RegisterTcsr0FieldTdreEnumType = false

	// RegisterTcsr0FieldTdreEnumTdre_1 DMA request is enabled
	RegisterTcsr0FieldTdreEnumTdre_1 RegisterTcsr0FieldTdreEnumType = true

	RegisterTcsr0FieldTdreShift = 0
	RegisterTcsr0FieldTdreMask  = 0x1
)

// GetTdre Timer DMA Request Enable
func (r *RegisterTcsr0Type) GetTdre() RegisterTcsr0FieldTdreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr0FieldTdreMask) != 0
}

// SetTdre Timer DMA Request Enable
func (r *RegisterTcsr0Type) SetTdre(value RegisterTcsr0FieldTdreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)|RegisterTcsr0FieldTdreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)&^RegisterTcsr0FieldTdreMask)
	}
}

type RegisterTcsr0FieldTmodeEnumType uint8

const (
	// RegisterTcsr0FieldTmodeEnumTmode_0 Timer Channel is disabled.
	RegisterTcsr0FieldTmodeEnumTmode_0 RegisterTcsr0FieldTmodeEnumType = 0x0

	// RegisterTcsr0FieldTmodeEnumTmode_1 Timer Channel is configured for Input Capture on rising edge.
	RegisterTcsr0FieldTmodeEnumTmode_1 RegisterTcsr0FieldTmodeEnumType = 0x1

	// RegisterTcsr0FieldTmodeEnumTmode_2 Timer Channel is configured for Input Capture on falling edge.
	RegisterTcsr0FieldTmodeEnumTmode_2 RegisterTcsr0FieldTmodeEnumType = 0x2

	// RegisterTcsr0FieldTmodeEnumTmode_3 Timer Channel is configured for Input Capture on both edges.
	RegisterTcsr0FieldTmodeEnumTmode_3 RegisterTcsr0FieldTmodeEnumType = 0x3

	// RegisterTcsr0FieldTmodeEnumTmode_4 Timer Channel is configured for Output Compare - software only.
	RegisterTcsr0FieldTmodeEnumTmode_4 RegisterTcsr0FieldTmodeEnumType = 0x4

	// RegisterTcsr0FieldTmodeEnumTmode_5 Timer Channel is configured for Output Compare - toggle output on compare.
	RegisterTcsr0FieldTmodeEnumTmode_5 RegisterTcsr0FieldTmodeEnumType = 0x5

	// RegisterTcsr0FieldTmodeEnumTmode_6 Timer Channel is configured for Output Compare - clear output on compare.
	RegisterTcsr0FieldTmodeEnumTmode_6 RegisterTcsr0FieldTmodeEnumType = 0x6

	// RegisterTcsr0FieldTmodeEnumTmode_7 Timer Channel is configured for Output Compare - set output on compare.
	RegisterTcsr0FieldTmodeEnumTmode_7 RegisterTcsr0FieldTmodeEnumType = 0x7

	// RegisterTcsr0FieldTmodeEnumTmode_10 Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.
	RegisterTcsr0FieldTmodeEnumTmode_10 RegisterTcsr0FieldTmodeEnumType = 0xa

	// RegisterTcsr0FieldTmodeEnumTmode_14 Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr0FieldTmodeEnumTmode_14 RegisterTcsr0FieldTmodeEnumType = 0xe

	// RegisterTcsr0FieldTmodeEnumTmode_15 Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr0FieldTmodeEnumTmode_15 RegisterTcsr0FieldTmodeEnumType = 0xf

	RegisterTcsr0FieldTmodeShift = 2
	RegisterTcsr0FieldTmodeMask  = 0x3c
)

// GetTmode Timer Mode
func (r *RegisterTcsr0Type) GetTmode() RegisterTcsr0FieldTmodeEnumType {
	return RegisterTcsr0FieldTmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr0FieldTmodeMask) >> RegisterTcsr0FieldTmodeShift)
}

// SetTmode Timer Mode
func (r *RegisterTcsr0Type) SetTmode(value RegisterTcsr0FieldTmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf841)|(uint32(value)<<RegisterTcsr0FieldTmodeShift))
}

type RegisterTcsr0FieldTieEnumType bool

const (
	// RegisterTcsr0FieldTieEnumTie_0 Interrupt is disabled
	RegisterTcsr0FieldTieEnumTie_0 RegisterTcsr0FieldTieEnumType = false

	// RegisterTcsr0FieldTieEnumTie_1 Interrupt is enabled
	RegisterTcsr0FieldTieEnumTie_1 RegisterTcsr0FieldTieEnumType = true

	RegisterTcsr0FieldTieShift = 6
	RegisterTcsr0FieldTieMask  = 0x40
)

// GetTie Timer Interrupt Enable
func (r *RegisterTcsr0Type) GetTie() RegisterTcsr0FieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr0FieldTieMask) != 0
}

// SetTie Timer Interrupt Enable
func (r *RegisterTcsr0Type) SetTie(value RegisterTcsr0FieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)|RegisterTcsr0FieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)&^RegisterTcsr0FieldTieMask)
	}
}

type RegisterTcsr0FieldTfEnumType bool

const (
	// RegisterTcsr0FieldTfEnumTf_0 Input Capture or Output Compare has not occurred.
	RegisterTcsr0FieldTfEnumTf_0 RegisterTcsr0FieldTfEnumType = false

	// RegisterTcsr0FieldTfEnumTf_1 Input Capture or Output Compare has occurred.
	RegisterTcsr0FieldTfEnumTf_1 RegisterTcsr0FieldTfEnumType = true

	RegisterTcsr0FieldTfShift = 7
	RegisterTcsr0FieldTfMask  = 0x80
)

// GetTf Timer Flag
func (r *RegisterTcsr0Type) GetTf() RegisterTcsr0FieldTfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr0FieldTfMask) != 0
}

// ClearTf Timer Flag
//
// ClearTf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsr0Type) ClearTf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|RegisterTcsr0FieldTfMask)
}

type RegisterTcsr0FieldTpwcEnumType uint8

const (
	// RegisterTcsr0FieldTpwcEnumTpwc_0 Pulse width is one 1588-clock cycle.
	RegisterTcsr0FieldTpwcEnumTpwc_0 RegisterTcsr0FieldTpwcEnumType = 0x0

	// RegisterTcsr0FieldTpwcEnumTpwc_1 Pulse width is two 1588-clock cycles.
	RegisterTcsr0FieldTpwcEnumTpwc_1 RegisterTcsr0FieldTpwcEnumType = 0x1

	// RegisterTcsr0FieldTpwcEnumTpwc_2 Pulse width is three 1588-clock cycles.
	RegisterTcsr0FieldTpwcEnumTpwc_2 RegisterTcsr0FieldTpwcEnumType = 0x2

	// RegisterTcsr0FieldTpwcEnumTpwc_3 Pulse width is four 1588-clock cycles.
	RegisterTcsr0FieldTpwcEnumTpwc_3 RegisterTcsr0FieldTpwcEnumType = 0x3

	// RegisterTcsr0FieldTpwcEnumTpwc_31 Pulse width is 32 1588-clock cycles.
	RegisterTcsr0FieldTpwcEnumTpwc_31 RegisterTcsr0FieldTpwcEnumType = 0x1f

	RegisterTcsr0FieldTpwcShift = 11
	RegisterTcsr0FieldTpwcMask  = 0xf800
)

// GetTpwc Timer PulseWidth Control
func (r *RegisterTcsr0Type) GetTpwc() RegisterTcsr0FieldTpwcEnumType {
	return RegisterTcsr0FieldTpwcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr0FieldTpwcMask) >> RegisterTcsr0FieldTpwcShift)
}

// SetTpwc Timer PulseWidth Control
func (r *RegisterTcsr0Type) SetTpwc(value RegisterTcsr0FieldTpwcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d)|(uint32(value)<<RegisterTcsr0FieldTpwcShift))
}

// RegisterTccr0Type Timer Compare Capture Register
type RegisterTccr0Type uint32

func (r *RegisterTccr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTccr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTccr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTccr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTccr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTccr0FieldTccShift = 0
	RegisterTccr0FieldTccMask  = 0xffffffff
)

// GetTcc Timer Capture Compare
func (r *RegisterTccr0Type) GetTcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTccr0FieldTccMask) >> RegisterTccr0FieldTccShift)
}

// SetTcc Timer Capture Compare
func (r *RegisterTccr0Type) SetTcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTccr0FieldTccMask)|(uint32(value)<<RegisterTccr0FieldTccShift))
}

// RegisterTcsr1Type Timer Control Status Register
type RegisterTcsr1Type uint32

func (r *RegisterTcsr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcsr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTcsr1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTcsr1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)&^mask)
}

func (r *RegisterTcsr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcsr1FieldTdreEnumType bool

const (
	// RegisterTcsr1FieldTdreEnumTdre_0 DMA request is disabled
	RegisterTcsr1FieldTdreEnumTdre_0 RegisterTcsr1FieldTdreEnumType = false

	// RegisterTcsr1FieldTdreEnumTdre_1 DMA request is enabled
	RegisterTcsr1FieldTdreEnumTdre_1 RegisterTcsr1FieldTdreEnumType = true

	RegisterTcsr1FieldTdreShift = 0
	RegisterTcsr1FieldTdreMask  = 0x1
)

// GetTdre Timer DMA Request Enable
func (r *RegisterTcsr1Type) GetTdre() RegisterTcsr1FieldTdreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr1FieldTdreMask) != 0
}

// SetTdre Timer DMA Request Enable
func (r *RegisterTcsr1Type) SetTdre(value RegisterTcsr1FieldTdreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)|RegisterTcsr1FieldTdreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)&^RegisterTcsr1FieldTdreMask)
	}
}

type RegisterTcsr1FieldTmodeEnumType uint8

const (
	// RegisterTcsr1FieldTmodeEnumTmode_0 Timer Channel is disabled.
	RegisterTcsr1FieldTmodeEnumTmode_0 RegisterTcsr1FieldTmodeEnumType = 0x0

	// RegisterTcsr1FieldTmodeEnumTmode_1 Timer Channel is configured for Input Capture on rising edge.
	RegisterTcsr1FieldTmodeEnumTmode_1 RegisterTcsr1FieldTmodeEnumType = 0x1

	// RegisterTcsr1FieldTmodeEnumTmode_2 Timer Channel is configured for Input Capture on falling edge.
	RegisterTcsr1FieldTmodeEnumTmode_2 RegisterTcsr1FieldTmodeEnumType = 0x2

	// RegisterTcsr1FieldTmodeEnumTmode_3 Timer Channel is configured for Input Capture on both edges.
	RegisterTcsr1FieldTmodeEnumTmode_3 RegisterTcsr1FieldTmodeEnumType = 0x3

	// RegisterTcsr1FieldTmodeEnumTmode_4 Timer Channel is configured for Output Compare - software only.
	RegisterTcsr1FieldTmodeEnumTmode_4 RegisterTcsr1FieldTmodeEnumType = 0x4

	// RegisterTcsr1FieldTmodeEnumTmode_5 Timer Channel is configured for Output Compare - toggle output on compare.
	RegisterTcsr1FieldTmodeEnumTmode_5 RegisterTcsr1FieldTmodeEnumType = 0x5

	// RegisterTcsr1FieldTmodeEnumTmode_6 Timer Channel is configured for Output Compare - clear output on compare.
	RegisterTcsr1FieldTmodeEnumTmode_6 RegisterTcsr1FieldTmodeEnumType = 0x6

	// RegisterTcsr1FieldTmodeEnumTmode_7 Timer Channel is configured for Output Compare - set output on compare.
	RegisterTcsr1FieldTmodeEnumTmode_7 RegisterTcsr1FieldTmodeEnumType = 0x7

	// RegisterTcsr1FieldTmodeEnumTmode_10 Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.
	RegisterTcsr1FieldTmodeEnumTmode_10 RegisterTcsr1FieldTmodeEnumType = 0xa

	// RegisterTcsr1FieldTmodeEnumTmode_14 Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr1FieldTmodeEnumTmode_14 RegisterTcsr1FieldTmodeEnumType = 0xe

	// RegisterTcsr1FieldTmodeEnumTmode_15 Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr1FieldTmodeEnumTmode_15 RegisterTcsr1FieldTmodeEnumType = 0xf

	RegisterTcsr1FieldTmodeShift = 2
	RegisterTcsr1FieldTmodeMask  = 0x3c
)

// GetTmode Timer Mode
func (r *RegisterTcsr1Type) GetTmode() RegisterTcsr1FieldTmodeEnumType {
	return RegisterTcsr1FieldTmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr1FieldTmodeMask) >> RegisterTcsr1FieldTmodeShift)
}

// SetTmode Timer Mode
func (r *RegisterTcsr1Type) SetTmode(value RegisterTcsr1FieldTmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf841)|(uint32(value)<<RegisterTcsr1FieldTmodeShift))
}

type RegisterTcsr1FieldTieEnumType bool

const (
	// RegisterTcsr1FieldTieEnumTie_0 Interrupt is disabled
	RegisterTcsr1FieldTieEnumTie_0 RegisterTcsr1FieldTieEnumType = false

	// RegisterTcsr1FieldTieEnumTie_1 Interrupt is enabled
	RegisterTcsr1FieldTieEnumTie_1 RegisterTcsr1FieldTieEnumType = true

	RegisterTcsr1FieldTieShift = 6
	RegisterTcsr1FieldTieMask  = 0x40
)

// GetTie Timer Interrupt Enable
func (r *RegisterTcsr1Type) GetTie() RegisterTcsr1FieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr1FieldTieMask) != 0
}

// SetTie Timer Interrupt Enable
func (r *RegisterTcsr1Type) SetTie(value RegisterTcsr1FieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)|RegisterTcsr1FieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)&^RegisterTcsr1FieldTieMask)
	}
}

type RegisterTcsr1FieldTfEnumType bool

const (
	// RegisterTcsr1FieldTfEnumTf_0 Input Capture or Output Compare has not occurred.
	RegisterTcsr1FieldTfEnumTf_0 RegisterTcsr1FieldTfEnumType = false

	// RegisterTcsr1FieldTfEnumTf_1 Input Capture or Output Compare has occurred.
	RegisterTcsr1FieldTfEnumTf_1 RegisterTcsr1FieldTfEnumType = true

	RegisterTcsr1FieldTfShift = 7
	RegisterTcsr1FieldTfMask  = 0x80
)

// GetTf Timer Flag
func (r *RegisterTcsr1Type) GetTf() RegisterTcsr1FieldTfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr1FieldTfMask) != 0
}

// ClearTf Timer Flag
//
// ClearTf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsr1Type) ClearTf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|RegisterTcsr1FieldTfMask)
}

type RegisterTcsr1FieldTpwcEnumType uint8

const (
	// RegisterTcsr1FieldTpwcEnumTpwc_0 Pulse width is one 1588-clock cycle.
	RegisterTcsr1FieldTpwcEnumTpwc_0 RegisterTcsr1FieldTpwcEnumType = 0x0

	// RegisterTcsr1FieldTpwcEnumTpwc_1 Pulse width is two 1588-clock cycles.
	RegisterTcsr1FieldTpwcEnumTpwc_1 RegisterTcsr1FieldTpwcEnumType = 0x1

	// RegisterTcsr1FieldTpwcEnumTpwc_2 Pulse width is three 1588-clock cycles.
	RegisterTcsr1FieldTpwcEnumTpwc_2 RegisterTcsr1FieldTpwcEnumType = 0x2

	// RegisterTcsr1FieldTpwcEnumTpwc_3 Pulse width is four 1588-clock cycles.
	RegisterTcsr1FieldTpwcEnumTpwc_3 RegisterTcsr1FieldTpwcEnumType = 0x3

	// RegisterTcsr1FieldTpwcEnumTpwc_31 Pulse width is 32 1588-clock cycles.
	RegisterTcsr1FieldTpwcEnumTpwc_31 RegisterTcsr1FieldTpwcEnumType = 0x1f

	RegisterTcsr1FieldTpwcShift = 11
	RegisterTcsr1FieldTpwcMask  = 0xf800
)

// GetTpwc Timer PulseWidth Control
func (r *RegisterTcsr1Type) GetTpwc() RegisterTcsr1FieldTpwcEnumType {
	return RegisterTcsr1FieldTpwcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr1FieldTpwcMask) >> RegisterTcsr1FieldTpwcShift)
}

// SetTpwc Timer PulseWidth Control
func (r *RegisterTcsr1Type) SetTpwc(value RegisterTcsr1FieldTpwcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d)|(uint32(value)<<RegisterTcsr1FieldTpwcShift))
}

// RegisterTccr1Type Timer Compare Capture Register
type RegisterTccr1Type uint32

func (r *RegisterTccr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTccr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTccr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTccr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTccr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTccr1FieldTccShift = 0
	RegisterTccr1FieldTccMask  = 0xffffffff
)

// GetTcc Timer Capture Compare
func (r *RegisterTccr1Type) GetTcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTccr1FieldTccMask) >> RegisterTccr1FieldTccShift)
}

// SetTcc Timer Capture Compare
func (r *RegisterTccr1Type) SetTcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTccr1FieldTccMask)|(uint32(value)<<RegisterTccr1FieldTccShift))
}

// RegisterTcsr2Type Timer Control Status Register
type RegisterTcsr2Type uint32

func (r *RegisterTcsr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcsr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTcsr2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTcsr2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)&^mask)
}

func (r *RegisterTcsr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcsr2FieldTdreEnumType bool

const (
	// RegisterTcsr2FieldTdreEnumTdre_0 DMA request is disabled
	RegisterTcsr2FieldTdreEnumTdre_0 RegisterTcsr2FieldTdreEnumType = false

	// RegisterTcsr2FieldTdreEnumTdre_1 DMA request is enabled
	RegisterTcsr2FieldTdreEnumTdre_1 RegisterTcsr2FieldTdreEnumType = true

	RegisterTcsr2FieldTdreShift = 0
	RegisterTcsr2FieldTdreMask  = 0x1
)

// GetTdre Timer DMA Request Enable
func (r *RegisterTcsr2Type) GetTdre() RegisterTcsr2FieldTdreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr2FieldTdreMask) != 0
}

// SetTdre Timer DMA Request Enable
func (r *RegisterTcsr2Type) SetTdre(value RegisterTcsr2FieldTdreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)|RegisterTcsr2FieldTdreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)&^RegisterTcsr2FieldTdreMask)
	}
}

type RegisterTcsr2FieldTmodeEnumType uint8

const (
	// RegisterTcsr2FieldTmodeEnumTmode_0 Timer Channel is disabled.
	RegisterTcsr2FieldTmodeEnumTmode_0 RegisterTcsr2FieldTmodeEnumType = 0x0

	// RegisterTcsr2FieldTmodeEnumTmode_1 Timer Channel is configured for Input Capture on rising edge.
	RegisterTcsr2FieldTmodeEnumTmode_1 RegisterTcsr2FieldTmodeEnumType = 0x1

	// RegisterTcsr2FieldTmodeEnumTmode_2 Timer Channel is configured for Input Capture on falling edge.
	RegisterTcsr2FieldTmodeEnumTmode_2 RegisterTcsr2FieldTmodeEnumType = 0x2

	// RegisterTcsr2FieldTmodeEnumTmode_3 Timer Channel is configured for Input Capture on both edges.
	RegisterTcsr2FieldTmodeEnumTmode_3 RegisterTcsr2FieldTmodeEnumType = 0x3

	// RegisterTcsr2FieldTmodeEnumTmode_4 Timer Channel is configured for Output Compare - software only.
	RegisterTcsr2FieldTmodeEnumTmode_4 RegisterTcsr2FieldTmodeEnumType = 0x4

	// RegisterTcsr2FieldTmodeEnumTmode_5 Timer Channel is configured for Output Compare - toggle output on compare.
	RegisterTcsr2FieldTmodeEnumTmode_5 RegisterTcsr2FieldTmodeEnumType = 0x5

	// RegisterTcsr2FieldTmodeEnumTmode_6 Timer Channel is configured for Output Compare - clear output on compare.
	RegisterTcsr2FieldTmodeEnumTmode_6 RegisterTcsr2FieldTmodeEnumType = 0x6

	// RegisterTcsr2FieldTmodeEnumTmode_7 Timer Channel is configured for Output Compare - set output on compare.
	RegisterTcsr2FieldTmodeEnumTmode_7 RegisterTcsr2FieldTmodeEnumType = 0x7

	// RegisterTcsr2FieldTmodeEnumTmode_10 Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.
	RegisterTcsr2FieldTmodeEnumTmode_10 RegisterTcsr2FieldTmodeEnumType = 0xa

	// RegisterTcsr2FieldTmodeEnumTmode_14 Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr2FieldTmodeEnumTmode_14 RegisterTcsr2FieldTmodeEnumType = 0xe

	// RegisterTcsr2FieldTmodeEnumTmode_15 Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr2FieldTmodeEnumTmode_15 RegisterTcsr2FieldTmodeEnumType = 0xf

	RegisterTcsr2FieldTmodeShift = 2
	RegisterTcsr2FieldTmodeMask  = 0x3c
)

// GetTmode Timer Mode
func (r *RegisterTcsr2Type) GetTmode() RegisterTcsr2FieldTmodeEnumType {
	return RegisterTcsr2FieldTmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr2FieldTmodeMask) >> RegisterTcsr2FieldTmodeShift)
}

// SetTmode Timer Mode
func (r *RegisterTcsr2Type) SetTmode(value RegisterTcsr2FieldTmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf841)|(uint32(value)<<RegisterTcsr2FieldTmodeShift))
}

type RegisterTcsr2FieldTieEnumType bool

const (
	// RegisterTcsr2FieldTieEnumTie_0 Interrupt is disabled
	RegisterTcsr2FieldTieEnumTie_0 RegisterTcsr2FieldTieEnumType = false

	// RegisterTcsr2FieldTieEnumTie_1 Interrupt is enabled
	RegisterTcsr2FieldTieEnumTie_1 RegisterTcsr2FieldTieEnumType = true

	RegisterTcsr2FieldTieShift = 6
	RegisterTcsr2FieldTieMask  = 0x40
)

// GetTie Timer Interrupt Enable
func (r *RegisterTcsr2Type) GetTie() RegisterTcsr2FieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr2FieldTieMask) != 0
}

// SetTie Timer Interrupt Enable
func (r *RegisterTcsr2Type) SetTie(value RegisterTcsr2FieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)|RegisterTcsr2FieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)&^RegisterTcsr2FieldTieMask)
	}
}

type RegisterTcsr2FieldTfEnumType bool

const (
	// RegisterTcsr2FieldTfEnumTf_0 Input Capture or Output Compare has not occurred.
	RegisterTcsr2FieldTfEnumTf_0 RegisterTcsr2FieldTfEnumType = false

	// RegisterTcsr2FieldTfEnumTf_1 Input Capture or Output Compare has occurred.
	RegisterTcsr2FieldTfEnumTf_1 RegisterTcsr2FieldTfEnumType = true

	RegisterTcsr2FieldTfShift = 7
	RegisterTcsr2FieldTfMask  = 0x80
)

// GetTf Timer Flag
func (r *RegisterTcsr2Type) GetTf() RegisterTcsr2FieldTfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr2FieldTfMask) != 0
}

// ClearTf Timer Flag
//
// ClearTf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsr2Type) ClearTf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|RegisterTcsr2FieldTfMask)
}

type RegisterTcsr2FieldTpwcEnumType uint8

const (
	// RegisterTcsr2FieldTpwcEnumTpwc_0 Pulse width is one 1588-clock cycle.
	RegisterTcsr2FieldTpwcEnumTpwc_0 RegisterTcsr2FieldTpwcEnumType = 0x0

	// RegisterTcsr2FieldTpwcEnumTpwc_1 Pulse width is two 1588-clock cycles.
	RegisterTcsr2FieldTpwcEnumTpwc_1 RegisterTcsr2FieldTpwcEnumType = 0x1

	// RegisterTcsr2FieldTpwcEnumTpwc_2 Pulse width is three 1588-clock cycles.
	RegisterTcsr2FieldTpwcEnumTpwc_2 RegisterTcsr2FieldTpwcEnumType = 0x2

	// RegisterTcsr2FieldTpwcEnumTpwc_3 Pulse width is four 1588-clock cycles.
	RegisterTcsr2FieldTpwcEnumTpwc_3 RegisterTcsr2FieldTpwcEnumType = 0x3

	// RegisterTcsr2FieldTpwcEnumTpwc_31 Pulse width is 32 1588-clock cycles.
	RegisterTcsr2FieldTpwcEnumTpwc_31 RegisterTcsr2FieldTpwcEnumType = 0x1f

	RegisterTcsr2FieldTpwcShift = 11
	RegisterTcsr2FieldTpwcMask  = 0xf800
)

// GetTpwc Timer PulseWidth Control
func (r *RegisterTcsr2Type) GetTpwc() RegisterTcsr2FieldTpwcEnumType {
	return RegisterTcsr2FieldTpwcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr2FieldTpwcMask) >> RegisterTcsr2FieldTpwcShift)
}

// SetTpwc Timer PulseWidth Control
func (r *RegisterTcsr2Type) SetTpwc(value RegisterTcsr2FieldTpwcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d)|(uint32(value)<<RegisterTcsr2FieldTpwcShift))
}

// RegisterTccr2Type Timer Compare Capture Register
type RegisterTccr2Type uint32

func (r *RegisterTccr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTccr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTccr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTccr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTccr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTccr2FieldTccShift = 0
	RegisterTccr2FieldTccMask  = 0xffffffff
)

// GetTcc Timer Capture Compare
func (r *RegisterTccr2Type) GetTcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTccr2FieldTccMask) >> RegisterTccr2FieldTccShift)
}

// SetTcc Timer Capture Compare
func (r *RegisterTccr2Type) SetTcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTccr2FieldTccMask)|(uint32(value)<<RegisterTccr2FieldTccShift))
}

// RegisterTcsr3Type Timer Control Status Register
type RegisterTcsr3Type uint32

func (r *RegisterTcsr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTcsr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTcsr3Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTcsr3Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)&^mask)
}

func (r *RegisterTcsr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTcsr3FieldTdreEnumType bool

const (
	// RegisterTcsr3FieldTdreEnumTdre_0 DMA request is disabled
	RegisterTcsr3FieldTdreEnumTdre_0 RegisterTcsr3FieldTdreEnumType = false

	// RegisterTcsr3FieldTdreEnumTdre_1 DMA request is enabled
	RegisterTcsr3FieldTdreEnumTdre_1 RegisterTcsr3FieldTdreEnumType = true

	RegisterTcsr3FieldTdreShift = 0
	RegisterTcsr3FieldTdreMask  = 0x1
)

// GetTdre Timer DMA Request Enable
func (r *RegisterTcsr3Type) GetTdre() RegisterTcsr3FieldTdreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr3FieldTdreMask) != 0
}

// SetTdre Timer DMA Request Enable
func (r *RegisterTcsr3Type) SetTdre(value RegisterTcsr3FieldTdreEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)|RegisterTcsr3FieldTdreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87c)&^RegisterTcsr3FieldTdreMask)
	}
}

type RegisterTcsr3FieldTmodeEnumType uint8

const (
	// RegisterTcsr3FieldTmodeEnumTmode_0 Timer Channel is disabled.
	RegisterTcsr3FieldTmodeEnumTmode_0 RegisterTcsr3FieldTmodeEnumType = 0x0

	// RegisterTcsr3FieldTmodeEnumTmode_1 Timer Channel is configured for Input Capture on rising edge.
	RegisterTcsr3FieldTmodeEnumTmode_1 RegisterTcsr3FieldTmodeEnumType = 0x1

	// RegisterTcsr3FieldTmodeEnumTmode_2 Timer Channel is configured for Input Capture on falling edge.
	RegisterTcsr3FieldTmodeEnumTmode_2 RegisterTcsr3FieldTmodeEnumType = 0x2

	// RegisterTcsr3FieldTmodeEnumTmode_3 Timer Channel is configured for Input Capture on both edges.
	RegisterTcsr3FieldTmodeEnumTmode_3 RegisterTcsr3FieldTmodeEnumType = 0x3

	// RegisterTcsr3FieldTmodeEnumTmode_4 Timer Channel is configured for Output Compare - software only.
	RegisterTcsr3FieldTmodeEnumTmode_4 RegisterTcsr3FieldTmodeEnumType = 0x4

	// RegisterTcsr3FieldTmodeEnumTmode_5 Timer Channel is configured for Output Compare - toggle output on compare.
	RegisterTcsr3FieldTmodeEnumTmode_5 RegisterTcsr3FieldTmodeEnumType = 0x5

	// RegisterTcsr3FieldTmodeEnumTmode_6 Timer Channel is configured for Output Compare - clear output on compare.
	RegisterTcsr3FieldTmodeEnumTmode_6 RegisterTcsr3FieldTmodeEnumType = 0x6

	// RegisterTcsr3FieldTmodeEnumTmode_7 Timer Channel is configured for Output Compare - set output on compare.
	RegisterTcsr3FieldTmodeEnumTmode_7 RegisterTcsr3FieldTmodeEnumType = 0x7

	// RegisterTcsr3FieldTmodeEnumTmode_10 Timer Channel is configured for Output Compare - clear output on compare, set output on overflow.
	RegisterTcsr3FieldTmodeEnumTmode_10 RegisterTcsr3FieldTmodeEnumType = 0xa

	// RegisterTcsr3FieldTmodeEnumTmode_14 Timer Channel is configured for Output Compare - pulse output low on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr3FieldTmodeEnumTmode_14 RegisterTcsr3FieldTmodeEnumType = 0xe

	// RegisterTcsr3FieldTmodeEnumTmode_15 Timer Channel is configured for Output Compare - pulse output high on compare for 1 to 32 1588-clock cycles as specified by TPWC.
	RegisterTcsr3FieldTmodeEnumTmode_15 RegisterTcsr3FieldTmodeEnumType = 0xf

	RegisterTcsr3FieldTmodeShift = 2
	RegisterTcsr3FieldTmodeMask  = 0x3c
)

// GetTmode Timer Mode
func (r *RegisterTcsr3Type) GetTmode() RegisterTcsr3FieldTmodeEnumType {
	return RegisterTcsr3FieldTmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr3FieldTmodeMask) >> RegisterTcsr3FieldTmodeShift)
}

// SetTmode Timer Mode
func (r *RegisterTcsr3Type) SetTmode(value RegisterTcsr3FieldTmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf841)|(uint32(value)<<RegisterTcsr3FieldTmodeShift))
}

type RegisterTcsr3FieldTieEnumType bool

const (
	// RegisterTcsr3FieldTieEnumTie_0 Interrupt is disabled
	RegisterTcsr3FieldTieEnumTie_0 RegisterTcsr3FieldTieEnumType = false

	// RegisterTcsr3FieldTieEnumTie_1 Interrupt is enabled
	RegisterTcsr3FieldTieEnumTie_1 RegisterTcsr3FieldTieEnumType = true

	RegisterTcsr3FieldTieShift = 6
	RegisterTcsr3FieldTieMask  = 0x40
)

// GetTie Timer Interrupt Enable
func (r *RegisterTcsr3Type) GetTie() RegisterTcsr3FieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr3FieldTieMask) != 0
}

// SetTie Timer Interrupt Enable
func (r *RegisterTcsr3Type) SetTie(value RegisterTcsr3FieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)|RegisterTcsr3FieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83d)&^RegisterTcsr3FieldTieMask)
	}
}

type RegisterTcsr3FieldTfEnumType bool

const (
	// RegisterTcsr3FieldTfEnumTf_0 Input Capture or Output Compare has not occurred.
	RegisterTcsr3FieldTfEnumTf_0 RegisterTcsr3FieldTfEnumType = false

	// RegisterTcsr3FieldTfEnumTf_1 Input Capture or Output Compare has occurred.
	RegisterTcsr3FieldTfEnumTf_1 RegisterTcsr3FieldTfEnumType = true

	RegisterTcsr3FieldTfShift = 7
	RegisterTcsr3FieldTfMask  = 0x80
)

// GetTf Timer Flag
func (r *RegisterTcsr3Type) GetTf() RegisterTcsr3FieldTfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTcsr3FieldTfMask) != 0
}

// ClearTf Timer Flag
//
// ClearTf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTcsr3Type) ClearTf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf87d)|RegisterTcsr3FieldTfMask)
}

type RegisterTcsr3FieldTpwcEnumType uint8

const (
	// RegisterTcsr3FieldTpwcEnumTpwc_0 Pulse width is one 1588-clock cycle.
	RegisterTcsr3FieldTpwcEnumTpwc_0 RegisterTcsr3FieldTpwcEnumType = 0x0

	// RegisterTcsr3FieldTpwcEnumTpwc_1 Pulse width is two 1588-clock cycles.
	RegisterTcsr3FieldTpwcEnumTpwc_1 RegisterTcsr3FieldTpwcEnumType = 0x1

	// RegisterTcsr3FieldTpwcEnumTpwc_2 Pulse width is three 1588-clock cycles.
	RegisterTcsr3FieldTpwcEnumTpwc_2 RegisterTcsr3FieldTpwcEnumType = 0x2

	// RegisterTcsr3FieldTpwcEnumTpwc_3 Pulse width is four 1588-clock cycles.
	RegisterTcsr3FieldTpwcEnumTpwc_3 RegisterTcsr3FieldTpwcEnumType = 0x3

	// RegisterTcsr3FieldTpwcEnumTpwc_31 Pulse width is 32 1588-clock cycles.
	RegisterTcsr3FieldTpwcEnumTpwc_31 RegisterTcsr3FieldTpwcEnumType = 0x1f

	RegisterTcsr3FieldTpwcShift = 11
	RegisterTcsr3FieldTpwcMask  = 0xf800
)

// GetTpwc Timer PulseWidth Control
func (r *RegisterTcsr3Type) GetTpwc() RegisterTcsr3FieldTpwcEnumType {
	return RegisterTcsr3FieldTpwcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTcsr3FieldTpwcMask) >> RegisterTcsr3FieldTpwcShift)
}

// SetTpwc Timer PulseWidth Control
func (r *RegisterTcsr3Type) SetTpwc(value RegisterTcsr3FieldTpwcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7d)|(uint32(value)<<RegisterTcsr3FieldTpwcShift))
}

// RegisterTccr3Type Timer Compare Capture Register
type RegisterTccr3Type uint32

func (r *RegisterTccr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTccr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTccr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTccr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTccr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTccr3FieldTccShift = 0
	RegisterTccr3FieldTccMask  = 0xffffffff
)

// GetTcc Timer Capture Compare
func (r *RegisterTccr3Type) GetTcc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTccr3FieldTccMask) >> RegisterTccr3FieldTccShift)
}

// SetTcc Timer Capture Compare
func (r *RegisterTccr3Type) SetTcc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTccr3FieldTccMask)|(uint32(value)<<RegisterTccr3FieldTccShift))
}
