//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package gpio

import (
	"unsafe"
	"volatile"
)

var (
	Gpio = (*_gpio)(unsafe.Pointer(uintptr(0x60004000)))
)

type _gpio struct {
	Btselect      RegisterBtselectType
	Out           RegisterOutType
	Outw1ts       RegisterOutw1tsType
	Outw1tc       RegisterOutw1tcType
	Out1          RegisterOut1Type
	Out1w1ts      RegisterOut1w1tsType
	Out1w1tc      RegisterOut1w1tcType
	Sdioselect    RegisterSdioselectType
	Enable        RegisterEnableType
	Enablew1ts    RegisterEnablew1tsType
	Enablew1tc    RegisterEnablew1tcType
	Enable1       RegisterEnable1Type
	Enable1w1ts   RegisterEnable1w1tsType
	Enable1w1tc   RegisterEnable1w1tcType
	Strap         RegisterStrapType
	In            RegisterInType
	In1           RegisterIn1Type
	Status        RegisterStatusType
	Statusw1ts    RegisterStatusw1tsType
	Statusw1tc    RegisterStatusw1tcType
	Status1       RegisterStatus1Type
	Status1w1ts   RegisterStatus1w1tsType
	Status1w1tc   RegisterStatus1w1tcType
	Pcpuint       RegisterPcpuintType
	Pcpunmiint    RegisterPcpunmiintType
	Cpusdioint    RegisterCpusdiointType
	Pcpuint1      RegisterPcpuint1Type
	Pcpunmiint1   RegisterPcpunmiint1Type
	Cpusdioint1   RegisterCpusdioint1Type
	Pin           [54]RegisterPinType
	Statusnext    RegisterStatusnextType
	Statusnext1   RegisterStatusnext1Type
	Funcinselcfg  [256]RegisterFuncinselcfgType
	Funcoutselcfg [54]RegisterFuncoutselcfgType
	Clockgate     RegisterClockgateType
	_             [204]byte
	Regdate       RegisterRegdateType
}

// RegisterBtselectType GPIO bit select register
type RegisterBtselectType uint32

func (r *RegisterBtselectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtselectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtselectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtselectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtselectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtselectFieldBtselShift = 0
	RegisterBtselectFieldBtselMask  = 0xffffffff
)

// GetBtsel GPIO bit select register
func (r *RegisterBtselectType) GetBtsel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBtselectFieldBtselMask) >> RegisterBtselectFieldBtselShift)
}

// SetBtsel GPIO bit select register
func (r *RegisterBtselectType) SetBtsel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtselectFieldBtselMask)|(uint32(value)<<RegisterBtselectFieldBtselShift))
}

// RegisterOutType GPIO output register for GPIO0-31
type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutFieldDataorigShift = 0
	RegisterOutFieldDataorigMask  = 0xffffffff
)

// GetDataorig GPIO output register for GPIO0-31
func (r *RegisterOutType) GetDataorig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldDataorigMask) >> RegisterOutFieldDataorigShift)
}

// SetDataorig GPIO output register for GPIO0-31
func (r *RegisterOutType) SetDataorig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldDataorigMask)|(uint32(value)<<RegisterOutFieldDataorigShift))
}

// RegisterOutw1tsType GPIO output set register for GPIO0-31
type RegisterOutw1tsType uint32

func (r *RegisterOutw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutw1tsFieldOutw1tsShift = 0
	RegisterOutw1tsFieldOutw1tsMask  = 0xffffffff
)

// SetOutw1ts GPIO output set register for GPIO0-31
func (r *RegisterOutw1tsType) SetOutw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tsFieldOutw1tsMask)|(uint32(value)<<RegisterOutw1tsFieldOutw1tsShift))
}

// RegisterOutw1tcType GPIO output clear register for GPIO0-31
type RegisterOutw1tcType uint32

func (r *RegisterOutw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutw1tcFieldOutw1tcShift = 0
	RegisterOutw1tcFieldOutw1tcMask  = 0xffffffff
)

// SetOutw1tc GPIO output clear register for GPIO0-31
func (r *RegisterOutw1tcType) SetOutw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tcFieldOutw1tcMask)|(uint32(value)<<RegisterOutw1tcFieldOutw1tcShift))
}

// RegisterOut1Type GPIO output register for GPIO32-53
type RegisterOut1Type uint32

func (r *RegisterOut1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOut1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOut1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOut1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOut1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOut1FieldDataorigShift = 0
	RegisterOut1FieldDataorigMask  = 0x3fffff
)

