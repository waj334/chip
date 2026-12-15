//go:build xtensa && lx7 && esp32s2

package gpio

import (
	"unsafe"
	"volatile"
)

var (
	Gpio = (*_gpio)(unsafe.Pointer(uintptr(0x3f404000)))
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

// GetBtsel Reserved
func (r *RegisterBtselectType) GetBtsel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBtselectFieldBtselMask) >> RegisterBtselectFieldBtselShift)
}

// SetBtsel Reserved
func (r *RegisterBtselectType) SetBtsel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtselectFieldBtselMask)|(uint32(value)<<RegisterBtselectFieldBtselShift))
}

// RegisterOutType GPIO0 ~ 31 output register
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

// GetDataorig GPIO0 ~ 31 output value in simple GPIO output mode. The values of bit0 ~ bit31 correspond to the output value of GPIO0 ~ GPIO31 respectively. Bit22 ~ bit25 are invalid.
func (r *RegisterOutType) GetDataorig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldDataorigMask) >> RegisterOutFieldDataorigShift)
}

// SetDataorig GPIO0 ~ 31 output value in simple GPIO output mode. The values of bit0 ~ bit31 correspond to the output value of GPIO0 ~ GPIO31 respectively. Bit22 ~ bit25 are invalid.
func (r *RegisterOutType) SetDataorig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldDataorigMask)|(uint32(value)<<RegisterOutFieldDataorigShift))
}

// RegisterOutw1tsType GPIO0 ~ 31 output bit set register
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

// SetOutw1ts GPIO0 ~ 31 output set register. If the value 1 is written to a bit here, the corre- sponding bit in GPIO_OUT_REG will be set to 1. Recommended operation: use this register to set GPIO_OUT_REG.
func (r *RegisterOutw1tsType) SetOutw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tsFieldOutw1tsMask)|(uint32(value)<<RegisterOutw1tsFieldOutw1tsShift))
}

// RegisterOutw1tcType GPIO0 ~ 31 output bit clear register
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

// SetOutw1tc GPIO0 ~ 31 output clear register. If the value 1 is written to a bit here, the cor- responding bit in GPIO_OUT_REG will be cleared. Recommended operation: use this register to clear GPIO_OUT_REG.
func (r *RegisterOutw1tcType) SetOutw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tcFieldOutw1tcMask)|(uint32(value)<<RegisterOutw1tcFieldOutw1tcShift))
}

// RegisterOut1Type GPIO32 ~ 53 output register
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

// GetDataorig GPIO32 ~ 53 output value in simple GPIO output mode. The values of bit0 ~ bit13 correspond to GPIO32 ~ GPIO45. Bit14 ~ bit21 are invalid.
func (r *RegisterOut1Type) GetDataorig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOut1FieldDataorigMask) >> RegisterOut1FieldDataorigShift)
}

// SetDataorig GPIO32 ~ 53 output value in simple GPIO output mode. The values of bit0 ~ bit13 correspond to GPIO32 ~ GPIO45. Bit14 ~ bit21 are invalid.
func (r *RegisterOut1Type) SetDataorig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1FieldDataorigMask)|(uint32(value)<<RegisterOut1FieldDataorigShift))
}

// RegisterOut1w1tsType GPIO32 ~ 53 output bit set register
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

// SetOut1w1ts GPIO32 ~ 53 output value set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_OUT1_REG will be set to 1. Recommended operation: use this register to set GPIO_OUT1_REG.
func (r *RegisterOut1w1tsType) SetOut1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tsFieldOut1w1tsMask)|(uint32(value)<<RegisterOut1w1tsFieldOut1w1tsShift))
}

// RegisterOut1w1tcType GPIO32 ~ 53 output bit clear register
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

// SetOut1w1tc GPIO32 ~ 53 output value clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_OUT1_REG will be cleared. Recommended operation: use this register to clear GPIO_OUT1_REG.
func (r *RegisterOut1w1tcType) SetOut1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tcFieldOut1w1tcMask)|(uint32(value)<<RegisterOut1w1tcFieldOut1w1tcShift))
}

