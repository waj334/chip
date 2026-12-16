//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package usdhc1

import (
	"unsafe"
	"volatile"
)

var (
	Usdhc1 = (*_usdhc1)(unsafe.Pointer(uintptr(0x402c0000)))
	Usdhc2 = (*_usdhc1)(unsafe.Pointer(uintptr(0x402c4000)))
)

type _usdhc1 struct {
	Dsaddr             RegisterDsaddrType
	Blkatt             RegisterBlkattType
	Cmdarg             RegisterCmdargType
	Cmdxfrtyp          RegisterCmdxfrtypType
	Cmdrsp0            RegisterCmdrsp0Type
	Cmdrsp1            RegisterCmdrsp1Type
	Cmdrsp2            RegisterCmdrsp2Type
	Cmdrsp3            RegisterCmdrsp3Type
	Databuffaccport    RegisterDatabuffaccportType
	Presstate          RegisterPresstateType
	Protctrl           RegisterProtctrlType
	Sysctrl            RegisterSysctrlType
	Intstatus          RegisterIntstatusType
	Intstatusen        RegisterIntstatusenType
	Intsignalen        RegisterIntsignalenType
	Autocmd12errstatus RegisterAutocmd12errstatusType
	Hostctrlcap        RegisterHostctrlcapType
	Wtmklvl            RegisterWtmklvlType
	Mixctrl            RegisterMixctrlType
	_                  [4]byte
	Forceevent         RegisterForceeventType
	Admaerrstatus      RegisterAdmaerrstatusType
	Admasysaddr        RegisterAdmasysaddrType
	_                  [4]byte
	Dllctrl            RegisterDllctrlType
	Dllstatus          RegisterDllstatusType
	Clktunectrlstatus  RegisterClktunectrlstatusType
	_                  [84]byte
	Vendspec           RegisterVendspecType
	Mmcboot            RegisterMmcbootType
	Vendspec2          RegisterVendspec2Type
	Tuningctrl         RegisterTuningctrlType
}

// RegisterDsaddrType DMA System Address
type RegisterDsaddrType uint32

func (r *RegisterDsaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDsaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDsaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDsaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDsaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDsaddrFieldDsaddrShift = 0
	RegisterDsaddrFieldDsaddrMask  = 0xffffffff
)

// GetDsaddr DS_ADDR
func (r *RegisterDsaddrType) GetDsaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDsaddrFieldDsaddrMask) >> RegisterDsaddrFieldDsaddrShift)
}

// SetDsaddr DS_ADDR
func (r *RegisterDsaddrType) SetDsaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDsaddrFieldDsaddrMask)|(uint32(value)<<RegisterDsaddrFieldDsaddrShift))
}

// RegisterBlkattType Block Attributes
type RegisterBlkattType uint32

func (r *RegisterBlkattType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBlkattType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBlkattType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBlkattType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBlkattType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBlkattFieldBlksizeEnumType uint16

const (
	// RegisterBlkattFieldBlksizeEnumBlksize_0 No data transfer
	RegisterBlkattFieldBlksizeEnumBlksize_0 RegisterBlkattFieldBlksizeEnumType = 0x0

	// RegisterBlkattFieldBlksizeEnumBlksize_1 1 Byte
	RegisterBlkattFieldBlksizeEnumBlksize_1 RegisterBlkattFieldBlksizeEnumType = 0x1

	// RegisterBlkattFieldBlksizeEnumBlksize_2 2 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_2 RegisterBlkattFieldBlksizeEnumType = 0x2

	// RegisterBlkattFieldBlksizeEnumBlksize_3 3 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_3 RegisterBlkattFieldBlksizeEnumType = 0x3

	// RegisterBlkattFieldBlksizeEnumBlksize_4 4 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_4 RegisterBlkattFieldBlksizeEnumType = 0x4

	// RegisterBlkattFieldBlksizeEnumBlksize_511 511 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_511 RegisterBlkattFieldBlksizeEnumType = 0x1ff

	// RegisterBlkattFieldBlksizeEnumBlksize_512 512 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_512 RegisterBlkattFieldBlksizeEnumType = 0x200

	// RegisterBlkattFieldBlksizeEnumBlksize_2048 2048 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_2048 RegisterBlkattFieldBlksizeEnumType = 0x800

	// RegisterBlkattFieldBlksizeEnumBlksize_4096 4096 Bytes
	RegisterBlkattFieldBlksizeEnumBlksize_4096 RegisterBlkattFieldBlksizeEnumType = 0x1000

	RegisterBlkattFieldBlksizeShift = 0
	RegisterBlkattFieldBlksizeMask  = 0x1fff
)

// GetBlksize Block Size
func (r *RegisterBlkattType) GetBlksize() RegisterBlkattFieldBlksizeEnumType {
	return RegisterBlkattFieldBlksizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBlkattFieldBlksizeMask) >> RegisterBlkattFieldBlksizeShift)
}

// SetBlksize Block Size
func (r *RegisterBlkattType) SetBlksize(value RegisterBlkattFieldBlksizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlkattFieldBlksizeMask)|(uint32(value)<<RegisterBlkattFieldBlksizeShift))
}

type RegisterBlkattFieldBlkcntEnumType uint16

const (
	// RegisterBlkattFieldBlkcntEnumBlkcnt_0 Stop Count
	RegisterBlkattFieldBlkcntEnumBlkcnt_0 RegisterBlkattFieldBlkcntEnumType = 0x0

	// RegisterBlkattFieldBlkcntEnumBlkcnt_1 1 block
	RegisterBlkattFieldBlkcntEnumBlkcnt_1 RegisterBlkattFieldBlkcntEnumType = 0x1

	// RegisterBlkattFieldBlkcntEnumBlkcnt_2 2 blocks
	RegisterBlkattFieldBlkcntEnumBlkcnt_2 RegisterBlkattFieldBlkcntEnumType = 0x2

	// RegisterBlkattFieldBlkcntEnumBlkcnt_65535 65535 blocks
	RegisterBlkattFieldBlkcntEnumBlkcnt_65535 RegisterBlkattFieldBlkcntEnumType = 0xffff

	RegisterBlkattFieldBlkcntShift = 16
	RegisterBlkattFieldBlkcntMask  = 0xffff0000
)

// GetBlkcnt Block Count
func (r *RegisterBlkattType) GetBlkcnt() RegisterBlkattFieldBlkcntEnumType {
	return RegisterBlkattFieldBlkcntEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBlkattFieldBlkcntMask) >> RegisterBlkattFieldBlkcntShift)
}

// SetBlkcnt Block Count
func (r *RegisterBlkattType) SetBlkcnt(value RegisterBlkattFieldBlkcntEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBlkattFieldBlkcntMask)|(uint32(value)<<RegisterBlkattFieldBlkcntShift))
}

// RegisterCmdargType Command Argument
type RegisterCmdargType uint32

func (r *RegisterCmdargType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdargType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdargType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdargType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdargType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdargFieldCmdargShift = 0
	RegisterCmdargFieldCmdargMask  = 0xffffffff
)

// GetCmdarg Command Argument
func (r *RegisterCmdargType) GetCmdarg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdargFieldCmdargMask) >> RegisterCmdargFieldCmdargShift)
}

// SetCmdarg Command Argument
func (r *RegisterCmdargType) SetCmdarg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdargFieldCmdargMask)|(uint32(value)<<RegisterCmdargFieldCmdargShift))
}

// RegisterCmdxfrtypType Command Transfer Type
type RegisterCmdxfrtypType uint32

func (r *RegisterCmdxfrtypType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdxfrtypType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdxfrtypType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdxfrtypType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdxfrtypType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCmdxfrtypFieldRsptypEnumType uint8

const (
	// RegisterCmdxfrtypFieldRsptypEnumRsptyp_0 No Response
	RegisterCmdxfrtypFieldRsptypEnumRsptyp_0 RegisterCmdxfrtypFieldRsptypEnumType = 0x0

	// RegisterCmdxfrtypFieldRsptypEnumRsptyp_1 Response Length 136
	RegisterCmdxfrtypFieldRsptypEnumRsptyp_1 RegisterCmdxfrtypFieldRsptypEnumType = 0x1

	// RegisterCmdxfrtypFieldRsptypEnumRsptyp_2 Response Length 48
	RegisterCmdxfrtypFieldRsptypEnumRsptyp_2 RegisterCmdxfrtypFieldRsptypEnumType = 0x2

	// RegisterCmdxfrtypFieldRsptypEnumRsptyp_3 Response Length 48, check Busy after response
	RegisterCmdxfrtypFieldRsptypEnumRsptyp_3 RegisterCmdxfrtypFieldRsptypEnumType = 0x3

	RegisterCmdxfrtypFieldRsptypShift = 16
	RegisterCmdxfrtypFieldRsptypMask  = 0x30000
)

// GetRsptyp Response Type Select
func (r *RegisterCmdxfrtypType) GetRsptyp() RegisterCmdxfrtypFieldRsptypEnumType {
	return RegisterCmdxfrtypFieldRsptypEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldRsptypMask) >> RegisterCmdxfrtypFieldRsptypShift)
}

// SetRsptyp Response Type Select
func (r *RegisterCmdxfrtypType) SetRsptyp(value RegisterCmdxfrtypFieldRsptypEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldRsptypMask)|(uint32(value)<<RegisterCmdxfrtypFieldRsptypShift))
}

type RegisterCmdxfrtypFieldCccenEnumType bool

const (
	// RegisterCmdxfrtypFieldCccenEnumCccen_0 Disable
	RegisterCmdxfrtypFieldCccenEnumCccen_0 RegisterCmdxfrtypFieldCccenEnumType = false

	// RegisterCmdxfrtypFieldCccenEnumCccen_1 Enable
	RegisterCmdxfrtypFieldCccenEnumCccen_1 RegisterCmdxfrtypFieldCccenEnumType = true

	RegisterCmdxfrtypFieldCccenShift = 19
	RegisterCmdxfrtypFieldCccenMask  = 0x80000
)

// GetCccen Command CRC Check Enable
func (r *RegisterCmdxfrtypType) GetCccen() RegisterCmdxfrtypFieldCccenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldCccenMask) != 0
}

// SetCccen Command CRC Check Enable
func (r *RegisterCmdxfrtypType) SetCccen(value RegisterCmdxfrtypFieldCccenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdxfrtypFieldCccenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldCccenMask)
	}
}

type RegisterCmdxfrtypFieldCicenEnumType bool

const (
	// RegisterCmdxfrtypFieldCicenEnumCicen_0 Disable
	RegisterCmdxfrtypFieldCicenEnumCicen_0 RegisterCmdxfrtypFieldCicenEnumType = false

	// RegisterCmdxfrtypFieldCicenEnumCicen_1 Enable
	RegisterCmdxfrtypFieldCicenEnumCicen_1 RegisterCmdxfrtypFieldCicenEnumType = true

	RegisterCmdxfrtypFieldCicenShift = 20
	RegisterCmdxfrtypFieldCicenMask  = 0x100000
)

// GetCicen Command Index Check Enable
func (r *RegisterCmdxfrtypType) GetCicen() RegisterCmdxfrtypFieldCicenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldCicenMask) != 0
}

// SetCicen Command Index Check Enable
func (r *RegisterCmdxfrtypType) SetCicen(value RegisterCmdxfrtypFieldCicenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdxfrtypFieldCicenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldCicenMask)
	}
}

type RegisterCmdxfrtypFieldDpselEnumType bool

const (
	// RegisterCmdxfrtypFieldDpselEnumDpsel_0 No Data Present
	RegisterCmdxfrtypFieldDpselEnumDpsel_0 RegisterCmdxfrtypFieldDpselEnumType = false

	// RegisterCmdxfrtypFieldDpselEnumDpsel_1 Data Present
	RegisterCmdxfrtypFieldDpselEnumDpsel_1 RegisterCmdxfrtypFieldDpselEnumType = true

	RegisterCmdxfrtypFieldDpselShift = 21
	RegisterCmdxfrtypFieldDpselMask  = 0x200000
)

// GetDpsel Data Present Select
func (r *RegisterCmdxfrtypType) GetDpsel() RegisterCmdxfrtypFieldDpselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldDpselMask) != 0
}

// SetDpsel Data Present Select
func (r *RegisterCmdxfrtypType) SetDpsel(value RegisterCmdxfrtypFieldDpselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdxfrtypFieldDpselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldDpselMask)
	}
}

type RegisterCmdxfrtypFieldCmdtypEnumType uint8

const (
	// RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_0 Normal Other commands
	RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_0 RegisterCmdxfrtypFieldCmdtypEnumType = 0x0

	// RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_1 Suspend CMD52 for writing Bus Suspend in CCCR
	RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_1 RegisterCmdxfrtypFieldCmdtypEnumType = 0x1

	// RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_2 Resume CMD52 for writing Function Select in CCCR
	RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_2 RegisterCmdxfrtypFieldCmdtypEnumType = 0x2

	// RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_3 Abort CMD12, CMD52 for writing I/O Abort in CCCR
	RegisterCmdxfrtypFieldCmdtypEnumCmdtyp_3 RegisterCmdxfrtypFieldCmdtypEnumType = 0x3

	RegisterCmdxfrtypFieldCmdtypShift = 22
	RegisterCmdxfrtypFieldCmdtypMask  = 0xc00000
)

// GetCmdtyp Command Type
func (r *RegisterCmdxfrtypType) GetCmdtyp() RegisterCmdxfrtypFieldCmdtypEnumType {
	return RegisterCmdxfrtypFieldCmdtypEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldCmdtypMask) >> RegisterCmdxfrtypFieldCmdtypShift)
}

// SetCmdtyp Command Type
func (r *RegisterCmdxfrtypType) SetCmdtyp(value RegisterCmdxfrtypFieldCmdtypEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldCmdtypMask)|(uint32(value)<<RegisterCmdxfrtypFieldCmdtypShift))
}

const (
	RegisterCmdxfrtypFieldCmdinxShift = 24
	RegisterCmdxfrtypFieldCmdinxMask  = 0x3f000000
)

// GetCmdinx Command Index
func (r *RegisterCmdxfrtypType) GetCmdinx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmdxfrtypFieldCmdinxMask) >> RegisterCmdxfrtypFieldCmdinxShift)
}

// SetCmdinx Command Index
func (r *RegisterCmdxfrtypType) SetCmdinx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdxfrtypFieldCmdinxMask)|(uint32(value)<<RegisterCmdxfrtypFieldCmdinxShift))
}

// RegisterCmdrsp0Type Command Response0
type RegisterCmdrsp0Type uint32

func (r *RegisterCmdrsp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdrsp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdrsp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdrsp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdrsp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdrsp0FieldCmdrsp0Shift = 0
	RegisterCmdrsp0FieldCmdrsp0Mask  = 0xffffffff
)

// GetCmdrsp0 Command Response 0
func (r *RegisterCmdrsp0Type) GetCmdrsp0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdrsp0FieldCmdrsp0Mask) >> RegisterCmdrsp0FieldCmdrsp0Shift)
}

// RegisterCmdrsp1Type Command Response1
type RegisterCmdrsp1Type uint32

func (r *RegisterCmdrsp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdrsp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdrsp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdrsp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdrsp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdrsp1FieldCmdrsp1Shift = 0
	RegisterCmdrsp1FieldCmdrsp1Mask  = 0xffffffff
)

// GetCmdrsp1 Command Response 1
func (r *RegisterCmdrsp1Type) GetCmdrsp1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdrsp1FieldCmdrsp1Mask) >> RegisterCmdrsp1FieldCmdrsp1Shift)
}

// RegisterCmdrsp2Type Command Response2
type RegisterCmdrsp2Type uint32

func (r *RegisterCmdrsp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdrsp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdrsp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdrsp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdrsp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdrsp2FieldCmdrsp2Shift = 0
	RegisterCmdrsp2FieldCmdrsp2Mask  = 0xffffffff
)

// GetCmdrsp2 Command Response 2
func (r *RegisterCmdrsp2Type) GetCmdrsp2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdrsp2FieldCmdrsp2Mask) >> RegisterCmdrsp2FieldCmdrsp2Shift)
}

// RegisterCmdrsp3Type Command Response3
type RegisterCmdrsp3Type uint32

func (r *RegisterCmdrsp3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdrsp3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdrsp3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdrsp3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdrsp3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdrsp3FieldCmdrsp3Shift = 0
	RegisterCmdrsp3FieldCmdrsp3Mask  = 0xffffffff
)

// GetCmdrsp3 Command Response 3
func (r *RegisterCmdrsp3Type) GetCmdrsp3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCmdrsp3FieldCmdrsp3Mask) >> RegisterCmdrsp3FieldCmdrsp3Shift)
}

// RegisterDatabuffaccportType Data Buffer Access Port
type RegisterDatabuffaccportType uint32

func (r *RegisterDatabuffaccportType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDatabuffaccportType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDatabuffaccportType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDatabuffaccportType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDatabuffaccportType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDatabuffaccportFieldDatcontShift = 0
	RegisterDatabuffaccportFieldDatcontMask  = 0xffffffff
)

// GetDatcont Data Content
func (r *RegisterDatabuffaccportType) GetDatcont() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDatabuffaccportFieldDatcontMask) >> RegisterDatabuffaccportFieldDatcontShift)
}

// SetDatcont Data Content
func (r *RegisterDatabuffaccportType) SetDatcont(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDatabuffaccportFieldDatcontMask)|(uint32(value)<<RegisterDatabuffaccportFieldDatcontShift))
}

// RegisterPresstateType Present State
type RegisterPresstateType uint32

func (r *RegisterPresstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPresstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPresstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPresstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPresstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPresstateFieldCihbEnumType bool

const (
	// RegisterPresstateFieldCihbEnumCihb_0 Can issue command using only CMD line
	RegisterPresstateFieldCihbEnumCihb_0 RegisterPresstateFieldCihbEnumType = false

	// RegisterPresstateFieldCihbEnumCihb_1 Cannot issue command
	RegisterPresstateFieldCihbEnumCihb_1 RegisterPresstateFieldCihbEnumType = true

	RegisterPresstateFieldCihbShift = 0
	RegisterPresstateFieldCihbMask  = 0x1
)

// GetCihb Command Inhibit (CMD)
func (r *RegisterPresstateType) GetCihb() RegisterPresstateFieldCihbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldCihbMask) != 0
}

type RegisterPresstateFieldCdihbEnumType bool

const (
	// RegisterPresstateFieldCdihbEnumCdihb_0 Can issue command which uses the DATA line
	RegisterPresstateFieldCdihbEnumCdihb_0 RegisterPresstateFieldCdihbEnumType = false

	// RegisterPresstateFieldCdihbEnumCdihb_1 Cannot issue command which uses the DATA line
	RegisterPresstateFieldCdihbEnumCdihb_1 RegisterPresstateFieldCdihbEnumType = true

	RegisterPresstateFieldCdihbShift = 1
	RegisterPresstateFieldCdihbMask  = 0x2
)

// GetCdihb Command Inhibit (DATA)
func (r *RegisterPresstateType) GetCdihb() RegisterPresstateFieldCdihbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldCdihbMask) != 0
}

type RegisterPresstateFieldDlaEnumType bool

const (
	// RegisterPresstateFieldDlaEnumDla_0 DATA Line Inactive
	RegisterPresstateFieldDlaEnumDla_0 RegisterPresstateFieldDlaEnumType = false

	// RegisterPresstateFieldDlaEnumDla_1 DATA Line Active
	RegisterPresstateFieldDlaEnumDla_1 RegisterPresstateFieldDlaEnumType = true

	RegisterPresstateFieldDlaShift = 2
	RegisterPresstateFieldDlaMask  = 0x4
)

// GetDla Data Line Active
func (r *RegisterPresstateType) GetDla() RegisterPresstateFieldDlaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldDlaMask) != 0
}

type RegisterPresstateFieldSdstbEnumType bool

const (
	// RegisterPresstateFieldSdstbEnumSdstb_0 Clock is changing frequency and not stable.
	RegisterPresstateFieldSdstbEnumSdstb_0 RegisterPresstateFieldSdstbEnumType = false

	// RegisterPresstateFieldSdstbEnumSdstb_1 Clock is stable.
	RegisterPresstateFieldSdstbEnumSdstb_1 RegisterPresstateFieldSdstbEnumType = true

	RegisterPresstateFieldSdstbShift = 3
	RegisterPresstateFieldSdstbMask  = 0x8
)

// GetSdstb SD Clock Stable
func (r *RegisterPresstateType) GetSdstb() RegisterPresstateFieldSdstbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldSdstbMask) != 0
}

type RegisterPresstateFieldIpgoffEnumType bool

const (
	// RegisterPresstateFieldIpgoffEnumIpgoff_0 IPG_CLK is active.
	RegisterPresstateFieldIpgoffEnumIpgoff_0 RegisterPresstateFieldIpgoffEnumType = false

	// RegisterPresstateFieldIpgoffEnumIpgoff_1 IPG_CLK is gated off.
	RegisterPresstateFieldIpgoffEnumIpgoff_1 RegisterPresstateFieldIpgoffEnumType = true

	RegisterPresstateFieldIpgoffShift = 4
	RegisterPresstateFieldIpgoffMask  = 0x10
)

// GetIpgoff IPG_CLK Gated Off Internally
func (r *RegisterPresstateType) GetIpgoff() RegisterPresstateFieldIpgoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldIpgoffMask) != 0
}

type RegisterPresstateFieldHckoffEnumType bool

const (
	// RegisterPresstateFieldHckoffEnumHckoff_0 HCLK is active.
	RegisterPresstateFieldHckoffEnumHckoff_0 RegisterPresstateFieldHckoffEnumType = false

	// RegisterPresstateFieldHckoffEnumHckoff_1 HCLK is gated off.
	RegisterPresstateFieldHckoffEnumHckoff_1 RegisterPresstateFieldHckoffEnumType = true

	RegisterPresstateFieldHckoffShift = 5
	RegisterPresstateFieldHckoffMask  = 0x20
)

// GetHckoff HCLK Gated Off Internally
func (r *RegisterPresstateType) GetHckoff() RegisterPresstateFieldHckoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldHckoffMask) != 0
}

type RegisterPresstateFieldPeroffEnumType bool

const (
	// RegisterPresstateFieldPeroffEnumPeroff_0 IPG_PERCLK is active.
	RegisterPresstateFieldPeroffEnumPeroff_0 RegisterPresstateFieldPeroffEnumType = false

	// RegisterPresstateFieldPeroffEnumPeroff_1 IPG_PERCLK is gated off.
	RegisterPresstateFieldPeroffEnumPeroff_1 RegisterPresstateFieldPeroffEnumType = true

	RegisterPresstateFieldPeroffShift = 6
	RegisterPresstateFieldPeroffMask  = 0x40
)

// GetPeroff IPG_PERCLK Gated Off Internally
func (r *RegisterPresstateType) GetPeroff() RegisterPresstateFieldPeroffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldPeroffMask) != 0
}

type RegisterPresstateFieldSdoffEnumType bool

const (
	// RegisterPresstateFieldSdoffEnumSdoff_0 SD Clock is active.
	RegisterPresstateFieldSdoffEnumSdoff_0 RegisterPresstateFieldSdoffEnumType = false

	// RegisterPresstateFieldSdoffEnumSdoff_1 SD Clock is gated off.
	RegisterPresstateFieldSdoffEnumSdoff_1 RegisterPresstateFieldSdoffEnumType = true

	RegisterPresstateFieldSdoffShift = 7
	RegisterPresstateFieldSdoffMask  = 0x80
)

// GetSdoff SD Clock Gated Off Internally
func (r *RegisterPresstateType) GetSdoff() RegisterPresstateFieldSdoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldSdoffMask) != 0
}

type RegisterPresstateFieldWtaEnumType bool

const (
	// RegisterPresstateFieldWtaEnumWta_0 No valid data
	RegisterPresstateFieldWtaEnumWta_0 RegisterPresstateFieldWtaEnumType = false

	// RegisterPresstateFieldWtaEnumWta_1 Transferring data
	RegisterPresstateFieldWtaEnumWta_1 RegisterPresstateFieldWtaEnumType = true

	RegisterPresstateFieldWtaShift = 8
	RegisterPresstateFieldWtaMask  = 0x100
)

// GetWta Write Transfer Active
func (r *RegisterPresstateType) GetWta() RegisterPresstateFieldWtaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldWtaMask) != 0
}

type RegisterPresstateFieldRtaEnumType bool

const (
	// RegisterPresstateFieldRtaEnumRta_0 No valid data
	RegisterPresstateFieldRtaEnumRta_0 RegisterPresstateFieldRtaEnumType = false

	// RegisterPresstateFieldRtaEnumRta_1 Transferring data
	RegisterPresstateFieldRtaEnumRta_1 RegisterPresstateFieldRtaEnumType = true

	RegisterPresstateFieldRtaShift = 9
	RegisterPresstateFieldRtaMask  = 0x200
)