// GetDataorig GPIO output register for GPIO32-53
func (r *RegisterOut1Type) GetDataorig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOut1FieldDataorigMask) >> RegisterOut1FieldDataorigShift)
}

// SetDataorig GPIO output register for GPIO32-53
func (r *RegisterOut1Type) SetDataorig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1FieldDataorigMask)|(uint32(value)<<RegisterOut1FieldDataorigShift))
}

// RegisterOut1w1tsType GPIO output set register for GPIO32-53
type RegisterOut1w1tsType uint32

func (r *RegisterOut1w1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOut1w1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOut1w1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOut1w1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOut1w1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOut1w1tsFieldOut1w1tsShift = 0
	RegisterOut1w1tsFieldOut1w1tsMask  = 0x3fffff
)

// SetOut1w1ts GPIO output set register for GPIO32-53
func (r *RegisterOut1w1tsType) SetOut1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tsFieldOut1w1tsMask)|(uint32(value)<<RegisterOut1w1tsFieldOut1w1tsShift))
}

// RegisterOut1w1tcType GPIO output clear register for GPIO32-53
type RegisterOut1w1tcType uint32

func (r *RegisterOut1w1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOut1w1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOut1w1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOut1w1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOut1w1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOut1w1tcFieldOut1w1tcShift = 0
	RegisterOut1w1tcFieldOut1w1tcMask  = 0x3fffff
)

// SetOut1w1tc GPIO output clear register for GPIO32-53
func (r *RegisterOut1w1tcType) SetOut1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tcFieldOut1w1tcMask)|(uint32(value)<<RegisterOut1w1tcFieldOut1w1tcShift))
}

// RegisterSdioselectType GPIO sdio select register
type RegisterSdioselectType uint32

func (r *RegisterSdioselectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdioselectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdioselectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdioselectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdioselectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdioselectFieldSdioselShift = 0
	RegisterSdioselectFieldSdioselMask  = 0xff
)

// GetSdiosel GPIO sdio select register
func (r *RegisterSdioselectType) GetSdiosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioselectFieldSdioselMask) >> RegisterSdioselectFieldSdioselShift)
}

// SetSdiosel GPIO sdio select register
func (r *RegisterSdioselectType) SetSdiosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioselectFieldSdioselMask)|(uint32(value)<<RegisterSdioselectFieldSdioselShift))
}

// RegisterEnableType GPIO output enable register for GPIO0-31
type RegisterEnableType uint32

func (r *RegisterEnableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnableFieldDataShift = 0
	RegisterEnableFieldDataMask  = 0xffffffff
)

// GetData GPIO output enable register for GPIO0-31
func (r *RegisterEnableType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldDataMask) >> RegisterEnableFieldDataShift)
}

// SetData GPIO output enable register for GPIO0-31
func (r *RegisterEnableType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldDataMask)|(uint32(value)<<RegisterEnableFieldDataShift))
}

// RegisterEnablew1tsType GPIO output enable set register for GPIO0-31
type RegisterEnablew1tsType uint32

func (r *RegisterEnablew1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnablew1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnablew1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnablew1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnablew1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnablew1tsFieldEnablew1tsShift = 0
	RegisterEnablew1tsFieldEnablew1tsMask  = 0xffffffff
)

// SetEnablew1ts GPIO output enable set register for GPIO0-31
func (r *RegisterEnablew1tsType) SetEnablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tsFieldEnablew1tsMask)|(uint32(value)<<RegisterEnablew1tsFieldEnablew1tsShift))
}

// RegisterEnablew1tcType GPIO output enable clear register for GPIO0-31
type RegisterEnablew1tcType uint32

func (r *RegisterEnablew1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnablew1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnablew1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnablew1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnablew1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnablew1tcFieldEnablew1tcShift = 0
	RegisterEnablew1tcFieldEnablew1tcMask  = 0xffffffff
)

// SetEnablew1tc GPIO output enable clear register for GPIO0-31
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
}

// RegisterEnable1Type GPIO output enable register for GPIO32-53
type RegisterEnable1Type uint32

func (r *RegisterEnable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnable1FieldDataShift = 0
	RegisterEnable1FieldDataMask  = 0x3fffff
)

// GetData GPIO output enable register for GPIO32-53
func (r *RegisterEnable1Type) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnable1FieldDataMask) >> RegisterEnable1FieldDataShift)
}