// RegisterSdioselectType GPIO SDIO selection register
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

// GetSdiosel Reserved
func (r *RegisterSdioselectType) GetSdiosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioselectFieldSdioselMask) >> RegisterSdioselectFieldSdioselShift)
}

// SetSdiosel Reserved
func (r *RegisterSdioselectType) SetSdiosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioselectFieldSdioselMask)|(uint32(value)<<RegisterSdioselectFieldSdioselShift))
}

// RegisterEnableType GPIO0 ~ 31 output enable register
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

// GetData GPIO0~31 output enable register.
func (r *RegisterEnableType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldDataMask) >> RegisterEnableFieldDataShift)
}

// SetData GPIO0~31 output enable register.
func (r *RegisterEnableType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldDataMask)|(uint32(value)<<RegisterEnableFieldDataShift))
}

// RegisterEnablew1tsType GPIO0 ~ 31 output enable bit set register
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

// SetEnablew1ts GPIO0 ~ 31 output enable set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE_REG will be set to 1. Recommended operation: use this register to set GPIO_ENABLE_REG.
func (r *RegisterEnablew1tsType) SetEnablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tsFieldEnablew1tsMask)|(uint32(value)<<RegisterEnablew1tsFieldEnablew1tsShift))
}

// RegisterEnablew1tcType GPIO0 ~ 31 output enable bit clear register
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

// SetEnablew1tc GPIO0 ~ 31 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE_REG will be cleared. Recommended operation: use this register to clear GPIO_ENABLE_REG.
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
}

// RegisterEnable1Type GPIO32 ~ 53 output enable register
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

// GetData GPIO32~53 output enable register.
func (r *RegisterEnable1Type) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnable1FieldDataMask) >> RegisterEnable1FieldDataShift)
}

// SetData GPIO32~53 output enable register.
func (r *RegisterEnable1Type) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1FieldDataMask)|(uint32(value)<<RegisterEnable1FieldDataShift))
}

// RegisterEnable1w1tsType GPIO32 ~ 53 output enable bit set register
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

// SetEnable1w1ts GPIO32 ~ 53 output enable set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE1_REG will be set to 1. Recommended operation: use this register to set GPIO_ENABLE1_REG.
func (r *RegisterEnable1w1tsType) SetEnable1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tsFieldEnable1w1tsMask)|(uint32(value)<<RegisterEnable1w1tsFieldEnable1w1tsShift))
}

// RegisterEnable1w1tcType GPIO32 ~ 53 output enable bit clear register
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

// SetEnable1w1tc GPIO32 ~ 53 output enable clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_ENABLE1_REG will be cleared. Recommended operation: use this register to clear GPIO_ENABLE1_REG.
func (r *RegisterEnable1w1tcType) SetEnable1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tcFieldEnable1w1tcMask)|(uint32(value)<<RegisterEnable1w1tcFieldEnable1w1tcShift))
}

// RegisterStrapType Bootstrap pin value register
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

// GetStrapping GPIO strapping values: bit4 ~ bit2 correspond to stripping pins GPIO45, GPIO0, and GPIO46 respectively.
func (r *RegisterStrapType) GetStrapping() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStrapFieldStrappingMask) >> RegisterStrapFieldStrappingShift)
}

// RegisterInType GPIO0 ~ 31 input register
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

// GetDatanext GPIO0 ~ 31 input value. Each bit represents a pad input value, 1 for high level and 0 for low level.
func (r *RegisterInType) GetDatanext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldDatanextMask) >> RegisterInFieldDatanextShift)
}

// SetDatanext GPIO0 ~ 31 input value. Each bit represents a pad input value, 1 for high level and 0 for low level.
func (r *RegisterInType) SetDatanext(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInFieldDatanextMask)|(uint32(value)<<RegisterInFieldDatanextShift))
}