// GetRta Read Transfer Active
func (r *RegisterPresstateType) GetRta() RegisterPresstateFieldRtaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldRtaMask) != 0
}

type RegisterPresstateFieldBwenEnumType bool

const (
	// RegisterPresstateFieldBwenEnumBwen_0 Write disable
	RegisterPresstateFieldBwenEnumBwen_0 RegisterPresstateFieldBwenEnumType = false

	// RegisterPresstateFieldBwenEnumBwen_1 Write enable
	RegisterPresstateFieldBwenEnumBwen_1 RegisterPresstateFieldBwenEnumType = true

	RegisterPresstateFieldBwenShift = 10
	RegisterPresstateFieldBwenMask  = 0x400
)

// GetBwen Buffer Write Enable
func (r *RegisterPresstateType) GetBwen() RegisterPresstateFieldBwenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldBwenMask) != 0
}

type RegisterPresstateFieldBrenEnumType bool

const (
	// RegisterPresstateFieldBrenEnumBren_0 Read disable
	RegisterPresstateFieldBrenEnumBren_0 RegisterPresstateFieldBrenEnumType = false

	// RegisterPresstateFieldBrenEnumBren_1 Read enable
	RegisterPresstateFieldBrenEnumBren_1 RegisterPresstateFieldBrenEnumType = true

	RegisterPresstateFieldBrenShift = 11
	RegisterPresstateFieldBrenMask  = 0x800
)

// GetBren Buffer Read Enable
func (r *RegisterPresstateType) GetBren() RegisterPresstateFieldBrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldBrenMask) != 0
}

type RegisterPresstateFieldRtrEnumType bool

const (
	// RegisterPresstateFieldRtrEnumRtr_0 Fixed or well tuned sampling clock
	RegisterPresstateFieldRtrEnumRtr_0 RegisterPresstateFieldRtrEnumType = false

	// RegisterPresstateFieldRtrEnumRtr_1 Sampling clock needs re-tuning
	RegisterPresstateFieldRtrEnumRtr_1 RegisterPresstateFieldRtrEnumType = true

	RegisterPresstateFieldRtrShift = 12
	RegisterPresstateFieldRtrMask  = 0x1000
)

// GetRtr Re-Tuning Request (only for SD3.0 SDR104 mode and EMMC HS200 mode)
func (r *RegisterPresstateType) GetRtr() RegisterPresstateFieldRtrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldRtrMask) != 0
}

type RegisterPresstateFieldTscdEnumType bool

const (
	// RegisterPresstateFieldTscdEnumTscd_0 Delay cell select change is not finished.
	RegisterPresstateFieldTscdEnumTscd_0 RegisterPresstateFieldTscdEnumType = false

	// RegisterPresstateFieldTscdEnumTscd_1 Delay cell select change is finished.
	RegisterPresstateFieldTscdEnumTscd_1 RegisterPresstateFieldTscdEnumType = true

	RegisterPresstateFieldTscdShift = 15
	RegisterPresstateFieldTscdMask  = 0x8000
)

// GetTscd Tape Select Change Done
func (r *RegisterPresstateType) GetTscd() RegisterPresstateFieldTscdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldTscdMask) != 0
}

type RegisterPresstateFieldCinstEnumType bool

const (
	// RegisterPresstateFieldCinstEnumCinst_0 Power on Reset or No Card
	RegisterPresstateFieldCinstEnumCinst_0 RegisterPresstateFieldCinstEnumType = false

	// RegisterPresstateFieldCinstEnumCinst_1 Card Inserted
	RegisterPresstateFieldCinstEnumCinst_1 RegisterPresstateFieldCinstEnumType = true

	RegisterPresstateFieldCinstShift = 16
	RegisterPresstateFieldCinstMask  = 0x10000
)

// GetCinst Card Inserted
func (r *RegisterPresstateType) GetCinst() RegisterPresstateFieldCinstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldCinstMask) != 0
}

type RegisterPresstateFieldCdplEnumType bool

const (
	// RegisterPresstateFieldCdplEnumCdpl_0 No card present (CD_B = 1)
	RegisterPresstateFieldCdplEnumCdpl_0 RegisterPresstateFieldCdplEnumType = false

	// RegisterPresstateFieldCdplEnumCdpl_1 Card present (CD_B = 0)
	RegisterPresstateFieldCdplEnumCdpl_1 RegisterPresstateFieldCdplEnumType = true

	RegisterPresstateFieldCdplShift = 18
	RegisterPresstateFieldCdplMask  = 0x40000
)

// GetCdpl Card Detect Pin Level
func (r *RegisterPresstateType) GetCdpl() RegisterPresstateFieldCdplEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldCdplMask) != 0
}

type RegisterPresstateFieldWpsplEnumType bool

const (
	// RegisterPresstateFieldWpsplEnumWpspl_0 Write protected (WP = 1)
	RegisterPresstateFieldWpsplEnumWpspl_0 RegisterPresstateFieldWpsplEnumType = false

	// RegisterPresstateFieldWpsplEnumWpspl_1 Write enabled (WP = 0)
	RegisterPresstateFieldWpsplEnumWpspl_1 RegisterPresstateFieldWpsplEnumType = true

	RegisterPresstateFieldWpsplShift = 19
	RegisterPresstateFieldWpsplMask  = 0x80000
)

// GetWpspl Write Protect Switch Pin Level
func (r *RegisterPresstateType) GetWpspl() RegisterPresstateFieldWpsplEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldWpsplMask) != 0
}

const (
	RegisterPresstateFieldClslShift = 23
	RegisterPresstateFieldClslMask  = 0x800000
)

// GetClsl CMD Line Signal Level
func (r *RegisterPresstateType) GetClsl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldClslMask) != 0
}

type RegisterPresstateFieldDlslEnumType uint8

const (
	// RegisterPresstateFieldDlslEnumData0 Data 0 line signal level
	RegisterPresstateFieldDlslEnumData0 RegisterPresstateFieldDlslEnumType = 0x0

	// RegisterPresstateFieldDlslEnumData1 Data 1 line signal level
	RegisterPresstateFieldDlslEnumData1 RegisterPresstateFieldDlslEnumType = 0x1

	// RegisterPresstateFieldDlslEnumData2 Data 2 line signal level
	RegisterPresstateFieldDlslEnumData2 RegisterPresstateFieldDlslEnumType = 0x2

	// RegisterPresstateFieldDlslEnumData3 Data 3 line signal level
	RegisterPresstateFieldDlslEnumData3 RegisterPresstateFieldDlslEnumType = 0x3

	// RegisterPresstateFieldDlslEnumData4 Data 4 line signal level
	RegisterPresstateFieldDlslEnumData4 RegisterPresstateFieldDlslEnumType = 0x4

	// RegisterPresstateFieldDlslEnumData5 Data 5 line signal level
	RegisterPresstateFieldDlslEnumData5 RegisterPresstateFieldDlslEnumType = 0x5

	// RegisterPresstateFieldDlslEnumData6 Data 6 line signal level
	RegisterPresstateFieldDlslEnumData6 RegisterPresstateFieldDlslEnumType = 0x6

	// RegisterPresstateFieldDlslEnumData7 Data 7 line signal level
	RegisterPresstateFieldDlslEnumData7 RegisterPresstateFieldDlslEnumType = 0x7

	RegisterPresstateFieldDlslShift = 24
	RegisterPresstateFieldDlslMask  = 0xff000000
)

// GetDlsl DATA[7:0] Line Signal Level
func (r *RegisterPresstateType) GetDlsl() RegisterPresstateFieldDlslEnumType {
	return RegisterPresstateFieldDlslEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPresstateFieldDlslMask) >> RegisterPresstateFieldDlslShift)
}

// RegisterProtctrlType Protocol Control
type RegisterProtctrlType uint32

func (r *RegisterProtctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterProtctrlFieldLctlEnumType bool

const (
	// RegisterProtctrlFieldLctlEnumLctl_0 LED off
	RegisterProtctrlFieldLctlEnumLctl_0 RegisterProtctrlFieldLctlEnumType = false

	// RegisterProtctrlFieldLctlEnumLctl_1 LED on
	RegisterProtctrlFieldLctlEnumLctl_1 RegisterProtctrlFieldLctlEnumType = true

	RegisterProtctrlFieldLctlShift = 0
	RegisterProtctrlFieldLctlMask  = 0x1
)

// GetLctl LED Control
func (r *RegisterProtctrlType) GetLctl() RegisterProtctrlFieldLctlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldLctlMask) != 0
}

// SetLctl LED Control
func (r *RegisterProtctrlType) SetLctl(value RegisterProtctrlFieldLctlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldLctlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldLctlMask)
	}
}

type RegisterProtctrlFieldDtwEnumType uint8

const (
	// RegisterProtctrlFieldDtwEnumDtw_0 1-bit mode
	RegisterProtctrlFieldDtwEnumDtw_0 RegisterProtctrlFieldDtwEnumType = 0x0

	// RegisterProtctrlFieldDtwEnumDtw_1 4-bit mode
	RegisterProtctrlFieldDtwEnumDtw_1 RegisterProtctrlFieldDtwEnumType = 0x1

	// RegisterProtctrlFieldDtwEnumDtw_2 8-bit mode
	RegisterProtctrlFieldDtwEnumDtw_2 RegisterProtctrlFieldDtwEnumType = 0x2

	RegisterProtctrlFieldDtwShift = 1
	RegisterProtctrlFieldDtwMask  = 0x6
)

// GetDtw Data Transfer Width
func (r *RegisterProtctrlType) GetDtw() RegisterProtctrlFieldDtwEnumType {
	return RegisterProtctrlFieldDtwEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldDtwMask) >> RegisterProtctrlFieldDtwShift)
}

// SetDtw Data Transfer Width
func (r *RegisterProtctrlType) SetDtw(value RegisterProtctrlFieldDtwEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldDtwMask)|(uint32(value)<<RegisterProtctrlFieldDtwShift))
}

type RegisterProtctrlFieldD3cdEnumType bool

const (
	// RegisterProtctrlFieldD3cdEnumD3cd_0 DATA3 does not monitor Card Insertion
	RegisterProtctrlFieldD3cdEnumD3cd_0 RegisterProtctrlFieldD3cdEnumType = false

	// RegisterProtctrlFieldD3cdEnumD3cd_1 DATA3 as Card Detection Pin
	RegisterProtctrlFieldD3cdEnumD3cd_1 RegisterProtctrlFieldD3cdEnumType = true

	RegisterProtctrlFieldD3cdShift = 3
	RegisterProtctrlFieldD3cdMask  = 0x8
)

// GetD3cd DATA3 as Card Detection Pin
func (r *RegisterProtctrlType) GetD3cd() RegisterProtctrlFieldD3cdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldD3cdMask) != 0
}

// SetD3cd DATA3 as Card Detection Pin
func (r *RegisterProtctrlType) SetD3cd(value RegisterProtctrlFieldD3cdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldD3cdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldD3cdMask)
	}
}

type RegisterProtctrlFieldEmodeEnumType uint8

const (
	// RegisterProtctrlFieldEmodeEnumEmode_0 Big Endian Mode
	RegisterProtctrlFieldEmodeEnumEmode_0 RegisterProtctrlFieldEmodeEnumType = 0x0

	// RegisterProtctrlFieldEmodeEnumEmode_1 Half Word Big Endian Mode
	RegisterProtctrlFieldEmodeEnumEmode_1 RegisterProtctrlFieldEmodeEnumType = 0x1

	// RegisterProtctrlFieldEmodeEnumEmode_2 Little Endian Mode
	RegisterProtctrlFieldEmodeEnumEmode_2 RegisterProtctrlFieldEmodeEnumType = 0x2

	RegisterProtctrlFieldEmodeShift = 4
	RegisterProtctrlFieldEmodeMask  = 0x30
)

// GetEmode Endian Mode
func (r *RegisterProtctrlType) GetEmode() RegisterProtctrlFieldEmodeEnumType {
	return RegisterProtctrlFieldEmodeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldEmodeMask) >> RegisterProtctrlFieldEmodeShift)
}

// SetEmode Endian Mode
func (r *RegisterProtctrlType) SetEmode(value RegisterProtctrlFieldEmodeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldEmodeMask)|(uint32(value)<<RegisterProtctrlFieldEmodeShift))
}

type RegisterProtctrlFieldCdtlEnumType bool

const (
	// RegisterProtctrlFieldCdtlEnumCdtl_0 Card Detect Test Level is 0, no card inserted
	RegisterProtctrlFieldCdtlEnumCdtl_0 RegisterProtctrlFieldCdtlEnumType = false

	// RegisterProtctrlFieldCdtlEnumCdtl_1 Card Detect Test Level is 1, card inserted
	RegisterProtctrlFieldCdtlEnumCdtl_1 RegisterProtctrlFieldCdtlEnumType = true

	RegisterProtctrlFieldCdtlShift = 6
	RegisterProtctrlFieldCdtlMask  = 0x40
)

// GetCdtl Card Detect Test Level
func (r *RegisterProtctrlType) GetCdtl() RegisterProtctrlFieldCdtlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldCdtlMask) != 0
}

// SetCdtl Card Detect Test Level
func (r *RegisterProtctrlType) SetCdtl(value RegisterProtctrlFieldCdtlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldCdtlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldCdtlMask)
	}
}

type RegisterProtctrlFieldCdssEnumType bool

const (
	// RegisterProtctrlFieldCdssEnumCdss_0 Card Detection Level is selected (for normal purpose).
	RegisterProtctrlFieldCdssEnumCdss_0 RegisterProtctrlFieldCdssEnumType = false

	// RegisterProtctrlFieldCdssEnumCdss_1 Card Detection Test Level is selected (for test purpose).
	RegisterProtctrlFieldCdssEnumCdss_1 RegisterProtctrlFieldCdssEnumType = true

	RegisterProtctrlFieldCdssShift = 7
	RegisterProtctrlFieldCdssMask  = 0x80
)

// GetCdss Card Detect Signal Selection
func (r *RegisterProtctrlType) GetCdss() RegisterProtctrlFieldCdssEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldCdssMask) != 0
}

// SetCdss Card Detect Signal Selection
func (r *RegisterProtctrlType) SetCdss(value RegisterProtctrlFieldCdssEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldCdssMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldCdssMask)
	}
}

type RegisterProtctrlFieldDmaselEnumType uint8

const (
	// RegisterProtctrlFieldDmaselEnumDmasel_0 No DMA or Simple DMA is selected
	RegisterProtctrlFieldDmaselEnumDmasel_0 RegisterProtctrlFieldDmaselEnumType = 0x0

	// RegisterProtctrlFieldDmaselEnumDmasel_1 ADMA1 is selected
	RegisterProtctrlFieldDmaselEnumDmasel_1 RegisterProtctrlFieldDmaselEnumType = 0x1

	// RegisterProtctrlFieldDmaselEnumDmasel_2 ADMA2 is selected
	RegisterProtctrlFieldDmaselEnumDmasel_2 RegisterProtctrlFieldDmaselEnumType = 0x2

	RegisterProtctrlFieldDmaselShift = 8
	RegisterProtctrlFieldDmaselMask  = 0x300
)

// GetDmasel DMA Select
func (r *RegisterProtctrlType) GetDmasel() RegisterProtctrlFieldDmaselEnumType {
	return RegisterProtctrlFieldDmaselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldDmaselMask) >> RegisterProtctrlFieldDmaselShift)
}

// SetDmasel DMA Select
func (r *RegisterProtctrlType) SetDmasel(value RegisterProtctrlFieldDmaselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldDmaselMask)|(uint32(value)<<RegisterProtctrlFieldDmaselShift))
}

type RegisterProtctrlFieldSabgreqEnumType bool

const (
	// RegisterProtctrlFieldSabgreqEnumSabgreq_0 Transfer
	RegisterProtctrlFieldSabgreqEnumSabgreq_0 RegisterProtctrlFieldSabgreqEnumType = false

	// RegisterProtctrlFieldSabgreqEnumSabgreq_1 Stop
	RegisterProtctrlFieldSabgreqEnumSabgreq_1 RegisterProtctrlFieldSabgreqEnumType = true

	RegisterProtctrlFieldSabgreqShift = 16
	RegisterProtctrlFieldSabgreqMask  = 0x10000
)

// GetSabgreq Stop At Block Gap Request
func (r *RegisterProtctrlType) GetSabgreq() RegisterProtctrlFieldSabgreqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldSabgreqMask) != 0
}

// SetSabgreq Stop At Block Gap Request
func (r *RegisterProtctrlType) SetSabgreq(value RegisterProtctrlFieldSabgreqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldSabgreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldSabgreqMask)
	}
}

type RegisterProtctrlFieldCreqEnumType bool

const (
	// RegisterProtctrlFieldCreqEnumCreq_0 No effect
	RegisterProtctrlFieldCreqEnumCreq_0 RegisterProtctrlFieldCreqEnumType = false

	// RegisterProtctrlFieldCreqEnumCreq_1 Restart
	RegisterProtctrlFieldCreqEnumCreq_1 RegisterProtctrlFieldCreqEnumType = true

	RegisterProtctrlFieldCreqShift = 17
	RegisterProtctrlFieldCreqMask  = 0x20000
)

// GetCreq Continue Request
func (r *RegisterProtctrlType) GetCreq() RegisterProtctrlFieldCreqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldCreqMask) != 0
}

// SetCreq Continue Request
func (r *RegisterProtctrlType) SetCreq(value RegisterProtctrlFieldCreqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldCreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldCreqMask)
	}
}

type RegisterProtctrlFieldRwctlEnumType bool

const (
	// RegisterProtctrlFieldRwctlEnumRwctl_0 Disable Read Wait Control, and stop SD Clock at block gap when SABGREQ bit is set
	RegisterProtctrlFieldRwctlEnumRwctl_0 RegisterProtctrlFieldRwctlEnumType = false

	// RegisterProtctrlFieldRwctlEnumRwctl_1 Enable Read Wait Control, and assert Read Wait without stopping SD Clock at block gap when SABGREQ bit is set
	RegisterProtctrlFieldRwctlEnumRwctl_1 RegisterProtctrlFieldRwctlEnumType = true

	RegisterProtctrlFieldRwctlShift = 18
	RegisterProtctrlFieldRwctlMask  = 0x40000
)

// GetRwctl Read Wait Control
func (r *RegisterProtctrlType) GetRwctl() RegisterProtctrlFieldRwctlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldRwctlMask) != 0
}

// SetRwctl Read Wait Control
func (r *RegisterProtctrlType) SetRwctl(value RegisterProtctrlFieldRwctlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldRwctlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldRwctlMask)
	}
}

type RegisterProtctrlFieldIabgEnumType bool

const (
	// RegisterProtctrlFieldIabgEnumIabg_0 Disabled
	RegisterProtctrlFieldIabgEnumIabg_0 RegisterProtctrlFieldIabgEnumType = false

	// RegisterProtctrlFieldIabgEnumIabg_1 Enabled
	RegisterProtctrlFieldIabgEnumIabg_1 RegisterProtctrlFieldIabgEnumType = true

	RegisterProtctrlFieldIabgShift = 19
	RegisterProtctrlFieldIabgMask  = 0x80000
)

// GetIabg Interrupt At Block Gap
func (r *RegisterProtctrlType) GetIabg() RegisterProtctrlFieldIabgEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldIabgMask) != 0
}

// SetIabg Interrupt At Block Gap
func (r *RegisterProtctrlType) SetIabg(value RegisterProtctrlFieldIabgEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldIabgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldIabgMask)
	}
}

const (
	RegisterProtctrlFieldRddoneno8clkShift = 20
	RegisterProtctrlFieldRddoneno8clkMask  = 0x100000
)

// GetRddoneno8clk RD_DONE_NO_8CLK
func (r *RegisterProtctrlType) GetRddoneno8clk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldRddoneno8clkMask) != 0
}

// SetRddoneno8clk RD_DONE_NO_8CLK
func (r *RegisterProtctrlType) SetRddoneno8clk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldRddoneno8clkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldRddoneno8clkMask)
	}
}

type RegisterProtctrlFieldWecintEnumType bool

const (
	// RegisterProtctrlFieldWecintEnumWecint_0 Disable
	RegisterProtctrlFieldWecintEnumWecint_0 RegisterProtctrlFieldWecintEnumType = false

	// RegisterProtctrlFieldWecintEnumWecint_1 Enable
	RegisterProtctrlFieldWecintEnumWecint_1 RegisterProtctrlFieldWecintEnumType = true

	RegisterProtctrlFieldWecintShift = 24
	RegisterProtctrlFieldWecintMask  = 0x1000000
)

// GetWecint Wakeup Event Enable On Card Interrupt
func (r *RegisterProtctrlType) GetWecint() RegisterProtctrlFieldWecintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldWecintMask) != 0
}

// SetWecint Wakeup Event Enable On Card Interrupt
func (r *RegisterProtctrlType) SetWecint(value RegisterProtctrlFieldWecintEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldWecintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldWecintMask)
	}
}

type RegisterProtctrlFieldWecinsEnumType bool

const (
	// RegisterProtctrlFieldWecinsEnumWecins_0 Disable
	RegisterProtctrlFieldWecinsEnumWecins_0 RegisterProtctrlFieldWecinsEnumType = false

	// RegisterProtctrlFieldWecinsEnumWecins_1 Enable
	RegisterProtctrlFieldWecinsEnumWecins_1 RegisterProtctrlFieldWecinsEnumType = true

	RegisterProtctrlFieldWecinsShift = 25
	RegisterProtctrlFieldWecinsMask  = 0x2000000
)

// GetWecins Wakeup Event Enable On SD Card Insertion
func (r *RegisterProtctrlType) GetWecins() RegisterProtctrlFieldWecinsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldWecinsMask) != 0
}

// SetWecins Wakeup Event Enable On SD Card Insertion
func (r *RegisterProtctrlType) SetWecins(value RegisterProtctrlFieldWecinsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldWecinsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldWecinsMask)
	}
}

type RegisterProtctrlFieldWecrmEnumType bool

const (
	// RegisterProtctrlFieldWecrmEnumWecrm_0 Disable
	RegisterProtctrlFieldWecrmEnumWecrm_0 RegisterProtctrlFieldWecrmEnumType = false

	// RegisterProtctrlFieldWecrmEnumWecrm_1 Enable
	RegisterProtctrlFieldWecrmEnumWecrm_1 RegisterProtctrlFieldWecrmEnumType = true

	RegisterProtctrlFieldWecrmShift = 26
	RegisterProtctrlFieldWecrmMask  = 0x4000000
)

// GetWecrm Wakeup Event Enable On SD Card Removal
func (r *RegisterProtctrlType) GetWecrm() RegisterProtctrlFieldWecrmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldWecrmMask) != 0
}

// SetWecrm Wakeup Event Enable On SD Card Removal
func (r *RegisterProtctrlType) SetWecrm(value RegisterProtctrlFieldWecrmEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldWecrmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldWecrmMask)
	}
}

const (
	RegisterProtctrlFieldBurstlenenShift = 27
	RegisterProtctrlFieldBurstlenenMask  = 0x38000000
)

// GetBurstlenen BURST length enable for INCR, INCR4 / INCR8 / INCR16, INCR4-WRAP / INCR8-WRAP / INCR16-WRAP
func (r *RegisterProtctrlType) GetBurstlenen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldBurstlenenMask) >> RegisterProtctrlFieldBurstlenenShift)
}

// SetBurstlenen BURST length enable for INCR, INCR4 / INCR8 / INCR16, INCR4-WRAP / INCR8-WRAP / INCR16-WRAP
func (r *RegisterProtctrlType) SetBurstlenen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldBurstlenenMask)|(uint32(value)<<RegisterProtctrlFieldBurstlenenShift))
}

type RegisterProtctrlFieldNon_exact_blk_rdEnumType bool

const (
	// RegisterProtctrlFieldNonexactblkrdEnumNon_exact_blk_rd_0 The block read is exact block read. Host driver doesn't need to issue abort command to terminate this multi-block read.
	RegisterProtctrlFieldNonexactblkrdEnumNon_exact_blk_rd_0 RegisterProtctrlFieldNon_exact_blk_rdEnumType = false

	// RegisterProtctrlFieldNonexactblkrdEnumNon_exact_blk_rd_1 The block read is non-exact block read. Host driver needs to issue abort command to terminate this multi-block read.
	RegisterProtctrlFieldNonexactblkrdEnumNon_exact_blk_rd_1 RegisterProtctrlFieldNon_exact_blk_rdEnumType = true

	RegisterProtctrlFieldNonexactblkrdShift = 30
	RegisterProtctrlFieldNonexactblkrdMask  = 0x40000000
)