// SetData GPIO output enable register for GPIO32-53
func (r *RegisterEnable1Type) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1FieldDataMask)|(uint32(value)<<RegisterEnable1FieldDataShift))
}

// RegisterEnable1w1tsType GPIO output enable set register for GPIO32-53
type RegisterEnable1w1tsType uint32

func (r *RegisterEnable1w1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnable1w1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnable1w1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnable1w1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnable1w1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnable1w1tsFieldEnable1w1tsShift = 0
	RegisterEnable1w1tsFieldEnable1w1tsMask  = 0x3fffff
)

// SetEnable1w1ts GPIO output enable set register for GPIO32-53
func (r *RegisterEnable1w1tsType) SetEnable1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tsFieldEnable1w1tsMask)|(uint32(value)<<RegisterEnable1w1tsFieldEnable1w1tsShift))
}

// RegisterEnable1w1tcType GPIO output enable clear register for GPIO32-53
type RegisterEnable1w1tcType uint32

func (r *RegisterEnable1w1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnable1w1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnable1w1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnable1w1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnable1w1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnable1w1tcFieldEnable1w1tcShift = 0
	RegisterEnable1w1tcFieldEnable1w1tcMask  = 0x3fffff
)

// SetEnable1w1tc GPIO output enable clear register for GPIO32-53
func (r *RegisterEnable1w1tcType) SetEnable1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tcFieldEnable1w1tcMask)|(uint32(value)<<RegisterEnable1w1tcFieldEnable1w1tcShift))
}

// RegisterStrapType pad strapping register
type RegisterStrapType uint32

func (r *RegisterStrapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStrapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStrapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStrapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStrapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStrapFieldStrappingShift = 0
	RegisterStrapFieldStrappingMask  = 0xffff
)

// GetStrapping pad strapping register
func (r *RegisterStrapType) GetStrapping() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStrapFieldStrappingMask) >> RegisterStrapFieldStrappingShift)
}

// RegisterInType GPIO input register for GPIO0-31
type RegisterInType uint32

func (r *RegisterInType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInFieldDatanextShift = 0
	RegisterInFieldDatanextMask  = 0xffffffff
)

// GetDatanext GPIO input register for GPIO0-31
func (r *RegisterInType) GetDatanext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldDatanextMask) >> RegisterInFieldDatanextShift)
}

// SetDatanext GPIO input register for GPIO0-31
func (r *RegisterInType) SetDatanext(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInFieldDatanextMask)|(uint32(value)<<RegisterInFieldDatanextShift))
}

// RegisterIn1Type GPIO input register for GPIO32-53
type RegisterIn1Type uint32

func (r *RegisterIn1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIn1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIn1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIn1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIn1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIn1FieldDatanextShift = 0
	RegisterIn1FieldDatanextMask  = 0x3fffff
)

// GetDatanext GPIO input register for GPIO32-53
func (r *RegisterIn1Type) GetDatanext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIn1FieldDatanextMask) >> RegisterIn1FieldDatanextShift)
}

// SetDatanext GPIO input register for GPIO32-53
func (r *RegisterIn1Type) SetDatanext(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIn1FieldDatanextMask)|(uint32(value)<<RegisterIn1FieldDatanextShift))
}

// RegisterStatusType GPIO interrupt status register for GPIO0-31
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldInterruptShift = 0
	RegisterStatusFieldInterruptMask  = 0xffffffff
)

// GetInterrupt GPIO interrupt status register for GPIO0-31
func (r *RegisterStatusType) GetInterrupt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldInterruptMask) >> RegisterStatusFieldInterruptShift)
}

// SetInterrupt GPIO interrupt status register for GPIO0-31
func (r *RegisterStatusType) SetInterrupt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldInterruptMask)|(uint32(value)<<RegisterStatusFieldInterruptShift))
}

// RegisterStatusw1tsType GPIO interrupt status set register for GPIO0-31
type RegisterStatusw1tsType uint32

func (r *RegisterStatusw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusw1tsFieldStatusw1tsShift = 0
	RegisterStatusw1tsFieldStatusw1tsMask  = 0xffffffff
)

// SetStatusw1ts GPIO interrupt status set register for GPIO0-31
func (r *RegisterStatusw1tsType) SetStatusw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tsFieldStatusw1tsMask)|(uint32(value)<<RegisterStatusw1tsFieldStatusw1tsShift))
}