// RegisterIn1Type GPIO32 ~ 53 input register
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
	RegisterIn1FieldIndata1nextShift = 0
	RegisterIn1FieldIndata1nextMask  = 0x3fffff
)

// GetIndata1next GPIO32 ~ 53 input value. Each bit represents a pad input value.
func (r *RegisterIn1Type) GetIndata1next() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIn1FieldIndata1nextMask) >> RegisterIn1FieldIndata1nextShift)
}

// RegisterStatusType GPIO0 ~ 31 interrupt status register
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

// GetInterrupt GPIO0 ~ 31 interrupt status register.
func (r *RegisterStatusType) GetInterrupt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldInterruptMask) >> RegisterStatusFieldInterruptShift)
}

// SetInterrupt GPIO0 ~ 31 interrupt status register.
func (r *RegisterStatusType) SetInterrupt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldInterruptMask)|(uint32(value)<<RegisterStatusFieldInterruptShift))
}

// RegisterStatusw1tsType GPIO0 ~ 31 interrupt status bit set register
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

// SetStatusw1ts GPIO0 ~ 31 interrupt status set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS_INTERRUPT will be set to 1. Recommended operation: use this register to set GPIO_STATUS_INTERRUPT.
func (r *RegisterStatusw1tsType) SetStatusw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tsFieldStatusw1tsMask)|(uint32(value)<<RegisterStatusw1tsFieldStatusw1tsShift))
}

// RegisterStatusw1tcType GPIO0 ~ 31 interrupt status bit clear register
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

// SetStatusw1tc GPIO0 ~ 31 interrupt status clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS_INTERRUPT will be cleared. Recommended operation: use this register to clear GPIO_STATUS_INTERRUPT.
func (r *RegisterStatusw1tcType) SetStatusw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tcFieldStatusw1tcMask)|(uint32(value)<<RegisterStatusw1tcFieldStatusw1tcShift))
}

// RegisterStatus1Type GPIO32 ~ 53 interrupt status register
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

// GetInterrupt GPIO32 ~ 53 interrupt status register.
func (r *RegisterStatus1Type) GetInterrupt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatus1FieldInterruptMask) >> RegisterStatus1FieldInterruptShift)
}

// SetInterrupt GPIO32 ~ 53 interrupt status register.
func (r *RegisterStatus1Type) SetInterrupt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1FieldInterruptMask)|(uint32(value)<<RegisterStatus1FieldInterruptShift))
}

// RegisterStatus1w1tsType GPIO32 ~ 53 interrupt status bit set register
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

// SetStatus1w1ts GPIO32 ~ 53 interrupt status set register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS1_REG will be set to 1. Recommended operation: use this register to set GPIO_STATUS1_REG.
func (r *RegisterStatus1w1tsType) SetStatus1w1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tsFieldStatus1w1tsMask)|(uint32(value)<<RegisterStatus1w1tsFieldStatus1w1tsShift))
}

// RegisterStatus1w1tcType GPIO32 ~ 53 interrupt status bit clear register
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

// SetStatus1w1tc GPIO32 ~ 53 interrupt status clear register. If the value 1 is written to a bit here, the corresponding bit in GPIO_STATUS1_REG will be cleared. Recommended operation: use this register to clear GPIO_STATUS1_REG.
func (r *RegisterStatus1w1tcType) SetStatus1w1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tcFieldStatus1w1tcMask)|(uint32(value)<<RegisterStatus1w1tcFieldStatus1w1tcShift))
}

// RegisterPcpuintType GPIO0 ~ 31 PRO_CPU interrupt status register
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

// GetProcpuint GPIO0 ~ 31 PRO_CPU interrupt status. This interrupt status is corresponding to the bit in GPIO_STATUS_REG when assert (high) enable signal (bit13 of GPIO_PINn_REG).
func (r *RegisterPcpuintType) GetProcpuint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuintFieldProcpuintMask) >> RegisterPcpuintFieldProcpuintShift)
}

// RegisterPcpunmiintType GPIO0 ~ 31 PRO_CPU non-maskable interrupt status register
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