// GetNonexactblkrd NON_EXACT_BLK_RD
func (r *RegisterProtctrlType) GetNonexactblkrd() RegisterProtctrlFieldNon_exact_blk_rdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtctrlFieldNonexactblkrdMask) != 0
}

// SetNonexactblkrd NON_EXACT_BLK_RD
func (r *RegisterProtctrlType) SetNonexactblkrd(value RegisterProtctrlFieldNon_exact_blk_rdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtctrlFieldNonexactblkrdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtctrlFieldNonexactblkrdMask)
	}
}

// RegisterSysctrlType System Control
type RegisterSysctrlType uint32

func (r *RegisterSysctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSysctrlFieldDvsEnumType uint8

const (
	// RegisterSysctrlFieldDvsEnumDvs_0 Divide-by-1
	RegisterSysctrlFieldDvsEnumDvs_0 RegisterSysctrlFieldDvsEnumType = 0x0

	// RegisterSysctrlFieldDvsEnumDvs_1 Divide-by-2
	RegisterSysctrlFieldDvsEnumDvs_1 RegisterSysctrlFieldDvsEnumType = 0x1

	// RegisterSysctrlFieldDvsEnumDvs_14 Divide-by-15
	RegisterSysctrlFieldDvsEnumDvs_14 RegisterSysctrlFieldDvsEnumType = 0xe

	// RegisterSysctrlFieldDvsEnumDvs_15 Divide-by-16
	RegisterSysctrlFieldDvsEnumDvs_15 RegisterSysctrlFieldDvsEnumType = 0xf

	RegisterSysctrlFieldDvsShift = 4
	RegisterSysctrlFieldDvsMask  = 0xf0
)

// GetDvs Divisor
func (r *RegisterSysctrlType) GetDvs() RegisterSysctrlFieldDvsEnumType {
	return RegisterSysctrlFieldDvsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldDvsMask) >> RegisterSysctrlFieldDvsShift)
}

// SetDvs Divisor
func (r *RegisterSysctrlType) SetDvs(value RegisterSysctrlFieldDvsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldDvsMask)|(uint32(value)<<RegisterSysctrlFieldDvsShift))
}

const (
	RegisterSysctrlFieldSdclkfsShift = 8
	RegisterSysctrlFieldSdclkfsMask  = 0xff00
)

// GetSdclkfs SDCLK Frequency Select
func (r *RegisterSysctrlType) GetSdclkfs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldSdclkfsMask) >> RegisterSysctrlFieldSdclkfsShift)
}

// SetSdclkfs SDCLK Frequency Select
func (r *RegisterSysctrlType) SetSdclkfs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldSdclkfsMask)|(uint32(value)<<RegisterSysctrlFieldSdclkfsShift))
}

type RegisterSysctrlFieldDtocvEnumType uint8

const (
	// RegisterSysctrlFieldDtocvEnumDtocv_0 SDCLK x 2 14
	RegisterSysctrlFieldDtocvEnumDtocv_0 RegisterSysctrlFieldDtocvEnumType = 0x0

	// RegisterSysctrlFieldDtocvEnumDtocv_1 SDCLK x 2 15
	RegisterSysctrlFieldDtocvEnumDtocv_1 RegisterSysctrlFieldDtocvEnumType = 0x1

	// RegisterSysctrlFieldDtocvEnumDtocv_13 SDCLK x 2 27
	RegisterSysctrlFieldDtocvEnumDtocv_13 RegisterSysctrlFieldDtocvEnumType = 0xd

	// RegisterSysctrlFieldDtocvEnumDtocv_14 SDCLK x 2 28
	RegisterSysctrlFieldDtocvEnumDtocv_14 RegisterSysctrlFieldDtocvEnumType = 0xe

	// RegisterSysctrlFieldDtocvEnumDtocv_15 SDCLK x 2 29
	RegisterSysctrlFieldDtocvEnumDtocv_15 RegisterSysctrlFieldDtocvEnumType = 0xf

	RegisterSysctrlFieldDtocvShift = 16
	RegisterSysctrlFieldDtocvMask  = 0xf0000
)

// GetDtocv Data Timeout Counter Value
func (r *RegisterSysctrlType) GetDtocv() RegisterSysctrlFieldDtocvEnumType {
	return RegisterSysctrlFieldDtocvEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldDtocvMask) >> RegisterSysctrlFieldDtocvShift)
}

// SetDtocv Data Timeout Counter Value
func (r *RegisterSysctrlType) SetDtocv(value RegisterSysctrlFieldDtocvEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldDtocvMask)|(uint32(value)<<RegisterSysctrlFieldDtocvShift))
}

const (
	RegisterSysctrlFieldIpprstnShift = 23
	RegisterSysctrlFieldIpprstnMask  = 0x800000
)

// GetIpprstn IPP_RST_N
func (r *RegisterSysctrlType) GetIpprstn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldIpprstnMask) != 0
}

// SetIpprstn IPP_RST_N
func (r *RegisterSysctrlType) SetIpprstn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldIpprstnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldIpprstnMask)
	}
}

type RegisterSysctrlFieldRstaEnumType bool

const (
	// RegisterSysctrlFieldRstaEnumRsta_0 No Reset
	RegisterSysctrlFieldRstaEnumRsta_0 RegisterSysctrlFieldRstaEnumType = false

	// RegisterSysctrlFieldRstaEnumRsta_1 Reset
	RegisterSysctrlFieldRstaEnumRsta_1 RegisterSysctrlFieldRstaEnumType = true

	RegisterSysctrlFieldRstaShift = 24
	RegisterSysctrlFieldRstaMask  = 0x1000000
)

// GetRsta Software Reset For ALL
func (r *RegisterSysctrlType) GetRsta() RegisterSysctrlFieldRstaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldRstaMask) != 0
}

// SetRsta Software Reset For ALL
func (r *RegisterSysctrlType) SetRsta(value RegisterSysctrlFieldRstaEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldRstaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldRstaMask)
	}
}

type RegisterSysctrlFieldRstcEnumType bool

const (
	// RegisterSysctrlFieldRstcEnumRstc_0 No Reset
	RegisterSysctrlFieldRstcEnumRstc_0 RegisterSysctrlFieldRstcEnumType = false

	// RegisterSysctrlFieldRstcEnumRstc_1 Reset
	RegisterSysctrlFieldRstcEnumRstc_1 RegisterSysctrlFieldRstcEnumType = true

	RegisterSysctrlFieldRstcShift = 25
	RegisterSysctrlFieldRstcMask  = 0x2000000
)

// GetRstc Software Reset For CMD Line
func (r *RegisterSysctrlType) GetRstc() RegisterSysctrlFieldRstcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldRstcMask) != 0
}

// SetRstc Software Reset For CMD Line
func (r *RegisterSysctrlType) SetRstc(value RegisterSysctrlFieldRstcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldRstcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldRstcMask)
	}
}

type RegisterSysctrlFieldRstdEnumType bool

const (
	// RegisterSysctrlFieldRstdEnumRstd_0 No Reset
	RegisterSysctrlFieldRstdEnumRstd_0 RegisterSysctrlFieldRstdEnumType = false

	// RegisterSysctrlFieldRstdEnumRstd_1 Reset
	RegisterSysctrlFieldRstdEnumRstd_1 RegisterSysctrlFieldRstdEnumType = true

	RegisterSysctrlFieldRstdShift = 26
	RegisterSysctrlFieldRstdMask  = 0x4000000
)

// GetRstd Software Reset For DATA Line
func (r *RegisterSysctrlType) GetRstd() RegisterSysctrlFieldRstdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldRstdMask) != 0
}

// SetRstd Software Reset For DATA Line
func (r *RegisterSysctrlType) SetRstd(value RegisterSysctrlFieldRstdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldRstdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldRstdMask)
	}
}

const (
	RegisterSysctrlFieldInitaShift = 27
	RegisterSysctrlFieldInitaMask  = 0x8000000
)

// GetInita Initialization Active
func (r *RegisterSysctrlType) GetInita() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldInitaMask) != 0
}

// SetInita Initialization Active
func (r *RegisterSysctrlType) SetInita(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldInitaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldInitaMask)
	}
}

const (
	RegisterSysctrlFieldRsttShift = 28
	RegisterSysctrlFieldRsttMask  = 0x10000000
)

// GetRstt Reset Tuning
func (r *RegisterSysctrlType) GetRstt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysctrlFieldRsttMask) != 0
}

// SetRstt Reset Tuning
func (r *RegisterSysctrlType) SetRstt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysctrlFieldRsttMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysctrlFieldRsttMask)
	}
}

// RegisterIntstatusType Interrupt Status
type RegisterIntstatusType uint32

func (r *RegisterIntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntstatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntstatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatusFieldCcEnumType bool

const (
	// RegisterIntstatusFieldCcEnumCc_0 Command not complete
	RegisterIntstatusFieldCcEnumCc_0 RegisterIntstatusFieldCcEnumType = false

	// RegisterIntstatusFieldCcEnumCc_1 Command complete
	RegisterIntstatusFieldCcEnumCc_1 RegisterIntstatusFieldCcEnumType = true

	RegisterIntstatusFieldCcShift = 0
	RegisterIntstatusFieldCcMask  = 0x1
)

// GetCc Command Complete
func (r *RegisterIntstatusType) GetCc() RegisterIntstatusFieldCcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCcMask) != 0
}

// ClearCc Command Complete
//
// ClearCc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCcMask)
}

type RegisterIntstatusFieldTcEnumType bool

const (
	// RegisterIntstatusFieldTcEnumTc_0 Transfer not complete
	RegisterIntstatusFieldTcEnumTc_0 RegisterIntstatusFieldTcEnumType = false

	// RegisterIntstatusFieldTcEnumTc_1 Transfer complete
	RegisterIntstatusFieldTcEnumTc_1 RegisterIntstatusFieldTcEnumType = true

	RegisterIntstatusFieldTcShift = 1
	RegisterIntstatusFieldTcMask  = 0x2
)

// GetTc Transfer Complete
func (r *RegisterIntstatusType) GetTc() RegisterIntstatusFieldTcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTcMask) != 0
}

// ClearTc Transfer Complete
//
// ClearTc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearTc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldTcMask)
}

type RegisterIntstatusFieldBgeEnumType bool

const (
	// RegisterIntstatusFieldBgeEnumBge_0 No block gap event
	RegisterIntstatusFieldBgeEnumBge_0 RegisterIntstatusFieldBgeEnumType = false

	// RegisterIntstatusFieldBgeEnumBge_1 Transaction stopped at block gap
	RegisterIntstatusFieldBgeEnumBge_1 RegisterIntstatusFieldBgeEnumType = true

	RegisterIntstatusFieldBgeShift = 2
	RegisterIntstatusFieldBgeMask  = 0x4
)

// GetBge Block Gap Event
func (r *RegisterIntstatusType) GetBge() RegisterIntstatusFieldBgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldBgeMask) != 0
}

// ClearBge Block Gap Event
//
// ClearBge clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearBge() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldBgeMask)
}

type RegisterIntstatusFieldDintEnumType bool

const (
	// RegisterIntstatusFieldDintEnumDint_0 No DMA Interrupt
	RegisterIntstatusFieldDintEnumDint_0 RegisterIntstatusFieldDintEnumType = false

	// RegisterIntstatusFieldDintEnumDint_1 DMA Interrupt is generated
	RegisterIntstatusFieldDintEnumDint_1 RegisterIntstatusFieldDintEnumType = true

	RegisterIntstatusFieldDintShift = 3
	RegisterIntstatusFieldDintMask  = 0x8
)

// GetDint DMA Interrupt
func (r *RegisterIntstatusType) GetDint() RegisterIntstatusFieldDintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDintMask) != 0
}

// ClearDint DMA Interrupt
//
// ClearDint clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDint() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDintMask)
}

type RegisterIntstatusFieldBwrEnumType bool

const (
	// RegisterIntstatusFieldBwrEnumBwr_0 Not ready to write buffer
	RegisterIntstatusFieldBwrEnumBwr_0 RegisterIntstatusFieldBwrEnumType = false

	// RegisterIntstatusFieldBwrEnumBwr_1 Ready to write buffer:
	RegisterIntstatusFieldBwrEnumBwr_1 RegisterIntstatusFieldBwrEnumType = true

	RegisterIntstatusFieldBwrShift = 4
	RegisterIntstatusFieldBwrMask  = 0x10
)

// GetBwr Buffer Write Ready
func (r *RegisterIntstatusType) GetBwr() RegisterIntstatusFieldBwrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldBwrMask) != 0
}

// ClearBwr Buffer Write Ready
//
// ClearBwr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearBwr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldBwrMask)
}

type RegisterIntstatusFieldBrrEnumType bool

const (
	// RegisterIntstatusFieldBrrEnumBrr_0 Not ready to read buffer
	RegisterIntstatusFieldBrrEnumBrr_0 RegisterIntstatusFieldBrrEnumType = false

	// RegisterIntstatusFieldBrrEnumBrr_1 Ready to read buffer
	RegisterIntstatusFieldBrrEnumBrr_1 RegisterIntstatusFieldBrrEnumType = true

	RegisterIntstatusFieldBrrShift = 5
	RegisterIntstatusFieldBrrMask  = 0x20
)

// GetBrr Buffer Read Ready
func (r *RegisterIntstatusType) GetBrr() RegisterIntstatusFieldBrrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldBrrMask) != 0
}

// ClearBrr Buffer Read Ready
//
// ClearBrr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearBrr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldBrrMask)
}

type RegisterIntstatusFieldCinsEnumType bool

const (
	// RegisterIntstatusFieldCinsEnumCins_0 Card state unstable or removed
	RegisterIntstatusFieldCinsEnumCins_0 RegisterIntstatusFieldCinsEnumType = false

	// RegisterIntstatusFieldCinsEnumCins_1 Card inserted
	RegisterIntstatusFieldCinsEnumCins_1 RegisterIntstatusFieldCinsEnumType = true

	RegisterIntstatusFieldCinsShift = 6
	RegisterIntstatusFieldCinsMask  = 0x40
)

// GetCins Card Insertion
func (r *RegisterIntstatusType) GetCins() RegisterIntstatusFieldCinsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCinsMask) != 0
}

// ClearCins Card Insertion
//
// ClearCins clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCins() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCinsMask)
}

type RegisterIntstatusFieldCrmEnumType bool

const (
	// RegisterIntstatusFieldCrmEnumCrm_0 Card state unstable or inserted
	RegisterIntstatusFieldCrmEnumCrm_0 RegisterIntstatusFieldCrmEnumType = false

	// RegisterIntstatusFieldCrmEnumCrm_1 Card removed
	RegisterIntstatusFieldCrmEnumCrm_1 RegisterIntstatusFieldCrmEnumType = true

	RegisterIntstatusFieldCrmShift = 7
	RegisterIntstatusFieldCrmMask  = 0x80
)

// GetCrm Card Removal
func (r *RegisterIntstatusType) GetCrm() RegisterIntstatusFieldCrmEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCrmMask) != 0
}

// ClearCrm Card Removal
//
// ClearCrm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCrm() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCrmMask)
}

type RegisterIntstatusFieldCintEnumType bool

const (
	// RegisterIntstatusFieldCintEnumCint_0 No Card Interrupt
	RegisterIntstatusFieldCintEnumCint_0 RegisterIntstatusFieldCintEnumType = false

	// RegisterIntstatusFieldCintEnumCint_1 Generate Card Interrupt
	RegisterIntstatusFieldCintEnumCint_1 RegisterIntstatusFieldCintEnumType = true

	RegisterIntstatusFieldCintShift = 8
	RegisterIntstatusFieldCintMask  = 0x100
)

// GetCint Card Interrupt
func (r *RegisterIntstatusType) GetCint() RegisterIntstatusFieldCintEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCintMask) != 0
}

// ClearCint Card Interrupt
//
// ClearCint clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCint() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCintMask)
}

type RegisterIntstatusFieldRteEnumType bool

const (
	// RegisterIntstatusFieldRteEnumRte_0 Re-Tuning is not required
	RegisterIntstatusFieldRteEnumRte_0 RegisterIntstatusFieldRteEnumType = false

	// RegisterIntstatusFieldRteEnumRte_1 Re-Tuning should be performed
	RegisterIntstatusFieldRteEnumRte_1 RegisterIntstatusFieldRteEnumType = true

	RegisterIntstatusFieldRteShift = 12
	RegisterIntstatusFieldRteMask  = 0x1000
)

// GetRte Re-Tuning Event: (only for SD3.0 SDR104 mode and EMMC HS200 mode)
func (r *RegisterIntstatusType) GetRte() RegisterIntstatusFieldRteEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldRteMask) != 0
}

// ClearRte Re-Tuning Event: (only for SD3.0 SDR104 mode and EMMC HS200 mode)
//
// ClearRte clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearRte() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldRteMask)
}

const (
	RegisterIntstatusFieldTpShift = 14
	RegisterIntstatusFieldTpMask  = 0x4000
)

// GetTp Tuning Pass:(only for SD3.0 SDR104 mode and EMMC HS200 mode)
func (r *RegisterIntstatusType) GetTp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTpMask) != 0
}

// ClearTp Tuning Pass:(only for SD3.0 SDR104 mode and EMMC HS200 mode)
//
// ClearTp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearTp() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldTpMask)
}

type RegisterIntstatusFieldCtoeEnumType bool

const (
	// RegisterIntstatusFieldCtoeEnumCtoe_0 No Error
	RegisterIntstatusFieldCtoeEnumCtoe_0 RegisterIntstatusFieldCtoeEnumType = false

	// RegisterIntstatusFieldCtoeEnumCtoe_1 Time out
	RegisterIntstatusFieldCtoeEnumCtoe_1 RegisterIntstatusFieldCtoeEnumType = true

	RegisterIntstatusFieldCtoeShift = 16
	RegisterIntstatusFieldCtoeMask  = 0x10000
)

// GetCtoe Command Timeout Error
func (r *RegisterIntstatusType) GetCtoe() RegisterIntstatusFieldCtoeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCtoeMask) != 0
}

// ClearCtoe Command Timeout Error
//
// ClearCtoe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCtoe() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCtoeMask)
}

type RegisterIntstatusFieldCceEnumType bool

const (
	// RegisterIntstatusFieldCceEnumCce_0 No Error
	RegisterIntstatusFieldCceEnumCce_0 RegisterIntstatusFieldCceEnumType = false

	// RegisterIntstatusFieldCceEnumCce_1 CRC Error Generated.
	RegisterIntstatusFieldCceEnumCce_1 RegisterIntstatusFieldCceEnumType = true

	RegisterIntstatusFieldCceShift = 17
	RegisterIntstatusFieldCceMask  = 0x20000
)

// GetCce Command CRC Error
func (r *RegisterIntstatusType) GetCce() RegisterIntstatusFieldCceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCceMask) != 0
}

// ClearCce Command CRC Error
//
// ClearCce clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCce() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCceMask)
}

type RegisterIntstatusFieldCebeEnumType bool

const (
	// RegisterIntstatusFieldCebeEnumCebe_0 No Error
	RegisterIntstatusFieldCebeEnumCebe_0 RegisterIntstatusFieldCebeEnumType = false

	// RegisterIntstatusFieldCebeEnumCebe_1 End Bit Error Generated
	RegisterIntstatusFieldCebeEnumCebe_1 RegisterIntstatusFieldCebeEnumType = true

	RegisterIntstatusFieldCebeShift = 18
	RegisterIntstatusFieldCebeMask  = 0x40000
)

// GetCebe Command End Bit Error
func (r *RegisterIntstatusType) GetCebe() RegisterIntstatusFieldCebeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCebeMask) != 0
}

// ClearCebe Command End Bit Error
//
// ClearCebe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCebe() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCebeMask)
}

type RegisterIntstatusFieldCieEnumType bool

const (
	// RegisterIntstatusFieldCieEnumCie_0 No Error
	RegisterIntstatusFieldCieEnumCie_0 RegisterIntstatusFieldCieEnumType = false

	// RegisterIntstatusFieldCieEnumCie_1 Error
	RegisterIntstatusFieldCieEnumCie_1 RegisterIntstatusFieldCieEnumType = true

	RegisterIntstatusFieldCieShift = 19
	RegisterIntstatusFieldCieMask  = 0x80000
)

// GetCie Command Index Error
func (r *RegisterIntstatusType) GetCie() RegisterIntstatusFieldCieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldCieMask) != 0
}

// ClearCie Command Index Error
//
// ClearCie clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearCie() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldCieMask)
}

type RegisterIntstatusFieldDtoeEnumType bool

const (
	// RegisterIntstatusFieldDtoeEnumDtoe_0 No Error
	RegisterIntstatusFieldDtoeEnumDtoe_0 RegisterIntstatusFieldDtoeEnumType = false

	// RegisterIntstatusFieldDtoeEnumDtoe_1 Time out
	RegisterIntstatusFieldDtoeEnumDtoe_1 RegisterIntstatusFieldDtoeEnumType = true

	RegisterIntstatusFieldDtoeShift = 20
	RegisterIntstatusFieldDtoeMask  = 0x100000
)

// GetDtoe Data Timeout Error
func (r *RegisterIntstatusType) GetDtoe() RegisterIntstatusFieldDtoeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDtoeMask) != 0
}

// ClearDtoe Data Timeout Error
//
// ClearDtoe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDtoe() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDtoeMask)
}

type RegisterIntstatusFieldDceEnumType bool

const (
	// RegisterIntstatusFieldDceEnumDce_0 No Error
	RegisterIntstatusFieldDceEnumDce_0 RegisterIntstatusFieldDceEnumType = false

	// RegisterIntstatusFieldDceEnumDce_1 Error
	RegisterIntstatusFieldDceEnumDce_1 RegisterIntstatusFieldDceEnumType = true

	RegisterIntstatusFieldDceShift = 21
	RegisterIntstatusFieldDceMask  = 0x200000
)

// GetDce Data CRC Error
func (r *RegisterIntstatusType) GetDce() RegisterIntstatusFieldDceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDceMask) != 0
}

// ClearDce Data CRC Error
//
// ClearDce clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDce() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDceMask)
}

type RegisterIntstatusFieldDebeEnumType bool

const (
	// RegisterIntstatusFieldDebeEnumDebe_0 No Error
	RegisterIntstatusFieldDebeEnumDebe_0 RegisterIntstatusFieldDebeEnumType = false

	// RegisterIntstatusFieldDebeEnumDebe_1 Error
	RegisterIntstatusFieldDebeEnumDebe_1 RegisterIntstatusFieldDebeEnumType = true

	RegisterIntstatusFieldDebeShift = 22
	RegisterIntstatusFieldDebeMask  = 0x400000
)

// GetDebe Data End Bit Error
func (r *RegisterIntstatusType) GetDebe() RegisterIntstatusFieldDebeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDebeMask) != 0
}

// ClearDebe Data End Bit Error
//
// ClearDebe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDebe() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDebeMask)
}

type RegisterIntstatusFieldAc12eEnumType bool

const (
	// RegisterIntstatusFieldAc12eEnumAc12e_0 No Error
	RegisterIntstatusFieldAc12eEnumAc12e_0 RegisterIntstatusFieldAc12eEnumType = false

	// RegisterIntstatusFieldAc12eEnumAc12e_1 Error
	RegisterIntstatusFieldAc12eEnumAc12e_1 RegisterIntstatusFieldAc12eEnumType = true

	RegisterIntstatusFieldAc12eShift = 24
	RegisterIntstatusFieldAc12eMask  = 0x1000000
)

// GetAc12e Auto CMD12 Error
func (r *RegisterIntstatusType) GetAc12e() RegisterIntstatusFieldAc12eEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldAc12eMask) != 0
}

// ClearAc12e Auto CMD12 Error
//
// ClearAc12e clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearAc12e() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldAc12eMask)
}

const (
	RegisterIntstatusFieldTneShift = 26
	RegisterIntstatusFieldTneMask  = 0x4000000
)

// GetTne Tuning Error: (only for SD3.0 SDR104 mode and EMMC HS200 mode)
func (r *RegisterIntstatusType) GetTne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldTneMask) != 0
}

// ClearTne Tuning Error: (only for SD3.0 SDR104 mode and EMMC HS200 mode)
//
// ClearTne clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearTne() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldTneMask)
}

type RegisterIntstatusFieldDmaeEnumType bool