// RegisterStatusw1tcType GPIO interrupt status clear register for GPIO0-31
type RegisterStatusw1tcType uint32

func (r *RegisterStatusw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusw1tcFieldStatusw1tcShift = 0
	RegisterStatusw1tcFieldStatusw1tcMask  = 0xffffffff
)

// SetStatusw1tc GPIO interrupt status clear register for GPIO0-31
func (r *RegisterStatusw1tcType) SetStatusw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tcFieldStatusw1tcMask)|(uint32(value)<<RegisterStatusw1tcFieldStatusw1tcShift))
}

// RegisterStatus1Type GPIO interrupt status register for GPIO32-53
type RegisterStatus1Type uint32

func (r *RegisterStatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatus1FieldInterruptShift = 0
	RegisterStatus1FieldInterruptMask  = 0x3fffff
)

// GetInterrupt GPIO interrupt status register for GPIO32-53
func (r *RegisterStatus1Type) GetInterrupt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatus1FieldInterruptMask) >> RegisterStatus1FieldInterruptShift)
}

// SetInterrupt GPIO interrupt status register for GPIO32-53
func (r *RegisterStatus1Type) SetInterrupt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1FieldInterruptMask)|(uint32(value)<<RegisterStatus1FieldInterruptShift))
}

// RegisterStatus1w1tsType GPIO interrupt status set register for GPIO32-53
type RegisterStatus1w1tsType uint32

func (r *RegisterStatus1w1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatus1w1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatus1w1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatus1w1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatus1w1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatus1w1tsFieldStatus1w1tsShift = 0
	RegisterStatus1w1tsFieldStatus1w1tsMask  = 0x3fffff
)

// SetStatus1w1ts GPIO interrupt status set register for GPIO32-53
func (r *RegisterStatus1w1tsType) SetStatus1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tsFieldStatus1w1tsMask)|(uint32(value)<<RegisterStatus1w1tsFieldStatus1w1tsShift))
}

// RegisterStatus1w1tcType GPIO interrupt status clear register for GPIO32-53
type RegisterStatus1w1tcType uint32

func (r *RegisterStatus1w1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatus1w1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatus1w1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatus1w1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatus1w1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatus1w1tcFieldStatus1w1tcShift = 0
	RegisterStatus1w1tcFieldStatus1w1tcMask  = 0x3fffff
)

// SetStatus1w1tc GPIO interrupt status clear register for GPIO32-53
func (r *RegisterStatus1w1tcType) SetStatus1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tcFieldStatus1w1tcMask)|(uint32(value)<<RegisterStatus1w1tcFieldStatus1w1tcShift))
}

// RegisterPcpuintType GPIO PRO_CPU interrupt status register for GPIO0-31
type RegisterPcpuintType uint32

func (r *RegisterPcpuintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcpuintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcpuintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcpuintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcpuintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcpuintFieldProcpuintShift = 0
	RegisterPcpuintFieldProcpuintMask  = 0xffffffff
)

// GetProcpuint GPIO PRO_CPU interrupt status register for GPIO0-31
func (r *RegisterPcpuintType) GetProcpuint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuintFieldProcpuintMask) >> RegisterPcpuintFieldProcpuintShift)
}

// RegisterPcpunmiintType GPIO PRO_CPU(not shielded) interrupt status register for GPIO0-31
type RegisterPcpunmiintType uint32

func (r *RegisterPcpunmiintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcpunmiintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcpunmiintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcpunmiintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcpunmiintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcpunmiintFieldProcpunmiintShift = 0
	RegisterPcpunmiintFieldProcpunmiintMask  = 0xffffffff
)

// GetProcpunmiint GPIO PRO_CPU(not shielded) interrupt status register for GPIO0-31
func (r *RegisterPcpunmiintType) GetProcpunmiint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiintFieldProcpunmiintMask) >> RegisterPcpunmiintFieldProcpunmiintShift)
}

// RegisterCpusdiointType GPIO CPUSDIO interrupt status register for GPIO0-31
type RegisterCpusdiointType uint32

func (r *RegisterCpusdiointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpusdiointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpusdiointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpusdiointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpusdiointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpusdiointFieldSdiointShift = 0
	RegisterCpusdiointFieldSdiointMask  = 0xffffffff
)

// GetSdioint GPIO CPUSDIO interrupt status register for GPIO0-31
func (r *RegisterCpusdiointType) GetSdioint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdiointFieldSdiointMask) >> RegisterCpusdiointFieldSdiointShift)
}