// GetProcpunmiint GPIO0 ~ 31 PRO_CPU non-maskable interrupt status. This interrupt sta- tus is corresponding to the bit in GPIO_STATUS_REG when assert (high) enable signal (bit 14 of GPIO_PINn_REG).
func (r *RegisterPcpunmiintType) GetProcpunmiint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiintFieldProcpunmiintMask) >> RegisterPcpunmiintFieldProcpunmiintShift)
}

// RegisterCpusdiointType GPIO0 ~ 31 CPU SDIO interrupt status register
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

// GetSdioint GPIO0~31 CPU SDIO interrupt status.
func (r *RegisterCpusdiointType) GetSdioint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdiointFieldSdiointMask) >> RegisterCpusdiointFieldSdiointShift)
}

// RegisterPcpuint1Type GPIO32 ~ 53 PRO_CPU interrupt status register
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
	RegisterPcpuint1FieldProcpu1intShift = 0
	RegisterPcpuint1FieldProcpu1intMask  = 0x3fffff
)

// GetProcpu1int GPIO32 ~ 53 PRO_CPU interrupt status. This interrupt status is corresponding to the bit in GPIO_STATUS1_REG when assert (high) enable signal (bit 13 of GPIO_PINn_REG).
func (r *RegisterPcpuint1Type) GetProcpu1int() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuint1FieldProcpu1intMask) >> RegisterPcpuint1FieldProcpu1intShift)
}

// RegisterPcpunmiint1Type GPIO32 ~ 53 PRO_CPU non-maskable interrupt status register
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
	RegisterPcpunmiint1FieldProcpunmi1intShift = 0
	RegisterPcpunmiint1FieldProcpunmi1intMask  = 0x3fffff
)

// GetProcpunmi1int GPIO32 ~ 53 PRO_CPU non-maskable interrupt status. This interrupt status is corresponding to bit in GPIO_STATUS1_REG when assert (high) enable signal (bit 14 of GPIO_PINn_REG).
func (r *RegisterPcpunmiint1Type) GetProcpunmi1int() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiint1FieldProcpunmi1intMask) >> RegisterPcpunmiint1FieldProcpunmi1intShift)
}

// RegisterCpusdioint1Type GPIO32 ~ 53 CPU SDIO interrupt status register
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
	RegisterCpusdioint1FieldSdio1intShift = 0
	RegisterCpusdioint1FieldSdio1intMask  = 0x3fffff
)

// GetSdio1int GPIO32~53 CPU SDIO interrupt status.
func (r *RegisterCpusdioint1Type) GetSdio1int() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldSdio1intMask) >> RegisterCpusdioint1FieldSdio1intShift)
}

// RegisterPinType Configuration for GPIO pin %s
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

// GetSync2bypass For the second stage synchronization, GPIO input data can be syn- chronized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.
func (r *RegisterPinType) GetSync2bypass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldSync2bypassMask) >> RegisterPinFieldSync2bypassShift)
}

// SetSync2bypass For the second stage synchronization, GPIO input data can be syn- chronized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.
func (r *RegisterPinType) SetSync2bypass(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldSync2bypassMask)|(uint32(value)<<RegisterPinFieldSync2bypassShift))
}

const (
	RegisterPinFieldPaddriverShift = 2
	RegisterPinFieldPaddriverMask  = 0x4
)

// GetPaddriver Pad driver selection. 0: normal output; 1: open drain output..
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver Pad driver selection. 0: normal output; 1: open drain output..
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

// GetSync1bypass For the first stage synchronization, GPIO input data can be synchro- nized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.
func (r *RegisterPinType) GetSync1bypass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldSync1bypassMask) >> RegisterPinFieldSync1bypassShift)
}

// SetSync1bypass For the first stage synchronization, GPIO input data can be synchro- nized on either edge of the APB clock. 0: no synchronization; 1: synchronized on falling edge; 2 and 3: synchronized on rising edge.
func (r *RegisterPinType) SetSync1bypass(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldSync1bypassMask)|(uint32(value)<<RegisterPinFieldSync1bypassShift))
}