const (
	// RegisterIntstatusFieldDmaeEnumDmae_0 No Error
	RegisterIntstatusFieldDmaeEnumDmae_0 RegisterIntstatusFieldDmaeEnumType = false

	// RegisterIntstatusFieldDmaeEnumDmae_1 Error
	RegisterIntstatusFieldDmaeEnumDmae_1 RegisterIntstatusFieldDmaeEnumType = true

	RegisterIntstatusFieldDmaeShift = 28
	RegisterIntstatusFieldDmaeMask  = 0x10000000
)

// GetDmae DMA Error
func (r *RegisterIntstatusType) GetDmae() RegisterIntstatusFieldDmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusFieldDmaeMask) != 0
}

// ClearDmae DMA Error
//
// ClearDmae clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntstatusType) ClearDmae() {
	volatile.StoreUint32((*uint32)(r), RegisterIntstatusFieldDmaeMask)
}

// RegisterIntstatusenType Interrupt Status Enable
type RegisterIntstatusenType uint32

func (r *RegisterIntstatusenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstatusenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstatusenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstatusenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstatusenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntstatusenFieldCcsenEnumType bool

const (
	// RegisterIntstatusenFieldCcsenEnumCcsen_0 Masked
	RegisterIntstatusenFieldCcsenEnumCcsen_0 RegisterIntstatusenFieldCcsenEnumType = false

	// RegisterIntstatusenFieldCcsenEnumCcsen_1 Enabled
	RegisterIntstatusenFieldCcsenEnumCcsen_1 RegisterIntstatusenFieldCcsenEnumType = true

	RegisterIntstatusenFieldCcsenShift = 0
	RegisterIntstatusenFieldCcsenMask  = 0x1
)

// GetCcsen Command Complete Status Enable
func (r *RegisterIntstatusenType) GetCcsen() RegisterIntstatusenFieldCcsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCcsenMask) != 0
}

// SetCcsen Command Complete Status Enable
func (r *RegisterIntstatusenType) SetCcsen(value RegisterIntstatusenFieldCcsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCcsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCcsenMask)
	}
}

type RegisterIntstatusenFieldTcsenEnumType bool

const (
	// RegisterIntstatusenFieldTcsenEnumTcsen_0 Masked
	RegisterIntstatusenFieldTcsenEnumTcsen_0 RegisterIntstatusenFieldTcsenEnumType = false

	// RegisterIntstatusenFieldTcsenEnumTcsen_1 Enabled
	RegisterIntstatusenFieldTcsenEnumTcsen_1 RegisterIntstatusenFieldTcsenEnumType = true

	RegisterIntstatusenFieldTcsenShift = 1
	RegisterIntstatusenFieldTcsenMask  = 0x2
)

// GetTcsen Transfer Complete Status Enable
func (r *RegisterIntstatusenType) GetTcsen() RegisterIntstatusenFieldTcsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldTcsenMask) != 0
}

// SetTcsen Transfer Complete Status Enable
func (r *RegisterIntstatusenType) SetTcsen(value RegisterIntstatusenFieldTcsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldTcsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldTcsenMask)
	}
}

type RegisterIntstatusenFieldBgesenEnumType bool

const (
	// RegisterIntstatusenFieldBgesenEnumBgesen_0 Masked
	RegisterIntstatusenFieldBgesenEnumBgesen_0 RegisterIntstatusenFieldBgesenEnumType = false

	// RegisterIntstatusenFieldBgesenEnumBgesen_1 Enabled
	RegisterIntstatusenFieldBgesenEnumBgesen_1 RegisterIntstatusenFieldBgesenEnumType = true

	RegisterIntstatusenFieldBgesenShift = 2
	RegisterIntstatusenFieldBgesenMask  = 0x4
)

// GetBgesen Block Gap Event Status Enable
func (r *RegisterIntstatusenType) GetBgesen() RegisterIntstatusenFieldBgesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldBgesenMask) != 0
}

// SetBgesen Block Gap Event Status Enable
func (r *RegisterIntstatusenType) SetBgesen(value RegisterIntstatusenFieldBgesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldBgesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldBgesenMask)
	}
}

type RegisterIntstatusenFieldDintsenEnumType bool

const (
	// RegisterIntstatusenFieldDintsenEnumDintsen_0 Masked
	RegisterIntstatusenFieldDintsenEnumDintsen_0 RegisterIntstatusenFieldDintsenEnumType = false

	// RegisterIntstatusenFieldDintsenEnumDintsen_1 Enabled
	RegisterIntstatusenFieldDintsenEnumDintsen_1 RegisterIntstatusenFieldDintsenEnumType = true

	RegisterIntstatusenFieldDintsenShift = 3
	RegisterIntstatusenFieldDintsenMask  = 0x8
)

// GetDintsen DMA Interrupt Status Enable
func (r *RegisterIntstatusenType) GetDintsen() RegisterIntstatusenFieldDintsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldDintsenMask) != 0
}

// SetDintsen DMA Interrupt Status Enable
func (r *RegisterIntstatusenType) SetDintsen(value RegisterIntstatusenFieldDintsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldDintsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldDintsenMask)
	}
}

type RegisterIntstatusenFieldBwrsenEnumType bool

const (
	// RegisterIntstatusenFieldBwrsenEnumBwrsen_0 Masked
	RegisterIntstatusenFieldBwrsenEnumBwrsen_0 RegisterIntstatusenFieldBwrsenEnumType = false

	// RegisterIntstatusenFieldBwrsenEnumBwrsen_1 Enabled
	RegisterIntstatusenFieldBwrsenEnumBwrsen_1 RegisterIntstatusenFieldBwrsenEnumType = true

	RegisterIntstatusenFieldBwrsenShift = 4
	RegisterIntstatusenFieldBwrsenMask  = 0x10
)

// GetBwrsen Buffer Write Ready Status Enable
func (r *RegisterIntstatusenType) GetBwrsen() RegisterIntstatusenFieldBwrsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldBwrsenMask) != 0
}

// SetBwrsen Buffer Write Ready Status Enable
func (r *RegisterIntstatusenType) SetBwrsen(value RegisterIntstatusenFieldBwrsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldBwrsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldBwrsenMask)
	}
}

type RegisterIntstatusenFieldBrrsenEnumType bool

const (
	// RegisterIntstatusenFieldBrrsenEnumBrrsen_0 Masked
	RegisterIntstatusenFieldBrrsenEnumBrrsen_0 RegisterIntstatusenFieldBrrsenEnumType = false

	// RegisterIntstatusenFieldBrrsenEnumBrrsen_1 Enabled
	RegisterIntstatusenFieldBrrsenEnumBrrsen_1 RegisterIntstatusenFieldBrrsenEnumType = true

	RegisterIntstatusenFieldBrrsenShift = 5
	RegisterIntstatusenFieldBrrsenMask  = 0x20
)

// GetBrrsen Buffer Read Ready Status Enable
func (r *RegisterIntstatusenType) GetBrrsen() RegisterIntstatusenFieldBrrsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldBrrsenMask) != 0
}

// SetBrrsen Buffer Read Ready Status Enable
func (r *RegisterIntstatusenType) SetBrrsen(value RegisterIntstatusenFieldBrrsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldBrrsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldBrrsenMask)
	}
}

type RegisterIntstatusenFieldCinssenEnumType bool

const (
	// RegisterIntstatusenFieldCinssenEnumCinssen_0 Masked
	RegisterIntstatusenFieldCinssenEnumCinssen_0 RegisterIntstatusenFieldCinssenEnumType = false

	// RegisterIntstatusenFieldCinssenEnumCinssen_1 Enabled
	RegisterIntstatusenFieldCinssenEnumCinssen_1 RegisterIntstatusenFieldCinssenEnumType = true

	RegisterIntstatusenFieldCinssenShift = 6
	RegisterIntstatusenFieldCinssenMask  = 0x40
)

// GetCinssen Card Insertion Status Enable
func (r *RegisterIntstatusenType) GetCinssen() RegisterIntstatusenFieldCinssenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCinssenMask) != 0
}

// SetCinssen Card Insertion Status Enable
func (r *RegisterIntstatusenType) SetCinssen(value RegisterIntstatusenFieldCinssenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCinssenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCinssenMask)
	}
}

type RegisterIntstatusenFieldCrmsenEnumType bool

const (
	// RegisterIntstatusenFieldCrmsenEnumCrmsen_0 Masked
	RegisterIntstatusenFieldCrmsenEnumCrmsen_0 RegisterIntstatusenFieldCrmsenEnumType = false

	// RegisterIntstatusenFieldCrmsenEnumCrmsen_1 Enabled
	RegisterIntstatusenFieldCrmsenEnumCrmsen_1 RegisterIntstatusenFieldCrmsenEnumType = true

	RegisterIntstatusenFieldCrmsenShift = 7
	RegisterIntstatusenFieldCrmsenMask  = 0x80
)

// GetCrmsen Card Removal Status Enable
func (r *RegisterIntstatusenType) GetCrmsen() RegisterIntstatusenFieldCrmsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCrmsenMask) != 0
}

// SetCrmsen Card Removal Status Enable
func (r *RegisterIntstatusenType) SetCrmsen(value RegisterIntstatusenFieldCrmsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCrmsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCrmsenMask)
	}
}

type RegisterIntstatusenFieldCintsenEnumType bool

const (
	// RegisterIntstatusenFieldCintsenEnumCintsen_0 Masked
	RegisterIntstatusenFieldCintsenEnumCintsen_0 RegisterIntstatusenFieldCintsenEnumType = false

	// RegisterIntstatusenFieldCintsenEnumCintsen_1 Enabled
	RegisterIntstatusenFieldCintsenEnumCintsen_1 RegisterIntstatusenFieldCintsenEnumType = true

	RegisterIntstatusenFieldCintsenShift = 8
	RegisterIntstatusenFieldCintsenMask  = 0x100
)

// GetCintsen Card Interrupt Status Enable
func (r *RegisterIntstatusenType) GetCintsen() RegisterIntstatusenFieldCintsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCintsenMask) != 0
}

// SetCintsen Card Interrupt Status Enable
func (r *RegisterIntstatusenType) SetCintsen(value RegisterIntstatusenFieldCintsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCintsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCintsenMask)
	}
}

type RegisterIntstatusenFieldRtesenEnumType bool

const (
	// RegisterIntstatusenFieldRtesenEnumRtesen_0 Masked
	RegisterIntstatusenFieldRtesenEnumRtesen_0 RegisterIntstatusenFieldRtesenEnumType = false

	// RegisterIntstatusenFieldRtesenEnumRtesen_1 Enabled
	RegisterIntstatusenFieldRtesenEnumRtesen_1 RegisterIntstatusenFieldRtesenEnumType = true

	RegisterIntstatusenFieldRtesenShift = 12
	RegisterIntstatusenFieldRtesenMask  = 0x1000
)

// GetRtesen Re-Tuning Event Status Enable
func (r *RegisterIntstatusenType) GetRtesen() RegisterIntstatusenFieldRtesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldRtesenMask) != 0
}

// SetRtesen Re-Tuning Event Status Enable
func (r *RegisterIntstatusenType) SetRtesen(value RegisterIntstatusenFieldRtesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldRtesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldRtesenMask)
	}
}

type RegisterIntstatusenFieldTpsenEnumType bool

const (
	// RegisterIntstatusenFieldTpsenEnumTpsen_0 Masked
	RegisterIntstatusenFieldTpsenEnumTpsen_0 RegisterIntstatusenFieldTpsenEnumType = false

	// RegisterIntstatusenFieldTpsenEnumTpsen_1 Enabled
	RegisterIntstatusenFieldTpsenEnumTpsen_1 RegisterIntstatusenFieldTpsenEnumType = true

	RegisterIntstatusenFieldTpsenShift = 14
	RegisterIntstatusenFieldTpsenMask  = 0x4000
)

// GetTpsen Tuning Pass Status Enable
func (r *RegisterIntstatusenType) GetTpsen() RegisterIntstatusenFieldTpsenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldTpsenMask) != 0
}

// SetTpsen Tuning Pass Status Enable
func (r *RegisterIntstatusenType) SetTpsen(value RegisterIntstatusenFieldTpsenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldTpsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldTpsenMask)
	}
}

type RegisterIntstatusenFieldCtoesenEnumType bool

const (
	// RegisterIntstatusenFieldCtoesenEnumCtoesen_0 Masked
	RegisterIntstatusenFieldCtoesenEnumCtoesen_0 RegisterIntstatusenFieldCtoesenEnumType = false

	// RegisterIntstatusenFieldCtoesenEnumCtoesen_1 Enabled
	RegisterIntstatusenFieldCtoesenEnumCtoesen_1 RegisterIntstatusenFieldCtoesenEnumType = true

	RegisterIntstatusenFieldCtoesenShift = 16
	RegisterIntstatusenFieldCtoesenMask  = 0x10000
)

// GetCtoesen Command Timeout Error Status Enable
func (r *RegisterIntstatusenType) GetCtoesen() RegisterIntstatusenFieldCtoesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCtoesenMask) != 0
}

// SetCtoesen Command Timeout Error Status Enable
func (r *RegisterIntstatusenType) SetCtoesen(value RegisterIntstatusenFieldCtoesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCtoesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCtoesenMask)
	}
}

type RegisterIntstatusenFieldCcesenEnumType bool

const (
	// RegisterIntstatusenFieldCcesenEnumCcesen_0 Masked
	RegisterIntstatusenFieldCcesenEnumCcesen_0 RegisterIntstatusenFieldCcesenEnumType = false

	// RegisterIntstatusenFieldCcesenEnumCcesen_1 Enabled
	RegisterIntstatusenFieldCcesenEnumCcesen_1 RegisterIntstatusenFieldCcesenEnumType = true

	RegisterIntstatusenFieldCcesenShift = 17
	RegisterIntstatusenFieldCcesenMask  = 0x20000
)

// GetCcesen Command CRC Error Status Enable
func (r *RegisterIntstatusenType) GetCcesen() RegisterIntstatusenFieldCcesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCcesenMask) != 0
}

// SetCcesen Command CRC Error Status Enable
func (r *RegisterIntstatusenType) SetCcesen(value RegisterIntstatusenFieldCcesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCcesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCcesenMask)
	}
}

type RegisterIntstatusenFieldCebesenEnumType bool

const (
	// RegisterIntstatusenFieldCebesenEnumCebesen_0 Masked
	RegisterIntstatusenFieldCebesenEnumCebesen_0 RegisterIntstatusenFieldCebesenEnumType = false

	// RegisterIntstatusenFieldCebesenEnumCebesen_1 Enabled
	RegisterIntstatusenFieldCebesenEnumCebesen_1 RegisterIntstatusenFieldCebesenEnumType = true

	RegisterIntstatusenFieldCebesenShift = 18
	RegisterIntstatusenFieldCebesenMask  = 0x40000
)

// GetCebesen Command End Bit Error Status Enable
func (r *RegisterIntstatusenType) GetCebesen() RegisterIntstatusenFieldCebesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCebesenMask) != 0
}

// SetCebesen Command End Bit Error Status Enable
func (r *RegisterIntstatusenType) SetCebesen(value RegisterIntstatusenFieldCebesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCebesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCebesenMask)
	}
}

type RegisterIntstatusenFieldCiesenEnumType bool

const (
	// RegisterIntstatusenFieldCiesenEnumCiesen_0 Masked
	RegisterIntstatusenFieldCiesenEnumCiesen_0 RegisterIntstatusenFieldCiesenEnumType = false

	// RegisterIntstatusenFieldCiesenEnumCiesen_1 Enabled
	RegisterIntstatusenFieldCiesenEnumCiesen_1 RegisterIntstatusenFieldCiesenEnumType = true

	RegisterIntstatusenFieldCiesenShift = 19
	RegisterIntstatusenFieldCiesenMask  = 0x80000
)

// GetCiesen Command Index Error Status Enable
func (r *RegisterIntstatusenType) GetCiesen() RegisterIntstatusenFieldCiesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldCiesenMask) != 0
}

// SetCiesen Command Index Error Status Enable
func (r *RegisterIntstatusenType) SetCiesen(value RegisterIntstatusenFieldCiesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldCiesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldCiesenMask)
	}
}

type RegisterIntstatusenFieldDtoesenEnumType bool

const (
	// RegisterIntstatusenFieldDtoesenEnumDtoesen_0 Masked
	RegisterIntstatusenFieldDtoesenEnumDtoesen_0 RegisterIntstatusenFieldDtoesenEnumType = false

	// RegisterIntstatusenFieldDtoesenEnumDtoesen_1 Enabled
	RegisterIntstatusenFieldDtoesenEnumDtoesen_1 RegisterIntstatusenFieldDtoesenEnumType = true

	RegisterIntstatusenFieldDtoesenShift = 20
	RegisterIntstatusenFieldDtoesenMask  = 0x100000
)

// GetDtoesen Data Timeout Error Status Enable
func (r *RegisterIntstatusenType) GetDtoesen() RegisterIntstatusenFieldDtoesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldDtoesenMask) != 0
}

// SetDtoesen Data Timeout Error Status Enable
func (r *RegisterIntstatusenType) SetDtoesen(value RegisterIntstatusenFieldDtoesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldDtoesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldDtoesenMask)
	}
}

type RegisterIntstatusenFieldDcesenEnumType bool

const (
	// RegisterIntstatusenFieldDcesenEnumDcesen_0 Masked
	RegisterIntstatusenFieldDcesenEnumDcesen_0 RegisterIntstatusenFieldDcesenEnumType = false

	// RegisterIntstatusenFieldDcesenEnumDcesen_1 Enabled
	RegisterIntstatusenFieldDcesenEnumDcesen_1 RegisterIntstatusenFieldDcesenEnumType = true

	RegisterIntstatusenFieldDcesenShift = 21
	RegisterIntstatusenFieldDcesenMask  = 0x200000
)

// GetDcesen Data CRC Error Status Enable
func (r *RegisterIntstatusenType) GetDcesen() RegisterIntstatusenFieldDcesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldDcesenMask) != 0
}

// SetDcesen Data CRC Error Status Enable
func (r *RegisterIntstatusenType) SetDcesen(value RegisterIntstatusenFieldDcesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldDcesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldDcesenMask)
	}
}

type RegisterIntstatusenFieldDebesenEnumType bool

const (
	// RegisterIntstatusenFieldDebesenEnumDebesen_0 Masked
	RegisterIntstatusenFieldDebesenEnumDebesen_0 RegisterIntstatusenFieldDebesenEnumType = false

	// RegisterIntstatusenFieldDebesenEnumDebesen_1 Enabled
	RegisterIntstatusenFieldDebesenEnumDebesen_1 RegisterIntstatusenFieldDebesenEnumType = true

	RegisterIntstatusenFieldDebesenShift = 22
	RegisterIntstatusenFieldDebesenMask  = 0x400000
)

// GetDebesen Data End Bit Error Status Enable
func (r *RegisterIntstatusenType) GetDebesen() RegisterIntstatusenFieldDebesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldDebesenMask) != 0
}

// SetDebesen Data End Bit Error Status Enable
func (r *RegisterIntstatusenType) SetDebesen(value RegisterIntstatusenFieldDebesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldDebesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldDebesenMask)
	}
}

type RegisterIntstatusenFieldAc12esenEnumType bool

const (
	// RegisterIntstatusenFieldAc12esenEnumAc12esen_0 Masked
	RegisterIntstatusenFieldAc12esenEnumAc12esen_0 RegisterIntstatusenFieldAc12esenEnumType = false

	// RegisterIntstatusenFieldAc12esenEnumAc12esen_1 Enabled
	RegisterIntstatusenFieldAc12esenEnumAc12esen_1 RegisterIntstatusenFieldAc12esenEnumType = true

	RegisterIntstatusenFieldAc12esenShift = 24
	RegisterIntstatusenFieldAc12esenMask  = 0x1000000
)

// GetAc12esen Auto CMD12 Error Status Enable
func (r *RegisterIntstatusenType) GetAc12esen() RegisterIntstatusenFieldAc12esenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldAc12esenMask) != 0
}

// SetAc12esen Auto CMD12 Error Status Enable
func (r *RegisterIntstatusenType) SetAc12esen(value RegisterIntstatusenFieldAc12esenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldAc12esenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldAc12esenMask)
	}
}

type RegisterIntstatusenFieldTnesenEnumType bool

const (
	// RegisterIntstatusenFieldTnesenEnumTnesen_0 Masked
	RegisterIntstatusenFieldTnesenEnumTnesen_0 RegisterIntstatusenFieldTnesenEnumType = false

	// RegisterIntstatusenFieldTnesenEnumTnesen_1 Enabled
	RegisterIntstatusenFieldTnesenEnumTnesen_1 RegisterIntstatusenFieldTnesenEnumType = true

	RegisterIntstatusenFieldTnesenShift = 26
	RegisterIntstatusenFieldTnesenMask  = 0x4000000
)

// GetTnesen Tuning Error Status Enable
func (r *RegisterIntstatusenType) GetTnesen() RegisterIntstatusenFieldTnesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldTnesenMask) != 0
}

// SetTnesen Tuning Error Status Enable
func (r *RegisterIntstatusenType) SetTnesen(value RegisterIntstatusenFieldTnesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldTnesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldTnesenMask)
	}
}

type RegisterIntstatusenFieldDmaesenEnumType bool

const (
	// RegisterIntstatusenFieldDmaesenEnumDmaesen_0 Masked
	RegisterIntstatusenFieldDmaesenEnumDmaesen_0 RegisterIntstatusenFieldDmaesenEnumType = false

	// RegisterIntstatusenFieldDmaesenEnumDmaesen_1 Enabled
	RegisterIntstatusenFieldDmaesenEnumDmaesen_1 RegisterIntstatusenFieldDmaesenEnumType = true

	RegisterIntstatusenFieldDmaesenShift = 28
	RegisterIntstatusenFieldDmaesenMask  = 0x10000000
)

// GetDmaesen DMA Error Status Enable
func (r *RegisterIntstatusenType) GetDmaesen() RegisterIntstatusenFieldDmaesenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstatusenFieldDmaesenMask) != 0
}

// SetDmaesen DMA Error Status Enable
func (r *RegisterIntstatusenType) SetDmaesen(value RegisterIntstatusenFieldDmaesenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntstatusenFieldDmaesenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntstatusenFieldDmaesenMask)
	}
}

// RegisterIntsignalenType Interrupt Signal Enable
type RegisterIntsignalenType uint32

func (r *RegisterIntsignalenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsignalenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsignalenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsignalenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsignalenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIntsignalenFieldCcienEnumType bool

const (
	// RegisterIntsignalenFieldCcienEnumCcien_0 Masked
	RegisterIntsignalenFieldCcienEnumCcien_0 RegisterIntsignalenFieldCcienEnumType = false

	// RegisterIntsignalenFieldCcienEnumCcien_1 Enabled
	RegisterIntsignalenFieldCcienEnumCcien_1 RegisterIntsignalenFieldCcienEnumType = true

	RegisterIntsignalenFieldCcienShift = 0
	RegisterIntsignalenFieldCcienMask  = 0x1
)

// GetCcien Command Complete Interrupt Enable
func (r *RegisterIntsignalenType) GetCcien() RegisterIntsignalenFieldCcienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCcienMask) != 0
}

// SetCcien Command Complete Interrupt Enable
func (r *RegisterIntsignalenType) SetCcien(value RegisterIntsignalenFieldCcienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCcienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCcienMask)
	}
}

type RegisterIntsignalenFieldTcienEnumType bool

const (
	// RegisterIntsignalenFieldTcienEnumTcien_0 Masked
	RegisterIntsignalenFieldTcienEnumTcien_0 RegisterIntsignalenFieldTcienEnumType = false

	// RegisterIntsignalenFieldTcienEnumTcien_1 Enabled
	RegisterIntsignalenFieldTcienEnumTcien_1 RegisterIntsignalenFieldTcienEnumType = true

	RegisterIntsignalenFieldTcienShift = 1
	RegisterIntsignalenFieldTcienMask  = 0x2
)

// GetTcien Transfer Complete Interrupt Enable
func (r *RegisterIntsignalenType) GetTcien() RegisterIntsignalenFieldTcienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldTcienMask) != 0
}

// SetTcien Transfer Complete Interrupt Enable
func (r *RegisterIntsignalenType) SetTcien(value RegisterIntsignalenFieldTcienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldTcienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldTcienMask)
	}
}

type RegisterIntsignalenFieldBgeienEnumType bool