// RegisterPcpuint1Type GPIO PRO_CPU interrupt status register for GPIO32-53
type RegisterPcpuint1Type uint32

func (r *RegisterPcpuint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcpuint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcpuint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcpuint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcpuint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcpuint1FieldProcpuint1Shift = 0
	RegisterPcpuint1FieldProcpuint1Mask  = 0x3fffff
)

// GetProcpuint1 GPIO PRO_CPU interrupt status register for GPIO32-53
func (r *RegisterPcpuint1Type) GetProcpuint1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuint1FieldProcpuint1Mask) >> RegisterPcpuint1FieldProcpuint1Shift)
}

// RegisterPcpunmiint1Type GPIO PRO_CPU(not shielded) interrupt status register for GPIO32-53
type RegisterPcpunmiint1Type uint32

func (r *RegisterPcpunmiint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcpunmiint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcpunmiint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcpunmiint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcpunmiint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcpunmiint1FieldProcpunmiint1Shift = 0
	RegisterPcpunmiint1FieldProcpunmiint1Mask  = 0x3fffff
)

// GetProcpunmiint1 GPIO PRO_CPU(not shielded) interrupt status register for GPIO32-53
func (r *RegisterPcpunmiint1Type) GetProcpunmiint1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiint1FieldProcpunmiint1Mask) >> RegisterPcpunmiint1FieldProcpunmiint1Shift)
}

// RegisterCpusdioint1Type GPIO CPUSDIO interrupt status register for GPIO32-53
type RegisterCpusdioint1Type uint32

func (r *RegisterCpusdioint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpusdioint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpusdioint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpusdioint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpusdioint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpusdioint1FieldSdioint1Shift = 0
	RegisterCpusdioint1FieldSdioint1Mask  = 0x3fffff
)

// GetSdioint1 GPIO CPUSDIO interrupt status register for GPIO32-53
func (r *RegisterCpusdioint1Type) GetSdioint1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldSdioint1Mask) >> RegisterCpusdioint1FieldSdioint1Shift)
}

// RegisterPinType GPIO pin configuration register
type RegisterPinType uint32

func (r *RegisterPinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPinFieldSync2bypassShift = 0
	RegisterPinFieldSync2bypassMask  = 0x3
)

// GetSync2bypass set GPIO input_sync2 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.
func (r *RegisterPinType) GetSync2bypass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldSync2bypassMask) >> RegisterPinFieldSync2bypassShift)
}

// SetSync2bypass set GPIO input_sync2 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.
func (r *RegisterPinType) SetSync2bypass(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldSync2bypassMask)|(uint32(value)<<RegisterPinFieldSync2bypassShift))
}

const (
	RegisterPinFieldPaddriverShift = 2
	RegisterPinFieldPaddriverMask  = 0x4
)

// GetPaddriver set this bit to select pad driver. 1:open-drain. 0:normal.
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver set this bit to select pad driver. 1:open-drain. 0:normal.
func (r *RegisterPinType) SetPaddriver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldPaddriverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldPaddriverMask)
	}
}

const (
	RegisterPinFieldSync1bypassShift = 3
	RegisterPinFieldSync1bypassMask  = 0x18
)

// GetSync1bypass set GPIO input_sync1 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.
func (r *RegisterPinType) GetSync1bypass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldSync1bypassMask) >> RegisterPinFieldSync1bypassShift)
}

// SetSync1bypass set GPIO input_sync1 signal mode. 0:disable. 1:trigger at negedge. 2or3:trigger at posedge.
func (r *RegisterPinType) SetSync1bypass(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldSync1bypassMask)|(uint32(value)<<RegisterPinFieldSync1bypassShift))
}

const (
	RegisterPinFieldInttypeShift = 7
	RegisterPinFieldInttypeMask  = 0x380
)

// GetInttype set this value to choose interrupt mode. 0:disable GPIO interrupt. 1:trigger at posedge. 2:trigger at negedge. 3:trigger at any edge. 4:valid at low level. 5:valid at high level
func (r *RegisterPinType) GetInttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldInttypeMask) >> RegisterPinFieldInttypeShift)
}

// SetInttype set this value to choose interrupt mode. 0:disable GPIO interrupt. 1:trigger at posedge. 2:trigger at negedge. 3:trigger at any edge. 4:valid at low level. 5:valid at high level
func (r *RegisterPinType) SetInttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldInttypeMask)|(uint32(value)<<RegisterPinFieldInttypeShift))
}