const (
	RegisterPinFieldInttypeShift = 7
	RegisterPinFieldInttypeMask  = 0x380
)

// GetInttype Interrupt type selection. 0: GPIO interrupt disabled; 1: rising edge trigger; 2: falling edge trigger; 3: any edge trigger; 4: low level trigger; 5: high level trigger. (R/W)
func (r *RegisterPinType) GetInttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldInttypeMask) >> RegisterPinFieldInttypeShift)
}

// SetInttype Interrupt type selection. 0: GPIO interrupt disabled; 1: rising edge trigger; 2: falling edge trigger; 3: any edge trigger; 4: low level trigger; 5: high level trigger. (R/W)
func (r *RegisterPinType) SetInttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldInttypeMask)|(uint32(value)<<RegisterPinFieldInttypeShift))
}

const (
	RegisterPinFieldWakeupenableShift = 10
	RegisterPinFieldWakeupenableMask  = 0x400
)

// GetWakeupenable GPIO wake-up enable bit, only wakes up the CPU from Light-sleep.
func (r *RegisterPinType) GetWakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldWakeupenableMask) != 0
}

// SetWakeupenable GPIO wake-up enable bit, only wakes up the CPU from Light-sleep.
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

// GetConfig Reserved
func (r *RegisterPinType) GetConfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldConfigMask) >> RegisterPinFieldConfigShift)
}

// SetConfig Reserved
func (r *RegisterPinType) SetConfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldConfigMask)|(uint32(value)<<RegisterPinFieldConfigShift))
}

const (
	RegisterPinFieldIntenaShift = 13
	RegisterPinFieldIntenaMask  = 0x3e000
)

// GetIntena Interrupt enable bits. bit13: CPU interrupt enabled; bit14: CPU non-maskable interrupt enabled.
func (r *RegisterPinType) GetIntena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldIntenaMask) >> RegisterPinFieldIntenaShift)
}

// SetIntena Interrupt enable bits. bit13: CPU interrupt enabled; bit14: CPU non-maskable interrupt enabled.
func (r *RegisterPinType) SetIntena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldIntenaMask)|(uint32(value)<<RegisterPinFieldIntenaShift))
}

// RegisterStatusnextType GPIO0 ~ 31 interrupt source register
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

// GetStatusinterruptnext Interrupt source signal of GPIO0 ~ 31, could be rising edge interrupt, falling edge interrupt, level sensitive interrupt and any edge interrupt.
func (r *RegisterStatusnextType) GetStatusinterruptnext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusnextFieldStatusinterruptnextMask) >> RegisterStatusnextFieldStatusinterruptnextShift)
}

// RegisterStatusnext1Type GPIO32 ~ 53 interrupt source register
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
	RegisterStatusnext1FieldStatus1interruptnextShift = 0
	RegisterStatusnext1FieldStatus1interruptnextMask  = 0x3fffff
)

// GetStatus1interruptnext Interrupt source signal of GPIO32 ~ 53.
func (r *RegisterStatusnext1Type) GetStatus1interruptnext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusnext1FieldStatus1interruptnextMask) >> RegisterStatusnext1FieldStatus1interruptnextShift)
}

// RegisterFuncinselcfgType Peripheral function %s input selection register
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

// GetInsel Selection control for peripheral input signal m, selects a pad from the 54 GPIO matrix pads to connect this input signal. Or selects 0x38 for a constantly high input or 0x3C for a constantly low input.
func (r *RegisterFuncinselcfgType) GetInsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldInselMask) >> RegisterFuncinselcfgFieldInselShift)
}

// SetInsel Selection control for peripheral input signal m, selects a pad from the 54 GPIO matrix pads to connect this input signal. Or selects 0x38 for a constantly high input or 0x3C for a constantly low input.
func (r *RegisterFuncinselcfgType) SetInsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldInselMask)|(uint32(value)<<RegisterFuncinselcfgFieldInselShift))
}