const (
	// RegisterIntsignalenFieldBgeienEnumBgeien_0 Masked
	RegisterIntsignalenFieldBgeienEnumBgeien_0 RegisterIntsignalenFieldBgeienEnumType = false

	// RegisterIntsignalenFieldBgeienEnumBgeien_1 Enabled
	RegisterIntsignalenFieldBgeienEnumBgeien_1 RegisterIntsignalenFieldBgeienEnumType = true

	RegisterIntsignalenFieldBgeienShift = 2
	RegisterIntsignalenFieldBgeienMask  = 0x4
)

// GetBgeien Block Gap Event Interrupt Enable
func (r *RegisterIntsignalenType) GetBgeien() RegisterIntsignalenFieldBgeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldBgeienMask) != 0
}

// SetBgeien Block Gap Event Interrupt Enable
func (r *RegisterIntsignalenType) SetBgeien(value RegisterIntsignalenFieldBgeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldBgeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldBgeienMask)
	}
}

type RegisterIntsignalenFieldDintienEnumType bool

const (
	// RegisterIntsignalenFieldDintienEnumDintien_0 Masked
	RegisterIntsignalenFieldDintienEnumDintien_0 RegisterIntsignalenFieldDintienEnumType = false

	// RegisterIntsignalenFieldDintienEnumDintien_1 Enabled
	RegisterIntsignalenFieldDintienEnumDintien_1 RegisterIntsignalenFieldDintienEnumType = true

	RegisterIntsignalenFieldDintienShift = 3
	RegisterIntsignalenFieldDintienMask  = 0x8
)

// GetDintien DMA Interrupt Enable
func (r *RegisterIntsignalenType) GetDintien() RegisterIntsignalenFieldDintienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldDintienMask) != 0
}

// SetDintien DMA Interrupt Enable
func (r *RegisterIntsignalenType) SetDintien(value RegisterIntsignalenFieldDintienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldDintienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldDintienMask)
	}
}

type RegisterIntsignalenFieldBwrienEnumType bool

const (
	// RegisterIntsignalenFieldBwrienEnumBwrien_0 Masked
	RegisterIntsignalenFieldBwrienEnumBwrien_0 RegisterIntsignalenFieldBwrienEnumType = false

	// RegisterIntsignalenFieldBwrienEnumBwrien_1 Enabled
	RegisterIntsignalenFieldBwrienEnumBwrien_1 RegisterIntsignalenFieldBwrienEnumType = true

	RegisterIntsignalenFieldBwrienShift = 4
	RegisterIntsignalenFieldBwrienMask  = 0x10
)

// GetBwrien Buffer Write Ready Interrupt Enable
func (r *RegisterIntsignalenType) GetBwrien() RegisterIntsignalenFieldBwrienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldBwrienMask) != 0
}

// SetBwrien Buffer Write Ready Interrupt Enable
func (r *RegisterIntsignalenType) SetBwrien(value RegisterIntsignalenFieldBwrienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldBwrienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldBwrienMask)
	}
}

type RegisterIntsignalenFieldBrrienEnumType bool

const (
	// RegisterIntsignalenFieldBrrienEnumBrrien_0 Masked
	RegisterIntsignalenFieldBrrienEnumBrrien_0 RegisterIntsignalenFieldBrrienEnumType = false

	// RegisterIntsignalenFieldBrrienEnumBrrien_1 Enabled
	RegisterIntsignalenFieldBrrienEnumBrrien_1 RegisterIntsignalenFieldBrrienEnumType = true

	RegisterIntsignalenFieldBrrienShift = 5
	RegisterIntsignalenFieldBrrienMask  = 0x20
)

// GetBrrien Buffer Read Ready Interrupt Enable
func (r *RegisterIntsignalenType) GetBrrien() RegisterIntsignalenFieldBrrienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldBrrienMask) != 0
}

// SetBrrien Buffer Read Ready Interrupt Enable
func (r *RegisterIntsignalenType) SetBrrien(value RegisterIntsignalenFieldBrrienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldBrrienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldBrrienMask)
	}
}

type RegisterIntsignalenFieldCinsienEnumType bool

const (
	// RegisterIntsignalenFieldCinsienEnumCinsien_0 Masked
	RegisterIntsignalenFieldCinsienEnumCinsien_0 RegisterIntsignalenFieldCinsienEnumType = false

	// RegisterIntsignalenFieldCinsienEnumCinsien_1 Enabled
	RegisterIntsignalenFieldCinsienEnumCinsien_1 RegisterIntsignalenFieldCinsienEnumType = true

	RegisterIntsignalenFieldCinsienShift = 6
	RegisterIntsignalenFieldCinsienMask  = 0x40
)

// GetCinsien Card Insertion Interrupt Enable
func (r *RegisterIntsignalenType) GetCinsien() RegisterIntsignalenFieldCinsienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCinsienMask) != 0
}

// SetCinsien Card Insertion Interrupt Enable
func (r *RegisterIntsignalenType) SetCinsien(value RegisterIntsignalenFieldCinsienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCinsienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCinsienMask)
	}
}

type RegisterIntsignalenFieldCrmienEnumType bool

const (
	// RegisterIntsignalenFieldCrmienEnumCrmien_0 Masked
	RegisterIntsignalenFieldCrmienEnumCrmien_0 RegisterIntsignalenFieldCrmienEnumType = false

	// RegisterIntsignalenFieldCrmienEnumCrmien_1 Enabled
	RegisterIntsignalenFieldCrmienEnumCrmien_1 RegisterIntsignalenFieldCrmienEnumType = true

	RegisterIntsignalenFieldCrmienShift = 7
	RegisterIntsignalenFieldCrmienMask  = 0x80
)

// GetCrmien Card Removal Interrupt Enable
func (r *RegisterIntsignalenType) GetCrmien() RegisterIntsignalenFieldCrmienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCrmienMask) != 0
}

// SetCrmien Card Removal Interrupt Enable
func (r *RegisterIntsignalenType) SetCrmien(value RegisterIntsignalenFieldCrmienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCrmienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCrmienMask)
	}
}

type RegisterIntsignalenFieldCintienEnumType bool

const (
	// RegisterIntsignalenFieldCintienEnumCintien_0 Masked
	RegisterIntsignalenFieldCintienEnumCintien_0 RegisterIntsignalenFieldCintienEnumType = false

	// RegisterIntsignalenFieldCintienEnumCintien_1 Enabled
	RegisterIntsignalenFieldCintienEnumCintien_1 RegisterIntsignalenFieldCintienEnumType = true

	RegisterIntsignalenFieldCintienShift = 8
	RegisterIntsignalenFieldCintienMask  = 0x100
)

// GetCintien Card Interrupt Interrupt Enable
func (r *RegisterIntsignalenType) GetCintien() RegisterIntsignalenFieldCintienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCintienMask) != 0
}

// SetCintien Card Interrupt Interrupt Enable
func (r *RegisterIntsignalenType) SetCintien(value RegisterIntsignalenFieldCintienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCintienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCintienMask)
	}
}

type RegisterIntsignalenFieldRteienEnumType bool

const (
	// RegisterIntsignalenFieldRteienEnumRteien_0 Masked
	RegisterIntsignalenFieldRteienEnumRteien_0 RegisterIntsignalenFieldRteienEnumType = false

	// RegisterIntsignalenFieldRteienEnumRteien_1 Enabled
	RegisterIntsignalenFieldRteienEnumRteien_1 RegisterIntsignalenFieldRteienEnumType = true

	RegisterIntsignalenFieldRteienShift = 12
	RegisterIntsignalenFieldRteienMask  = 0x1000
)

// GetRteien Re-Tuning Event Interrupt Enable
func (r *RegisterIntsignalenType) GetRteien() RegisterIntsignalenFieldRteienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldRteienMask) != 0
}

// SetRteien Re-Tuning Event Interrupt Enable
func (r *RegisterIntsignalenType) SetRteien(value RegisterIntsignalenFieldRteienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldRteienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldRteienMask)
	}
}

type RegisterIntsignalenFieldTpienEnumType bool

const (
	// RegisterIntsignalenFieldTpienEnumTpien_0 Masked
	RegisterIntsignalenFieldTpienEnumTpien_0 RegisterIntsignalenFieldTpienEnumType = false

	// RegisterIntsignalenFieldTpienEnumTpien_1 Enabled
	RegisterIntsignalenFieldTpienEnumTpien_1 RegisterIntsignalenFieldTpienEnumType = true

	RegisterIntsignalenFieldTpienShift = 14
	RegisterIntsignalenFieldTpienMask  = 0x4000
)

// GetTpien Tuning Pass Interrupt Enable
func (r *RegisterIntsignalenType) GetTpien() RegisterIntsignalenFieldTpienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldTpienMask) != 0
}

// SetTpien Tuning Pass Interrupt Enable
func (r *RegisterIntsignalenType) SetTpien(value RegisterIntsignalenFieldTpienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldTpienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldTpienMask)
	}
}

type RegisterIntsignalenFieldCtoeienEnumType bool

const (
	// RegisterIntsignalenFieldCtoeienEnumCtoeien_0 Masked
	RegisterIntsignalenFieldCtoeienEnumCtoeien_0 RegisterIntsignalenFieldCtoeienEnumType = false

	// RegisterIntsignalenFieldCtoeienEnumCtoeien_1 Enabled
	RegisterIntsignalenFieldCtoeienEnumCtoeien_1 RegisterIntsignalenFieldCtoeienEnumType = true

	RegisterIntsignalenFieldCtoeienShift = 16
	RegisterIntsignalenFieldCtoeienMask  = 0x10000
)

// GetCtoeien Command Timeout Error Interrupt Enable
func (r *RegisterIntsignalenType) GetCtoeien() RegisterIntsignalenFieldCtoeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCtoeienMask) != 0
}

// SetCtoeien Command Timeout Error Interrupt Enable
func (r *RegisterIntsignalenType) SetCtoeien(value RegisterIntsignalenFieldCtoeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCtoeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCtoeienMask)
	}
}

type RegisterIntsignalenFieldCceienEnumType bool

const (
	// RegisterIntsignalenFieldCceienEnumCceien_0 Masked
	RegisterIntsignalenFieldCceienEnumCceien_0 RegisterIntsignalenFieldCceienEnumType = false

	// RegisterIntsignalenFieldCceienEnumCceien_1 Enabled
	RegisterIntsignalenFieldCceienEnumCceien_1 RegisterIntsignalenFieldCceienEnumType = true

	RegisterIntsignalenFieldCceienShift = 17
	RegisterIntsignalenFieldCceienMask  = 0x20000
)

// GetCceien Command CRC Error Interrupt Enable
func (r *RegisterIntsignalenType) GetCceien() RegisterIntsignalenFieldCceienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCceienMask) != 0
}

// SetCceien Command CRC Error Interrupt Enable
func (r *RegisterIntsignalenType) SetCceien(value RegisterIntsignalenFieldCceienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCceienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCceienMask)
	}
}

type RegisterIntsignalenFieldCebeienEnumType bool

const (
	// RegisterIntsignalenFieldCebeienEnumCebeien_0 Masked
	RegisterIntsignalenFieldCebeienEnumCebeien_0 RegisterIntsignalenFieldCebeienEnumType = false

	// RegisterIntsignalenFieldCebeienEnumCebeien_1 Enabled
	RegisterIntsignalenFieldCebeienEnumCebeien_1 RegisterIntsignalenFieldCebeienEnumType = true

	RegisterIntsignalenFieldCebeienShift = 18
	RegisterIntsignalenFieldCebeienMask  = 0x40000
)

// GetCebeien Command End Bit Error Interrupt Enable
func (r *RegisterIntsignalenType) GetCebeien() RegisterIntsignalenFieldCebeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCebeienMask) != 0
}

// SetCebeien Command End Bit Error Interrupt Enable
func (r *RegisterIntsignalenType) SetCebeien(value RegisterIntsignalenFieldCebeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCebeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCebeienMask)
	}
}

type RegisterIntsignalenFieldCieienEnumType bool

const (
	// RegisterIntsignalenFieldCieienEnumCieien_0 Masked
	RegisterIntsignalenFieldCieienEnumCieien_0 RegisterIntsignalenFieldCieienEnumType = false

	// RegisterIntsignalenFieldCieienEnumCieien_1 Enabled
	RegisterIntsignalenFieldCieienEnumCieien_1 RegisterIntsignalenFieldCieienEnumType = true

	RegisterIntsignalenFieldCieienShift = 19
	RegisterIntsignalenFieldCieienMask  = 0x80000
)

// GetCieien Command Index Error Interrupt Enable
func (r *RegisterIntsignalenType) GetCieien() RegisterIntsignalenFieldCieienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldCieienMask) != 0
}

// SetCieien Command Index Error Interrupt Enable
func (r *RegisterIntsignalenType) SetCieien(value RegisterIntsignalenFieldCieienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldCieienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldCieienMask)
	}
}

type RegisterIntsignalenFieldDtoeienEnumType bool

const (
	// RegisterIntsignalenFieldDtoeienEnumDtoeien_0 Masked
	RegisterIntsignalenFieldDtoeienEnumDtoeien_0 RegisterIntsignalenFieldDtoeienEnumType = false

	// RegisterIntsignalenFieldDtoeienEnumDtoeien_1 Enabled
	RegisterIntsignalenFieldDtoeienEnumDtoeien_1 RegisterIntsignalenFieldDtoeienEnumType = true

	RegisterIntsignalenFieldDtoeienShift = 20
	RegisterIntsignalenFieldDtoeienMask  = 0x100000
)

// GetDtoeien Data Timeout Error Interrupt Enable
func (r *RegisterIntsignalenType) GetDtoeien() RegisterIntsignalenFieldDtoeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldDtoeienMask) != 0
}

// SetDtoeien Data Timeout Error Interrupt Enable
func (r *RegisterIntsignalenType) SetDtoeien(value RegisterIntsignalenFieldDtoeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldDtoeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldDtoeienMask)
	}
}

type RegisterIntsignalenFieldDceienEnumType bool

const (
	// RegisterIntsignalenFieldDceienEnumDceien_0 Masked
	RegisterIntsignalenFieldDceienEnumDceien_0 RegisterIntsignalenFieldDceienEnumType = false

	// RegisterIntsignalenFieldDceienEnumDceien_1 Enabled
	RegisterIntsignalenFieldDceienEnumDceien_1 RegisterIntsignalenFieldDceienEnumType = true

	RegisterIntsignalenFieldDceienShift = 21
	RegisterIntsignalenFieldDceienMask  = 0x200000
)

// GetDceien Data CRC Error Interrupt Enable
func (r *RegisterIntsignalenType) GetDceien() RegisterIntsignalenFieldDceienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldDceienMask) != 0
}

// SetDceien Data CRC Error Interrupt Enable
func (r *RegisterIntsignalenType) SetDceien(value RegisterIntsignalenFieldDceienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldDceienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldDceienMask)
	}
}

type RegisterIntsignalenFieldDebeienEnumType bool

const (
	// RegisterIntsignalenFieldDebeienEnumDebeien_0 Masked
	RegisterIntsignalenFieldDebeienEnumDebeien_0 RegisterIntsignalenFieldDebeienEnumType = false

	// RegisterIntsignalenFieldDebeienEnumDebeien_1 Enabled
	RegisterIntsignalenFieldDebeienEnumDebeien_1 RegisterIntsignalenFieldDebeienEnumType = true

	RegisterIntsignalenFieldDebeienShift = 22
	RegisterIntsignalenFieldDebeienMask  = 0x400000
)

// GetDebeien Data End Bit Error Interrupt Enable
func (r *RegisterIntsignalenType) GetDebeien() RegisterIntsignalenFieldDebeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldDebeienMask) != 0
}

// SetDebeien Data End Bit Error Interrupt Enable
func (r *RegisterIntsignalenType) SetDebeien(value RegisterIntsignalenFieldDebeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldDebeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldDebeienMask)
	}
}

type RegisterIntsignalenFieldAc12eienEnumType bool

const (
	// RegisterIntsignalenFieldAc12eienEnumAc12eien_0 Masked
	RegisterIntsignalenFieldAc12eienEnumAc12eien_0 RegisterIntsignalenFieldAc12eienEnumType = false

	// RegisterIntsignalenFieldAc12eienEnumAc12eien_1 Enabled
	RegisterIntsignalenFieldAc12eienEnumAc12eien_1 RegisterIntsignalenFieldAc12eienEnumType = true

	RegisterIntsignalenFieldAc12eienShift = 24
	RegisterIntsignalenFieldAc12eienMask  = 0x1000000
)

// GetAc12eien Auto CMD12 Error Interrupt Enable
func (r *RegisterIntsignalenType) GetAc12eien() RegisterIntsignalenFieldAc12eienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldAc12eienMask) != 0
}

// SetAc12eien Auto CMD12 Error Interrupt Enable
func (r *RegisterIntsignalenType) SetAc12eien(value RegisterIntsignalenFieldAc12eienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldAc12eienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldAc12eienMask)
	}
}

type RegisterIntsignalenFieldTneienEnumType bool

const (
	// RegisterIntsignalenFieldTneienEnumTneien_0 Masked
	RegisterIntsignalenFieldTneienEnumTneien_0 RegisterIntsignalenFieldTneienEnumType = false

	// RegisterIntsignalenFieldTneienEnumTneien_1 Enabled
	RegisterIntsignalenFieldTneienEnumTneien_1 RegisterIntsignalenFieldTneienEnumType = true

	RegisterIntsignalenFieldTneienShift = 26
	RegisterIntsignalenFieldTneienMask  = 0x4000000
)

// GetTneien Tuning Error Interrupt Enable
func (r *RegisterIntsignalenType) GetTneien() RegisterIntsignalenFieldTneienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldTneienMask) != 0
}

// SetTneien Tuning Error Interrupt Enable
func (r *RegisterIntsignalenType) SetTneien(value RegisterIntsignalenFieldTneienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldTneienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldTneienMask)
	}
}

type RegisterIntsignalenFieldDmaeienEnumType bool

const (
	// RegisterIntsignalenFieldDmaeienEnumDmaeien_0 Masked
	RegisterIntsignalenFieldDmaeienEnumDmaeien_0 RegisterIntsignalenFieldDmaeienEnumType = false

	// RegisterIntsignalenFieldDmaeienEnumDmaeien_1 Enable
	RegisterIntsignalenFieldDmaeienEnumDmaeien_1 RegisterIntsignalenFieldDmaeienEnumType = true

	RegisterIntsignalenFieldDmaeienShift = 28
	RegisterIntsignalenFieldDmaeienMask  = 0x10000000
)

// GetDmaeien DMA Error Interrupt Enable
func (r *RegisterIntsignalenType) GetDmaeien() RegisterIntsignalenFieldDmaeienEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsignalenFieldDmaeienMask) != 0
}

// SetDmaeien DMA Error Interrupt Enable
func (r *RegisterIntsignalenType) SetDmaeien(value RegisterIntsignalenFieldDmaeienEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntsignalenFieldDmaeienMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntsignalenFieldDmaeienMask)
	}
}

// RegisterAutocmd12errstatusType Auto CMD12 Error Status
type RegisterAutocmd12errstatusType uint32

func (r *RegisterAutocmd12errstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAutocmd12errstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAutocmd12errstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAutocmd12errstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAutocmd12errstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterAutocmd12errstatusFieldAc12neEnumType bool

const (
	// RegisterAutocmd12errstatusFieldAc12neEnumAc12ne_0 Executed
	RegisterAutocmd12errstatusFieldAc12neEnumAc12ne_0 RegisterAutocmd12errstatusFieldAc12neEnumType = false

	// RegisterAutocmd12errstatusFieldAc12neEnumAc12ne_1 Not executed
	RegisterAutocmd12errstatusFieldAc12neEnumAc12ne_1 RegisterAutocmd12errstatusFieldAc12neEnumType = true

	RegisterAutocmd12errstatusFieldAc12neShift = 0
	RegisterAutocmd12errstatusFieldAc12neMask  = 0x1
)

// GetAc12ne Auto CMD12 Not Executed
func (r *RegisterAutocmd12errstatusType) GetAc12ne() RegisterAutocmd12errstatusFieldAc12neEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldAc12neMask) != 0
}

type RegisterAutocmd12errstatusFieldAc12toeEnumType bool

const (
	// RegisterAutocmd12errstatusFieldAc12toeEnumAc12toe_0 No error
	RegisterAutocmd12errstatusFieldAc12toeEnumAc12toe_0 RegisterAutocmd12errstatusFieldAc12toeEnumType = false

	// RegisterAutocmd12errstatusFieldAc12toeEnumAc12toe_1 Time out
	RegisterAutocmd12errstatusFieldAc12toeEnumAc12toe_1 RegisterAutocmd12errstatusFieldAc12toeEnumType = true

	RegisterAutocmd12errstatusFieldAc12toeShift = 1
	RegisterAutocmd12errstatusFieldAc12toeMask  = 0x2
)

// GetAc12toe Auto CMD12 / 23 Timeout Error
func (r *RegisterAutocmd12errstatusType) GetAc12toe() RegisterAutocmd12errstatusFieldAc12toeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldAc12toeMask) != 0
}

type RegisterAutocmd12errstatusFieldAc12ebeEnumType bool

const (
	// RegisterAutocmd12errstatusFieldAc12ebeEnumAc12ebe_0 No error
	RegisterAutocmd12errstatusFieldAc12ebeEnumAc12ebe_0 RegisterAutocmd12errstatusFieldAc12ebeEnumType = false

	// RegisterAutocmd12errstatusFieldAc12ebeEnumAc12ebe_1 End Bit Error Generated
	RegisterAutocmd12errstatusFieldAc12ebeEnumAc12ebe_1 RegisterAutocmd12errstatusFieldAc12ebeEnumType = true

	RegisterAutocmd12errstatusFieldAc12ebeShift = 2
	RegisterAutocmd12errstatusFieldAc12ebeMask  = 0x4
)

// GetAc12ebe Auto CMD12 / 23 End Bit Error
func (r *RegisterAutocmd12errstatusType) GetAc12ebe() RegisterAutocmd12errstatusFieldAc12ebeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldAc12ebeMask) != 0
}

type RegisterAutocmd12errstatusFieldAc12ceEnumType bool

const (
	// RegisterAutocmd12errstatusFieldAc12ceEnumAc12ce_0 No CRC error
	RegisterAutocmd12errstatusFieldAc12ceEnumAc12ce_0 RegisterAutocmd12errstatusFieldAc12ceEnumType = false

	// RegisterAutocmd12errstatusFieldAc12ceEnumAc12ce_1 CRC Error Met in Auto CMD12/23 Response
	RegisterAutocmd12errstatusFieldAc12ceEnumAc12ce_1 RegisterAutocmd12errstatusFieldAc12ceEnumType = true

	RegisterAutocmd12errstatusFieldAc12ceShift = 3
	RegisterAutocmd12errstatusFieldAc12ceMask  = 0x8
)

// GetAc12ce Auto CMD12 / 23 CRC Error
func (r *RegisterAutocmd12errstatusType) GetAc12ce() RegisterAutocmd12errstatusFieldAc12ceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldAc12ceMask) != 0
}

type RegisterAutocmd12errstatusFieldAc12ieEnumType bool

const (
	// RegisterAutocmd12errstatusFieldAc12ieEnumAc12ie_0 No error
	RegisterAutocmd12errstatusFieldAc12ieEnumAc12ie_0 RegisterAutocmd12errstatusFieldAc12ieEnumType = false

	// RegisterAutocmd12errstatusFieldAc12ieEnumAc12ie_1 Error, the CMD index in response is not CMD12/23
	RegisterAutocmd12errstatusFieldAc12ieEnumAc12ie_1 RegisterAutocmd12errstatusFieldAc12ieEnumType = true

	RegisterAutocmd12errstatusFieldAc12ieShift = 4
	RegisterAutocmd12errstatusFieldAc12ieMask  = 0x10
)

// GetAc12ie Auto CMD12 / 23 Index Error
func (r *RegisterAutocmd12errstatusType) GetAc12ie() RegisterAutocmd12errstatusFieldAc12ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldAc12ieMask) != 0
}

type RegisterAutocmd12errstatusFieldCnibac12eEnumType bool

const (
	// RegisterAutocmd12errstatusFieldCnibac12eEnumCnibac12e_0 No error
	RegisterAutocmd12errstatusFieldCnibac12eEnumCnibac12e_0 RegisterAutocmd12errstatusFieldCnibac12eEnumType = false

	// RegisterAutocmd12errstatusFieldCnibac12eEnumCnibac12e_1 Not Issued
	RegisterAutocmd12errstatusFieldCnibac12eEnumCnibac12e_1 RegisterAutocmd12errstatusFieldCnibac12eEnumType = true

	RegisterAutocmd12errstatusFieldCnibac12eShift = 7
	RegisterAutocmd12errstatusFieldCnibac12eMask  = 0x80
)