const (
	RegisterPinFieldWakeupenableShift = 10
	RegisterPinFieldWakeupenableMask  = 0x400
)

// GetWakeupenable set this bit to enable GPIO wakeup.(can only wakeup CPU from Light-sleep Mode)
func (r *RegisterPinType) GetWakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldWakeupenableMask) != 0
}

// SetWakeupenable set this bit to enable GPIO wakeup.(can only wakeup CPU from Light-sleep Mode)
func (r *RegisterPinType) SetWakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldWakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldWakeupenableMask)
	}
}

const (
	RegisterPinFieldConfigShift = 11
	RegisterPinFieldConfigMask  = 0x1800
)

// GetConfig reserved
func (r *RegisterPinType) GetConfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldConfigMask) >> RegisterPinFieldConfigShift)
}

// SetConfig reserved
func (r *RegisterPinType) SetConfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldConfigMask)|(uint32(value)<<RegisterPinFieldConfigShift))
}

const (
	RegisterPinFieldIntenaShift = 13
	RegisterPinFieldIntenaMask  = 0x3e000
)

// GetIntena set bit 13 to enable CPU interrupt. set bit 14 to enable CPU(not shielded) interrupt.
func (r *RegisterPinType) GetIntena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldIntenaMask) >> RegisterPinFieldIntenaShift)
}

// SetIntena set bit 13 to enable CPU interrupt. set bit 14 to enable CPU(not shielded) interrupt.
func (r *RegisterPinType) SetIntena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldIntenaMask)|(uint32(value)<<RegisterPinFieldIntenaShift))
}

// RegisterStatusnextType GPIO interrupt source register for GPIO0-31
type RegisterStatusnextType uint32

func (r *RegisterStatusnextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusnextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusnextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusnextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusnextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusnextFieldStatusinterruptnextShift = 0
	RegisterStatusnextFieldStatusinterruptnextMask  = 0xffffffff
)

// GetStatusinterruptnext GPIO interrupt source register for GPIO0-31
func (r *RegisterStatusnextType) GetStatusinterruptnext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusnextFieldStatusinterruptnextMask) >> RegisterStatusnextFieldStatusinterruptnextShift)
}

// RegisterStatusnext1Type GPIO interrupt source register for GPIO32-53
type RegisterStatusnext1Type uint32

func (r *RegisterStatusnext1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusnext1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusnext1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusnext1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusnext1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusnext1FieldStatusinterruptnext1Shift = 0
	RegisterStatusnext1FieldStatusinterruptnext1Mask  = 0x3fffff
)

// GetStatusinterruptnext1 GPIO interrupt source register for GPIO32-53
func (r *RegisterStatusnext1Type) GetStatusinterruptnext1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusnext1FieldStatusinterruptnext1Mask) >> RegisterStatusnext1FieldStatusinterruptnext1Shift)
}

// RegisterFuncinselcfgType GPIO input function configuration register
type RegisterFuncinselcfgType uint32

func (r *RegisterFuncinselcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFuncinselcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFuncinselcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFuncinselcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFuncinselcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFuncinselcfgFieldInselShift = 0
	RegisterFuncinselcfgFieldInselMask  = 0x3f
)

// GetInsel set this value: s=0-53: connect GPIO[s] to this port. s=0x38: set this port always high level. s=0x3C: set this port always low level.
func (r *RegisterFuncinselcfgType) GetInsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldInselMask) >> RegisterFuncinselcfgFieldInselShift)
}

// SetInsel set this value: s=0-53: connect GPIO[s] to this port. s=0x38: set this port always high level. s=0x3C: set this port always low level.
func (r *RegisterFuncinselcfgType) SetInsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldInselMask)|(uint32(value)<<RegisterFuncinselcfgFieldInselShift))
}

const (
	RegisterFuncinselcfgFieldIninvselShift = 6
	RegisterFuncinselcfgFieldIninvselMask  = 0x40
)

// GetIninvsel set this bit to invert input signal. 1:invert. 0:not invert.
func (r *RegisterFuncinselcfgType) GetIninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldIninvselMask) != 0
}

// SetIninvsel set this bit to invert input signal. 1:invert. 0:not invert.
func (r *RegisterFuncinselcfgType) SetIninvsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncinselcfgFieldIninvselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldIninvselMask)
	}
}