const (
	RegisterFuncinselcfgFieldIninvselShift = 6
	RegisterFuncinselcfgFieldIninvselMask  = 0x40
)

// GetIninvsel Invert the input value. 1: invert enabled; 0: invert disabled.
func (r *RegisterFuncinselcfgType) GetIninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldIninvselMask) != 0
}

// SetIninvsel Invert the input value. 1: invert enabled; 0: invert disabled.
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

// GetSel Bypass GPIO matrix. 1: route signals via GPIO matrix, 0: connect signals directly to peripheral configured in IO_MUX.
func (r *RegisterFuncinselcfgType) GetSel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldSelMask) != 0
}

// SetSel Bypass GPIO matrix. 1: route signals via GPIO matrix, 0: connect signals directly to peripheral configured in IO_MUX.
func (r *RegisterFuncinselcfgType) SetSel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncinselcfgFieldSelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldSelMask)
	}
}

// RegisterFuncoutselcfgType Peripheral output selection for GPIO %s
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

// GetOutsel Selection control for GPIO output n. If a value s (0<=s<256) is written to this field, the peripheral output signal s will be connected to GPIO output n. If a value 256 is written to this field, bit n of GPIO_OUT_REG/GPIO_OUT1_REG and GPIO_ENABLE_REG/GPIO_ENABLE1_REG will be selected as the output value and output enable.
func (r *RegisterFuncoutselcfgType) GetOutsel() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOutselMask) >> RegisterFuncoutselcfgFieldOutselShift)
}

// SetOutsel Selection control for GPIO output n. If a value s (0<=s<256) is written to this field, the peripheral output signal s will be connected to GPIO output n. If a value 256 is written to this field, bit n of GPIO_OUT_REG/GPIO_OUT1_REG and GPIO_ENABLE_REG/GPIO_ENABLE1_REG will be selected as the output value and output enable.
func (r *RegisterFuncoutselcfgType) SetOutsel(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOutselMask)|(uint32(value)<<RegisterFuncoutselcfgFieldOutselShift))
}

const (
	RegisterFuncoutselcfgFieldInvselShift = 9
	RegisterFuncoutselcfgFieldInvselMask  = 0x200
)

// GetInvsel 0: Do not invert the output value; 1: Invert the output value.
func (r *RegisterFuncoutselcfgType) GetInvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldInvselMask) != 0
}

// SetInvsel 0: Do not invert the output value; 1: Invert the output value.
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

// GetOensel 0: Use output enable signal from peripheral; 1: Force the output enable signal to be sourced from bit n of GPIO_ENABLE_REG.
func (r *RegisterFuncoutselcfgType) GetOensel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOenselMask) != 0
}

// SetOensel 0: Use output enable signal from peripheral; 1: Force the output enable signal to be sourced from bit n of GPIO_ENABLE_REG.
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

// GetOeninvsel 0: Do not invert the output enable signal; 1: Invert the output enable signal.
func (r *RegisterFuncoutselcfgType) GetOeninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOeninvselMask) != 0
}

// SetOeninvsel 0: Do not invert the output enable signal; 1: Invert the output enable signal.
func (r *RegisterFuncoutselcfgType) SetOeninvsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncoutselcfgFieldOeninvselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOeninvselMask)
	}
}

// RegisterClockgateType GPIO clock gating register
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

// GetClken Clock gating enable bit. If set to 1, the clock is free running.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Clock gating enable bit. If set to 1, the clock is free running.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterRegdateType Version control register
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
	RegisterRegdateFieldDateShift = 0
	RegisterRegdateFieldDateMask  = 0xfffffff
)

// GetDate Version control register
func (r *RegisterRegdateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegdateFieldDateMask) >> RegisterRegdateFieldDateShift)
}

// SetDate Version control register
func (r *RegisterRegdateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegdateFieldDateMask)|(uint32(value)<<RegisterRegdateFieldDateShift))
}