// GetCnibac12e Command Not Issued By Auto CMD12 Error
func (r *RegisterAutocmd12errstatusType) GetCnibac12e() RegisterAutocmd12errstatusFieldCnibac12eEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldCnibac12eMask) != 0
}

const (
	RegisterAutocmd12errstatusFieldExecutetuningShift = 22
	RegisterAutocmd12errstatusFieldExecutetuningMask  = 0x400000
)

// GetExecutetuning Execute Tuning
func (r *RegisterAutocmd12errstatusType) GetExecutetuning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldExecutetuningMask) != 0
}

// SetExecutetuning Execute Tuning
func (r *RegisterAutocmd12errstatusType) SetExecutetuning(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAutocmd12errstatusFieldExecutetuningMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAutocmd12errstatusFieldExecutetuningMask)
	}
}

type RegisterAutocmd12errstatusFieldSmp_clk_selEnumType bool

const (
	// RegisterAutocmd12errstatusFieldSmpclkselEnumSmp_clk_sel_0 Fixed clock is used to sample data
	RegisterAutocmd12errstatusFieldSmpclkselEnumSmp_clk_sel_0 RegisterAutocmd12errstatusFieldSmp_clk_selEnumType = false

	// RegisterAutocmd12errstatusFieldSmpclkselEnumSmp_clk_sel_1 Tuned clock is used to sample data
	RegisterAutocmd12errstatusFieldSmpclkselEnumSmp_clk_sel_1 RegisterAutocmd12errstatusFieldSmp_clk_selEnumType = true

	RegisterAutocmd12errstatusFieldSmpclkselShift = 23
	RegisterAutocmd12errstatusFieldSmpclkselMask  = 0x800000
)

// GetSmpclksel Sample Clock Select
func (r *RegisterAutocmd12errstatusType) GetSmpclksel() RegisterAutocmd12errstatusFieldSmp_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutocmd12errstatusFieldSmpclkselMask) != 0
}

// SetSmpclksel Sample Clock Select
func (r *RegisterAutocmd12errstatusType) SetSmpclksel(value RegisterAutocmd12errstatusFieldSmp_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAutocmd12errstatusFieldSmpclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAutocmd12errstatusFieldSmpclkselMask)
	}
}

// RegisterHostctrlcapType Host Controller Capabilities
type RegisterHostctrlcapType uint32

func (r *RegisterHostctrlcapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostctrlcapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostctrlcapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostctrlcapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostctrlcapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostctrlcapFieldSdr50supportShift = 0
	RegisterHostctrlcapFieldSdr50supportMask  = 0x1
)

// GetSdr50support SDR50 support
func (r *RegisterHostctrlcapType) GetSdr50support() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldSdr50supportMask) != 0
}

const (
	RegisterHostctrlcapFieldSdr104supportShift = 1
	RegisterHostctrlcapFieldSdr104supportMask  = 0x2
)

// GetSdr104support SDR104 support
func (r *RegisterHostctrlcapType) GetSdr104support() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldSdr104supportMask) != 0
}

const (
	RegisterHostctrlcapFieldDdr50supportShift = 2
	RegisterHostctrlcapFieldDdr50supportMask  = 0x4
)

// GetDdr50support DDR50 support
func (r *RegisterHostctrlcapType) GetDdr50support() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldDdr50supportMask) != 0
}

const (
	RegisterHostctrlcapFieldTimecountretuningShift = 8
	RegisterHostctrlcapFieldTimecountretuningMask  = 0xf00
)

// GetTimecountretuning Time Counter for Retuning
func (r *RegisterHostctrlcapType) GetTimecountretuning() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldTimecountretuningMask) >> RegisterHostctrlcapFieldTimecountretuningShift)
}

// SetTimecountretuning Time Counter for Retuning
func (r *RegisterHostctrlcapType) SetTimecountretuning(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostctrlcapFieldTimecountretuningMask)|(uint32(value)<<RegisterHostctrlcapFieldTimecountretuningShift))
}

type RegisterHostctrlcapFieldUse_tuning_sdr50EnumType bool

const (
	// RegisterHostctrlcapFieldUsetuningsdr50EnumUse_tuning_sdr50_0 SDR does not require tuning
	RegisterHostctrlcapFieldUsetuningsdr50EnumUse_tuning_sdr50_0 RegisterHostctrlcapFieldUse_tuning_sdr50EnumType = false

	// RegisterHostctrlcapFieldUsetuningsdr50EnumUse_tuning_sdr50_1 SDR50 requires tuning
	RegisterHostctrlcapFieldUsetuningsdr50EnumUse_tuning_sdr50_1 RegisterHostctrlcapFieldUse_tuning_sdr50EnumType = true

	RegisterHostctrlcapFieldUsetuningsdr50Shift = 13
	RegisterHostctrlcapFieldUsetuningsdr50Mask  = 0x2000
)

// GetUsetuningsdr50 Use Tuning for SDR50
func (r *RegisterHostctrlcapType) GetUsetuningsdr50() RegisterHostctrlcapFieldUse_tuning_sdr50EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldUsetuningsdr50Mask) != 0
}

// SetUsetuningsdr50 Use Tuning for SDR50
func (r *RegisterHostctrlcapType) SetUsetuningsdr50(value RegisterHostctrlcapFieldUse_tuning_sdr50EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHostctrlcapFieldUsetuningsdr50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHostctrlcapFieldUsetuningsdr50Mask)
	}
}

type RegisterHostctrlcapFieldRetuning_modeEnumType uint8

const (
	// RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_0 Mode 1
	RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_0 RegisterHostctrlcapFieldRetuning_modeEnumType = 0x0

	// RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_1 Mode 2
	RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_1 RegisterHostctrlcapFieldRetuning_modeEnumType = 0x1

	// RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_2 Mode 3
	RegisterHostctrlcapFieldRetuningmodeEnumRetuning_mode_2 RegisterHostctrlcapFieldRetuning_modeEnumType = 0x2

	RegisterHostctrlcapFieldRetuningmodeShift = 14
	RegisterHostctrlcapFieldRetuningmodeMask  = 0xc000
)

// GetRetuningmode Retuning Mode
func (r *RegisterHostctrlcapType) GetRetuningmode() RegisterHostctrlcapFieldRetuning_modeEnumType {
	return RegisterHostctrlcapFieldRetuning_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldRetuningmodeMask) >> RegisterHostctrlcapFieldRetuningmodeShift)
}

type RegisterHostctrlcapFieldMblEnumType uint8

const (
	// RegisterHostctrlcapFieldMblEnumMbl_0 512 bytes
	RegisterHostctrlcapFieldMblEnumMbl_0 RegisterHostctrlcapFieldMblEnumType = 0x0

	// RegisterHostctrlcapFieldMblEnumMbl_1 1024 bytes
	RegisterHostctrlcapFieldMblEnumMbl_1 RegisterHostctrlcapFieldMblEnumType = 0x1

	// RegisterHostctrlcapFieldMblEnumMbl_2 2048 bytes
	RegisterHostctrlcapFieldMblEnumMbl_2 RegisterHostctrlcapFieldMblEnumType = 0x2

	// RegisterHostctrlcapFieldMblEnumMbl_3 4096 bytes
	RegisterHostctrlcapFieldMblEnumMbl_3 RegisterHostctrlcapFieldMblEnumType = 0x3

	RegisterHostctrlcapFieldMblShift = 16
	RegisterHostctrlcapFieldMblMask  = 0x70000
)

// GetMbl Max Block Length
func (r *RegisterHostctrlcapType) GetMbl() RegisterHostctrlcapFieldMblEnumType {
	return RegisterHostctrlcapFieldMblEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldMblMask) >> RegisterHostctrlcapFieldMblShift)
}

type RegisterHostctrlcapFieldAdmasEnumType bool

const (
	// RegisterHostctrlcapFieldAdmasEnumAdmas_0 Advanced DMA Not supported
	RegisterHostctrlcapFieldAdmasEnumAdmas_0 RegisterHostctrlcapFieldAdmasEnumType = false

	// RegisterHostctrlcapFieldAdmasEnumAdmas_1 Advanced DMA Supported
	RegisterHostctrlcapFieldAdmasEnumAdmas_1 RegisterHostctrlcapFieldAdmasEnumType = true

	RegisterHostctrlcapFieldAdmasShift = 20
	RegisterHostctrlcapFieldAdmasMask  = 0x100000
)

// GetAdmas ADMA Support
func (r *RegisterHostctrlcapType) GetAdmas() RegisterHostctrlcapFieldAdmasEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldAdmasMask) != 0
}

type RegisterHostctrlcapFieldHssEnumType bool

const (
	// RegisterHostctrlcapFieldHssEnumHss_0 High Speed Not Supported
	RegisterHostctrlcapFieldHssEnumHss_0 RegisterHostctrlcapFieldHssEnumType = false

	// RegisterHostctrlcapFieldHssEnumHss_1 High Speed Supported
	RegisterHostctrlcapFieldHssEnumHss_1 RegisterHostctrlcapFieldHssEnumType = true

	RegisterHostctrlcapFieldHssShift = 21
	RegisterHostctrlcapFieldHssMask  = 0x200000
)

// GetHss High Speed Support
func (r *RegisterHostctrlcapType) GetHss() RegisterHostctrlcapFieldHssEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldHssMask) != 0
}

type RegisterHostctrlcapFieldDmasEnumType bool

const (
	// RegisterHostctrlcapFieldDmasEnumDmas_0 DMA not supported
	RegisterHostctrlcapFieldDmasEnumDmas_0 RegisterHostctrlcapFieldDmasEnumType = false

	// RegisterHostctrlcapFieldDmasEnumDmas_1 DMA Supported
	RegisterHostctrlcapFieldDmasEnumDmas_1 RegisterHostctrlcapFieldDmasEnumType = true

	RegisterHostctrlcapFieldDmasShift = 22
	RegisterHostctrlcapFieldDmasMask  = 0x400000
)

// GetDmas DMA Support
func (r *RegisterHostctrlcapType) GetDmas() RegisterHostctrlcapFieldDmasEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldDmasMask) != 0
}

type RegisterHostctrlcapFieldSrsEnumType bool

const (
	// RegisterHostctrlcapFieldSrsEnumSrs_0 Not supported
	RegisterHostctrlcapFieldSrsEnumSrs_0 RegisterHostctrlcapFieldSrsEnumType = false

	// RegisterHostctrlcapFieldSrsEnumSrs_1 Supported
	RegisterHostctrlcapFieldSrsEnumSrs_1 RegisterHostctrlcapFieldSrsEnumType = true

	RegisterHostctrlcapFieldSrsShift = 23
	RegisterHostctrlcapFieldSrsMask  = 0x800000
)

// GetSrs Suspend / Resume Support
func (r *RegisterHostctrlcapType) GetSrs() RegisterHostctrlcapFieldSrsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldSrsMask) != 0
}

type RegisterHostctrlcapFieldVs33EnumType bool

const (
	// RegisterHostctrlcapFieldVs33EnumVs33_0 3.3V not supported
	RegisterHostctrlcapFieldVs33EnumVs33_0 RegisterHostctrlcapFieldVs33EnumType = false

	// RegisterHostctrlcapFieldVs33EnumVs33_1 3.3V supported
	RegisterHostctrlcapFieldVs33EnumVs33_1 RegisterHostctrlcapFieldVs33EnumType = true

	RegisterHostctrlcapFieldVs33Shift = 24
	RegisterHostctrlcapFieldVs33Mask  = 0x1000000
)

// GetVs33 Voltage Support 3.3V
func (r *RegisterHostctrlcapType) GetVs33() RegisterHostctrlcapFieldVs33EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldVs33Mask) != 0
}

type RegisterHostctrlcapFieldVs30EnumType bool

const (
	// RegisterHostctrlcapFieldVs30EnumVs30_0 3.0V not supported
	RegisterHostctrlcapFieldVs30EnumVs30_0 RegisterHostctrlcapFieldVs30EnumType = false

	// RegisterHostctrlcapFieldVs30EnumVs30_1 3.0V supported
	RegisterHostctrlcapFieldVs30EnumVs30_1 RegisterHostctrlcapFieldVs30EnumType = true

	RegisterHostctrlcapFieldVs30Shift = 25
	RegisterHostctrlcapFieldVs30Mask  = 0x2000000
)

// GetVs30 Voltage Support 3.0 V
func (r *RegisterHostctrlcapType) GetVs30() RegisterHostctrlcapFieldVs30EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldVs30Mask) != 0
}

type RegisterHostctrlcapFieldVs18EnumType bool

const (
	// RegisterHostctrlcapFieldVs18EnumVs18_0 1.8V not supported
	RegisterHostctrlcapFieldVs18EnumVs18_0 RegisterHostctrlcapFieldVs18EnumType = false

	// RegisterHostctrlcapFieldVs18EnumVs18_1 1.8V supported
	RegisterHostctrlcapFieldVs18EnumVs18_1 RegisterHostctrlcapFieldVs18EnumType = true

	RegisterHostctrlcapFieldVs18Shift = 26
	RegisterHostctrlcapFieldVs18Mask  = 0x4000000
)

// GetVs18 Voltage Support 1.8 V
func (r *RegisterHostctrlcapType) GetVs18() RegisterHostctrlcapFieldVs18EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHostctrlcapFieldVs18Mask) != 0
}

// RegisterWtmklvlType Watermark Level
type RegisterWtmklvlType uint32

func (r *RegisterWtmklvlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWtmklvlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWtmklvlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWtmklvlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWtmklvlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWtmklvlFieldRdwmlShift = 0
	RegisterWtmklvlFieldRdwmlMask  = 0xff
)

// GetRdwml Read Watermark Level
func (r *RegisterWtmklvlType) GetRdwml() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWtmklvlFieldRdwmlMask) >> RegisterWtmklvlFieldRdwmlShift)
}

// SetRdwml Read Watermark Level
func (r *RegisterWtmklvlType) SetRdwml(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWtmklvlFieldRdwmlMask)|(uint32(value)<<RegisterWtmklvlFieldRdwmlShift))
}

const (
	RegisterWtmklvlFieldRdbrstlenShift = 8
	RegisterWtmklvlFieldRdbrstlenMask  = 0x1f00
)

// GetRdbrstlen Read Burst Length Due to system restriction, the actual burst length may not exceed 16.
func (r *RegisterWtmklvlType) GetRdbrstlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWtmklvlFieldRdbrstlenMask) >> RegisterWtmklvlFieldRdbrstlenShift)
}

// SetRdbrstlen Read Burst Length Due to system restriction, the actual burst length may not exceed 16.
func (r *RegisterWtmklvlType) SetRdbrstlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWtmklvlFieldRdbrstlenMask)|(uint32(value)<<RegisterWtmklvlFieldRdbrstlenShift))
}

const (
	RegisterWtmklvlFieldWrwmlShift = 16
	RegisterWtmklvlFieldWrwmlMask  = 0xff0000
)

// GetWrwml Write Watermark Level
func (r *RegisterWtmklvlType) GetWrwml() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWtmklvlFieldWrwmlMask) >> RegisterWtmklvlFieldWrwmlShift)
}

// SetWrwml Write Watermark Level
func (r *RegisterWtmklvlType) SetWrwml(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWtmklvlFieldWrwmlMask)|(uint32(value)<<RegisterWtmklvlFieldWrwmlShift))
}

const (
	RegisterWtmklvlFieldWrbrstlenShift = 24
	RegisterWtmklvlFieldWrbrstlenMask  = 0x1f000000
)

// GetWrbrstlen Write Burst Length Due to system restriction, the actual burst length may not exceed 16.
func (r *RegisterWtmklvlType) GetWrbrstlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWtmklvlFieldWrbrstlenMask) >> RegisterWtmklvlFieldWrbrstlenShift)
}

// SetWrbrstlen Write Burst Length Due to system restriction, the actual burst length may not exceed 16.
func (r *RegisterWtmklvlType) SetWrbrstlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWtmklvlFieldWrbrstlenMask)|(uint32(value)<<RegisterWtmklvlFieldWrbrstlenShift))
}

// RegisterMixctrlType Mixer Control
type RegisterMixctrlType uint32

func (r *RegisterMixctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMixctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMixctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMixctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMixctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMixctrlFieldDmaenEnumType bool

const (
	// RegisterMixctrlFieldDmaenEnumDmaen_0 Disable
	RegisterMixctrlFieldDmaenEnumDmaen_0 RegisterMixctrlFieldDmaenEnumType = false

	// RegisterMixctrlFieldDmaenEnumDmaen_1 Enable
	RegisterMixctrlFieldDmaenEnumDmaen_1 RegisterMixctrlFieldDmaenEnumType = true

	RegisterMixctrlFieldDmaenShift = 0
	RegisterMixctrlFieldDmaenMask  = 0x1
)

// GetDmaen DMA Enable
func (r *RegisterMixctrlType) GetDmaen() RegisterMixctrlFieldDmaenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldDmaenMask) != 0
}

// SetDmaen DMA Enable
func (r *RegisterMixctrlType) SetDmaen(value RegisterMixctrlFieldDmaenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldDmaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldDmaenMask)
	}
}

type RegisterMixctrlFieldBcenEnumType bool

const (
	// RegisterMixctrlFieldBcenEnumBcen_0 Disable
	RegisterMixctrlFieldBcenEnumBcen_0 RegisterMixctrlFieldBcenEnumType = false

	// RegisterMixctrlFieldBcenEnumBcen_1 Enable
	RegisterMixctrlFieldBcenEnumBcen_1 RegisterMixctrlFieldBcenEnumType = true

	RegisterMixctrlFieldBcenShift = 1
	RegisterMixctrlFieldBcenMask  = 0x2
)

// GetBcen Block Count Enable
func (r *RegisterMixctrlType) GetBcen() RegisterMixctrlFieldBcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldBcenMask) != 0
}

// SetBcen Block Count Enable
func (r *RegisterMixctrlType) SetBcen(value RegisterMixctrlFieldBcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldBcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldBcenMask)
	}
}

type RegisterMixctrlFieldAc12enEnumType bool

const (
	// RegisterMixctrlFieldAc12enEnumAc12en_0 Disable
	RegisterMixctrlFieldAc12enEnumAc12en_0 RegisterMixctrlFieldAc12enEnumType = false

	// RegisterMixctrlFieldAc12enEnumAc12en_1 Enable
	RegisterMixctrlFieldAc12enEnumAc12en_1 RegisterMixctrlFieldAc12enEnumType = true

	RegisterMixctrlFieldAc12enShift = 2
	RegisterMixctrlFieldAc12enMask  = 0x4
)

// GetAc12en Auto CMD12 Enable
func (r *RegisterMixctrlType) GetAc12en() RegisterMixctrlFieldAc12enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldAc12enMask) != 0
}

// SetAc12en Auto CMD12 Enable
func (r *RegisterMixctrlType) SetAc12en(value RegisterMixctrlFieldAc12enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldAc12enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldAc12enMask)
	}
}

const (
	RegisterMixctrlFieldDdrenShift = 3
	RegisterMixctrlFieldDdrenMask  = 0x8
)

// GetDdren Dual Data Rate mode selection
func (r *RegisterMixctrlType) GetDdren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldDdrenMask) != 0
}

// SetDdren Dual Data Rate mode selection
func (r *RegisterMixctrlType) SetDdren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldDdrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldDdrenMask)
	}
}

type RegisterMixctrlFieldDtdselEnumType bool

const (
	// RegisterMixctrlFieldDtdselEnumDtdsel_0 Write (Host to Card)
	RegisterMixctrlFieldDtdselEnumDtdsel_0 RegisterMixctrlFieldDtdselEnumType = false

	// RegisterMixctrlFieldDtdselEnumDtdsel_1 Read (Card to Host)
	RegisterMixctrlFieldDtdselEnumDtdsel_1 RegisterMixctrlFieldDtdselEnumType = true

	RegisterMixctrlFieldDtdselShift = 4
	RegisterMixctrlFieldDtdselMask  = 0x10
)

// GetDtdsel Data Transfer Direction Select
func (r *RegisterMixctrlType) GetDtdsel() RegisterMixctrlFieldDtdselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldDtdselMask) != 0
}

// SetDtdsel Data Transfer Direction Select
func (r *RegisterMixctrlType) SetDtdsel(value RegisterMixctrlFieldDtdselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldDtdselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldDtdselMask)
	}
}

type RegisterMixctrlFieldMsbselEnumType bool

const (
	// RegisterMixctrlFieldMsbselEnumMsbsel_0 Single Block
	RegisterMixctrlFieldMsbselEnumMsbsel_0 RegisterMixctrlFieldMsbselEnumType = false

	// RegisterMixctrlFieldMsbselEnumMsbsel_1 Multiple Blocks
	RegisterMixctrlFieldMsbselEnumMsbsel_1 RegisterMixctrlFieldMsbselEnumType = true

	RegisterMixctrlFieldMsbselShift = 5
	RegisterMixctrlFieldMsbselMask  = 0x20
)

// GetMsbsel Multi / Single Block Select
func (r *RegisterMixctrlType) GetMsbsel() RegisterMixctrlFieldMsbselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldMsbselMask) != 0
}

// SetMsbsel Multi / Single Block Select
func (r *RegisterMixctrlType) SetMsbsel(value RegisterMixctrlFieldMsbselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldMsbselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldMsbselMask)
	}
}

const (
	RegisterMixctrlFieldNibbleposShift = 6
	RegisterMixctrlFieldNibbleposMask  = 0x40
)

// GetNibblepos NIBBLE_POS
func (r *RegisterMixctrlType) GetNibblepos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldNibbleposMask) != 0
}

// SetNibblepos NIBBLE_POS
func (r *RegisterMixctrlType) SetNibblepos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldNibbleposMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldNibbleposMask)
	}
}

const (
	RegisterMixctrlFieldAc23enShift = 7
	RegisterMixctrlFieldAc23enMask  = 0x80
)

// GetAc23en Auto CMD23 Enable
func (r *RegisterMixctrlType) GetAc23en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldAc23enMask) != 0
}

// SetAc23en Auto CMD23 Enable
func (r *RegisterMixctrlType) SetAc23en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldAc23enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldAc23enMask)
	}
}

type RegisterMixctrlFieldExe_tuneEnumType bool

const (
	// RegisterMixctrlFieldExetuneEnumExe_tune_0 Not Tuned or Tuning Completed
	RegisterMixctrlFieldExetuneEnumExe_tune_0 RegisterMixctrlFieldExe_tuneEnumType = false

	// RegisterMixctrlFieldExetuneEnumExe_tune_1 Execute Tuning
	RegisterMixctrlFieldExetuneEnumExe_tune_1 RegisterMixctrlFieldExe_tuneEnumType = true

	RegisterMixctrlFieldExetuneShift = 22
	RegisterMixctrlFieldExetuneMask  = 0x400000
)

// GetExetune Execute Tuning: (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)
func (r *RegisterMixctrlType) GetExetune() RegisterMixctrlFieldExe_tuneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldExetuneMask) != 0
}

// SetExetune Execute Tuning: (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)
func (r *RegisterMixctrlType) SetExetune(value RegisterMixctrlFieldExe_tuneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldExetuneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldExetuneMask)
	}
}

type RegisterMixctrlFieldSmp_clk_selEnumType bool

const (
	// RegisterMixctrlFieldSmpclkselEnumSmp_clk_sel_0 Fixed clock is used to sample data / cmd
	RegisterMixctrlFieldSmpclkselEnumSmp_clk_sel_0 RegisterMixctrlFieldSmp_clk_selEnumType = false

	// RegisterMixctrlFieldSmpclkselEnumSmp_clk_sel_1 Tuned clock is used to sample data / cmd
	RegisterMixctrlFieldSmpclkselEnumSmp_clk_sel_1 RegisterMixctrlFieldSmp_clk_selEnumType = true

	RegisterMixctrlFieldSmpclkselShift = 23
	RegisterMixctrlFieldSmpclkselMask  = 0x800000
)

// GetSmpclksel SMP_CLK_SEL
func (r *RegisterMixctrlType) GetSmpclksel() RegisterMixctrlFieldSmp_clk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldSmpclkselMask) != 0
}

// SetSmpclksel SMP_CLK_SEL
func (r *RegisterMixctrlType) SetSmpclksel(value RegisterMixctrlFieldSmp_clk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldSmpclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldSmpclkselMask)
	}
}

type RegisterMixctrlFieldAuto_tune_enEnumType bool