const (
	RegisterFuncinselcfgFieldSelShift = 7
	RegisterFuncinselcfgFieldSelMask  = 0x80
)

// GetSel set this bit to bypass GPIO. 1:do not bypass GPIO. 0:bypass GPIO.
func (r *RegisterFuncinselcfgType) GetSel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldSelMask) != 0
}

// SetSel set this bit to bypass GPIO. 1:do not bypass GPIO. 0:bypass GPIO.
func (r *RegisterFuncinselcfgType) SetSel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncinselcfgFieldSelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldSelMask)
	}
}

// RegisterFuncoutselcfgType GPIO output function select register
type RegisterFuncoutselcfgType uint32

func (r *RegisterFuncoutselcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFuncoutselcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFuncoutselcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFuncoutselcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFuncoutselcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFuncoutselcfgFieldOutselShift = 0
	RegisterFuncoutselcfgFieldOutselMask  = 0x1ff
)

// GetOutsel The value of the bits: 0<=s<=256. Set the value to select output signal. s=0-255: output of GPIO[n] equals input of peripheral[s]. s=256: output of GPIO[n] equals GPIO_OUT_REG[n].
func (r *RegisterFuncoutselcfgType) GetOutsel() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOutselMask) >> RegisterFuncoutselcfgFieldOutselShift)
}

// SetOutsel The value of the bits: 0<=s<=256. Set the value to select output signal. s=0-255: output of GPIO[n] equals input of peripheral[s]. s=256: output of GPIO[n] equals GPIO_OUT_REG[n].
func (r *RegisterFuncoutselcfgType) SetOutsel(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOutselMask)|(uint32(value)<<RegisterFuncoutselcfgFieldOutselShift))
}

const (
	RegisterFuncoutselcfgFieldInvselShift = 9
	RegisterFuncoutselcfgFieldInvselMask  = 0x200
)

// GetInvsel set this bit to invert output signal.1:invert.0:not invert.
func (r *RegisterFuncoutselcfgType) GetInvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldInvselMask) != 0
}

// SetInvsel set this bit to invert output signal.1:invert.0:not invert.
func (r *RegisterFuncoutselcfgType) SetInvsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncoutselcfgFieldInvselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldInvselMask)
	}
}

const (
	RegisterFuncoutselcfgFieldOenselShift = 10
	RegisterFuncoutselcfgFieldOenselMask  = 0x400
)

// GetOensel set this bit to select output enable signal.1:use GPIO_ENABLE_REG[n] as output enable signal.0:use peripheral output enable signal.
func (r *RegisterFuncoutselcfgType) GetOensel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOenselMask) != 0
}

// SetOensel set this bit to select output enable signal.1:use GPIO_ENABLE_REG[n] as output enable signal.0:use peripheral output enable signal.
func (r *RegisterFuncoutselcfgType) SetOensel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncoutselcfgFieldOenselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOenselMask)
	}
}

const (
	RegisterFuncoutselcfgFieldOeninvselShift = 11
	RegisterFuncoutselcfgFieldOeninvselMask  = 0x800
)

// GetOeninvsel set this bit to invert output enable signal.1:invert.0:not invert.
func (r *RegisterFuncoutselcfgType) GetOeninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOeninvselMask) != 0
}

// SetOeninvsel set this bit to invert output enable signal.1:invert.0:not invert.
func (r *RegisterFuncoutselcfgType) SetOeninvsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncoutselcfgFieldOeninvselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOeninvselMask)
	}
}

// RegisterClockgateType GPIO clock gate register
type RegisterClockgateType uint32

func (r *RegisterClockgateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockgateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockgateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockgateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockgateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockgateFieldClkenShift = 0
	RegisterClockgateFieldClkenMask  = 0x1
)

// GetClken set this bit to enable GPIO clock gate
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken set this bit to enable GPIO clock gate
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterRegdateType GPIO version register
type RegisterRegdateType uint32

func (r *RegisterRegdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegdateFieldRegdateShift = 0
	RegisterRegdateFieldRegdateMask  = 0xfffffff
)

// GetRegdate version register
func (r *RegisterRegdateType) GetRegdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegdateFieldRegdateMask) >> RegisterRegdateFieldRegdateShift)
}

// SetRegdate version register
func (r *RegisterRegdateType) SetRegdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegdateFieldRegdateMask)|(uint32(value)<<RegisterRegdateFieldRegdateShift))
}