const (
	// RegisterMixctrlFieldAutotuneenEnumAuto_tune_en_0 Disable auto tuning
	RegisterMixctrlFieldAutotuneenEnumAuto_tune_en_0 RegisterMixctrlFieldAuto_tune_enEnumType = false

	// RegisterMixctrlFieldAutotuneenEnumAuto_tune_en_1 Enable auto tuning
	RegisterMixctrlFieldAutotuneenEnumAuto_tune_en_1 RegisterMixctrlFieldAuto_tune_enEnumType = true

	RegisterMixctrlFieldAutotuneenShift = 24
	RegisterMixctrlFieldAutotuneenMask  = 0x1000000
)

// GetAutotuneen Auto Tuning Enable (Only used for SD3.0, SDR104 mode and and EMMC HS200 mode)
func (r *RegisterMixctrlType) GetAutotuneen() RegisterMixctrlFieldAuto_tune_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldAutotuneenMask) != 0
}

// SetAutotuneen Auto Tuning Enable (Only used for SD3.0, SDR104 mode and and EMMC HS200 mode)
func (r *RegisterMixctrlType) SetAutotuneen(value RegisterMixctrlFieldAuto_tune_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldAutotuneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldAutotuneenMask)
	}
}

type RegisterMixctrlFieldFbclk_selEnumType bool

const (
	// RegisterMixctrlFieldFbclkselEnumFbclk_sel_0 Feedback clock comes from the loopback CLK
	RegisterMixctrlFieldFbclkselEnumFbclk_sel_0 RegisterMixctrlFieldFbclk_selEnumType = false

	// RegisterMixctrlFieldFbclkselEnumFbclk_sel_1 Feedback clock comes from the ipp_card_clk_out
	RegisterMixctrlFieldFbclkselEnumFbclk_sel_1 RegisterMixctrlFieldFbclk_selEnumType = true

	RegisterMixctrlFieldFbclkselShift = 25
	RegisterMixctrlFieldFbclkselMask  = 0x2000000
)

// GetFbclksel Feedback Clock Source Selection (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)
func (r *RegisterMixctrlType) GetFbclksel() RegisterMixctrlFieldFbclk_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMixctrlFieldFbclkselMask) != 0
}

// SetFbclksel Feedback Clock Source Selection (Only used for SD3.0, SDR104 mode and EMMC HS200 mode)
func (r *RegisterMixctrlType) SetFbclksel(value RegisterMixctrlFieldFbclk_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMixctrlFieldFbclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMixctrlFieldFbclkselMask)
	}
}

// RegisterForceeventType Force Event
type RegisterForceeventType uint32

func (r *RegisterForceeventType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterForceeventType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterForceeventType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterForceeventType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterForceeventType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterForceeventFieldFevtac12neShift = 0
	RegisterForceeventFieldFevtac12neMask  = 0x1
)

// GetFevtac12ne Force Event Auto Command 12 Not Executed
func (r *RegisterForceeventType) GetFevtac12ne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12neMask) != 0
}

// SetFevtac12ne Force Event Auto Command 12 Not Executed
func (r *RegisterForceeventType) SetFevtac12ne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12neMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12neMask)
	}
}

const (
	RegisterForceeventFieldFevtac12toeShift = 1
	RegisterForceeventFieldFevtac12toeMask  = 0x2
)

// GetFevtac12toe Force Event Auto Command 12 Time Out Error
func (r *RegisterForceeventType) GetFevtac12toe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12toeMask) != 0
}

// SetFevtac12toe Force Event Auto Command 12 Time Out Error
func (r *RegisterForceeventType) SetFevtac12toe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12toeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12toeMask)
	}
}

const (
	RegisterForceeventFieldFevtac12ceShift = 2
	RegisterForceeventFieldFevtac12ceMask  = 0x4
)

// GetFevtac12ce Force Event Auto Command 12 CRC Error
func (r *RegisterForceeventType) GetFevtac12ce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12ceMask) != 0
}

// SetFevtac12ce Force Event Auto Command 12 CRC Error
func (r *RegisterForceeventType) SetFevtac12ce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12ceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12ceMask)
	}
}

const (
	RegisterForceeventFieldFevtac12ebeShift = 3
	RegisterForceeventFieldFevtac12ebeMask  = 0x8
)

// GetFevtac12ebe Force Event Auto Command 12 End Bit Error
func (r *RegisterForceeventType) GetFevtac12ebe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12ebeMask) != 0
}

// SetFevtac12ebe Force Event Auto Command 12 End Bit Error
func (r *RegisterForceeventType) SetFevtac12ebe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12ebeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12ebeMask)
	}
}

const (
	RegisterForceeventFieldFevtac12ieShift = 4
	RegisterForceeventFieldFevtac12ieMask  = 0x10
)

// GetFevtac12ie Force Event Auto Command 12 Index Error
func (r *RegisterForceeventType) GetFevtac12ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12ieMask) != 0
}

// SetFevtac12ie Force Event Auto Command 12 Index Error
func (r *RegisterForceeventType) SetFevtac12ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12ieMask)
	}
}

const (
	RegisterForceeventFieldFevtcnibac12eShift = 7
	RegisterForceeventFieldFevtcnibac12eMask  = 0x80
)

// GetFevtcnibac12e Force Event Command Not Executed By Auto Command 12 Error
func (r *RegisterForceeventType) GetFevtcnibac12e() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtcnibac12eMask) != 0
}

// SetFevtcnibac12e Force Event Command Not Executed By Auto Command 12 Error
func (r *RegisterForceeventType) SetFevtcnibac12e(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtcnibac12eMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtcnibac12eMask)
	}
}

const (
	RegisterForceeventFieldFevtctoeShift = 16
	RegisterForceeventFieldFevtctoeMask  = 0x10000
)

// GetFevtctoe Force Event Command Time Out Error
func (r *RegisterForceeventType) GetFevtctoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtctoeMask) != 0
}

// SetFevtctoe Force Event Command Time Out Error
func (r *RegisterForceeventType) SetFevtctoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtctoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtctoeMask)
	}
}

const (
	RegisterForceeventFieldFevtcceShift = 17
	RegisterForceeventFieldFevtcceMask  = 0x20000
)

// GetFevtcce Force Event Command CRC Error
func (r *RegisterForceeventType) GetFevtcce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtcceMask) != 0
}

// SetFevtcce Force Event Command CRC Error
func (r *RegisterForceeventType) SetFevtcce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtcceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtcceMask)
	}
}

const (
	RegisterForceeventFieldFevtcebeShift = 18
	RegisterForceeventFieldFevtcebeMask  = 0x40000
)

// GetFevtcebe Force Event Command End Bit Error
func (r *RegisterForceeventType) GetFevtcebe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtcebeMask) != 0
}

// SetFevtcebe Force Event Command End Bit Error
func (r *RegisterForceeventType) SetFevtcebe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtcebeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtcebeMask)
	}
}

const (
	RegisterForceeventFieldFevtcieShift = 19
	RegisterForceeventFieldFevtcieMask  = 0x80000
)

// GetFevtcie Force Event Command Index Error
func (r *RegisterForceeventType) GetFevtcie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtcieMask) != 0
}

// SetFevtcie Force Event Command Index Error
func (r *RegisterForceeventType) SetFevtcie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtcieMask)
	}
}

const (
	RegisterForceeventFieldFevtdtoeShift = 20
	RegisterForceeventFieldFevtdtoeMask  = 0x100000
)

// GetFevtdtoe Force Event Data Time Out Error
func (r *RegisterForceeventType) GetFevtdtoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtdtoeMask) != 0
}

// SetFevtdtoe Force Event Data Time Out Error
func (r *RegisterForceeventType) SetFevtdtoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtdtoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtdtoeMask)
	}
}

const (
	RegisterForceeventFieldFevtdceShift = 21
	RegisterForceeventFieldFevtdceMask  = 0x200000
)

// GetFevtdce Force Event Data CRC Error
func (r *RegisterForceeventType) GetFevtdce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtdceMask) != 0
}

// SetFevtdce Force Event Data CRC Error
func (r *RegisterForceeventType) SetFevtdce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtdceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtdceMask)
	}
}

const (
	RegisterForceeventFieldFevtdebeShift = 22
	RegisterForceeventFieldFevtdebeMask  = 0x400000
)

// GetFevtdebe Force Event Data End Bit Error
func (r *RegisterForceeventType) GetFevtdebe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtdebeMask) != 0
}

// SetFevtdebe Force Event Data End Bit Error
func (r *RegisterForceeventType) SetFevtdebe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtdebeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtdebeMask)
	}
}

const (
	RegisterForceeventFieldFevtac12eShift = 24
	RegisterForceeventFieldFevtac12eMask  = 0x1000000
)

// GetFevtac12e Force Event Auto Command 12 Error
func (r *RegisterForceeventType) GetFevtac12e() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtac12eMask) != 0
}

// SetFevtac12e Force Event Auto Command 12 Error
func (r *RegisterForceeventType) SetFevtac12e(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtac12eMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtac12eMask)
	}
}

const (
	RegisterForceeventFieldFevttneShift = 26
	RegisterForceeventFieldFevttneMask  = 0x4000000
)

// GetFevttne Force Tuning Error
func (r *RegisterForceeventType) GetFevttne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevttneMask) != 0
}

// SetFevttne Force Tuning Error
func (r *RegisterForceeventType) SetFevttne(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevttneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevttneMask)
	}
}

const (
	RegisterForceeventFieldFevtdmaeShift = 28
	RegisterForceeventFieldFevtdmaeMask  = 0x10000000
)

// GetFevtdmae Force Event DMA Error
func (r *RegisterForceeventType) GetFevtdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtdmaeMask) != 0
}

// SetFevtdmae Force Event DMA Error
func (r *RegisterForceeventType) SetFevtdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtdmaeMask)
	}
}

const (
	RegisterForceeventFieldFevtcintShift = 31
	RegisterForceeventFieldFevtcintMask  = 0x80000000
)

// GetFevtcint Force Event Card Interrupt
func (r *RegisterForceeventType) GetFevtcint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForceeventFieldFevtcintMask) != 0
}

// SetFevtcint Force Event Card Interrupt
func (r *RegisterForceeventType) SetFevtcint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForceeventFieldFevtcintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForceeventFieldFevtcintMask)
	}
}

// RegisterAdmaerrstatusType ADMA Error Status Register
type RegisterAdmaerrstatusType uint32

func (r *RegisterAdmaerrstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAdmaerrstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAdmaerrstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAdmaerrstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAdmaerrstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAdmaerrstatusFieldAdmaesShift = 0
	RegisterAdmaerrstatusFieldAdmaesMask  = 0x3
)

// GetAdmaes ADMA Error State (when ADMA Error is occurred)
func (r *RegisterAdmaerrstatusType) GetAdmaes() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAdmaerrstatusFieldAdmaesMask) >> RegisterAdmaerrstatusFieldAdmaesShift)
}

type RegisterAdmaerrstatusFieldAdmalmeEnumType bool

const (
	// RegisterAdmaerrstatusFieldAdmalmeEnumAdmalme_0 No Error
	RegisterAdmaerrstatusFieldAdmalmeEnumAdmalme_0 RegisterAdmaerrstatusFieldAdmalmeEnumType = false

	// RegisterAdmaerrstatusFieldAdmalmeEnumAdmalme_1 Error
	RegisterAdmaerrstatusFieldAdmalmeEnumAdmalme_1 RegisterAdmaerrstatusFieldAdmalmeEnumType = true

	RegisterAdmaerrstatusFieldAdmalmeShift = 2
	RegisterAdmaerrstatusFieldAdmalmeMask  = 0x4
)

// GetAdmalme ADMA Length Mismatch Error
func (r *RegisterAdmaerrstatusType) GetAdmalme() RegisterAdmaerrstatusFieldAdmalmeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdmaerrstatusFieldAdmalmeMask) != 0
}

type RegisterAdmaerrstatusFieldAdmadceEnumType bool

const (
	// RegisterAdmaerrstatusFieldAdmadceEnumAdmadce_0 No Error
	RegisterAdmaerrstatusFieldAdmadceEnumAdmadce_0 RegisterAdmaerrstatusFieldAdmadceEnumType = false

	// RegisterAdmaerrstatusFieldAdmadceEnumAdmadce_1 Error
	RegisterAdmaerrstatusFieldAdmadceEnumAdmadce_1 RegisterAdmaerrstatusFieldAdmadceEnumType = true

	RegisterAdmaerrstatusFieldAdmadceShift = 3
	RegisterAdmaerrstatusFieldAdmadceMask  = 0x8
)

// GetAdmadce ADMA Descriptor Error
func (r *RegisterAdmaerrstatusType) GetAdmadce() RegisterAdmaerrstatusFieldAdmadceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdmaerrstatusFieldAdmadceMask) != 0
}

// RegisterAdmasysaddrType ADMA System Address
type RegisterAdmasysaddrType uint32

func (r *RegisterAdmasysaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAdmasysaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAdmasysaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAdmasysaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAdmasysaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAdmasysaddrFieldAdsaddrShift = 2
	RegisterAdmasysaddrFieldAdsaddrMask  = 0xfffffffc
)

// GetAdsaddr ADMA System Address
func (r *RegisterAdmasysaddrType) GetAdsaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAdmasysaddrFieldAdsaddrMask) >> RegisterAdmasysaddrFieldAdsaddrShift)
}

// SetAdsaddr ADMA System Address
func (r *RegisterAdmasysaddrType) SetAdsaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAdmasysaddrFieldAdsaddrMask)|(uint32(value)<<RegisterAdmasysaddrFieldAdsaddrShift))
}

// RegisterDllctrlType DLL (Delay Line) Control
type RegisterDllctrlType uint32

func (r *RegisterDllctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDllctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDllctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDllctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDllctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDllctrlFieldDllctrlenableShift = 0
	RegisterDllctrlFieldDllctrlenableMask  = 0x1
)

// GetDllctrlenable DLL_CTRL_ENABLE
func (r *RegisterDllctrlType) GetDllctrlenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlenableMask) != 0
}

// SetDllctrlenable DLL_CTRL_ENABLE
func (r *RegisterDllctrlType) SetDllctrlenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllctrlFieldDllctrlenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlenableMask)
	}
}

const (
	RegisterDllctrlFieldDllctrlresetShift = 1
	RegisterDllctrlFieldDllctrlresetMask  = 0x2
)

// GetDllctrlreset DLL_CTRL_RESET
func (r *RegisterDllctrlType) GetDllctrlreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlresetMask) != 0
}

// SetDllctrlreset DLL_CTRL_RESET
func (r *RegisterDllctrlType) SetDllctrlreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllctrlFieldDllctrlresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlresetMask)
	}
}

const (
	RegisterDllctrlFieldDllctrlslvforceupdShift = 2
	RegisterDllctrlFieldDllctrlslvforceupdMask  = 0x4
)

// GetDllctrlslvforceupd DLL_CTRL_SLV_FORCE_UPD
func (r *RegisterDllctrlType) GetDllctrlslvforceupd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvforceupdMask) != 0
}

// SetDllctrlslvforceupd DLL_CTRL_SLV_FORCE_UPD
func (r *RegisterDllctrlType) SetDllctrlslvforceupd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllctrlFieldDllctrlslvforceupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvforceupdMask)
	}
}

const (
	RegisterDllctrlFieldDllctrlslvdlytarget0Shift = 3
	RegisterDllctrlFieldDllctrlslvdlytarget0Mask  = 0x78
)

// GetDllctrlslvdlytarget0 DLL_CTRL_SLV_DLY_TARGET0
func (r *RegisterDllctrlType) GetDllctrlslvdlytarget0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvdlytarget0Mask) >> RegisterDllctrlFieldDllctrlslvdlytarget0Shift)
}

// SetDllctrlslvdlytarget0 DLL_CTRL_SLV_DLY_TARGET0
func (r *RegisterDllctrlType) SetDllctrlslvdlytarget0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvdlytarget0Mask)|(uint32(value)<<RegisterDllctrlFieldDllctrlslvdlytarget0Shift))
}

const (
	RegisterDllctrlFieldDllctrlgateupdateShift = 7
	RegisterDllctrlFieldDllctrlgateupdateMask  = 0x80
)

// GetDllctrlgateupdate DLL_CTRL_GATE_UPDATE
func (r *RegisterDllctrlType) GetDllctrlgateupdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlgateupdateMask) != 0
}

// SetDllctrlgateupdate DLL_CTRL_GATE_UPDATE
func (r *RegisterDllctrlType) SetDllctrlgateupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllctrlFieldDllctrlgateupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlgateupdateMask)
	}
}

const (
	RegisterDllctrlFieldDllctrlslvoverrideShift = 8
	RegisterDllctrlFieldDllctrlslvoverrideMask  = 0x100
)

// GetDllctrlslvoverride DLL_CTRL_SLV_OVERRIDE
func (r *RegisterDllctrlType) GetDllctrlslvoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvoverrideMask) != 0
}

// SetDllctrlslvoverride DLL_CTRL_SLV_OVERRIDE
func (r *RegisterDllctrlType) SetDllctrlslvoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllctrlFieldDllctrlslvoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvoverrideMask)
	}
}

const (
	RegisterDllctrlFieldDllctrlslvoverridevalShift = 9
	RegisterDllctrlFieldDllctrlslvoverridevalMask  = 0xfe00
)

// GetDllctrlslvoverrideval DLL_CTRL_SLV_OVERRIDE_VAL
func (r *RegisterDllctrlType) GetDllctrlslvoverrideval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvoverridevalMask) >> RegisterDllctrlFieldDllctrlslvoverridevalShift)
}

// SetDllctrlslvoverrideval DLL_CTRL_SLV_OVERRIDE_VAL
func (r *RegisterDllctrlType) SetDllctrlslvoverrideval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvoverridevalMask)|(uint32(value)<<RegisterDllctrlFieldDllctrlslvoverridevalShift))
}

const (
	RegisterDllctrlFieldDllctrlslvdlytarget1Shift = 16
	RegisterDllctrlFieldDllctrlslvdlytarget1Mask  = 0x70000
)

// GetDllctrlslvdlytarget1 DLL_CTRL_SLV_DLY_TARGET1
func (r *RegisterDllctrlType) GetDllctrlslvdlytarget1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvdlytarget1Mask) >> RegisterDllctrlFieldDllctrlslvdlytarget1Shift)
}

// SetDllctrlslvdlytarget1 DLL_CTRL_SLV_DLY_TARGET1
func (r *RegisterDllctrlType) SetDllctrlslvdlytarget1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvdlytarget1Mask)|(uint32(value)<<RegisterDllctrlFieldDllctrlslvdlytarget1Shift))
}

const (
	RegisterDllctrlFieldDllctrlslvupdateintShift = 20
	RegisterDllctrlFieldDllctrlslvupdateintMask  = 0xff00000
)

// GetDllctrlslvupdateint DLL_CTRL_SLV_UPDATE_INT
func (r *RegisterDllctrlType) GetDllctrlslvupdateint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlslvupdateintMask) >> RegisterDllctrlFieldDllctrlslvupdateintShift)
}

// SetDllctrlslvupdateint DLL_CTRL_SLV_UPDATE_INT
func (r *RegisterDllctrlType) SetDllctrlslvupdateint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlslvupdateintMask)|(uint32(value)<<RegisterDllctrlFieldDllctrlslvupdateintShift))
}

const (
	RegisterDllctrlFieldDllctrlrefupdateintShift = 28
	RegisterDllctrlFieldDllctrlrefupdateintMask  = 0xf0000000
)

// GetDllctrlrefupdateint DLL_CTRL_REF_UPDATE_INT
func (r *RegisterDllctrlType) GetDllctrlrefupdateint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllctrlFieldDllctrlrefupdateintMask) >> RegisterDllctrlFieldDllctrlrefupdateintShift)
}

// SetDllctrlrefupdateint DLL_CTRL_REF_UPDATE_INT
func (r *RegisterDllctrlType) SetDllctrlrefupdateint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllctrlFieldDllctrlrefupdateintMask)|(uint32(value)<<RegisterDllctrlFieldDllctrlrefupdateintShift))
}

// RegisterDllstatusType DLL Status
type RegisterDllstatusType uint32

func (r *RegisterDllstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDllstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDllstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDllstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDllstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDllstatusFieldDllstsslvlockShift = 0
	RegisterDllstatusFieldDllstsslvlockMask  = 0x1
)

// GetDllstsslvlock DLL_STS_SLV_LOCK
func (r *RegisterDllstatusType) GetDllstsslvlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllstatusFieldDllstsslvlockMask) != 0
}

const (
	RegisterDllstatusFieldDllstsreflockShift = 1
	RegisterDllstatusFieldDllstsreflockMask  = 0x2
)

// GetDllstsreflock DLL_STS_REF_LOCK
func (r *RegisterDllstatusType) GetDllstsreflock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllstatusFieldDllstsreflockMask) != 0
}

const (
	RegisterDllstatusFieldDllstsslvselShift = 2
	RegisterDllstatusFieldDllstsslvselMask  = 0x1fc
)

// GetDllstsslvsel DLL_STS_SLV_SEL
func (r *RegisterDllstatusType) GetDllstsslvsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllstatusFieldDllstsslvselMask) >> RegisterDllstatusFieldDllstsslvselShift)
}

const (
	RegisterDllstatusFieldDllstsrefselShift = 9
	RegisterDllstatusFieldDllstsrefselMask  = 0xfe00
)

// GetDllstsrefsel DLL_STS_REF_SEL
func (r *RegisterDllstatusType) GetDllstsrefsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllstatusFieldDllstsrefselMask) >> RegisterDllstatusFieldDllstsrefselShift)
}

// RegisterClktunectrlstatusType CLK Tuning Control and Status
type RegisterClktunectrlstatusType uint32

func (r *RegisterClktunectrlstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClktunectrlstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClktunectrlstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClktunectrlstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClktunectrlstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClktunectrlstatusFieldDlycellsetpostShift = 0
	RegisterClktunectrlstatusFieldDlycellsetpostMask  = 0xf
)

// GetDlycellsetpost DLY_CELL_SET_POST
func (r *RegisterClktunectrlstatusType) GetDlycellsetpost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldDlycellsetpostMask) >> RegisterClktunectrlstatusFieldDlycellsetpostShift)
}

// SetDlycellsetpost DLY_CELL_SET_POST
func (r *RegisterClktunectrlstatusType) SetDlycellsetpost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClktunectrlstatusFieldDlycellsetpostMask)|(uint32(value)<<RegisterClktunectrlstatusFieldDlycellsetpostShift))
}

const (
	RegisterClktunectrlstatusFieldDlycellsetoutShift = 4
	RegisterClktunectrlstatusFieldDlycellsetoutMask  = 0xf0
)

// GetDlycellsetout DLY_CELL_SET_OUT
func (r *RegisterClktunectrlstatusType) GetDlycellsetout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldDlycellsetoutMask) >> RegisterClktunectrlstatusFieldDlycellsetoutShift)
}

// SetDlycellsetout DLY_CELL_SET_OUT
func (r *RegisterClktunectrlstatusType) SetDlycellsetout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClktunectrlstatusFieldDlycellsetoutMask)|(uint32(value)<<RegisterClktunectrlstatusFieldDlycellsetoutShift))
}

const (
	RegisterClktunectrlstatusFieldDlycellsetpreShift = 8
	RegisterClktunectrlstatusFieldDlycellsetpreMask  = 0x7f00
)

// GetDlycellsetpre DLY_CELL_SET_PRE
func (r *RegisterClktunectrlstatusType) GetDlycellsetpre() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldDlycellsetpreMask) >> RegisterClktunectrlstatusFieldDlycellsetpreShift)
}

// SetDlycellsetpre DLY_CELL_SET_PRE
func (r *RegisterClktunectrlstatusType) SetDlycellsetpre(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClktunectrlstatusFieldDlycellsetpreMask)|(uint32(value)<<RegisterClktunectrlstatusFieldDlycellsetpreShift))
}

const (
	RegisterClktunectrlstatusFieldNxterrShift = 15
	RegisterClktunectrlstatusFieldNxterrMask  = 0x8000
)

// GetNxterr NXT_ERR
func (r *RegisterClktunectrlstatusType) GetNxterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldNxterrMask) != 0
}

const (
	RegisterClktunectrlstatusFieldTapselpostShift = 16
	RegisterClktunectrlstatusFieldTapselpostMask  = 0xf0000
)

// GetTapselpost TAP_SEL_POST
func (r *RegisterClktunectrlstatusType) GetTapselpost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldTapselpostMask) >> RegisterClktunectrlstatusFieldTapselpostShift)
}

const (
	RegisterClktunectrlstatusFieldTapseloutShift = 20
	RegisterClktunectrlstatusFieldTapseloutMask  = 0xf00000
)

// GetTapselout TAP_SEL_OUT
func (r *RegisterClktunectrlstatusType) GetTapselout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldTapseloutMask) >> RegisterClktunectrlstatusFieldTapseloutShift)
}

const (
	RegisterClktunectrlstatusFieldTapselpreShift = 24
	RegisterClktunectrlstatusFieldTapselpreMask  = 0x7f000000
)

// GetTapselpre TAP_SEL_PRE
func (r *RegisterClktunectrlstatusType) GetTapselpre() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldTapselpreMask) >> RegisterClktunectrlstatusFieldTapselpreShift)
}

const (
	RegisterClktunectrlstatusFieldPreerrShift = 31
	RegisterClktunectrlstatusFieldPreerrMask  = 0x80000000
)

// GetPreerr PRE_ERR
func (r *RegisterClktunectrlstatusType) GetPreerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClktunectrlstatusFieldPreerrMask) != 0
}

// RegisterVendspecType Vendor Specific Register
type RegisterVendspecType uint32

func (r *RegisterVendspecType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVendspecType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVendspecType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVendspecType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVendspecType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVendspecFieldVselectEnumType bool

const (
	// RegisterVendspecFieldVselectEnumVselect_0 Change the voltage to high voltage range, around 3.0 V
	RegisterVendspecFieldVselectEnumVselect_0 RegisterVendspecFieldVselectEnumType = false

	// RegisterVendspecFieldVselectEnumVselect_1 Change the voltage to low voltage range, around 1.8 V
	RegisterVendspecFieldVselectEnumVselect_1 RegisterVendspecFieldVselectEnumType = true

	RegisterVendspecFieldVselectShift = 1
	RegisterVendspecFieldVselectMask  = 0x2
)

// GetVselect Voltage Selection
func (r *RegisterVendspecType) GetVselect() RegisterVendspecFieldVselectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldVselectMask) != 0
}

// SetVselect Voltage Selection
func (r *RegisterVendspecType) SetVselect(value RegisterVendspecFieldVselectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldVselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldVselectMask)
	}
}

type RegisterVendspecFieldConflict_chk_enEnumType bool

const (
	// RegisterVendspecFieldConflictchkenEnumConflict_chk_en_0 Conflict check disable
	RegisterVendspecFieldConflictchkenEnumConflict_chk_en_0 RegisterVendspecFieldConflict_chk_enEnumType = false

	// RegisterVendspecFieldConflictchkenEnumConflict_chk_en_1 Conflict check enable
	RegisterVendspecFieldConflictchkenEnumConflict_chk_en_1 RegisterVendspecFieldConflict_chk_enEnumType = true

	RegisterVendspecFieldConflictchkenShift = 2
	RegisterVendspecFieldConflictchkenMask  = 0x4
)

// GetConflictchken Conflict check enable.
func (r *RegisterVendspecType) GetConflictchken() RegisterVendspecFieldConflict_chk_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldConflictchkenMask) != 0
}

// SetConflictchken Conflict check enable.
func (r *RegisterVendspecType) SetConflictchken(value RegisterVendspecFieldConflict_chk_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldConflictchkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldConflictchkenMask)
	}
}

type RegisterVendspecFieldAc12_wr_chkbusy_enEnumType bool

const (
	// RegisterVendspecFieldAc12wrchkbusyenEnumAc12_wr_chkbusy_en_0 Do not check busy after auto CMD12 for write data packet
	RegisterVendspecFieldAc12wrchkbusyenEnumAc12_wr_chkbusy_en_0 RegisterVendspecFieldAc12_wr_chkbusy_enEnumType = false

	// RegisterVendspecFieldAc12wrchkbusyenEnumAc12_wr_chkbusy_en_1 Check busy after auto CMD12 for write data packet
	RegisterVendspecFieldAc12wrchkbusyenEnumAc12_wr_chkbusy_en_1 RegisterVendspecFieldAc12_wr_chkbusy_enEnumType = true

	RegisterVendspecFieldAc12wrchkbusyenShift = 3
	RegisterVendspecFieldAc12wrchkbusyenMask  = 0x8
)

// GetAc12wrchkbusyen AC12_WR_CHKBUSY_EN
func (r *RegisterVendspecType) GetAc12wrchkbusyen() RegisterVendspecFieldAc12_wr_chkbusy_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldAc12wrchkbusyenMask) != 0
}

// SetAc12wrchkbusyen AC12_WR_CHKBUSY_EN
func (r *RegisterVendspecType) SetAc12wrchkbusyen(value RegisterVendspecFieldAc12_wr_chkbusy_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldAc12wrchkbusyenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldAc12wrchkbusyenMask)
	}
}

type RegisterVendspecFieldFrc_sdclk_onEnumType bool

const (
	// RegisterVendspecFieldFrcsdclkonEnumFrc_sdclk_on_0 CLK active or inactive is fully controlled by the hardware.
	RegisterVendspecFieldFrcsdclkonEnumFrc_sdclk_on_0 RegisterVendspecFieldFrc_sdclk_onEnumType = false

	// RegisterVendspecFieldFrcsdclkonEnumFrc_sdclk_on_1 Force CLK active.
	RegisterVendspecFieldFrcsdclkonEnumFrc_sdclk_on_1 RegisterVendspecFieldFrc_sdclk_onEnumType = true

	RegisterVendspecFieldFrcsdclkonShift = 8
	RegisterVendspecFieldFrcsdclkonMask  = 0x100
)

// GetFrcsdclkon FRC_SDCLK_ON
func (r *RegisterVendspecType) GetFrcsdclkon() RegisterVendspecFieldFrc_sdclk_onEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldFrcsdclkonMask) != 0
}

// SetFrcsdclkon FRC_SDCLK_ON
func (r *RegisterVendspecType) SetFrcsdclkon(value RegisterVendspecFieldFrc_sdclk_onEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldFrcsdclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldFrcsdclkonMask)
	}
}

type RegisterVendspecFieldCrc_chk_disEnumType bool

const (
	// RegisterVendspecFieldCrcchkdisEnumCrc_chk_dis_0 Check CRC16 for every read data packet and check CRC bits for every write data packet
	RegisterVendspecFieldCrcchkdisEnumCrc_chk_dis_0 RegisterVendspecFieldCrc_chk_disEnumType = false

	// RegisterVendspecFieldCrcchkdisEnumCrc_chk_dis_1 Ignore CRC16 check for every read data packet and ignore CRC bits check for every write data packet
	RegisterVendspecFieldCrcchkdisEnumCrc_chk_dis_1 RegisterVendspecFieldCrc_chk_disEnumType = true

	RegisterVendspecFieldCrcchkdisShift = 15
	RegisterVendspecFieldCrcchkdisMask  = 0x8000
)

// GetCrcchkdis CRC Check Disable
func (r *RegisterVendspecType) GetCrcchkdis() RegisterVendspecFieldCrc_chk_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldCrcchkdisMask) != 0
}

// SetCrcchkdis CRC Check Disable
func (r *RegisterVendspecType) SetCrcchkdis(value RegisterVendspecFieldCrc_chk_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldCrcchkdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldCrcchkdisMask)
	}
}

type RegisterVendspecFieldCmd_byte_enEnumType bool

const (
	// RegisterVendspecFieldCmdbyteenEnumCmd_byte_en_0 Disable
	RegisterVendspecFieldCmdbyteenEnumCmd_byte_en_0 RegisterVendspecFieldCmd_byte_enEnumType = false

	// RegisterVendspecFieldCmdbyteenEnumCmd_byte_en_1 Enable
	RegisterVendspecFieldCmdbyteenEnumCmd_byte_en_1 RegisterVendspecFieldCmd_byte_enEnumType = true

	RegisterVendspecFieldCmdbyteenShift = 31
	RegisterVendspecFieldCmdbyteenMask  = 0x80000000
)

// GetCmdbyteen CMD_BYTE_EN
func (r *RegisterVendspecType) GetCmdbyteen() RegisterVendspecFieldCmd_byte_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspecFieldCmdbyteenMask) != 0
}

// SetCmdbyteen CMD_BYTE_EN
func (r *RegisterVendspecType) SetCmdbyteen(value RegisterVendspecFieldCmd_byte_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspecFieldCmdbyteenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspecFieldCmdbyteenMask)
	}
}

// RegisterMmcbootType MMC Boot Register
type RegisterMmcbootType uint32

func (r *RegisterMmcbootType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmcbootType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmcbootType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmcbootType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmcbootType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMmcbootFieldDtocv_ackEnumType uint8

const (
	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_0 SDCLK x 2^14
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_0 RegisterMmcbootFieldDtocv_ackEnumType = 0x0

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_1 SDCLK x 2^15
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_1 RegisterMmcbootFieldDtocv_ackEnumType = 0x1

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_2 SDCLK x 2^16
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_2 RegisterMmcbootFieldDtocv_ackEnumType = 0x2

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_3 SDCLK x 2^17
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_3 RegisterMmcbootFieldDtocv_ackEnumType = 0x3

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_4 SDCLK x 2^18
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_4 RegisterMmcbootFieldDtocv_ackEnumType = 0x4

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_5 SDCLK x 2^19
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_5 RegisterMmcbootFieldDtocv_ackEnumType = 0x5

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_6 SDCLK x 2^20
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_6 RegisterMmcbootFieldDtocv_ackEnumType = 0x6

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_7 SDCLK x 2^21
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_7 RegisterMmcbootFieldDtocv_ackEnumType = 0x7

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_14 SDCLK x 2^28
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_14 RegisterMmcbootFieldDtocv_ackEnumType = 0xe

	// RegisterMmcbootFieldDtocvackEnumDtocv_ack_15 SDCLK x 2^29
	RegisterMmcbootFieldDtocvackEnumDtocv_ack_15 RegisterMmcbootFieldDtocv_ackEnumType = 0xf

	RegisterMmcbootFieldDtocvackShift = 0
	RegisterMmcbootFieldDtocvackMask  = 0xf
)

// GetDtocvack DTOCV_ACK
func (r *RegisterMmcbootType) GetDtocvack() RegisterMmcbootFieldDtocv_ackEnumType {
	return RegisterMmcbootFieldDtocv_ackEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldDtocvackMask) >> RegisterMmcbootFieldDtocvackShift)
}

// SetDtocvack DTOCV_ACK
func (r *RegisterMmcbootType) SetDtocvack(value RegisterMmcbootFieldDtocv_ackEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldDtocvackMask)|(uint32(value)<<RegisterMmcbootFieldDtocvackShift))
}

type RegisterMmcbootFieldBoot_ackEnumType bool

const (
	// RegisterMmcbootFieldBootackEnumBoot_ack_0 No ack
	RegisterMmcbootFieldBootackEnumBoot_ack_0 RegisterMmcbootFieldBoot_ackEnumType = false

	// RegisterMmcbootFieldBootackEnumBoot_ack_1 Ack
	RegisterMmcbootFieldBootackEnumBoot_ack_1 RegisterMmcbootFieldBoot_ackEnumType = true

	RegisterMmcbootFieldBootackShift = 4
	RegisterMmcbootFieldBootackMask  = 0x10
)

// GetBootack BOOT_ACK
func (r *RegisterMmcbootType) GetBootack() RegisterMmcbootFieldBoot_ackEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldBootackMask) != 0
}

// SetBootack BOOT_ACK
func (r *RegisterMmcbootType) SetBootack(value RegisterMmcbootFieldBoot_ackEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMmcbootFieldBootackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldBootackMask)
	}
}

type RegisterMmcbootFieldBoot_modeEnumType bool

const (
	// RegisterMmcbootFieldBootmodeEnumBoot_mode_0 Normal boot
	RegisterMmcbootFieldBootmodeEnumBoot_mode_0 RegisterMmcbootFieldBoot_modeEnumType = false

	// RegisterMmcbootFieldBootmodeEnumBoot_mode_1 Alternative boot
	RegisterMmcbootFieldBootmodeEnumBoot_mode_1 RegisterMmcbootFieldBoot_modeEnumType = true

	RegisterMmcbootFieldBootmodeShift = 5
	RegisterMmcbootFieldBootmodeMask  = 0x20
)

// GetBootmode BOOT_MODE
func (r *RegisterMmcbootType) GetBootmode() RegisterMmcbootFieldBoot_modeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldBootmodeMask) != 0
}

// SetBootmode BOOT_MODE
func (r *RegisterMmcbootType) SetBootmode(value RegisterMmcbootFieldBoot_modeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMmcbootFieldBootmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldBootmodeMask)
	}
}

type RegisterMmcbootFieldBoot_enEnumType bool

const (
	// RegisterMmcbootFieldBootenEnumBoot_en_0 Fast boot disable
	RegisterMmcbootFieldBootenEnumBoot_en_0 RegisterMmcbootFieldBoot_enEnumType = false

	// RegisterMmcbootFieldBootenEnumBoot_en_1 Fast boot enable
	RegisterMmcbootFieldBootenEnumBoot_en_1 RegisterMmcbootFieldBoot_enEnumType = true

	RegisterMmcbootFieldBootenShift = 6
	RegisterMmcbootFieldBootenMask  = 0x40
)

// GetBooten BOOT_EN
func (r *RegisterMmcbootType) GetBooten() RegisterMmcbootFieldBoot_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldBootenMask) != 0
}

// SetBooten BOOT_EN
func (r *RegisterMmcbootType) SetBooten(value RegisterMmcbootFieldBoot_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMmcbootFieldBootenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldBootenMask)
	}
}

const (
	RegisterMmcbootFieldAutosabgenShift = 7
	RegisterMmcbootFieldAutosabgenMask  = 0x80
)

// GetAutosabgen AUTO_SABG_EN
func (r *RegisterMmcbootType) GetAutosabgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldAutosabgenMask) != 0
}

// SetAutosabgen AUTO_SABG_EN
func (r *RegisterMmcbootType) SetAutosabgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMmcbootFieldAutosabgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldAutosabgenMask)
	}
}

type RegisterMmcbootFieldDisable_time_outEnumType bool

const (
	// RegisterMmcbootFieldDisabletimeoutEnumDisable_time_out_0 Enable time out
	RegisterMmcbootFieldDisabletimeoutEnumDisable_time_out_0 RegisterMmcbootFieldDisable_time_outEnumType = false

	// RegisterMmcbootFieldDisabletimeoutEnumDisable_time_out_1 Disable time out
	RegisterMmcbootFieldDisabletimeoutEnumDisable_time_out_1 RegisterMmcbootFieldDisable_time_outEnumType = true

	RegisterMmcbootFieldDisabletimeoutShift = 8
	RegisterMmcbootFieldDisabletimeoutMask  = 0x100
)

// GetDisabletimeout Disable Time Out
func (r *RegisterMmcbootType) GetDisabletimeout() RegisterMmcbootFieldDisable_time_outEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldDisabletimeoutMask) != 0
}

// SetDisabletimeout Disable Time Out
func (r *RegisterMmcbootType) SetDisabletimeout(value RegisterMmcbootFieldDisable_time_outEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMmcbootFieldDisabletimeoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldDisabletimeoutMask)
	}
}

const (
	RegisterMmcbootFieldBootblkcntShift = 16
	RegisterMmcbootFieldBootblkcntMask  = 0xffff0000
)

// GetBootblkcnt BOOT_BLK_CNT
func (r *RegisterMmcbootType) GetBootblkcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMmcbootFieldBootblkcntMask) >> RegisterMmcbootFieldBootblkcntShift)
}

// SetBootblkcnt BOOT_BLK_CNT
func (r *RegisterMmcbootType) SetBootblkcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmcbootFieldBootblkcntMask)|(uint32(value)<<RegisterMmcbootFieldBootblkcntShift))
}

// RegisterVendspec2Type Vendor Specific 2 Register
type RegisterVendspec2Type uint32

func (r *RegisterVendspec2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVendspec2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVendspec2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVendspec2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVendspec2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVendspec2FieldCard_int_d3_testEnumType bool

const (
	// RegisterVendspec2FieldCardintd3testEnumCard_int_d3_test_0 Check the card interrupt only when DATA3 is high.
	RegisterVendspec2FieldCardintd3testEnumCard_int_d3_test_0 RegisterVendspec2FieldCard_int_d3_testEnumType = false

	// RegisterVendspec2FieldCardintd3testEnumCard_int_d3_test_1 Check the card interrupt by ignoring the status of DATA3.
	RegisterVendspec2FieldCardintd3testEnumCard_int_d3_test_1 RegisterVendspec2FieldCard_int_d3_testEnumType = true

	RegisterVendspec2FieldCardintd3testShift = 3
	RegisterVendspec2FieldCardintd3testMask  = 0x8
)

// GetCardintd3test Card Interrupt Detection Test
func (r *RegisterVendspec2Type) GetCardintd3test() RegisterVendspec2FieldCard_int_d3_testEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldCardintd3testMask) != 0
}

// SetCardintd3test Card Interrupt Detection Test
func (r *RegisterVendspec2Type) SetCardintd3test(value RegisterVendspec2FieldCard_int_d3_testEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldCardintd3testMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldCardintd3testMask)
	}
}

const (
	RegisterVendspec2FieldTuning8bitenShift = 4
	RegisterVendspec2FieldTuning8bitenMask  = 0x10
)

// GetTuning8biten TUNING_8bit_EN
func (r *RegisterVendspec2Type) GetTuning8biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldTuning8bitenMask) != 0
}

// SetTuning8biten TUNING_8bit_EN
func (r *RegisterVendspec2Type) SetTuning8biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldTuning8bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldTuning8bitenMask)
	}
}

const (
	RegisterVendspec2FieldTuning1bitenShift = 5
	RegisterVendspec2FieldTuning1bitenMask  = 0x20
)

// GetTuning1biten TUNING_1bit_EN
func (r *RegisterVendspec2Type) GetTuning1biten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldTuning1bitenMask) != 0
}

// SetTuning1biten TUNING_1bit_EN
func (r *RegisterVendspec2Type) SetTuning1biten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldTuning1bitenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldTuning1bitenMask)
	}
}

type RegisterVendspec2FieldTuning_cmd_enEnumType bool

const (
	// RegisterVendspec2FieldTuningcmdenEnumTuning_cmd_en_0 Auto tuning circuit does not check the CMD line.
	RegisterVendspec2FieldTuningcmdenEnumTuning_cmd_en_0 RegisterVendspec2FieldTuning_cmd_enEnumType = false

	// RegisterVendspec2FieldTuningcmdenEnumTuning_cmd_en_1 Auto tuning circuit checks the CMD line.
	RegisterVendspec2FieldTuningcmdenEnumTuning_cmd_en_1 RegisterVendspec2FieldTuning_cmd_enEnumType = true

	RegisterVendspec2FieldTuningcmdenShift = 6
	RegisterVendspec2FieldTuningcmdenMask  = 0x40
)

// GetTuningcmden TUNING_CMD_EN
func (r *RegisterVendspec2Type) GetTuningcmden() RegisterVendspec2FieldTuning_cmd_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldTuningcmdenMask) != 0
}

// SetTuningcmden TUNING_CMD_EN
func (r *RegisterVendspec2Type) SetTuningcmden(value RegisterVendspec2FieldTuning_cmd_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldTuningcmdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldTuningcmdenMask)
	}
}

type RegisterVendspec2FieldAcmd23_argu2_enEnumType bool

const (
	// RegisterVendspec2FieldAcmd23argu2enEnumAcmd23_argu2_en_0 Disable
	RegisterVendspec2FieldAcmd23argu2enEnumAcmd23_argu2_en_0 RegisterVendspec2FieldAcmd23_argu2_enEnumType = false

	// RegisterVendspec2FieldAcmd23argu2enEnumAcmd23_argu2_en_1 Argument2 register enable for ACMD23 sharing with SDMA system address register. Default is enable.
	RegisterVendspec2FieldAcmd23argu2enEnumAcmd23_argu2_en_1 RegisterVendspec2FieldAcmd23_argu2_enEnumType = true

	RegisterVendspec2FieldAcmd23argu2enShift = 12
	RegisterVendspec2FieldAcmd23argu2enMask  = 0x1000
)

// GetAcmd23argu2en Argument2 register enable for ACMD23
func (r *RegisterVendspec2Type) GetAcmd23argu2en() RegisterVendspec2FieldAcmd23_argu2_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldAcmd23argu2enMask) != 0
}

// SetAcmd23argu2en Argument2 register enable for ACMD23
func (r *RegisterVendspec2Type) SetAcmd23argu2en(value RegisterVendspec2FieldAcmd23_argu2_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldAcmd23argu2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldAcmd23argu2enMask)
	}
}

const (
	RegisterVendspec2FieldPartdlldebugShift = 13
	RegisterVendspec2FieldPartdlldebugMask  = 0x2000
)

// GetPartdlldebug debug for part dll
func (r *RegisterVendspec2Type) GetPartdlldebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldPartdlldebugMask) != 0
}

// SetPartdlldebug debug for part dll
func (r *RegisterVendspec2Type) SetPartdlldebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldPartdlldebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldPartdlldebugMask)
	}
}

const (
	RegisterVendspec2FieldBusrstShift = 14
	RegisterVendspec2FieldBusrstMask  = 0x4000
)

// GetBusrst BUS reset
func (r *RegisterVendspec2Type) GetBusrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVendspec2FieldBusrstMask) != 0
}

// SetBusrst BUS reset
func (r *RegisterVendspec2Type) SetBusrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVendspec2FieldBusrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVendspec2FieldBusrstMask)
	}
}

// RegisterTuningctrlType Tuning Control Register
type RegisterTuningctrlType uint32

func (r *RegisterTuningctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTuningctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTuningctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTuningctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTuningctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTuningctrlFieldTuningstarttapShift = 0
	RegisterTuningctrlFieldTuningstarttapMask  = 0xff
)

// GetTuningstarttap TUNING_START_TAP
func (r *RegisterTuningctrlType) GetTuningstarttap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTuningctrlFieldTuningstarttapMask) >> RegisterTuningctrlFieldTuningstarttapShift)
}

// SetTuningstarttap TUNING_START_TAP
func (r *RegisterTuningctrlType) SetTuningstarttap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTuningctrlFieldTuningstarttapMask)|(uint32(value)<<RegisterTuningctrlFieldTuningstarttapShift))
}

const (
	RegisterTuningctrlFieldTuningcounterShift = 8
	RegisterTuningctrlFieldTuningcounterMask  = 0xff00
)

// GetTuningcounter TUNING_COUNTER
func (r *RegisterTuningctrlType) GetTuningcounter() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTuningctrlFieldTuningcounterMask) >> RegisterTuningctrlFieldTuningcounterShift)
}

// SetTuningcounter TUNING_COUNTER
func (r *RegisterTuningctrlType) SetTuningcounter(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTuningctrlFieldTuningcounterMask)|(uint32(value)<<RegisterTuningctrlFieldTuningcounterShift))
}

const (
	RegisterTuningctrlFieldTuningstepShift = 16
	RegisterTuningctrlFieldTuningstepMask  = 0x70000
)

// GetTuningstep TUNING_STEP
func (r *RegisterTuningctrlType) GetTuningstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTuningctrlFieldTuningstepMask) >> RegisterTuningctrlFieldTuningstepShift)
}

// SetTuningstep TUNING_STEP
func (r *RegisterTuningctrlType) SetTuningstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTuningctrlFieldTuningstepMask)|(uint32(value)<<RegisterTuningctrlFieldTuningstepShift))
}

const (
	RegisterTuningctrlFieldTuningwindowShift = 20
	RegisterTuningctrlFieldTuningwindowMask  = 0x700000
)

// GetTuningwindow TUNING_WINDOW
func (r *RegisterTuningctrlType) GetTuningwindow() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTuningctrlFieldTuningwindowMask) >> RegisterTuningctrlFieldTuningwindowShift)
}

// SetTuningwindow TUNING_WINDOW
func (r *RegisterTuningctrlType) SetTuningwindow(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTuningctrlFieldTuningwindowMask)|(uint32(value)<<RegisterTuningctrlFieldTuningwindowShift))
}

const (
	RegisterTuningctrlFieldStdtuningenShift = 24
	RegisterTuningctrlFieldStdtuningenMask  = 0x1000000
)

// GetStdtuningen STD_TUNING_EN
func (r *RegisterTuningctrlType) GetStdtuningen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTuningctrlFieldStdtuningenMask) != 0
}

// SetStdtuningen STD_TUNING_EN
func (r *RegisterTuningctrlType) SetStdtuningen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTuningctrlFieldStdtuningenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTuningctrlFieldStdtuningenMask)
	}
}
